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
	rule := filepath.Join(root, ".claude", "rules", "evospec.md")
	entry := Entry{Path: rule, Paths: []string{rule}, Budget: -1}
	file, err := platform.Capture(rule, false)
	if err != nil {
		entry.Conflict = err.Error()
	} else if file.Exists() {
		if bytes.HasPrefix(bytes.TrimSpace(bytes.TrimPrefix(file.Bytes(), []byte{0xef, 0xbb, 0xbf})), []byte("---")) {
			entry.Conflict = "独立规则带有额外头部，需先核实是否只在部分路径生效"
		}
	}
	importedPath := filepath.Join(root, "AGENTS.md")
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
		if ManagedText(p) {
			entry.Path = p
		}
		if n != ".claude/CLAUDE.md" && imported.Match(s.Bytes()) || n == ".claude/CLAUDE.md" && parentImport.Match(s.Bytes()) {
			entry.Imported = true
			if bytes.Contains(s.Bytes(), []byte("\x60\x60\x60")) || bytes.Contains(s.Bytes(), []byte("~~~")) || bytes.Contains(s.Bytes(), []byte("<!--")) {
				entry.ImportRisk = true
			}
		}
	}
	if entry.Imported {
		entry.Paths = append(entry.Paths, importedPath)
		if ManagedText(importedPath) {
			entry.Path = importedPath
		}
		if platform.Within(root, e.CWD) && e.CWD != root {
			entry.ImportRisk = true
		}
		entry.Warnings = append(entry.Warnings, "发现 AGENTS.md 导入。从子目录启动可能缺失正文，请从根目录核实，或协调已有导入与独立规则")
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

func (e Env) Guide(host string) Entry {
	switch host {
	case Codex:
		return e.CodexEntry()
	case Claude:
		return e.ClaudeEntry()
	default:
		return e.CursorEntry()
	}
}
