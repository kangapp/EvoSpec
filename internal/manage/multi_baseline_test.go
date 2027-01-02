package manage

import (
	"archive/zip"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"evospec/internal/hosts"
	"evospec/resources"
)

func TestRelabeledPayload(t *testing.T) {
	// Cover both unlisted versions and a known version with a different payload.
	for _, v := range []string{"0.1.1", "0.0.9", "0.3.0"} {
		t.Run(v, func(t *testing.T) {
			_, root := fixture(t)
			seedRelease(t, root, v)
			body := bytes.Replace(resources.Guide, []byte(resources.Version), []byte(v), 1)
			entry := filepath.Join(root, "AGENTS.md")
			save(t, entry, block{origin: "created", nl: "\n"}.render(v, body))
			o := Options{Operation: "update", Project: root, Scopes: []string{hosts.Project}}
			for _, obj := range []string{"skills", "guidance"} {
				o.Object = obj
				expect(t, Prepare(o).Execute(), "action_required", false, "CONTENT_UNKNOWN")
			}
		})
	}
}

func TestIndexWithoutVerifiedBody(t *testing.T) {
	for _, state := range []string{"missing", "damaged", "unknown"} {
		t.Run(state, func(t *testing.T) {
			home, root := fixture(t)
			index, body := indexedPrevious(t, root, false)
			switch state {
			case "missing":
				if err := os.Remove(body); err != nil {
					t.Fatal(err)
				}
			case "damaged":
				save(t, body, []byte("broken"))
			case "unknown":
				save(t, body, block{origin: "created", nl: "\n"}.render("0.0.9", []byte("## 本项目已启用 EvoSpec 0.0.9\n")))
			}
			o := Options{Operation: "update", Object: "skills", Scopes: []string{hosts.Project}, Project: root}
			p := Prepare(o)
			if g := p.guide(index); g.known() || g.version == resources.Version {
				t.Errorf("unverified body accepted as %q", g.version)
			}
			expect(t, p.Execute(), "action_required", false, "DEPENDENCY_BLOCKED")
			if state == "missing" {
				if err := os.Rename(filepath.Join(root, ".agents"), filepath.Join(home, ".agents")); err != nil {
					t.Fatal(err)
				}
				o.Scopes = []string{hosts.User}
				expect(t, Prepare(o).Execute(), "action_required", false, "DEPENDENCY_BLOCKED")
				o.Scopes = []string{hosts.User, hosts.Project}
				o.Object = ""
				expect(t, Prepare(o).Execute(), "success", true)
				if !bytes.Contains(read(t, body), resources.Guide) {
					t.Fatal("missing guide was not restored")
				}
			}
		})
	}
}

// Each following tag or upgrade commit contains the prior CLI's actual project installation.
func TestDirectReleaseUpgrades(t *testing.T) {
	for version, revision := range map[string]string{
		"0.1.2": "v0.2.0", "0.2.0": "v0.3.0", "0.3.0": "v0.4.0",
		"0.4.0": "v0.4.1", "0.4.1": "v0.4.2", "0.4.2": "12dbf12bbcfeb200e3c44ec00dd58e156fb106ab",
		"0.5.0": "e275b58b96e5911d2f3ee6d26fb089199c557356",
		"0.5.1": "4597205c549bc75b95c4abd23c09056d9cbf142b",
		"0.5.2": "cc6a455798176220793445287350d295902072d9",
		"0.5.3": "fec8c38b842066fc117b0f688ac40d97cf256924",
	} {
		t.Run(version, func(t *testing.T) {
			if err := exec.Command("git", "rev-parse", "--verify", revision+"^{commit}").Run(); err != nil {
				t.Skipf("historical installation requires Git revision %s", revision)
			}
			raw, err := exec.Command("git", "-C", "../..", "archive", "--format=zip", revision, "AGENTS.md", "evospec/guidance.md", ".agents/skills").Output()
			if err != nil {
				t.Fatal(err)
			}
			files, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
			if err != nil {
				t.Fatal(err)
			}
			_, root := fixture(t)
			if err := os.CopyFS(root, files); err != nil {
				t.Fatal(err)
			}
			dir := filepath.Join(root, ".agents", "skills")
			design := filepath.Join(dir, "evospec-design")
			body := filepath.Join(root, "evospec", "guidance.md")
			original := read(t, body)
			o := Options{Operation: "update", Project: root, Scopes: []string{hosts.Project}}
			p := Prepare(o)
			if p.scanSkills(dir).version != version || p.guide(body).version != version {
				t.Fatal("wrong historical fixture")
			}
			r := expect(t, p.Preview(), "success", false)
			if version == "0.3.0" {
				w := strings.Join(r.Warnings, " ")
				if !strings.Contains(w, "impact（影响分析）") || !strings.Contains(w, "challenge（检验判断）") || !strings.Contains(w, "sharpen（想法翻译）") || !strings.Contains(w, "design-check（界面体检）") || !strings.Contains(w, "review（变更复核）") {
					t.Fatalf("0.3.0 upgrade preview should announce all 5 tools, got %v", r.Warnings)
				}
			}
			if version == "0.5.1" {
				w := strings.Join(r.Warnings, " ")
				if !strings.Contains(w, "sharpen（想法翻译）") || !strings.Contains(w, "design-check（界面体检）") || !strings.Contains(w, "review（变更复核）") || strings.Contains(w, "impact（影响分析）") {
					t.Fatalf("0.5.1 upgrade preview should announce sharpen, design-check, and review, got %v", r.Warnings)
				}
			}
			if version == "0.5.2" || version == "0.5.3" {
				w := strings.Join(r.Warnings, " ")
				if !strings.Contains(w, "design-check（界面体检）") || !strings.Contains(w, "review（变更复核）") || strings.Contains(w, "sharpen（想法翻译）") {
					t.Fatalf("%s upgrade preview should announce only design-check and review, got %v", version, r.Warnings)
				}
			}
			if version == "0.1.2" {
				if hosts.Exists(design) || !strings.Contains(r.Results[0].Summary, "新增 evospec-design") {
					t.Fatal(r)
				}
				core := filepath.Join(dir, "evospec-evolve")
				backup := filepath.Join(root, "backup")
				if err := os.Rename(core, backup); err != nil {
					t.Fatal(err)
				}
				r := expect(t, Prepare(o).Execute(), "action_required", false, "SKILLS_INCOMPLETE")
				if !strings.HasPrefix(r.Issues[0].Approval, "restore-skills=") || !strings.Contains(r.Issues[0].Impact, "4/5 个 Skill，缺少 evospec-evolve") || hosts.Exists(design) {
					t.Fatal(r)
				}
				if err := os.Rename(backup, core); err != nil {
					t.Fatal(err)
				}
			}
			obsolete := filepath.Join(design, "references", "access.md")
			if version == "0.4.1" {
				read(t, obsolete)
				for _, obj := range []string{"guidance", "skills"} {
					o.Object = obj
					expect(t, Prepare(o).Execute(), "action_required", false, "DEPENDENCY_BLOCKED")
				}
				o.Object = ""
				edited := editGuideBody(t, original, "local")
				save(t, body, edited)
				expect(t, Prepare(o).Execute(), "action_required", false, "GUIDANCE_MODIFIED", "DEPENDENCY_BLOCKED")
				if !bytes.Equal(read(t, body), edited) {
					t.Fatal("lost manual changes")
				}
				save(t, body, original)
			}
			expect(t, Prepare(o).Execute(), "success", true)
			if hosts.Exists(obsolete) || !bytes.Contains(read(t, body), resources.Guide) {
				t.Fatal("incomplete upgrade")
			}
			read(t, filepath.Join(design, "references", "concept.md"))
			p = Prepare(o)
			if set := p.scanSkills(dir); !set.ready() || set.version != resources.Version || set.count != 6 {
				t.Fatal(set.describe(), set.version)
			}
			rep := expect(t, p.Execute(), "success", false)
			if strings.Contains(strings.Join(rep.Warnings, " "), "新增可选工具") {
				t.Fatalf("no-op update should not repeat new tool reminder: %v", rep.Warnings)
			}
		})
	}
}
