package knowledge

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckChangesFormatsAndSafety(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "evospec/guidance.md", "# 引导\n")
	writeFile(t, root, "evospec/backlog.md", "# 后续事项\n- 待办一\n")
	writeFile(t, root, "evospec/archive/2027-01-01-0001-done/change.md", "# 0001 · 已归档\n\n成果验收 · 已完成\n")

	// Modern "阶段 · 状态 · 日期" format
	writeFile(t, root, "evospec/changes/0002-modern/change.md", "# 0002 · 现代变更\n\n开发实施 · 进行中 · 2027-01-02\n")
	// Legacy "**开发阶段：... ｜ 执行状态：...**" format without numeric prefix
	writeFile(t, root, "evospec/changes/hook-enhancement/change.md", "# 引导加载与恢复增强\n\n**开发阶段：共创　｜　执行状态：暂时搁置　｜　整理于 2026-12-20**\n")
	// Unparsed free-form prose
	writeFile(t, root, "evospec/changes/0003-freeform/change.md", "# 0003 · 自由笔记\n\n还在随便记录想法，还没定阶段。\n")
	// Missing change.md
	if err := os.MkdirAll(filepath.Join(root, "evospec", "changes", "0004-empty"), 0755); err != nil {
		t.Fatal(err)
	}
	// Unsafe symlink escaping root
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "secret.md"), []byte("# secret\n\n共创 · 进行中\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "evospec", "changes", "0005-escape"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outside, "secret.md"), filepath.Join(root, "evospec", "changes", "0005-escape", "change.md")); err != nil {
		t.Fatal(err)
	}
	// Unsafe invalid UTF-8
	if err := os.MkdirAll(filepath.Join(root, "evospec", "changes", "0006-badutf8"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "evospec", "changes", "0006-badutf8", "change.md"), []byte{0xff, 0xfe}, 0644); err != nil {
		t.Fatal(err)
	}

	rep, err := CheckChanges(root)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Empty || rep.ArchiveCount != 1 || !rep.HasBacklog {
		t.Fatalf("unexpected report meta: %+v", rep)
	}
	if len(rep.Entries) != 6 {
		t.Fatalf("got %d entries, want 6: %+v", len(rep.Entries), rep.Entries)
	}
	byDir := map[string]ChangeEntry{}
	for _, e := range rep.Entries {
		byDir[e.Dir] = e
	}

	if e := byDir["0002-modern"]; e.State != StateParsed || e.ID != "0002" || e.Phase != "开发实施" || e.Status != "进行中" || e.Title != "0002 · 现代变更" {
		t.Fatalf("0002-modern: %+v", e)
	}
	if e := byDir["hook-enhancement"]; e.State != StateParsed || e.ID != "" || e.Phase != "共创" || e.Status != "暂时搁置" {
		t.Fatalf("hook-enhancement: %+v", e)
	}
	if e := byDir["0003-freeform"]; e.State != StateUnparsed || e.Phase != "" || e.Status != "" {
		t.Fatalf("0003-freeform: %+v", e)
	}
	if e := byDir["0004-empty"]; e.State != StateMissing {
		t.Fatalf("0004-empty: %+v", e)
	}
	if e := byDir["0005-escape"]; e.State != StateUnsafe {
		t.Fatalf("0005-escape: %+v", e)
	}
	if e := byDir["0006-badutf8"]; e.State != StateUnsafe {
		t.Fatalf("0006-badutf8: %+v", e)
	}
	if !strings.Contains(rep.Summary, "6 项在途变更") || !strings.Contains(rep.Summary, "1 项已归档") || !strings.Contains(rep.Summary, "backlog.md") {
		t.Fatalf("unexpected summary: %q", rep.Summary)
	}
}

func TestCheckChangesEmptyCases(t *testing.T) {
	root := t.TempDir()
	rep, err := CheckChanges(root)
	if err != nil || !rep.Empty || rep.Summary != "未发现 evospec/ 项目知识目录" {
		t.Fatalf("no evospec: %+v err=%v", rep, err)
	}

	writeFile(t, root, "evospec/guidance.md", "# 引导\n")
	rep, err = CheckChanges(root)
	if err != nil || !rep.Empty || !strings.Contains(rep.Summary, "当前无在途变更") {
		t.Fatalf("no changes dir: %+v err=%v", rep, err)
	}

	if err := os.MkdirAll(filepath.Join(root, "evospec", "changes"), 0755); err != nil {
		t.Fatal(err)
	}
	rep, err = CheckChanges(root)
	if err != nil || !rep.Empty || !strings.Contains(rep.Summary, "当前无在途变更") {
		t.Fatalf("empty changes dir: %+v err=%v", rep, err)
	}
}
