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

正文引用 AC-TOOL-009～016 不算定义。
`)
	writeFile(t, root, "evospec/changes/cli-online-update/change.md", "# 无号变更\n")
	writeFile(t, root, "evospec/archive/2026-01-02-0001-demo/change.md", "# 归档\n")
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
`)
	writeFile(t, root, "evospec/space name.md", "# 空格\n")
	return root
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
	var broken int
	for _, f := range r.Findings {
		if f.State == StateBroken {
			broken++
		}
	}
	if broken < 2 {
		t.Fatalf("want broken findings, got %+v", r.Findings)
	}
}

func TestAcceptanceAndDecisionCollision(t *testing.T) {
	root := healthyProject(t)
	writeFile(t, root, "evospec/specs/other/acceptance.md", "| IN-001 | 重复定义 |\n- **AC-REG-007 · 示例**\n")
	writeFile(t, root, "evospec/specs/demo/acceptance.md", "| IN-001 | 原定义 |\n- **AC-REG-007 · 另一处**\n")
	writeFile(t, root, "evospec/decision.md", "### D-0001 · 甲\n\n### D-0001 · 乙\n")
	r, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	var collision int
	for _, f := range r.Findings {
		if f.State == StateCollision {
			collision++
		}
	}
	if collision < 3 {
		t.Fatalf("want collisions, got %+v", r.Findings)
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
	var unsafe int
	for _, f := range r.Findings {
		if f.State == StateUnsafe {
			unsafe++
		}
	}
	if unsafe < 3 {
		t.Fatalf("want unsafe findings, got %+v", r.Findings)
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
	joined := strings.Join(r.Warnings, "\n")
	for _, want := range []string{"missing.md", "0001", "archive/2026-02-02-0001-other"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("missing warning %q in %v", want, r.Warnings)
		}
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

func TestOutsideRelativeLink(t *testing.T) {
	root := healthyProject(t)
	writeFile(t, root, "evospec/notes.md", "[逃逸](../../../outside.md)\n")
	r, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Findings) == 0 || (r.Findings[0].State != StateUnsafe && r.Findings[0].State != StateBroken) {
		t.Fatalf("%+v", r.Findings)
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
	found := false
	for _, f := range r.Findings {
		if f.State == StateUnsafe && strings.Contains(f.Path, "nul.md") {
			found = true
		}
	}
	if !found {
		t.Fatalf("%+v", r.Findings)
	}
}
