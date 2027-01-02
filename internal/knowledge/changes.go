package knowledge

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"
)

const (
	StateParsed   = "parsed"
	StateUnparsed = "unparsed"
	StateMissing  = "missing"
	StateEmpty    = "empty"
)

var (
	knownPhases = map[string]bool{
		"共创":     true,
		"技术方案设计": true,
		"开发实施":   true,
		"成果验收":   true,
	}
	knownStatuses = map[string]bool{
		"进行中":    true,
		"等待用户确认": true,
		"暂时搁置":   true,
		"已阻塞":    true,
		"已完成":    true,
		"已终止":    true,
	}
)

// ChangeEntry summarizes one in-flight change under evospec/changes/.
type ChangeEntry struct {
	Dir       string
	ID        string
	Path      string
	Title     string
	Phase     string
	Status    string
	UpdatedAt string
	State     string
	Summary   string
}

// ChangesReport is the read-only overview returned by CheckChanges.
type ChangesReport struct {
	Entries      []ChangeEntry
	ArchiveCount int
	HasBacklog   bool
	Warnings     []string
	Summary      string
	Empty        bool
}

// CheckChanges inspects projectRoot/evospec/changes without modifying files
// or following symlinks outside the project root.
func CheckChanges(projectRoot string) (ChangesReport, error) {
	root, err := os.OpenRoot(projectRoot)
	if err != nil {
		return ChangesReport{}, err
	}
	defer root.Close()

	c := &checker{
		root:       root,
		headings:   map[string]map[string]bool{},
		ancestors:  map[string]bool{},
		unsafePath: map[string]bool{},
	}

	got := c.resolvePOSIX("evospec")
	if got.Kind == pathMissing {
		return ChangesReport{Empty: true, Summary: "未发现 evospec/ 项目知识目录"}, nil
	}
	if got.Kind == pathUnsafe {
		return ChangesReport{
			Entries: []ChangeEntry{{Path: "evospec", State: StateUnsafe, Summary: got.Why}},
			Summary: got.Why,
		}, nil
	}
	if got.Kind != pathDir {
		return ChangesReport{
			Entries: []ChangeEntry{{Path: "evospec", State: StateUnsafe, Summary: "evospec 不是可安全遍历的目录"}},
			Summary: "evospec 不是可安全遍历的目录",
		}, nil
	}

	rep := ChangesReport{}
	if c.safeDir("evospec/archive") {
		if archEntries, err := c.readDir("evospec/archive"); err == nil {
			for _, e := range archEntries {
				if c.safeDir("evospec/archive/" + e.Name()) {
					rep.ArchiveCount++
				}
			}
		}
	}
	if backlog := c.resolvePOSIX("evospec/backlog.md"); backlog.Kind == pathRegular {
		rep.HasBacklog = true
	}

	chgDir := c.resolvePOSIX("evospec/changes")
	if chgDir.Kind == pathMissing {
		rep.Empty = true
		rep.Summary = formatChangesEmptySummary(rep.ArchiveCount, rep.HasBacklog)
		return rep, nil
	}
	if chgDir.Kind == pathUnsafe {
		rep.Entries = append(rep.Entries, ChangeEntry{Path: "evospec/changes", State: StateUnsafe, Summary: chgDir.Why})
		rep.Summary = chgDir.Why
		return rep, nil
	}
	if chgDir.Kind != pathDir {
		rep.Entries = append(rep.Entries, ChangeEntry{Path: "evospec/changes", State: StateUnsafe, Summary: "evospec/changes 不是可安全遍历的目录"})
		rep.Summary = "evospec/changes 不是可安全遍历的目录"
		return rep, nil
	}

	dirEntries, err := c.readDir("evospec/changes")
	if err != nil {
		return ChangesReport{}, err
	}
	names := make([]string, 0, len(dirEntries))
	for _, e := range dirEntries {
		names = append(names, e.Name())
	}
	sort.Strings(names)

	parsed, unparsed, abnormal := 0, 0, 0
	for _, name := range names {
		relDir := "evospec/changes/" + name
		resolvedDir := c.resolvePOSIX(relDir)
		switch resolvedDir.Kind {
		case pathRegular:
			continue
		case pathMissing:
			abnormal++
			rep.Entries = append(rep.Entries, ChangeEntry{
				Dir:     name,
				Path:    relDir,
				State:   StateUnsafe,
				Summary: "无法读取变更目录",
			})
			continue
		case pathUnsafe:
			abnormal++
			rep.Entries = append(rep.Entries, ChangeEntry{
				Dir:     name,
				Path:    relDir,
				State:   StateUnsafe,
				Summary: resolvedDir.Why,
			})
			continue
		case pathDir:
			entry := c.inspectChangeEntry(name, relDir)
			switch entry.State {
			case StateParsed:
				parsed++
			case StateUnparsed:
				unparsed++
			default:
				abnormal++
			}
			rep.Entries = append(rep.Entries, entry)
		}
	}

	if len(rep.Entries) == 0 {
		rep.Empty = true
		rep.Summary = formatChangesEmptySummary(rep.ArchiveCount, rep.HasBacklog)
		return rep, nil
	}

	rep.Summary = fmt.Sprintf("共发现 %d 项在途变更（%d 项已解析", len(rep.Entries), parsed)
	if unparsed > 0 {
		rep.Summary += fmt.Sprintf("，%d 项待核实格式", unparsed)
	}
	if abnormal > 0 {
		rep.Summary += fmt.Sprintf("，%d 项缺失或异常", abnormal)
	}
	rep.Summary += "）"
	if rep.ArchiveCount > 0 {
		rep.Summary += fmt.Sprintf("；另有 %d 项已归档", rep.ArchiveCount)
	}
	if rep.HasBacklog {
		rep.Summary += "，存在 backlog.md"
	}
	return rep, nil
}

func formatChangesEmptySummary(archiveCount int, hasBacklog bool) string {
	s := "当前无在途变更"
	if archiveCount > 0 {
		s += fmt.Sprintf("（另有 %d 项已归档）", archiveCount)
	}
	if hasBacklog {
		s += "；存在 backlog.md"
	}
	return s
}

func (c *checker) inspectChangeEntry(dirName, relDir string) ChangeEntry {
	id := ""
	if m := changeDir.FindStringSubmatch(dirName); m != nil {
		id = m[1]
	}
	relFile := relDir + "/change.md"
	got := c.resolvePOSIX(relFile)
	switch got.Kind {
	case pathMissing:
		return ChangeEntry{
			Dir:     dirName,
			ID:      id,
			Path:    relFile,
			State:   StateMissing,
			Summary: fmt.Sprintf("%s · 缺少 change.md 入口", dirName),
		}
	case pathUnsafe:
		return ChangeEntry{
			Dir:     dirName,
			ID:      id,
			Path:    relFile,
			State:   StateUnsafe,
			Summary: got.Why,
		}
	case pathDir:
		return ChangeEntry{
			Dir:     dirName,
			ID:      id,
			Path:    relFile,
			State:   StateUnsafe,
			Summary: "change.md 不是普通文件",
		}
	}

	data, err := c.readPhysical(got.Physical)
	if err != nil {
		return ChangeEntry{
			Dir:     dirName,
			ID:      id,
			Path:    relFile,
			State:   StateUnsafe,
			Summary: "无法安全读取 change.md：" + err.Error(),
		}
	}
	if bytes.IndexByte(data, 0) >= 0 {
		return ChangeEntry{
			Dir:     dirName,
			ID:      id,
			Path:    relFile,
			State:   StateUnsafe,
			Summary: "change.md 含有空字节",
		}
	}
	if !utf8.Valid(data) {
		return ChangeEntry{
			Dir:     dirName,
			ID:      id,
			Path:    relFile,
			State:   StateUnsafe,
			Summary: "change.md 不是有效 UTF-8 文本",
		}
	}

	updatedAt := ""
	if got.Info != nil {
		updatedAt = got.Info.ModTime().UTC().Format("2006-01-02")
	}

	title, phase, status, ok := parseChangeHeader(string(data))
	entry := ChangeEntry{
		Dir:       dirName,
		ID:        id,
		Path:      filepath.ToSlash(relFile),
		Title:     title,
		Phase:     phase,
		Status:    status,
		UpdatedAt: updatedAt,
	}
	if !ok {
		entry.State = StateUnparsed
		label := dirName
		if title != "" {
			label = title
		}
		entry.Summary = fmt.Sprintf("%s · 未命中标准“阶段 · 状态”首行", label)
		if updatedAt != "" {
			entry.Summary += fmt.Sprintf("（更新于 %s）", updatedAt)
		}
		return entry
	}
	entry.State = StateParsed
	label := title
	if label == "" {
		label = dirName
	}
	entry.Summary = fmt.Sprintf("%s · %s · %s", phase, status, label)
	if updatedAt != "" {
		entry.Summary += fmt.Sprintf("（更新于 %s）", updatedAt)
	}
	return entry
}

// parseChangeHeader deterministically reads the H1 title and the first non-empty
// status line immediately following it. It supports the standard "阶段 · 状态"
// line and the legacy "**开发阶段：X ｜ 执行状态：Y**" header without guessing
// free-form prose.
func parseChangeHeader(src string) (title, phase, status string, ok bool) {
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	titleIdx := -1
	for i, line := range lines {
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "<!--") {
			continue
		}
		if strings.HasPrefix(t, "# ") {
			title = strings.TrimSpace(strings.TrimPrefix(t, "# "))
			titleIdx = i
			break
		}
		// Non-H1 first content line cannot match the expected header layout.
		break
	}
	if titleIdx < 0 {
		return "", "", "", false
	}

	inComment := false
	for i := titleIdx + 1; i < len(lines); i++ {
		t := strings.TrimSpace(lines[i])
		if inComment {
			if strings.Contains(t, "-->") {
				inComment = false
			}
			continue
		}
		if t == "" {
			continue
		}
		if strings.HasPrefix(t, "<!--") {
			if !strings.Contains(t, "-->") {
				inComment = true
			}
			continue
		}
		if strings.HasPrefix(t, "#") {
			return title, "", "", false
		}
		p, s, matched := parseStatusLine(t)
		return title, p, s, matched
	}
	return title, "", "", false
}

func parseStatusLine(line string) (phase, status string, ok bool) {
	s := strings.TrimSpace(line)
	s = strings.Trim(s, "*_`")
	s = strings.TrimSpace(s)
	if s == "" {
		return "", "", false
	}
	// Normalize full-width separators and spaces around delimiters.
	normalized := strings.ReplaceAll(s, "｜", "|")
	normalized = strings.ReplaceAll(normalized, "\u3000", " ")

	var parts []string
	switch {
	case strings.Contains(normalized, "·"):
		parts = strings.Split(normalized, "·")
	case strings.Contains(normalized, "|"):
		parts = strings.Split(normalized, "|")
	default:
		return "", "", false
	}

	for _, raw := range parts {
		part := strings.TrimSpace(strings.Trim(raw, "*_`"))
		if part == "" {
			continue
		}
		for _, prefix := range []string{"开发阶段：", "开发阶段:", "当前阶段：", "当前阶段:", "阶段：", "阶段:"} {
			if strings.HasPrefix(part, prefix) {
				part = strings.TrimSpace(strings.TrimPrefix(part, prefix))
			}
		}
		for _, prefix := range []string{"执行状态：", "执行状态:", "当前状态：", "当前状态:", "状态：", "状态:"} {
			if strings.HasPrefix(part, prefix) {
				part = strings.TrimSpace(strings.TrimPrefix(part, prefix))
			}
		}
		if knownPhases[part] && phase == "" {
			phase = part
		}
		if knownStatuses[part] && status == "" {
			status = part
		}
	}
	if phase != "" && status != "" {
		return phase, status, true
	}
	return "", "", false
}
