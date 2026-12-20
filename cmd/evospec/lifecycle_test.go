package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"evospec/internal/hosts"
	"evospec/internal/manage"
)

// Run a real standalone executable. In particular, invoking an in-process
// test stub cannot verify that the installation starts after replacement.
func TestStandalone(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a standalone CLI")
	}
	temp, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".exe"
	}
	portable := filepath.Join(temp, "portable"+ext)
	build := exec.Command("go", "build", "-trimpath", "-buildvcs=false", "-o", portable, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	home, root := env(t)
	t.Setenv("PATH", temp)
	t.Setenv("SHELL", "/bin/zsh")
	call := func(bin string, code int, args ...string) manage.Report {
		t.Helper()
		cmd := exec.Command(bin, append(args, "--json")...)
		b, err := cmd.CombinedOutput()
		var r manage.Report
		if json.Unmarshal(b, &r) != nil || cmd.ProcessState.ExitCode() != code || r.ExitCode() != code {
			t.Fatalf("%v: %v want %d: %s", args, err, code, b)
		}
		return r
	}
	first := call(portable, 2, "install", "cli", "--dry-run")
	if first.Changed || first.Issues[0].Code != "PATH_CHOICE" {
		t.Fatal(first)
	}
	install := call(portable, 0, "install", "cli", "--path", "skip")
	target := install.Results[0].Path
	if !install.Changed || !hosts.Exists(target) {
		t.Fatal(install)
	}
	if again := call(portable, 0, "install", "cli", "--path", "skip"); again.Changed {
		t.Fatal("reinstalled")
	}
	if c := call(portable, 0, "check", "cli"); c.Changed || c.Results[0].Path != target {
		t.Fatal(c)
	}
	if c := call(target, 0, "update", "cli"); c.Changed {
		t.Fatal(c)
	}

	// Never touch the real HKCU registry from a test.
	dot := filepath.Join(home, ".zshrc")
	existing := []byte("# local config")
	if runtime.GOOS != "windows" {
		if err := os.WriteFile(dot, existing, 0600); err != nil {
			t.Fatal(err)
		}
		if !call(portable, 0, "install", "cli", "--path", "add").Changed {
			t.Fatal("didn't add path")
		}
		if call(portable, 0, "install", "cli", "--path", "add").Changed {
			t.Fatal("duplicated path")
		}
		b, err := os.ReadFile(dot)
		if err != nil || !bytes.HasPrefix(b, existing) || bytes.Count(b, []byte(">>> evospec")) != 1 {
			t.Fatal("lost config")
		}
	}
	call(target, 0, "enable", "--host", "codex")
	call(portable, 0, "uninstall", "cli")
	if hosts.Exists(target) || !hosts.Exists(portable) || !hosts.Exists(filepath.Join(root, "AGENTS.md")) || !hosts.Exists(filepath.Join(home, ".agents", "skills", "evospec-change")) {
		t.Fatal("uninstall scope")
	}
	if runtime.GOOS != "windows" {
		b, err := os.ReadFile(dot)
		if err != nil || !bytes.Equal(b, existing) {
			t.Fatal("startup content not recovered")
		}
	}
	userBin := filepath.Join(home, "bin")
	if err := os.MkdirAll(userBin, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", userBin)
	foreign := filepath.Join(userBin, "evospec"+ext)
	if err := os.WriteFile(foreign, []byte("foreign"), 0755); err != nil {
		t.Fatal(err)
	}
	call(portable, 2, "install", "cli")
	if b, err := os.ReadFile(foreign); err != nil || string(b) != "foreign" {
		t.Fatal("replaced unrelated executable")
	}
	// Skipping a PATH edit must not allow installation in an earlier
	// directory to shadow the unrelated executable.
	early := filepath.Join(home, "first")
	if err := os.Mkdir(early, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", early+string(os.PathListSeparator)+userBin)
	block := call(portable, 2, "install", "cli", "--dir", early, "--path", "skip")
	if block.Issues[0].Code != "COMMAND_CONFLICT" || hosts.Exists(filepath.Join(early, "evospec"+ext)) {
		t.Fatal(block)
	}
	t.Setenv("PATH", userBin)
	if err := os.Remove(foreign); err != nil {
		t.Fatal(err)
	}
	if r := call(portable, 0, "install", "cli"); r.Results[0].Path != foreign {
		t.Fatal("didn't use existing user bin")
	}
	if err := os.WriteFile(filepath.Join(home, ".agents", "skills", "evospec-change", "mine.md"), []byte("extra"), 0644); err != nil {
		t.Fatal(err)
	}
	blocked := call(portable, 2, "uninstall")
	if !hosts.Exists(foreign) || len(blocked.Issues) < 2 || blocked.Issues[1].Code != "DEPENDENCY_BLOCKED" {
		t.Fatal(blocked)
	}
	if err := os.Remove(filepath.Join(home, ".agents", "skills", "evospec-change", "mine.md")); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		call(foreign, 3, "uninstall")
		call(portable, 0, "uninstall", "cli")
	} else {
		call(foreign, 0, "uninstall")
	}
	if hosts.Exists(foreign) || !hosts.Exists(userBin) || !hosts.Exists(filepath.Join(root, "AGENTS.md")) {
		t.Fatal("cleanup")
	}
}
