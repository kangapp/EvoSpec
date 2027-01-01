package manage

import (
	"path/filepath"

	"evospec/internal/hosts"
)

// HookGuidance checks the same captured files and release baselines as check
// guidance, without preparing an installation or probing installed Skills.
func HookGuidance(env hosts.Env) (state, path, version string) {
	if env.Project == "" {
		return "not_enabled", "", ""
	}
	p := Plan{env: env, guides: make(map[string]*guideFile)}
	body := p.guide(p.guideBody())
	if body.problem != "" || body.Exists() && !body.known() {
		return "review_required", "", ""
	}
	indexed := false
	for _, host := range hosts.All {
		for _, entry := range env.Guide(host).Paths {
			f := p.guide(entry)
			if f.problem != "" || f.edited {
				return "review_required", "", ""
			}
			if !f.index && f.version == "" {
				continue
			}
			if !f.known() || version != "" && version != f.version {
				return "review_required", "", ""
			}
			indexed = indexed || f.index
			version = f.version
			if path == "" {
				rel, _ := filepath.Rel(env.Project, entry)
				path = filepath.ToSlash(rel)
			}
		}
	}
	if indexed {
		return "enabled", "evospec/guidance.md", version
	}
	if body.Exists() {
		return "review_required", "", ""
	}
	if version != "" {
		return "enabled", path, version
	}
	return "not_enabled", "", ""
}
