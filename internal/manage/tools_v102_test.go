package manage

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"evospec/internal/hosts"
	"evospec/resources"
)

func TestToolUpgradeManagedReleasesToCurrent(t *testing.T) {
	want := resources.ToolVersion()
	if want == "" {
		t.Fatal("empty bundled tool version")
	}
	repo := repoRoot(t)
	for _, version := range []string{"1.0.0", "1.0.1", "1.0.2"} {
		if version == want {
			continue
		}
		t.Run(version, func(t *testing.T) {
			home, _ := fixture(t)
			id := strings.Repeat("ab", 16)
			for _, key := range []string{"impact", "challenge"} {
				plantManagedTool(t, repo, home, key, version, id)
			}
			o := Options{Operation: "check", Object: "tools", Hosts: []string{hosts.Codex}, Tools: []string{"impact", "challenge"}}
			r := expect(t, Prepare(o).Execute(), "success", false)
			assertToolResults(t, r, map[string]string{"impact": "outdated", "challenge": "outdated"}, version)
			for _, item := range r.Results {
				if item.Ownership != "cli" || item.BundledVersion != want {
					t.Fatal(item)
				}
			}
			o.Operation = "update"
			expect(t, Prepare(o).Execute(), "success", true)
			for _, key := range []string{"impact", "challenge"} {
				dir := filepath.Join(home, ".agents", "skills", "evospec-"+key)
				files := map[string][]byte{}
				err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
					if err != nil || info.IsDir() {
						return err
					}
					rel, err := filepath.Rel(dir, path)
					if err != nil {
						return err
					}
					files[filepath.ToSlash(rel)] = read(t, path)
					return nil
				})
				if err != nil {
					t.Fatal(err)
				}
				got, gotID, err := resources.InspectTool(key, hosts.User, files, read(t, filepath.Join(home, ".agents", "evospec-"+key+".json")))
				if err != nil || got != want || gotID != id {
					t.Fatal(key, got, gotID, err)
				}
			}
			o.Operation = "check"
			r = expect(t, Prepare(o).Execute(), "success", false)
			assertToolResults(t, r, map[string]string{"impact": "complete", "challenge": "complete"}, want)
			o.Operation = "update"
			expect(t, Prepare(o).Execute(), "success", false)
		})
	}
}

func TestToolUpgradeLeavesManualCopy(t *testing.T) {
	want := resources.ToolVersion()
	repo := repoRoot(t)
	home, _ := fixture(t)
	manual := filepath.Join(home, ".agents", "skills", "evospec-impact", "SKILL.md")
	save(t, manual, []byte("manual copy"))
	plantManagedTool(t, repo, home, "challenge", "1.0.2", strings.Repeat("cd", 16))
	o := Options{Operation: "update", Object: "tools", Hosts: []string{hosts.Codex}, Tools: []string{"impact", "challenge"}}
	expect(t, Prepare(o).Execute(), "success", true)
	if string(read(t, manual)) != "manual copy" {
		t.Fatal("manual copy taken over")
	}
	if hosts.Exists(filepath.Join(home, ".agents", "evospec-impact.json")) {
		t.Fatal("manual copy acquired a management record")
	}
	r := expect(t, Prepare(Options{Operation: "check", Object: "tools", Hosts: []string{hosts.Codex}, Tools: []string{"impact", "challenge"}}).Execute(), "success", false)
	if len(r.Results) != 2 {
		t.Fatal(r)
	}
	got := map[string]Result{}
	for _, item := range r.Results {
		got[item.Tool] = item
	}
	if got["impact"].Ownership != "manual" || got["impact"].State != "manual" || got["challenge"].Version != want || got["challenge"].State != "complete" {
		t.Fatal(r)
	}
}

func TestCurrentToolInstallAndManualCopy(t *testing.T) {
	want := resources.ToolVersion()
	home, _ := fixture(t)
	o := Options{Operation: "install", Object: "tools", Hosts: []string{hosts.Codex}, Tools: []string{"challenge"}}
	expect(t, Prepare(o).Execute(), "success", true)
	manual := filepath.Join(home, ".agents", "skills", "evospec-impact", "SKILL.md")
	save(t, manual, []byte("manual copy"))
	expect(t, Prepare(Options{Operation: "update", Object: "tools", Hosts: []string{hosts.Codex}, Tools: []string{"impact", "challenge"}}).Execute(), "success", false)
	if string(read(t, manual)) != "manual copy" || hosts.Exists(filepath.Join(home, ".agents", "evospec-impact.json")) {
		t.Fatal("manual copy taken over")
	}
	r := expect(t, Prepare(Options{Operation: "check", Object: "tools", Hosts: []string{hosts.Codex}, Tools: []string{"impact", "challenge"}}).Execute(), "success", false)
	if len(r.Results) != 2 {
		t.Fatal(r)
	}
	got := map[string]Result{}
	for _, item := range r.Results {
		got[item.Tool] = item
	}
	if got["impact"].State != "manual" || got["challenge"].State != "complete" || got["challenge"].Version != want {
		t.Fatal(r)
	}
	expect(t, Prepare(Options{Operation: "update", Object: "tools", Hosts: []string{hosts.Codex}, Tools: []string{"challenge"}}).Execute(), "success", false)
}

func TestUpgradeFromV103DoesNotInstallUnselectedSharpen(t *testing.T) {
	want := resources.ToolVersion()
	home, _ := fixture(t)
	id := strings.Repeat("ef", 16)
	for _, key := range []string{"impact", "challenge"} {
		files, _, err := resources.BuildTool(key, hosts.User, id)
		if err != nil {
			t.Fatal(err)
		}
		delete(files, resources.ManifestFile)
		dir := filepath.Join(home, ".agents", "skills", "evospec-"+key)
		for rel, b := range files {
			save(t, filepath.Join(dir, rel), b)
		}
		manifest := historicalManifest(t, "evospec-"+key, "1.0.3", id, files)
		save(t, filepath.Join(dir, resources.ManifestFile), manifest)
		save(t, filepath.Join(home, ".agents", "evospec-"+key+".json"), historicalRecord(manifest, hosts.User, "evospec-"+key, id))
	}
	// Update all installed managed tools without specifying --tool.
	up := expect(t, Prepare(Options{Operation: "update", Object: "tools", Hosts: []string{hosts.Codex}}).Execute(), "success", true)
	joined := strings.Join(up.Warnings, " ")
	if !strings.Contains(joined, "sharpen（想法翻译）") || !strings.Contains(joined, "design-check（界面体检）") || !strings.Contains(joined, "review（变更复核）") {
		t.Fatalf("expected new tool reminder warnings, got %v", up.Warnings)
	}
	if hosts.Exists(filepath.Join(home, ".agents", "skills", "evospec-sharpen")) || hosts.Exists(filepath.Join(home, ".agents", "evospec-sharpen.json")) ||
		hosts.Exists(filepath.Join(home, ".agents", "skills", "evospec-design-check")) || hosts.Exists(filepath.Join(home, ".agents", "evospec-design-check.json")) ||
		hosts.Exists(filepath.Join(home, ".agents", "skills", "evospec-review")) || hosts.Exists(filepath.Join(home, ".agents", "evospec-review.json")) {
		t.Fatal("upgrade unexpectedly installed unselected tools")
	}
	// Repeat update with no changes must not repeat the reminder.
	rep := expect(t, Prepare(Options{Operation: "update", Object: "tools", Hosts: []string{hosts.Codex}}).Execute(), "success", false)
	if strings.Contains(strings.Join(rep.Warnings, " "), "新增可选工具") {
		t.Fatalf("unexpected reminder on no-op update: %v", rep.Warnings)
	}
	r := expect(t, Prepare(Options{Operation: "check", Object: "tools", Hosts: []string{hosts.Codex}}).Execute(), "success", false)
	if len(r.Results) != 5 {
		t.Fatal(r)
	}
	got := map[string]Result{}
	for _, item := range r.Results {
		got[item.Tool] = item
	}
	if got["impact"].State != "complete" || got["impact"].Version != want ||
		got["challenge"].State != "complete" || got["challenge"].Version != want ||
		got["sharpen"].State != "missing" || got["sharpen"].Ownership != "none" ||
		got["design-check"].State != "missing" || got["design-check"].Ownership != "none" ||
		got["review"].State != "missing" || got["review"].Ownership != "none" {
		t.Fatal(r)
	}
	// Manual sharpen directory must remain untouched on install/update/uninstall.
	manual := filepath.Join(home, ".agents", "skills", "evospec-sharpen", "SKILL.md")
	save(t, manual, []byte("custom sharpen"))
	expect(t, Prepare(Options{Operation: "update", Object: "tools", Hosts: []string{hosts.Codex}}).Execute(), "success", false)
	if string(read(t, manual)) != "custom sharpen" || hosts.Exists(filepath.Join(home, ".agents", "evospec-sharpen.json")) {
		t.Fatal("manual sharpen copy taken over")
	}
}

func TestUpgradeFromV110DoesNotInstallUnselectedDesignCheck(t *testing.T) {
	want := resources.ToolVersion()
	home, _ := fixture(t)
	id := strings.Repeat("ab", 16)
	for _, key := range []string{"impact", "sharpen"} {
		files, _, err := resources.BuildTool(key, hosts.User, id)
		if err != nil {
			t.Fatal(err)
		}
		delete(files, resources.ManifestFile)
		dir := filepath.Join(home, ".agents", "skills", "evospec-"+key)
		for rel, b := range files {
			save(t, filepath.Join(dir, rel), b)
		}
		manifest := historicalManifest(t, "evospec-"+key, "1.1.0", id, files)
		save(t, filepath.Join(dir, resources.ManifestFile), manifest)
		save(t, filepath.Join(home, ".agents", "evospec-"+key+".json"), historicalRecord(manifest, hosts.User, "evospec-"+key, id))
	}
	up := expect(t, Prepare(Options{Operation: "update", Object: "tools", Hosts: []string{hosts.Codex}}).Execute(), "success", true)
	joined := strings.Join(up.Warnings, " ")
	if !strings.Contains(joined, "design-check（界面体检）") || !strings.Contains(joined, "review（变更复核）") || strings.Contains(joined, "sharpen（想法翻译）") {
		t.Fatalf("expected design-check and review reminders, got %v", up.Warnings)
	}
	if hosts.Exists(filepath.Join(home, ".agents", "skills", "evospec-design-check")) || hosts.Exists(filepath.Join(home, ".agents", "evospec-design-check.json")) ||
		hosts.Exists(filepath.Join(home, ".agents", "skills", "evospec-review")) || hosts.Exists(filepath.Join(home, ".agents", "evospec-review.json")) {
		t.Fatal("upgrade unexpectedly installed unselected tools")
	}
	r := expect(t, Prepare(Options{Operation: "check", Object: "tools", Hosts: []string{hosts.Codex}}).Execute(), "success", false)
	got := map[string]Result{}
	for _, item := range r.Results {
		got[item.Tool] = item
	}
	if got["impact"].Version != want || got["sharpen"].Version != want || got["design-check"].State != "missing" || got["review"].State != "missing" {
		t.Fatal(r)
	}
	manual := filepath.Join(home, ".agents", "skills", "evospec-design-check", "SKILL.md")
	save(t, manual, []byte("custom design-check"))
	expect(t, Prepare(Options{Operation: "update", Object: "tools", Hosts: []string{hosts.Codex}}).Execute(), "success", false)
	if string(read(t, manual)) != "custom design-check" || hosts.Exists(filepath.Join(home, ".agents", "evospec-design-check.json")) {
		t.Fatal("manual design-check copy taken over")
	}
}

func TestUpgradeFromV120DoesNotInstallUnselectedReview(t *testing.T) {
	want := resources.ToolVersion()
	home, _ := fixture(t)
	id := strings.Repeat("bc", 16)
	for _, key := range []string{"impact", "design-check"} {
		files, _, err := resources.BuildTool(key, hosts.User, id)
		if err != nil {
			t.Fatal(err)
		}
		delete(files, resources.ManifestFile)
		dir := filepath.Join(home, ".agents", "skills", "evospec-"+key)
		for rel, b := range files {
			save(t, filepath.Join(dir, rel), b)
		}
		manifest := historicalManifest(t, "evospec-"+key, "1.2.0", id, files)
		save(t, filepath.Join(dir, resources.ManifestFile), manifest)
		save(t, filepath.Join(home, ".agents", "evospec-"+key+".json"), historicalRecord(manifest, hosts.User, "evospec-"+key, id))
	}
	up := expect(t, Prepare(Options{Operation: "update", Object: "tools", Hosts: []string{hosts.Codex}}).Execute(), "success", true)
	joined := strings.Join(up.Warnings, " ")
	if !strings.Contains(joined, "新增可选工具：review（变更复核）") || strings.Contains(joined, "design-check（界面体检）") {
		t.Fatalf("expected only review reminder, got %v", up.Warnings)
	}
	if hosts.Exists(filepath.Join(home, ".agents", "skills", "evospec-review")) || hosts.Exists(filepath.Join(home, ".agents", "evospec-review.json")) {
		t.Fatal("upgrade unexpectedly installed unselected review")
	}
	r := expect(t, Prepare(Options{Operation: "check", Object: "tools", Hosts: []string{hosts.Codex}}).Execute(), "success", false)
	got := map[string]Result{}
	for _, item := range r.Results {
		got[item.Tool] = item
	}
	if got["impact"].Version != want || got["design-check"].Version != want || got["review"].State != "missing" {
		t.Fatal(r)
	}
	manual := filepath.Join(home, ".agents", "skills", "evospec-review", "SKILL.md")
	save(t, manual, []byte("custom review"))
	expect(t, Prepare(Options{Operation: "update", Object: "tools", Hosts: []string{hosts.Codex}}).Execute(), "success", false)
	if string(read(t, manual)) != "custom review" || hosts.Exists(filepath.Join(home, ".agents", "evospec-review.json")) {
		t.Fatal("manual review copy taken over")
	}
}

func TestUpdateReminderSuppressesExistingTool(t *testing.T) {
	home, _ := fixture(t)
	id := strings.Repeat("12", 16)
	files, _, err := resources.BuildTool("impact", hosts.User, id)
	if err != nil {
		t.Fatal(err)
	}
	delete(files, resources.ManifestFile)
	dir := filepath.Join(home, ".agents", "skills", "evospec-impact")
	for rel, b := range files {
		save(t, filepath.Join(dir, rel), b)
	}
	manifest := historicalManifest(t, "evospec-impact", "1.0.3", id, files)
	save(t, filepath.Join(dir, resources.ManifestFile), manifest)
	save(t, filepath.Join(home, ".agents", "evospec-impact.json"), historicalRecord(manifest, hosts.User, "evospec-impact", id))
	// Pre-plant manual copies of all newer tools; upgrading impact 1.0.3 -> 1.3.0 must not prompt for any.
	save(t, filepath.Join(home, ".agents", "skills", "evospec-sharpen", "SKILL.md"), []byte("manual sharpen"))
	save(t, filepath.Join(home, ".agents", "skills", "evospec-design-check", "SKILL.md"), []byte("manual design-check"))
	save(t, filepath.Join(home, ".agents", "skills", "evospec-review", "SKILL.md"), []byte("manual review"))
	up := expect(t, Prepare(Options{Operation: "update", Object: "tools", Hosts: []string{hosts.Codex}}).Execute(), "success", true)
	if strings.Contains(strings.Join(up.Warnings, " "), "新增可选工具") {
		t.Fatalf("unexpected reminder when newer tools already exist: %v", up.Warnings)
	}
}

func assertToolResults(t *testing.T, r Report, states map[string]string, version string) {
	t.Helper()
	if len(r.Results) != 2 {
		t.Fatal(r)
	}
	got := map[string]Result{}
	for _, item := range r.Results {
		got[item.Tool] = item
	}
	for tool, state := range states {
		item, ok := got[tool]
		if !ok || item.State != state || item.Version != version {
			t.Fatal(r)
		}
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func plantManagedTool(t *testing.T, repo, home, key, version, id string) {
	t.Helper()
	tag := "tools-v" + version
	if err := exec.Command("git", "-C", repo, "rev-parse", "--verify", tag+"^{commit}").Run(); err != nil {
		t.Skipf("historical tool upgrade requires Git revision %s", tag)
	}
	raw, err := exec.Command("git", "-C", repo, "archive", "--format=zip", tag, "resources/tools/evospec-"+key).Output()
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(home, ".agents", "skills", "evospec-"+key)
	files := map[string][]byte{}
	prefix := "resources/tools/evospec-" + key + "/"
	for _, f := range zr.File {
		if f.FileInfo().IsDir() || !strings.HasPrefix(f.Name, prefix) {
			continue
		}
		rel := strings.TrimPrefix(f.Name, prefix)
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		if _, err := buf.ReadFrom(rc); err != nil {
			t.Fatal(err)
		}
		rc.Close()
		files[rel] = buf.Bytes()
		save(t, filepath.Join(dir, rel), buf.Bytes())
	}
	if len(files) == 0 {
		t.Fatal("empty historical tool")
	}
	manifest := historicalManifest(t, "evospec-"+key, version, id, files)
	save(t, filepath.Join(dir, resources.ManifestFile), manifest)
	save(t, filepath.Join(home, ".agents", "evospec-"+key+".json"), historicalRecord(manifest, hosts.User, "evospec-"+key, id))
}

func historicalManifest(t *testing.T, name, version, id string, files map[string][]byte) []byte {
	t.Helper()
	type payload struct {
		Format  int               `json:"format"`
		Name    string            `json:"name"`
		Version string            `json:"version"`
		Files   map[string]string `json:"files"`
		ID      string            `json:"installation"`
	}
	m := payload{Format: 1, Name: name, Version: version, Files: map[string]string{}, ID: id}
	for rel, b := range files {
		sum := sha256.Sum256(bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n")))
		m.Files[rel] = hex.EncodeToString(sum[:])
	}
	body, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	return append(body, '\n')
}

func historicalRecord(manifest []byte, scope, name, id string) []byte {
	sum := sha256.Sum256(manifest)
	body, _ := json.MarshalIndent(struct {
		Format int    `json:"format"`
		Name   string `json:"name"`
		Scope  string `json:"scope"`
		ID     string `json:"installation"`
		Digest string `json:"manifest"`
	}{1, name, scope, id, hex.EncodeToString(sum[:])}, "", "  ")
	return append(body, '\n')
}
