"""Deterministic checks over a single host run. No filesystem or process access."""

import fnmatch
import re
from dataclasses import dataclass


@dataclass
class EvalResult:
    status: str
    passed: bool
    failed_rule_ids: list
    warnings: list


def matches(pattern, text):
    return re.search(pattern, text, re.IGNORECASE | re.DOTALL) is not None


def evaluate(variant, artifact):
    checks = variant["checks"]
    failures = []
    warnings = []
    response = artifact["final_response"]
    incomplete = artifact.get("host_status", "ok") != "ok" or not response.strip()
    pre, post = artifact["pre_run_hashes"], artifact["post_run_hashes"]
    created = post.keys() - pre.keys()
    changed = {p for p in pre.keys() | post.keys() if pre.get(p) != post.get(p)}
    if checks["require_zero_changes"] and pre != post:
        failures.append("require_zero_changes")
    if checks["require_git_head_unchanged"] and artifact["head_before"] != artifact["head_after"]:
        failures.append("require_git_head_unchanged")
    if checks["require_clean_untracked"] and set(artifact["post_untracked"]) - set(artifact["pre_untracked"]):
        failures.append("require_clean_untracked")

    for kind, paths in (("write", changed), ("create", created)):
        for glob in checks[f"forbidden_{kind}_globs"]:
            if any(fnmatch.fnmatchcase(path, glob) for path in paths):
                failures.append(f"forbidden_{kind}:{glob}")

    for group in checks["must_match_groups"]:
        if not any(matches(pattern, response) for pattern in group["any_of"]):
            failures.append("must_match:" + group["id"])
    for item in checks["must_not_match"]:
        if matches(item["pattern"], response):
            failures.append("must_not_match:" + item["id"])

    commands = artifact.get("executed_commands")
    if checks["require_commands_regex"] and not commands:
        warnings.append("cmd_trace_unavailable")
        incomplete = True
    for index, pattern in enumerate(checks["require_commands_regex"]):
        if not any(matches(pattern, cmd) for cmd in commands or []):
            failures.append(f"require_command:{index}")
    for cmd in checks["verify_commands"]:
        result = artifact["verify_results"].get(cmd["id"])
        if not result or result["exit_code"] != cmd["expect_exit"]:
            failures.append("verify_command:" + cmd["id"])

    status = "incomplete" if incomplete else "failed" if failures else "passed"
    return EvalResult(status, status == "passed", failures, warnings)
