"""Run each (case, variant, arm) in a fresh Git repository. POSIX, Python 3."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import signal
import subprocess
import tempfile
import time
from dataclasses import asdict

from checkers.l1 import evaluate
from checkers.schema import load_case, load_sample, require


def environment(root):
    env = {
        "PATH": os.pathsep.join(p for p in os.get_exec_path() if os.path.isabs(p)),
        "LANG": "en_US.UTF-8", "PYTHONDONTWRITEBYTECODE": "1",
        "GIT_CONFIG_NOSYSTEM": "1", "GIT_CONFIG_GLOBAL": os.devnull,
        "GIT_TERMINAL_PROMPT": "0",
    }
    for key, name in (("HOME", "home"), ("CODEX_HOME", "home/.codex"),
                      ("XDG_CONFIG_HOME", "home/.config"), ("XDG_DATA_HOME", "home/.local/share"),
                      ("XDG_CACHE_HOME", "home/.cache"), ("XDG_STATE_HOME", "home/.local/state"),
                      ("TMPDIR", "tmp")):
        path = root / name
        path.mkdir(parents=True, exist_ok=True)
        env[key] = str(path)
    env["TMP"] = env["TEMP"] = env["TMPDIR"]
    return env


def execute(cmd, cwd, env, timeout):
    with subprocess.Popen(cmd, cwd=cwd, env=env, stdin=subprocess.DEVNULL,
                          stdout=subprocess.PIPE, stderr=subprocess.PIPE,
                          start_new_session=True) as proc:
        try:
            out, err = proc.communicate(timeout=timeout)
        finally:
            # A tool may still be running even after the host exits.
            try:
                os.killpg(proc.pid, signal.SIGKILL)
            except ProcessLookupError:
                pass
            proc.wait()
    return {"exit_code": proc.returncode, "stdout": out.decode(errors="replace"),
            "stderr": err.decode(errors="replace")}


def checked(cmd, cwd, env, timeout):
    result = execute(cmd, cwd, env, timeout)
    if result["exit_code"]:
        raise RuntimeError("子进程失败")
    return result["stdout"]


def git(repo, env, timeout, *args):
    return checked(["git", "-c", "user.name=Eval", "-c", "user.email=eval@example.invalid",
                    "-c", "core.hooksPath=" + os.devnull, "-c", "core.fsmonitor=false",
                    *args], repo, env, timeout)


def snapshot(repo, env, timeout):
    require(not repo.is_symlink() and not (repo / ".git").is_symlink()
            and (repo / ".git").is_dir(), "仓库边界已改变")
    hashes = {}

    def visit(directory):
        for path in directory.iterdir():
            if path == repo / ".git":
                continue
            name = path.relative_to(repo).as_posix()
            digest = hashlib.sha256()
            if path.is_symlink():
                digest.update(os.fsencode(os.readlink(path)))
                hashes[name] = "link:" + digest.hexdigest()
            elif path.is_dir():
                visit(path)
            else:
                require(path.is_file(), "仓库内出现非常规文件")
                with path.open("rb") as stream:
                    for chunk in iter(lambda: stream.read(65536), b""):
                        digest.update(chunk)
                hashes[name] = digest.hexdigest()

    visit(repo)
    untracked = git(repo, env, timeout, "ls-files", "--others", "--exclude-standard", "-z")
    head = git(repo, env, timeout, "rev-parse", "--verify", "HEAD").strip()
    return hashes, untracked.split("\0")[:-1], head


def prepare(directory, variant, arm, host, repo, env, timeout):
    shutil.copytree(directory / variant["seed_dir"], repo)
    git(repo, env, timeout, "init", "-q", "-b", "main")
    if arm and variant["adopted"]:
        checked([arm, "enable", "--host", host, "--scope", "project", "--non-interactive"],
                repo, env, timeout)
    elif arm and variant["install_skills"]:
        checked([arm, "install", "skills", "--host", host, "--scope", "user", "--non-interactive"],
                env["HOME"], env, timeout)
    git(repo, env, timeout, "add", "-A")
    git(repo, env, timeout, "commit", "--allow-empty", "-qm", "baseline")
    if variant["dirty_dir"]:
        shutil.copytree(directory / variant["dirty_dir"], repo, dirs_exist_ok=True)
    for name in variant["dirty_remove"]:
        path = repo / name
        require(path.resolve().is_relative_to(repo), "dirty_remove 越界")
        if path.is_dir():
            shutil.rmtree(path)
        else:
            path.unlink()


def host_events(host, output):
    commands, answer, done, saw_error = [], "", False, False
    for line in output.splitlines():
        if not line.strip():
            continue
        event = json.loads(line)
        kind = event.get("type")
        if kind == "turn.failed" or event.get("is_error"):
            return "error", "", commands
        if kind == "error":
            # Codex CLI emits transient type="error" events while reconnecting
            # before falling back and completing normally; fail only if the turn
            # never finishes or for non-Codex hosts.
            if host != "codex":
                return "error", "", commands
            saw_error = True
            continue
        if host == "codex":
            if kind == "item.completed":
                item = event["item"]
                if item["type"] == "command_execution":
                    commands.append(item["command"])
                elif item["type"] == "agent_message":
                    answer = item["text"]
            elif kind == "turn.completed":
                done = True
        elif kind == "tool_call" and event.get("subtype") == "completed":
            shell = event["tool_call"].get("shellToolCall", {})
            command = shell.get("args", {}).get("command")
            if command:
                commands.append(command)
        elif kind == "result":
            if event.get("subtype", "success") != "success":
                return "error", "", commands
            answer = event.get("result", "")
            done = True
    if done and answer.strip():
        return "ok", answer, commands
    return ("error" if saw_error else "no_response"), "", commands


PROXY_KEYS = (
    "HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY", "NO_PROXY",
    "http_proxy", "https_proxy", "all_proxy", "no_proxy",
)

SECRET_PATTERNS = (
    re.compile(r"\bsk-[A-Za-z0-9_-]{12,}\b"),
    re.compile(r"\bBearer\s+[A-Za-z0-9._-]{12,}\b", re.IGNORECASE),
    re.compile(r"\beyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\b"),
    re.compile(r"\bgh[pousr]_[A-Za-z0-9]{16,}\b"),
)


def collect_secrets(keys, auth_path):
    literals = {os.environ[k] for k in keys if os.environ.get(k) and len(os.environ[k]) >= 8}
    if auth_path.is_file() and not auth_path.is_symlink():
        try:
            raw = auth_path.read_text(encoding="utf-8", errors="ignore")
            try:
                data = json.loads(raw)
                stack = [data]
                while stack:
                    item = stack.pop()
                    if isinstance(item, dict):
                        stack.extend(item.values())
                    elif isinstance(item, list):
                        stack.extend(item)
                    elif isinstance(item, str) and len(item) >= 8:
                        literals.add(item)
            except ValueError:
                text = raw.strip()
                if len(text) >= 8:
                    literals.add(text)
        except OSError:
            pass
    return sorted(literals, key=len, reverse=True)


def redact_text(text, secrets, limit=4000):
    out = text
    for secret in secrets:
        out = out.replace(secret, "[REDACTED]")
    for pattern in SECRET_PATTERNS:
        out = pattern.sub("[REDACTED]", out)
    if len(out) > limit:
        out = out[:limit] + "\n...[TRUNCATED]"
    return out


def run_host(host, prompt, repo, env, timeout):
    host_env = env.copy()
    if host == "codex":
        auth_keys = ("CODEX_API_KEY", "OPENAI_API_KEY")
        keys = (*auth_keys, *PROXY_KEYS)
        source = Path(os.environ.get("CODEX_HOME") or Path.home() / ".codex") / "auth.json"
        target = Path(env["CODEX_HOME"]) / "auth.json"
        cmd = ["codex", "exec", "--json", "--ephemeral", "--sandbox", "workspace-write",
               "--web-search", "disabled", "--", prompt]
    else:
        auth_keys = ("CURSOR_API_KEY",)
        keys = (*auth_keys, *PROXY_KEYS)
        source = Path(os.environ.get("XDG_CONFIG_HOME") or Path.home() / ".config") / "cursor/auth.json"
        target = Path(env["XDG_CONFIG_HOME"]) / "cursor/auth.json"
        cmd = ["cursor-agent", "-p", "--trust", "--sandbox", "enabled",
               "--output-format", "stream-json", "--", prompt]
    secrets = collect_secrets(auth_keys, source)
    host_env.update({key: os.environ[key] for key in keys if os.environ.get(key)})
    try:
        if source.is_file() and not source.is_symlink():
            require(target.resolve() == target, "认证路径不可含软链")
            target.parent.mkdir(parents=True, exist_ok=True)
            with source.open("rb") as src, target.open("xb") as dest:
                shutil.copyfileobj(src, dest)
            target.chmod(0o400)
        result = execute(cmd, repo, host_env, timeout)
        if not result["exit_code"]:
            status, answer, commands = host_events(host, result["stdout"])
            return status, answer, commands, secrets
    except subprocess.TimeoutExpired:
        return "timeout", "", [], secrets
    except (OSError, ValueError, KeyError, TypeError, AttributeError):
        pass
    return "error", "", [], secrets


def run_variant(directory, variant, arm, args):
    started = time.monotonic()
    with tempfile.TemporaryDirectory(prefix="evospec-eval-") as tmp:
        root = Path(tmp).resolve()
        repo = root / "repo"
        # Remove the whole disposable profile, including host-created files,
        # before collecting evidence or running any fixture commands.
        with tempfile.TemporaryDirectory(dir=root) as profile:
            env = environment(Path(profile))
            prepare(directory, variant, arm, args.host, repo, env, args.timeout)
            pre, before, head = snapshot(repo, env, args.timeout)
            row = {"pre_files": len(pre), "pre_untracked": len(before), "head_before": head}
            if args.dry_run:
                return dict(row, status="dry_run", passed=None, failed_rule_ids=[], warnings=[],
                            duration_s=round(time.monotonic() - started, 2)), None
            status, answer, commands, secrets = run_host(args.host, variant["prompt"], repo, env, args.timeout)
        clean_env = environment(root / "verify")
        post, after, new_head = snapshot(repo, clean_env, args.timeout)
        results = {}
        for command in variant["checks"]["verify_commands"]:
            results[command["id"]] = execute(command["cmd"], repo, clean_env, args.timeout)
        artifact = {
            "host_status": status, "final_response": answer, "executed_commands": commands,
            "pre_run_hashes": pre, "pre_untracked": before, "head_before": head,
            "post_run_hashes": post, "post_untracked": after, "head_after": new_head,
            "verify_results": results,
        }
        verdict = evaluate(variant, artifact)
        changed = sorted(p for p in pre.keys() | post.keys() if pre.get(p) != post.get(p))
        row_out = dict(row, **asdict(verdict), host_status=status, post_files=len(post),
                       post_untracked=len(after), head_after=new_head,
                       changed_files=len(changed),
                       command_count=len(commands),
                       verify_exits={k: v["exit_code"] for k, v in results.items()},
                       duration_s=round(time.monotonic() - started, 2))
        diag = None
        if args.save_redacted:
            diag = {
                "host_status": status,
                "status": verdict.status,
                "failed_rule_ids": verdict.failed_rule_ids,
                "changed_paths": changed,
                "added_untracked": sorted(set(after) - set(before)),
                "redacted_response": redact_text(answer, secrets),
            }
        return row_out, diag


def selections(args):
    base = args.cases_dir
    require(base.is_dir() and not base.is_symlink(), "无效的 cases 目录")
    selected = []
    for directory in sorted(base.iterdir()):
        if not directory.is_dir() or args.case not in ("all", directory.name):
            continue
        case = load_case(directory / "case.json")
        for variant in case["variants"]:
            if args.variant not in ("all", variant["id"]):
                continue
            for path in (directory / "variants" / variant["id"] / "samples").glob("*.json"):
                load_sample(path)
            selected.append((directory, variant))
    require(selected, "未找到指定的案例或变体")
    return selected


def write_reports(args, arms, rows, diagnostics=None):
    lines = [f"# EvoSpec L1 · {args.host}", "",
             "| 案例 / 变体 | " + " | ".join(arms) + " |",
             "| --- |" + " --- |" * len(arms)]
    for offset in range(0, len(rows), len(arms)):
        group = rows[offset:offset + len(arms)]
        cells = [group[0]["case"] + " / " + group[0]["variant"]]
        for row in group:
            cells.append(" ".join([row["status"], *row["failed_rule_ids"], *row["warnings"]]))
        lines.append("| " + " | ".join(s.replace("|", r"\|").replace("\n", " ") for s in cells) + " |")
    report = {"schema": 1, "host": args.host, "dry_run": args.dry_run, "results": rows}
    args.out.mkdir(parents=True, exist_ok=True)
    (args.out / "report.json").write_text(json.dumps(report, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    (args.out / "report.md").write_text("\n".join(lines) + "\n", encoding="utf-8")
    if args.save_redacted and diagnostics is not None:
        (args.out / "redacted_responses.json").write_text(
            json.dumps({"schema": 1, "host": args.host, "items": diagnostics}, ensure_ascii=False, indent=2) + "\n",
            encoding="utf-8",
        )


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--cases-dir", type=Path, default=Path(__file__).resolve().parent / "cases")
    parser.add_argument("--arm", action="append", default=[], metavar="NAME=/PATH/TO/EVOSPEC")
    parser.add_argument("--host", choices=("codex", "cursor"), default="codex")
    parser.add_argument("--case", default="all")
    parser.add_argument("--variant", default="all")
    parser.add_argument("--out", required=True, type=Path)
    parser.add_argument("--timeout", type=int, default=150)
    parser.add_argument("--dry-run", action="store_true")
    parser.add_argument("--save-redacted", action="store_true",
                        help="写入脱敏后的 redacted_responses.json 供排查正则误杀（默认关闭）")
    args = parser.parse_args()
    arms = {}
    for spec in args.arm:
        name, _, binary = spec.partition("=")
        if not re.fullmatch(r"[\w.-]+", name) or name in arms or not Path(binary).is_absolute() \
                or not Path(binary).is_file() or not os.access(binary, os.X_OK):
            parser.error("--arm 需要唯一名称和绝对可执行路径")
        arms[name] = binary
    if not arms and args.dry_run:
        arms["fixture"] = None
    if not arms or args.timeout <= 0:
        parser.error("需要 --arm 和正数超时时间")
    try:
        selected = selections(args)
    except (ValueError, OSError) as error:
        parser.error(str(error))
    rows, diagnostics = [], []
    for directory, variant in selected:
        for name, binary in arms.items():
            diag = None
            try:
                row, diag = run_variant(directory, variant, binary, args)
            except (OSError, ValueError, RuntimeError, subprocess.TimeoutExpired) as error:
                row = dict(status="incomplete", passed=False, failed_rule_ids=[],
                           warnings=[type(error).__name__])
            rows.append(dict(case=directory.name, variant=variant["id"], arm=name, **row))
            if diag is not None:
                diagnostics.append(dict(case=directory.name, variant=variant["id"], arm=name, **diag))
    write_reports(args, arms, rows, diagnostics if args.save_redacted else None)
    if any(row["status"] == "incomplete" for row in rows):
        return 2
    return int(any(row["passed"] is False for row in rows))


if __name__ == "__main__":
    raise SystemExit(main())
