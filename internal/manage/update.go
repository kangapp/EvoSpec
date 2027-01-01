package manage

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"

	"evospec/internal/hosts"
	"evospec/internal/platform"
	"evospec/resources"
)

func (p *Plan) requireChoice(s *step, action, code, impact string, details any) {
	binding, _ := json.Marshal([]any{p.o.Operation, action, s.Scope, s.Path, resources.Version, details})
	approval := action + "=" + resources.Hash(binding)
	if slices.Contains(p.o.Approvals, approval) {
		return
	}
	for _, a := range p.o.Approvals {
		if strings.HasPrefix(a, action+"=") {
			code = "APPROVAL_STALE"
		}
	}
	s.block(code, impact, "保留原状", "核实影响后仅确认本次选择")
	s.issue.Approval = approval
}

// Only consider personal candidates. Project updates must never become
// a prerequisite for replacing the user's CLI.
func (p *Plan) managementRisks() ([]string, error) {
	var dirs, risks []string
	for _, h := range hosts.All {
		dirs = append(dirs, p.env.Candidates(h, hosts.User)...)
	}
	for _, dir := range Unique(dirs) {
		for _, key := range resources.ToolNames {
			t := inspectTool(dir, hosts.User, key)
			if t.readErr != nil {
				return nil, t.readErr
			}
			if t.Ownership == "unknown" {
				b, _ := json.Marshal([]any{t.tree.Exists(), t.tree.Files, t.record.Files})
				risks = append(risks, t.Path, resources.Hash(b))
			}
		}
		set := p.scanSkills(dir)
		if set.problem == "" || set.problem == "VERSION_NEWER" {
			continue
		}
		// A scan can stop at the first conflict. Bind any explicit choice to
		// all target directories, including missing ones, not only that conflict.
		var contents []any
		for _, name := range resources.Names {
			d, err := platform.Capture(filepath.Join(dir, name), true)
			if err != nil {
				return nil, err
			}
			digests := map[string]string{}
			for path, data := range d.Files {
				digests[path] = resources.Hash(data)
			}
			contents = append(contents, []any{name, d.Exists(), digests})
		}
		b, _ := json.Marshal(contents)
		risks = append(risks, dir, resources.Hash(b))
	}
	return risks, nil
}

func (p *Plan) guardCLI(s *step, old installRecord, target string) {
	risks, err := p.managementRisks()
	if err != nil {
		s.block("DEPENDENCY_BLOCKED", "无法核实个人 Skill 或工具，保留原管理程序。"+err.Error())
		return
	}
	if len(risks) > 0 {
		var paths []string
		for i := 0; i < len(risks); i += 2 {
			paths = append(paths, risks[i])
		}
		impact := "目标程序无法核实以下个人 Skill 或工具，替换后可能无法继续管理 " + strings.Join(paths, "、") + "。请先用原程序检查，并保留已验证的 " + old.Version + " 便携程序"
		if p.o.Object != "cli" {
			s.block("DEPENDENCY_BLOCKED", impact, "保留原程序，核实旧资源", "如已保留可用入口，仅预览 update cli --dry-run 后单独决定")
			return
		}
		p.requireChoice(s, "update-cli", "DEPENDENCY_BLOCKED", impact, []any{old.Version, old.Digest, target, risks})
		if s.issue != nil {
			return
		}
	}
	s.before = func() error {
		fresh := Plan{env: p.env, kit: p.kit, sets: map[string]*skillSet{}}
		now, err := fresh.managementRisks()
		if err != nil || !slices.Equal(risks, now) {
			return platform.ErrChanged
		}
		return nil
	}
}

// A physical Skill directory may serve more than one guide. If a release
// requires both sides to move, merge only the connected updates.
func together(a, b *step) {
	if a == b || a.group != nil && a.group == b.group {
		return
	}
	group := &updateGroup{}
	for _, s := range []*step{a, b} {
		if s.group == nil {
			group.steps = append(group.steps, s)
		} else {
			group.steps = append(group.steps, s.group.steps...)
		}
	}
	for _, s := range group.steps {
		s.group = group
	}
}

func moving(s *step) bool { return s != nil && s.issue == nil && len(s.writes) > 0 }

func (p *Plan) coordinateUpdates() {
	if p.env.Project == "" || p.o.Object == "cli" {
		return
	}
	paired := resources.RequiresPairedUpdate
	for _, h := range hosts.All {
		if p.o.Operation == "check" && len(p.o.Hosts) > 0 && !slices.Contains(p.o.Hosts, h) {
			continue
		}
		path := p.env.Guide(h).Path
		guide := p.managed[path]
		if !moving(guide) && !hosts.ManagedText(path) {
			continue
		}
		g := p.guide(path)
		unverifiedBody := g.index && !p.guide(p.guideBody()).known()
		if body := p.managed[p.guideBody()]; p.o.Operation == "update" && g.index && moving(body) {
			// The body carries the release. The unchanged index is not an independent update.
			if guide != nil && len(guide.writes) == 0 {
				guide.goal = false
			}
			guide = body
		}
		for _, scope := range []string{hosts.Project, hosts.User} {
			for _, dir := range p.env.Candidates(h, scope) {
				skill := p.managed[dir]
				if !moving(guide) && !moving(skill) && p.o.Operation != "check" {
					continue
				}
				set := p.scanSkills(dir)
				if p.o.Operation == "enable" || p.o.Operation == "install" {
					// Adding a host must not mix an adopted guide with a
					// newly installed incompatible payload (or conversely).
					version := g.version
					if moving(guide) {
						version = guide.Version
					}
					if paired(version) && moving(skill) {
						skill.block("DEPENDENCY_BLOCKED", "接入不会改变项目已采用的引导 "+version, "使用项目对应的程序安装，或确认后先更新项目")
					}
					if moving(guide) && set.ready() && set.version != version && (paired(set.version) || paired(version)) {
						guide.block("DEPENDENCY_BLOCKED", "已安装的 Skill 与拟接入引导需要配套 "+dir, "请用匹配的程序接入或先核实更新范围")
					}
					continue
				}
				if set.state() == "missing" {
					continue
				}
				if p.o.Operation == "check" {
					if set.version != g.version && (paired(set.version) || paired(g.version)) {
						p.warn(h + " 的引导与 Skill 需要配套更新，请核实 " + dir + " 和 " + path)
					}
					continue
				}
				// Only bind across scopes for a known dependency. Never
				// add a scope just because another candidate was discovered.
				needGuide := paired(g.version) || unverifiedBody ||
					scope == hosts.Project && (g.problem != "" || !g.known() && !g.edited)
				needSkills := paired(set.version) || scope == hosts.Project && set.problem != ""
				switch {
				case moving(skill) && moving(guide):
					if needGuide || needSkills {
						together(skill, guide)
					}
				case moving(skill) && needGuide:
					skill.block("DEPENDENCY_BLOCKED", "无法确认与保留的引导兼容 "+path, "核实引导，明确选择相关范围后一同更新")
				case moving(guide) && needSkills:
					guide.block("DEPENDENCY_BLOCKED", "无法确认与保留的 Skill 兼容 "+dir, "核实安装，明确选择相关范围后一同更新")
				}
			}
		}
	}
}

func (p *Plan) checkGroups() {
	for _, s := range p.steps {
		if s.group == nil {
			continue
		}
		for _, other := range s.group.steps {
			if other.issue != nil && s.issue == nil {
				if len(s.writes) == 0 {
					s.goal = false
					break
				}
				s.block("DEPENDENCY_BLOCKED", "关联文件未能一起处理，已保留 "+other.Path)
				break
			}
		}
	}
}

func (p *Plan) announceNewTools() {
	if p.o.Operation != "update" {
		return
	}
	introduced := map[string]bool{}
	scopes := map[string]bool{}
	targetHosts := map[string]bool{}
	for _, s := range p.steps {
		if !moving(s) {
			continue
		}
		if s.Scope != "" {
			scopes[s.Scope] = true
		}
		for _, h := range strings.Split(s.Host, ",") {
			if h != "" {
				targetHosts[h] = true
			}
		}
		if s.Object == "tools" && s.Version != "" {
			for _, key := range resources.NewToolsSinceTool(s.Version) {
				introduced[key] = true
			}
		}
		if s.installed != "" {
			for _, key := range resources.NewToolsSinceRelease(s.installed) {
				introduced[key] = true
			}
		}
	}
	if len(introduced) == 0 {
		return
	}
	if len(targetHosts) == 0 {
		for _, h := range hosts.All {
			targetHosts[h] = true
		}
	}
	var pending []string
	for _, key := range resources.ToolNames {
		if !introduced[key] {
			continue
		}
		exists := false
		for scope := range scopes {
			for h := range targetHosts {
				for _, dir := range p.env.Candidates(h, scope) {
					if inspectTool(dir, scope, key).State != "missing" {
						exists = true
						break
					}
				}
				if exists {
					break
				}
			}
			if exists {
				break
			}
		}
		if !exists {
			pending = append(pending, key)
		}
	}
	if len(pending) == 0 {
		return
	}
	var labels, flags []string
	for _, key := range pending {
		labels = append(labels, key+"（"+resources.ToolLabel(key)+"）")
		flags = append(flags, "--tool "+key)
	}
	p.warn("本版工具包 " + resources.ToolVersion() + " 新增可选工具：" + strings.Join(labels, "、") + "，默认不自动安装。如需补装可运行 evospec install tools " + strings.Join(flags, " ") + " --dry-run，或从菜单「8 可选工具」选择")
}

type updateGroup struct {
	steps []*step
}

func (g *updateGroup) apply() (bool, error) {
	var changes []platform.Change
	for _, s := range g.steps {
		if s.before != nil {
			if err := s.before(); err != nil {
				return false, err
			}
		}
		changes = append(changes, s.writes...)
	}
	return platform.Apply(changes, func() error {
		for _, s := range g.steps {
			if s.verify != nil {
				if err := s.verify(); err != nil {
					return err
				}
			}
		}
		return nil
	})
}
