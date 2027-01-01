package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"evospec/internal/hosts"
	"evospec/internal/manage"
)

type HookResult struct {
	manage.Result
	Changes []string `json:"changes,omitempty"`
}

type HookReport struct {
	Schema    int            `json:"schema"`
	Operation string         `json:"operation"`
	Mode      string         `json:"mode"`
	Status    string         `json:"status"`
	Changed   bool           `json:"changed"`
	Warnings  []string       `json:"warnings"`
	Results   []HookResult   `json:"results"`
	Issues    []manage.Issue `json:"issues"`
}

func (c *console) hook(o manage.Options, args []string) int {
	diff := slices.ContainsFunc(args, func(arg string) bool {
		return strings.HasPrefix(arg, "--diff=") || strings.HasPrefix(arg, "-diff=")
	})
	if o.Object != "reminder" || len(o.Hosts)+len(o.Scopes)+len(o.Tools)+len(o.Approvals) != 0 ||
		o.TargetVersion != "" || o.Dir != "" || o.Path != "" || o.Diff || diff {
		return c.finish(o, manage.Problem(o, "INVALID_ARGUMENT", "请使用 evospec hook reminder [--project <目录>] [--json]", "查看 evospec --help"))
	}
	env, err := hosts.Detect(o.Project)
	if err != nil {
		if o.Project != "" {
			return c.finish(o, manage.Problem(o, "TARGET_REQUIRED", err.Error(), "用 --project 指定独立的项目目录"))
		}
		env.Project = ""
	}
	result := HookResult{Result: manage.Result{Object: "hook", Scope: "project", Outcome: "unchanged"}}
	result.State, result.Path, result.Version = manage.HookGuidance(env)
	switch result.State {
	case "review_required":
		result.Summary = "EvoSpec 项目引导需核实：请先只读检查 evospec/guidance.md。"
	case "enabled":
		result.Summary = fmt.Sprintf("EvoSpec %s，请先完整读取 %s。", result.Version, clean(result.Path))
		changes := activeChanges(env.Project)
		result.Changes = changes[:min(5, len(changes))]
		for n := len(result.Changes); n > 0; n-- {
			line := result.Summary + "在途：" + strings.Join(changes[:n], "、")
			if n < len(changes) {
				line += fmt.Sprintf(" 等 %d 项", len(changes))
			}
			if len(line) <= 220 {
				result.Summary = line
				break
			}
			if n == 1 {
				result.Summary += fmt.Sprintf("在途变更 %d 项", len(changes))
			}
		}
	}
	if o.JSON {
		report := HookReport{Schema: 1, Operation: "hook", Mode: "reminder", Status: "success",
			Warnings: []string{}, Results: []HookResult{result}, Issues: []manage.Issue{}}
		if err := json.NewEncoder(c.out).Encode(report); err != nil {
			return 1
		}
	} else if result.Summary != "" {
		fmt.Fprintln(c.out, result.Summary)
	}
	return 0
}

func activeChanges(project string) []string {
	root, err := os.OpenRoot(project)
	if err != nil {
		return nil
	}
	defer root.Close()
	const dir = "evospec/changes"
	for _, path := range []string{"evospec", dir} {
		if info, err := root.Lstat(path); err != nil || !info.IsDir() {
			return nil
		}
	}
	entries, err := fs.ReadDir(root.FS(), dir)
	if err != nil {
		return nil
	}
	var names []string
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		if activeChange(root, filepath.Join(dir, entry.Name(), "change.md")) {
			names = append(names, clean(entry.Name()))
		}
	}
	return names
}

func activeChange(root *os.Root, path string) bool {
	info, err := root.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	file, err := root.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()
	if actual, err := file.Stat(); err != nil || !os.SameFile(info, actual) {
		return false
	}
	scanner := bufio.NewScanner(file)
	for i := 0; i < 5 && scanner.Scan(); i++ {
		if strings.Contains(scanner.Text(), "暂时搁置") {
			return false
		}
	}
	return scanner.Err() == nil
}
