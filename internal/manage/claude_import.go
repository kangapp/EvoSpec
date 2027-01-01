package manage

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"evospec/internal/hosts"
	"evospec/internal/platform"
	"evospec/resources"
)

var errImportStale = errors.New("CLAUDE.md 或 AGENTS.md 导入目标已变化，请重新预览并确认")

// The import is an optional reference, never a second managed guide.
func (p *Plan) planClaudeImport(selected bool) {
	switch p.o.Operation {
	case "disable":
		if selected {
			p.removeClaudeImport()
		}
	case "enable":
		var approvals []string
		for _, a := range p.o.Approvals {
			if strings.HasPrefix(a, "import-agents=") {
				approvals = append(approvals, a)
			}
		}
		if selected && p.offerClaudeImport(approvals) {
			return
		}
		if len(approvals) != 0 {
			p.report = Problem(p.o, "APPROVAL_STALE", errImportStale.Error(), "保留原件，重新运行 --dry-run")
		}
	}
}

func (p *Plan) offerClaudeImport(approvals []string) bool {
	path := filepath.Join(p.env.Project, "CLAUDE.md")
	entry := p.env.ClaudeEntry()
	agents := p.env.AgentsEntry().Path
	guide := p.managed[agents]
	if entry.Path != agents || entry.Imported || entry.Conflict != "" || guide == nil || guide.issue != nil ||
		!slices.Contains(strings.Split(guide.Host, ","), hosts.Claude) {
		return false
	}
	f := p.guide(path)
	if !f.Exists() {
		return false
	}
	if f.problem != "" || f.version != "" || hosts.ImportRisk(f.Bytes()) {
		p.warn("CLAUDE.md 含代码围栏、HTML 注释或无法确认的边界，未提供追加导入选项，请手动核实")
		return false
	}
	if p.env.CWD != p.env.Project && platform.Within(p.env.Project, p.env.CWD) {
		p.warn("从子目录启动可能无法加载导入，请在项目根目录重新预览")
		return false
	}
	target := p.guide(agents)
	data := target.Bytes()
	if moving(guide) {
		data = guide.writes[0].Files["."]
	}
	binding, _ := json.Marshal([]string{p.o.Operation, "import-agents", p.env.Project, path, resources.Hash(f.Bytes()), resources.Hash(data), resources.Version})
	token := "import-agents=" + resources.Hash(binding)
	if len(approvals) == 0 {
		impact := "可选在根 CLAUDE.md 末尾追加受管 @AGENTS.md 导入，跳过会保留原文"
		p.report.Optional = append(p.report.Optional, Issue{Code: "IMPORT_AGENTS", Path: path, Impact: impact, Approval: token, Options: []string{"保留原文", "追加导入"}})
		p.warn(impact + "。确认后在同一命令中加 --approve " + token)
		return false
	}
	if len(approvals) != 1 || approvals[0] != token {
		return false
	}
	s := p.add("guidance", hosts.Project, hosts.Claude, path)
	s.done, s.Summary = "updated", "追加受管 @AGENTS.md 导入"
	header := fmt.Sprintf(`<!-- evospec:import format="1" file="existing" sep="%d" sha256="%s" -->`, f.sep, hosts.ImportHash(f.sep))
	addition := strings.Repeat(f.nl, f.sep) + header + f.nl + strings.TrimSuffix(hosts.ImportBody, "\n") + f.nl + hosts.ImportEnd + f.nl
	next := append(slices.Clone(f.Bytes()), addition...)
	s.writes = []platform.Change{platform.Put(f.Snapshot, next, 0644)}
	if p.o.Diff {
		s.Diff = diff(nil, []byte(hosts.ImportBody))
	}
	s.before = func() error {
		current := p.env.ClaudeEntry()
		if f.Recheck() != nil || target.Recheck() != nil || current.Imported || current.Path != agents || current.Conflict != "" {
			return errImportStale
		}
		return nil
	}
	together(s, guide)
	p.report.Warnings = slices.DeleteFunc(p.report.Warnings, func(w string) bool {
		return strings.HasPrefix(w, hosts.Claude+" 检测到 CLAUDE.md，")
	})
	return true
}

func (p *Plan) removeClaudeImport() {
	path := filepath.Join(p.env.Project, "CLAUDE.md")
	f := p.guide(path)
	imp, err := hosts.ParseImport(f.Bytes())
	if imp == nil && err == nil {
		return
	}
	s := p.add("guidance", hosts.Project, hosts.Claude, path)
	// Narrow removal can detach Claude while the shared index stays put.
	if guide := p.managed[p.env.AgentsEntry().Path]; guide != nil && (guide.issue == nil || guide.issue.Code != "SHARED_ENTRY") {
		together(s, guide)
	}
	if err != nil || hosts.ManagedText(path) {
		s.block("GUIDANCE_AMBIGUOUS", "CLAUDE.md 的受管导入边界不明确，已保留原文")
		return
	}
	if p.o.Diff {
		s.Diff = diff(imp.Body, nil)
	}
	if imp.Edited {
		p.requireChoice(s, "remove-guidance", "GUIDANCE_MODIFIED", "受管导入已被修改，停用会移除该区块内的改动", []string{p.env.Project, resources.Hash(f.Bytes())})
		if s.issue != nil {
			return
		}
	}
	b := block{start: imp.Start, end: imp.End, sep: imp.Sep, nl: imp.NL}
	s.done, s.Summary = "removed", "移除 CLAUDE.md 的受管导入，保留用户正文"
	s.before = f.Recheck
	s.writes = []platform.Change{platform.Put(f.Snapshot, b.replace(f.Bytes(), "", nil), 0644)}
}
