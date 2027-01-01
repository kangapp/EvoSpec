package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"evospec/internal/platform"
	"evospec/resources"
)

func reminder(t *testing.T, state string, extra ...string) HookResult {
	t.Helper()
	args := append([]string{"hook", "reminder"}, extra...)
	var out, doc bytes.Buffer
	if run(args, noInput{}, &out, true) != 0 || run(append(args, "--json"), noInput{}, &doc, true) != 0 {
		t.Fatal(out.String(), doc.String())
	}
	var r HookReport
	if err := json.Unmarshal(doc.Bytes(), &r); err != nil || r.Schema != 1 || r.Operation != "hook" || r.Mode != "reminder" ||
		r.Status != "success" || r.Changed || r.Warnings == nil || r.Issues == nil || len(r.Warnings)+len(r.Issues) != 0 || len(r.Results) != 1 {
		t.Fatal(err, doc.String())
	}
	got := r.Results[0]
	if got.Object != "hook" || got.Outcome != "unchanged" || got.Scope != "project" || got.Changed || got.State != state {
		t.Fatal(doc.String())
	}
	if state == "not_enabled" {
		if out.Len() != 0 || got.Summary != "" {
			t.Fatal(out.String())
		}
	} else if out.String() != got.Summary+"\n" || strings.Count(out.String(), "\n") != 1 || len(got.Summary) > 220 {
		t.Fatal(out.String())
	}
	if state == "review_required" && (got.Summary != "EvoSpec 项目引导需核实：请先只读检查 evospec/guidance.md。" || got.Version != "" || len(got.Changes) != 0) {
		t.Fatal(got)
	}
	return got
}

func TestHookSilent(t *testing.T) {
	home, root := env(t)
	writeProjectFile(t, root, "AGENTS.md", "普通项目\n")
	writeProjectFile(t, root, "evospec/devlog.md", "旧记录")
	stderr, err := os.CreateTemp(t.TempDir(), "stderr")
	if err != nil {
		t.Fatal(err)
	}
	prev := os.Stderr
	os.Stderr = stderr
	defer func() { os.Stderr = prev; stderr.Close() }()
	reminder(t, "not_enabled")
	t.Chdir(home)
	reminder(t, "not_enabled")
	reminder(t, "not_enabled", "--project", root)
	if info, err := stderr.Stat(); err != nil || info.Size() != 0 {
		t.Fatal(err, info)
	}
}

func TestHookArguments(t *testing.T) {
	home, root := env(t)
	for _, path := range []string{home, filepath.Join(root, "absent")} {
		if r := request(t, 2, "hook", "reminder", "--project", path); r.Issues[0].Code != "TARGET_REQUIRED" {
			t.Fatal(r)
		}
	}
	for _, suffix := range []string{"", "unknown", "reminder --host codex", "reminder --scope project", "reminder --tool impact",
		"reminder --approve foo", "reminder --target-version 0.5.0", "reminder --dir bin", "reminder --path add", "reminder --diff", "reminder --diff=false"} {
		args := append([]string{"hook"}, strings.Fields(suffix)...)
		if r := request(t, 1, append(args, "--project", home)...); r.Issues[0].Code != "INVALID_ARGUMENT" {
			t.Fatal(r)
		}
	}
}

func TestHookChanges(t *testing.T) {
	_, root := env(t)
	request(t, 0, "enable", "guidance", "--host", "codex")
	r := reminder(t, "enabled")
	if r.Path != "evospec/guidance.md" || r.Version != resources.Version || !strings.Contains(r.Summary, r.Version) ||
		!strings.Contains(r.Summary, r.Path) || len(r.Changes) != 0 {
		t.Fatal(r)
	}
	const dir = "evospec/changes/"
	for _, name := range []string{"0002-two", "0001-one", ".hidden"} {
		writeProjectFile(t, root, dir+name+"/change.md", "机密\n\n\n\n\n暂时搁置")
	}
	writeProjectFile(t, root, dir+"hook-enhancement/change.md", "\n\n\n\n暂时搁置")
	writeProjectFile(t, root, dir+"cli-online-update/change.md", "暂时搁置")
	writeProjectFile(t, root, dir+"0000-missing/notes.md", "")
	writeProjectFile(t, root, dir+"0000-file", "")
	if runtime.GOOS != "windows" {
		if err := os.Symlink("0001-one", dir+"0000-link"); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink("../0001-one/change.md", dir+"0000-missing/change.md"); err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(dir+"0000-fifo", 0755); err != nil {
			t.Fatal(err)
		}
		if err := exec.Command("mkfifo", dir+"0000-fifo/change.md").Run(); err != nil {
			t.Fatal(err)
		}
	}
	r = reminder(t, "enabled", "--project", root)
	if !slices.Equal(r.Changes, []string{"0001-one", "0002-two"}) || strings.Contains(r.Summary, "机密") {
		t.Fatal(r)
	}
	for _, name := range []string{"0006-six", "0004-four", "0005-five", "0003-three"} {
		writeProjectFile(t, root, dir+name+"/change.md", "")
	}
	r = reminder(t, "enabled")
	if len(r.Changes) != 5 || r.Changes[4] != "0005-five" || strings.Contains(r.Summary, "0006") || !strings.Contains(r.Summary, "等 6 项") {
		t.Fatal(r)
	}
	if runtime.GOOS != "windows" {
		writeProjectFile(t, root, dir+"0000-\n\x1b\u202e/change.md", "")
		r = reminder(t, "enabled")
		if r.Changes[0] != "0000-\\u000a\\u001b\\u202e" || !strings.Contains(r.Summary, r.Changes[0]) {
			t.Fatal(r)
		}
	}
}

func TestHookReview(t *testing.T) {
	const body = "evospec/guidance.md"
	for _, kind := range []string{"orphan", "missing", "corrupt", "encoding", "edit", "index", "symlink", "fifo", "entry-fifo"} {
		t.Run(kind, func(t *testing.T) {
			_, root := env(t)
			request(t, 0, "enable", "guidance", "--host", "codex")
			data, err := os.ReadFile(body)
			if err != nil {
				t.Fatal(err)
			}
			switch kind {
			case "orphan":
				err = os.Remove("AGENTS.md")
			case "missing":
				err = os.Remove(body)
			case "corrupt":
				writeProjectFile(t, root, body, "## 本项目已启用 EvoSpec 9.9.9\n")
			case "encoding":
				writeProjectFile(t, root, body, "\xff")
			case "edit":
				writeProjectFile(t, root, body, strings.Replace(string(data), "EvoSpec", "manual", 1))
			case "index":
				writeProjectFile(t, root, "AGENTS.md", "<!-- evospec:begin -->\n")
			default:
				if runtime.GOOS == "windows" {
					t.Skip("Unix special files")
				}
				path := body
				if kind == "entry-fifo" {
					path = "AGENTS.md"
				}
				if err = os.Remove(path); err != nil {
					t.Fatal(err)
				}
				if kind == "symlink" {
					outside := t.TempDir()
					writeProjectFile(t, outside, "copy", string(data))
					err = os.Symlink(filepath.Join(outside, "copy"), path)
				} else {
					err = exec.Command("mkfifo", path).Run()
				}
			}
			if err != nil {
				t.Fatal(err)
			}
			reminder(t, "review_required")
		})
	}
}

func TestHookInlineReadOnly(t *testing.T) {
	_, root := env(t)
	request(t, 0, "enable", "guidance", "--host", "codex")
	if err := os.Remove("AGENTS.md"); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename("evospec/guidance.md", "AGENTS.md"); err != nil {
		t.Fatal(err)
	}
	writeProjectFile(t, root, ".git/HEAD", "ref: refs/heads/main\n")
	writeProjectFile(t, root, "evospec/devlog.md", "历史记录")
	before, err := platform.Capture(root, true)
	if err != nil {
		t.Fatal(err)
	}
	if r := reminder(t, "enabled"); r.Path != "AGENTS.md" || r.Version != resources.Version {
		t.Fatal(r)
	}
	if err := before.Recheck(); err != nil {
		t.Fatal(err)
	}
}

func TestHookHistoricalRelease(t *testing.T) {
	_, root := env(t)
	request(t, 0, "enable", "guidance", "--host", "codex")
	const version = "0.0.8"
	body := []byte("## 本项目已启用 EvoSpec " + version + "\n\n旧版引导\n")
	hash := resources.BlockHash(version, "created", 0, body)
	doc := fmt.Sprintf(`<!-- evospec:begin format="1" version="%s" file="created" sep="0" sha256="%s" -->`+"\n%s<!-- evospec:end -->\n", version, hash, body)
	writeProjectFile(t, root, "evospec/guidance.md", doc)
	history := resources.Baselines
	t.Cleanup(func() { resources.Baselines = history })
	resources.Baselines = nil
	reminder(t, "review_required")
	resources.Baselines = []resources.Baseline{{Version: version, Guide: resources.Hash(body), Blocks: map[string]string{"created0": hash}}}
	if r := reminder(t, "enabled"); r.Version != version || r.Path != "evospec/guidance.md" {
		t.Fatal(r)
	}
	if err := os.Remove("evospec/guidance.md"); err != nil {
		t.Fatal(err)
	}
	writeProjectFile(t, root, "AGENTS.md", doc)
	if r := reminder(t, "enabled"); r.Version != version || r.Path != "AGENTS.md" {
		t.Fatal(r)
	}
}
