package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"evospec/internal/hosts"
	"evospec/resources"
)

func TestOptionalToolMenu(t *testing.T) {
	_, root := env(t)
	menu := func(input string, code int, match string) {
		t.Helper()
		var out bytes.Buffer
		if got := run(nil, strings.NewReader(input), &out, true); got != code || !strings.Contains(out.String(), match) {
			t.Fatalf("%d %s", got, out.String())
		}
	}
	menu("1\n1\n2\n1\nt\n1 2\nq\n", 2, "影响分析")
	if hosts.Exists(filepath.Join(root, ".agents")) {
		t.Fatal("cancel wrote files")
	}
	menu("1\n1\n2\n1\nd\nt\n1 2\nt\n0\nt\n1\ny\n", 0, "evospec-impact")
	if !hosts.Exists(".agents/skills/evospec-impact/evospec.json") || hosts.Exists(".agents/skills/evospec-challenge") || !hosts.Exists("evospec/guidance.md") {
		t.Fatal("final selections")
	}
	menu("8\n1\n2\n1\n1\ny\n", 0, "检验判断")
	if !hosts.Exists(".agents/skills/evospec-challenge/scripts/arena.py") {
		t.Fatal("missing supplement")
	}
	menu("8\n1 3\n2\n3\n1\ny\n", 0, "移除")
	if hosts.Exists(".agents/skills/evospec-impact") || !hosts.Exists(".agents/skills/evospec-challenge") {
		t.Fatal("wrong removal")
	}
}

func TestToolsOnlyAndOwnership(t *testing.T) {
	home, _ := env(t)
	for _, op := range []string{"install", "uninstall"} {
		request(t, 2, op, "tools", "--host", "codex")
	}
	request(t, 1, "install", "tools", "--tool", "../unknown", "--host", "codex")
	request(t, 1, "uninstall", "--tool", "impact")
	args := []string{"install", "tools", "--scope", "project", "--host", "cursor", "--host", "codex", "--tool", "impact", "--tool", "impact"}
	if r := request(t, 0, append(args, "--dry-run")...); r.Changed || len(r.Results) != 1 || hosts.Exists(".agents") {
		t.Fatal(r)
	}
	request(t, 0, args...)
	if r := request(t, 0, args...); r.Changed {
		t.Fatal(r)
	}
	for _, f := range []string{"AGENTS.md", "evospec", ".cursor", ".agents/skills/evospec-design", filepath.Join(home, ".agents")} {
		if hosts.Exists(f) {
			t.Fatal(f)
		}
	}
	r := request(t, 0, "check", "tools", "--host", "codex", "--scope", "project")
	if len(r.Results) != 5 || r.Results[0].Version != resources.ToolVersion() || r.Results[1].State != "missing" || r.Results[2].State != "missing" || r.Results[3].State != "missing" || r.Results[4].State != "missing" {
		t.Fatal(r)
	}
	request(t, 2, "uninstall", "tools", "--scope", "project", "--host", "codex", "--tool", "impact")
	request(t, 0, "uninstall", "--scope", "project")
	if hosts.Exists(".agents/evospec-impact.json") || hosts.Exists(".agents/skills/evospec-impact") {
		t.Fatal("leftovers")
	}
}

func TestMixedUninstall(t *testing.T) {
	env(t)
	manual := ".agents/skills/evospec-challenge"
	if err := os.MkdirAll(manual, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manual+"/SKILL.md", []byte("mine"), 0644); err != nil {
		t.Fatal(err)
	}
	r := request(t, 3, "enable", "--scope", "project", "--host", "codex", "--tool", "impact", "--tool", "challenge")
	if !r.Changed || len(r.Issues) != 1 {
		t.Fatal(r)
	}
	request(t, 0, "uninstall", "skills", "--scope", "project")
	if !hosts.Exists(".agents/skills/evospec-impact") || hosts.Exists(".agents/skills/evospec-audit") {
		t.Fatal("core only")
	}
	request(t, 0, "uninstall", "--scope", "project")
	if b, _ := os.ReadFile(manual + "/SKILL.md"); string(b) != "mine" || hosts.Exists(".agents/skills/evospec-impact") || !hosts.Exists("AGENTS.md") {
		t.Fatal("full uninstall")
	}
}

func TestToolMenuInEmptyProject(t *testing.T) {
	home, _ := env(t)
	var out bytes.Buffer
	if code := run(nil, strings.NewReader("8\n1\n2\n1\n1 2\ny\n"), &out, true); code != 0 || !strings.Contains(out.String(), "明确点名") {
		t.Fatal(code, out.String())
	}
	if !hosts.Exists(".agents/evospec-impact.json") || !hosts.Exists(".agents/evospec-challenge.json") || hosts.Exists("evospec") || hosts.Exists("AGENTS.md") || hosts.Exists(".agents/skills/evospec-design") {
		t.Fatal("unexpected installation")
	}
	if entries, err := os.ReadDir(home); err != nil || len(entries) != 0 {
		t.Fatal(entries, err)
	}
	out.Reset()
	if code := run(nil, strings.NewReader("q\n"), &out, true); code != 2 || !strings.Contains(out.String(), "已发现可选工具") || !strings.Contains(out.String(), "检验判断") {
		t.Fatal(code, out.String())
	}
	out.Reset()
	if code := run([]string{"uninstall", "--scope", "project", "--dry-run"}, noInput{}, &out, false); code != 0 || !strings.Contains(out.String(), "uninstall skills --scope project") {
		t.Fatal(code, out.String())
	}
}

func TestToolMenuClearSelection(t *testing.T) {
	env(t)
	request(t, 0, "install", "tools", "--host", "codex", "--scope", "project", "--tool", "impact")
	var out bytes.Buffer
	if code := run(nil, strings.NewReader("1\n1\n2\n1\nt\n1 2\nt\n\nt\n0\ny\n"), &out, true); code != 0 || !strings.Contains(out.String(), "已选") {
		t.Fatal(code, out.String())
	}
	if !hosts.Exists(".agents/evospec-impact.json") || hosts.Exists(".agents/evospec-challenge.json") || !hosts.Exists("AGENTS.md") {
		t.Fatal("clear affected prior installation")
	}
}

func TestToolDirectPrompt(t *testing.T) {
	env(t)
	for _, input := range []string{"1\nq\n", "1\nb\n2\ny\n"} {
		var b bytes.Buffer
		got := run([]string{"install", "tools", "--host", "codex", "--scope", "project"}, strings.NewReader(input), &b, true)
		if !strings.Contains(b.String(), "配套记录") || hosts.Exists(".agents/evospec-impact.json") || (got == 0) != hosts.Exists(".agents/evospec-challenge.json") {
			t.Fatal(got, b.String())
		}
	}
	if !hosts.Exists(".agents/evospec-challenge.json") {
		t.Fatal("selection not installed")
	}
}

func TestSharpenToolLifecycle(t *testing.T) {
	home, _ := env(t)
	request(t, 0, "install", "tools", "--scope", "project", "--host", "codex", "--tool", "sharpen")
	if !hosts.Exists(".agents/skills/evospec-sharpen/SKILL.md") ||
		!hosts.Exists(".agents/skills/evospec-sharpen/agents/openai.yaml") ||
		!hosts.Exists(".agents/skills/evospec-sharpen/evospec.json") ||
		!hosts.Exists(".agents/evospec-sharpen.json") ||
		hosts.Exists(".agents/skills/evospec-sharpen/scripts") ||
		hosts.Exists(".agents/skills/evospec-impact") ||
		hosts.Exists("AGENTS.md") ||
		hosts.Exists(filepath.Join(home, ".agents")) {
		t.Fatal("unexpected sharpen installation layout")
	}
	if r := request(t, 0, "install", "tools", "--scope", "project", "--host", "codex", "--tool", "sharpen"); r.Changed {
		t.Fatal("repeat sharpen install should be idempotent")
	}
	r := request(t, 0, "check", "tools", "--scope", "project", "--host", "codex", "--tool", "sharpen")
	if len(r.Results) != 1 || r.Results[0].Tool != "sharpen" || r.Results[0].State != "complete" || r.Results[0].Version != resources.ToolVersion() {
		t.Fatal(r)
	}
	request(t, 2, "uninstall", "tools", "--scope", "project", "--host", "codex", "--tool", "sharpen")
	request(t, 0, "uninstall", "tools", "--scope", "project", "--host", "codex", "--host", "cursor", "--tool", "sharpen")
	if hosts.Exists(".agents/skills/evospec-sharpen") || hosts.Exists(".agents/evospec-sharpen.json") {
		t.Fatal("sharpen leftovers")
	}
}

func TestDesignCheckToolLifecycle(t *testing.T) {
	home, _ := env(t)
	request(t, 0, "install", "tools", "--scope", "project", "--host", "codex", "--tool", "design-check")
	if !hosts.Exists(".agents/skills/evospec-design-check/SKILL.md") ||
		!hosts.Exists(".agents/skills/evospec-design-check/agents/openai.yaml") ||
		!hosts.Exists(".agents/skills/evospec-design-check/scripts/design-lint.mjs") ||
		!hosts.Exists(".agents/skills/evospec-design-check/evospec.json") ||
		!hosts.Exists(".agents/evospec-design-check.json") ||
		hosts.Exists(".agents/skills/evospec-impact") ||
		hosts.Exists("AGENTS.md") ||
		hosts.Exists(filepath.Join(home, ".agents")) {
		t.Fatal("unexpected design-check installation layout")
	}
	if r := request(t, 0, "install", "tools", "--scope", "project", "--host", "codex", "--tool", "design-check"); r.Changed {
		t.Fatal("repeat design-check install should be idempotent")
	}
	r := request(t, 0, "check", "tools", "--scope", "project", "--host", "codex", "--tool", "design-check")
	if len(r.Results) != 1 || r.Results[0].Tool != "design-check" || r.Results[0].State != "complete" || r.Results[0].Version != resources.ToolVersion() {
		t.Fatal(r)
	}
	request(t, 2, "uninstall", "tools", "--scope", "project", "--host", "codex", "--tool", "design-check")
	request(t, 0, "uninstall", "tools", "--scope", "project", "--host", "codex", "--host", "cursor", "--tool", "design-check")
	if hosts.Exists(".agents/skills/evospec-design-check") || hosts.Exists(".agents/evospec-design-check.json") {
		t.Fatal("design-check leftovers")
	}
}

func TestReviewToolLifecycle(t *testing.T) {
	home, _ := env(t)
	request(t, 0, "install", "tools", "--scope", "project", "--host", "codex", "--tool", "review")
	if !hosts.Exists(".agents/skills/evospec-review/SKILL.md") ||
		!hosts.Exists(".agents/skills/evospec-review/agents/openai.yaml") ||
		!hosts.Exists(".agents/skills/evospec-review/evospec.json") ||
		!hosts.Exists(".agents/evospec-review.json") ||
		hosts.Exists(".agents/skills/evospec-review/scripts") ||
		hosts.Exists(".agents/skills/evospec-impact") ||
		hosts.Exists("AGENTS.md") ||
		hosts.Exists(filepath.Join(home, ".agents")) {
		t.Fatal("unexpected review installation layout")
	}
	if r := request(t, 0, "install", "tools", "--scope", "project", "--host", "codex", "--tool", "review"); r.Changed {
		t.Fatal("repeat review install should be idempotent")
	}
	r := request(t, 0, "check", "tools", "--scope", "project", "--host", "codex", "--tool", "review")
	if len(r.Results) != 1 || r.Results[0].Tool != "review" || r.Results[0].State != "complete" || r.Results[0].Version != resources.ToolVersion() {
		t.Fatal(r)
	}
	request(t, 2, "uninstall", "tools", "--scope", "project", "--host", "codex", "--tool", "review")
	request(t, 0, "uninstall", "tools", "--scope", "project", "--host", "codex", "--host", "cursor", "--tool", "review")
	if hosts.Exists(".agents/skills/evospec-review") || hosts.Exists(".agents/evospec-review.json") {
		t.Fatal("review leftovers")
	}
}
