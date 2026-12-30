package manage

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"evospec/internal/hosts"
	"evospec/resources"
)

func TestToolScopes(t *testing.T) {
	home, root := fixture(t)
	o := codex("enable", root)
	o.Tools = []string{"impact"}
	expect(t, Prepare(o).Execute(), "success", true)
	expect(t, Prepare(o).Execute(), "success", false)
	o.Tools = []string{"challenge"}
	expect(t, Prepare(o).Execute(), "action_required", false, "TOOL_SCOPE_REQUIRED")
	o.ToolScope = hosts.Project
	expect(t, Prepare(o).Execute(), "success", true)
	if hosts.Exists(filepath.Join(root, ".agents", "skills", resources.Names[0])) ||
		hosts.Exists(filepath.Join(home, ".agents", "evospec-challenge.json")) {
		t.Fatal("tool choice changed core scope")
	}
	o = Options{Operation: "install", Object: "tools", Hosts: []string{hosts.Codex}, Tools: []string{"impact"}, Scopes: []string{hosts.Project}}
	t.Chdir(t.TempDir()) // No Git metadata or managed entry in this working directory.
	expect(t, Prepare(o).Execute(), "action_required", false, "TARGET_REQUIRED")
	o.Project = root
	expect(t, Prepare(o).Execute(), "success", true)
	o.Operation = "uninstall"
	o.Hosts = nil
	r := expect(t, Prepare(o).Execute(), "success", true)
	if !strings.Contains(strings.Join(r.Warnings, " "), "另一范围") {
		t.Fatal(r)
	}
	o.Operation = "update"
	o.Tools = nil
	expect(t, Prepare(o).Execute(), "success", false)
	if hosts.Exists(filepath.Join(root, ".agents", "evospec-impact.json")) || !hosts.Exists(filepath.Join(home, ".agents", "evospec-impact.json")) || !hosts.Exists(filepath.Join(root, ".agents", "evospec-challenge.json")) {
		t.Fatal("wrong scope or reinstalled")
	}
}

func TestToolPreservation(t *testing.T) {
	for _, what := range []string{"missing record", "missing tree", "wrong pair", "extra script", "edited script", "changed since preview", "changed record", "restore", "concurrent restore"} {
		t.Run(what, func(t *testing.T) {
			home, _ := fixture(t)
			o := Options{Operation: "install", Object: "tools", Hosts: []string{hosts.Codex}, Tools: []string{"impact"}}
			r := expect(t, Prepare(o).Execute(), "success", true)
			item := r.Results[0]
			script := filepath.Join(item.Path, "scripts", "check.py")
			record := read(t, item.RecordPath)
			before := read(t, script)
			p := Prepare(Options{Operation: "uninstall"})
			expect(t, p.Preview(), "success", false)
			switch what {
			case "missing record":
				if err := os.Remove(item.RecordPath); err != nil {
					t.Fatal(err)
				}
			case "missing tree":
				if err := os.Rename(item.Path, filepath.Join(home, "manual")); err != nil {
					t.Fatal(err)
				}
				save(t, filepath.Join(item.Path, "SKILL.md"), []byte("manual"))
			case "wrong pair":
				_, other, _ := resources.BuildTool("impact", hosts.User, "")
				save(t, item.RecordPath, other)
			case "extra script":
				save(t, filepath.Join(item.Path, "scripts", "extra.py"), []byte("new"))
			case "edited script":
				save(t, script, []byte("edited"))
			case "changed since preview", "changed record":
				path := script
				if what == "changed record" {
					path = item.RecordPath
				}
				save(t, path, []byte("changed"))
				expect(t, p.Execute(), "failed", false, "WRITE_FAILED", "DEPENDENCY_BLOCKED")
				if string(read(t, path)) != "changed" {
					t.Fatal("lost edit")
				}
			case "restore", "concurrent restore":
				p.steps[0].verify = func() error {
					if what == "concurrent restore" {
						save(t, item.RecordPath, []byte("new"))
					}
					return errors.New("injected failure")
				}
				r := expect(t, p.Execute(), "failed", what == "concurrent restore", "VERIFY_FAILED", "DEPENDENCY_BLOCKED")
				if !bytes.Equal(read(t, script), before) {
					t.Fatal("tool not restored")
				}
				if what == "restore" {
					if !bytes.Equal(read(t, item.RecordPath), record) || r.Results[0].Outcome != "restored" {
						t.Fatal(r)
					}
				} else if string(read(t, item.RecordPath)) != "new" || r.Results[0].Outcome != "unverified" || r.Results[0].Version != "" || !strings.Contains(r.Issues[0].Impact, "恢复材料") {
					t.Fatal(r)
				}
				return
			}
			for _, op := range []string{"update", "uninstall"} {
				expect(t, Prepare(Options{Operation: op, Object: "tools", Tools: o.Tools}).Execute(), "action_required", false, "OWNERSHIP_UNKNOWN")
			}
			r = expect(t, Prepare(Options{Operation: "check", Object: "tools", Hosts: o.Hosts, Tools: o.Tools}).Execute(), "success", false)
			if r.Results[0].Ownership != "unknown" || r.Results[0].RecordPath != item.RecordPath {
				t.Fatal(r)
			}
		})
	}
}

func TestToolHostPaths(t *testing.T) {
	home, root := fixture(t)
	o := Options{Operation: "install", Object: "tools", Hosts: []string{hosts.Cursor, hosts.Claude, hosts.Codex}, Tools: []string{"impact"}, Scopes: []string{hosts.Project}, Project: root}
	r := expect(t, Prepare(o).Execute(), "success", true)
	if len(r.Results) != 2 || r.Results[0].Host != "codex,cursor" || r.Results[1].Host != hosts.Claude {
		t.Fatal(r)
	}
	o.Operation = "uninstall"
	o.Hosts = []string{hosts.Claude}
	expect(t, Prepare(o).Execute(), "action_required", false, "SHARED_ENTRY")
	o.Hosts = nil
	expect(t, Prepare(o).Execute(), "success", true)
	// Only a Cursor-native copy, no core or project guide to signal Cursor.
	files, record, err := resources.BuildTool("impact", hosts.Project, "")
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, ".cursor")
	for name, data := range files {
		save(t, filepath.Join(dir, "skills", "evospec-impact", name), data)
	}
	save(t, filepath.Join(dir, "evospec-impact.json"), record)
	o.Object, o.Tools = "", nil
	expect(t, Prepare(o).Execute(), "success", true)
	if hosts.Exists(filepath.Join(dir, "evospec-impact.json")) {
		t.Fatal("missed Cursor")
	}
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(home, "profile"))
	o = Options{Operation: "install", Object: "tools", Hosts: []string{hosts.Claude}, Tools: []string{"impact"}}
	expect(t, Prepare(o).Execute(), "action_required", false, "TARGET_REQUIRED")
	o.Scopes = []string{hosts.User}
	expect(t, Prepare(o).Execute(), "success", true)
	if !hosts.Exists(filepath.Join(home, "profile", "evospec-impact.json")) {
		t.Fatal("wrong Claude profile")
	}
}

func TestToolRecordWriteFailure(t *testing.T) {
	home, _ := fixture(t)
	p := Prepare(Options{Operation: "install", Object: "tools", Hosts: []string{hosts.Codex}, Tools: []string{"impact"}})
	expect(t, p.Preview(), "success", false)
	// Force failure staging the second change, after staging the whole tree.
	p.steps[0].writes[1].Files = map[string][]byte{"invalid/record": nil}
	expect(t, p.Execute(), "failed", false, "WRITE_FAILED")
	if hosts.Exists(filepath.Join(home, ".agents")) {
		t.Fatal("left partial tree or staging directory")
	}
}

func TestToolDiscoveryAlternates(t *testing.T) {
	home, root := fixture(t)
	manual := filepath.Join(home, ".codex", "skills", "evospec-impact", "SKILL.md")
	save(t, manual, []byte("personal"))
	o := Options{Operation: "install", Object: "tools", Hosts: []string{hosts.Cursor, hosts.Codex}, Tools: []string{"impact"}, Project: root}
	expect(t, Prepare(o).Execute(), "action_required", false, "TARGET_REQUIRED")
	if hosts.Exists(filepath.Join(home, ".agents")) || string(read(t, manual)) != "personal" {
		t.Fatal("duplicate personal copy")
	}
	nested := filepath.Join(root, "pkg")
	extra := filepath.Join(nested, ".agents", "skills", "evospec-impact", "SKILL.md")
	save(t, extra, []byte("nested"))
	t.Chdir(nested)
	o.Scopes = []string{hosts.Project}
	expect(t, Prepare(o).Execute(), "success", true)
	if !hosts.Exists(filepath.Join(root, ".agents", "evospec-impact.json")) || string(read(t, extra)) != "nested" {
		t.Fatal("nested candidate replaced root")
	}
}

func TestToolCustomProfileDoesNotRedirectWrites(t *testing.T) {
	_, root := fixture(t)
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(root, ".agents"))
	o := Options{Operation: "install", Object: "tools", Tools: []string{"impact"}, Hosts: []string{hosts.Codex}, Project: root, Scopes: []string{hosts.Project}}
	expect(t, Prepare(o).Execute(), "action_required", false, "SCOPE_CONFLICT")
	if hosts.Exists(filepath.Join(root, ".agents")) {
		t.Fatal("scope overlap")
	}
}
