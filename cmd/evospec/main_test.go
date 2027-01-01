package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"evospec/internal/hosts"
	"evospec/internal/manage"
	"evospec/resources"
)

func env(t *testing.T) (string, string) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	proj, home := filepath.Join(root, "样例"), filepath.Join(root, "用户")
	for _, d := range []string{filepath.Join(proj, ".git"), home} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("LOCALAPPDATA", filepath.Join(home, "local"))
	for _, name := range []string{"XDG_CONFIG_HOME", "XDG_DATA_HOME", "CODEX_THREAD_ID", "CURSOR_TRACE_ID", "CLAUDECODE", "CODEX_HOME", "CLAUDE_CONFIG_DIR"} {
		t.Setenv(name, "")
	}
	t.Chdir(proj)
	return home, proj
}

type noInput struct{}

func (noInput) Read([]byte) (int, error) { panic("unexpected input read") }

func request(t *testing.T, code int, args ...string) manage.Report {
	t.Helper()
	var out bytes.Buffer
	actual := run(append(args, "--json"), noInput{}, &out, true)
	var r manage.Report
	if err := json.Unmarshal(out.Bytes(), &r); err != nil || actual != code || r.Schema != 1 || r.ExitCode() != actual {
		t.Fatalf("%v: %s exit %d want %d", err, out.String(), actual, code)
	}
	return r
}
func TestMachineMode(t *testing.T) {
	home, root := env(t)
	request(t, 2)
	request(t, 1, "enable", "--host", "other")
	request(t, 1, "unknown")
	request(t, 1, "enable", "--project", "a", "--project", "b")
	request(t, 1, "install", "--host", "--json")
	request(t, 1, "enable", "--bad")
	request(t, 2, "enable")
	r := request(t, 0, "enable", "--host", "codex", "--dry-run")
	if r.Mode != "preview" || r.Changed || hosts.Exists(filepath.Join(home, ".agents")) {
		t.Fatal(r)
	}
	r = request(t, 0, "enable", "--host", "codex", "--host", "cursor")
	if !r.Changed || !hosts.Exists(filepath.Join(root, "AGENTS.md")) {
		t.Fatal(r)
	}
	r = request(t, 0, "enable", "--host", "codex", "--non-interactive")
	if r.Changed || r.Mode != "apply" {
		t.Fatal(r)
	}
	r = request(t, 0, "check", "--host", "codex")
	if r.Observations.Project != root || r.Mode != "check" {
		t.Fatal(r)
	}
	r = request(t, 2, "disable", "--host", "cursor")
	if r.Changed || r.Issues[0].Code != "SHARED_ENTRY" {
		t.Fatal(r)
	}
	r = request(t, 0, "disable")
	if !r.Changed || hosts.Exists(filepath.Join(root, "AGENTS.md")) {
		t.Fatal(r)
	}
}

func TestMenuAndDirect(t *testing.T) {
	home, root := env(t)
	for _, c := range []struct {
		input string
		code  int
		match string
	}{
		{"1\n1\n2\n1\nd\nn\n", 2, "已取消"},
		{"1\n1\n2\n1\nb\nq\n", 2, "已取消"},
		{"1\n1\n2\n1\ny\n", 0, "已完成并复核"},
		{"2\n1\n", 0, "已部署完整"},
		{"6\n1 2 3\ny\n", 0, "已完成并复核"},
	} {
		var out bytes.Buffer
		if exit := run(nil, strings.NewReader(c.input), &out, true); exit != c.code || !strings.Contains(out.String(), c.match) {
			t.Fatalf("exit %d: %s", exit, out.String())
		}
		if c.code == 2 && (hosts.Exists(filepath.Join(root, "AGENTS.md")) || hosts.Exists(filepath.Join(home, ".agents")) || hosts.Exists(filepath.Join(root, ".agents"))) {
			t.Fatal("wrote before submit")
		}
	}
	r := request(t, 0, "install", "skills", "--host", "codex", "--scope", "project")
	if r.Changed {
		t.Fatal("menu diverged from direct plan")
	}
	var out bytes.Buffer
	if run([]string{"enable"}, strings.NewReader("1\n"), &out, true) != 0 || !strings.Contains(out.String(), "复用已有") {
		t.Fatal(out.String())
	}
	if hosts.Exists(filepath.Join(home, ".agents")) {
		t.Fatal("unneeded personal copy")
	}
}

func TestNoInputAndOutputSafety(t *testing.T) {
	env(t)
	var b bytes.Buffer
	for _, args := range [][]string{nil, {"enable", "--non-interactive"}, {"enable", "--dry-run"}} {
		if run(args, noInput{}, &b, false) != 2 {
			t.Fatal(b.String())
		}
	}
	for _, args := range [][]string{{"--help"}, {"--version"}, {"--version", "--json"}, {"check", "--help"}} {
		if run(args, noInput{}, &b, false) != 0 {
			t.Fatal(args)
		}
	}
	if s := clean("\n\r\x1b[31m中文\u202e"); strings.ContainsAny(s, "\n\r\x1b\u202e") || !strings.Contains(s, "中文") {
		t.Fatal(s)
	}
}

func TestSharedCheckOutput(t *testing.T) {
	_, root := env(t)
	request(t, 0, "enable", "--host", "cursor", "--host", "codex", "--scope", "project")
	args := []string{"check", "--host", "codex", "--host", "cursor", "--scope", "project"}
	if r := request(t, 0, args...); len(r.Results) != 4 {
		t.Fatalf("JSON needs a result for each host and object: %+v", r)
	}
	var out bytes.Buffer
	if run(args, noInput{}, &out, false) != 0 ||
		strings.Count(out.String(), filepath.Join(root, "AGENTS.md")) != 1 ||
		strings.Count(out.String(), filepath.Join(root, ".agents", "skills")) != 1 ||
		strings.Count(out.String(), "codex、cursor") != 2 {
		t.Fatal(out.String())
	}
}

func addLocalGuideEdit(t *testing.T, path string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	const end = "<!-- evospec:end -->"
	if bytes.Count(data, []byte(end)) != 1 {
		t.Fatal("expected one guidance block")
	}
	data = bytes.Replace(data, []byte(end), []byte("本地改写\n"+end), 1)
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}
}

func TestApprovalUI(t *testing.T) {
	_, root := env(t)
	request(t, 0, "enable", "guidance", "--host", "codex")
	addLocalGuideEdit(t, filepath.Join(root, "AGENTS.md"))
	for _, answer := range []string{"\n", "yes\n"} {
		var b bytes.Buffer
		code := run([]string{"update", "guidance", "--host", "codex"}, strings.NewReader(answer), &b, true)
		if code != map[string]int{"\n": 2, "yes\n": 0}[answer] || !strings.Contains(b.String(), "本地改写") {
			t.Fatal(b.String())
		}
	}
	if r := request(t, 0, "update", "guidance", "--host", "codex"); r.Changed {
		t.Fatal("not idempotent")
	}
}

func TestIndexAndBodyApprovalsArePaired(t *testing.T) {
	_, root := env(t)
	request(t, 0, "enable", "guidance", "--host", "codex", "--host", "claude-code")
	paths := []string{filepath.Join(root, "AGENTS.md"), filepath.Join(root, "evospec", "guidance.md")}
	for _, path := range paths {
		addLocalGuideEdit(t, path)
	}
	var out bytes.Buffer
	code := run([]string{"update", "guidance"}, strings.NewReader("\nyes\n"), &out, true)
	if code != 2 || strings.Count(out.String(), "输入 yes") != 2 {
		t.Fatal(out.String())
	}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil || !bytes.Contains(data, []byte("本地改写")) {
			t.Fatal(path, err)
		}
	}
}

func TestRestoreConsentInMenuAndJSON(t *testing.T) {
	home, root := env(t)
	request(t, 0, "install", "--host", "codex")
	request(t, 0, "install", "--host", "codex", "--scope", "project")
	missing := []string{}
	for _, base := range []string{home, root} {
		path := filepath.Join(base, ".agents", "skills", "evospec-audit")
		missing = append(missing, path)
		if err := os.RemoveAll(path); err != nil {
			t.Fatal(err)
		}
	}
	r := request(t, 2, "update", "--host", "codex", "--scope", "user", "--scope", "project", "--dry-run")
	if len(r.Issues) != 2 || r.Issues[0].Approval == r.Issues[1].Approval {
		t.Fatal(r)
	}
	var out bytes.Buffer
	if code := run(nil, strings.NewReader("5\n1\n1\n3\nyes\n\ny\n"), &out, true); code != 3 ||
		!hosts.Exists(missing[0]) || hosts.Exists(missing[1]) || !strings.Contains(out.String(), "缺少 evospec-audit") {
		t.Fatal(code, out.String())
	}
	request(t, 0, "update", "--host", "codex", "--scope", "project", "--approve", r.Issues[1].Approval)
	if !hosts.Exists(missing[1]) {
		t.Fatal("not restored")
	}
}

func TestGuidedProjectInstallWithoutEnable(t *testing.T) {
	home, root := env(t)
	t.Setenv("CODEX_THREAD_ID", "current")
	var b bytes.Buffer
	code := run(nil, strings.NewReader("1\n\n2\n2\ny\n"), &b, true)
	if code != 0 || hosts.Exists(filepath.Join(root, "AGENTS.md")) || hosts.Exists(filepath.Join(root, "evospec")) || hosts.Exists(filepath.Join(home, ".agents")) {
		t.Fatal(code, b.String())
	}
	for _, name := range resources.Names {
		if !strings.Contains(b.String(), name) || !hosts.Exists(filepath.Join(root, ".agents", "skills", name, "SKILL.md")) {
			t.Fatal(name, b.String())
		}
	}
	for _, msg := range []string{"个人级", "项目级", "暂不启用", "尚未写入", "未改变项目启用状态"} {
		if !strings.Contains(b.String(), msg) {
			t.Fatal(msg, b.String())
		}
	}
}

func TestMenuAgentsAndOptionalImport(t *testing.T) {
	for _, choice := range []string{"4\n", "2\n\n", "2\nyes\n"} {
		t.Run(choice, func(t *testing.T) {
			_, root := env(t)
			path := filepath.Join(root, "CLAUDE.md")
			if err := os.WriteFile(path, []byte("keep"), 0644); err != nil {
				t.Fatal(err)
			}
			host, approval, _ := strings.Cut(choice, "\n")
			var out bytes.Buffer
			code := run(nil, strings.NewReader("1\n"+host+"\n3\n"+approval+"y\n"), &out, true)
			b, err := os.ReadFile(path)
			if err != nil || code != 0 || !hosts.Exists(filepath.Join(root, "AGENTS.md")) || bytes.Contains(b, []byte("@AGENTS.md")) != (approval == "yes\n") {
				t.Fatal(code, out.String(), err)
			}
		})
	}
}
