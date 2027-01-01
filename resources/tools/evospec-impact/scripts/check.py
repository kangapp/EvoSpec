"""按 EvoSpec 验收标准或独立 JSON 核对实测结果。只读数据，不运行探针。"""

import argparse
import json
import re
import sys
from pathlib import Path
from xml.etree import ElementTree as ET


ID_RE = re.compile(r"^[A-Z][A-Z0-9]*(?:-[A-Z0-9]+)+$")
LIST_RE = re.compile(
    r"^[-*+]\s+\*\*([A-Z][A-Z0-9]*(?:-[A-Z0-9]+)+)\s+·\s+[^*]+\*\*(.*)$"
)
HEAD2_RE = re.compile(r"^##\s+([A-Z][A-Z0-9]*(?:-[A-Z0-9]+)+)\s+·\s+")
HEAD3_RE = re.compile(r"^###\s+(\S+)\s+·\s+")
JUNIT_LIMIT = 10 * 1024 * 1024
JUNIT_DEPTH = 64
STATUS_RANK = {"pass": 0, "skip": 1, "fail": 2, "error": 3}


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


def raw_clauses(text):
    return [v.strip() for v in re.split("[，。；]", text)]


def split_clauses(text):
    clauses = [v for v in raw_clauses(text) if v]
    if not clauses or len(clauses) != len(set(clauses)):
        return [text]
    return clauses


def usable_expected(value):
    text = value.strip()
    return bool(text) and any(raw_clauses(text))


def strip_list_note(rest):
    rest = rest.lstrip()
    if rest.startswith("（"):
        end = rest.find("）")
        if end < 0:
            return rest
        rest = rest[end + 1:].lstrip()
    elif rest.startswith("("):
        depth = 0
        for i, ch in enumerate(rest):
            if ch == "(":
                depth += 1
            elif ch == ")":
                depth -= 1
                if depth == 0:
                    rest = rest[i + 1:].lstrip()
                    break
        else:
            return rest
    if rest[:1] in ":：":
        rest = rest[1:].lstrip()
    return rest


def visible_lines(path):
    fence = comment = None
    for line, raw in enumerate(path.read_text(encoding="utf-8-sig").splitlines(), 1):
        if fence:
            text = raw.strip()
            if text.startswith(fence) and not text.strip(fence[0]):
                fence = None
            continue
        if comment:
            end = raw.find("-->")
            if end < 0:
                continue
            raw = raw[end + 3:]
            comment = None
        while True:
            start = raw.find("<!--")
            if start < 0:
                break
            end = raw.find("-->", start + 4)
            if end < 0:
                raw = raw[:start]
                comment = True
                break
            raw = raw[:start] + raw[end + 3:]
        text = raw.strip()
        if not text:
            continue
        marker = re.match(r"```+|~~~+", text)
        if marker:
            fence = marker[0]
            yield line, text, True
            continue
        yield line, text, False


def remember(result, name, line, value):
    if name in result:
        raise ValueError(f"重复验收标识 {name}，第 {line} 行")
    if not usable_expected(value):
        raise ValueError(f"验收预期为空 {name}，第 {line} 行")
    result[name] = (line, value.strip())


def criteria(path):
    """只认项目验收表及跨模块旅程，不从普通案例或代码块推断预期。"""
    result = {}
    table = False
    section = None
    for line, text, opened in visible_lines(path):
        if opened:
            table = False
            continue
        if text.startswith("#"):
            heading = HEAD3_RE.match(text) or HEAD2_RE.match(text)
            section = heading[1] if heading else None
        listed = LIST_RE.match(text)
        if listed and len(re.findall(r"\*\*[A-Z][A-Z0-9]*(?:-[A-Z0-9]+)+\s+·\s+", text)) == 1:
            remember(result, listed[1], line, strip_list_note(listed[2]))
            table = False
            continue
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
        remember(result, name, line, value)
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
        clauses = raw_clauses(text)
        for clause, sample in observed[name].items():
            if clause != text and clauses.count(clause) != 1:
                gaps.append(dict(path=name, field=clause, reason="预期分句已变或不唯一"))
            elif (not isinstance(sample, list) or len(sample) != 2 or
                  type(sample[0]) is not bool or sample[1] in (None, "", {}, [])):
                gaps.append(dict(path=name, field=clause, reason="需要明确判定和实测证据"))
            elif not sample[0]:
                failures.append(dict(path=name, expected=clause, actual=sample[1]))
    return dict(summary(failures, gaps), sources=sources)


def normalize(text):
    return re.sub(r"[^A-Za-z0-9]+", "_", text).strip("_")


def matches_id(name, cid):
    hay, needle = normalize(name), normalize(cid)
    if not needle:
        return False
    start = 0
    while True:
        i = hay.find(needle, start)
        if i < 0:
            return False
        j = i + len(needle)
        left = i == 0 or hay[i - 1] == "_"
        right = j == len(hay) or hay[j] == "_"
        if left and right:
            if i >= 2 and hay[i - 1] == "_":
                prev = hay[:i - 1].rsplit("_", 1)[-1]
                longer = f"{prev}-{cid}"
                if ID_RE.fullmatch(longer):
                    start = i + 1
                    continue
            return True
        start = i + 1


def keep_status(current, incoming):
    if current is None or STATUS_RANK[incoming] > STATUS_RANK[current]:
        return incoming
    return current


def load_go_json(path):
    raw = path.read_text(encoding="utf-8")
    if not raw.strip():
        raise ValueError("go test JSON 为空")
    found = {}
    for n, line in enumerate(raw.splitlines(), 1):
        if not line.strip():
            continue
        try:
            event = json.loads(line)
        except json.JSONDecodeError as exc:
            raise ValueError(f"go test JSON 第 {n} 行无法解析") from exc
        if not isinstance(event, dict):
            raise ValueError(f"go test JSON 第 {n} 行无法解析")
        action, test, package = event.get("Action"), event.get("Test"), event.get("Package")
        if action == "output" or not test:
            continue
        mapped = {"pass": "pass", "fail": "fail", "skip": "skip"}.get(action)
        if not mapped:
            continue
        key = (package or "", test)
        item = found.setdefault(key, dict(source="go-json", name=test, package=package or "",
                                          status=None, elapsed_s=0.0, match=f"{package or ''} {test}"))
        previous = item["status"]
        item["status"] = keep_status(previous, mapped)
        if item["status"] != previous:
            item["elapsed_s"] = event["Elapsed"] if "Elapsed" in event else 0.0
    records = []
    for item in found.values():
        if item["status"] is None:
            continue
        records.append(item)
    return records


def local(tag):
    return tag.rsplit("}", 1)[-1]


def walk_depth(elem, depth=1):
    if depth > JUNIT_DEPTH:
        raise ValueError("JUnit XML 嵌套过深")
    for child in list(elem):
        walk_depth(child, depth + 1)


def case_status(case):
    kinds = {local(child.tag) for child in list(case)}
    if "error" in kinds:
        return "error"
    if "failure" in kinds:
        return "fail"
    if "skipped" in kinds:
        return "skip"
    return "pass"


def load_junit(path):
    size = path.stat().st_size
    if size > JUNIT_LIMIT:
        raise ValueError("JUnit XML 超过大小限制")
    raw = path.read_bytes()
    if b"\x00" in raw:
        raise ValueError("JUnit XML 编码无效")
    try:
        text = raw.decode("utf-8-sig")
    except UnicodeDecodeError as exc:
        raise ValueError("JUnit XML 编码无效") from exc
    if re.search(r"<!DOCTYPE|<!ENTITY", text, re.I):
        raise ValueError("JUnit XML 含外部实体声明")
    try:
        root = ET.fromstring(text)
    except ET.ParseError as exc:
        raise ValueError("JUnit XML 无法解析") from exc
    if local(root.tag) not in ("testsuite", "testsuites"):
        raise ValueError("JUnit XML 根节点无效")
    walk_depth(root)
    records = []
    for case in root.iter():
        if local(case.tag) != "testcase":
            continue
        name = case.get("name") or ""
        classname = case.get("classname") or ""
        label = f"{classname}.{name}" if classname and name else (name or classname)
        elapsed = case.get("time")
        try:
            elapsed_s = float(elapsed) if elapsed not in (None, "") else 0.0
        except ValueError as exc:
            raise ValueError("JUnit XML 无法解析") from exc
        records.append(dict(source="junit", name=label, status=case_status(case), elapsed_s=elapsed_s,
                            match=" ".join(x for x in (classname, name, label) if x)))
    return records


def draft_for(cid, records):
    hits = []
    for item in records:
        blob = item.get("match", item["name"])
        if matches_id(blob, cid) or matches_id(item["name"], cid):
            draft = {k: item[k] for k in ("source", "name", "status", "elapsed_s")}
            if item["source"] == "go-json":
                draft["package"] = item.get("package", "")
            hits.append(draft)
    hits.sort(key=lambda x: (x["source"], x["name"], x["status"]))
    return hits


def skeleton(path, required, records):
    if not required:
        raise ValueError("请用 --require 标识/操作 独立指定本轮验收范围")
    standards = criteria(path)
    observed = {}
    for name in required:
        key, _, action = name.partition("/")
        if not action.strip() or key not in standards:
            raise ValueError("未找到验收标识或缺少操作名")
        text = standards[key][1]
        clauses = split_clauses(text)
        if not clauses or any(not clause.strip() for clause in clauses):
            raise ValueError("验收预期为空")
        drafts = draft_for(key, records)
        evidence = dict(draft_tests=drafts) if drafts else ""
        observed[name] = {clause: [None, evidence if drafts else ""] for clause in clauses}
    return observed


if __name__ == "__main__":
    for _stream in (sys.stdout, sys.stderr):
        if hasattr(_stream, "reconfigure"):
            _stream.reconfigure(encoding="utf-8")
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument("expected", type=Path)
    cli.add_argument("observed", type=Path, nargs="?")
    cli.add_argument("--require", action="append", default=[], help="本轮必测路径，可重复")
    cli.add_argument("--previous", type=Path, help="上次已核准的观测 JSON，仅复用验收分句覆盖范围")
    cli.add_argument("--init", action="store_true", help="按验收标准生成判定为 null 的观测骨架")
    cli.add_argument("--from-go-json", type=Path, help="从 go test -json 导入测试证据草稿")
    cli.add_argument("--from-junit", type=Path, help="从 JUnit XML 导入测试证据草稿")
    args = cli.parse_args()
    try:
        if (args.from_go_json or args.from_junit) and not args.init:
            raise ValueError("--from-go-json 与 --from-junit 仅可配合 --init 使用")
        if args.init:
            if args.observed is not None:
                raise ValueError("--init 不能同时传入 observed")
            if args.expected.suffix != ".md":
                raise ValueError("--init 仅用于 Markdown 验收标准")
            if args.previous:
                raise ValueError("--previous 不能与 --init 同时使用")
            records = []
            if args.from_go_json:
                records.extend(load_go_json(args.from_go_json))
            if args.from_junit:
                records.extend(load_junit(args.from_junit))
            print(encode(skeleton(args.expected, args.require, records)))
            sys.exit(0)
        if args.observed is None:
            raise ValueError("缺少 observed")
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
