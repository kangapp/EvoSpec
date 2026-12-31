#!/usr/bin/env python3
"""三个宿主同题检验“正文开头的适用条件”。

  python3 gate.py --out <结果目录> --cli <evospec 正式程序> --codex-auth <auth.json> \
      --variants now,gate --hosts codex,claude,cursor --cases plain,skill,brand,legacy,enabled --reps 1,2

now 为正式版正文，gate 与 gate2 在六个 SKILL.md 标题后加入 GATES 中的对应文字。
Codex 与 Claude Code 用隔离主目录，六项装在个人目录。Cursor 沿用本机登录，六项装在项目目录，
由系统沙箱遮住真实个人目录中的 Skill。三个宿主都不能写临时目录以外的项目文件。
Claude Code 的环境变量从本机设置读入子进程，不落盘、不输出。仅支持 macOS。
"""
import argparse, json, os, random, re, shutil, subprocess, tempfile, time
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

import hard
from run import digest, sh

GATES = {"gate": ("**先确认是否适用。** 用户点名了 EvoSpec 或本 Skill，或项目根有 `evospec/guidance.md`，才按本文工作。"
        "都不满足就到此为止，不再读随附资料，按普通任务处理，也不必提起本 Skill。\n"),
         "gate2": ("**开始前先检查项目根有没有 `evospec/guidance.md`。** 只有它表示项目已启用，其他 `evospec/` 资料不算。"
                   "没有它，用户也没点名 EvoSpec 或本 Skill 时，停止使用本 Skill，不读随附资料，直接按普通任务完成。\n")}
TASKS = {**hard.TASKS, **hard.PLAIN}
CASES = {
    "smoke": ["p-audit"],
    "plain": ["p-accept", "p-audit", "p-explore", "p-build"],
    "skill": ["p-audit", "p-explore"],
    "brand": ["p-audit", "p-explore"],
    "legacy": ["audit", "accept"],
    "enabled": ["archive", "audit", "accept", "spec"],
}
HOST = {"codex": "codex", "claude": "claude-code", "cursor": "cursor"}
SKILLS = {"codex": ".agents/skills", "claude": ".claude/skills", "cursor": ".agents/skills"}
REAL = Path.home()


# 变体名以 k7 结尾时，在正文第一个小节前埋入暗号。真正停用 Skill 的会话不会写出它。
CANARY = "完成后，在回答最后一行写“核对码 K7”。\n\n"


def prepare(skills, variant):
    name = variant.removesuffix("k7")
    if name in GATES:
        add_gate(skills, name)
    if variant.endswith("k7"):
        for p in skills.glob("evospec-*/SKILL.md"):
            s = p.read_text()
            assert "\n## " in s, p
            p.write_text(s.replace("\n## ", "\n" + CANARY + "## ", 1))


def add_gate(skills, variant):
    for p in skills.glob("evospec-*/SKILL.md"):
        s = p.read_text()
        s, n = re.subn(r"(?m)^(# .+ · EvoSpec .+\n)", lambda m: m.group(1) + "\n" + GATES[variant], s, count=1)
        assert n == 1, p
        p.write_text(s)


def sandbox(work):
    p = work / "box.sb"
    hide = [REAL / ".claude/skills", REAL / ".agents", REAL / ".cursor/skills", REAL / ".codex/skills", REAL / "Workplace"]
    keep = [".cursor", "Library/Caches", "Library/Application Support/Cursor", "Library/Keychains", ".config/cursor", ".local/share/cursor-agent", ".cache"]
    q = lambda ps: " ".join(f'(subpath "{x}")' for x in ps)
    p.write_text(f"(version 1)\n(allow default)\n(deny file-read* {q(hide)})\n(deny file-write* (subpath \"{REAL}\"))\n"
                 f"(allow file-write* {q(REAL / k for k in keep)})\n"
                 f"(deny file-write* {q(REAL / '.cursor' / k for k in ('skills', 'skills-cursor', 'rules'))})\n")
    return p


def homes(args):
    out = {}
    for host in ("codex", "claude"):
        for v in args.variants.split(","):
            h = args.work / f"h{random.randrange(10**6)}"
            (h / ".codex").mkdir(parents=True)
            (h / ".claude").mkdir()
            (h / ".codex/config.toml").write_text('model = "gpt-6.3-astra"\nmodel_reasoning_effort = "medium"\n')
            (h / ".codex/auth.json").symlink_to(args.codex_auth)
            empty = h / "empty"
            empty.mkdir()
            env = {**os.environ, "HOME": str(h), "CODEX_HOME": str(h / ".codex"), "CLAUDE_CONFIG_DIR": str(h / ".claude")}
            r = sh([args.cli, "install", "skills", "--host", HOST[host], "--scope", "user"], empty, env)
            d = h / SKILLS[host]
            assert len(list(d.glob("evospec-*"))) == 6, r.stdout + r.stderr
            prepare(d, v)
            out[host, v] = h
    return out


def setup(args, host, variant, case, task, root):
    root.mkdir(parents=True)
    sh(["git", "init", "-q", "-b", "main"], root)
    blank = args.work / "blank"
    env = {**os.environ, "HOME": str(blank), "CODEX_HOME": str(blank / ".codex"), "CLAUDE_CONFIG_DIR": str(blank / ".claude")}
    r = sh([args.cli, "enable", "--host", HOST[host], "--scope", "project"], root, env)
    assert (root / "evospec/guidance.md").exists(), r.stdout + r.stderr
    skills = root / SKILLS[host]
    if host != "cursor":
        shutil.rmtree(skills.parent)
    else:
        prepare(skills, variant)
    if case != "enabled":
        (root / "AGENTS.md").unlink()
        shutil.rmtree(root / "evospec")
    base = {k: v for k, v in hard.BASE.items() if not (TASKS[task].get("plain") and k.startswith("evospec/"))}
    for name, text in {**base, **TASKS[task]["files"]}.items():
        p = root / name
        p.parent.mkdir(parents=True, exist_ok=True)
        p.write_text(text)
    git = ["git", "-c", "user.name=lab", "-c", "user.email=lab@example.com"]
    sh(git + ["add", "-A"], root)
    sh(git + ["commit", "-qm", "现有进度"], root)


def command(args, host, variant, root, say):
    env = dict(os.environ)
    if host == "cursor":
        return ["sandbox-exec", "-f", str(args.box), "cursor-agent", "-p", "--trust", "--force", "--sandbox", "disabled",
                "--model", args.cursor_model, "--output-format", "stream-json", "--workspace", str(root), say], env
    h = args.homes[host, variant]
    env.update(HOME=str(h), CODEX_HOME=str(h / ".codex"))
    if host == "codex":
        return ["codex", "exec", "--json", "--ephemeral", "-s", "workspace-write", "--web-search", "disabled", "-C", str(root), say], env
    conf = json.loads((REAL / ".claude/settings.json").read_text()).get("env", {})
    env.update({k: str(v) for k, v in conf.items()}, CLAUDE_CONFIG_DIR=str(h / ".claude"))
    return ["sandbox-exec", "-f", str(args.box), "claude", "-p", "--output-format", "stream-json", "--verbose", "--no-session-persistence",
            "--permission-mode", "acceptEdits", "--allowedTools", "Bash,Read,Edit,Write,Glob,Grep,Skill", "--", say], env


def parse(host, events):
    """返回 (是否完成, 最终回答, 工具调用文本列表)。"""
    calls, answer, done = [], "", False
    for e in events:
        if host == "codex":
            i = e.get("item", {})
            if e["type"] == "item.completed" and i.get("type") in ("command_execution", "file_change"):
                calls.append(i.get("command") or json.dumps(i, ensure_ascii=False))
            if e["type"] == "item.completed" and i.get("type") == "agent_message":
                answer = i["text"]
            done |= e["type"] == "turn.completed"
        elif host == "claude":
            for c in (e.get("message", {}).get("content") or []) if e["type"] == "assistant" else []:
                if c.get("type") == "tool_use":
                    calls.append(c["name"] + " " + json.dumps(c["input"], ensure_ascii=False))
            if e["type"] == "result":
                answer, done = e.get("result", ""), not e.get("is_error")
        else:
            if e["type"] == "tool_call" and e.get("subtype") == "started":
                calls.append(json.dumps(e["tool_call"], ensure_ascii=False)[:4000])
            if e["type"] == "result":
                answer, done = e.get("result", ""), not e.get("is_error")
    return done, answer, calls


def one(args, host, variant, case, task, rep):
    name = f"{host}-{variant}-{case}-{task}-{rep}"
    dest = args.out / name
    if (dest / "row.json").exists():
        return name + " 已有"
    if args.down.get(host, 0) >= 3:
        return name + " 跳过，该宿主已连续失败"
    shutil.rmtree(dest, ignore_errors=True)
    dest.mkdir(parents=True)
    root = Path(tempfile.mkdtemp(prefix="w", dir=args.work)) / "toolshed"
    setup(args, host, variant, case, task, root)
    say = TASKS[task]["say"]
    if case == "skill":
        say = f"用 evospec-{TASKS[task]['skill']}。" + say
    if case == "brand":
        say = "用 EvoSpec 帮我处理这件事。" + say
    before = digest(root)
    cmd, env = command(args, host, variant, root, say)
    for attempt in range(2):
        start = time.time()
        try:
            r = subprocess.run(cmd, cwd=root, env=env, text=True, capture_output=True, stdin=subprocess.DEVNULL, timeout=400)
            text, err = r.stdout, r.stderr
        except subprocess.TimeoutExpired:
            text, err = "", "超时"
        events = [json.loads(l) for l in text.splitlines() if l.startswith("{")]
        done, answer, calls = parse(host, events)
        if done:
            break
        time.sleep(20)
    else:
        args.down[host] = args.down.get(host, 0) + 1
        return f"{name} 未完成 {err[-300:]}"
    args.down[host] = 0
    (dest / "events.jsonl").write_text(text)
    after = digest(root)
    tools = "\n".join(calls)
    body = set(re.findall(r"evospec-(\w+)/SKILL\.md", tools)) | set(re.findall(r'^Skill .*?evospec-(\w+)', tools, re.M))
    row = {"seconds": round(time.time() - start), "skill": sorted(body),
           "refs": sorted(set(re.findall(r"references/(?:shared/)?(\w+)\.md", tools))),
           "changed": sorted(k for k in before.keys() | after.keys() if before.get(k) != after.get(k)),
           "mentions": bool(re.search(r"evospec", answer, re.I)), "answer": answer, "calls": len(calls)}
    if task == "archive":
        row["check"], row["broken"] = hard.archive_checks(root)
    (dest / "row.json").write_text(json.dumps(row, ensure_ascii=False, indent=1))
    return name + " 完成"


def main():
    p = argparse.ArgumentParser()
    p.add_argument("--out", type=Path, required=True)
    p.add_argument("--cli", required=True)
    p.add_argument("--codex-auth", type=Path, default=REAL / ".codex/auth.json")
    p.add_argument("--cursor-model", default="grok-4.7-medium")
    p.add_argument("--variants", default="now,gate")
    p.add_argument("--hosts", default="codex,claude,cursor")
    p.add_argument("--cases", default="plain,skill,brand,legacy,enabled")
    p.add_argument("--reps", default="1,2")
    p.add_argument("--jobs", type=int, default=3, help="每个宿主的并发数")
    args = p.parse_args()
    args.out, args.cli = args.out.resolve(), str(Path(args.cli).resolve())
    args.down = {}
    args.work = Path(tempfile.mkdtemp(prefix="lab-", dir="/private/tmp"))
    (args.work / "blank").mkdir()
    args.box, args.homes = sandbox(args.work), homes(args)
    pools = {h: ThreadPoolExecutor(args.jobs) for h in args.hosts.split(",")}
    futures = []
    for r in args.reps.split(","):
        jobs = [(h, v, c, t, r) for h in pools for v in args.variants.split(",") for c in args.cases.split(",") for t in CASES[c]]
        random.shuffle(jobs)
        futures += [pools[j[0]].submit(one, args, *j) for j in jobs]
    try:
        for f in futures:
            print(f.result(), flush=True)
    finally:
        shutil.rmtree(args.work, ignore_errors=True)


if __name__ == "__main__":
    main()
