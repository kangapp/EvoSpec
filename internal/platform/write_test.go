package platform

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func tmp(t *testing.T) string {
	t.Helper()
	d, err := CanonicalDir(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func snapshot(t *testing.T, p string, tree bool) Snapshot {
	t.Helper()
	s, e := Capture(p, tree)
	if e != nil {
		t.Fatal(e)
	}
	return s
}

func TestGroup(t *testing.T) {
	root := tmp(t)
	a := filepath.Join(root, "原 a.md")
	b := filepath.Join(root, "config", "b.md")
	if e := os.WriteFile(a, []byte("initial"), 0640); e != nil {
		t.Fatal(e)
	}
	before := snapshot(t, a, false)
	edits := []Change{Put(before, []byte("second"), 0600), Put(snapshot(t, b, false), []byte("b"), 0600)}
	changed, err := Apply(edits, func() error { return errors.New("模拟复查失败") })
	if !errors.Is(err, ErrVerification) || !errors.Is(err, ErrRestored) || changed || before.Recheck() != nil {
		t.Fatalf("dirty rollback: %t %v", changed, err)
	}
	if _, err := os.Stat(filepath.Dir(b)); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	changed, err = Apply(edits, nil)
	if !changed || err != nil {
		t.Fatal(err)
	}
	if after := snapshot(t, a, false); after.Mode().Perm() != before.Mode().Perm() || string(after.Bytes()) != "second" {
		t.Fatal(after.Mode())
	}
	if changed, err := Apply(edits, nil); changed || !errors.Is(err, ErrChanged) {
		t.Fatalf("stale: %v %v", changed, err)
	}
	if x, err := Apply([]Change{Drop(snapshot(t, b, false))}, nil); !x || err != nil {
		t.Fatal(err)
	}
	if snapshot(t, b, false).Exists() {
		t.Fatal(b)
	}
}

func TestConcurrentEdit(t *testing.T) {
	a := filepath.Join(tmp(t), "a.md")
	if err := os.WriteFile(a, []byte("first"), 0600); err != nil {
		t.Fatal(err)
	}
	changed, err := Apply([]Change{Put(snapshot(t, a, false), []byte("second"), 0600)}, func() error {
		return os.WriteFile(a, []byte("manual"), 0600)
	})
	if !errors.Is(err, ErrVerification) || errors.Is(err, ErrRestored) || !changed || string(snapshot(t, a, false).Bytes()) != "manual" {
		t.Fatalf("%v %v", changed, err)
	}
	siblings, _ := os.ReadDir(filepath.Dir(a))
	for _, d := range siblings {
		if strings.HasPrefix(d.Name(), ".evospec-") {
			slot := filepath.Join(filepath.Dir(a), d.Name())
			for _, name := range []string{"old", "new"} {
				b, _ := os.ReadFile(filepath.Join(slot, name))
				if string(b) == "first" {
					return
				}
			}
		}
	}
	t.Fatal("lost original")
}

func TestConcurrentEditOfOriginal(t *testing.T) {
	root := tmp(t)
	p := filepath.Join(root, "file.md")
	if err := os.WriteFile(p, []byte("initial"), 0600); err != nil {
		t.Fatal(err)
	}
	var saved string
	changed, err := Apply([]Change{Put(snapshot(t, p, false), []byte("installed"), 0600)}, func() error {
		// Simulate a writer that still had the old file open at replacement.
		matches, err := filepath.Glob(filepath.Join(root, ".evospec-*", "*"))
		if err != nil || len(matches) != 1 {
			return fmt.Errorf("cannot find backup: %v %v", matches, err)
		}
		saved = matches[0]
		return os.WriteFile(saved, []byte("external change"), 0600)
	})
	if !changed || !errors.Is(err, ErrVerification) || errors.Is(err, ErrRestored) || saved == "" {
		t.Fatal(changed, err)
	}
	if string(snapshot(t, p, false).Bytes()) != "installed" || string(snapshot(t, saved, false).Bytes()) != "external change" {
		t.Fatal("switched an original that had been edited")
	}
}

func TestDirUpdate(t *testing.T) {
	root := tmp(t)
	p := filepath.Join(root, ".agents", "skills", "sample")
	for i := 0; i < 2; i++ {
		initial := snapshot(t, p, true)
		target := map[string][]byte{"SKILL.md": []byte(fmt.Sprint(i)), "references/shared/one.md": []byte("test")}
		changed, err := Apply([]Change{{Before: initial, Files: target, Mode: 0644}}, func() error {
			entries, err := os.ReadDir(filepath.Dir(p))
			if err == nil && len(entries) != 1 {
				return fmt.Errorf("staging discovered: %d", len(entries))
			}
			return err
		})
		if !changed || err != nil {
			t.Fatal(err)
		}
		if got := snapshot(t, p, true); string(got.Files["SKILL.md"]) != fmt.Sprint(i) {
			t.Fatal(got.Files)
		}
	}
	old := snapshot(t, p, true)
	if changed, err := Apply([]Change{Drop(old)}, func() error { return errors.New("verify") }); err == nil || changed || old.Recheck() != nil {
		t.Fatal(err)
	}
	if changed, err := Apply([]Change{Drop(old)}, nil); !changed || err != nil {
		t.Fatal(err)
	}
}

func TestDangerousPaths(t *testing.T) {
	root := tmp(t)
	src := filepath.Join(root, "original")
	if err := os.WriteFile(src, []byte("human"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(src, src+".copy"); err == nil {
		if _, e := Capture(src, false); e == nil {
			t.Fatal("hard link accepted")
		}
	}
	if runtime.GOOS != "windows" {
		alias := filepath.Join(root, "outside")
		if err := os.Symlink(root, alias); err != nil {
			t.Fatal(err)
		}
		if _, err := Capture(filepath.Join(alias, "AGENTS.md"), false); err == nil {
			t.Fatal("parental alias")
		}
		if _, err := Capture(alias, true); err == nil {
			t.Fatal("alias accepted")
		}
	}
	s := snapshot(t, filepath.Join(root, "skills", "bad"), true)
	if changed, err := Apply([]Change{{Before: s, Files: map[string][]byte{"../../elsewhere": {}}}}, nil); err == nil || changed {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(src); err != nil || string(data) != "human" {
		t.Fatal(err)
	}
}
