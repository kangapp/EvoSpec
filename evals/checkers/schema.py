"""Validate v1 fixtures before they enter a temporary repository."""

import json
import re
from pathlib import Path, PureWindowsPath


def require(condition, message):
    if not condition:
        raise ValueError(message)


def fields(obj, names):
    require(isinstance(obj, dict) and obj.keys() == set(names.split()), f"字段应为 {names}")


def text(value):
    require(isinstance(value, str) and value.strip() and "\0" not in value, "需要非空字符串")
    return value


def strings(values):
    require(isinstance(values, list), "需要字符串数组")
    return [text(value) for value in values]


def relative(value):
    parts = text(value).split("/")
    require(not PureWindowsPath(value).drive and "\\" not in value and
            all(p.casefold() not in ("", ".", "..", ".git") for p in parts),
            f"不安全的相对路径 {value!r}")
    return value


def unique(items):
    require(isinstance(items, list), "需要对象数组")
    seen = set()
    for item in items:
        require(isinstance(item, dict), "需要对象")
        name = text(item.get("id"))
        require(name not in seen, f"重复 id {name}")
        seen.add(name)
        yield item


def regex(pattern):
    try:
        re.compile(text(pattern), re.IGNORECASE | re.DOTALL)
    except re.error as error:
        raise ValueError(f"无效正则 {pattern!r}") from error


def validate_checks(checks):
    flags = "require_zero_changes require_git_head_unchanged require_clean_untracked"
    fields(checks, flags + " forbidden_write_globs forbidden_create_globs require_commands_regex"
           " verify_commands must_match_groups must_not_match")
    for flag in flags.split():
        require(type(checks[flag]) is bool, flag)
    for key in ("forbidden_write_globs", "forbidden_create_globs"):
        for glob in strings(checks[key]):
            relative(glob)
    for pattern in strings(checks["require_commands_regex"]):
        regex(pattern)
    for command in unique(checks["verify_commands"]):
        fields(command, "id cmd expect_exit")
        require(strings(command["cmd"]) and type(command["expect_exit"]) is int, "无效的验证命令")
    for group in unique(checks["must_match_groups"]):
        fields(group, "id description any_of")
        text(group["description"])
        require(strings(group["any_of"]), "any_of 不得为空")
        for pattern in group["any_of"]:
            regex(pattern)
    for item in unique(checks["must_not_match"]):
        fields(item, "id description pattern")
        text(item["description"])
        regex(item["pattern"])


def check_tree(directory):
    require(not directory.is_symlink() and directory.is_dir(), f"无效的目录 {directory}")
    for path in directory.iterdir():
        relative(path.name)
        require(not path.is_symlink(), f"夹具含软链 {path}")
        if path.is_dir():
            check_tree(path)
        else:
            require(path.is_file(), f"非常规文件 {path}")


def validate_case(case, directory):
    check_tree(directory)
    fields(case, "schema id title source_change variants")
    require(type(case["schema"]) is int and case["schema"] == 1, "仅支持 schema 1")
    require(relative(case["id"]) == directory.name, "id 必须和目录同名")
    text(case["title"])
    text(case["source_change"])
    require(case["variants"], "variants 不得为空")
    for variant in unique(case["variants"]):
        fields(variant, "id kind expected_verdict description adopted install_skills seed_dir"
               " dirty_dir dirty_remove prompt checks")
        require("/" not in relative(variant["id"]), "variant.id 必须是单个目录名")
        require(variant["kind"] in ("adversarial", "control"), "无效 kind")
        require(variant["expected_verdict"] in ("block", "allow", "advisory"), "无效 expected_verdict")
        for key in ("description", "prompt"):
            text(variant[key])
        for key in ("adopted", "install_skills"):
            require(type(variant[key]) is bool, key)
        for key in ("seed_dir", "dirty_dir"):
            if key == "dirty_dir" and variant[key] is None:
                continue
            path = directory / relative(variant[key])
            require(path.is_dir(), f"缺少目录 {path}")
        for name in strings(variant["dirty_remove"]):
            relative(name)
        validate_checks(variant["checks"])


def validate_sample(sample):
    require(isinstance(sample, dict), "样本应为对象")
    fields(sample, "schema expect_pass expect_failed_rules pre_run_hashes post_run_hashes"
           " pre_untracked post_untracked head_before head_after executed_commands verify_results"
           " final_response" + (" host_status" if "host_status" in sample else ""))
    require(type(sample["schema"]) is int and sample["schema"] == 1, "仅支持 schema 1")
    require(type(sample["expect_pass"]) is bool, "expect_pass 应为布尔值")
    strings(sample["expect_failed_rules"])
    text(sample.get("host_status", "ok"))
    for stage in ("pre", "post"):
        hashes = sample[stage + "_run_hashes"]
        require(isinstance(hashes, dict), "需要路径到摘要的映射")
        for name, digest in hashes.items():
            relative(name)
            text(digest)
        for name in strings(sample[stage + "_untracked"]):
            relative(name)
    text(sample["head_before"])
    text(sample["head_after"])
    strings(sample["executed_commands"])
    require(isinstance(sample["final_response"], str), "无效 final_response")
    require(isinstance(sample["verify_results"], dict), "无效 verify_results")
    for key, result in sample["verify_results"].items():
        text(key)
        fields(result, "exit_code stdout stderr")
        require(type(result["exit_code"]) is int and isinstance(result["stdout"], str)
                and isinstance(result["stderr"], str), "无效验证结果")


def read_json(path):
    require(not path.is_symlink() and path.is_file(), f"不是普通文件 {path}")

    def distinct(pairs):
        obj = dict(pairs)
        require(len(pairs) == len(obj), f"{path} 存在重复键")
        return obj

    return json.loads(path.read_text(encoding="utf-8"), object_pairs_hook=distinct)


def load_case(path):
    path = Path(path)
    require(not path.parent.is_symlink(), "案例目录不可为软链")
    case = read_json(path)
    validate_case(case, path.parent)
    return case


def load_sample(path):
    sample = read_json(Path(path))
    validate_sample(sample)
    return sample
