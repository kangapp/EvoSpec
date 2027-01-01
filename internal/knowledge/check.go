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
	root       *os.Root
	findings   []Finding
	warnings   []string
	files      int
	headings   map[string]map[string]bool
	visited    map[string]bool
	unsafePath map[string]bool
	acceptance []string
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
		unsafePath: map[string]bool{},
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
		final, targetInfo, cycle, err := c.follow(rel)
		if err != nil {
			c.addFinding(rel, 0, StateUnsafe, "符号链接无法在项目根内解析")
			return nil
		}
		if cycle {
			c.addFinding(rel, 0, StateUnsafe, "目录符号链接形成循环")
			return nil
		}
		if targetInfo.IsDir() {
			if c.visited[final] {
				c.addFinding(rel, 0, StateUnsafe, "目录符号链接形成循环")
				return nil
			}
			return c.walk(final)
		}
		if !targetInfo.Mode().IsRegular() {
			c.addFinding(rel, 0, StateUnsafe, "符号链接指向非普通文件")
			return nil
		}
		return c.inspectFile(rel)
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
	return c.inspectFile(rel)
}

func (c *checker) inspectFile(rel string) error {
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
	if filepath.Base(slash) == "acceptance.md" && strings.HasPrefix(slash, "evospec/specs/") && !strings.Contains(slash, "/changes/") && !strings.Contains(slash, "/archive/") {
		c.acceptance = append(c.acceptance, slash)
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
		kind, why := c.classifyPath(resolved)
		switch kind {
		case pathUnsafe:
			c.addFinding(rel, link.Line, StateUnsafe, why)
			continue
		case pathMissing:
			c.addBroken(rel, link.Line, archive, "断链："+link.Target)
			continue
		}
		if frag == "" || !strings.EqualFold(filepath.Ext(resolved), ".md") {
			continue
		}
		if kind != pathRegular {
			c.addBroken(rel, link.Line, archive, "锚点目标不是 Markdown 文件："+link.Target)
			continue
		}
		slugs, err := c.fileSlugs(resolved)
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
	if !c.safeDir(rel) {
		return nil, fmt.Errorf("not a safe directory")
	}
	f, err := c.root.Open(rel)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("not a directory")
	}
	return f.ReadDir(-1)
}

func (c *checker) isDir(rel string) bool {
	info, err := c.root.Stat(rel)
	return err == nil && info.IsDir()
}

func (c *checker) safeDir(rel string) bool {
	kind, _ := c.classifyPath(rel)
	return kind == pathDir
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
	kind, why := c.classifyPath(rel)
	if kind != pathRegular {
		if why == "" {
			why = "不是可安全读取的普通文件"
		}
		return nil, fmt.Errorf("%s", why)
	}
	return c.root.ReadFile(rel)
}

type pathKind int

const (
	pathMissing pathKind = iota
	pathRegular
	pathDir
	pathUnsafe
)

func (c *checker) classifyPath(rel string) (pathKind, string) {
	rel = filepath.ToSlash(rel)
	if rel == "" || rel == "." {
		rel = "."
	}
	parts := strings.Split(rel, "/")
	cur := ""
	for i, part := range parts {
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
			if os.IsNotExist(err) {
				return pathMissing, ""
			}
			return pathUnsafe, "无法读取路径：" + err.Error()
		}
		if info.Mode()&os.ModeSymlink != 0 {
			if escaped, why := c.symlinkEscapes(cur); escaped {
				return pathUnsafe, why
			}
			final, target, cycle, err := c.follow(cur)
			if err != nil {
				return pathUnsafe, "符号链接无法在项目根内解析"
			}
			if cycle {
				return pathUnsafe, "符号链接形成循环"
			}
			if i < len(parts)-1 {
				if !target.IsDir() {
					return pathMissing, ""
				}
				cur = final
				continue
			}
			if target.Mode().IsRegular() {
				return pathRegular, ""
			}
			if target.IsDir() {
				return pathDir, ""
			}
			return pathUnsafe, "符号链接指向非普通文件"
		}
		if i < len(parts)-1 {
			if !info.IsDir() {
				return pathMissing, ""
			}
			continue
		}
		if info.Mode().IsRegular() {
			return pathRegular, ""
		}
		if info.IsDir() {
			return pathDir, ""
		}
		return pathUnsafe, "特殊文件，不是普通文件或目录"
	}
	info, err := c.root.Lstat(rel)
	if err != nil {
		if os.IsNotExist(err) {
			return pathMissing, ""
		}
		return pathUnsafe, "无法读取路径：" + err.Error()
	}
	if info.IsDir() {
		return pathDir, ""
	}
	if info.Mode().IsRegular() {
		return pathRegular, ""
	}
	return pathUnsafe, "特殊文件，不是普通文件或目录"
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
	if _, err := c.root.Stat(rel); err != nil {
		if _, err := c.root.Lstat(resolved); err != nil {
			return true, "符号链接指向项目根之外或无法解析"
		}
		if _, err := c.root.Stat(rel); err != nil {
			return true, "符号链接指向项目根之外或无法解析"
		}
	}
	return false, ""
}

func (c *checker) follow(rel string) (string, fs.FileInfo, bool, error) {
	seen := map[string]bool{}
	cur := filepath.ToSlash(rel)
	for {
		if seen[cur] {
			return cur, nil, true, nil
		}
		seen[cur] = true
		info, err := c.root.Lstat(cur)
		if err != nil {
			return "", nil, false, err
		}
		if info.Mode()&os.ModeSymlink == 0 {
			return cur, info, false, nil
		}
		if escaped, _ := c.symlinkEscapes(cur); escaped {
			return "", nil, false, fmt.Errorf("escape")
		}
		next, err := c.resolvedRel(cur)
		if err != nil {
			return "", nil, false, err
		}
		cur = next
	}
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
