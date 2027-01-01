package manage

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"evospec/internal/hosts"
	"evospec/resources"
)

func importFixture(t *testing.T, original string) (Options, string, string) {
	t.Helper()
	_, root := fixture(t)
	path := filepath.Join(root, "CLAUDE.md")
	save(t, path, []byte(original))
	o := Options{Operation: "enable", Object: "guidance", Hosts: []string{hosts.Claude}, Project: root}
	r := expect(t, Prepare(o).Preview(), "success", false)
	if len(r.Optional) != 1 || !strings.HasPrefix(r.Optional[0].Approval, "import-agents=") {
		t.Fatal(r)
	}
	o.Approvals = []string{r.Optional[0].Approval}
	return o, path, filepath.Join(root, "AGENTS.md")
}

func TestClaudeOptionalImport(t *testing.T) {
	o, path, agents := importFixture(t, "notes")
	token := o.Approvals[0]
	o.Approvals = nil
	expect(t, Prepare(o).Execute(), "success", true)
	if string(read(t, path)) != "notes" {
		t.Fatal("wrote without approval")
	}
	data := read(t, agents)
	binding, _ := json.Marshal([]string{"enable", "import-agents", o.Project, path, resources.Hash([]byte("notes")), resources.Hash(data), resources.Version})
	if token != "import-agents="+resources.Hash(binding) {
		t.Fatal(token)
	}
	o.Approvals = []string{token}
	approved := expect(t, Prepare(o).Execute(), "success", true)
	for _, w := range approved.Warnings {
		if strings.Contains(w, "检测到 CLAUDE.md") {
			t.Fatalf("unexpected stale CLAUDE.md warning after approved import: %v", approved.Warnings)
		}
	}
	want := resources.Hash([]byte("import|1|existing|2\n@AGENTS.md\n"))
	if hosts.ManagedText(path) || !strings.Contains(string(read(t, path)), want) || !bytes.Equal(read(t, agents), data) {
		t.Fatal(string(read(t, path)))
	}
	expect(t, Prepare(o).Execute(), "action_required", false, "APPROVAL_STALE")
	o.Approvals = nil
	expect(t, Prepare(o).Execute(), "success", false)
	o.Operation = "check"
	r := expect(t, Prepare(o).Execute(), "success", false)
	if r.Results[0].State != "complete" || len(r.Observations.GuideSources) != 2 || r.Observations.Adoption != "enabled" {
		t.Fatal(r)
	}
	o.Operation = "disable"
	expect(t, Prepare(o).Execute(), "partial", true, "SHARED_ENTRY")
	if string(read(t, path)) != "notes" || !bytes.Equal(read(t, agents), data) || !hosts.Exists(filepath.Join(o.Project, "evospec", "guidance.md")) {
		t.Fatal("narrow disable affected the index")
	}
}

func TestClaudeImportRoundTrip(t *testing.T) {
	for _, text := range []string{"", "keep", "line\n", "line\n\n", "\uFEFF# 标题\r\n原文", "keep\r\n"} {
		t.Run(text, func(t *testing.T) {
			o, path, agents := importFixture(t, text)
			expect(t, Prepare(o).Execute(), "success", true)
			data := read(t, path)
			if !bytes.HasPrefix(data, []byte(text)) || !bytes.Contains(resources.LF(data), []byte("\n@AGENTS.md\n<!-- evospec:import:end -->\n")) {
				t.Fatal(string(data))
			}
			o.Operation, o.Approvals, o.Hosts = "disable", nil, nil
			expect(t, Prepare(o).Execute(), "success", true)
			if string(read(t, path)) != text || hosts.Exists(agents) || hosts.Exists(filepath.Join(o.Project, "evospec", "guidance.md")) {
				t.Fatal("failed to restore original")
			}
		})
	}
}

func TestClaudeImportStale(t *testing.T) {
	for _, change := range []string{"source", "target", "deleted", "handwritten", "after-preview", "other-host"} {
		t.Run(change, func(t *testing.T) {
			o, path, agents := importFixture(t, "text")
			p := Prepare(o)
			switch change {
			case "source", "after-preview":
				save(t, path, []byte("changed"))
			case "target":
				save(t, agents, []byte("changed"))
			case "deleted":
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
			case "handwritten":
				save(t, path, []byte("@./AGENTS.md\n"))
			case "other-host":
				o.Hosts = []string{hosts.Codex}
			}
			if change == "after-preview" {
				expect(t, p.Execute(), "failed", false, "APPROVAL_STALE")
			} else {
				expect(t, Prepare(o).Execute(), "action_required", false, "APPROVAL_STALE")
			}
			if hosts.Exists(filepath.Join(o.Project, "evospec", "guidance.md")) || hosts.Exists(agents) != (change == "target") {
				t.Fatal("partial write")
			}
		})
	}
}

func TestClaudeImportProtected(t *testing.T) {
	o, path, agents := importFixture(t, "notes")
	expect(t, Prepare(o).Execute(), "success", true)
	original := string(read(t, path))
	o.Operation, o.Approvals, o.Hosts = "disable", nil, nil
	for _, modified := range []string{strings.Replace(original, "evospec:import:end", "broken", 1), strings.Replace(original, `sep="2"`, `sep="1"`, 1), "~~~\n" + original + "~~~\n", original + original} {
		save(t, path, []byte(modified))
		expect(t, Prepare(o).Execute(), "action_required", false, "GUIDANCE_AMBIGUOUS")
		if !hosts.Exists(agents) || string(read(t, path)) != modified {
			t.Fatal("lost ambiguous import")
		}
	}
	edited := strings.Replace(original, "@AGENTS.md", "@custom.md", 1)
	save(t, path, []byte(edited))
	r := expect(t, Prepare(o).Execute(), "action_required", false, "GUIDANCE_MODIFIED")
	if string(read(t, path)) != edited {
		t.Fatal("lost edit")
	}
	for _, issue := range r.Issues {
		if strings.HasPrefix(issue.Approval, "remove-guidance=") {
			o.Approvals = []string{issue.Approval}
		}
	}
	expect(t, Prepare(o).Execute(), "success", true)
	if string(read(t, path)) != "notes" {
		t.Fatal("failed approved removal")
	}
}

func TestClaudeImportRisk(t *testing.T) {
	for _, text := range []string{"~~~example\n", "<!-- unclosed", "~~~\nexample\n~~~\n", "<!-- note -->", "@AGENTS.md\n"} {
		t.Run(text, func(t *testing.T) {
			_, root := fixture(t)
			path := filepath.Join(root, "CLAUDE.md")
			save(t, path, []byte(text))
			o := Options{Operation: "enable", Object: "guidance", Hosts: []string{hosts.Claude}, Project: root}
			r := expect(t, Prepare(o).Execute(), "success", true)
			if len(r.Optional) > 0 || string(read(t, path)) != text {
				t.Fatal(r)
			}
		})
	}
}

func TestClaudeManagedImportContext(t *testing.T) {
	o, path, _ := importFixture(t, "notes")
	expect(t, Prepare(o).Execute(), "success", true)
	o.Approvals = nil
	data := read(t, path)
	save(t, path, append(data, []byte("<!-- outside -->")...))
	expect(t, Prepare(o).Execute(), "action_required", false, "GUIDANCE_IMPORT_RISK")
	save(t, path, data)
	t.Chdir(filepath.Join(o.Project, "evospec"))
	expect(t, Prepare(o).Execute(), "action_required", false, "GUIDANCE_IMPORT_RISK")
}

func TestClaudeImportRespectsOtherEntries(t *testing.T) {
	for _, name := range []string{"CLAUDE.local.md", ".claude/CLAUDE.md", "fallback"} {
		t.Run(name, func(t *testing.T) {
			home, root := fixture(t)
			path := filepath.Join(root, "CLAUDE.md")
			save(t, path, []byte("notes"))
			o := Options{Operation: "enable", Object: "guidance", Hosts: []string{hosts.Claude}, Project: root}
			switch name {
			case "fallback":
				save(t, filepath.Join(home, ".codex", "config.toml"), []byte("project_doc_fallback_filenames = ['CLAUDE.md']"))
				o.Hosts = []string{hosts.Codex, hosts.Claude}
			case "CLAUDE.local.md":
				save(t, filepath.Join(root, name), []byte("@AGENTS.md\n"))
			default:
				save(t, filepath.Join(root, name), []byte("@../AGENTS.md\n"))
			}
			r := expect(t, Prepare(o).Execute(), "success", true)
			if len(r.Optional) != 0 || bytes.Contains(read(t, path), []byte("evospec:import")) {
				t.Fatal(r)
			}
		})
	}
}
