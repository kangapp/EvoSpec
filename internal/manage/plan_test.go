package manage

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"evospec/internal/hosts"
	"evospec/resources"
)

func fixture(t *testing.T) (string, string) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	h := filepath.Join(root, "用户 home")
	repo := filepath.Join(root, "测试 项目")
	for _, p := range []string{h, repo} {
		if err := os.Mkdir(p, 0755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HOME", h)
	t.Setenv("USERPROFILE", h)
	t.Setenv("LOCALAPPDATA", filepath.Join(h, "AppData", "Local"))
	for _, env := range []string{"CODEX_THREAD_ID", "CLAUDECODE", "CURSOR_TRACE_ID", "CODEX_HOME", "CLAUDE_CONFIG_DIR", "XDG_CONFIG_HOME", "XDG_DATA_HOME", "ZDOTDIR"} {
		t.Setenv(env, "")
	}
	t.Chdir(repo)
	return h, repo
}
func save(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}
}
func read(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
func expect(t *testing.T, r Report, status string, changed bool, code ...string) Report {
	t.Helper()
	if r.Status != status || r.Changed != changed || r.ExitCode() != map[string]int{"success": 0, "failed": 1, "action_required": 2, "partial": 3}[status] {
		t.Fatalf("wanted %s %v, got %+v", status, changed, r)
	}
	for _, k := range code {
		if !slices.ContainsFunc(r.Issues, func(i Issue) bool { return i.Code == k }) {
			t.Fatalf("missing %s in %+v", k, r)
		}
	}
	return r
}
func codex(op, project string) Options {
	return Options{Operation: op, Project: project, Hosts: []string{hosts.Codex}}
}

func TestIndividualAndTeam(t *testing.T) {
	home, root := fixture(t)
	other := filepath.Join(filepath.Dir(root), "other")
	save(t, filepath.Join(other, "notes"), []byte("hello"))
	o := codex("enable", root)
	p := Prepare(o)
	preview := expect(t, p.Preview(), "success", false)
	if len(preview.Results) != 2 || preview.Results[0].Outcome != "planned" || hosts.Exists(filepath.Join(home, ".agents")) || hosts.Exists(filepath.Join(root, "AGENTS.md")) {
		t.Fatal(preview)
	}
	expect(t, p.Execute(), "success", true)
	expect(t, Prepare(o).Execute(), "success", false)
	if hosts.Exists(filepath.Join(root, ".agents")) || hosts.Exists(filepath.Join(other, "AGENTS.md")) || hosts.Exists(filepath.Join(root, "evospec")) {
		t.Fatal("scope leak")
	}
	o.Scopes = []string{"project"}
	o.Hosts = append(o.Hosts, hosts.Claude, hosts.Codex)
	expect(t, Prepare(o).Execute(), "success", true)
	expect(t, Prepare(o).Execute(), "success", false)
	for _, dir := range []string{filepath.Join(home, ".agents"), filepath.Join(root, ".agents"), filepath.Join(root, ".claude")} {
		for _, name := range resources.Names {
			if !hosts.Exists(filepath.Join(dir, "skills", name, "references", "shared", "knowledge.md")) {
				t.Fatal(name)
			}
		}
	}
	save(t, filepath.Join(root, "evospec", "changes", "abc", "change.md"), []byte("进行中"))
	o.Hosts = hosts.All
	o.Operation = "disable"
	expect(t, Prepare(o).Execute(), "success", true)
	if hosts.Exists(filepath.Join(root, "AGENTS.md")) || hosts.Exists(filepath.Join(root, ".claude", "rules", "evospec.md")) {
		t.Fatal("guide remains")
	}
	o.Operation = "uninstall"
	expect(t, Prepare(o).Execute(), "success", true)
	expect(t, Prepare(o).Execute(), "success", false)
	if !hosts.Exists(filepath.Join(home, ".agents", "skills", resources.Names[0])) || !hosts.Exists(filepath.Join(root, "evospec", "changes", "abc", "change.md")) {
		t.Fatal("removed unrelated objects")
	}
}

func TestApprovalBindsOnlyAffectedContent(t *testing.T) {
	_, root := fixture(t)
	file := filepath.Join(root, "AGENTS.md")
	save(t, file, []byte("private secret"))
	o := codex("enable", root)
	o.Object = "guidance"
	expect(t, Prepare(o).Execute(), "success", true)
	original := read(t, file)
	edited := editGuideBody(t, original, "所有取舍")
	save(t, file, edited)
	o.Operation = "update"
	o.Diff = true
	r := expect(t, Prepare(o).Preview(), "action_required", false, "GUIDANCE_MODIFIED")
	j, _ := json.Marshal(r)
	if bytes.Contains(j, []byte("private secret")) || !strings.Contains(r.Results[0].Diff, "所有取舍") {
		t.Fatal("wrong diff")
	}
	o.Approvals = []string{r.Issues[0].Approval}
	save(t, file, bytes.Replace(edited, []byte("所有取舍"), []byte("另有改动"), 1))
	expect(t, Prepare(o).Execute(), "action_required", false, "APPROVAL_STALE")
	save(t, file, append(edited, []byte("\nexternal\n")...))
	expect(t, Prepare(o).Execute(), "success", true)
	if !bytes.Equal(read(t, file), append(original, []byte("\nexternal\n")...)) {
		t.Fatal("prefix/suffix changed")
	}
	o.Approvals = nil
	o.Hosts = append(o.Hosts, hosts.Cursor)
	o.Operation = "disable"
	save(t, file, bytes.Replace(edited, []byte(endMarker), []byte("damaged"), 1))
	expect(t, Prepare(o).Execute(), "action_required", false, "GUIDANCE_AMBIGUOUS")
	save(t, file, edited)
	r = expect(t, Prepare(o).Execute(), "action_required", false, "GUIDANCE_MODIFIED")
	o.Approvals = []string{r.Issues[0].Approval}
	expect(t, Prepare(o).Execute(), "success", true)
	if string(read(t, file)) != "private secret" {
		t.Fatal("outside changed")
	}
}

func TestSharedGuideAndBudget(t *testing.T) {
	_, root := fixture(t)
	save(t, filepath.Join(root, "CLAUDE.md"), []byte("@AGENTS.md\n"))
	ag := filepath.Join(root, "AGENTS.md")
	save(t, ag, bytes.Repeat([]byte("a"), 32768))
	o := codex("enable", root)
	o.Object = "guidance"
	expect(t, Prepare(o).Execute(), "action_required", false, "GUIDANCE_BUDGET")
	save(t, ag, []byte("项目原始约定"))
	o.Hosts = []string{hosts.Claude, hosts.Codex}
	expect(t, Prepare(o).Execute(), "success", true)
	if hosts.Exists(filepath.Join(root, ".claude")) || bytes.Count(read(t, ag), []byte("evospec:begin")) != 1 {
		t.Fatal("duplicated")
	}
	o.Operation = "disable"
	o.Hosts = []string{hosts.Claude}
	expect(t, Prepare(o).Execute(), "action_required", false, "SHARED_ENTRY")
	o.Hosts = nil
	expect(t, Prepare(o).Execute(), "success", true)
	if string(read(t, ag)) != "项目原始约定" {
		t.Fatal("prefix")
	}
}

func TestModifiedSkillsArePreserved(t *testing.T) {
	home, root := fixture(t)
	o := codex("install", root)
	expect(t, Prepare(o).Execute(), "success", true)
	path := filepath.Join(home, ".agents", "skills", resources.Names[1], "extra")
	save(t, path, []byte("mine"))
	for _, op := range []string{"install", "update", "uninstall"} {
		o.Operation = op
		expect(t, Prepare(o).Execute(), "action_required", false, "OWNERSHIP_UNKNOWN")
	}
	if string(read(t, path)) != "mine" || !hosts.Exists(filepath.Join(home, ".agents", "skills", resources.Names[0])) {
		t.Fatal("lost a skill")
	}
	o.Operation = "enable"
	expect(t, Prepare(o).Execute(), "partial", true, "SKILLS_INCOMPLETE")
	expect(t, Prepare(o).Execute(), "partial", false, "SKILLS_INCOMPLETE")
	o.Operation = "check"
	r := expect(t, Prepare(o).Execute(), "success", false)
	if r.Observations.Current != "unknown" || r.Observations.Future != "unknown" || r.Results[0].State != "conflict" {
		t.Fatal(r)
	}
}

func TestTargetsAndConflicts(t *testing.T) {
	_, root := fixture(t)
	expect(t, Prepare(Options{Operation: "install"}).Execute(), "action_required", false, "TARGET_REQUIRED")
	expect(t, Prepare(codex("enable", "")).Execute(), "action_required", false, "TARGET_REQUIRED")
	o := codex("enable", root)
	o.Hosts = append(o.Hosts, hosts.Cursor)
	expect(t, Prepare(o).Preview(), "success", false)
	r := expect(t, Prepare(o).Execute(), "success", true)
	if len(r.Results) != 2 || hosts.Exists(filepath.Join(root, ".cursor")) {
		t.Fatal("cursor should share resources", r)
	}
	for _, opts := range []Options{
		{Operation: "update", Object: "cli", Hosts: []string{"codex"}},
		{Operation: "disable", Scopes: []string{"user"}},
		{Operation: "install", Object: "guidance"},
		{Operation: "enable", Scopes: []string{"project", "user"}},
		{Operation: "uninstall", Object: "cli", Path: "add"},
		{Operation: "update", Approvals: []string{"all"}},
	} {
		expect(t, Prepare(opts).Execute(), "failed", false, "INVALID_ARGUMENT")
	}
}

func TestChangeAfterPlan(t *testing.T) {
	_, root := fixture(t)
	path := filepath.Join(root, "AGENTS.md")
	save(t, path, []byte("original"))
	o := codex("enable", root)
	o.Object = "guidance"
	p := Prepare(o)
	save(t, path, []byte("someone else"))
	expect(t, p.Execute(), "failed", false, "WRITE_FAILED")
	if string(read(t, path)) != "someone else" {
		t.Fatal("concurrent edit lost")
	}
}

func TestFailedVerificationReportsRestore(t *testing.T) {
	_, root := fixture(t)
	path := filepath.Join(root, "AGENTS.md")
	save(t, path, []byte("原有项目规则"))
	o := codex("enable", root)
	o.Object = "guidance"
	p := Prepare(o)
	p.steps[0].verify = func() error { return errors.New("模拟复核失败") }
	r := expect(t, p.Execute(), "failed", false, "VERIFY_FAILED")
	if r.Results[0].Outcome != "restored" || string(read(t, path)) != "原有项目规则" {
		t.Fatal(r)
	}
}
