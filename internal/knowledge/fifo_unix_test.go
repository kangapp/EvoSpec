//go:build unix

package knowledge

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestFIFODoesNotBlock(t *testing.T) {
	root := healthyProject(t)
	fifo := filepath.Join(root, "evospec", "pipe")
	if err := syscall.Mkfifo(fifo, 0644); err != nil {
		t.Fatal(err)
	}
	done := make(chan Report, 1)
	go func() {
		r, err := Check(root)
		if err != nil {
			t.Errorf("%v", err)
		}
		done <- r
	}()
	select {
	case r := <-done:
		if findFinding(r, "evospec/pipe", StateUnsafe) == nil {
			t.Fatalf("fifo should be unsafe: %+v", r.Findings)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Check blocked on FIFO")
	}
}

func TestDecisionFIFODoesNotBlock(t *testing.T) {
	root := healthyProject(t)
	if err := os.Remove(filepath.Join(root, "evospec", "decision.md")); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(filepath.Join(root, "evospec", "decision.md"), 0644); err != nil {
		t.Fatal(err)
	}
	done := make(chan Report, 1)
	go func() {
		r, err := Check(root)
		if err != nil {
			t.Errorf("%v", err)
		}
		done <- r
	}()
	select {
	case r := <-done:
		if findFinding(r, "evospec/decision.md", StateUnsafe) == nil {
			t.Fatalf("decision fifo should be unsafe: %+v", r.Findings)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Check blocked on decision FIFO")
	}
}

func TestLinkToProjectFIFOIsUnsafe(t *testing.T) {
	root := healthyProject(t)
	if err := os.MkdirAll(filepath.Join(root, "docs"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(filepath.Join(root, "docs", "pipe"), 0644); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "evospec/notes.md", "[管道](../docs/pipe)\n")
	done := make(chan Report, 1)
	go func() {
		r, err := Check(root)
		if err != nil {
			t.Errorf("%v", err)
		}
		done <- r
	}()
	select {
	case r := <-done:
		if findFinding(r, "evospec/notes.md:1", StateUnsafe) == nil {
			t.Fatalf("link to fifo must be unsafe: %+v", r.Findings)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Check blocked on linked FIFO")
	}
}

func TestNestedSymlinkDotDotFIFODoesNotBlock(t *testing.T) {
	root := healthyProject(t)
	if err := os.MkdirAll(filepath.Join(root, "docs", "nested"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(filepath.Join(root, "docs", "target"), 0644); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "evospec/target", "plain\n")
	if err := os.Remove(filepath.Join(root, "evospec", "decision.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../docs/nested", filepath.Join(root, "evospec", "via")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("via/../target", filepath.Join(root, "evospec", "decision.md")); err != nil {
		t.Fatal(err)
	}
	done := make(chan Report, 1)
	go func() {
		r, err := Check(root)
		if err != nil {
			t.Errorf("%v", err)
		}
		done <- r
	}()
	select {
	case r := <-done:
		if findFinding(r, "evospec/decision.md", StateUnsafe) == nil {
			t.Fatalf("posix-resolved fifo must be unsafe: %+v", r.Findings)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Check blocked on nested symlink FIFO")
	}
}

func TestShardFIFODoesNotBlock(t *testing.T) {
	for _, rel := range []string{"evospec/devlog", "evospec/decisions", "evospec/devlog/2026.md", "evospec/decisions/old.md", "evospec/devlog/nested/pipe"} {
		t.Run(rel, func(t *testing.T) {
			root := t.TempDir()
			fifo := filepath.Join(root, rel)
			if err := os.MkdirAll(filepath.Dir(fifo), 0755); err != nil {
				t.Fatal(err)
			}
			if err := syscall.Mkfifo(fifo, 0644); err != nil {
				t.Fatal(err)
			}
			done := make(chan Report, 1)
			go func() {
				r, err := Check(root)
				if err != nil {
					t.Errorf("%v", err)
				}
				done <- r
			}()
			select {
			case r := <-done:
				requireSingleUnsafe(t, r, rel)
			case <-time.After(2 * time.Second):
				t.Fatal("Check blocked on shard FIFO")
			}
		})
	}
}

func TestCheckChangesFIFODoesNotBlock(t *testing.T) {
	root := t.TempDir()
	fifo := filepath.Join(root, "evospec", "changes", "0001-pipe", "change.md")
	if err := os.MkdirAll(filepath.Dir(fifo), 0755); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(fifo, 0644); err != nil {
		t.Fatal(err)
	}
	done := make(chan ChangesReport, 1)
	go func() {
		r, err := CheckChanges(root)
		if err != nil {
			t.Errorf("%v", err)
		}
		done <- r
	}()
	select {
	case r := <-done:
		if len(r.Entries) != 1 || r.Entries[0].State != StateUnsafe {
			t.Fatalf("changes fifo should be unsafe: %+v", r.Entries)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("CheckChanges blocked on FIFO")
	}
}
