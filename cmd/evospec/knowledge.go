package main

import (
	"evospec/internal/hosts"
	"evospec/internal/knowledge"
	"evospec/internal/manage"
)

func runKnowledgeCheck(o manage.Options) manage.Report {
	if len(o.Hosts) > 0 {
		return manage.Problem(o, "INVALID_ARGUMENT", "check knowledge 不接受 --host", "查看 evospec --help")
	}
	for _, scope := range o.Scopes {
		if scope != hosts.Project {
			return manage.Problem(o, "INVALID_ARGUMENT", "check knowledge 只接受 --scope project", "查看 evospec --help")
		}
	}
	if o.Dir != "" {
		return manage.Problem(o, "INVALID_ARGUMENT", "check knowledge 不接受 --dir", "查看 evospec --help")
	}
	if o.Path != "" {
		return manage.Problem(o, "INVALID_ARGUMENT", "check knowledge 不接受 --path", "查看 evospec --help")
	}
	if len(o.Tools) > 0 {
		return manage.Problem(o, "INVALID_ARGUMENT", "check knowledge 不接受 --tool", "查看 evospec --help")
	}
	if len(o.Approvals) > 0 {
		return manage.Problem(o, "INVALID_ARGUMENT", "check knowledge 不接受 --approve", "查看 evospec --help")
	}
	if o.TargetVersion != "" {
		return manage.Problem(o, "INVALID_ARGUMENT", "check knowledge 不接受 --target-version", "查看 evospec --help")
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
