package hosts

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func write(t *testing.T, name, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
}
func sample(t *testing.T) Env {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	home, root := filepath.Join(base, "home"), filepath.Join(base, "project")
	sub := filepath.Join(root, "src")
	for _, dir := range []string{home, sub, filepath.Join(root, ".git")} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	for _, k := range []string{"CLAUDECODE", "CURSOR_TRACE_ID", "CODEX_HOME", "CLAUDE_CONFIG_DIR"} {
		t.Setenv(k, "")
	}
	t.Setenv("CODEX_THREAD_ID", "demo")
	t.Chdir(sub)
	e, err := Detect("")
	if err != nil || e.Project != root || !slices.Equal(e.Hints, []string{Codex}) {
		t.Fatal(e, err)
	}
	return e
}

func TestDiscoveryAndPriority(t *testing.T) {
	e := sample(t)
	if len(e.Candidates(Codex, Project)) != 2 || len(e.Candidates(Codex, User)) != 2 {
		t.Fatal(e)
	}
	write(t, filepath.Join(e.Project, "PROJECT.md"), "existing")
	write(t, filepath.Join(e.CodexHome, "config.toml"), "project_doc_fallback_filenames = ['PROJECT.md']\nproject_doc_max_bytes = 4_096\n")
	write(t, filepath.Join(e.CWD, "AGENTS.md"), "child")
	g := e.CodexEntry()
	if filepath.Base(g.Path) != "PROJECT.md" || g.Budget != 4091 || g.Conflict != "" {
		t.Fatal(g)
	}
	write(t, filepath.Join(e.Project, "AGENTS.md"), "ordinary")
	write(t, filepath.Join(e.Project, "AGENTS.override.md"), "")
	g = e.CodexEntry()
	if filepath.Base(g.Path) != "AGENTS.override.md" || len(g.Warnings) == 0 {
		t.Fatal(g)
	}
	write(t, filepath.Join(e.Project, ".codex", "config.toml"), "project_doc_max_bytes='oops'")
	if e.CodexEntry().Conflict == "" {
		t.Fatal("unrecognised override ignored")
	}
}
func TestClaudeReuse(t *testing.T) {
	e := sample(t)
	write(t, filepath.Join(e.Project, "AGENTS.md"), "## 本项目已启用 EvoSpec 0.1.0")
	if filepath.Base(e.ClaudeEntry().Path) != "AGENTS.md" {
		t.Fatal("missing shared entry")
	}
	write(t, filepath.Join(e.Project, "CLAUDE.md"), "@./AGENTS.md\n")
	entry := e.ClaudeEntry()
	if !entry.Imported || !entry.ImportRisk || filepath.Base(entry.Path) != "AGENTS.md" {
		t.Fatal(entry)
	}
	e.CWD = e.Project
	if e.ClaudeEntry().ImportRisk {
		t.Fatal("root")
	}
}

func TestNonGitRootAndHints(t *testing.T) {
	e := sample(t)
	path := filepath.Join(e.Home, "demo")
	write(t, filepath.Join(path, "evospec", "decision.md"), "test")
	t.Chdir(path)
	t.Setenv("CLAUDECODE", "1")
	found, err := Detect("")
	if err != nil || found.Project != "" || len(found.Hints) != 2 {
		t.Fatal(found, err)
	}
	found, err = Detect(path)
	if err != nil || found.Project != path {
		t.Fatal(found, err)
	}
}

func TestHomeIsNotAProject(t *testing.T) {
	e := sample(t)
	write(t, filepath.Join(e.Home, ".git", "HEAD"), "main")
	child := filepath.Join(e.Home, "user project")
	if err := os.Mkdir(child, 0755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(child)
	if found, err := Detect(""); err != nil || found.Project != "" {
		t.Fatal(found, err)
	}
	if _, err := Detect(e.Home); err == nil {
		t.Fatal("accepted HOME")
	}
}

func TestUncreatedConfigUnderHomeAlias(t *testing.T) {
	e := sample(t)
	alias := filepath.Join(filepath.Dir(e.Home), "other-name")
	if err := os.Symlink(e.Home, alias); err != nil {
		t.Skip(err)
	}
	t.Setenv("HOME", alias)
	t.Setenv("USERPROFILE", alias)
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(alias, ".claude"))
	other, err := Detect("")
	if err != nil || other.ClaudeHome != e.ClaudeHome {
		t.Fatal(other, err)
	}
}
