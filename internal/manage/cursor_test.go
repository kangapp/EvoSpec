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

func TestCursorSharesExistingSkills(t *testing.T) {
	for _, native := range []string{hosts.Codex, hosts.Claude} {
		for _, scope := range []string{hosts.Project, hosts.User} {
			t.Run(native+"-"+scope, func(t *testing.T) {
				home, root := fixture(t)
				o := Options{Operation: "install", Object: "skills", Hosts: []string{native}, Project: root, Scopes: []string{scope}}
				r := expect(t, Prepare(o).Execute(), "success", true)
				dir := r.Results[0].Path
				o.Hosts = []string{hosts.Cursor}
				reuse := expect(t, Prepare(o).Execute(), "success", false)
				if reuse.Results[0].Path != dir || hosts.Exists(filepath.Join(home, ".cursor")) || hosts.Exists(filepath.Join(root, ".cursor")) {
					t.Fatal(reuse)
				}
				o.Operation = "uninstall"
				expect(t, Prepare(o).Execute(), "action_required", false, "SHARED_ENTRY")
				o.Hosts = []string{native}
				expect(t, Prepare(o).Execute(), "action_required", false, "SHARED_ENTRY")
				o.Hosts = []string{hosts.Cursor, native}
				removed := expect(t, Prepare(o).Execute(), "success", true)
				if len(removed.Results) != 1 || hosts.Exists(filepath.Join(dir, resources.Names[0])) {
					t.Fatal(removed)
				}
			})
		}
	}
}

func TestCursorCombinationOrder(t *testing.T) {
	for _, target := range [][]string{{hosts.Cursor}, {hosts.Cursor, hosts.Codex}, {hosts.Cursor, hosts.Claude}, {hosts.Cursor, hosts.Claude, hosts.Codex}} {
		t.Run(hosts.CSV(target), func(t *testing.T) {
			_, root := fixture(t)
			o := Options{Operation: "enable", Hosts: target, Scopes: []string{hosts.Project}, Project: root}
			p := Prepare(o)
			expect(t, p.Preview(), "success", false)
			r := expect(t, p.Execute(), "success", true)
			expect(t, Prepare(o).Execute(), "success", false)
			want := 2
			if len(target) == 2 && target[1] == hosts.Claude {
				want = 3
			}
			if len(target) == 3 {
				want = 4
			}
			if len(r.Results) != want || hosts.Exists(filepath.Join(root, ".cursor")) || bytes.Count(read(t, filepath.Join(root, "AGENTS.md")), []byte(endMarker)) != 1 {
				t.Fatal(r)
			}
			if len(target) == 2 && target[1] == hosts.Claude && hosts.Exists(filepath.Join(root, ".agents")) {
				t.Fatal("unnecessary duplicate")
			}
			o.Operation = "check"
			o.Hosts = []string{hosts.Cursor}
			q := expect(t, Prepare(o).Execute(), "success", false)
			if q.Observations.Adoption != "enabled" || q.Results[len(q.Results)-1].State != "complete" {
				t.Fatal(q)
			}
			o.Operation = "disable"
			expect(t, Prepare(o).Execute(), "action_required", false, "SHARED_ENTRY")
			o.Hosts = nil
			expect(t, Prepare(o).Execute(), "success", true)
		})
	}
}

func TestCursorIndependentGuide(t *testing.T) {
	_, root := fixture(t)
	override := filepath.Join(root, "AGENTS.override.md")
	common := filepath.Join(root, "AGENTS.md")
	rule := filepath.Join(root, ".cursor", "rules", "evospec.mdc")
	save(t, override, []byte("active"))
	save(t, common, []byte("keep"))
	o := Options{Operation: "enable", Object: "guidance", Hosts: []string{hosts.Cursor, hosts.Codex}, Project: root}
	expect(t, Prepare(o).Execute(), "success", true)
	expect(t, Prepare(o).Execute(), "success", false)
	first := read(t, rule)
	if !bytes.HasPrefix(first, []byte(cursorHeader)) || !bytes.Contains(first, resources.Guide) || string(read(t, common)) != "keep" {
		t.Fatal("wrong native entry")
	}
	o.Hosts = []string{hosts.Cursor}
	o.Operation = "disable"
	save(t, rule, bytes.Replace(first, []byte("alwaysApply: true"), []byte("alwaysApply: false"), 1))
	expect(t, Prepare(o).Execute(), "action_required", false, "OWNERSHIP_UNKNOWN")
	save(t, rule, bytes.ReplaceAll(first, []byte("\n"), []byte("\r\n")))
	expect(t, Prepare(o).Execute(), "success", true)
	if hosts.Exists(rule) || !bytes.Contains(read(t, override), resources.Guide) {
		t.Fatal("removed other host or retained owned rule")
	}
}

func TestCursorUserRuleAndNativeSkills(t *testing.T) {
	_, root := fixture(t)
	rule := filepath.Join(root, ".cursor", "rules", "evospec.mdc")
	save(t, rule, []byte("other"))
	o := Options{Operation: "enable", Hosts: []string{hosts.Cursor}, Scopes: []string{hosts.Project}, Project: root}
	expect(t, Prepare(o).Execute(), "partial", true, "OWNERSHIP_UNKNOWN")
	if string(read(t, rule)) != "other" || hosts.Exists(filepath.Join(root, "AGENTS.md")) {
		t.Fatal("bypassed conflicting rule")
	}
	if err := os.Rename(filepath.Join(root, ".agents", "skills"), filepath.Join(root, ".cursor", "skills")); err != nil {
		t.Fatal(err)
	}
	o.Operation = "uninstall"
	expect(t, Prepare(o).Execute(), "success", true)
	if string(read(t, rule)) != "other" {
		t.Fatal("lost unrelated rule")
	}
}

func TestCursorOnlyProjectCanBeFoundAgain(t *testing.T) {
	_, root := fixture(t)
	save(t, filepath.Join(root, "AGENTS.override.md"), []byte("Codex only"))
	o := Options{Operation: "enable", Object: "guidance", Hosts: []string{hosts.Cursor}, Project: root}
	expect(t, Prepare(o).Execute(), "success", true)
	o.Project, o.Operation = "", "check"
	r := expect(t, Prepare(o).Execute(), "success", false)
	if r.Observations.Project != root || r.Observations.Adoption != "enabled" {
		t.Fatal(r)
	}
	o.Operation = "disable"
	expect(t, Prepare(o).Execute(), "success", true)
}

func TestCursorMixedRemovalRespectsActualGroup(t *testing.T) {
	_, root := fixture(t)
	o := codex("install", root)
	o.Scopes = []string{hosts.Project}
	r := expect(t, Prepare(o).Execute(), "success", true)
	dir := r.Results[0].Path
	o.Operation = "uninstall"
	o.Hosts = []string{hosts.Cursor, hosts.Claude}
	blocked := expect(t, Prepare(o).Execute(), "action_required", false, "SHARED_ENTRY")
	if blocked.Issues[0].Path != dir || !hosts.Exists(filepath.Join(dir, resources.Names[0])) {
		t.Fatal(blocked)
	}
	o.Hosts = append(o.Hosts, hosts.Codex)
	expect(t, Prepare(o).Execute(), "success", true)
}

func TestCursorDifferentCandidates(t *testing.T) {
	_, root := fixture(t)
	seedRelease(t, root, "0.0.9")
	expect(t, Prepare(codex("install", root)).Execute(), "success", true)
	o := Options{Operation: "check", Object: "skills", Hosts: []string{hosts.Cursor}, Project: root}
	q := expect(t, Prepare(o).Execute(), "success", false)
	if len(q.Results) != 2 || len(q.Warnings) == 0 {
		t.Fatal(q)
	}
	o.Operation = "update"
	r := expect(t, Prepare(o).Execute(), "success", false)
	if !strings.Contains(strings.Join(r.Warnings, " "), "项目 Skill 更新") {
		t.Fatal(r)
	}
	conflict := filepath.Join(root, ".cursor", "skills", resources.Names[0], "SKILL.md")
	save(t, conflict, []byte("local change"))
	o.Operation, o.Object = "enable", ""
	o.Scopes, o.Hosts = []string{hosts.Project}, []string{hosts.Codex, hosts.Cursor}
	r = expect(t, Prepare(o).Execute(), "success", true)
	if !strings.Contains(strings.Join(r.Warnings, " "), filepath.Dir(filepath.Dir(conflict))) ||
		string(read(t, conflict)) != "local change" {
		t.Fatal("missed alternate discovery conflict", r)
	}
}

func TestCursorDoesNotOwnDefaultClaudeConfig(t *testing.T) {
	home, root := fixture(t)
	o := Options{Operation: "install", Object: "skills", Hosts: []string{hosts.Claude}, Project: root}
	dir := expect(t, Prepare(o).Execute(), "success", true).Results[0].Path
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(home, "other-profile"))
	o.Operation, o.Hosts = "uninstall", []string{hosts.Cursor}
	expect(t, Prepare(o).Execute(), "action_required", false, "SHARED_ENTRY")
	if !hosts.Exists(filepath.Join(dir, resources.Names[0])) {
		t.Fatal("removed an entry shared with Claude Code's default profile")
	}
}
