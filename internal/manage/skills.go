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

type skillSet struct {
	path, version, problem, reason string
	count                          int
	dirs                           []platform.Snapshot
	record                         platform.Snapshot
	selected                       Selection
}

func (set *skillSet) ready() bool {
	return set.problem == "" && set.count > 0 && set.count == len(set.selected.Skills)
}
func (set *skillSet) state() string {
	switch {
	case set.problem != "":
		return "conflict"
	case set.ready():
		return "complete"
	case len(set.selected.Skills) > 0:
		return "incomplete"
	default:
		return "missing"
	}
}
func (set *skillSet) missing() []string {
	var names []string
	for i, d := range set.dirs {
		if !d.Exists() && slices.Contains(set.selected.Skills, resources.Names[i]) {
			names = append(names, resources.Names[i])
		}
	}
	return names
}
func (set *skillSet) describe() string {
	if set.problem != "" {
		return set.reason
	}
	if len(set.selected.Skills) == 0 {
		return "未安装 Skill"
	}
	if !set.ready() {
		return fmt.Sprintf("已选%s，已部署 %d/%d 个 Skill，缺少 %s", set.selected.describe(), set.count, len(set.selected.Skills), strings.Join(set.missing(), "、"))
	}
	return set.selected.describe() + "，随附资料完整"
}

// After Inspect, the canonical manifest binds the exact set of files and
// normalized content. A listed release must match its own baseline.
func equivalent(version string, files, kit map[string][]byte) bool {
	if len(files) != len(kit) {
		return false
	}
	for path, want := range kit {
		if path == resources.ManifestFile {
			continue
		}
		if path == "SKILL.md" {
			want = bytes.Replace(resources.LF(want), []byte(" · EvoSpec "+resources.Version+"\n"), []byte(" · EvoSpec "+version+"\n"), 1)
		}
		if !bytes.Equal(resources.LF(files[path]), resources.LF(want)) {
			return false
		}
	}
	return true
}

func (p *Plan) scanSkills(dir string) *skillSet {
	if found := p.sets[dir]; found != nil {
		return found
	}
	set := &skillSet{path: dir}
	p.sets[dir] = set
	var natural []string
	for _, name := range resources.Names {
		s, err := platform.Capture(filepath.Join(dir, name), true)
		if err != nil {
			set.problem = "OWNERSHIP_UNKNOWN"
			set.reason = err.Error()
			return set
		}
		set.dirs = append(set.dirs, s)
		if !s.Exists() {
			continue
		}
		set.count++
		m, err := resources.Inspect(name, s.Files)
		if err != nil {
			if resources.ValidVersion(m.Version) {
				set.version = m.Version
			}
			set.problem = "OWNERSHIP_UNKNOWN"
			if m.Format != 0 && m.Format != 1 {
				set.problem = "FORMAT_UNSUPPORTED"
			}
			set.reason = err.Error()
			return set
		}
		known := equivalent(m.Version, s.Files, p.kit[name])
		auto := !known && equivalent(m.Version, s.Files, p.natural[name])
		if prev := resources.Previous; prev != nil && prev.Version == m.Version {
			digest := resources.Hash(resources.LF(s.Files[resources.ManifestFile]))
			known, auto = digest == prev.Skills[name], digest == prev.Natural[name]
		}
		if auto {
			natural = append(natural, name)
			known = true
		}
		if !known {
			set.version = m.Version
			if resources.Compare(m.Version, resources.Version) > 0 {
				set.problem = "VERSION_NEWER"
				set.reason = name + " 声明了较新版本 " + m.Version + "，请用对应程序核实"
				return set
			}
			if m.Version == resources.Version {
				set.problem = "VERSION_CONFLICT"
				set.reason = name + " 与本程序同号但内容不同，请核实原候选或发行来源"
				return set
			}
			set.problem = "CONTENT_UNKNOWN"
			set.reason = name + " 的 " + m.Version + " 内容与已知发行物不同，请用已验证的原程序检查或取得支持此版本的程序"
			return set
		}
		if set.version != "" && set.version != m.Version {
			set.problem = "VERSION_CONFLICT"
			set.reason = "同一组 Skill 版本不一致"
			return set
		}
		set.version = m.Version
	}
	if err := set.readSelection(); err != nil {
		set.problem, set.reason = "SELECTION_CONFLICT", err.Error()
		return set
	}
	for i, d := range set.dirs {
		name := resources.Names[i]
		if d.Exists() && (!slices.Contains(set.selected.Skills, name) ||
			slices.Contains(set.selected.AutoExplore, name) != slices.Contains(natural, name)) {
			set.problem, set.reason = "SELECTION_CONFLICT", name+" 与所选范围或使用条件不一致，请核实 "+set.record.Path
			break
		}
	}
	return set
}

func (p *Plan) cursorFound(project, user bool) bool {
	if project && hosts.ManagedText(filepath.Join(p.env.Project, ".cursor", "rules", "evospec.mdc")) {
		return true
	}
	for _, scope := range []string{hosts.User, hosts.Project} {
		if scope == hosts.Project && !project || scope == hosts.User && !user {
			continue
		}
		if p.scanSkills(p.env.Skills(hosts.Cursor, scope)).state() != "missing" {
			return true
		}
	}
	return false
}

func (p *Plan) skillStep(h, scope string, set *skillSet) *step {
	s := p.add("skills", scope, h, set.path)
	s.Version = set.version
	s.installed = set.version
	s.State = set.state()
	s.Summary = set.describe()
	if set.problem == "" && len(set.selected.Skills) > 0 {
		s.Selection = &set.selected
	}
	if set.ready() && p.o.TargetVersion != "" && set.version != p.o.TargetVersion && p.o.Operation != "update" {
		s.block("VERSION_CONFLICT", "已有不同版本，安装不会隐式升级或降级", "核实后用目标程序执行 update skills")
	}
	return s
}

// Include secondary discovery paths even when a shared installation has
// already satisfied the request. Identical complete copies need no warning.
func (p *Plan) noteCandidates(h string) {
	var first string
	modes := map[string]bool{}
	for _, scope := range []string{hosts.User, hosts.Project} {
		for _, dir := range p.env.Candidates(h, scope) {
			set := p.scanSkills(dir)
			version := set.version
			selected := set.selected
			if s := p.managed[dir]; s != nil && s.issue == nil {
				version = s.Version
				if s.TargetSelection != nil {
					selected = *s.TargetSelection
				}
			} else if !set.ready() {
				if set.state() != "missing" {
					p.warn("发现候选不完整或来源待核实，实际选用情况未知 " + dir)
				}
				continue
			}
			if first == "" {
				first = version
			} else if first != version {
				p.warn(h + " 的 Skill 候选版本不同，实际选择待宿主确认")
			}
			for _, name := range selected.Skills {
				auto := slices.Contains(selected.AutoExplore, name)
				if previous, found := modes[name]; found && previous != auto {
					p.warn(h + " 的 " + name + " 多处使用条件不同，实际选择待宿主确认")
				}
				modes[name] = auto
			}
		}
	}
}

func (p *Plan) noteNatural(h string) {
	for _, scope := range []string{hosts.User, hosts.Project} {
		for _, dir := range p.env.Candidates(h, scope) {
			set := p.scanSkills(dir)
			if set.problem != "" || !set.ready() && len(set.selected.AutoExplore) > 0 {
				p.warn("停用引导会保留现有 Skill，无法确认自然使用范围 " + dir +
					"。请先按原宿主和位置运行 check skills --scope " + scope + " 核实缺失或冲突")
			} else if len(set.selected.AutoExplore) > 0 {
				names := strings.Join(set.selected.AutoExplore, ",")
				p.warn("停用引导后仍保留自然使用设置 " + dir + "。要关闭，请按原安装来源预览 install skills，指定原宿主、--scope " + scope +
					" --skills " + names + " --auto-explore off --dry-run，核对路径一致且没有增装后再执行")
			}
		}
	}
}

func (p *Plan) noteSkills(h string) {
	for _, scope := range []string{hosts.Project, hosts.User} {
		for _, dir := range p.env.Candidates(h, scope) {
			if p.scanSkills(dir).ready() {
				return
			}
		}
	}
	p.warn(h + " 仅接入基础引导，尚未确认完整的专项能力。需要时可运行 install skills")
}

func (p *Plan) joinCursorSkills() bool {
	for _, s := range p.steps {
		if s.Object != "skills" || s.issue != nil || s.State != "complete" && len(s.writes) == 0 {
			continue
		}
		if slices.Contains(p.env.Candidates(hosts.Cursor, s.Scope), s.Path) {
			s.Host += "," + hosts.Cursor
			return true
		}
	}
	return false
}

func (p *Plan) enableSkills(h string) {
	if len(p.o.Scopes) > 0 {
		p.installSkills(h, p.o.Scopes[0], true)
		return
	}
	// A pre-existing project set, personal set or other managed discovery
	// candidate can satisfy an unscoped request. Do not add a third copy.
	var conflict *skillSet
	var conflictScope string
	for _, scope := range []string{hosts.Project, hosts.User} {
		for _, dir := range p.env.Candidates(h, scope) {
			set := p.scanSkills(dir)
			if set.ready() {
				s := p.skillStep(h, scope, set)
				if p.o.Skills != "" || p.o.AutoExplore != "" {
					if scope == hosts.Project && !p.targetSelection(set.selected, "install").equal(set.selected) {
						s.block("TARGET_REQUIRED", "自动复用不改动已有的项目 Skill", "补装个人项用 --scope user，改变团队选择用 --scope project")
						return
					}
					if dir != p.env.Skills(h, scope) && h != hosts.Cursor && !p.targetSelection(set.selected, "install").equal(set.selected) {
						s.block("TARGET_REQUIRED", "保留额外发现候选，请按原安装来源管理")
						return
					}
					p.changeSkills(s, set, "install")
				} else {
					s.Summary = "复用已有选择，" + set.describe()
				}
				return
			}
			if set.state() != "missing" && conflict == nil {
				conflict = set
				conflictScope = scope
			}
		}
	}
	if conflict != nil && (conflictScope != hosts.User || conflict.path != p.env.Skills(h, hosts.User) || conflict.problem != "") {
		s := p.skillStep(h, conflictScope, conflict)
		s.block("SKILLS_INCOMPLETE", conflict.describe()+"，未另建可能重复的副本", "核实现有候选或明确安装范围")
		return
	}
	p.installSkills(h, hosts.User, true)
}

func (p *Plan) installSkills(h, scope string, enable bool) {
	dir := p.env.Skills(h, scope)
	if h == hosts.Cursor {
		// Prefer the interoperable location on a clean installation. Respect
		// an existing native copy, including conflicts that require review.
		dir = p.env.Skills(hosts.Codex, scope)
		for _, candidate := range p.env.Candidates(h, scope) {
			if p.scanSkills(candidate).state() != "missing" {
				dir = candidate
				break
			}
		}
	}
	set := p.scanSkills(dir)
	if set.state() == "missing" && h != hosts.Cursor {
		for _, alt := range p.env.Candidates(h, scope)[1:] {
			// A nested discovery location cannot supply a whole team's root.
			if scope == hosts.Project {
				continue
			}
			other := p.scanSkills(alt)
			if other.ready() {
				s := p.skillStep(h, scope, other)
				if !p.targetSelection(other.selected, "install").equal(other.selected) {
					s.block("TARGET_REQUIRED", "保留额外发现候选，请按原安装来源管理")
				} else {
					s.Summary = "复用同范围已有候选，" + other.describe()
				}
				return
			}
			if other.state() != "missing" {
				s := p.skillStep(h, scope, other)
				s.block("OWNERSHIP_UNKNOWN", "另一候选位置需先核实，避免重复发现")
				return
			}
		}
	}
	s := p.skillStep(h, scope, set)
	p.changeSkills(s, set, "install")
	if enable && moving(s) {
		s.Summary = "启用时接入，" + s.Summary
	}
}

func (p *Plan) manageSkills(h, scope string) {
	found := false
	for i, dir := range p.env.Candidates(h, scope) {
		set := p.scanSkills(dir)
		if set.state() == "missing" {
			continue
		}
		found = true
		if p.o.Operation == "check" {
			s := p.skillStep(h, scope, set)
			if i > 0 && h != hosts.Cursor {
				s.Summary = "其他发现候选，" + s.Summary
			}
			continue
		}
		if i > 0 && h != hosts.Cursor {
			p.warn("保留额外发现候选 " + dir + "，请按原安装来源管理")
			continue
		}
		if h == hosts.Cursor && i > 0 {
			if previous := slices.IndexFunc(p.steps, func(s *step) bool { return s.Scope == scope && s.Path == dir }); previous >= 0 {
				p.steps[previous].Host += "," + h
				continue
			}
			if len(p.o.Hosts) == 0 || len(p.o.Hosts) > 1 && p.o.Operation == "update" {
				p.warn("保留未选定的共享目录，Cursor 仍可发现 " + dir)
				continue
			}
		}
		s := p.skillStep(h, scope, set)
		p.changeSkills(s, set, p.o.Operation)
	}
	if !found && p.o.Operation == "check" {
		p.skillStep(h, scope, p.scanSkills(p.env.Skills(h, scope)))
	}
	if p.o.Operation == "uninstall" && p.env.Project != "" && hosts.ManagedText(p.env.Guide(h).Path) {
		p.warn(h + " 的项目引导仍保留。要退出项目，请另行使用 disable")
	}
}

func (p *Plan) changeSkills(s *step, set *skillSet, op string) {
	if set.problem != "" {
		s.block(set.problem, set.reason, "保留原件，核实清单与人工改动")
		return
	}
	if set.version != "" && resources.Compare(set.version, resources.Version) > 0 {
		s.block("VERSION_NEWER", "已有较新版，保留现场", "使用相同或更新的可信程序")
		return
	}
	if s.issue != nil {
		return
	}
	next := p.targetSelection(set.selected, op)
	if p.o.AutoExplore == "on" && len(next.AutoExplore) == 0 {
		p.warn("此位置未选择专业探索项，未放开自然使用 " + set.path +
			"。如需增装，请按原宿主和位置预览 install skills --scope " + s.Scope + " --dry-run，用 --skills 指定所需项")
	}
	if next.equal(set.selected) && (op == "uninstall" || set.ready() && (op == "install" || set.version == resources.Version)) {
		return
	}
	if op == "install" && set.version != "" && set.version != resources.Version {
		s.block("VERSION_CONFLICT", "补装会混用不同版本", "明确更新这一范围")
		return
	}
	e := p.env
	users := e.SkillUsers(set.path, s.Scope)
	if op == "uninstall" && p.protectShared(s, users) {
		return
	}
	if s.Host == hosts.Cursor && s.Scope == hosts.User && set.path == filepath.Join(e.Home, ".claude", "skills") &&
		set.path != e.Skills(hosts.Claude, hosts.User) {
		s.block("TARGET_REQUIRED", "当前 CLAUDE_CONFIG_DIR 与共享的默认位置不同，已保留默认目录", "核实 Claude Code 配置目录后重试")
		return
	}
	if len(users) > 1 && (p.o.AutoExplore != "" || op == "update" && len(p.o.Hosts) > 0) {
		p.warn("选择将作用于 " + hosts.CSV(users) + " 可共用的 Skill 目录 " + set.path)
	}
	if e.Project != "" && (e.Skills(s.Host, hosts.User) == e.Skills(s.Host, hosts.Project) ||
		s.Scope == hosts.User && platform.Within(e.Project, set.path)) {
		s.block("SCOPE_CONFLICT", "个人目录与项目目录重合，无法单独管理")
		return
	}
	if s.Host == hosts.Claude && s.Scope == hosts.User && e.ClaudeHome != filepath.Join(e.Home, ".claude") {
		if !platform.Within(e.Home, e.ClaudeHome) || len(p.o.Hosts) == 0 || !slices.Contains(p.o.Scopes, hosts.User) {
			s.block("TARGET_REQUIRED", "检测到自定义 CLAUDE_CONFIG_DIR，未将临时配置当作个人安装位置", "核实用户目录内的配置位置，明确传入 --host claude-code --scope user")
			return
		}
		p.warn("本次使用明确选定的个人配置目录 " + e.ClaudeHome)
	}
	if other := p.managed[set.path]; other != nil {
		s.block("SCOPE_CONFLICT", "该资源同时是另一个目标，需先核实影响")
		other.block("SCOPE_CONFLICT", s.issue.Impact)
		return
	}
	p.managed[set.path] = s
	if missing := set.missing(); len(missing) > 0 {
		if op == "uninstall" || p.o.Skills != "" {
			chosen := resources.Names
			if p.o.Skills != "" {
				chosen, _ = SkillNames(p.o.Skills)
			}
			for _, absent := range missing {
				if !slices.Contains(chosen, absent) {
					s.block("SKILLS_INCOMPLETE", set.describe()+"，未在本次范围外恢复或移除", "先核实缺少项，用 update skills 恢复或明确卸载缺少项")
					return
				}
			}
		}
		if op != "uninstall" {
			payload := []string{resources.Hash(set.record.Bytes())}
			for i, name := range resources.Names {
				files := p.payload(name, next)
				payload = append(payload, resources.Hash(set.dirs[i].Files[resources.ManifestFile]), resources.Hash(files[resources.ManifestFile]))
			}
			p.requireChoice(s, "restore-skills", "SKILLS_INCOMPLETE", set.describe()+"。补齐会恢复可能已主动移除的能力，并将所选项统一到 "+resources.Version+"。"+next.describe(),
				[]any{users, set.version, missing, next, payload})
			if s.issue != nil {
				return
			}
		}
	}
	var names []string
	for i, d := range set.dirs {
		name := resources.Names[i]
		if !slices.Contains(next.Skills, name) {
			if !d.Exists() {
				continue
			}
			s.writes = append(s.writes, platform.Drop(d))
		} else {
			if op == "uninstall" || d.Exists() && set.version == resources.Version &&
				slices.Contains(set.selected.AutoExplore, name) == slices.Contains(next.AutoExplore, name) {
				continue
			}
			s.writes = append(s.writes, platform.Change{Before: d, Files: p.payload(name, next), Mode: 0644})
		}
		names = append(names, name)
	}
	if len(next.Skills) == 0 {
		if set.record.Exists() {
			s.writes = append(s.writes, platform.Drop(set.record))
		}
	} else if data := next.encode(); !bytes.Equal(data, resources.LF(set.record.Bytes())) {
		s.writes = append(s.writes, platform.Put(set.record, data, 0644))
	}
	s.TargetSelection = &next
	s.done = "updated"
	switch op {
	case "install":
		if set.count == 0 {
			s.done = "created"
		}
		s.Summary = "安装或调整 " + next.describe()
	case "update":
		s.Summary = "更新到 " + resources.Version + "，" + next.describe()
	case "uninstall":
		if len(next.Skills) == 0 {
			s.done = "removed"
		}
		removed := slices.DeleteFunc(slices.Clone(set.selected.Skills), func(name string) bool { return slices.Contains(next.Skills, name) })
		s.Summary = "移除 " + strings.Join(removed, "、") + "，保留项目知识。操作后" + next.describe()
	}
	if op != "uninstall" {
		s.Version = resources.Version
	}
	if p.o.Diff {
		s.Diff = op + " " + strings.Join(names, ", ")
		if len(names) == 0 {
			s.Diff = "更新选择记录"
		}
	}
	s.before = func() error {
		if err := set.record.Recheck(); err != nil {
			return err
		}
		for _, d := range set.dirs {
			if err := d.Recheck(); err != nil {
				return err
			}
		}
		return nil
	}
	s.verify = func() error {
		fresh := Plan{kit: p.kit, natural: p.natural, sets: map[string]*skillSet{}}
		now := fresh.scanSkills(set.path)
		if now.problem != "" || !now.selected.equal(next) || now.count != len(next.Skills) || now.record.Exists() != (len(next.Skills) > 0) ||
			now.count > 0 && now.version != s.Version {
			return fmt.Errorf("Skill 及选择范围复核失败 %s", now.reason)
		}
		return nil
	}
}

func (p *Plan) payload(name string, selected Selection) map[string][]byte {
	if slices.Contains(selected.AutoExplore, name) {
		return p.natural[name]
	}
	return p.kit[name]
}

func (p *Plan) projectNotice(h string) {
	for _, dir := range p.env.Candidates(h, hosts.Project) {
		if h != hosts.Cursor && dir != p.env.Skills(h, hosts.Project) {
			continue
		}
		set := p.scanSkills(dir)
		if set.problem == "" && set.version != "" && resources.Compare(set.version, resources.Version) < 0 {
			p.warn(h + " 有可选的项目 Skill 更新。由团队决定是否运行 update skills --scope project --host " + h)
		}
	}
	if p.o.Object == "" {
		f := p.guide(p.env.Guide(h).Path)
		if f.problem == "" && f.version != "" && resources.Compare(f.version, resources.Version) < 0 {
			p.warn(h + " 有可选的引导更新。由团队决定是否运行 update guidance --host " + h)
		}
	}
}
