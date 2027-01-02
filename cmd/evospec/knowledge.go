package main

import (
	"evospec/internal/hosts"
	"evospec/internal/knowledge"
	"evospec/internal/manage"
)

func validateReadOnlyProjectCheck(o manage.Options, sub string) *manage.Report {
	if len(o.Hosts) > 0 {
		r := manage.Problem(o, "INVALID_ARGUMENT", "check "+sub+" 不接受 --host", "查看 evospec --help")
		return &r
	}
	for _, scope := range o.Scopes {
		if scope != hosts.Project {
			r := manage.Problem(o, "INVALID_ARGUMENT", "check "+sub+" 只接受 --scope project", "查看 evospec --help")
			return &r
		}
	}
	if o.Dir != "" {
		r := manage.Problem(o, "INVALID_ARGUMENT", "check "+sub+" 不接受 --dir", "查看 evospec --help")
		return &r
	}
	if o.Path != "" {
		r := manage.Problem(o, "INVALID_ARGUMENT", "check "+sub+" 不接受 --path", "查看 evospec --help")
		return &r
	}
	if len(o.Tools) > 0 {
		r := manage.Problem(o, "INVALID_ARGUMENT", "check "+sub+" 不接受 --tool", "查看 evospec --help")
		return &r
	}
	if len(o.Approvals) > 0 {
		r := manage.Problem(o, "INVALID_ARGUMENT", "check "+sub+" 不接受 --approve", "查看 evospec --help")
		return &r
	}
	if o.TargetVersion != "" {
		r := manage.Problem(o, "INVALID_ARGUMENT", "check "+sub+" 不接受 --target-version", "查看 evospec --help")
		return &r
	}
	return nil
}

func runKnowledgeCheck(o manage.Options) manage.Report {
	if bad := validateReadOnlyProjectCheck(o, "knowledge"); bad != nil {
		return *bad
	}

	env, err := hosts.Detect(o.Project)
	if err != nil {
		return manage.Problem(o, "TARGET_REQUIRED", err.Error(), "核实个人目录、工作目录和 --project 路径")
	}
	if env.Project == "" {
		return manage.Problem(o, "TARGET_REQUIRED", "无法安全确定独立项目根", "用 --project 指定独立的项目目录")
	}

	scan, err := knowledge.Check(env.Project)
	if err != nil {
		return manage.Problem(o, "INTERNAL_ERROR", err.Error(), "核实项目目录后重试")
	}

	r := manage.Report{
		Schema:    1,
		Operation: "check",
		Mode:      "check",
		Status:    "success",
		Changed:   false,
		Warnings:  []string{},
		Results:   []manage.Result{},
		Issues:    []manage.Issue{},
	}
	if scan.Warnings != nil {
		r.Warnings = scan.Warnings
	}
	if scan.Empty || len(scan.Findings) == 0 {
		r.Results = append(r.Results, manage.Result{
			Object:  "knowledge",
			Scope:   "project",
			Path:    "evospec",
			State:   "complete",
			Outcome: "unchanged",
			Summary: scan.Summary,
		})
		return r
	}
	for _, f := range scan.Findings {
		r.Results = append(r.Results, manage.Result{
			Object:  "knowledge",
			Scope:   "project",
			Path:    f.Path,
			State:   f.State,
			Outcome: "unchanged",
			Summary: f.Summary,
		})
	}
	return r
}

func runChangesCheck(o manage.Options) manage.Report {
	if bad := validateReadOnlyProjectCheck(o, "changes"); bad != nil {
		return *bad
	}

	env, err := hosts.Detect(o.Project)
	if err != nil {
		return manage.Problem(o, "TARGET_REQUIRED", err.Error(), "核实个人目录、工作目录和 --project 路径")
	}
	if env.Project == "" {
		return manage.Problem(o, "TARGET_REQUIRED", "无法安全确定独立项目根", "用 --project 指定独立的项目目录")
	}

	scan, err := knowledge.CheckChanges(env.Project)
	if err != nil {
		return manage.Problem(o, "INTERNAL_ERROR", err.Error(), "核实项目目录后重试")
	}

	r := manage.Report{
		Schema:    1,
		Operation: "check",
		Mode:      "check",
		Status:    "success",
		Changed:   false,
		Warnings:  []string{},
		Results:   []manage.Result{},
		Issues:    []manage.Issue{},
	}
	if scan.Warnings != nil {
		r.Warnings = scan.Warnings
	}
	if scan.Empty || len(scan.Entries) == 0 {
		r.Results = append(r.Results, manage.Result{
			Object:  "changes",
			Scope:   "project",
			Path:    "evospec/changes",
			State:   knowledge.StateEmpty,
			Outcome: "unchanged",
			Summary: scan.Summary,
		})
		return r
	}
	for _, e := range scan.Entries {
		r.Results = append(r.Results, manage.Result{
			Object:  "changes",
			Scope:   "project",
			Path:    e.Path,
			State:   e.State,
			Outcome: "unchanged",
			Summary: e.Summary,
		})
	}
	r.Warnings = append(r.Warnings, scan.Summary)
	return r
}
