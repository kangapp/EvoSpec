package knowledge

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, root, rel, body string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
}

func healthyProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, root, "evospec/guidance.md", "# 引导\n")
	writeFile(t, root, "docs/management.md", "# 管理\n\n## 更早版本\n说明\n")
	writeFile(t, root, "docs/query.md", "# 查询\n\n## 章节\n内容\n")
	writeFile(t, root, "resources/skills/readme.md", "# skills\n")
	writeFile(t, root, "evospec/devlog.md", "归档见 [记录](archive/2026-01-02-0001-demo/change.md)\n")
	writeFile(t, root, "evospec/decision.md", `# 决策

### D-0013 · 使用已交付的 EvoSpec 开发后续版本

见 [管理](../docs/management.md#更早版本) 与 [资源](../resources/skills)。
`)
	writeFile(t, root, "evospec/specs/demo/acceptance.md", `# 验收

| 标识 | 说明 |
| --- | --- |
| IN-001 | 单文件 |

正文引用 AC-TOOL-009～016 不算定义。见 **IN-001** 也不算定义。
`)
	writeFile(t, root, "evospec/specs/acceptance.md", `# 旅程

### E2E-001 · 自己接入
`)
	writeFile(t, root, "evospec/changes/cli-online-update/change.md", "# 无号变更\n")
	writeFile(t, root, "evospec/archive/2026-01-02-0001-demo/change.md", "# 归档\n")
	writeFile(t, root, "evospec/a(b).md", "# 括号\n")
	writeFile(t, root, "evospec/notes.md", `# 笔记

中文标题可达：[决策](decision.md#d-0013--使用已交付的-evospec-开发后续版本)

## 同名

## 同名-1

## 同名

碰撞后的第二个同名应落到 [同名-2](#同名-2)。

`+"```"+`
[假链接](missing.md)
`+"```"+`

~~~
[假链接](also-missing.md)
~~~

行内代码 `+"`[假链接](inline-missing.md)`"+` 不算。

<!-- [假链接](comment-missing.md) -->

带标题与编码：[文档](<../docs/management.md> "说明") 与 [空格](../docs/management.md)。
百分号：[空格文件](space%20name.md)
行内代码文字：[ `+"`foo`"+` ](a(b).md)
括号文件：[括号](a(b).md)
查询串：[查询](../docs/query.md?q=1#章节)
`)
	writeFile(t, root, "evospec/space name.md", "# 空格\n")
	return root
}

func findFinding(r Report, path, state string) *Finding {
	for i := range r.Findings {
		if r.Findings[i].Path == path && r.Findings[i].State == state {
			return &r.Findings[i]
		}
	}
	return nil
}

func TestHealthyKnowledge(t *testing.T) {
	root := healthyProject(t)
	r, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Findings) != 0 || len(r.Warnings) != 0 {
		t.Fatalf("findings=%v warnings=%v", r.Findings, r.Warnings)
	}
	if r.Files == 0 || !strings.Contains(r.Summary, "已检查") {
		t.Fatalf("%+v", r)
	}
}

func TestBrokenCurrentLinkAndAnchor(t *testing.T) {
	root := healthyProject(t)
	writeFile(t, root, "evospec/notes.md", "现行断链 [x](missing.md)\n失效锚点 [y](decision.md#不存在的中文锚点)\n")
	r, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if findFinding(r, "evospec/notes.md:1", StateBroken) == nil || findFinding(r, "evospec/notes.md:2", StateBroken) == nil {
		t.Fatalf("want exact broken findings, got %+v", r.Findings)
	}
}

func TestAcceptanceAndDecisionCollision(t *testing.T) {
	root := healthyProject(t)
	writeFile(t, root, "evospec/specs/other/acceptance.md", "| IN-001 | 重复定义 |\n- **AC-REG-007 · 示例**\n### E2E-001 · 重复旅程\n")
	writeFile(t, root, "evospec/specs/demo/acceptance.md", "| IN-001 | 原定义 |\n- **AC-REG-007 · 另一处**\n见 **IN-001** 不是定义。\n")
	writeFile(t, root, "evospec/decision.md", "### D-0001 · 甲\n\n### D-0001 · 乙\n")
	r, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if findFinding(r, "evospec/specs/other/acceptance.md:1", StateCollision) == nil {
		t.Fatalf("missing IN-001 collision: %+v", r.Findings)
	}
	if findFinding(r, "evospec/specs/other/acceptance.md:2", StateCollision) == nil {
		t.Fatalf("missing AC-REG-007 collision: %+v", r.Findings)
	}
	if findFinding(r, "evospec/decision.md:3", StateCollision) == nil {
		t.Fatalf("missing decision collision: %+v", r.Findings)
	}
}

func TestHeadingDefinitionNotBodyBold(t *testing.T) {
	root := healthyProject(t)
	writeFile(t, root, "evospec/specs/acceptance.md", "### E2E-001 · 甲\n见 **E2E-001** 与 **IN-001**。\n")
	writeFile(t, root, "evospec/specs/demo/acceptance.md", "| IN-001 | 定义 |\n见 **IN-001**。\n")
	r, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Findings) != 0 {
		t.Fatalf("body bold must not count as definition: %+v", r.Findings)
	}
	writeFile(t, root, "evospec/specs/other/acceptance.md", "### E2E-001 · 乙\n")
	r, err = Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if findFinding(r, "evospec/specs/other/acceptance.md:1", StateCollision) == nil {
		t.Fatalf("heading definition collision missing: %+v", r.Findings)
	}
}

func TestUnsafeEscapeAndUTF8(t *testing.T) {
	root := healthyProject(t)
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "secret.md"), []byte("# secret\n"), 0644); err != nil {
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
	if err := os.WriteFile(filepath.Join(root, "evospec", "bad.md"), []byte{0xff, 0xfe, 'x'}, 0644); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "evospec/devlog.md", "archive/2026-01-02-0001-demo archive/2026-01-03-0002-old\n")
	r, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if findFinding(r, "evospec/escape.md", StateUnsafe) == nil {
		t.Fatalf("missing escape unsafe: %+v", r.Findings)
	}
	if findFinding(r, "evospec/archive/2026-01-03-0002-old/leak.md", StateUnsafe) == nil {
		t.Fatalf("missing archive leak unsafe: %+v", r.Findings)
	}
	if findFinding(r, "evospec/bad.md", StateUnsafe) == nil {
		t.Fatalf("missing utf8 unsafe: %+v", r.Findings)
	}
}

func TestArchiveWarnings(t *testing.T) {
	root := healthyProject(t)
	writeFile(t, root, "evospec/archive/2026-01-02-0001-demo/change.md", "旧锚点 [x](missing.md#旧标题)\n")
	writeFile(t, root, "evospec/archive/2026-02-02-0001-other/change.md", "# 同号\n")
	writeFile(t, root, "evospec/changes/0001-dup/change.md", "# 变更同号\n")
	writeFile(t, root, "evospec/devlog.md", "只记录了 archive/2026-01-02-0001-demo\n")
	r, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Findings) != 0 {
		t.Fatalf("archive issues should stay warnings: %+v", r.Findings)
	}
	var sawArchiveBroken, sawChangeDup, sawDevlogMiss bool
	for _, w := range r.Warnings {
		switch {
		case w == "evospec/archive/2026-01-02-0001-demo/change.md:1 断链：missing.md#旧标题" || strings.HasPrefix(w, "evospec/archive/2026-01-02-0001-demo/change.md:1 "):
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
	if !strings.Contains(r.Summary, "另有") || !strings.Contains(r.Summary, "条提示") {
		t.Fatalf("summary should mention warnings: %q", r.Summary)
	}
}

func TestEmptyAndGuidanceOnly(t *testing.T) {
	empty := t.TempDir()
	r, err := Check(empty)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Empty || r.Summary != "未发现 evospec/ 项目知识目录" || len(r.Findings) != 0 || len(r.Warnings) != 0 {
		t.Fatalf("%+v", r)
	}
	guided := t.TempDir()
	writeFile(t, guided, "evospec/guidance.md", "# 引导\n")
	r, err = Check(guided)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Empty || r.Summary != "未发现项目知识资料，仅检测到项目引导" {
		t.Fatalf("%+v", r)
	}
}

func TestGuidanceOnlyUnsafeSymlink(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "evospec"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outside, "guidance.md"), []byte("# 外\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outside, "guidance.md"), filepath.Join(root, "evospec", "guidance.md")); err != nil {
		t.Fatal(err)
	}
	r, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if r.Empty || findFinding(r, "evospec/guidance.md", StateUnsafe) == nil {
		t.Fatalf("guidance escape must be unsafe: %+v", r)
	}
}

func TestOutsideRelativeLink(t *testing.T) {
	root := healthyProject(t)
	writeFile(t, root, "evospec/notes.md", "[逃逸](../../../outside.md)\n")
	r, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if findFinding(r, "evospec/notes.md:1", StateUnsafe) == nil {
		t.Fatalf("outside link must be unsafe: %+v", r.Findings)
	}
	for _, f := range r.Findings {
		if f.State == StateBroken {
			t.Fatalf("outside link must not be broken: %+v", r.Findings)
		}
	}
}

func TestSlugCollisionAndDoubleHyphen(t *testing.T) {
	if got := gfmSlug("D-0013 · 使用已交付的 EvoSpec 开发后续版本"); got != "d-0013--使用已交付的-evospec-开发后续版本" {
		t.Fatalf("slug=%q", got)
	}
	src := "# foo\n# foo-1\n# foo\n"
	slugs := headingSlugs(src)
	if !slugs["foo"] || !slugs["foo-1"] || !slugs["foo-2"] {
		t.Fatalf("%v", slugs)
	}
}

func TestNULMarkdown(t *testing.T) {
	root := healthyProject(t)
	if err := os.WriteFile(filepath.Join(root, "evospec", "nul.md"), []byte("ok\x00no"), 0644); err != nil {
		t.Fatal(err)
	}
	r, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if findFinding(r, "evospec/nul.md", StateUnsafe) == nil {
		t.Fatalf("%+v", r.Findings)
	}
}

func TestInlineCodeLinkTextAndParensAndQuery(t *testing.T) {
	root := healthyProject(t)
	writeFile(t, root, "evospec/notes.md", "[`foo`](a(b).md)\n[查询](../docs/query.md?q=1#章节)\n[坏查询](../docs/query.md?q=1#没有)\n")
	r, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if findFinding(r, "evospec/notes.md:3", StateBroken) == nil {
		t.Fatalf("query anchor should be checked: %+v", r.Findings)
	}
	for _, f := range r.Findings {
		if f.Path == "evospec/notes.md:1" || f.Path == "evospec/notes.md:2" {
			t.Fatalf("valid parsed links should pass: %+v", r.Findings)
		}
	}
}

func TestSymlinkLoopNoFalseCollision(t *testing.T) {
	root := healthyProject(t)
	if err := os.Symlink(".", filepath.Join(root, "evospec", "specs", "loop")); err != nil {
		t.Fatal(err)
	}
	r, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if findFinding(r, "evospec/specs/loop", StateUnsafe) == nil {
		t.Fatalf("loop should be unsafe: %+v", r.Findings)
	}
	for _, f := range r.Findings {
		if f.State == StateCollision {
			t.Fatalf("loop must not invent collisions: %+v", r.Findings)
		}
	}
}

func TestLinkToInternalSpecialFile(t *testing.T) {
	root := healthyProject(t)
	if err := os.MkdirAll(filepath.Join(root, "docs"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "docs"), filepath.Join(root, "docs", "self")); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "evospec/notes.md", "[目录](../docs)\n")
	r, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Findings) != 0 {
		t.Fatalf("in-project directory link should be allowed: %+v", r.Findings)
	}
}

func TestExtractInlineCodeLink(t *testing.T) {
	links := extractLinks("[`evospec-explore`](../../../../resources/skills/evospec-explore/SKILL.md)\n")
	if len(links) != 1 || links[0].Target != "../../../../resources/skills/evospec-explore/SKILL.md" {
		t.Fatalf("%+v", links)
	}
	links = extractLinks("[括号](a(b).md)\n")
	if len(links) != 1 || links[0].Target != "a(b).md" {
		t.Fatalf("%+v", links)
	}
	path, frag, external := splitTarget("file.md?q=1#sec")
	if external || path != "file.md" || frag != "sec" {
		t.Fatalf("path=%q frag=%q external=%v", path, frag, external)
	}
	links = extractLinks("[`a]b`](broken.md)\n")
	if len(links) != 1 || links[0].Target != "broken.md" {
		t.Fatalf("%+v", links)
	}
	links = extractLinks("[`a[b`](broken.md)\n")
	if len(links) != 1 || links[0].Target != "broken.md" {
		t.Fatalf("%+v", links)
	}
}

func TestInlineCodeBracketLinkReportsBroken(t *testing.T) {
	root := healthyProject(t)
	writeFile(t, root, "evospec/notes.md", "[`a]b`](broken.md)\n")
	r, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if findFinding(r, "evospec/notes.md:1", StateBroken) == nil {
		t.Fatalf("%+v", r.Findings)
	}
}

func TestTwoDirSymlinksToSameTargetAreNotCycle(t *testing.T) {
	root := healthyProject(t)
	if err := os.MkdirAll(filepath.Join(root, "docs"), 0755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "docs/readme.md", "# docs\n")
	if err := os.Symlink("../docs", filepath.Join(root, "evospec", "a")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../docs", filepath.Join(root, "evospec", "b")); err != nil {
		t.Fatal(err)
	}
	r, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range r.Findings {
		if f.State == StateUnsafe && (f.Path == "evospec/a" || f.Path == "evospec/b") {
			t.Fatalf("shared target must not be reported as cycle: %+v", r.Findings)
		}
	}
}

func TestEvospecSymlinkKeepsLogicalPrefix(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "kb/guidance.md", "# 引导\n")
	writeFile(t, root, "kb/devlog.md", "archive/2026-01-02-0001-demo\n")
	writeFile(t, root, "kb/decision.md", "### D-0001 · 甲\n")
	writeFile(t, root, "kb/specs/one/acceptance.md", "### E2E-001 · 甲\n")
	writeFile(t, root, "kb/specs/two/acceptance.md", "### E2E-001 · 乙\n")
	writeFile(t, root, "kb/archive/2026-01-02-0001-demo/change.md", "旧链 [x](missing.md)\n")
	if err := os.Symlink("kb", filepath.Join(root, "evospec")); err != nil {
		t.Fatal(err)
	}
	r, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if findFinding(r, "evospec/specs/two/acceptance.md:1", StateCollision) == nil {
		t.Fatalf("logical specs collision missing: %+v", r.Findings)
	}
	for _, f := range r.Findings {
		if f.State == StateBroken {
			t.Fatalf("archive broken must stay warning: %+v", r.Findings)
		}
	}
	found := false
	for _, w := range r.Warnings {
		if w == "evospec/archive/2026-01-02-0001-demo/change.md:1 断链：missing.md" {
			found = true
		}
	}
	if !found {
		t.Fatalf("archive warning missing: %v", r.Warnings)
	}
}

func TestAliasOrderDoesNotHideSpecsCollision(t *testing.T) {
	for _, alias := range []string{"alias", "zalias"} {
		t.Run(alias, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, root, "kb/guidance.md", "# 引导\n")
			writeFile(t, root, "kb/devlog.md", "archive/2026-01-02-0001-demo\n")
			writeFile(t, root, "kb/decision.md", "### D-0001 · 甲\n")
			writeFile(t, root, "kb/specs/acceptance.md", "### E2E-001 · 甲\n### E2E-001 · 乙\n")
			writeFile(t, root, "kb/archive/2026-01-02-0001-demo/change.md", "# 归档\n")
			if err := os.Symlink("specs", filepath.Join(root, "kb", alias)); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink("kb", filepath.Join(root, "evospec")); err != nil {
				t.Fatal(err)
			}
			r, err := Check(root)
			if err != nil {
				t.Fatal(err)
			}
			if findFinding(r, "evospec/specs/acceptance.md:2", StateCollision) == nil {
				t.Fatalf("alias %s hid specs collision: %+v", alias, r.Findings)
			}
		})
	}
}

func TestExtensionlessAliasDoesNotHideAcceptanceScan(t *testing.T) {
	root := healthyProject(t)
	writeFile(t, root, "evospec/specs/acceptance.md", "### E2E-001 · 甲\n### E2E-001 · 乙\n[断](missing.md)\n")
	if err := os.Symlink("specs/acceptance.md", filepath.Join(root, "evospec", "alias")); err != nil {
		t.Fatal(err)
	}
	r, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if r.Files == 0 {
		t.Fatalf("expected scanned markdown files, got %+v", r)
	}
	if findFinding(r, "evospec/specs/acceptance.md:2", StateCollision) == nil {
		t.Fatalf("collision hidden by alias: %+v", r.Findings)
	}
	if findFinding(r, "evospec/specs/acceptance.md:3", StateBroken) == nil {
		t.Fatalf("broken link hidden by alias: %+v", r.Findings)
	}
}

func TestMarkdownAliasDoesNotHideAcceptanceCollision(t *testing.T) {
	for _, alias := range []string{"alias.md", "zalias.md"} {
		t.Run(alias, func(t *testing.T) {
			root := healthyProject(t)
			writeFile(t, root, "evospec/specs/acceptance.md", "### E2E-001 · 甲\n### E2E-001 · 乙\n")
			if err := os.Symlink("acceptance.md", filepath.Join(root, "evospec", "specs", alias)); err != nil {
				t.Fatal(err)
			}
			r, err := Check(root)
			if err != nil {
				t.Fatal(err)
			}
			if findFinding(r, "evospec/specs/acceptance.md:2", StateCollision) == nil {
				t.Fatalf("alias %s hid collision: %+v", alias, r.Findings)
			}
		})
	}
}

func TestMarkdownAliasDoesNotHideRelativeBrokenLink(t *testing.T) {
	for _, alias := range []string{"a.md", "z.md"} {
		t.Run(alias, func(t *testing.T) {
			root := healthyProject(t)
			writeFile(t, root, "evospec/specs/guide.md", "# 指南\n")
			writeFile(t, root, "evospec/specs/module/acceptance.md", "# 模块\n\n[x](guide.md)\n")
			if err := os.Symlink("module/acceptance.md", filepath.Join(root, "evospec", "specs", alias)); err != nil {
				t.Fatal(err)
			}
			r, err := Check(root)
			if err != nil {
				t.Fatal(err)
			}
			if findFinding(r, "evospec/specs/module/acceptance.md:3", StateBroken) == nil {
				t.Fatalf("alias %s hid broken relative link: %+v", alias, r.Findings)
			}
		})
	}
}
