package manage

import (
	"os"
	"path/filepath"
	"testing"

	"evospec/internal/hosts"
)

func TestAgentsLifecycle(t *testing.T) {
	_, root := fixture(t)
	o := Options{Operation: "install", Object: "skills", Hosts: []string{hosts.Agents}, Project: root, Scopes: []string{hosts.Project}}
	expect(t, Prepare(o).Execute(), "success", true)
	o.Operation, o.Object = "enable", ""
	o.Tools = []string{"impact"}
	expect(t, Prepare(o).Execute(), "success", true)
	o.Tools = nil
	o.Operation = "check"
	r := expect(t, Prepare(o).Execute(), "success", false)
	if r.Observations.Adoption != "enabled" || r.Results[0].State != "complete" {
		t.Fatal(r)
	}
	if err := os.Remove(filepath.Join(root, "evospec", "guidance.md")); err != nil {
		t.Fatal(err)
	}
	o.Operation = "update"
	expect(t, Prepare(o).Execute(), "success", true)
	o.Operation = "disable"
	expect(t, Prepare(o).Execute(), "action_required", false, "SHARED_ENTRY")
	o.Hosts = hosts.All
	expect(t, Prepare(o).Execute(), "success", true)
	o.Operation, o.Object, o.Hosts = "uninstall", "skills", []string{hosts.Agents}
	expect(t, Prepare(o).Execute(), "action_required", false, "SHARED_ENTRY")
	o.Object, o.Hosts = "", []string{hosts.Codex, hosts.Cursor}
	expect(t, Prepare(o).Execute(), "success", true)
}

func TestAgentsShareOnePlan(t *testing.T) {
	_, root := fixture(t)
	o := Options{Operation: "enable", Hosts: []string{hosts.Cursor, hosts.Agents, hosts.Codex}, Project: root, Scopes: []string{hosts.Project}, Tools: []string{"challenge"}}
	for _, op := range []string{"enable", "update", "uninstall"} {
		o.Operation = op
		r := expect(t, Prepare(o).Execute(), "success", op != "update")
		seen := map[string]bool{}
		for _, s := range r.Results {
			if seen[s.Path] || s.Host != "" && s.Host != "codex,agents,cursor" {
				t.Fatal(r)
			}
			seen[s.Path] = true
		}
		if !seen[filepath.Join(root, ".agents", "skills")] {
			t.Fatal(r)
		}
		o.Tools = nil
	}
}

func TestAgentsSharedRestore(t *testing.T) {
	_, root := fixture(t)
	o := Options{Operation: "install", Object: "skills", Hosts: []string{hosts.Agents, hosts.Codex}, Project: root, Scopes: []string{hosts.Project}}
	r := expect(t, Prepare(o).Execute(), "success", true)
	if err := os.RemoveAll(filepath.Join(r.Results[0].Path, "evospec-change")); err != nil {
		t.Fatal(err)
	}
	r = expect(t, Prepare(o).Execute(), "action_required", false, "SKILLS_INCOMPLETE")
	if len(r.Issues) != 1 || len(r.Results) != 1 || r.Results[0].Host != "codex,agents" {
		t.Fatal(r)
	}
	o.Hosts = append(o.Hosts, hosts.Cursor)
	r = expect(t, Prepare(o).Execute(), "action_required", false, "SKILLS_INCOMPLETE")
	if len(r.Issues) != 1 || len(r.Results) != 1 || r.Results[0].Host != "codex,agents,cursor" {
		t.Fatal(r)
	}
	o.Approvals = []string{r.Issues[0].Approval}
	expect(t, Prepare(o).Execute(), "success", true)
}
