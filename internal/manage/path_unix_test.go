//go:build darwin || linux

package manage

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"evospec/internal/hosts"
	"evospec/internal/platform"
)

func TestPathFragment(t *testing.T) {
	home, _ := fixture(t)
	dir := filepath.Join(home, "test dir ' $(touch SHOULD_NOT_EXIST) [*]")
	for _, shell := range []string{"/bin/bash", "/bin/zsh"} {
		if !hosts.Exists(shell) {
			continue
		}
		for _, initial := range []string{"", "/bin", dir, "/usr/bin:" + dir + ":/bin", dir + "xyz"} {
			f := string(snippet(dir, 0))
			cmd := exec.Command(shell, "-c", f+f+"printf '%s' \"$PATH\"")
			cmd.Env = []string{"HOME=" + home, "PATH=" + initial, "ZDOTDIR=" + home}
			got, err := cmd.Output()
			if err != nil || hosts.Exists("SHOULD_NOT_EXIST") {
				t.Fatal(shell, err)
			}
			if initial == "" && string(got) != dir {
				t.Errorf("%q", got)
			}
			if initial == dir || strings.Contains(initial, ":"+dir+":") {
				if string(got) != initial {
					t.Fatal("duplicated PATH", string(got))
				}
			} else if initial != "" && string(got) != initial+":"+dir {
				t.Fatal("wrong PATH", string(got))
			}
		}
	}
}

func TestPathOwnership(t *testing.T) {
	home, _ := fixture(t)
	t.Setenv("SHELL", "/bin/zsh")
	dir, record := userDirs(home)
	if !strings.HasPrefix(dir, home) || !strings.HasPrefix(record, home) {
		t.Fatal(dir, record)
	}
	dot := filepath.Join(home, ".zshrc")
	save(t, dot, []byte("# local comment"))
	r := installRecord{}
	p := Plan{env: hosts.Env{Home: home}}
	s := &step{}
	if err := p.configurePath(s, &r, dir, false); err != nil {
		t.Fatal(err)
	}
	if _, err := platform.Apply(s.writes, nil); err != nil {
		t.Fatal(err)
	}
	data := read(t, dot)
	save(t, dot, bytes.Replace(data, []byte("export PATH"), []byte("export USER_PATH"), 1))
	if pathIntact(*r.Path, dir, home) {
		t.Fatal("accepted human changes")
	}
	save(t, dot, append(data, []byte("export MY_VALUE=1\n")...))
	if !pathIntact(*r.Path, dir, home) {
		t.Fatal("unrelated change")
	}
	s = &step{}
	if err := p.configurePath(s, &r, dir, true); err != nil {
		t.Fatal(err)
	}
	if _, err := platform.Apply(s.writes, nil); err != nil {
		t.Fatal(err)
	}
	if string(read(t, dot)) != "# local comment\nexport MY_VALUE=1\n" {
		t.Fatal("joined user lines")
	}
	t.Setenv("ZDOTDIR", "../../outside")
	if _, err := startup(home); err == nil {
		t.Fatal("accepted unverified ZDOTDIR")
	}
	t.Setenv("SHELL", "/bin/fish")
	if _, err := startup(home); err == nil {
		t.Fatal("guessed shell syntax")
	}
}

func TestUserLocations(t *testing.T) {
	home, root := fixture(t)
	bin := filepath.Join(home, "bin")
	if err := os.Mkdir(bin, 0755); err != nil {
		t.Fatal(err)
	}
	if !suitableBin(home, root, bin) || suitableBin(home, root, root) {
		t.Fatal("bad default")
	}
	t.Setenv("VIRTUAL_ENV", home)
	if suitableBin(home, root, bin) {
		t.Fatal("accepted temporary environment")
	}
	if err := os.Chmod(bin, 0777); err != nil {
		t.Fatal(err)
	}
	if safeLocation(home, root, filepath.Join(bin, "other")) {
		t.Fatal("accepted public parent")
	}
	t.Setenv("VIRTUAL_ENV", "")
	dir, record := userDirs(home)
	r := installRecord{Format: 1, Source: "evospec-self", Version: "0.1.0", Target: filepath.Join(dir, binaryName())}
	if _, err := parseRecord(r.encode(), home, root, dir, record); err != nil {
		t.Fatal(err)
	}
	r.Created = []string{root}
	if _, err := parseRecord(r.encode(), home, root, dir, record); err == nil {
		t.Fatal("untrusted cleanup")
	}
}

func TestReadOnlyProjectAndRetry(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root bypasses the directory write check")
	}
	home, root := fixture(t)
	if err := os.Chmod(root, 0555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(root, 0755) })
	o := codex("enable", root)
	p := Prepare(o)
	expect(t, p.Preview(), "action_required", false, "PREFLIGHT_FAILED")
	if hosts.Exists(filepath.Join(home, ".agents")) {
		t.Fatal("preview installed skills")
	}
	r := expect(t, p.Execute(), "partial", true, "PREFLIGHT_FAILED")
	if !r.Results[0].Changed || hosts.Exists(filepath.Join(root, "AGENTS.md")) {
		t.Fatal(r)
	}
	if err := os.Chmod(root, 0755); err != nil {
		t.Fatal(err)
	}
	r = expect(t, Prepare(o).Execute(), "success", true)
	if r.Results[0].Changed || !r.Results[1].Changed {
		t.Fatal(r)
	}
	expect(t, Prepare(o).Execute(), "success", false)
}
