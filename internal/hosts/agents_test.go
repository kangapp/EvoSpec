package hosts

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestAgentsPreset(t *testing.T) {
	e := sample(t)
	if !slices.Equal(All, []string{Codex, Claude, Cursor}) || Validate([]string{Agents}) != nil || Validate([]string{"unknown"}) == nil || e.Guide("unknown").Conflict == "" {
		t.Fatal(All, Known)
	}
	write(t, filepath.Join(e.CodexHome, "config.toml"), "project_doc_max_bytes = 'invalid'")
	write(t, filepath.Join(e.Project, "AGENTS.override.md"), "override")
	g := e.Guide(Agents)
	if g.Path != filepath.Join(e.Project, "AGENTS.md") || g.Budget != -1 || g.Conflict != "" || !slices.Equal(g.Paths, []string{g.Path}) {
		t.Fatal(g)
	}
	for _, scope := range []string{Project, User} {
		dir := filepath.Join(e.Base(scope), ".agents", "skills")
		if e.Skills(Agents, scope) != dir || !slices.Equal(e.Candidates(Agents, scope), []string{dir}) || !slices.Equal(e.SkillUsers(dir, scope), []string{Codex, Cursor}) {
			t.Fatal(scope)
		}
	}
	if !slices.Equal(e.GuideUsers(g.Path), All) {
		t.Fatal(e.GuideUsers(g.Path))
	}
}
