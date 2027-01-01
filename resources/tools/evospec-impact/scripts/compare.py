"""在受信的隔离环境里复跑同一段本地操作。用法见 references/compare.md。"""
import argparse
import contextlib
import hashlib
import json
import os
from pathlib import Path
import runpy
import stat
import shutil
import subprocess
import sys
import tempfile

STEPS = ("start", "action", "next")


def encode(value):
    return json.dumps(value, ensure_ascii=False, sort_keys=True, allow_nan=False)


def snapshot():
    result = {}
    for p in Path(".").rglob("*"):
        info = p.lstat()
        if p.is_symlink():
            data = os.readlink(p)
        elif p.is_dir():
            data = "dir"
        elif p.is_file():
            data = [info.st_nlink, hashlib.sha256(p.read_bytes()).hexdigest()]
        else:
            raise ValueError(f"不支持的文件类型 {p}")
        result[str(p)] = [stat.S_IMODE(info.st_mode), data]
    return result


def leg(probe, root, side):
    steps = {}

    def mark(name, value):
        if len(steps) == 3 or name != STEPS[len(steps)]:
            raise ValueError("按 start、action、next 的顺序各记录一次")
        steps[name] = {"value": json.loads(encode(value)), "files": snapshot()}

    with contextlib.redirect_stdout(sys.stderr):
        runpy.run_path(probe)["run"](Path(root), side == "change", mark)
    if len(steps) != 3:
        raise ValueError("缺少检查点")
    print(encode(steps))


def fresh(probe, source, side):
    with tempfile.TemporaryDirectory() as temp:
        base = Path(temp).resolve()
        if source in base.parents:
            raise ValueError("临时目录应在材料目录之外")
        inputs = base / "input"
        shutil.copytree(source, inputs, symlinks=True, ignore=shutil.ignore_patterns(".git"))
        if any(p.is_symlink() for p in inputs.rglob("*")):
            raise ValueError("请提供不含链接的普通材料副本")
        work = base / "work"
        work.mkdir()
        (base / "home").mkdir()
        env = dict(PATH=os.environ["PATH"], HOME=str(base / "home"),
                   TMPDIR=str(base), LANG="en_US.UTF-8", PYTHONUTF8="1")
        cmd = [sys.executable, "-I", "-B", str(Path(__file__).resolve()),
               "--leg", str(probe), str(inputs), side]
        result = subprocess.run(cmd, cwd=work, env=env, capture_output=True,
                                text=True, encoding="utf-8", stdin=subprocess.DEVNULL, timeout=90)
        if result.returncode:
            raise ValueError(f"{side} 未完成\n{result.stderr[-1200:]}")
        return json.loads(result.stdout)


def diff(a, b):
    paths = sorted(p for p in a.keys() | b.keys() if a.get(p) != b.get(p))
    return {"count": len(paths), "paths": paths[:12]}


def compare(probe, source):
    a, b, b2, a2 = [fresh(probe, source, s) for s in ("base", "change", "change", "base")]
    unstable = []
    rows = {}
    for key in STEPS:
        for side, x, y in (("base", a, a2), ("change", b, b2)):
            if encode(x[key]) != encode(y[key]):
                unstable.append(dict(side=side, step=key, first=x[key]["value"],
                                     repeat=y[key]["value"], files=diff(x[key]["files"], y[key]["files"])))
        rows[key] = {"base": a[key]["value"], "change": b[key]["value"],
                     "files": diff(a[key]["files"], b[key]["files"])}
    same = encode(a["start"]) == encode(b["start"])
    state = "unstable" if unstable else "different-start" if not same else "comparable"
    return dict(status=state, steps=rows, unstable=unstable, runs=4)


if __name__ == "__main__":
    for _stream in (sys.stdout, sys.stderr):
        if hasattr(_stream, "reconfigure"):
            _stream.reconfigure(encoding="utf-8")
    if len(sys.argv) == 5 and sys.argv[1] == "--leg":
        leg(*sys.argv[2:])
    else:
        cli = argparse.ArgumentParser(description="隔离复跑两次，比较起点、当次与下次观测和文件差异")
        cli.add_argument("probe", type=Path, help="已审阅的本地 Python 验证程序")
        cli.add_argument("--source", type=Path, default=Path.cwd(), help="只读材料目录")
        args = cli.parse_args()
        try:
            report = compare(args.probe.resolve(strict=True), args.source.resolve(strict=True))
        except (ValueError, OSError, subprocess.TimeoutExpired) as exc:
            print(encode({"status": "error", "detail": str(exc)}))
            sys.exit(2)
        print(encode(report))
        sys.exit(0 if report["status"] == "comparable" else 1)
