package manage

import (
	"bytes"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"evospec/internal/hosts"
	"evospec/internal/platform"
	"evospec/resources"
)

type guideFile struct {
	platform.Snapshot
	block
	problem, reason string
}

const cursorHeader = "---\ndescription: EvoSpec\nalwaysApply: true\n---\n\n"

func (p *Plan) cursorRule(path string) bool {
	return path == filepath.Join(p.env.Project, ".cursor", "rules", "evospec.mdc")
}

func (p *Plan) guideBody() string {
	return filepath.Join(p.env.Project, "evospec", "guidance.md")
}

func (p *Plan) parseGuide(path string, data []byte, exists bool) (block, string) {
	b, problem := parseBlock(data, exists)
	if problem == "" && exists && path == p.guideBody() {
		if b.index || b.origin != "created" || b.start != 0 || b.end != len(data) || b.version == "" {
			problem = "OWNERSHIP_UNKNOWN"
		}
	}
	if problem == "" && b.index {
		// An index never stores a release number. Its target does.
		if body := p.guide(p.guideBody()); body.known() {
			b.version = body.version
		}
	}
	if problem == "" && exists && p.cursorRule(path) {
		if (!b.index && b.version == "") || b.origin != "created" || !bytes.Equal(resources.LF(data[:b.start]), []byte(cursorHeader)) {
			problem = "OWNERSHIP_UNKNOWN"
		}
	}
	return b, problem
}

func (p *Plan) guide(path string) *guideFile {
	if f := p.guides[path]; f != nil {
		return f
	}
	f := &guideFile{}
	p.guides[path] = f
	s, err := platform.Capture(path, false)
	f.Snapshot = s
	if err != nil {
		f.problem = "OWNERSHIP_UNKNOWN"
		f.reason = err.Error()
		return f
	}
	f.block, f.problem = p.parseGuide(path, s.Bytes(), s.Exists())
	if f.problem != "" {
		f.reason = "指引编码、边界或正文不明确，未改动原文"
		if f.problem == "VERSION_CONFLICT" {
			f.reason = "引导与本程序同号但内容不同，请核实原候选或发行来源"
		}
		if f.problem == "FORMAT_UNSUPPORTED" {
			f.reason = "本程序不认识该引导格式，请使用匹配的程序"
		}
	}
	return f
}

func (f *guideFile) known() bool {
	if f.version == "" || f.problem != "" || f.edited {
		return false
	}
	if f.index {
		return true
	}
	if f.version == resources.Version {
		return bytes.Equal(resources.LF(f.body), resources.Guide)
	}
	b := resources.BaselineFor(f.version)
	return b != nil && resources.Hash(resources.LF(f.body)) == b.Guide && checksum(f.version, f.origin, f.sep, f.body) == f.originalHash()
}

// Only use the accepted project's existing, unmodified content when adding
// a second host. A local CLI upgrade is not a project upgrade.
func (p *Plan) canAddIndex() bool {
	for _, h := range hosts.All {
		for _, path := range p.env.Guide(h).Paths {
			if hosts.ManagedText(path) {
				f := p.guide(path)
				if !f.index || !f.known() || f.version != resources.Version {
					return false
				}
			}
		}
	}
	return true
}

// An entry and the shared document must change together. Removing one
// entry never removes a document still used by a different native entry.
func (p *Plan) linkGuides() {
	if p.o.Operation == "check" {
		return
	}
	var entries []*step
	needsBody := false
	for _, s := range p.steps {
		if s.Object != "guidance" {
			continue
		}
		entries = append(entries, s)
		if p.managed[s.Path] == s && (p.guide(s.Path).index || moving(s) && s.done != "removed") {
			needsBody = true
		}
	}
	if !needsBody {
		return
	}
	path := p.guideBody()
	if p.o.Operation == "disable" {
		if f := p.guide(path); !f.Exists() && f.problem == "" {
			return
		}
		for _, h := range hosts.All {
			for _, other := range p.env.Guide(h).Paths {
				if !moving(p.managed[other]) && hosts.ManagedText(other) {
					return
				}
			}
		}
	}
	p.writeGuide("", hosts.Entry{Path: path, Budget: -1}, path)
	body := p.managed[path]
	for _, s := range entries {
		together(s, body)
	}
}

// Adoption belongs to the project. It is distinct from coverage of the
// selected host, which is shown in the individual results.
func (p *Plan) observeAdoption() {
	obs := p.report.Observations
	obs.Adoption = "not_detected"
	for _, h := range hosts.All {
		entry := p.env.Guide(h)
		if entry.Conflict != "" && obs.Adoption == "not_detected" {
			obs.Adoption = "unknown"
		}
		for _, path := range entry.Paths {
			f := p.guide(path)
			if !hosts.ManagedText(path) {
				if f.problem == "OWNERSHIP_UNKNOWN" && obs.Adoption == "not_detected" {
					obs.Adoption = "unknown"
				}
				continue
			}
			obs.GuideSources = append(obs.GuideSources, path)
			if f.index {
				obs.GuideSources = append(obs.GuideSources, p.guideBody())
			}
			if !f.known() || f.index && !p.guide(p.guideBody()).known() {
				obs.Adoption = "review_required"
				continue
			}
			if obs.Adoption != "review_required" {
				obs.Adoption = "enabled"
			}
		}
	}
	obs.GuideSources = Unique(obs.GuideSources)
}

func (p *Plan) manageGuide(h string) {
	e := p.env
	entry := e.Guide(h)
	for _, w := range entry.Warnings {
		p.warn(h + " " + w)
	}
	legacy := filepath.Join(e.Project, ".claude", "rules", "evospec.md")
	var managed []string
	for _, path := range entry.Paths {
		if hosts.ManagedText(path) {
			managed = append(managed, path)
		}
	}
	if p.o.Operation == "check" {
		p.checkGuide(h, entry, managed)
		return
	}
	if p.o.Operation == "enable" {
		if h == hosts.Claude && entry.ImportRisk && entry.Imported {
			s := p.add("guidance", hosts.Project, h, entry.Path)
			s.block("GUIDANCE_IMPORT_RISK", "当前目录或导入上下文可能无法加载共享引导，未另建副本", "从根目录启动并核实", "核实已有导入和 Claude Code 的项目指引设置")
			return
		}
		if h == hosts.Claude && slices.Contains(managed, legacy) {
			p.add("guidance", hosts.Project, h, legacy).block("GUIDANCE_SHADOWED", "发现旧版 Claude Code 引导，请先用 update guidance --dry-run 预览迁移")
			return
		}
		if len(managed) > 1 || len(managed) == 1 && managed[0] != entry.Path {
			s := p.add("guidance", hosts.Project, h, strings.Join(managed, ", "))
			s.block("GUIDANCE_SHADOWED", "已有引导被遮蔽或存在多份，未重复接入", "核对加载优先级和导入关系")
			return
		}
		p.writeGuide(h, entry, entry.Path)
		return
	}
	if h == hosts.Claude && p.o.Operation == "update" && slices.Contains(managed, legacy) {
		if entry.ImportRisk || len(managed) > 1 && (len(managed) != 2 || !slices.Contains(managed, entry.Path)) {
			p.add("guidance", hosts.Project, h, legacy).block("GUIDANCE_SHADOWED", "旧规则迁移后可能无法加载，请先核实 Claude Code 对 AGENTS.md 的读取设置")
			return
		}
		p.writeGuide(h, entry, entry.Path)
		p.writeGuide(h, entry, legacy)
		together(p.managed[entry.Path], p.managed[legacy])
		return
	}
	// Update a managed but shadowed file only after its active scope has
	// been clarified. A full disable may safely remove every owned block.
	for _, path := range managed {
		if p.o.Operation == "update" && (path != entry.Path || len(managed) > 1) {
			s := p.add("guidance", hosts.Project, h, path)
			s.block("GUIDANCE_SHADOWED", "无法确定本次更新的有效入口")
			continue
		}
		p.writeGuide(h, entry, path)
	}
	if len(managed) == 0 && (entry.Conflict != "" || p.guide(entry.Path).problem != "") {
		s := p.add("guidance", hosts.Project, h, entry.Path)
		s.block("GUIDANCE_AMBIGUOUS", "无法完整确认引导位置或文件状态，请核实原件及加载配置")
	}
}

func (p *Plan) checkGuide(h string, entry hosts.Entry, managed []string) {
	paths := Unique(append([]string{entry.Path}, managed...))
	for _, path := range paths {
		f := p.guide(path)
		s := p.add("guidance", hosts.Project, h, path)
		s.State = "missing"
		s.Summary = "未发现有效引导"
		s.Version = f.version
		switch {
		case f.problem != "":
			s.State = "conflict"
			s.Summary = f.reason
		case entry.Conflict != "":
			s.State = "unknown"
			s.Summary = entry.Conflict
		case path != entry.Path:
			s.State = "shadowed"
			s.Summary = "存在受管区块，但可能被其他文件遮蔽"
		case h == hosts.Claude && entry.ImportRisk && f.version != "":
			s.State = "import_risk"
			s.Summary = "Claude Code 可能未加载 AGENTS.md，请核实当前会话"
		case f.edited:
			s.State = "modified"
			s.Summary = "引导经过人工修改，确认差异后再更新或停用"
		case f.version != "" && !f.known():
			s.State = "unknown"
			s.Summary = "正文来源待核实，建议用对应版本检查"
		case f.version != "" && entry.Budget >= 0 && int64(len(f.Bytes())) > entry.Budget:
			s.State = "truncation"
			s.Summary = budgetMessage(len(f.Bytes()), entry.Budget)
		case f.index && !p.guide(p.guideBody()).known():
			body := p.guide(p.guideBody())
			s.Version = body.version
			s.State = "incomplete"
			s.Summary = "缺少 evospec/guidance.md，可用 update guidance 恢复"
			if body.edited {
				s.State = "modified"
				s.Summary = "evospec/guidance.md 已被修改，请核对差异后再决定是否更新"
				if p.o.Diff {
					s.Diff = diff(body.body, resources.Guide)
				}
			} else if body.problem != "" || body.Exists() {
				s.State = "conflict"
				s.Summary = "无法确认 evospec/guidance.md 的归属或版本，请先核实原件"
			}
		case f.version != "":
			s.State = "complete"
			s.Summary = "已部署完整项目引导，会话加载待核实"
			if f.index {
				s.Summary = "已部署完整索引及 evospec/guidance.md，会话加载待核实"
			}
		}
		if len(managed) > 1 {
			p.warn(h + " 发现多份引导，需核实是否重复或被遮蔽")
		}
		if p.o.Diff && f.edited {
			target := resources.Index
			if !f.index {
				target = resources.Guide
			}
			s.Diff = diff(f.body, target)
		}
	}
}

func budgetMessage(size int, budget int64) string {
	return fmt.Sprintf("按当前入口估算需 %d 字节，根指引可用 %d 字节，可能截断。请先核实配置或精简原文", size, budget)
}

func (p *Plan) writeGuide(h string, entry hosts.Entry, path string) {
	if previous := p.managed[path]; previous != nil {
		if !strings.Contains(previous.Host, h) {
			previous.Host += "," + h
		}
		return
	}
	s := p.add("guidance", hosts.Project, h, path)
	p.managed[path] = s
	f := p.guide(path)
	op := p.o.Operation
	full := path == p.guideBody()
	migrate := op == "update" && path == filepath.Join(p.env.Project, ".claude", "rules", "evospec.md")
	remove := op == "disable" || migrate
	s.Version = f.version
	s.installed = f.version
	if f.problem != "" {
		s.block(f.problem, f.reason)
		return
	}
	if h == hosts.Claude && path != filepath.Join(p.env.Project, "AGENTS.md") && !remove && f.version == "" {
		s.block("GUIDANCE_AMBIGUOUS", "创建 AGENTS.md 可能遮蔽现有备用入口，未改写 Claude Code 的项目约定")
		return
	}
	if entry.Conflict != "" && !remove {
		s.block("GUIDANCE_AMBIGUOUS", entry.Conflict)
		return
	}

	if f.version != "" && !f.edited && !f.known() && (op == "enable" || resources.Compare(f.version, resources.Version) <= 0) {
		s.block("CONTENT_UNKNOWN", "无法核实 "+f.version+" 引导，保留原文", "用已验证的原版程序检查，或取得支持此版本的程序")
		return
	}
	if f.version != "" && resources.Compare(f.version, resources.Version) > 0 && op != "enable" {
		s.block("VERSION_NEWER", "保留较新版引导，请使用对应或更新版本")
		return
	}
	users := p.env.GuideUsers(path)
	shared := len(users) > 1
	if op == "update" && path == filepath.Join(p.env.Project, "AGENTS.md") &&
		len(p.o.Hosts) > 0 && !slices.Contains(p.o.Hosts, hosts.Claude) &&
		hosts.ManagedText(filepath.Join(p.env.Project, ".claude", "rules", "evospec.md")) {
		s.block("GUIDANCE_DUPLICATE", "项目仍有旧版 Claude Code 引导，请一并选择 claude-code 迁移，避免重复加载")
		return
	}
	if shared && op == "enable" && f.version == "" {
		for _, consumer := range users {
			for _, other := range p.env.Guide(consumer).Paths {
				if other != path && hosts.ManagedText(other) {
					s.block("GUIDANCE_DUPLICATE", "写入共享入口会重复引入 "+consumer+" 引导", "核实原导入，保留一个有效入口")
					return
				}
			}
		}
	}
	if remove && !migrate && p.protectShared(s, users) {
		return
	}
	version, body := resources.Version, resources.Index
	if full {
		body = resources.Guide
	}
	switch op {
	case "disable":
		version = ""
		body = nil
		s.done = "removed"
		s.Summary = "移除受管引导，保留用户正文、Skill 和项目知识"
		p.warn("已有对话可能保留旧引导，必要时开启新会话")
	case "update":
		s.done = "updated"
		s.Summary = "更新项目索引"
		if full {
			s.Summary = "更新完整指引到 " + version
		}
		if migrate {
			body = nil
			s.done = "removed"
			s.Summary = "移除旧版 Claude Code 受管区块，改用共享索引"
		}
	case "enable":
		if f.edited {
			s.block("GUIDANCE_MODIFIED", "受管正文经过人工修改，已沿用原件并保留差异", "用 check guidance --diff 核实", "确认后单独更新")
			return
		}
		if f.version != "" {
			version = f.version
			body = f.body
		} else if !full && !p.canAddIndex() {
			s.block("GUIDANCE_CONFLICT", "项目已有旧版或定制引导，请核实后使用 update guidance")
			return
		}
		if p.o.TargetVersion != "" && version != p.o.TargetVersion {
			s.block("VERSION_CONFLICT", "项目已采用 "+version+"，接入不会隐式升级", "由团队确认后运行 update guidance")
			return
		}
		s.done = "created"
		s.Summary = "新建简短的 EvoSpec 索引"
		if full {
			s.Summary = "安装完整协作指引及版本信息"
		}
		if f.Exists() {
			s.done = "updated"
			s.Summary = "保留原文并追加简短的 EvoSpec 索引"
		}
	}
	next := f.replace(f.Bytes(), version, body)
	if !remove && !f.Exists() && p.cursorRule(path) {
		next = append([]byte(cursorHeader), next...)
	}
	if !remove && entry.Budget >= 0 && int64(len(next)) > entry.Budget {
		s.block("GUIDANCE_BUDGET", budgetMessage(len(next), entry.Budget), "保留原件，核实指引预算后重试")
		return
	}
	if bytes.Equal(next, f.Bytes()) {
		s.Summary = "已有适用引导，无需改动"
		s.State = "complete"
		s.before = f.Snapshot.Recheck
		return
	}
	if !remove {
		if op == "update" && shared && len(p.o.Hosts) > 0 {
			p.warn("更新将作用于 " + hosts.CSV(users) + " 可共用的项目引导 " + path)
		}
		checked, c := p.parseGuide(path, next, true)
		if c != "" || checked.edited || !checked.index && checked.version != version {
			s.block("GUIDANCE_AMBIGUOUS", "无法验证生成后的受管边界")
			return
		}
		s.Version = version
	}
	if p.o.Diff {
		s.Diff = diff(f.body, body)
	}
	if f.edited {
		action := "replace-guidance"
		if op == "disable" {
			action = "remove-guidance"
		}
		p.requireChoice(s, action, "GUIDANCE_MODIFIED", "受管正文经过人工修改，操作会移除这些改动。用 --dry-run --diff 比较现场与目标内容",
			[]any{users, p.env.Project, f.origin, f.version, resources.Hash(f.Bytes()[f.start:f.end]), resources.Hash(body), version, shared, entry.Path})
		if s.issue != nil {
			return
		}
	}
	drop := func(data []byte) bool {
		empty := len(data) == 0 || p.cursorRule(path) && bytes.Equal(resources.LF(data), []byte(cursorHeader))
		return remove && f.origin == "created" && (!f.edited || full || migrate) && empty
	}
	if drop(next) {
		s.writes = []platform.Change{platform.Drop(f.Snapshot)}
	} else {
		s.writes = []platform.Change{platform.Put(f.Snapshot, next, 0644)}
	}
	if full {
		return
	}
	s.before = func() error {
		current := p.env.Guide(h)
		if current.Path != entry.Path || current.Conflict != entry.Conflict || current.Budget != entry.Budget || current.ImportRisk != entry.ImportRisk ||
			!slices.Equal(users, p.env.GuideUsers(path)) {
			return platform.ErrChanged
		}
		if f.version != "" {
			latest, err := platform.Capture(path, false)
			if err != nil {
				return err
			}
			if !latest.Same(f.Snapshot) {
				// Rebase a confirmed edit onto an unchanged managed region.
				b, problem := p.parseGuide(path, latest.Bytes(), latest.Exists())
				if problem != "" || b.version == "" || !bytes.Equal(f.Bytes()[f.start:f.end], latest.Bytes()[b.start:b.end]) {
					return platform.ErrChanged
				}
				rebased := b.replace(latest.Bytes(), version, body)
				if !remove && current.Budget >= 0 && int64(len(rebased)) > current.Budget {
					return platform.ErrChanged
				}
				if drop(rebased) {
					s.writes[0] = platform.Drop(latest)
				} else {
					s.writes[0] = platform.Put(latest, rebased, 0644)
				}
			}
		}
		return nil
	}
}

// Display only the changed part of the managed body. No project prefix,
// unrelated configuration or other instructions are included.
func diff(a, b []byte) string {
	old, now := strings.Split(string(resources.LF(a)), "\n"), strings.Split(string(resources.LF(b)), "\n")
	for len(old) > 0 && len(now) > 0 && old[0] == now[0] {
		old = old[1:]
		now = now[1:]
	}
	for len(old) > 0 && len(now) > 0 && old[len(old)-1] == now[len(now)-1] {
		old = old[:len(old)-1]
		now = now[:len(now)-1]
	}
	var lines []string
	for _, v := range old {
		if v != "" {
			lines = append(lines, "- "+v)
		}
	}
	for _, v := range now {
		if v != "" {
			lines = append(lines, "+ "+v)
		}
	}
	return strings.Join(lines, "\n")
}
