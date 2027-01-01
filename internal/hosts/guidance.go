package hosts

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"evospec/internal/platform"
)

type Entry struct {
	Path string
	// Other entries must be considered when updating or disabling a project.
	Paths      []string
	Imported   bool
	ImportRisk bool
	Budget     int64 // negative for hosts with no known byte limit
	Conflict   string
	Warnings   []string
}

type codexSettings struct {
	budget   int64
	fallback []string
}

// Only recognise the two simple top-level forms we can verify. Unknown syntax
// is a reason to inspect, never an excuse to edit the host's configuration.
var listItem = regexp.MustCompile(`^["']([a-zA-Z0-9_.-]+)["']$`)

func readCodexConfig(path string, c *codexSettings) error {
	file, err := platform.Capture(path, false)
	if err != nil {
		return err
	}
	if !file.Exists() {
		return nil
	}
	invalid := fmt.Errorf("无法核实 %s 的项目指引配置", path)
	scan := bufio.NewScanner(bytes.NewReader(file.Bytes()))
	for scan.Scan() {
		line, _, _ := strings.Cut(scan.Text(), "#")
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			break
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.Trim(strings.TrimSpace(k), "'\"")
		v = strings.TrimSpace(v)
		switch k {
		case "project_doc_max_bytes":
			n, err := strconv.ParseInt(strings.ReplaceAll(v, "_", ""), 10, 64)
			if err != nil || n < 0 {
				return invalid
			}
			c.budget = n
		case "project_doc_fallback_filenames":
			if !strings.HasPrefix(v, "[") || !strings.HasSuffix(v, "]") {
				return invalid
			}
			c.fallback = nil
			for _, s := range strings.Split(v[1:len(v)-1], ",") {
				if strings.TrimSpace(s) == "" {
					continue
				}
				m := listItem.FindStringSubmatch(strings.TrimSpace(s))
				if m == nil || !filepath.IsLocal(m[1]) || m[1] == "." {
					return invalid
				}
				c.fallback = append(c.fallback, m[1])
			}
		}
	}
	return scan.Err()
}

func (e Env) CodexEntry() Entry {
	c := codexSettings{budget: 32768}
	root := e.Project
	entry := Entry{}
	configs := []string{filepath.Join(e.CodexHome, "config.toml"), filepath.Join(root, ".codex", "config.toml")}
	for _, config := range configs {
		if err := readCodexConfig(config, &c); err != nil {
			entry.Conflict = err.Error()
		}
	}
	entry.Budget = c.budget
	names := append([]string{"AGENTS.override.md", "AGENTS.md"}, c.fallback...)
	for _, name := range names {
		p := filepath.Join(root, name)
		if slices.Contains(entry.Paths, p) {
			continue
		}
		entry.Paths = append(entry.Paths, p)
		if entry.Path == "" && Exists(p) {
			entry.Path = p
		}
	}
	if entry.Path == "" {
		entry.Path = filepath.Join(root, "AGENTS.md")
	}
	if !strings.HasSuffix(strings.ToLower(entry.Path), ".md") {
		entry.Conflict = "备用指引格式不明，不能创建会遮蔽它的 AGENTS.md"
	}
	if filepath.Base(entry.Path) == "AGENTS.override.md" {
		entry.Warnings = append(entry.Warnings, "同级覆盖文件优先，普通 AGENTS.md 可能不会加载")
	}
	if e.CWD != root && platform.Within(root, e.CWD) {
		if !Exists(filepath.Join(root, ".git")) {
			entry.Warnings = append(entry.Warnings, "非 Git 项目，从子目录启动可能读不到根指引")
		}
		for dir := e.CWD; dir != root && filepath.Dir(dir) != dir; dir = filepath.Dir(dir) {
			for _, n := range names {
				st, err := os.Lstat(filepath.Join(dir, n))
				if err == nil {
					if st.Mode().IsRegular() {
						entry.Budget -= st.Size()
					} else {
						entry.Conflict = "子目录指引位置不明确"
					}
					break
				} else if !os.IsNotExist(err) {
					entry.Conflict = err.Error()
					break
				}
			}
		}
		entry.Budget = max(0, entry.Budget)
	}
	return entry
}

var imported = regexp.MustCompile(`(?m)^[ \t]{0,3}@(?:\./)?AGENTS\.md[ \t]*\r?$`)
var parentImport = regexp.MustCompile(`(?m)^[ \t]{0,3}@\.\./AGENTS\.md[ \t]*\r?$`)

func (e Env) ClaudeEntry() Entry {
	root := e.Project
	common := filepath.Join(root, "AGENTS.md")
	// The old standalone rule is only a migration/removal candidate.
	rule := filepath.Join(root, ".claude", "rules", "evospec.md")
	entry := Entry{Path: common, Paths: []string{common, rule}, Budget: -1}
	codex := e.CodexEntry()
	if codex.Path == common {
		entry.Budget = codex.Budget
	} else if filepath.Base(codex.Path) != "AGENTS.override.md" && !Exists(common) {
		entry.Conflict = "创建 AGENTS.md 会遮蔽现有 Codex 备用指引，请先核实项目配置"
	}
	var existing string
	for _, n := range []string{"CLAUDE.md", "CLAUDE.local.md", ".claude/CLAUDE.md"} {
		p := filepath.Join(root, n)
		s, err := platform.Capture(p, false)
		if err != nil {
			entry.Conflict = err.Error()
			continue
		}
		if !s.Exists() {
			continue
		}
		entry.Paths = append(entry.Paths, p)
		existing = n
		if codex.Path == p {
			entry.Path, entry.Budget, entry.Conflict = p, codex.Budget, codex.Conflict
		}
		text := s.Bytes()
		managed := false
		if n == "CLAUDE.md" {
			if imp, err := ParseImport(text); err == nil && imp != nil && !imp.Edited {
				managed = true
				text = bytes.Join([][]byte{text[:imp.Start], text[imp.End:]}, nil)
			}
		}
		pattern := imported
		if n == ".claude/CLAUDE.md" {
			pattern = parentImport
		}
		if managed || pattern.Match(bytes.TrimPrefix(text, []byte("\uFEFF"))) {
			entry.Imported = true
			entry.ImportRisk = entry.ImportRisk || ImportRisk(text)
		}
	}
	if entry.Imported {
		if platform.Within(root, e.CWD) && e.CWD != root {
			entry.ImportRisk = true
		}
		entry.Warnings = append(entry.Warnings, "检测到 AGENTS.md 导入。建议从项目根目录启动 Claude Code，子目录可能缺少指引")
	} else if existing != "" && entry.Path == common {
		entry.ImportRisk = true
		entry.Warnings = append(entry.Warnings, "检测到 "+existing+"，未导入 @AGENTS.md 时 Claude Code 可能忽略项目引导。也可在 /config 的 Project instructions 选择 claude-md-and-agents-md")
	}
	return entry
}

func (e Env) CursorEntry() Entry {
	common := filepath.Join(e.Project, "AGENTS.md")
	own := filepath.Join(e.Project, ".cursor", "rules", "evospec.mdc")
	entry := Entry{Path: common, Paths: []string{common, own}, Budget: -1}
	// An active native rule and AGENTS.md would both reach Cursor. Never
	// bypass a local edit or a damaged marker by creating another copy.
	if Exists(own) {
		entry.Path = own
		return entry
	}
	if ManagedText(common) {
		return entry
	}
	c := e.CodexEntry()
	if c.Path != common || c.Conflict != "" {
		// Preserve the active Codex override/fallback, including a fallback
		// that creating a new AGENTS.md would otherwise shadow.
		entry.Path = own
		return entry
	}
	entry.Budget = c.Budget
	return entry
}

func (e Env) GuideUsers(path string) []string {
	var list []string
	for _, h := range All {
		if slices.Contains(e.Guide(h).Paths, path) {
			list = append(list, h)
		}
	}
	return list
}

func (e Env) AgentsEntry() Entry {
	path := filepath.Join(e.Project, "AGENTS.md")
	return Entry{Path: path, Paths: []string{path}, Budget: -1}
}

func (e Env) Guide(host string) Entry {
	if spec, ok := specs[host]; ok {
		return spec.guide(e)
	}
	return Entry{Conflict: "未知宿主 " + host}
}
