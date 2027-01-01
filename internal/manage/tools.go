package manage

import (
	"fmt"
	"path/filepath"
	"slices"

	"evospec/internal/hosts"
	"evospec/internal/platform"
	"evospec/resources"
)

type toolCopy struct {
	Result
	tree, record platform.Snapshot
	id           string
	readErr      error
}

func inspectTool(dir, scope, key string) toolCopy {
	name := "evospec-" + key
	t := toolCopy{Result: Result{Object: "tools", Tool: key, Scope: scope, BundledVersion: resources.ToolVersion(),
		Path: filepath.Join(dir, name), RecordPath: filepath.Join(filepath.Dir(dir), name+".json"),
		State: "conflict", Ownership: "unknown"}}
	t.tree, t.readErr = platform.Capture(t.Path, true)
	if t.readErr == nil {
		t.record, t.readErr = platform.Capture(t.RecordPath, false)
	}
	if t.readErr != nil {
		t.Summary = "保留，路径需核实 " + t.readErr.Error()
		return t
	}
	if _, manifest := t.tree.Files[resources.ManifestFile]; !manifest && !t.record.Exists() {
		if t.tree.Exists() {
			t.State, t.Ownership, t.Summary = "manual", "manual", "已有同名目录，非 CLI 管理，版本未知，保留原件"
		} else {
			t.State, t.Ownership, t.Summary = "missing", "none", "未安装"
		}
		return t
	}
	var err error
	t.Version, t.id, err = resources.InspectTool(key, scope, t.tree.Files, t.record.Bytes())
	switch {
	case t.Version != "" && resources.Compare(t.Version, t.BundledVersion) > 0:
		t.State, t.Summary = "newer", "已装版本高于本程序提供的版本，已保留，请用对应程序核实"
	case err != nil:
		t.Summary = "保留，" + err.Error()
	case t.Version == t.BundledVersion:
		t.State, t.Ownership, t.Summary = "complete", "cli", "CLI 管理，内容与随附版本一致"
	default:
		t.State, t.Ownership, t.Summary = "outdated", "cli", "CLI 管理，可用 update tools 更新"
	}
	return t
}

// A repeated enable can reuse verified copies without choosing a write scope.
func (p *Plan) reuseTools(targets []string) bool {
	var found []toolCopy
	for _, h := range targets {
		for _, key := range p.o.Tools {
			var match toolCopy
			for _, scope := range []string{hosts.Project, hosts.User} {
				for _, dir := range p.env.Candidates(h, scope) {
					t := inspectTool(dir, scope, key)
					if t.State == "complete" {
						match = t
						match.Host = h
						break
					}
				}
				if match.Host != "" {
					break
				}
			}
			if match.Host == "" {
				return false
			}
			found = append(found, match)
		}
	}
	for _, t := range found {
		p.addTool(t.Host, t)
	}
	return true
}

func (p *Plan) planTools(targets, scopes []string) {
	o := p.o
	if o.Operation == "enable" && len(o.Scopes) == 0 {
		if o.ToolScope != "" {
			scopes = []string{o.ToolScope}
		} else if !slices.ContainsFunc(p.steps, func(s *step) bool { return s.Object == "skills" && moving(s) }) {
			if p.reuseTools(targets) {
				return
			}
			p.report = Problem(o, "TOOL_SCOPE_REQUIRED", "本次未新装核心，请明确可选工具的安装范围", "用 --scope user 或 --scope project 明确全部资源范围", "分开运行 install tools 指定工具范围")
			return
		}
	}
	if o.Operation == "uninstall" && slices.Contains(scopes, hosts.Project) && o.Object == "" {
		p.warn("完整卸载移除项目核心和受管工具，保留引导、项目知识和个人安装。只卸核心请改用 uninstall skills --scope project")
	}
	for _, scope := range scopes {
		if p.env.Base(scope) == "" {
			continue
		}
		start := len(p.steps)
		for _, key := range resources.ToolNames {
			if len(o.Tools) > 0 && !slices.Contains(o.Tools, key) {
				continue
			}
			// Plan native targets before Cursor, regardless of flag order.
			planned := map[string]*step{}
			for _, h := range planOrder {
				if !slices.Contains(targets, h) {
					continue
				}
				p.toolTargets(h, scope, key, planned)
			}
		}
		// A general check shows both tools only where one has been found.
		if o.Operation == "check" && o.Object == "" {
			present := map[string]bool{}
			for _, s := range p.steps[start:] {
				if s.State != "missing" {
					present[s.Host] = true
				}
			}
			p.steps = slices.DeleteFunc(p.steps, func(s *step) bool { return s.Object == "tools" && s.Scope == scope && !present[s.Host] })
		}
	}
}

func (p *Plan) toolTargets(h, scope, key string, planned map[string]*step) {
	op := p.o.Operation
	if op == "enable" {
		op = "install"
	}
	dirs := Unique(p.env.Candidates(h, scope))
	var missing toolCopy
	var found []toolCopy
	for i, dir := range dirs {
		t := inspectTool(dir, scope, key)
		if t.State == "missing" {
			if i == 0 || h == hosts.Cursor && dir == p.env.Skills(hosts.Codex, scope) {
				missing = t
			}
			continue
		}
		if h == hosts.Codex && i > 0 {
			p.warn("保留额外发现位置，请按原来源管理 " + t.Path)
			if op == "check" {
				t.Summary = "额外发现位置，" + t.Summary
				p.addTool(h, t).goal = false
				if scope == hosts.User && len(found) == 0 {
					return
				}
			} else if scope == hosts.User && len(found) == 0 && (op == "install" || op == "uninstall" && p.o.Object == "tools") {
				s := p.addTool(h, t)
				s.block("TARGET_REQUIRED", "另一发现位置已有同名工具，请按原来源管理")
				if op == "install" {
					// Cursor must not create the same shared target through a second request.
					planned[dirs[0]] = s
				}
				return
			}
			continue
		}
		found = append(found, t)
	}
	if len(found) > 1 {
		p.warn(h + " 可发现多份 evospec-" + key + "，实际选用情况未知")
	}
	if len(found) == 0 {
		if op != "install" && op != "check" && p.o.Object != "tools" {
			return
		}
		if h == hosts.Cursor && op == "install" {
			for _, candidate := range dirs {
				if prior := planned[candidate]; prior != nil && prior.issue == nil {
					prior.Host += "," + h
					return
				}
			}
		}
		found = append(found, missing)
	}
	for _, t := range found {
		if op == "check" {
			p.addTool(h, t)
			continue
		}
		dir := filepath.Dir(t.Path)
		if prior := planned[dir]; prior != nil {
			prior.Host += "," + h
			continue
		}
		s := p.addTool(h, t)
		planned[dir] = s
		p.changeTool(s, t, dir, op)
	}
}

func (p *Plan) addTool(h string, t toolCopy) *step {
	s := &step{Result: t.Result, goal: true}
	s.Host = h
	p.steps = append(p.steps, s)
	return s
}

func (p *Plan) changeTool(s *step, t toolCopy, dir, op string) {
	switch {
	case s.State == "missing" && op != "install":
		s.goal = false
		return
	case s.State == "manual":
		s.goal = false
		if op == "install" || op == "uninstall" && p.o.Object == "tools" {
			s.block("TOOL_UNMANAGED", s.Summary, "取消这项选择，或先自行核实并移走同名目录")
		}
		return
	case s.State == "newer":
		s.block("VERSION_NEWER", s.Summary)
		return
	case s.State == "conflict":
		s.block("OWNERSHIP_UNKNOWN", s.Summary, "核对版本库或原安装来源，检查工具目录与配套记录 "+s.RecordPath)
		return
	case op == "install" && s.State == "outdated":
		s.block("VERSION_CONFLICT", "安装不会隐式升级已有工具", "用 update tools 更新")
		return
	case op != "uninstall" && s.State == "complete":
		return
	}
	if !p.allowSkillDir(s, dir, op) {
		return
	}
	if s.Scope == hosts.Project && (samePath(dir, p.env.Skills(hosts.Claude, hosts.User)) ||
		samePath(dir, filepath.Join(p.env.CodexHome, "skills"))) {
		s.block("SCOPE_CONFLICT", "个人配置与项目目标重合")
		return
	}
	for _, path := range []string{s.Path, s.RecordPath} {
		if prior := p.managed[path]; prior != nil {
			s.block("SCOPE_CONFLICT", "同一位置同时是另一个管理目标")
			prior.block("SCOPE_CONFLICT", s.issue.Impact)
			return
		}
		p.managed[path] = s
	}
	if users := p.env.SkillUsers(dir, s.Scope); len(users) > 1 && op != "update" {
		p.warn("工具目录由 " + hosts.CSV(users) + " 共用 " + dir)
	}
	if op == "uninstall" {
		s.done, s.Summary = "removed", "移除 CLI 管理的工具及配套记录"
		s.writes = []platform.Change{platform.Drop(t.tree), platform.Drop(t.record)}
		other := hosts.Project
		if s.Scope == hosts.Project {
			other = hosts.User
		}
		for _, h := range p.env.SkillUsers(dir, s.Scope) {
			for _, candidate := range p.env.Candidates(h, other) {
				path := filepath.Join(candidate, filepath.Base(s.Path))
				if hosts.Exists(path) {
					p.warn("另一范围的同名工具仍可能被发现 " + path)
				}
			}
		}
	} else {
		files, record, err := resources.BuildTool(s.Tool, s.Scope, t.id)
		if err != nil {
			s.block("INTERNAL_ERROR", err.Error())
			return
		}
		s.done, s.Summary = "created", "新增工具并由 CLI 管理"
		if op == "update" {
			s.done, s.Summary = "updated", "更新到随附工具包版本"
		}
		s.writes = []platform.Change{{Before: t.tree, Files: files, Mode: 0644}, platform.Put(t.record, record, 0644)}
	}
	if p.o.Diff {
		s.Diff = op + " " + filepath.Base(s.Path) + " + " + filepath.Base(s.RecordPath)
	}
	s.verify = func() error {
		now := inspectTool(dir, s.Scope, s.Tool)
		if (op == "uninstall" && now.State == "missing") ||
			(op != "uninstall" && now.State == "complete" && (t.id == "" || now.id == t.id)) {
			return nil
		}
		return fmt.Errorf("工具及配套记录复核失败 %s，%s", s.RecordPath, now.Summary)
	}
}
