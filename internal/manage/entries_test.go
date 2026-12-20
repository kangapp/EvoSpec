package manage

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"evospec/internal/hosts"
)

func TestChildImportAndDuplicates(t *testing.T) {
	_, root := fixture(t)
	save(t, filepath.Join(root, "CLAUDE.md"), []byte("@AGENTS.md\n"))
	o := codex("enable", root)
	o.Hosts = append(o.Hosts, hosts.Claude)
	o.Object = "guidance"
	expect(t, Prepare(o).Execute(), "success", true)
	sub := filepath.Join(root, "sub")
	if err := os.Mkdir(sub, 0755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(sub)
	o.Hosts = []string{hosts.Claude}
	expect(t, Prepare(o).Execute(), "action_required", false, "GUIDANCE_IMPORT_RISK")
	o.Operation = "check"
	r := expect(t, Prepare(o).Execute(), "success", false)
	if r.Results[0].State != "import_risk" {
		t.Fatal(r)
	}
	if hosts.Exists(filepath.Join(root, ".claude")) {
		t.Fatal("duplicate")
	}
}

func TestIndependentRuleAndExistingImport(t *testing.T) {
	_, root := fixture(t)
	save(t, filepath.Join(root, "CLAUDE.md"), []byte("@AGENTS.md\n"))
	o := codex("enable", root)
	o.Object = "guidance"
	o.Hosts = []string{hosts.Claude}
	expect(t, Prepare(o).Execute(), "success", true)
	o.Hosts = []string{hosts.Codex}
	expect(t, Prepare(o).Execute(), "action_required", false, "GUIDANCE_DUPLICATE")
	if hosts.Exists(filepath.Join(root, "AGENTS.md")) {
		t.Fatal("duplicate")
	}
}

func TestOverrideAndBudget(t *testing.T) {
	home, root := fixture(t)
	override := filepath.Join(root, "AGENTS.override.md")
	original := filepath.Join(root, "AGENTS.md")
	save(t, override, []byte{})
	save(t, original, []byte("other"))
	o := codex("enable", root)
	o.Object = "guidance"
	expect(t, Prepare(o).Execute(), "success", true)
	if !bytes.Contains(read(t, override), []byte(endMarker)) || string(read(t, original)) != "other" {
		t.Fatal("wrong priority")
	}
	o.Operation = "disable"
	expect(t, Prepare(o).Execute(), "success", true)
	if len(read(t, override)) != 0 {
		t.Fatal("should preserve empty override")
	}
	save(t, filepath.Join(home, ".codex", "config.toml"), []byte("project_doc_max_bytes=0"))
	o.Operation = "enable"
	expect(t, Prepare(o).Execute(), "action_required", false, "GUIDANCE_BUDGET")
}

func TestForeignRule(t *testing.T) {
	_, root := fixture(t)
	rule := filepath.Join(root, ".claude", "rules", "evospec.md")
	save(t, rule, []byte("user"))
	o := Options{Operation: "enable", Project: root, Hosts: []string{hosts.Claude}, Object: "guidance"}
	expect(t, Prepare(o).Execute(), "action_required", false, "OWNERSHIP_UNKNOWN")
	if string(read(t, rule)) != "user" {
		t.Fatal("overwrote existing rule")
	}
}

func TestFallbackMayBeShared(t *testing.T) {
	home, root := fixture(t)
	save(t, filepath.Join(home, ".codex", "config.toml"), []byte("project_doc_fallback_filenames = ['CLAUDE.md']"))
	path := filepath.Join(root, "CLAUDE.md")
	save(t, path, []byte("keep me\n"))
	o := codex("enable", root)
	o.Object = "guidance"
	o.Hosts = append(o.Hosts, hosts.Claude)
	expect(t, Prepare(o).Execute(), "success", true)
	if hosts.Exists(filepath.Join(root, ".claude")) || hosts.Exists(filepath.Join(root, "AGENTS.md")) {
		t.Fatal("extra entry")
	}
	o.Operation = "disable"
	o.Hosts = []string{hosts.Codex}
	expect(t, Prepare(o).Execute(), "action_required", false, "SHARED_ENTRY")
	o.Hosts = nil
	expect(t, Prepare(o).Execute(), "success", true)
	if string(read(t, path)) != "keep me\n" {
		t.Fatal("unrelated content")
	}
}

func TestAdoptionSeparateFromHostAndHistory(t *testing.T) {
	_, root := fixture(t)
	save(t, filepath.Join(root, "evospec", "decision.md"), []byte("曾经采用过"))
	check := Options{Operation: "check", Object: "guidance", Hosts: []string{hosts.Claude}, Project: root}
	r := Prepare(check).Execute()
	if r.Observations.Adoption != "not_detected" {
		t.Fatal(r)
	}
	o := codex("enable", root)
	o.Object = "guidance"
	expect(t, Prepare(o).Execute(), "success", true)
	r = Prepare(check).Execute()
	if r.Observations.Adoption != "enabled" || len(r.Observations.GuideSources) != 1 ||
		r.Results[0].State != "missing" || r.Observations.Current != "unknown" {
		t.Fatal(r)
	}
	path := filepath.Join(root, "AGENTS.md")
	save(t, path, bytes.Replace(read(t, path), []byte("evospec:end"), []byte("evospec:broken"), 1))
	if r = Prepare(check).Execute(); r.Observations.Adoption != "review_required" {
		t.Fatal(r)
	}
}

func TestRebaseOnlyExternalEdit(t *testing.T) {
	_, root := fixture(t)
	path := filepath.Join(root, "AGENTS.md")
	save(t, path, []byte("# EvoSpec: team notes"))
	o := codex("enable", root)
	o.Hosts = append(o.Hosts, hosts.Cursor)
	o.Object = "guidance"
	expect(t, Prepare(o).Execute(), "success", true)
	o.Operation = "disable"
	p := Prepare(o)
	save(t, path, append(read(t, path), []byte("extra\n")...))
	expect(t, p.Execute(), "success", true)
	if string(read(t, path)) != "# EvoSpec: team notes\nextra\n" {
		t.Fatal("user lines lost")
	}
	o.Operation = "enable"
	expect(t, Prepare(o).Execute(), "success", true)
	o.Operation = "disable"
	p = Prepare(o)
	changed := editGuideBody(t, read(t, path), "人工编辑")
	save(t, path, changed)
	expect(t, p.Execute(), "failed", false, "WRITE_FAILED")
	if !bytes.Equal(read(t, path), changed) {
		t.Fatal("edit lost")
	}
}
