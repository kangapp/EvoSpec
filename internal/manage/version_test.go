package manage

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"evospec/internal/hosts"
	"evospec/resources"
)

func useBaselines(t *testing.T, baselines ...resources.Baseline) {
	t.Helper()
	old := resources.Baselines
	t.Cleanup(func() { resources.Baselines = old })
	resources.Baselines = baselines
}

// Simulate a different release with identical rules, not an arbitrary
// user-edited manifest. No historical binary is required to run this test.
func seedRelease(t *testing.T, base, version string) resources.Baseline {
	t.Helper()
	kit, err := resources.Build()
	if err != nil {
		t.Fatal(err)
	}
	b := resources.Baseline{Version: version, Skills: map[string]string{}, Compatible: true}
	for name, files := range kit {
		m, err := resources.Inspect(name, files)
		if err != nil {
			t.Fatal(err)
		}
		m.Version = version
		body := bytes.Replace(resources.LF(files["SKILL.md"]), []byte("EvoSpec "+resources.Version+"\n"), []byte("EvoSpec "+version+"\n"), 1)
		files["SKILL.md"] = body
		m.Files["SKILL.md"] = resources.Hash(body)
		raw, err := json.MarshalIndent(m, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		files[resources.ManifestFile] = append(raw, '\n')
		b.Skills[name] = resources.Hash(files[resources.ManifestFile])
		for rel, data := range files {
			save(t, filepath.Join(base, ".agents", "skills", name, filepath.FromSlash(rel)), data)
		}
	}
	return b
}

func TestIndependentUpdates(t *testing.T) {
	home, root := fixture(t)
	const old = "0.0.9"
	seedRelease(t, home, old)
	b := seedRelease(t, root, old)
	ag := filepath.Join(root, "AGENTS.md")
	body := bytes.Replace(resources.Guide, []byte("EvoSpec "+resources.Version+"\n"), []byte("EvoSpec "+old+"\n"), 1)
	b.Guide = resources.Hash(body)
	b.Blocks = map[string]string{"created0": checksum(old, "created", 0, body)}
	useBaselines(t, b)
	original := block{origin: "created", nl: "\n"}.render(old, body)
	save(t, ag, original)
	o := codex("update", root)
	r := expect(t, Prepare(o).Execute(), "success", true)
	if len(r.Warnings) < 2 || !bytes.Equal(read(t, ag), original) {
		t.Fatal("not an independent upgrade", r)
	}
	check := expect(t, Prepare(codex("check", root)).Execute(), "success", false)
	if check.Results[0].Version != resources.Version || check.Results[1].Version != old {
		t.Fatal(check)
	}
	other := Options{Operation: "enable", Object: "guidance", Hosts: []string{hosts.Claude}, Project: root}
	expect(t, Prepare(other).Execute(), "success", false)
	rule := filepath.Join(root, ".claude", "rules", "evospec.md")
	if hosts.Exists(rule) || !bytes.Equal(read(t, ag), original) {
		t.Fatal("adding host upgraded guide")
	}
	o.Hosts = nil
	o.Scopes = []string{hosts.Project}
	expect(t, Prepare(o).Execute(), "success", true)
	expect(t, Prepare(o).Execute(), "success", false)
	if !bytes.Contains(read(t, ag), resources.Index) || !bytes.Contains(read(t, filepath.Join(root, "evospec", "guidance.md")), resources.Guide) || hosts.Exists(rule) {
		t.Fatal("old guide not migrated")
	}
}

func TestBlockedProjectAndNewerRelease(t *testing.T) {
	home, root := fixture(t)
	useBaselines(t, seedRelease(t, home, "0.0.9"))
	o := codex("update", filepath.Join(root, "missing"))
	o.Scopes = []string{hosts.User, hosts.Project}
	expect(t, Prepare(o).Execute(), "partial", true, "TARGET_REQUIRED")
	if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
		t.Fatal(entries, err)
	}
	seedRelease(t, root, "99.0.0")
	o.Project = root
	o.Scopes = []string{hosts.Project}
	expect(t, Prepare(o).Execute(), "action_required", false, "VERSION_NEWER")
	manifest := filepath.Join(root, ".agents", "skills", resources.Names[0], resources.ManifestFile)
	save(t, manifest, bytes.Replace(read(t, manifest), []byte(`"format": 1`), []byte(`"format": 2`), 1))
	o.Operation = "uninstall"
	expect(t, Prepare(o).Execute(), "action_required", false, "FORMAT_UNSUPPORTED")
}
