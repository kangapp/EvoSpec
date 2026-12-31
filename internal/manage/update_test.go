package manage

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"evospec/internal/hosts"
	"evospec/resources"
)

// Install a synthetic release whose entry points, shared contents and guide
// actually differ. Only the in-memory test baseline recognizes its payload.
func priorRelease(t *testing.T, root string, compatible bool) string {
	t.Helper()
	const v = "0.0.8"
	seedRelease(t, root, v)
	old := resources.Previous
	t.Cleanup(func() { resources.Previous = old })
	b := &resources.Baseline{Version: v, Skills: map[string]string{}, Blocks: map[string]string{}, Compatible: compatible}
	for _, name := range resources.Names {
		dir := filepath.Join(root, ".agents", "skills", name)
		path := filepath.Join(dir, resources.ManifestFile)
		var m resources.Manifest
		if err := json.Unmarshal(read(t, path), &m); err != nil {
			t.Fatal(err)
		}
		for _, rel := range []string{"SKILL.md", "references/shared/knowledge.md"} {
			file := filepath.Join(dir, rel)
			data := append(read(t, file), []byte("old text\n")...)
			save(t, file, data)
			m.Files[rel] = resources.Hash(resources.LF(data))
		}
		raw, _ := json.MarshalIndent(m, "", "  ")
		raw = append(raw, '\n')
		b.Skills[name] = resources.Hash(raw)
		save(t, path, bytes.ReplaceAll(raw, []byte("\n"), []byte("\r\n")))
	}
	body := []byte("## 本项目已启用 EvoSpec " + v + "\n\n旧规则\n")
	b.Guide = resources.Hash(body)
	b.Blocks["created0"] = checksum(v, "created", 0, body)
	b.Blocks["existing1"] = checksum(v, "existing", 1, body)
	resources.Previous = b
	file := filepath.Join(root, "AGENTS.md")
	guide := block{origin: "existing", sep: 1, nl: "\r\n"}.render(v, body)
	save(t, file, append([]byte("team\r\n"), guide...))
	return file
}

func TestDifferentPayloadUpgrade(t *testing.T) {
	_, root := fixture(t)
	file := priorRelease(t, root, true)
	other := Options{Operation: "enable", Object: "guidance", Hosts: []string{hosts.Claude}, Project: root}
	expect(t, Prepare(other).Execute(), "success", false)
	rule := filepath.Join(root, ".claude", "rules", "evospec.md")
	if hosts.Exists(rule) || !bytes.Contains(read(t, file), []byte("旧规则")) {
		t.Fatal("adoption changed version")
	}
	o := Options{Operation: "update", Scopes: []string{hosts.Project}, Project: root}
	expect(t, Prepare(o).Preview(), "success", false)
	expect(t, Prepare(o).Execute(), "success", true)
	expect(t, Prepare(o).Execute(), "success", false)
	if !bytes.HasPrefix(read(t, file), []byte("team\r\n")) || !bytes.Contains(resources.LF(read(t, file)), resources.Index) || !bytes.Contains(read(t, filepath.Join(root, "evospec", "guidance.md")), resources.Guide) {
		t.Fatal("bad rebase")
	}
	for _, name := range resources.Names {
		data := read(t, filepath.Join(root, ".agents", "skills", name, "references", "shared", "knowledge.md"))
		if bytes.Contains(data, []byte("old text")) {
			t.Fatal(name)
		}
	}
}

func TestPriorGuideModificationAndCoupling(t *testing.T) {
	for _, compatible := range []bool{true, false} {
		_, root := fixture(t)
		file := priorRelease(t, root, compatible)
		orig := read(t, file)
		edit := editGuideBody(t, orig, "local")
		save(t, file, edit)
		o := Options{Operation: "update", Project: root, Scopes: []string{hosts.Project}, Diff: true}
		r := expect(t, Prepare(o).Preview(), "action_required", false, "GUIDANCE_MODIFIED")
		for _, res := range r.Results {
			if res.Outcome == "blocked" && res.Version != "0.0.8" {
				t.Fatalf("reported target for preserved object: %+v", res)
			}
		}
		for _, issue := range r.Issues {
			if issue.Code == "GUIDANCE_MODIFIED" {
				o.Approvals = []string{issue.Approval}
			}
		}
		if len(o.Approvals) != 1 || !strings.HasPrefix(o.Approvals[0], "replace-guidance=") {
			t.Fatal(r)
		}
		no := o
		no.Approvals = nil
		if compatible {
			expect(t, Prepare(no).Execute(), "partial", true)
		} else {
			expect(t, Prepare(no).Execute(), "action_required", false, "DEPENDENCY_BLOCKED")
		}
		save(t, file, editGuideBody(t, orig, "later"))
		expect(t, Prepare(o).Preview(), "action_required", false, "APPROVAL_STALE")
		save(t, file, append(edit, []byte("outside\n")...))
		expect(t, Prepare(o).Execute(), "success", true)
		if !bytes.HasSuffix(read(t, file), []byte("outside\n")) {
			t.Fatal("lost external content")
		}
	}
}

func TestPairedFailureRestoresBoth(t *testing.T) {
	_, root := fixture(t)
	file := priorRelease(t, root, false)
	orig := read(t, file)
	o := Options{Operation: "update", Object: "skills", Scopes: []string{hosts.Project}, Project: root}
	expect(t, Prepare(o).Execute(), "action_required", false, "DEPENDENCY_BLOCKED")
	o.Object = ""
	p := Prepare(o)
	s := p.managed[file]
	if s.group == nil {
		t.Fatal("missing dependency")
	}
	s.verify = func() error { return errors.New("injected verification failure") }
	expect(t, p.Execute(), "failed", false, "VERIFY_FAILED")
	if !bytes.Equal(orig, read(t, file)) {
		t.Fatal("partial guide update")
	}
	expect(t, Prepare(o).Execute(), "success", true)
}

func TestMissingSkillNeedsSpecificConsent(t *testing.T) {
	home, root := fixture(t)
	seedRelease(t, home, "0.0.9")
	dir := filepath.Join(home, ".agents", "skills")
	remove := func(i int) {
		if err := os.RemoveAll(filepath.Join(dir, resources.Names[i])); err != nil {
			t.Fatal(err)
		}
	}
	remove(0)
	o := codex("update", root)
	r := expect(t, Prepare(o).Execute(), "action_required", false, "SKILLS_INCOMPLETE")
	if !strings.Contains(r.Issues[0].Impact, resources.Names[0]) {
		t.Fatal(r)
	}
	o.Approvals = []string{r.Issues[0].Approval}
	remove(1)
	r = expect(t, Prepare(o).Execute(), "action_required", false, "APPROVAL_STALE")
	o.Approvals = []string{r.Issues[0].Approval}
	expect(t, Prepare(o).Execute(), "success", true)
	expect(t, Prepare(o).Execute(), "success", false)
}

func TestUnknownReleaseAndManagementGuard(t *testing.T) {
	home, root := fixture(t)
	priorRelease(t, home, true)
	resources.Previous = nil
	o := Options{Operation: "update", Project: root}
	p := Prepare(o)
	expect(t, p.Execute(), "action_required", false, "CONTENT_UNKNOWN")
	old := installRecord{Version: "0.0.8"}
	s := &step{Result: Result{Path: home}}
	p.guardCLI(s, old, "target")
	if s.issue == nil || s.issue.Approval != "" {
		t.Fatal("default replaced CLI")
	}
	p.o.Object = "cli"
	p.guardCLI(s, old, "target")
	if !strings.HasPrefix(s.issue.Approval, "update-cli=") {
		t.Fatal(s.issue)
	}
	p.o.Approvals = []string{s.issue.Approval}
	s = &step{Result: s.Result}
	p.guardCLI(s, old, "target")
	if s.issue != nil {
		t.Fatal(s.issue)
	}
	save(t, filepath.Join(home, ".agents", "skills", resources.Names[4], "extra"), []byte("do not delete"))
	if s.before() == nil {
		t.Fatal("lost concurrent change")
	}
}

func TestOldProjectCannotSilentlyMixNewSkills(t *testing.T) {
	home, root := fixture(t)
	file := priorRelease(t, root, false)
	original := read(t, file)
	o := Options{Operation: "enable", Hosts: []string{hosts.Codex}, Scopes: []string{hosts.User}, Project: root}
	expect(t, Prepare(o).Execute(), "partial", false, "DEPENDENCY_BLOCKED")
	if hosts.Exists(filepath.Join(home, ".agents")) || !bytes.Equal(original, read(t, file)) {
		t.Fatal("mixed releases")
	}
}

func TestLocalManifestCannotBlessChangedPayload(t *testing.T) {
	_, root := fixture(t)
	priorRelease(t, root, true)
	dir := filepath.Join(root, ".agents", "skills", resources.Names[0])
	path := filepath.Join(dir, resources.ManifestFile)
	var m resources.Manifest
	if err := json.Unmarshal(read(t, path), &m); err != nil {
		t.Fatal(err)
	}
	data := append(read(t, filepath.Join(dir, "SKILL.md")), []byte("local rewrite\n")...)
	save(t, filepath.Join(dir, "SKILL.md"), data)
	m.Files["SKILL.md"] = resources.Hash(resources.LF(data))
	raw, _ := json.MarshalIndent(m, "", "  ")
	save(t, path, append(raw, '\n'))
	o := Options{Operation: "update", Object: "skills", Project: root, Scopes: []string{hosts.Project}}
	expect(t, Prepare(o).Execute(), "action_required", false, "CONTENT_UNKNOWN")
	o.Operation = "uninstall"
	expect(t, Prepare(o).Execute(), "action_required", false, "CONTENT_UNKNOWN")
}

// Like priorRelease, with a versionless index and the guide in its own file.
func indexedPrevious(t *testing.T, root string, compatible bool) (string, string) {
	t.Helper()
	index := priorRelease(t, root, compatible)
	guide, problem := parseBlock(read(t, index), true)
	if problem != "" {
		t.Fatal(problem)
	}
	b := block{origin: "created", nl: "\n"}
	body := filepath.Join(root, "evospec", "guidance.md")
	save(t, body, b.render(guide.version, resources.LF(guide.body)))
	save(t, index, b.render(guide.version, resources.Index))
	return index, body
}

func TestIndexedPredecessor(t *testing.T) {
	for _, name := range []string{"both", "guidance", "skills", "retry", "edited", "mixed", "custom-skill", "rollback"} {
		t.Run(name, func(t *testing.T) {
			_, root := fixture(t)
			index, body := indexedPrevious(t, root, name == "mixed")
			skill := filepath.Join(root, ".agents", "skills", "evospec-change", "SKILL.md")
			o := Options{Operation: "update", Scopes: []string{hosts.Project}, Project: root}
			switch name {
			case "guidance", "skills":
				o.Object = name
			case "edited", "mixed", "retry":
				save(t, body, editGuideBody(t, read(t, body), "team"))
			case "custom-skill":
				save(t, skill, append(read(t, skill), []byte("manual\n")...))
			}

			origIndex, origBody, origSkill := read(t, index), read(t, body), read(t, skill)
			t.Cleanup(func() {
				if !bytes.Equal(origIndex, read(t, index)) {
					t.Error("index unexpectedly changed")
				}
			})
			unchanged := func() {
				t.Helper()
				if !bytes.Equal(origBody, read(t, body)) || !bytes.Equal(origSkill, read(t, skill)) {
					t.Fatal("paired resources changed")
				}
			}

			switch name {
			case "guidance", "skills", "edited", "custom-skill":
				expect(t, Prepare(o).Preview(), "action_required", false, "DEPENDENCY_BLOCKED")
				expect(t, Prepare(o).Execute(), "action_required", false, "DEPENDENCY_BLOCKED")
				unchanged()
				return
			case "mixed":
				expect(t, Prepare(o).Execute(), "partial", true, "GUIDANCE_MODIFIED")
				if !bytes.Equal(origBody, read(t, body)) || bytes.Equal(origSkill, read(t, skill)) {
					t.Fatal("expected independent Skill update and preserved guide")
				}
				return
			case "rollback":
				p := Prepare(o)
				p.managed[body].verify = func() error { return errors.New("injected") }
				expect(t, p.Execute(), "failed", false, "VERIFY_FAILED")
				unchanged()
			case "retry":
				r := expect(t, Prepare(o).Execute(), "action_required", false, "GUIDANCE_MODIFIED")
				unchanged()
				for _, issue := range r.Issues {
					if issue.Code == "GUIDANCE_MODIFIED" {
						o.Approvals = []string{issue.Approval}
					}
				}
			}

			expect(t, Prepare(o).Preview(), "success", false)
			unchanged()
			expect(t, Prepare(o).Execute(), "success", true)
			if !bytes.Contains(read(t, body), resources.Guide) || bytes.Equal(origSkill, read(t, skill)) {
				t.Fatal("missing paired update")
			}
			o.Approvals = nil
			expect(t, Prepare(o).Execute(), "success", false)
		})
	}
}

func TestDesignSkillUpgrade(t *testing.T) {
	for _, scenario := range []string{"complete", "old-missing", "new-missing", "personal", "mixed"} {
		t.Run(scenario, func(t *testing.T) {
			home, root := fixture(t)
			dir := filepath.Join(home, ".agents", "skills")
			design := filepath.Join(dir, "evospec-design")
			o := codex("update", root)
			if scenario == "new-missing" {
				seedRelease(t, home, resources.Version)
			} else {
				priorRelease(t, home, true)
				delete(resources.Previous.Skills, "evospec-design")
			}
			if err := os.RemoveAll(design); err != nil {
				t.Fatal(err)
			}
			switch scenario {
			case "complete":
				r := expect(t, Prepare(o).Preview(), "success", false)
				if !strings.Contains(r.Results[0].Summary, "新增 evospec-design") || hosts.Exists(design) {
					t.Fatal(r)
				}
				expect(t, Prepare(o).Execute(), "success", true)
				read(t, filepath.Join(design, "references", "concept.md"))
				expect(t, Prepare(o).Execute(), "success", false)
			case "old-missing", "new-missing":
				if scenario == "old-missing" {
					if err := os.RemoveAll(filepath.Join(dir, "evospec-evolve")); err != nil {
						t.Fatal(err)
					}
				}
				r := expect(t, Prepare(o).Execute(), "action_required", false, "SKILLS_INCOMPLETE")
				want := "缺少 evospec-design"
				if scenario == "old-missing" {
					want = "4/5 个 Skill，缺少 evospec-evolve。"
					if !strings.Contains(r.Issues[0].Impact, "新增 evospec-design") {
						t.Fatal(r)
					}
				}
				if !strings.Contains(r.Issues[0].Impact, want) || hosts.Exists(design) {
					t.Fatal(r)
				}
				o.Approvals = []string{r.Issues[0].Approval}
				expect(t, Prepare(o).Execute(), "success", true)
				read(t, filepath.Join(design, "SKILL.md"))
			case "personal":
				file := filepath.Join(design, "SKILL.md")
				save(t, file, []byte("mine"))
				expect(t, Prepare(o).Execute(), "action_required", false, "OWNERSHIP_UNKNOWN")
				if string(read(t, file)) != "mine" {
					t.Fatal("overwrote personal skill")
				}
			case "mixed":
				kit, err := resources.Build()
				if err != nil {
					t.Fatal(err)
				}
				for path, data := range kit["evospec-design"] {
					save(t, filepath.Join(design, path), data)
				}
				expect(t, Prepare(o).Execute(), "action_required", false, "VERSION_CONFLICT")
			}
		})
	}
}
