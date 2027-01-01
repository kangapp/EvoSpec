package knowledge

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func checkProject(t *testing.T, root string) Report {
	t.Helper()
	r, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestShardedDecisions(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "evospec/decision.md", "# 决策\n| [D-0001](#d-0001) |\n### D-0001\n")
	const shard = "evospec/decisions/superseded.md"
	writeFile(t, root, shard, "### D-0002\n~~~\n### D-0001\n~~~\n<!--\n### D-0001\n-->\n### D-00010\n")
	writeFile(t, root, "evospec/decisions/nested/old.md", "### D-0001\n")
	writeFile(t, root, "evospec/decisions/old.txt", "### D-0001\n")
	if r := checkProject(t, root); len(r.Findings) != 0 {
		t.Fatalf("unexpected decision findings: %+v", r.Findings)
	}

	writeFile(t, root, shard, "# 旧决策\n### D-0001\n")
	want := Finding{shard + ":2", StateCollision, "决策编号重复：D-0001（首次定义于 evospec/decision.md:3）"}
	if r := checkProject(t, root); !slices.Equal(r.Findings, []Finding{want}) {
		t.Fatalf("decision collision: %+v", r.Findings)
	}
}

func TestShardedDecisionsWithoutUsableMain(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "evospec/decisions/z.md", "### D-0002\n")
	writeFile(t, root, "evospec/decisions/a.md", "# 旧决策\n### D-0002\n### D-0003\n### D-0003\n")
	want := []Finding{
		{"evospec/decisions/a.md:4", StateCollision, "决策编号重复：D-0003（首次定义于第 3 行）"},
		{"evospec/decisions/z.md:1", StateCollision, "决策编号重复：D-0002（首次定义于 evospec/decisions/a.md:2）"},
	}
	if r := checkProject(t, root); !slices.Equal(r.Findings, want) {
		t.Fatalf("without main: %+v", r.Findings)
	}
	writeFile(t, root, "evospec/decision.md", "### D-0002\n\x00")
	r := checkProject(t, root)
	if len(r.Findings) != 3 || findFinding(r, "evospec/decision.md", StateUnsafe) == nil || !slices.Equal(r.Findings[1:], want) {
		t.Fatalf("unsafe main: %+v", r.Findings)
	}
}

func TestShardedDecisionAliasAndCopy(t *testing.T) {
	root := t.TempDir()
	const body = "### D-0001\n"
	writeFile(t, root, "evospec/decision.md", body)
	writeFile(t, root, "evospec/decisions/copy.md", body)
	if err := os.Symlink("../decision.md", filepath.Join(root, "evospec", "decisions", "alias.md")); err != nil {
		t.Fatal(err)
	}
	want := Finding{"evospec/decisions/copy.md:1", StateCollision, "决策编号重复：D-0001（首次定义于 evospec/decision.md:1）"}
	if r := checkProject(t, root); !slices.Equal(r.Findings, []Finding{want}) {
		t.Fatalf("only the copy should collide: %+v", r.Findings)
	}
}

const shardWarning = "归档目录未在 evospec/devlog.md 或 evospec/devlog/*.md 中记录：archive/"

func TestShardedDevlogCoverage(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"one", "two", "three"} {
		writeFile(t, root, "evospec/archive/"+name+"/change.md", "# 归档\n")
	}
	writeFile(t, root, "evospec/devlog/2026.md", "[一](../archive/one/change.md)\n")
	writeFile(t, root, "evospec/devlog/2026-q4.md", "[二](../archive/two/change.md)\n")
	if r := checkProject(t, root); len(r.Findings) != 0 || !slices.Equal(r.Warnings, []string{shardWarning + "three"}) {
		t.Fatalf("without main: %+v", r)
	}
	writeFile(t, root, "evospec/devlog.md", "[三](archive/three/change.md)\x00")
	r := checkProject(t, root)
	if len(r.Findings) != 1 || findFinding(r, "evospec/devlog.md", StateUnsafe) == nil || !slices.Equal(r.Warnings, []string{shardWarning + "three"}) {
		t.Fatalf("unsafe main: %+v", r)
	}
	writeFile(t, root, "evospec/devlog.md", "[三](archive/three/)\n")
	if r := checkProject(t, root); len(r.Findings) != 0 || len(r.Warnings) != 0 {
		t.Fatalf("combined coverage: %+v", r)
	}
}

func TestShardedDevlogSymlinkParent(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "evospec/archive/demo/change.md", "# 归档\n")
	writeFile(t, root, "other/archive/demo/change.md", "# 同名归档\n")
	writeFile(t, root, "other/logs/2026.md", "[同名归档](../archive/demo/change.md)\n")
	if err := os.Symlink("../other/logs", filepath.Join(root, "evospec", "devlog")); err != nil {
		t.Fatal(err)
	}
	if r := checkProject(t, root); len(r.Findings) != 0 || !slices.Equal(r.Warnings, []string{shardWarning + "demo"}) {
		t.Fatalf("link to a different physical archive: %+v", r)
	}
}

func TestShardedDevlogExactTarget(t *testing.T) {
	root := t.TempDir()
	const name = "2026-12-30-0001-a"
	writeFile(t, root, "evospec/archive/"+name+"/change.md", "# 短名\n")
	writeFile(t, root, "evospec/archive/"+name+"-extra/change.md", "# 长名\n")
	writeFile(t, root, "evospec/devlog.md", "正文 archive/"+name+"\n")
	writeFile(t, root, "evospec/devlog/2026.md", "[长名](../archive/"+name+"-extra/change.md)\n")
	r := checkProject(t, root)
	want := []string{
		"变更编号 0001 重复出现：evospec/archive/" + name + "、evospec/archive/" + name + "-extra",
		shardWarning + name,
	}
	if len(r.Findings) != 0 || !slices.Equal(r.Warnings, want) {
		t.Fatalf("prefix match: %+v", r)
	}
}

func TestShardedDevlogInvalidReferences(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "evospec/archive/demo/change.md", "# 归档\n")
	writeFile(t, root, "evospec/archive/demo/notes.md", "# 笔记\n")
	writeFile(t, root, "evospec/devlog/nested/old.md", "[归档](../../archive/demo/)\n")
	writeFile(t, root, "evospec/devlog/old.txt", "[归档](../archive/demo/)\n")
	writeFile(t, root, "evospec/devlog/2026.md", `[错层](archive/demo/change.md)
[非入口](../archive/demo/notes.md)
<!-- [注释](../archive/demo/change.md) -->
~~~
[示例](../archive/demo/)
~~~
`)
	r := checkProject(t, root)
	if len(r.Findings) != 1 || findFinding(r, "evospec/devlog/2026.md:1", StateBroken) == nil || !slices.Equal(r.Warnings, []string{shardWarning + "demo"}) {
		t.Fatalf("wrong-level link must be broken and archive missing: %+v", r)
	}
}

func TestNoDirectDevlogShardKeepsLegacyMatching(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "evospec/archive/demo/change.md", "# 归档\n")
	writeFile(t, root, "evospec/devlog/nested/old.md", "# 旧卷\n")
	writeFile(t, root, "evospec/devlog/notes.txt", "笔记\n")
	if r := checkProject(t, root); len(r.Warnings) != 0 {
		t.Fatalf("missing main: %v", r.Warnings)
	}
	writeFile(t, root, "evospec/devlog.md", "archive/demo\n")
	if r := checkProject(t, root); len(r.Warnings) != 0 {
		t.Fatalf("legacy plain text: %v", r.Warnings)
	}
	writeFile(t, root, "evospec/devlog.md", "")
	if r := checkProject(t, root); !slices.Equal(r.Warnings, []string{"归档目录未在 evospec/devlog.md 中记录：archive/demo"}) {
		t.Fatalf("empty main: %v", r.Warnings)
	}
}

func requireSingleUnsafe(t *testing.T, r Report, rel string) {
	t.Helper()
	if len(r.Findings) != 1 || findFinding(r, rel, StateUnsafe) == nil || len(r.Warnings) != 0 {
		t.Fatalf("want only one unsafe finding for %s, got %+v", rel, r)
	}
}

func TestUnsafeShardPaths(t *testing.T) {
	for _, dir := range []string{"evospec/devlog", "evospec/decisions"} {
		for _, tc := range []struct{ name, suffix, target string }{
			{"regular", "", ""},
			{"ancestor", "", "."},
			{"loop", "", filepath.Base(dir)},
			{"escape", "", "../../outside"},
			{"shardEscape", "/bad.md", "../../../outside"},
			{"nestedEscape", "/nested/bad.txt", "../../../../outside"},
		} {
			t.Run(dir+"/"+tc.name, func(t *testing.T) {
				root := t.TempDir()
				writeFile(t, root, "evospec/decision.md", "### D-0001\n")
				writeFile(t, root, "evospec/other.md", "### D-0001\n")
				writeFile(t, root, "evospec/archive/demo/change.md", "# 归档\n")
				writeFile(t, root, "evospec/devlog.md", "archive/demo\n")
				rel := dir + tc.suffix
				if tc.target == "" {
					writeFile(t, root, rel, "普通文件\n")
				} else {
					path := filepath.Join(root, rel)
					if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
						t.Fatal(err)
					}
					if err := os.Symlink(tc.target, path); err != nil {
						t.Fatal(err)
					}
				}
				requireSingleUnsafe(t, checkProject(t, root), rel)
			})
		}
	}
}
