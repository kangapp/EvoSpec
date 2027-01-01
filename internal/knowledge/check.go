// Package knowledge performs a read-only static inspection of a project's
// evospec/ records. It never writes files and does not import management code.
package knowledge

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path"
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
	root     *os.Root
	findings []Finding
	warnings []string
	files    int
	headings map[string]map[string]bool
	visited  map[string]bool
}

var (
	decisionHeading = regexp.MustCompile(`^### (D-\d{4})\b`)
	changeDir       = regexp.MustCompile(`^(\d{4})-`)
	archiveDir      = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}-(\d{4})-`)
	standardID      = regexp.MustCompile(`^[A-Z][A-Z0-9]*(?:-[A-Z0-9]+)+$`)
	tableRow        = regexp.MustCompile(`^\s*\|([^|]*)\|`)
	boldLead        = regexp.MustCompile(`\*\*([A-Z][A-Z0-9]*(?:-[A-Z0-9]+)+)`)
)

// Check inspects projectRoot/evospec without following links outside the root.
func Check(projectRoot string) (Report, error) {
	root, err := os.OpenRoot(projectRoot)
	if err != nil {
		return Report{}, err
	}
	defer root.Close()

	c := &checker{
		root:     root,
		headings: map[string]map[string]bool{},
		visited:  map[string]bool{},
	}

	info, err := root.Lstat("evospec")
	if err != nil {
		if os.IsNotExist(err) {
			return Report{Empty: true, Summary: "未发现 evospec/ 项目知识目录"}, nil
		}
		return Report{}, err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		if escaped, why := c.symlinkEscapes("evospec"); escaped {
			c.addFinding("evospec", 0, StateUnsafe, why)
			return c.report(), nil
		}
	}
	if !c.isDir("evospec") {
		c.addFinding("evospec", 0, StateUnsafe, "evospec 不是可安全遍历的目录")
		return c.report(), nil
	}

	onlyGuidance, err := c.onlyGuidance()
	if err != nil {
		return Report{}, err
	}
	if onlyGuidance {
		return Report{Empty: true, Summary: "未发现项目知识资料，仅检测到项目引导"}, nil
	}

	if err := c.walk("evospec"); err != nil {
		return Report{}, err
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
	return Report{Files: c.files, Findings: c.findings, Warnings: c.warnings, Summary: summary}
}

func (c *checker) addFinding(rel string, line int, state, summary string) {
	path := filepath.ToSlash(rel)
	if line > 0 {
		path = fmt.Sprintf("%s:%d", path, line)
	}
	c.findings = append(c.findings, Finding{Path: path, State: state, Summary: summary})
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
	if c.visited[rel] {
		return nil
	}
	c.visited[rel] = true

	info, err := c.root.Lstat(rel)
	if err != nil {
		c.addFinding(rel, 0, StateUnsafe, "无法读取路径："+err.Error())
		return nil
	}
	mode := info.Mode()
	if mode&os.ModeSymlink != 0 {
		escaped, why := c.symlinkEscapes(rel)
		if escaped {
			c.addFinding(rel, 0, StateUnsafe, why)
			return nil
		}
		targetInfo, err := c.root.Stat(rel)
		if err != nil {
			c.addFinding(rel, 0, StateUnsafe, "符号链接无法在项目根内解析")
			return nil
		}
		if targetInfo.IsDir() {
			resolved, err := c.resolvedRel(rel)
			if err != nil {
				c.addFinding(rel, 0, StateUnsafe, "符号链接无法在项目根内解析")
				return nil
			}
			return c.walk(resolved)
		}
		if !targetInfo.Mode().IsRegular() {
			c.addFinding(rel, 0, StateUnsafe, "符号链接指向非普通文件")
			return nil
		}
		return c.inspectFile(rel, targetInfo)
	}
	if mode.IsDir() {
		entries, err := c.readDir(rel)
		if err != nil {
			c.addFinding(rel, 0, StateUnsafe, "无法列出目录："+err.Error())
			return nil
		}
		for _, e := range entries {
			child := path.Join(rel, e.Name())
			if err := c.walk(child); err != nil {
				return err
			}
		}
		return nil
	}
	if !mode.IsRegular() {
		c.addFinding(rel, 0, StateUnsafe, "特殊文件，不是普通文件或目录")
		return nil
	}
	return c.inspectFile(rel, info)
}

func (c *checker) inspectFile(rel string, info fs.FileInfo) error {
	if !strings.EqualFold(filepath.Ext(rel), ".md") {
		return nil
	}
	data, err := c.root.ReadFile(rel)
	if err != nil {
		c.addFinding(rel, 0, StateUnsafe, "无法读取文件："+err.Error())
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
		if escapedLink, why := c.pathEscapes(resolved); escapedLink {
			c.addFinding(rel, link.Line, StateUnsafe, why)
			continue
		}
		info, err := c.root.Stat(resolved)
		if err != nil {
			c.addBroken(rel, link.Line, archive, "断链："+link.Target)
			continue
		}
		if frag == "" || !strings.EqualFold(filepath.Ext(resolved), ".md") {
			continue
		}
		if !info.Mode().IsRegular() {
			c.addBroken(rel, link.Line, archive, "锚点目标不是 Markdown 文件："+link.Target)
			continue
		}
		slugs, err := c.fileSlugs(resolved)
		if err != nil {
			c.addFinding(resolved, 0, StateUnsafe, "无法读取锚点目标："+err.Error())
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
	base := path.Dir(filepath.ToSlash(fromFile))
	joined := path.Clean(path.Join(base, filepath.ToSlash(targetPath)))
	if joined == ".." || strings.HasPrefix(joined, "../") {
		return "", true
	}
	return joined, false
}

func (c *checker) fileSlugs(rel string) (map[string]bool, error) {
	rel = filepath.ToSlash(rel)
	if slugs, ok := c.headings[rel]; ok {
		return slugs, nil
	}
	data, err := c.root.ReadFile(rel)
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
	_ = c.walkFiles("evospec/specs", func(rel string) {
		if filepath.Base(rel) != "acceptance.md" {
			return
		}
		slash := filepath.ToSlash(rel)
		if strings.Contains(slash, "/changes/") || strings.Contains(slash, "/archive/") {
			return
		}
		data, err := c.readText(rel)
		if err != nil {
			return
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
				loc := fmt.Sprintf("%s:%d", slash, i+1)
				defs[id] = append(defs[id], loc)
			}
			offset += len(line) + 1
		}
	})
	for id, locs := range defs {
		if len(locs) < 2 {
			continue
		}
		sort.Strings(locs)
		for _, loc := range locs[1:] {
			rel, line := splitLoc(loc)
			c.addFinding(rel, line, StateCollision, "长期验收标准编号重复："+id)
		}
	}
}

func definitionIDs(line string) []string {
	var ids []string
	if m := tableRow.FindStringSubmatch(line); m != nil {
		cell := strings.TrimSpace(m[1])
		if standardID.MatchString(cell) {
			ids = append(ids, cell)
		}
	}
	for _, m := range boldLead.FindAllStringSubmatch(line, -1) {
		if standardID.MatchString(m[1]) {
			ids = append(ids, m[1])
		}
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

func (c *checker) walkFiles(rel string, fn func(string)) error {
	info, err := c.root.Lstat(rel)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		if escaped, _ := c.symlinkEscapes(rel); escaped {
			return nil
		}
		info, err = c.root.Stat(rel)
		if err != nil {
			return err
		}
	}
	if info.IsDir() {
		entries, err := c.readDir(rel)
		if err != nil {
			return err
		}
		for _, e := range entries {
			_ = c.walkFiles(path.Join(filepath.ToSlash(rel), e.Name()), fn)
		}
		return nil
	}
	if info.Mode().IsRegular() {
		fn(filepath.ToSlash(rel))
	}
	return nil
}

func (c *checker) readDir(rel string) ([]fs.DirEntry, error) {
	f, err := c.root.Open(rel)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return f.ReadDir(-1)
}

func (c *checker) isDir(rel string) bool {
	info, err := c.root.Stat(rel)
	return err == nil && info.IsDir()
}

func (c *checker) readText(rel string) (string, error) {
	data, err := c.root.ReadFile(rel)
	if err != nil {
		return "", err
	}
	if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
		return "", fmt.Errorf("unsafe text")
	}
	return string(data), nil
}

func (c *checker) symlinkEscapes(rel string) (bool, string) {
	target, err := c.root.Readlink(rel)
	if err != nil {
		return true, "无法读取符号链接"
	}
	if filepath.IsAbs(target) {
		return true, "符号链接指向绝对路径，可能逃逸项目根"
	}
	resolved, escaped := resolveLink(rel, target)
	if escaped {
		return true, "符号链接指向项目根之外"
	}
	if _, err := c.root.Lstat(resolved); err != nil {
		// The link may still resolve through Root.Stat if intermediate links stay inside.
		if _, err := c.root.Stat(rel); err != nil {
			return true, "符号链接指向项目根之外或无法解析"
		}
	}
	if _, err := c.root.Stat(rel); err != nil {
		return true, "符号链接指向项目根之外或无法解析"
	}
	return false, ""
}

func (c *checker) pathEscapes(rel string) (bool, string) {
	rel = filepath.ToSlash(rel)
	parts := strings.Split(rel, "/")
	cur := ""
	for _, part := range parts {
		if part == "" || part == "." {
			continue
		}
		if cur == "" {
			cur = part
		} else {
			cur += "/" + part
		}
		info, err := c.root.Lstat(cur)
		if err != nil {
			return false, ""
		}
		if info.Mode()&os.ModeSymlink != 0 {
			if escaped, why := c.symlinkEscapes(cur); escaped {
				return true, why
			}
		}
	}
	return false, ""
}

func (c *checker) resolvedRel(rel string) (string, error) {
	target, err := c.root.Readlink(rel)
	if err != nil {
		return "", err
	}
	resolved, escaped := resolveLink(rel, target)
	if escaped {
		return "", fmt.Errorf("escape")
	}
	return resolved, nil
}

func splitLoc(loc string) (string, int) {
	i := strings.LastIndex(loc, ":")
	if i < 0 {
		return loc, 0
	}
	var line int
	fmt.Sscanf(loc[i+1:], "%d", &line)
	return loc[:i], line
}
