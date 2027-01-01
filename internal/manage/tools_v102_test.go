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

func TestToolUpgradeManagedReleasesTo102(t *testing.T) {
	if resources.ToolVersion() != "1.0.2" {
		t.Fatalf("bundled tools %s", resources.ToolVersion())
	}
	repo := repoRoot(t)
	for _, version := range []string{"1.0.0", "1.0.1"} {
		t.Run(version, func(t *testing.T) {
			home, _ := fixture(t)
			id := strings.Repeat("ab", 16)
			for _, key := range []string{"impact", "challenge"} {
				plantManagedTool(t, repo, home, key, version, id)
			}
			o := Options{Operation: "check", Object: "tools", Hosts: []string{hosts.Codex}, Tools: []string{"impact", "challenge"}}
			r := expect(t, Prepare(o).Execute(), "success", false)
			if len(r.Results) != 2 {
				t.Fatal(r)
			}
			for _, item := range r.Results {
				if item.State != "outdated" || item.Version != version || item.Ownership != "cli" || item.BundledVersion != "1.0.2" {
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
				if err != nil || got != "1.0.2" || gotID != id {
					t.Fatal(key, got, gotID, err)
				}
			}
			o.Operation = "check"
			r = expect(t, Prepare(o).Execute(), "success", false)
			for _, item := range r.Results {
				if item.State != "complete" || item.Version != "1.0.2" {
					t.Fatal(item)
				}
			}
			o.Operation = "update"
			expect(t, Prepare(o).Execute(), "success", false)
		})
	}
}

func TestToolUpgradeLeavesManualCopy(t *testing.T) {
	repo := repoRoot(t)
	home, _ := fixture(t)
	manual := filepath.Join(home, ".agents", "skills", "evospec-impact", "SKILL.md")
	save(t, manual, []byte("manual copy"))
	plantManagedTool(t, repo, home, "challenge", "1.0.1", strings.Repeat("cd", 16))
	o := Options{Operation: "update", Object: "tools", Hosts: []string{hosts.Codex}, Tools: []string{"impact", "challenge"}}
	expect(t, Prepare(o).Execute(), "success", true)
	if string(read(t, manual)) != "manual copy" {
		t.Fatal("manual copy taken over")
	}
	if hosts.Exists(filepath.Join(home, ".agents", "evospec-impact.json")) {
		t.Fatal("manual copy acquired a management record")
	}
	r := expect(t, Prepare(Options{Operation: "check", Object: "tools", Hosts: []string{hosts.Codex}, Tools: []string{"impact", "challenge"}}).Execute(), "success", false)
	var sawManual, sawUpdated bool
	for _, item := range r.Results {
		if item.Tool == "impact" && item.Ownership == "manual" && item.State == "manual" {
			sawManual = true
		}
		if item.Tool == "challenge" && item.Version == "1.0.2" && item.State == "complete" {
			sawUpdated = true
		}
	}
	if !sawManual || !sawUpdated {
		t.Fatal(r)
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
		t.Fatalf("missing %s", tag)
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
