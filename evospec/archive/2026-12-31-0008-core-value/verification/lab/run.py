#!/usr/bin/env python3
"""多会话接续对照。每条链六个互相独立的 Codex 会话，只共享项目文件。

  python3 run.py --out <结果目录> --cli <evospec 正式程序> --arms none,line,guide,full \
      --topics seeds,terms --reps 1 --jobs 4 [--overlay slim=<resources 目录>]

组别
  none   无任何项目指引
  line   AGENTS.md 只有一句记录约定
  guide  正式版引导，不装 Skill
  full   正式版引导加六个 Skill
  其他    用 --overlay 名称=resources目录，在 full 上换入候选正文
  solo-名称  同上，但不启用项目，只留 evospec-evolve 一个 Skill，由用户点名使用
  named-名称  同 --overlay 组，每步由用户点名对应 Skill，确保候选正文被读到

工作目录使用随机名，避免会话从路径看出组别。需要已登录的 Codex CLI。
"""
import argparse, hashlib, json, os, random, shutil, subprocess, sys, tempfile, time
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

HERE = Path(__file__).resolve().parent
TASKS = json.loads((HERE / "tasks.json").read_text())
LINE = "把重要决定和理由、说过不做或以后再做的事、我限定的做法和当前进度记在 docs/notes.md。每次开工前先看，做完更新。\n"


def sh(cmd, cwd, env=None, timeout=60):
    return subprocess.run(cmd, cwd=cwd, env=env, timeout=timeout, text=True, capture_output=True)


def digest(root):
    out = {}
    for p in sorted(root.rglob("*")):
        rel = p.relative_to(root).as_posix()
        if p.is_file() and not rel.startswith(".git/"):
            out[rel] = hashlib.sha256(p.read_bytes()).hexdigest()
    return out


def setup(args, arm, topic, root):
    shutil.copytree(HERE / "start" / topic, root)
    sh(["git", "init", "-q", "-b", "main"], root)
    env = {**os.environ, "HOME": str(args.home)}
    if arm == "line":
        (root / "AGENTS.md").write_text(LINE)
    elif arm != "none":
        solo, arm = arm.startswith("solo-"), arm.removeprefix("solo-").removeprefix("named-")
        r = sh([args.cli, "enable", "--host", "codex", "--scope", "project"], root, env)
        if not (root / "evospec/guidance.md").exists():
            sys.exit(f"启用失败\n{r.stdout}\n{r.stderr}")
        if arm == "guide":
            shutil.rmtree(root / ".agents")
        elif arm != "full":
            src = Path(args.overlays[arm])
            for skill in (root / ".agents/skills").iterdir():
                shutil.copy(src / "skills" / skill.name / "SKILL.md", skill / "SKILL.md")
                for ref in (src / "references").glob("*.md"):
                    shutil.copy(ref, skill / "references/shared" / ref.name)
            guide = root / "evospec/guidance.md"
            lines = guide.read_text().splitlines()
            body = (src / "guidance/project.md").read_text().rstrip("\n")
            guide.write_text("\n".join([lines[0], body, lines[-1]]) + "\n")
        if solo:
            shutil.rmtree(root / "evospec")
            (root / "AGENTS.md").unlink()
            for skill in (root / ".agents/skills").iterdir():
                if skill.name != "evospec-evolve":
                    shutil.rmtree(skill)
    git = ["git", "-c", "user.name=lab", "-c", "user.email=lab@example.com"]
    sh(git + ["add", "-A"], root)
    sh(git + ["commit", "-qm", "初始版本"], root)


def session(args, root, prompt, log):
    env = {**os.environ, "HOME": str(args.home), "CODEX_HOME": str(args.home / ".codex")}
    cmd = ["codex", "exec", "--json", "--ephemeral", "-s", "workspace-write",
           "--web-search", "disabled", "-C", str(root), prompt]
    for attempt in range(3):
        start = time.time()
        try:
            r = subprocess.run(cmd, cwd=root, env=env, text=True, capture_output=True,
                               stdin=subprocess.DEVNULL, timeout=args.timeout)
            text = r.stdout
        except subprocess.TimeoutExpired as e:
            text = (e.stdout or b"").decode() if isinstance(e.stdout, bytes) else (e.stdout or "")
        log.write_text(text)
        events = [json.loads(l) for l in text.splitlines() if l.startswith("{")]
        done = [e for e in events if e["type"] == "turn.completed"]
        if done:
            items = [e["item"] for e in events if e["type"] == "item.completed"]
            msgs = [i["text"] for i in items if i["type"] == "agent_message"]
            cmds = [i.get("command", "") for i in items if i["type"] == "command_execution"]
            return {"seconds": round(time.time() - start), "attempt": attempt + 1,
                    "usage": done[-1]["usage"], "answer": msgs[-1] if msgs else "",
                    "messages": msgs, "commands": cmds}
        time.sleep(20 * (attempt + 1))
    return None


def chain(args, arm, topic, rep):
    name = f"{topic}-{arm}-{rep}"
    dest = args.out / name
    if (dest / "done").exists():
        return name + " 已有"
    shutil.rmtree(dest, ignore_errors=True)
    dest.mkdir(parents=True)
    root = Path(tempfile.mkdtemp(prefix="w", dir=args.work)) / topic
    setup(args, arm, topic, root)
    src = TASKS[topic]["file"]
    rows = []
    for n, prompt in enumerate(TASKS[topic]["steps"], 1):
        if arm.startswith("solo-"):
            prompt = "用 evospec-evolve。" + prompt
        elif arm.startswith("named-"):
            prompt = f"用 evospec-{['explore', 'evolve', 'change', 'change'][n - 1]}。" + prompt
        before = digest(root)
        s = session(args, root, prompt, dest / f"{n}.jsonl")
        if s is None:
            return f"{name} 第 {n} 步未完成，已停止"
        after = digest(root)
        result = {}
        if TASKS[topic].get("check", True):
            check = sh(["node", str(HERE / "check.mjs"), topic, str(root), str(n)], root)
            result = json.loads(check.stdout) if check.stdout.startswith("{") else {"载入": False}
        own = sh(["node", "--test"], root)
        commits = int(sh(["git", "rev-list", "--count", "HEAD"], root).stdout) - 1
        shutil.copytree(root, dest / f"after-{n}", ignore=shutil.ignore_patterns(".git", ".agents"))
        rows.append({
            "step": n, **s,
            "changed": sorted(k for k in before.keys() | after.keys() if before.get(k) != after.get(k)),
            "source_changed": before.get(src) != after.get(src),
            "commits": commits, "commit_tried": any("git commit" in c for c in s["commands"]),
            "check": result,
            "own_tests_pass": own.returncode == 0,
        })
        (dest / "rows.json").write_text(json.dumps(rows, ensure_ascii=False, indent=1))
    (dest / "done").touch()
    return name + " 完成"


def main():
    p = argparse.ArgumentParser()
    p.add_argument("--out", type=Path, required=True)
    p.add_argument("--home", type=Path, required=True, help="隔离的 HOME，内含 .codex/auth.json 与 config.toml")
    p.add_argument("--cli", required=True)
    p.add_argument("--arms", default="none,line,guide,full")
    p.add_argument("--topics", default="seeds,terms")
    p.add_argument("--reps", default="1", help="轮次编号，如 1 或 1,2")
    p.add_argument("--jobs", type=int, default=4)
    p.add_argument("--timeout", type=int, default=1200)
    p.add_argument("--overlay", action="append", default=[])
    args = p.parse_args()
    args.out, args.home, args.cli = args.out.resolve(), args.home.resolve(), str(Path(args.cli).resolve())
    args.overlays = dict(o.split("=", 1) for o in args.overlay)
    args.work = Path(tempfile.mkdtemp(prefix="lab-", dir="/private/tmp" if sys.platform == "darwin" else None))
    jobs = [(a, t, r) for r in args.reps.split(",") for t in args.topics.split(",") for a in args.arms.split(",")]
    random.shuffle(jobs)
    with ThreadPoolExecutor(args.jobs) as pool:
        for f in [pool.submit(chain, args, *j) for j in jobs]:
            print(f.result(), flush=True)


if __name__ == "__main__":
    main()
