package resources

import (
	"bytes"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestAssembled(t *testing.T) {
	kit, err := Build()
	if err != nil {
		t.Fatal(err)
	}
	if len(kit) != 6 || kit["evospec-design"] == nil {
		t.Fatal("expected six skills including evospec-design")
	}
	design := kit["evospec-design"]
	for _, topic := range []string{
		"art", "type", "space", "action", "access", "tools", "identity",
		"inquiry", "analysis", "counter", "critique", "system", "refine",
		"patterns", "color", "components", "content", "visuals", "motion",
	} {
		ref := "references/" + topic + ".md"
		if len(design[ref]) == 0 || !bytes.Contains(design["SKILL.md"], []byte("]("+ref+")")) {
			t.Errorf("missing design topic or entry link: %s", ref)
		}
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
			if !strings.HasSuffix(p, ".md") || strings.Contains(filepath.ToSlash(p), "/references/shared/") || dir == "guidance" && d.Name() != "project.md" && d.Name() != "index.md" {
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
