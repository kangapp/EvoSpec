package manage

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"evospec/internal/hosts"
	"evospec/resources"
)

func TestSharedIndexLifecycle(t *testing.T) {
	_, root := fixture(t)
	original := []byte("\uFEFF# 原有项目约定\r\n不要改动")
	entry := filepath.Join(root, "AGENTS.md")
	body := filepath.Join(root, "evospec", "guidance.md")
	save(t, entry, original)
	o := Options{Operation: "enable", Object: "guidance", Hosts: hosts.All, Project: root}
	expect(t, Prepare(o).Preview(), "success", false)
	if hosts.Exists(body) || !bytes.Equal(read(t, entry), original) {
		t.Fatal("preview wrote files")
	}
	expect(t, Prepare(o).Execute(), "success", true)
	index := read(t, entry)
	if !bytes.HasPrefix(index, original) || !bytes.Contains(resources.LF(index), resources.Index) || bytes.Contains(index, []byte(resources.Version)) || !bytes.Contains(read(t, body), resources.Guide) || hosts.Exists(filepath.Join(root, ".claude")) {
		t.Fatal("expected a single versionless index and one full guide")
	}
	if err := os.Remove(body); err != nil {
		t.Fatal(err)
	}
	o.Operation = "check"
	r := expect(t, Prepare(o).Execute(), "success", false)
	if r.Observations.Adoption != "review_required" || r.Results[0].State != "incomplete" {
		t.Fatal(r)
	}
	o.Operation = "update"
	expect(t, Prepare(o).Execute(), "success", true)
	if !bytes.Equal(index, read(t, entry)) || !bytes.Contains(read(t, body), resources.Guide) {
		t.Fatal("failed to restore only the body")
	}
	edited := editGuideBody(t, read(t, body), "团队补充")
	save(t, body, edited)
	o.Operation = "check"
	o.Diff = true
	r = expect(t, Prepare(o).Execute(), "success", false)
	if r.Results[0].State != "modified" || !strings.Contains(r.Results[0].Diff, "团队补充") {
		t.Fatal(r)
	}
	o.Operation = "disable"
	expect(t, Prepare(o).Execute(), "action_required", false, "GUIDANCE_MODIFIED")
	if !bytes.Equal(index, read(t, entry)) || !bytes.Equal(edited, read(t, body)) {
		t.Fatal("split entry and body")
	}
	o.Operation = "update"
	r = expect(t, Prepare(o).Preview(), "action_required", false, "GUIDANCE_MODIFIED")
	o.Approvals = []string{r.Issues[0].Approval}
	expect(t, Prepare(o).Execute(), "success", true)
	o.Operation = "disable"
	o.Approvals = nil
	expect(t, Prepare(o).Execute(), "success", true)
	if !bytes.Equal(original, read(t, entry)) || hosts.Exists(body) {
		t.Fatal("incomplete cleanup")
	}
}

func TestForeignGuideAndClaudeSettings(t *testing.T) {
	_, root := fixture(t)
	entry := filepath.Join(root, "AGENTS.md")
	body := filepath.Join(root, "evospec", "guidance.md")
	claude := filepath.Join(root, "CLAUDE.md")
	save(t, claude, []byte("owner instructions"))
	save(t, body, []byte("team notes"))
	o := Options{Operation: "enable", Object: "guidance", Hosts: []string{hosts.Claude}, Project: root}
	expect(t, Prepare(o).Execute(), "action_required", false, "OWNERSHIP_UNKNOWN")
	if hosts.Exists(entry) || string(read(t, body)) != "team notes" {
		t.Fatal("overwrote unknown content")
	}
	if err := os.Remove(body); err != nil {
		t.Fatal(err)
	}
	r := expect(t, Prepare(o).Execute(), "success", true)
	if !strings.Contains(strings.Join(r.Warnings, " "), "CLAUDE.md") || !hosts.Exists(entry) || string(read(t, claude)) != "owner instructions" || hosts.Exists(filepath.Join(root, ".claude")) {
		t.Fatal(r)
	}
	o.Operation = "check"
	if Prepare(o).Execute().Results[0].State != "import_risk" {
		t.Fatal("missing warning")
	}
}

func TestLegacyClaudeMigration(t *testing.T) {
	_, root := fixture(t)
	rule := filepath.Join(root, ".claude", "rules", "evospec.md")
	entry := filepath.Join(root, "AGENTS.md")
	body := filepath.Join(root, "evospec", "guidance.md")
	// Keep the legacy payload and its baseline independent of the current guide.
	const v = "0.0.8"
	legacy := []byte("## 本项目已启用 EvoSpec " + v + "\n\n旧版 Claude 规则\n")
	prev := resources.Previous
	t.Cleanup(func() { resources.Previous = prev })
	resources.Previous = &resources.Baseline{
		Version: v, Guide: resources.Hash(legacy),
		Blocks: map[string]string{"created0": checksum(v, "created", 0, legacy)},
	}
	data := block{origin: "created", nl: "\n"}.render(v, legacy)
	save(t, rule, data)
	save(t, entry, []byte("~~~unclosed"))
	o := Options{Operation: "update", Object: "guidance", Project: root}
	expect(t, Prepare(o).Execute(), "action_required", false, "GUIDANCE_AMBIGUOUS")
	if !bytes.Equal(read(t, rule), data) || hosts.Exists(body) {
		t.Fatal("dropped working rule")
	}
	save(t, entry, []byte("keep"))
	save(t, rule, editGuideBody(t, data, "local"))
	expect(t, Prepare(o).Execute(), "action_required", false, "GUIDANCE_MODIFIED")
	if string(read(t, entry)) != "keep" || hosts.Exists(body) {
		t.Fatal("partial migration")
	}
	save(t, rule, data)
	expect(t, Prepare(o).Execute(), "success", true)
	if hosts.Exists(rule) || !bytes.Contains(read(t, entry), resources.Index) || !bytes.Contains(read(t, body), resources.Guide) {
		t.Fatal("missing migration")
	}
}
