// Package manage shares intent, preflight and execution across the terminal
// menu, direct commands and JSON callers.
package manage

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"evospec/internal/hosts"
	"evospec/internal/platform"
	"evospec/resources"
)

type Options struct {
	PersonalCLI                                  bool // Interactive personal setup includes the management program.
	Operation, Object                            string
	Hosts, Scopes, Approvals, Tools              []string
	Project, Dir, Path, TargetVersion, ToolScope string
	DryRun, JSON, NonInteractive, Diff           bool
}

type Issue struct {
	Code     string   `json:"code"`
	Path     string   `json:"path,omitempty"`
	Impact   string   `json:"impact"`
	Options  []string `json:"options"`
	Approval string   `json:"approval,omitempty"`
}

type Result struct {
	Tool           string `json:"tool,omitempty"`
	BundledVersion string `json:"bundled_version,omitempty"`
	Ownership      string `json:"ownership,omitempty"`
	RecordPath     string `json:"record_path,omitempty"`
	Object         string `json:"object"`
	Scope          string `json:"scope"`
	Host           string `json:"host,omitempty"`
	Path           string `json:"path,omitempty"`
	Version        string `json:"version,omitempty"`
	State          string `json:"state,omitempty"`
	Summary        string `json:"summary"`
	Diff           string `json:"diff,omitempty"`
	Outcome        string `json:"outcome"`
	Changed        bool   `json:"changed"`
}

type Observations struct {
	WorkingDir   string   `json:"working_directory"`
	Project      string   `json:"project,omitempty"`
	Adoption     string   `json:"adoption,omitempty"`
	GuideSources []string `json:"guidance_sources,omitempty"`
	Current      string   `json:"current_session"`
	Future       string   `json:"new_session"`
	Selection    string   `json:"selected_skills"`
}

type Report struct {
	Schema       int           `json:"schema"`
	Operation    string        `json:"operation"`
	Mode         string        `json:"mode"`
	Status       string        `json:"status"`
	Changed      bool          `json:"changed"`
	Warnings     []string      `json:"warnings"`
	Results      []Result      `json:"results"`
	Issues       []Issue       `json:"issues"`
	Optional     []Issue       `json:"optional_approvals,omitempty"`
	Observations *Observations `json:"observations,omitempty"`
}

func (r Report) ExitCode() int {
	switch r.Status {
	case "success":
		return 0
	case "action_required":
		return 2
	case "partial":
		return 3
	}
	return 1
}

func blank(o Options) Report {
	mode := "apply"
	if o.Operation == "check" {
		mode = "check"
	} else if o.DryRun {
		mode = "preview"
	}
	return Report{Schema: 1, Operation: o.Operation, Mode: mode, Status: "success", Warnings: []string{}, Results: []Result{}, Issues: []Issue{}}
}

func Problem(o Options, code, impact string, choices ...string) Report {
	r := blank(o)
	r.Issues = append(r.Issues, Issue{Code: code, Impact: impact, Options: choices})
	r.Status = "action_required"
	if code == "INVALID_ARGUMENT" || code == "INTERNAL_ERROR" {
		r.Status = "failed"
	}
	return r
}

var objects = map[string][]string{
	"install":   {"", "cli", "skills", "tools"},
	"enable":    {"", "guidance"},
	"check":     {"", "cli", "skills", "tools", "guidance"},
	"update":    {"", "cli", "skills", "tools", "guidance"},
	"disable":   {"", "guidance"},
	"uninstall": {"", "cli", "skills", "tools"},
}

func Unique(in []string) []string {
	var out []string
	for _, v := range in {
		if !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}

func (o Options) Validate() error {
	if v, ok := objects[o.Operation]; !ok || !slices.Contains(v, o.Object) {
		return fmt.Errorf("不支持操作或对象 %q", strings.TrimSpace(o.Operation+" "+o.Object))
	}
	if len(o.Tools) != 0 && o.Object != "tools" && !(o.Object == "" && (o.Operation == "enable" || o.Operation == "install")) {
		return fmt.Errorf("--tool 仅用于 install、enable 或 tools 对象")
	}
	for _, name := range o.Tools {
		if !slices.Contains(resources.ToolNames, name) {
			return fmt.Errorf("未知工具 %q，可选 impact、challenge、sharpen、design-check、review", name)
		}
	}
	if o.ToolScope != "" && (o.Operation != "enable" || len(o.Scopes) != 0 || o.ToolScope != hosts.User && o.ToolScope != hosts.Project) {
		return fmt.Errorf("复用核心时才能单独选择工具范围")
	}
	if err := hosts.Validate(o.Hosts); err != nil {
		return err
	}
	if o.Object == "cli" && len(o.Hosts) > 0 {
		return fmt.Errorf("管理 CLI 时不能指定宿主")
	}
	for _, s := range o.Scopes {
		if s != hosts.User && s != hosts.Project {
			return fmt.Errorf("范围应为 user 或 project")
		}
		if o.Object == "cli" && s != hosts.User {
			return fmt.Errorf("CLI 仅支持用户级安装")
		}
		if (o.Object == "guidance" || o.Operation == "disable") && s != hosts.Project {
			return fmt.Errorf("项目引导仅支持项目级操作")
		}
	}
	if len(Unique(o.Scopes)) > 1 && o.Operation != "check" && !(o.Operation == "update" && o.Object == "") {
		return fmt.Errorf("本操作只能指定一个范围")
	}
	if (o.Dir != "" || o.Path != "") && !o.PersonalCLI && !(o.Operation == "install" && o.Object == "cli") {
		return fmt.Errorf("--dir 和 --path 仅用于 install cli")
	}
	if o.Path != "" && o.Path != "add" && o.Path != "skip" {
		return fmt.Errorf("--path 应为 add 或 skip")
	}
	if o.TargetVersion != "" && (!slices.Contains([]string{"install", "enable", "update"}, o.Operation) || !resources.ValidVersion(o.TargetVersion)) {
		return fmt.Errorf("请为安装、启用或更新指定三段式发布版本")
	}
	for _, a := range o.Approvals {
		action, digest, ok := strings.Cut(a, "=")
		guide := o.Object == "" || o.Object == "guidance"
		valid := guide && (action == "import-agents" && o.Operation == "enable" || action == "replace-guidance" && o.Operation == "update" || action == "remove-guidance" && o.Operation == "disable") ||
			action == "restore-skills" && (o.Object == "" || o.Object == "skills") && slices.Contains([]string{"install", "enable", "update"}, o.Operation) ||
			action == "update-cli" && o.Operation == "update" && o.Object == "cli"
		if !ok || len(digest) != 64 || strings.Trim(digest, "0123456789abcdef") != "" ||
			!valid {
			return fmt.Errorf("请只传入相同操作预览中给出的具体 --approve 值")
		}
	}
	return nil
}

type step struct {
	Result
	issue     *Issue
	writes    []platform.Change
	done      string
	verify    func() error
	before    func() error
	rollback  func() error
	after     func() []string
	deps      []*step
	group     *updateGroup
	installed string // Version observed before planning an update.
	// A missing, out-of-scope candidate is not an independent success.
	goal bool
}

func (s *step) block(code, impact string, options ...string) {
	if len(options) == 0 {
		options = []string{"保留原件，核实后重试"}
	}
	s.issue = &Issue{Code: code, Path: s.Path, Impact: impact, Options: options}
}

type Plan struct {
	o       Options
	env     hosts.Env
	kit     map[string]map[string][]byte
	report  Report
	steps   []*step
	sets    map[string]*skillSet
	guides  map[string]*guideFile
	managed map[string]*step
}

func (p *Plan) warn(msg string) {
	if !slices.Contains(p.report.Warnings, msg) {
		p.report.Warnings = append(p.report.Warnings, msg)
	}
}

func (p *Plan) add(object, scope, host, path string) *step {
	s := &step{Result: Result{Object: object, Scope: scope, Host: host, Path: path}, goal: true}
	p.steps = append(p.steps, s)
	return s
}

// Prepare never creates directories or starts a subprocess to try out a plan.
func Prepare(o Options) *Plan {
	o.Hosts = Unique(o.Hosts)
	o.Scopes = Unique(o.Scopes)
	o.Approvals = Unique(o.Approvals)
	o.Tools = Unique(o.Tools)
	p := &Plan{o: o, report: blank(o), sets: map[string]*skillSet{}, guides: map[string]*guideFile{}, managed: map[string]*step{}}
	if err := o.Validate(); err != nil {
		p.report = Problem(o, "INVALID_ARGUMENT", err.Error(), "查看 evospec --help")
		return p
	}
	if o.Object == "tools" && len(o.Tools) == 0 && (o.Operation == "install" || o.Operation == "uninstall") {
		p.report = Problem(o, "TOOL_REQUIRED", "请用 --tool 明确选择工具，可重复指定", "--tool impact", "--tool challenge", "--tool sharpen", "--tool design-check", "--tool review")
		return p
	}
	if o.TargetVersion != "" && o.TargetVersion != resources.Version {
		p.report = Problem(o, "VERSION_REQUIRED", "本程序只携带 "+resources.Version, "使用已经核实的 "+o.TargetVersion+" 版程序")
		return p
	}
	var err error
	p.env, err = hosts.Detect(o.Project)
	if err != nil && o.Operation == "update" && len(o.Scopes) == 2 && p.env.CWD != "" {
		// The two explicitly requested scopes are independent. An inaccessible
		// project must not redirect a write into the working directory.
		p.env.Project = ""
		p.warn("项目目录不可用，保留项目内容。" + err.Error())
	} else if err != nil {
		p.report = Problem(o, "TARGET_REQUIRED", err.Error(), "核实个人目录、工作目录和 --project 路径")
		return p
	}
	if o.Operation == "check" && o.Object != "cli" {
		p.report.Observations = &Observations{WorkingDir: p.env.CWD, Project: p.env.Project, Current: "unknown", Future: "unknown", Selection: "unknown"}
	}
	if o.Object != "tools" {
		p.kit, err = resources.Build()
		if err != nil {
			p.report = Problem(o, "INTERNAL_ERROR", err.Error(), "重新取得完整程序")
			return p
		}
	}
	p.selectTargets()
	for _, s := range p.steps {
		if s.issue == nil {
			for _, c := range s.writes {
				if err := c.Check(); err != nil {
					s.block("PREFLIGHT_FAILED", err.Error(), "核实路径、权限和文件是否变化")
					break
				}
			}
		}
	}
	if o.Object != "tools" && slices.Contains([]string{"update", "check", "enable", "install"}, o.Operation) {
		p.coordinateUpdates()
	}
	p.checkGroups()
	p.announceNewTools()
	return p
}

// Cursor can reuse both native directories, including the agents preset.
var planOrder = []string{hosts.Codex, hosts.Claude, hosts.Agents, hosts.Cursor}

func (p *Plan) selectTargets() {
	o, e := p.o, p.env
	if o.Object == "cli" {
		p.self()
		return
	}
	scopes := o.Scopes
	if len(scopes) == 0 {
		switch {
		case o.Object == "guidance" || o.Operation == "disable":
			scopes = []string{hosts.Project}
		case o.Operation == "check" && e.Project != "":
			scopes = []string{hosts.User, hosts.Project}
		default:
			scopes = []string{hosts.User}
		}
	}
	project := slices.Contains(scopes, hosts.Project) || o.Operation == "enable"
	user := slices.Contains(scopes, hosts.User)
	if project && e.Project == "" {
		s := p.add("project", hosts.Project, "", o.Project)
		s.block("TARGET_REQUIRED", "无法安全确定独立项目根", "用 --project 指定独立的项目目录")
		project = false
		if o.Operation == "enable" {
			return
		}
	}
	targets := o.Hosts
	if len(targets) == 0 {
		if o.Operation == "enable" || o.Operation == "install" {
			targets = e.Hints
			if len(targets) != 1 {
				p.report = Problem(o, "TARGET_REQUIRED", "请明确本次接入的宿主，可重复传入 --host", hosts.Known...)
				return
			}
		} else {
			targets = []string{hosts.Codex, hosts.Claude}
			if o.Object == "tools" || o.Operation == "check" || slices.Contains(e.Hints, hosts.Cursor) || p.cursorFound(project, user) {
				targets = append(targets, hosts.Cursor)
			}
		}
	}
	if o.Object == "tools" {
		p.planTools(targets, scopes)
		return
	}
	// Plan the narrower discovery paths first. Cursor can reuse either
	// native group, independently of the order of --host arguments.
	for _, h := range planOrder {
		if !slices.Contains(targets, h) {
			continue
		}
		if (h == hosts.Cursor || h == hosts.Agents) && o.Object != "guidance" && (o.Operation == "enable" || o.Operation == "install") && p.joinSkills(h) {
			continue
		}
		switch o.Operation {
		case "enable":
			if o.Object == "" {
				p.enableSkills(h)
			} else {
				p.noteSkills(h)
			}
		case "install":
			if user || project {
				p.installSkills(h, scopes[0], false)
			}
		case "check", "update", "uninstall":
			if o.Object != "guidance" {
				for _, scope := range scopes {
					if scope == hosts.Project && !project {
						continue
					}
					p.manageSkills(h, scope)
				}
			}
			if o.Operation == "update" && !project && e.Project != "" {
				p.projectNotice(h)
			}
		}
	}
	if o.Object != "guidance" && o.Operation != "disable" && o.Operation != "uninstall" {
		for _, h := range targets {
			p.noteCandidates(h)
		}
	}
	if project && o.Object != "skills" && slices.Contains([]string{"check", "enable", "update", "disable"}, o.Operation) {
		if o.Operation == "check" {
			p.observeAdoption()
		}
		// A shared AGENTS.md is planned once, regardless of argument order.
		for _, h := range planOrder {
			if slices.Contains(targets, h) {
				p.manageGuide(h)
			}
		}
		p.linkGuides()
		p.planClaudeImport(slices.Contains(targets, hosts.Claude))
	}
	if o.Object == "" && (len(o.Tools) != 0 || slices.Contains([]string{"check", "update", "uninstall"}, o.Operation)) {
		if len(o.Hosts) == 0 && o.Operation != "install" && o.Operation != "enable" {
			targets = hosts.All
		}
		p.planTools(targets, scopes)
	}
	if o.PersonalCLI || user && o.Object == "" && len(o.Hosts) == 0 && slices.Contains([]string{"check", "update", "uninstall"}, o.Operation) {
		p.self()
	}
}

// Full-scope operations already include every affected host. A narrowed
// removal must name all consumers of that physical entry.
func (p *Plan) protectShared(s *step, users []string) bool {
	if len(users) < 2 || len(p.o.Hosts) == 0 {
		return false
	}
	for _, h := range users {
		if slices.Contains(p.o.Hosts, h) {
			continue
		}
		options := "--host " + strings.Join(users, " --host ")
		s.block("SHARED_ENTRY", "此入口可供 "+hosts.CSV(users)+" 共用，单独移除会影响其他宿主",
			"保留共享入口", "确认一起处理后，在相同范围和对象上指定 "+options)
		return true
	}
	return false
}

func (p *Plan) Preview() Report { return p.run(false) }
func (p *Plan) Execute() Report { return p.run(!p.o.DryRun && p.o.Operation != "check") }

func (p *Plan) run(apply bool) Report {
	r := p.report
	if len(r.Issues) > 0 {
		return r
	}
	if !apply && r.Mode != "check" {
		r.Mode = "preview"
	}
	complete, failed := false, false
	blocked := map[*step]bool{}
	type outcome struct {
		changed bool
		err     error
	}
	applied := map[*updateGroup]outcome{}
	for _, s := range p.steps {
		res := s.Result
		issue := s.issue
		for _, dep := range s.deps {
			if issue == nil && blocked[dep] {
				issue = &Issue{Code: "DEPENDENCY_BLOCKED", Path: s.Path, Impact: "依赖项未完成，保留当前管理入口", Options: []string{"解决前序问题后重试"}}
			}
		}
		switch {
		case issue != nil:
			res.Outcome = "preserved"
			if !apply && r.Mode == "preview" {
				res.Outcome = "blocked"
			}
		case len(s.writes) == 0:
			res.Outcome = "unchanged"
		case !apply:
			res.Outcome = "planned"
		default:
			var err error
			if s.group != nil {
				result, ok := applied[s.group]
				if !ok {
					result.changed, result.err = s.group.apply()
					applied[s.group] = result
				}
				res.Changed, err = result.changed, result.err
			} else {
				if s.before != nil {
					err = s.before()
				}
				if err == nil {
					res.Changed, err = platform.Apply(s.writes, s.verify)
				}
				if err != nil && s.rollback != nil {
					if e := s.rollback(); e != nil {
						res.Changed = true
						err = fmt.Errorf("%w，PATH 恢复情况请核实 %v", err, e)
					}
				}
			}
			if err != nil {
				failed = true
				code := "WRITE_FAILED"
				res.Outcome = "failed"
				if errors.Is(err, errImportStale) {
					code = "APPROVAL_STALE"
				} else if errors.Is(err, platform.ErrVerification) {
					code = "VERIFY_FAILED"
				}
				switch {
				case res.Changed:
					res.Outcome = "unverified"
					res.State = "unknown"
					code = "VERIFY_FAILED"
				case errors.Is(err, platform.ErrRestored):
					res.Outcome = "restored"
				}
				issue = &Issue{Code: code, Path: s.Path, Impact: err.Error(), Options: []string{"核实当前文件与可用入口，保留恢复材料后重试"}}
				if s.Object == "cli" && p.o.Operation == "update" {
					issue.Options = append(issue.Options, "已更新的资源可用本次核实的目标便携程序继续管理，先运行 check")
				}
			} else {
				res.Outcome = s.done
				if res.Outcome == "removed" {
					res.State = "missing"
				} else if res.Object == "cli" {
					res.State = "installed"
				} else {
					res.State = "complete"
				}
				if s.Object == "tools" {
					res.Version, res.Ownership = s.BundledVersion, "cli"
					if s.done == "removed" {
						res.Version, res.Ownership = "", "none"
					}
				}
				if s.after != nil {
					r.Warnings = append(r.Warnings, s.after()...)
				}
			}
		}
		if issue != nil {
			if s.Object == "tools" && (res.Outcome == "unverified" || res.Outcome == "failed") {
				res.Version, res.Ownership, res.State = "", "unknown", "unknown"
				res.Summary = "工具和配套记录需要重新检查"
			} else if p.o.Operation == "update" && s.installed != "" {
				if res.Outcome == "unverified" {
					res.Version = ""
					res.Summary = "更新结果待核实，请先检查现场"
				} else {
					res.Version = s.installed
					res.Summary = "未更新，保留原版本 " + s.installed
				}
			}
			blocked[s] = true
			r.Issues = append(r.Issues, *issue)
		} else if s.goal && (apply || r.Mode == "check") {
			complete = true
		}
		r.Changed = r.Changed || res.Changed
		r.Results = append(r.Results, res)
	}
	if len(r.Issues) > 0 {
		switch {
		case complete:
			r.Status = "partial"
		case failed:
			r.Status = "failed"
		default:
			r.Status = "action_required"
		}
	}
	return r
}
