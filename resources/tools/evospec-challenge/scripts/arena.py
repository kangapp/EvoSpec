"""为两个独立会话分发相同材料，记录首次观察，并从干净副本复验已审阅的程序。"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile


def encode(x):
    return json.dumps(x, sort_keys=True, ensure_ascii=False, allow_nan=False)


def unique(pairs):
    obj = dict(pairs)
    if len(obj) != len(pairs):
        raise ValueError("结果含重复字段")
    return obj


def regular(path):
    if path.is_symlink() or not path.is_file():
        raise ValueError(f"需要普通文件 {path.name}")
    return path.read_bytes()


def digest(root):
    if root.is_symlink() or not root.is_dir():
        raise ValueError("只支持普通目录")
    h = hashlib.sha256()
    for p in sorted(root.rglob("*")):
        if p.is_symlink() or p.name == ".git":
            raise ValueError("请准备不含符号链接或 Git 元数据的材料副本")
        value = None if p.is_dir() else hashlib.sha256(regular(p)).hexdigest()
        h.update(encode([str(p.relative_to(root)), p.stat().st_mode, value]).encode())
    return h.hexdigest()


def prepare(source, job, task):
    if job == source or source in job.parents:
        raise ValueError("实验目录应在材料目录之外")
    stamp = digest(source)
    brief = regular(task)
    job.mkdir(mode=0o700)
    shutil.copytree(source, job / "seed")
    for name in ("A", "B"):
        seat = job / name
        seat.mkdir()
        (seat / "task.txt").write_bytes(brief)
        shutil.copytree(job / "seed", seat / "source")
        if digest(seat / "source") != stamp:
            raise ValueError("分发时源材料发生变化")
    (job / "stamp").write_text(stamp)
    return {"source": stamp, "task": hashlib.sha256(brief).hexdigest(), "seats": ["A", "B"]}


def observe(source, code):
    with tempfile.TemporaryDirectory() as tmp:
        base = Path(tmp).resolve()
        (base / "home").mkdir()
        shutil.copytree(source, base / "data")
        (base / "probe.py").write_bytes(code)
        env = dict(PATH=os.environ["PATH"], HOME=str(base / "home"),
                   TMPDIR=str(base), LANG="en_US.UTF-8", PYTHONUTF8="1")
        proc = subprocess.run([sys.executable, "-I", "-B", str(base / "probe.py")],
                              cwd=base / "data", env=env, stdin=subprocess.DEVNULL,
                              text=True, encoding="utf-8", capture_output=True, timeout=90)
        if proc.returncode:
            raise ValueError(f"验证程序退出 {proc.returncode}\n{proc.stderr[-1200:]}")
        record = json.loads(proc.stdout, object_pairs_hook=unique)
    if not isinstance(record, dict) or set(record) != {"control", "cases"}:
        raise ValueError("结果应仅含 control 和 cases")
    cases = record["cases"]
    if not isinstance(cases, dict) or not cases:
        raise ValueError("没有验证样本")
    for pair in [record["control"], *cases.values()]:
        if not isinstance(pair, list) or len(pair) != 2:
            raise ValueError("每项应为 [预期值, 观测值]")
    encode(record)
    return record


def record(seat):
    code = regular(seat / "probe.py")
    tree = seat / "source"
    report = dict(source=digest(tree), probe=hashlib.sha256(code).hexdigest(),
                  observed=observe(tree, code))
    with tempfile.NamedTemporaryFile(dir=seat, delete=False, mode="wb") as out:
        out.write(encode(report).encode())
    os.replace(out.name, seat / "observed.json")
    return report


def matches(pair):
    return encode(pair[0]) == encode(pair[1])


def verify(job, name, stamp):
    seat = job / name
    if seat.is_symlink():
        raise ValueError("评审目录不能是链接")
    code = regular(seat / "probe.py")
    old = json.loads(regular(seat / "observed.json"), object_pairs_hook=unique)
    if not isinstance(old, dict) or old.get("source") != stamp or old.get("probe") != hashlib.sha256(code).hexdigest():
        raise ValueError("首次运行后程序或材料不一致")
    results = [observe(job / "seed", code) for _ in range(2)]
    if any(encode(x) != encode(old.get("observed")) for x in results):
        return {"status": "unstable", "original": old.get("observed"), "repeats": results}
    observed = results[0]
    if not matches(observed["control"]):
        return {"status": "bad-control", "observed": observed}
    mismatches = [k for k, v in observed["cases"].items() if not matches(v)]
    return {"status": "reproduced", "observed": observed, "mismatches": mismatches,
            "repeats": 2, "probe": old["probe"]}


def replay(job, selected):
    stamp = digest(job / "seed")
    if stamp != regular(job / "stamp").decode():
        raise ValueError("原始材料已变")
    results = {}
    for name in ("A", "B"):
        if name not in selected:
            results[name] = {"status": "skipped"}
            continue
        try:
            results[name] = verify(job, name, stamp)
        except (OSError, ValueError, subprocess.TimeoutExpired) as exc:
            results[name] = {"status": "error", "detail": str(exc)}
    return results


if __name__ == "__main__":
    for _stream in (sys.stdout, sys.stderr):
        if hasattr(_stream, "reconfigure"):
            _stream.reconfigure(encoding="utf-8")
    parser = argparse.ArgumentParser(description="独立反证与复验。仅在已有隔离环境运行审阅过的程序。")
    sub = parser.add_subparsers(dest="action", required=True)
    init = sub.add_parser("prepare")
    for key in ("source", "job", "task"):
        init.add_argument(key, type=Path)
    sub.add_parser("record").add_argument("seat", type=Path)
    check = sub.add_parser("replay")
    check.add_argument("job", type=Path)
    check.add_argument("reviewed", nargs="+", choices=["A", "B"])
    args = parser.parse_args()
    try:
        if args.action == "prepare":
            result = prepare(args.source.resolve(), args.job.resolve(), args.task)
        elif args.action == "record":
            result = record(args.seat)
        else:
            result = replay(args.job, args.reviewed)
        print(encode(result))
        if args.action == "replay" and any(v["status"] != "reproduced" for v in result.values()):
            sys.exit(1)
    except (OSError, ValueError, subprocess.TimeoutExpired) as exc:
        print(encode({"status": "error", "detail": str(exc)}))
        sys.exit(2)
