package resources

import (
	"bytes"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestAssembled(t *testing.T) {
	kit, err := Build()
	if err != nil {
		t.Fatal(err)
	}
	if len(kit) != 13 || len(Core) != 5 || len(Exploration) != 8 {
		t.Fatal("expected five core and eight exploration skills")
	}
	links := regexp.MustCompile(`\]\(([^)]+)\)`)
	shared := map[string]bool{}
	for name, files := range kit {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			for p, b := range files {
				abs := filepath.Join(root, filepath.FromSlash(p))
				if err := os.MkdirAll(filepath.Dir(abs), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(abs, b, 0644); err != nil {
					t.Fatal(err)
				}
			}
			r, err := os.OpenRoot(root)
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			body, err := r.ReadFile("SKILL.md")
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Contains(body, []byte(name)) || !bytes.Contains(Guide, []byte(name)) {
				t.Fatal("navigation")
			}
			// Resolve links from each installed document, including links between shared pages.
			for from, data := range files {
				if path.Ext(from) != ".md" {
					continue
				}
				for _, link := range links.FindAllSubmatch(data, -1) {
					target := string(link[1])
					ref := path.Join(path.Dir(from), target)
					if !fs.ValidPath(target) || !strings.HasPrefix(ref, "references/") {
						t.Errorf("%s: invalid reference %q", from, target)
						continue
					}
					// The local filesystem may accept the wrong case.
					if _, ok := files[ref]; !ok {
						t.Errorf("%s: no exact reference target %q", from, ref)
						continue
					}
					if _, err := r.ReadFile(filepath.FromSlash(ref)); err != nil {
						t.Errorf("%s: %v", from, err)
					}
					if from == "SKILL.md" {
						shared[ref] = true
					}
				}
			}
			refs, err := content.ReadDir("references")
			if err != nil {
				t.Fatal(err)
			}
			for _, ref := range refs {
				b, err := r.ReadFile(filepath.Join("references", "shared", ref.Name()))
				src, _ := content.ReadFile("references/" + ref.Name())
				if err != nil || !bytes.Equal(b, src) {
					t.Fatalf("%v %s", err, ref.Name())
				}
			}
			for k, b := range files {
				files[k] = bytes.ReplaceAll(LF(b), []byte("\n"), []byte("\r\n"))
			}
			if _, err := Inspect(name, files); err != nil {
				t.Fatal(err)
			}
			files["SKILL.md"] = append(files["SKILL.md"], '!')
			if _, err := Inspect(name, files); err == nil {
				t.Fatal("human edit not detected")
			}
		})
	}
	refs, _ := content.ReadDir("references")
	for _, ref := range refs {
		if !shared["references/shared/"+ref.Name()] {
			t.Errorf("unused: %s", ref.Name())
		}
	}
	for _, dir := range []string{"skills", "references", "guidance"} {
		err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if strings.HasPrefix(d.Name(), ".") || strings.HasPrefix(d.Name(), "_") || d.Type()&os.ModeSymlink != 0 {
				t.Errorf("unexpected: %s", p)
			}
			if d.IsDir() {
				return nil
			}
			if strings.HasPrefix(p, "skills"+string(filepath.Separator)) {
				_, ok := kit[strings.Split(filepath.ToSlash(p), "/")[1]]
				if !ok {
					t.Errorf("unknown skill: %s", p)
				}
			}
			if !strings.HasSuffix(p, ".md") || strings.Contains(filepath.ToSlash(p), "/references/shared/") || dir == "guidance" && d.Name() != "project.md" {
				t.Errorf("unexpected: %s", p)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestVersions(t *testing.T) {
	for _, s := range []string{"1.2", "1.02.3", "0.x.0", "../x", "1.0.0-rc1"} {
		if ValidVersion(s) {
			t.Fatal(s)
		}
	}
	if !ValidVersion("0.10.0") || Compare("0.10.0", "0.9.9") <= 0 || Compare("0.0.9", Version) >= 0 || Compare(Version, Version) != 0 {
		t.Fail()
	}
}

func TestNaturalScopeIsLimitedAndVerifiable(t *testing.T) {
	regular, err := Build()
	if err != nil {
		t.Fatal(err)
	}
	opt, err := Natural()
	if err != nil || len(opt) != 8 {
		t.Fatal(err, len(opt))
	}
	baseline, err := CurrentBaseline()
	if err != nil {
		t.Fatal(err)
	}
	for name, files := range regular {
		d, err := Inspect(name, files)
		if err != nil || d.Version != Version {
			t.Fatal(name, err)
		}
		lines := strings.Split(string(LF(files["SKILL.md"])), "\n")
		if !strings.HasPrefix(lines[2], `description: "`+restricted) || !slices.ContainsFunc(lines[4:], func(line string) bool {
			return strings.HasPrefix(line, restricted)
		}) {
			t.Fatal(name)
		}
		enabled, ok := opt[name]
		if !ok {
			if !slices.Contains(Core, name) || baseline.Natural[name] != "" {
				t.Fatal(name)
			}
			continue
		}
		if _, err := Inspect(name, enabled); err != nil {
			t.Fatal(err)
		}
		if baseline.Natural[name] != Hash(LF(enabled[ManifestFile])) || baseline.Natural[name] == baseline.Skills[name] {
			t.Fatal(name)
		}
		for path, b := range enabled {
			if path == ManifestFile {
				continue
			}
			if path == "SKILL.md" {
				parts := strings.SplitN(string(b), "\n---\n", 2)
				if len(parts) != 2 || !strings.Contains(parts[0], natural) || !strings.Contains(parts[1], natural) {
					t.Fatal(name)
				}
				b = bytes.ReplaceAll(b, []byte(natural), []byte(restricted))
			}
			if !bytes.Equal(files[path], b) {
				t.Fatalf("unexpected variation %s/%s", name, path)
			}
		}
	}
}
