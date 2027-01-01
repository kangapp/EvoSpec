// Package knowledge performs a read-only static inspection of a project's
// evospec/ records. It never writes files and does not import management code.
package knowledge

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

const (
	StateBroken    = "broken"
	StateCollision = "collision"
	StateUnsafe    = "unsafe"
)

// Finding is one blocking knowledge defect.
type Finding struct {
	Path    string
	State   string
	Summary string
}

// Report is the scanner outcome before CLI conversion.
type Report struct {
	Files    int
	Findings []Finding
	Warnings []string
	Summary  string
	Empty    bool
}

type checker struct {
	root       *os.Root
	findings   []Finding
	warnings   []string
	files      int
	headings   map[string]map[string]bool
	visited    map[string]bool
	ancestors  map[string]bool
	unsafePath map[string]bool
	acceptance []string
	seenAccept map[string]bool
	onlyGuide  bool
}

var (
	decisionHeading = regexp.MustCompile(`^### (D-\d{4})\b`)
	changeDir       = regexp.MustCompile(`^(\d{4})-`)
	archiveDir      = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}-(\d{4})-`)
	standardID      = regexp.MustCompile(`^[A-Z][A-Z0-9]*(?:-[A-Z0-9]+)+$`)
	tableRow        = regexp.MustCompile(`^\s*\|([^|]*)\|`)
	headingID       = regexp.MustCompile(`^#{1,6}\s+([A-Z][A-Z0-9]*(?:-[A-Z0-9]+)+)\b`)
	listBoldID      = regexp.MustCompile(`^\s*[-*+]\s+\*\*([A-Z][A-Z0-9]*(?:-[A-Z0-9]+)+)`)
)

// Check inspects projectRoot/evospec without following links outside the root.
func Check(projectRoot string) (Report, error) {
	root, err := os.OpenRoot(projectRoot)
	if err != nil {
		return Report{}, err
	}
	defer root.Close()

	c := &checker{
		root:       root,
		headings:   map[string]map[string]bool{},
		visited:    map[string]bool{},
		ancestors:  map[string]bool{},
		unsafePath: map[string]bool{},
		seenAccept: map[string]bool{},
	}

	got := c.resolvePOSIX("evospec")
	if got.Kind == pathMissing {
		return Report{Empty: true, Summary: "未发现 evospec/ 项目知识目录"}, nil
	}
	if got.Kind == pathUnsafe {
		c.addFinding("evospec", 0, StateUnsafe, got.Why)
		return c.report(), nil
	}
	if got.Kind != pathDir {
		c.addFinding("evospec", 0, StateUnsafe, "evospec 不是可安全遍历的目录")
		return c.report(), nil
	}

	onlyGuidance, err := c.onlyGuidance()
	if err != nil {
		return Report{}, err
	}
	c.onlyGuide = onlyGuidance

	if err := c.walk("evospec"); err != nil {
		return Report{}, err
	}
	if onlyGuidance {
		if len(c.findings) > 0 {
			return c.report(), nil
		}
		return Report{Empty: true, Summary: "未发现项目知识资料，仅检测到项目引导"}, nil
	}

	c.checkAcceptanceIDs()
	c.checkDecisionIDs()
	c.checkChangeNumbers()
	c.checkArchiveDevlog()
	return c.report(), nil
}

func (c *checker) report() Report {
	sort.Slice(c.findings, func(i, j int) bool {
		if c.findings[i].Path != c.findings[j].Path {
			return c.findings[i].Path < c.findings[j].Path
		}
		return c.findings[i].Summary < c.findings[j].Summary
	})
	sort.Strings(c.warnings)
	summary := fmt.Sprintf("已检查 %d 份知识文件，未发现断链、编号冲突或安全异常", c.files)
	if len(c.findings) == 0 && len(c.warnings) > 0 {
		summary = fmt.Sprintf("已检查 %d 份知识文件，未发现现行断链、编号冲突或安全异常（另有 %d 条提示）", c.files, len(c.warnings))
	}
	return Report{Files: c.files, Findings: c.findings, Warnings: c.warnings, Summary: summary}
}

func (c *checker) addFinding(rel string, line int, state, summary string) {
	path := filepath.ToSlash(rel)
	if line > 0 {
		path = fmt.Sprintf("%s:%d", path, line)
	}
	c.findings = append(c.findings, Finding{Path: path, State: state, Summary: summary})
	c.unsafePath[filepath.ToSlash(rel)] = state == StateUnsafe || c.unsafePath[filepath.ToSlash(rel)]
}

func (c *checker) addBroken(rel string, line int, archive bool, summary string) {
	if archive {
		loc := filepath.ToSlash(rel)
		if line > 0 {
			loc = fmt.Sprintf("%s:%d", loc, line)
		}
		c.warnings = append(c.warnings, loc+" "+summary)
		return
	}
	c.addFinding(rel, line, StateBroken, summary)
}

func inArchive(rel string) bool {
	rel = filepath.ToSlash(rel)
	return rel == "evospec/archive" || strings.HasPrefix(rel, "evospec/archive/")
}

func (c *checker) onlyGuidance() (bool, error) {
	entries, err := c.readDir("evospec")
	if err != nil {
		return false, err
	}
	if len(entries) == 0 {
		return false, nil
	}
	for _, e := range entries {
		if e.Name() != "guidance.md" {
			return false, nil
		}
	}
	return true, nil
}

func (c *checker) walk(rel string) error {
	rel = filepath.ToSlash(rel)
	got := c.resolvePOSIX(rel)
	switch got.Kind {
	case pathMissing:
		c.addFinding(rel, 0, StateUnsafe, "无法读取路径")
		return nil
	case pathUnsafe:
		c.addFinding(rel, 0, StateUnsafe, got.Why)
		return nil
	case pathRegular:
		if !strings.EqualFold(filepath.Ext(rel), ".md") {
			return nil
		}
		key := visitKey(got.Physical, logicalRole(rel))
		if c.visited[key] {
			return nil
		}
		c.visited[key] = true
		return c.inspectFile(rel, got.Physical)
	case pathDir:
		if c.ancestors[got.Physical] {
			c.addFinding(rel, 0, StateUnsafe, "目录符号链接形成循环")
			return nil
		}
		key := visitKey(got.Physical, logicalRole(rel))
		if c.visited[key] {
			return nil
		}
		c.visited[key] = true
		c.ancestors[got.Physical] = true
		defer delete(c.ancestors, got.Physical)
		entries, err := c.readDir(rel)
		if err != nil {
			c.addFinding(rel, 0, StateUnsafe, "无法列出目录："+err.Error())
			return nil
		}
		for _, e := range entries {
			child := rel + "/" + e.Name()
			if err := c.walk(child); err != nil {
				return err
			}
		}
		return nil
	default:
		c.addFinding(rel, 0, StateUnsafe, "特殊文件，不是普通文件或目录")
		return nil
	}
}

func visitKey(physical, role string) string {
	return role + "\x00" + physical
}

func logicalRole(rel string) string {
	rel = filepath.ToSlash(rel)
	if rel == "evospec/specs" || strings.HasPrefix(rel, "evospec/specs/") {
		return "specs"
	}
	if rel == "evospec/archive" || strings.HasPrefix(rel, "evospec/archive/") {
		return "archive"
	}
	return "other"
}

func (c *checker) inspectFile(rel, physical string) error {
	if !strings.EqualFold(filepath.Ext(rel), ".md") {
		return nil
	}
	data, err := c.readRegular(rel)
	if err != nil {
		c.addFinding(rel, 0, StateUnsafe, "无法安全读取文件："+err.Error())
		return nil
	}
	if c.onlyGuide {
		if bytes.IndexByte(data, 0) >= 0 {
			c.addFinding(rel, 0, StateUnsafe, "文件含有空字节")
			return nil
		}
		if !utf8.Valid(data) {
			c.addFinding(rel, 0, StateUnsafe, "文件不是有效 UTF-8 文本")
		}
		return nil
	}
	c.files++
	if bytes.IndexByte(data, 0) >= 0 {
		c.addFinding(rel, 0, StateUnsafe, "文件含有空字节")
		return nil
	}
	if !utf8.Valid(data) {
		c.addFinding(rel, 0, StateUnsafe, "文件不是有效 UTF-8 文本")
		return nil
	}
	slash := filepath.ToSlash(rel)
	if filepath.Base(slash) == "acceptance.md" && strings.HasPrefix(slash, "evospec/specs/") && strings.EqualFold(filepath.Ext(slash), ".md") && !strings.Contains(slash, "/changes/") && !strings.Contains(slash, "/archive/") {
		if !c.seenAccept[physical] {
			c.seenAccept[physical] = true
			c.acceptance = append(c.acceptance, slash)
		}
	}
	c.checkLinks(rel, string(data))
	return nil
}

func (c *checker) checkLinks(rel, src string) {
	archive := inArchive(rel)
	for _, link := range extractLinks(src) {
		targetPath, frag, external := splitTarget(link.Target)
		if external {
			continue
		}
		resolved, escaped := resolveLink(rel, targetPath)
		if escaped {
			c.addFinding(rel, link.Line, StateUnsafe, "相对链接指向项目根之外："+link.Target)
			continue
		}
		if resolved == "" {
			resolved = rel
		}
		got := c.resolvePOSIX(resolved)
		kind, why := got.Kind, got.Why
		switch kind {
		case pathUnsafe:
			c.addFinding(rel, link.Line, StateUnsafe, why)
			continue
		case pathMissing:
			c.addBroken(rel, link.Line, archive, "断链："+link.Target)
			continue
		}
		if frag == "" || !strings.EqualFold(filepath.Ext(got.Physical), ".md") {
			continue
		}
		if kind != pathRegular {
			c.addBroken(rel, link.Line, archive, "锚点目标不是 Markdown 文件："+link.Target)
			continue
		}
		slugs, err := c.fileSlugs(got.Physical)
		if err != nil {
			c.addFinding(rel, link.Line, StateUnsafe, "无法读取锚点目标："+err.Error())
			continue
		}
		if !slugs[frag] && !slugs[gfmSlug(frag)] {
			c.addBroken(rel, link.Line, archive, "失效锚点："+link.Target)
		}
	}
}

func resolveLink(fromFile, targetPath string) (string, bool) {
	if targetPath == "" {
		return filepath.ToSlash(fromFile), false
	}
	if filepath.IsAbs(targetPath) || strings.HasPrefix(targetPath, "/") {
		return "", true
	}
	return logicalJoin(parentLogical(fromFile), targetPath), false
}

func (c *checker) fileSlugs(rel string) (map[string]bool, error) {
	rel = filepath.ToSlash(rel)
	if slugs, ok := c.headings[rel]; ok {
		return slugs, nil
	}
	data, err := c.readRegular(rel)
	if err != nil {
		return nil, err
	}
	if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
		return map[string]bool{}, nil
	}
	slugs := headingSlugs(string(data))
	c.headings[rel] = slugs
	return slugs, nil
}

func (c *checker) checkAcceptanceIDs() {
	defs := map[string][]string{}
	seenFile := map[string]bool{}
	for _, rel := range c.acceptance {
		if seenFile[rel] {
			continue
		}
		seenFile[rel] = true
		data, err := c.readText(rel)
		if err != nil {
			continue
		}
		mask := maskIgnored(data)
		lines := strings.Split(data, "\n")
		offset := 0
		for i, line := range lines {
			if offset < len(mask) && mask[offset] {
				offset += len(line) + 1
				continue
			}
			for _, id := range definitionIDs(line) {
				loc := fmt.Sprintf("%s:%d", rel, i+1)
				defs[id] = append(defs[id], loc)
			}
			offset += len(line) + 1
		}
	}
	for id, locs := range defs {
		if len(locs) < 2 {
			continue
		}
		sort.Strings(locs)
		uniq := locs[:0]
		prev := ""
		for _, loc := range locs {
			if loc == prev {
				continue
			}
			uniq = append(uniq, loc)
			prev = loc
		}
		if len(uniq) < 2 {
			continue
		}
		for _, loc := range uniq[1:] {
			rel, line := splitLoc(loc)
			c.addFinding(rel, line, StateCollision, "长期验收标准编号重复："+id)
		}
	}
}

func definitionIDs(line string) []string {
	var ids []string
	seen := map[string]bool{}
	add := func(id string) {
		if standardID.MatchString(id) && !seen[id] {
			ids = append(ids, id)
			seen[id] = true
		}
	}
	if m := tableRow.FindStringSubmatch(line); m != nil {
		add(strings.TrimSpace(m[1]))
	}
	if m := headingID.FindStringSubmatch(strings.TrimRight(line, "\r")); m != nil {
		add(m[1])
	}
	if m := listBoldID.FindStringSubmatch(line); m != nil {
		add(m[1])
	}
	return ids
}

func (c *checker) checkDecisionIDs() {
	data, err := c.readText("evospec/decision.md")
	if err != nil {
		return
	}
	seen := map[string]int{}
	mask := maskIgnored(data)
	lines := strings.Split(data, "\n")
	offset := 0
	for i, line := range lines {
		if offset < len(mask) && mask[offset] {
			offset += len(line) + 1
			continue
		}
		if m := decisionHeading.FindStringSubmatch(strings.TrimRight(line, "\r")); m != nil {
			id := m[1]
			if prev, ok := seen[id]; ok {
				c.addFinding("evospec/decision.md", i+1, StateCollision, fmt.Sprintf("决策编号重复：%s（首次定义于第 %d 行）", id, prev))
			} else {
				seen[id] = i + 1
			}
		}
		offset += len(line) + 1
	}
}

func (c *checker) checkChangeNumbers() {
	counts := map[string][]string{}
	collect := func(dir string, pattern *regexp.Regexp) {
		if !c.safeDir(dir) {
			return
		}
		entries, err := c.readDir(dir)
		if err != nil {
			return
		}
		for _, e := range entries {
			name := e.Name()
			m := pattern.FindStringSubmatch(name)
			if m == nil {
				continue
			}
			counts[m[1]] = append(counts[m[1]], dir+"/"+name)
		}
	}
	collect("evospec/changes", changeDir)
	collect("evospec/archive", archiveDir)
	var ids []string
	for id, locs := range counts {
		if len(locs) >= 2 {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	for _, id := range ids {
		locs := counts[id]
		sort.Strings(locs)
		c.warnings = append(c.warnings, fmt.Sprintf("变更编号 %s 重复出现：%s", id, strings.Join(locs, "、")))
	}
}

func (c *checker) checkArchiveDevlog() {
	devlog, err := c.readText("evospec/devlog.md")
	if err != nil {
		return
	}
	if !c.safeDir("evospec/archive") {
		return
	}
	entries, err := c.readDir("evospec/archive")
	if err != nil {
		return
	}
	var missing []string
	for _, e := range entries {
		name := e.Name()
		if !strings.Contains(devlog, "archive/"+name) {
			missing = append(missing, name)
		}
	}
	sort.Strings(missing)
	for _, name := range missing {
		c.warnings = append(c.warnings, "归档目录未在 evospec/devlog.md 中记录：archive/"+name)
	}
}

func (c *checker) readDir(rel string) ([]fs.DirEntry, error) {
	got := c.resolvePOSIX(rel)
	if got.Kind != pathDir {
		return nil, fmt.Errorf("not a safe directory")
	}
	f, err := c.openPhysicalDir(got.Physical)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return f.ReadDir(-1)
}

func (c *checker) safeDir(rel string) bool {
	return c.resolvePOSIX(rel).Kind == pathDir
}

func (c *checker) readText(rel string) (string, error) {
	data, err := c.readRegular(rel)
	if err != nil {
		return "", err
	}
	if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
		return "", fmt.Errorf("unsafe text")
	}
	return string(data), nil
}

func (c *checker) readRegular(rel string) ([]byte, error) {
	got := c.resolvePOSIX(rel)
	if got.Kind != pathRegular {
		return nil, got.err()
	}
	return c.readPhysical(got.Physical)
}

type pathKind int

const (
	pathMissing pathKind = iota
	pathRegular
	pathDir
	pathUnsafe
)

func splitLoc(loc string) (string, int) {
	i := strings.LastIndex(loc, ":")
	if i < 0 {
		return loc, 0
	}
	var line int
	fmt.Sscanf(loc[i+1:], "%d", &line)
	return loc[:i], line
}
