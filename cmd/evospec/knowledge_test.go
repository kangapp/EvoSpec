package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"evospec/internal/hosts"
)

func writeProjectFile(t *testing.T, root, rel, body string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
}

func seedHealthyKnowledge(t *testing.T, root string) {
	t.Helper()
	writeProjectFile(t, root, "evospec/guidance.md", "# 引导\n")
	writeProjectFile(t, root, "evospec/devlog.md", "archive/2026-01-02-0001-demo\n")
	writeProjectFile(t, root, "evospec/decision.md", "### D-0013 · 使用已交付的 EvoSpec 开发后续版本\n")
	writeProjectFile(t, root, "evospec/specs/demo/acceptance.md", "| IN-001 | 定义 |\n")
	writeProjectFile(t, root, "evospec/notes.md", `# 笔记

[决策](decision.md#d-0013--使用已交付的-evospec-开发后续版本)

`+"```"+`
[假链接](missing.md)
`+"```"+`

`+"`[假链接](inline-missing.md)`"+`

<!-- [假链接](comment-missing.md) -->

## 同名

## 同名-1

## 同名

[碰撞](#同名-2)
`)
	writeProjectFile(t, root, "evospec/changes/hook-enhancement/change.md", "# 无号\n")
	writeProjectFile(t, root, "evospec/archive/2026-01-02-0001-demo/change.md", "# 归档\n")
}

func TestKnowledgeCheckHealthy(t *testing.T) {
	_, root := env(t)
	seedHealthyKnowledge(t, root)
	r := request(t, 0, "check", "knowledge")
	if r.Status != "success" || r.Mode != "check" || r.Operation != "check" || r.Changed {
		t.Fatal(r)
	}
	if len(r.Results) != 1 || r.Results[0].Object != "knowledge" || r.Results[0].State != "complete" || r.Results[0].Scope != "project" {
		t.Fatal(r)
	}
	if len(r.Warnings) != 0 {
		t.Fatal(r.Warnings)
	}
}

func TestKnowledgeCheckFindingsStaySuccess(t *testing.T) {
	_, root := env(t)
	seedHealthyKnowledge(t, root)
	writeProjectFile(t, root, "evospec/notes.md", "断链 [x](missing.md)\n失效 [y](decision.md#没有这个中文锚点)\n")
	writeProjectFile(t, root, "evospec/specs/other/acceptance.md", "| IN-001 | 撞号 |\n")
	writeProjectFile(t, root, "evospec/decision.md", "### D-0001 · 甲\n### D-0001 · 乙\n")
	if err := os.WriteFile(filepath.Join(root, "evospec", "bad.md"), []byte{0xff, 0xfe}, 0644); err != nil {
		t.Fatal(err)
	}
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "secret.md"), []byte("# s\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outside, "secret.md"), filepath.Join(root, "evospec", "escape.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "evospec", "archive", "2026-01-03-0002-old"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outside, "secret.md"), filepath.Join(root, "evospec", "archive", "2026-01-03-0002-old", "leak.md")); err != nil {
		t.Fatal(err)
	}
	writeProjectFile(t, root, "evospec/devlog.md", "archive/2026-01-02-0001-demo archive/2026-01-03-0002-old\n")

	r := request(t, 0, "check", "knowledge")
	if r.Status != "success" || r.Changed {
		t.Fatal(r)
	}
	want := map[string]string{
		"evospec/notes.md:1":                          "broken",
		"evospec/notes.md:2":                          "broken",
		"evospec/specs/other/acceptance.md:1":         "collision",
		"evospec/decision.md:2":                       "collision",
		"evospec/bad.md":                              "unsafe",
		"evospec/escape.md":                           "unsafe",
		"evospec/archive/2026-01-03-0002-old/leak.md": "unsafe",
	}
	got := map[string]string{}
	for _, item := range r.Results {
		if item.Object != "knowledge" || item.Outcome != "unchanged" || item.Scope != "project" || item.Changed {
			t.Fatal(item)
		}
		got[item.Path] = item.State
	}
	for path, state := range want {
		if got[path] != state {
			t.Fatalf("path %s state %q want %q in %+v", path, got[path], state, r.Results)
		}
	}
}

func TestKnowledgeCheckWarnings(t *testing.T) {
	_, root := env(t)
	seedHealthyKnowledge(t, root)
	writeProjectFile(t, root, "evospec/archive/2026-01-02-0001-demo/change.md", "旧锚点 [x](gone.md#旧)\n")
	writeProjectFile(t, root, "evospec/archive/2026-02-02-0001-other/change.md", "# 同号\n")
	writeProjectFile(t, root, "evospec/changes/0001-dup/change.md", "# 同号\n")
	writeProjectFile(t, root, "evospec/devlog.md", "archive/2026-01-02-0001-demo\n")
	r := request(t, 0, "check", "knowledge")
	if r.Status != "success" || r.Changed || len(r.Results) != 1 || r.Results[0].State != "complete" {
		t.Fatal(r)
	}
	if !strings.Contains(r.Results[0].Summary, "另有") || !strings.Contains(r.Results[0].Summary, "条提示") {
		t.Fatal(r.Results[0].Summary)
	}
	var sawArchiveBroken, sawChangeDup, sawDevlogMiss bool
	for _, w := range r.Warnings {
		switch {
		case strings.HasPrefix(w, "evospec/archive/2026-01-02-0001-demo/change.md:1 "):
			sawArchiveBroken = true
		case strings.HasPrefix(w, "变更编号 0001 重复出现："):
			sawChangeDup = true
		case w == "归档目录未在 evospec/devlog.md 中记录：archive/2026-02-02-0001-other":
			sawDevlogMiss = true
		}
	}
	if !sawArchiveBroken || !sawChangeDup || !sawDevlogMiss {
		t.Fatalf("warnings=%v broken=%v dup=%v miss=%v", r.Warnings, sawArchiveBroken, sawChangeDup, sawDevlogMiss)
	}
}

func TestKnowledgeCheckEmptyAndGuidance(t *testing.T) {
	_, root := env(t)
	r := request(t, 0, "check", "knowledge")
	if r.Results[0].Summary != "未发现 evospec/ 项目知识目录" {
		t.Fatal(r)
	}
	writeProjectFile(t, root, "evospec/guidance.md", "# 引导\n")
	r = request(t, 0, "check", "knowledge")
	if r.Results[0].Summary != "未发现项目知识资料，仅检测到项目引导" {
		t.Fatal(r)
	}
}

func TestKnowledgeCheckRejectsArgs(t *testing.T) {
	env(t)
	for _, args := range [][]string{
		{"check", "knowledge", "--host", "codex"},
		{"check", "knowledge", "--scope", "user"},
		{"check", "knowledge", "--scope", "invalid"},
		{"check", "knowledge", "--tool", "impact"},
		{"check", "knowledge", "--approve", "x=y"},
		{"check", "knowledge", "--target-version", "0.4.2"},
		{"check", "knowledge", "--dir", "tmp"},
		{"check", "knowledge", "--path", "skip"},
	} {
		r := request(t, 1, args...)
		if r.Status != "failed" || len(r.Issues) == 0 || r.Issues[0].Code != "INVALID_ARGUMENT" {
			t.Fatalf("%v: %+v", args, r)
		}
	}
}

func TestKnowledgeCheckNeedsProject(t *testing.T) {
	home, _ := env(t)
	lonely := filepath.Join(filepath.Dir(home), "无项目")
	if err := os.MkdirAll(lonely, 0755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(lonely)
	r := request(t, 2, "check", "knowledge")
	if r.Status != "action_required" || len(r.Issues) == 0 || r.Issues[0].Code != "TARGET_REQUIRED" {
		t.Fatal(r)
	}
}

func TestBareCheckUnchanged(t *testing.T) {
	_, root := env(t)
	r := request(t, 0, "check")
	if r.Changed || r.Mode != "check" {
		t.Fatal(r)
	}
	for _, item := range r.Results {
		if item.Object == "knowledge" {
			t.Fatal("bare check must not include knowledge")
		}
	}
	if hosts.Exists(filepath.Join(root, "evospec")) {
		t.Fatal("bare check wrote knowledge")
	}
	r = request(t, 0, "check", "--host", "codex")
	if r.Observations == nil || r.Observations.Project != root || r.Mode != "check" || r.Changed {
		t.Fatal(r)
	}
}

func TestCheckChangesOverviewAndSafety(t *testing.T) {
	_, root := env(t)
	r := request(t, 0, "check", "changes")
	if r.Status != "success" || r.Changed || len(r.Results) != 1 || r.Results[0].Object != "changes" || r.Results[0].State != "empty" {
		t.Fatalf("empty project: %+v", r)
	}

	writeProjectFile(t, root, "evospec/guidance.md", "# 引导\n")
	writeProjectFile(t, root, "evospec/changes/0001-alpha/change.md", "# 0001 · Alpha\n\n开发实施 · 进行中 · 2027-01-02\n")
	writeProjectFile(t, root, "evospec/changes/legacy/change.md", "# 旧格式\n\n**开发阶段：共创　｜　执行状态：暂时搁置　｜　整理于 2026-12-20**\n")
	writeProjectFile(t, root, "evospec/changes/0002-note/change.md", "# 0002 · 笔记\n\n自由文本未写状态\n")

	r = request(t, 0, "check", "changes")
	if r.Status != "success" || r.Changed || r.Mode != "check" || len(r.Results) != 3 {
		t.Fatalf("overview: %+v", r)
	}
	got := map[string]string{}
	for _, item := range r.Results {
		if item.Object != "changes" || item.Scope != "project" || item.Outcome != "unchanged" || item.Changed {
			t.Fatal(item)
		}
		got[item.Path] = item.State
	}
	if got["evospec/changes/0001-alpha/change.md"] != "parsed" ||
		got["evospec/changes/legacy/change.md"] != "parsed" ||
		got["evospec/changes/0002-note/change.md"] != "unparsed" {
		t.Fatalf("states=%+v results=%+v", got, r.Results)
	}
	if len(r.Warnings) == 0 || !strings.Contains(r.Warnings[0], "3 项在途变更") {
		t.Fatalf("warnings=%v", r.Warnings)
	}

	// Bare check must not include changes
	bare := request(t, 0, "check")
	for _, item := range bare.Results {
		if item.Object == "changes" {
			t.Fatal("bare check must not include changes")
		}
	}
}

func TestCheckChangesRejectsArgsAndNeedsProject(t *testing.T) {
	home, _ := env(t)
	for _, args := range [][]string{
		{"check", "changes", "--host", "codex"},
		{"check", "changes", "--scope", "user"},
		{"check", "changes", "--tool", "impact"},
		{"check", "changes", "--approve", "x=y"},
		{"check", "changes", "--target-version", "0.5.3"},
		{"check", "changes", "--dir", "tmp"},
		{"check", "changes", "--path", "skip"},
	} {
		r := request(t, 1, args...)
		if r.Status != "failed" || len(r.Issues) == 0 || r.Issues[0].Code != "INVALID_ARGUMENT" {
			t.Fatalf("%v: %+v", args, r)
		}
	}
	lonely := filepath.Join(filepath.Dir(home), "无项目变更")
	if err := os.MkdirAll(lonely, 0755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(lonely)
	r := request(t, 2, "check", "changes")
	if r.Status != "action_required" || len(r.Issues) == 0 || r.Issues[0].Code != "TARGET_REQUIRED" {
		t.Fatal(r)
	}
}
