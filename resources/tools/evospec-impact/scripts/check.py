"""按 EvoSpec 验收标准或独立 JSON 核对实测结果。只读数据，不运行探针。"""

import argparse
import json
import re
import sys
from pathlib import Path


def unique(pairs):
    obj = {}
    for key, value in pairs:
        if key in obj:
            raise ValueError(f"重复字段 {key}")
        obj[key] = value
    return obj


def encode(value):
    return json.dumps(value, ensure_ascii=False, sort_keys=True, allow_nan=False)


def load(path):
    data = json.loads(path.read_text(encoding="utf-8"), object_pairs_hook=unique)
    encode(data)
    if not isinstance(data, dict):
        raise ValueError("顶层需要操作路径对象")
    for name, fields in data.items():
        if not name.strip() or not isinstance(fields, dict) or any(not k.strip() for k in fields):
            raise ValueError(f"路径或字段格式错误 {name!r}")
    return data


def check(expected, observed, required):
    if not expected:
        raise ValueError("没有行为预期")
    failures, gaps = [], []
    for name in sorted(set(expected) | set(observed) | set(required)):
        if not expected.get(name):
            gaps.append(dict(path=name, reason="缺少预期"))
        elif name not in observed:
            gaps.append(dict(path=name, reason="未观察该路径"))
        else:
            actual = observed[name]
            for field, want in expected[name].items():
                if field not in actual:
                    gaps.append(dict(path=name, field=field, reason="缺少观测字段"))
                elif encode(actual[field]) != encode(want):
                    failures.append(dict(path=name, field=field, expected=want, actual=actual[field]))
    return summary(failures, gaps)


def summary(failures, gaps):
    status = "incomplete" if gaps else "failed" if failures else "passed"
    return dict(status=status, failures=failures, gaps=gaps)


def criteria(path):
    """只认项目验收表及跨模块旅程，不从普通案例或代码块推断预期。"""
    result = {}
    table = False
    section = fence = None
    for line, raw in enumerate(path.read_text(encoding="utf-8-sig").splitlines(), 1):
        text = raw.strip()
        if fence:
            if text.startswith(fence) and not text.strip(fence[0]):
                fence = None
            continue
        marker = re.match(r"```+|~~~+", text)
        if marker:
            fence = marker[0]
            table = False
            continue
        if text.startswith("#"):
            heading = re.match(r"###\s+(\S+)\s+·\s+", text)
            section = heading[1] if heading else None
        if text.startswith("|") and text.endswith("|"):
            cells = [v.strip().replace(r"\|", "|") for v in re.split(r"(?<!\\)\|", text[1:-1])]
            if cells[0] == "标识":
                table = len(cells) == 4 and cells[-1] == "可观察的预期结果"
                continue
            if not table or len(cells) != 4 or re.fullmatch(r":?-+:?", cells[0]):
                continue
            name, value = cells[0], cells[-1]
        else:
            table = False
            if not section or not text.startswith("**预期**"):
                continue
            name, value = section, text[len("**预期**"):].strip()
        if name in result:
            raise ValueError(f"重复验收标识 {name}，第 {line} 行")
        result[name] = (line, value)
    return result


def acceptance(path, observed, required, previous):
    if not required:
        raise ValueError("请用 --require 标识/操作 独立指定本轮验收范围")
    standards = criteria(path)
    failures, gaps, sources = [], [], {}
    for name in sorted(set(required) | set(observed) | set(previous)):
        key, _, action = name.partition("/")
        if not action.strip() or key not in standards:
            gaps.append(dict(path=name, reason="未找到验收标识或缺少操作名"))
            continue
        line, text = standards[key]
        sources[key] = dict(file=path.name, line=line, expected=text)
        if not observed.get(name):
            gaps.append(dict(path=name, reason="未观察该路径"))
            continue
        for clause in sorted(previous.get(name, {}).keys() - observed[name].keys()):
            gaps.append(dict(path=name, field=clause, reason="上次覆盖的分句本次未验证"))
        clauses = [v.strip() for v in re.split("[，。；]", text)]
        for clause, sample in observed[name].items():
            if clause != text and clauses.count(clause) != 1:
                gaps.append(dict(path=name, field=clause, reason="预期分句已变或不唯一"))
            elif (not isinstance(sample, list) or len(sample) != 2 or
                  type(sample[0]) is not bool or sample[1] in (None, "", {}, [])):
                gaps.append(dict(path=name, field=clause, reason="需要明确判定和实测证据"))
            elif not sample[0]:
                failures.append(dict(path=name, expected=clause, actual=sample[1]))
    return dict(summary(failures, gaps), sources=sources)


if __name__ == "__main__":
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument("expected", type=Path)
    cli.add_argument("observed", type=Path)
    cli.add_argument("--require", action="append", default=[], help="本轮必测路径，可重复")
    cli.add_argument("--previous", type=Path, help="上次已核准的观测 JSON，仅复用验收分句覆盖范围")
    args = cli.parse_args()
    try:
        if args.expected.suffix == ".md":
            previous = load(args.previous) if args.previous else {}
            if args.previous and (not previous or not all(previous.values())):
                raise ValueError("上次观测缺少验收覆盖范围")
            report = acceptance(args.expected, load(args.observed), args.require, previous)
        else:
            if args.previous:
                raise ValueError("--previous 仅用于 Markdown 验收标准")
            report = check(load(args.expected), load(args.observed), args.require)
    except (OSError, ValueError) as exc:
        print(encode(dict(status="error", detail=str(exc))))
        sys.exit(2)
    print(encode(report))
    sys.exit(2 if report["gaps"] else int(bool(report["failures"])))
