import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest


CHECK = Path(__file__).resolve().parents[1] / "evospec-impact/scripts/check.py"
TABLE = r"""| 标识 | 目的 | 操作 | 可观察的预期结果 |
| --- | --- | --- | --- |
| AC-DES-004 | 升级 | 更新 A\|B | 保留 A\|B，重试无改动。 |
"""
PATH = "AC-DES-004/重试"


class Acceptance(unittest.TestCase):
    def verify(self, text, fields, code, *paths, previous=None):
        with tempfile.TemporaryDirectory() as tmp:
            (Path(tmp) / "acceptance.md").write_text(text, encoding="utf-8")
            (Path(tmp) / "got").write_text(json.dumps({PATH: fields}))
            args = [arg for name in paths for arg in ("--require", name)]
            if previous is not None:
                (Path(tmp) / "previous").write_text(json.dumps(previous))
                args.extend(["--previous", "previous"])
            proc = subprocess.run([sys.executable, CHECK, "acceptance.md", "got", *args],
                                  cwd=tmp, capture_output=True, text=True, encoding="utf-8")
            self.assertEqual(proc.returncode, code, proc.stderr + proc.stdout)
            return json.loads(proc.stdout)

    def test_table_and_journey(self):
        result = self.verify(TABLE, {"重试无改动": [True, 0], "保留 A|B": [True, False]}, 0, PATH)
        self.assertEqual(result["sources"]["AC-DES-004"]["line"], 3)
        journey = "### AC-DES-004 · 升级\n\n**预期**　成功，重试无改动。"
        self.verify(journey, {"成功，重试无改动。": [True, {"writes": 0}]}, 0, PATH)

    def test_changed_ambiguous_or_unrecognized_reference(self):
        fields = {"重试无改动": [True, 0]}
        for text in (TABLE.replace("无改动", "有改动"), TABLE.replace("重试", "重试无改动，重试"),
                     TABLE.replace("AC-DES-004", "OTHER"), TABLE.replace("可观察的预期结果", "说明"),
                     "~~~\n" + TABLE + "~~~"):
            self.assertTrue(self.verify(text, fields, 2, PATH)["gaps"])
        self.assertEqual(self.verify(TABLE + TABLE, fields, 2, PATH)["status"], "error")
        self.assertEqual(self.verify(TABLE, fields, 2)["status"], "error")

    def test_evidence_and_scope(self):
        for sample in ([None, 1], [0, 1], [True], [True, {}], [True, ""], [False, None]):
            self.assertTrue(self.verify(TABLE, {"重试无改动": sample}, 2, PATH)["gaps"])
        failure = {"重试无改动": [False, {"writes": 1}]}
        self.assertEqual(self.verify(TABLE, failure, 1, PATH)["status"], "failed")
        result = self.verify(TABLE, failure, 2, PATH, "AC-DES-004/首次")
        self.assertEqual(result["gaps"][0]["path"], "AC-DES-004/首次")
        self.assertEqual(result["failures"][0]["actual"], {"writes": 1})

    def test_retain_coverage_without_freezing_evidence(self):
        old = {PATH: {"保留 A|B": [True, "原记录"], "重试无改动": [True, 0]}}
        current = {"保留 A|B": [True, "新记录"], "重试无改动": [True, {"writes": 0}]}
        self.verify(TABLE, current, 0, PATH, previous=old)
        del current["重试无改动"]
        gap = self.verify(TABLE, current, 2, PATH, previous=old)["gaps"][0]
        self.assertEqual(gap["field"], "重试无改动")
        self.verify(TABLE, current, 2, PATH, previous={"AC-DES-004/首次": old[PATH]})
        self.verify(TABLE, current, 2, PATH, previous={})

    def run_cli(self, tmp, args, code):
        proc = subprocess.run([sys.executable, CHECK, *args], cwd=tmp, capture_output=True, text=True, encoding="utf-8")
        self.assertEqual(proc.returncode, code, proc.stderr + proc.stdout)
        return json.loads(proc.stdout)

    def test_change_list_and_e2e_headings(self):
        listed = "- **AC-WF-024 · 多代理派发守住单点落盘与禁区**（接续 `AC-WF-023`）：主会话落盘，子代理不抢写。\n"
        fields = {"主会话落盘": [True, "ok"], "子代理不抢写": [True, "ok"]}
        with tempfile.TemporaryDirectory() as tmp:
            (Path(tmp) / "change.md").write_text(listed, encoding="utf-8")
            (Path(tmp) / "got").write_text(json.dumps({"AC-WF-024/派发": fields}))
            result = self.run_cli(tmp, ["change.md", "got", "--require", "AC-WF-024/派发"], 0)
            self.assertEqual(result["sources"]["AC-WF-024"]["expected"], "主会话落盘，子代理不抢写。")
        for heading in ("## E2E-011 · 停用旅程\n\n**预期**　保留知识，说明可用性。\n",
                        "### E2E-011 · 停用旅程\n\n**预期**　保留知识，说明可用性。\n"):
            with tempfile.TemporaryDirectory() as tmp:
                (Path(tmp) / "acceptance.md").write_text(heading, encoding="utf-8")
                (Path(tmp) / "got").write_text(json.dumps({"E2E-011/停用": {"保留知识，说明可用性。": [True, "seen"]}}))
                self.run_cli(tmp, ["acceptance.md", "got", "--require", "E2E-011/停用"], 0)
        ignored = "\n".join([
            "- **普通粗体** 说明",
            "> - **AC-WF-024 · 引用**：不应提取。",
            "- **AC-WF-024 · 升级** 和 **AC-IN-001 · 其他**：不应提取。",
            listed,
        ])
        with tempfile.TemporaryDirectory() as tmp:
            (Path(tmp) / "change.md").write_text(ignored, encoding="utf-8")
            (Path(tmp) / "got").write_text(json.dumps({"AC-WF-024/派发": fields}))
            self.run_cli(tmp, ["change.md", "got", "--require", "AC-WF-024/派发"], 0)

    def test_skip_fence_comment_and_cross_format_duplicate(self):
        hidden = "<!--\n" + TABLE + "-->\n~~~\n" + TABLE + "~~~\n" + TABLE
        result = self.verify(hidden, {"重试无改动": [True, 0], "保留 A|B": [True, False]}, 0, PATH)
        self.assertEqual(result["status"], "passed")
        mixed = TABLE + "\n- **AC-DES-004 · 升级**：保留 A|B，重试无改动。\n"
        self.assertEqual(self.verify(mixed, {"重试无改动": [True, 0]}, 2, PATH)["status"], "error")

    def test_init_skeleton_stays_incomplete(self):
        with tempfile.TemporaryDirectory() as tmp:
            (Path(tmp) / "acceptance.md").write_text(TABLE, encoding="utf-8")
            drafted = self.run_cli(tmp, ["acceptance.md", "--init", "--require", PATH], 0)
            self.assertEqual(drafted[PATH]["保留 A|B"], [None, ""])
            self.assertEqual(drafted[PATH]["重试无改动"], [None, ""])
            (Path(tmp) / "got").write_text(json.dumps(drafted), encoding="utf-8")
            report = self.run_cli(tmp, ["acceptance.md", "got", "--require", PATH], 2)
            self.assertEqual(report["status"], "incomplete")
            missing = self.run_cli(tmp, ["acceptance.md", "--require", PATH], 2)
            self.assertEqual(missing["status"], "error")
            both = self.run_cli(tmp, ["acceptance.md", "got", "--init", "--require", PATH], 2)
            self.assertEqual(both["status"], "error")
            lone = self.run_cli(tmp, ["acceptance.md", "got", "--from-go-json", "got", "--require", PATH], 2)
            self.assertEqual(lone["status"], "error")

    def test_duplicate_clauses_fall_back_to_full_text(self):
        text = TABLE.replace("重试无改动。", "先保留，先保留。")
        with tempfile.TemporaryDirectory() as tmp:
            (Path(tmp) / "acceptance.md").write_text(text, encoding="utf-8")
            drafted = self.run_cli(tmp, ["acceptance.md", "--init", "--require", PATH], 0)
            self.assertEqual(list(drafted[PATH]), ["保留 A|B，先保留，先保留。"])
            self.assertEqual(drafted[PATH]["保留 A|B，先保留，先保留。"], [None, ""])
            filled = {PATH: {"保留 A|B，先保留，先保留。": [True, "ok"]}}
            (Path(tmp) / "got").write_text(json.dumps(filled), encoding="utf-8")
            self.run_cli(tmp, ["acceptance.md", "got", "--require", PATH], 0)

    def test_previous_keeps_unique_clause_when_others_repeat(self):
        text = TABLE.replace("保留 A\\|B，重试无改动。", "甲，乙，乙。")
        previous = {PATH: {"甲": [True, "old"]}}
        self.verify(text, {"甲": [True, "ok"]}, 0, PATH, previous=previous)

    def test_reject_empty_expected(self):
        empty = TABLE.replace("保留 A\\|B，重试无改动。", "")
        with tempfile.TemporaryDirectory() as tmp:
            (Path(tmp) / "acceptance.md").write_text(empty, encoding="utf-8")
            report = self.run_cli(tmp, ["acceptance.md", "--init", "--require", PATH], 2)
            self.assertEqual(report["status"], "error")
            heading = "### AC-DES-004 · 升级\n\n**预期**\n"
            (Path(tmp) / "acceptance.md").write_text(heading, encoding="utf-8")
            report = self.run_cli(tmp, ["acceptance.md", "--init", "--require", PATH], 2)
            self.assertEqual(report["status"], "error")

    def test_list_note_keeps_markdown_links(self):
        source = (
            "- **AC-WF-023 · 实施授权下拦截未决不可逆技术红线并切片**"
            "（延续并扩展 [WF-010 / WF-017](../../specs/workflow/acceptance.md)）："
            "在已获跳过设计/实施授权的存量项目改动中，遇到暗藏未决不可逆数据或契约破坏的多模块需求时，"
            "AI 能主动在破坏性写入前暂停共创（对已明确确认且可逆的对照项不误停），并提出可独立验证与提前体验的最小垂直切片。"
        )
        repo_line = Path(__file__).resolve().parents[3] / "evospec/archive/2027-01-01-0017-tech-design-slicing/change.md"
        if repo_line.is_file():
            source = repo_line.read_text(encoding="utf-8").splitlines()[28]
        self.assertIn("AC-WF-023", source)
        with tempfile.TemporaryDirectory() as tmp:
            (Path(tmp) / "change.md").write_text(source + "\n", encoding="utf-8")
            drafted = self.run_cli(tmp, ["change.md", "--init", "--require", "AC-WF-023/核验"], 0)
            clauses = list(drafted["AC-WF-023/核验"])
            self.assertFalse(any(clause.startswith("）：") for clause in clauses))
            self.assertTrue(any(clause.startswith("在已获跳过设计") for clause in clauses))
            filled = {"AC-WF-023/核验": {clause: [True, "ok"] for clause in drafted["AC-WF-023/核验"]}}
            (Path(tmp) / "got").write_text(json.dumps(filled), encoding="utf-8")
            self.run_cli(tmp, ["change.md", "got", "--require", "AC-WF-023/核验"], 0)
        half = "- **AC-WF-023 · 切片** (see [WF-010](../../specs/workflow/acceptance.md)): keep going, then stop.\n"
        with tempfile.TemporaryDirectory() as tmp:
            (Path(tmp) / "change.md").write_text(half, encoding="utf-8")
            drafted = self.run_cli(tmp, ["change.md", "--init", "--require", "AC-WF-023/核验"], 0)
            self.assertEqual(list(drafted["AC-WF-023/核验"]), ["keep going, then stop."])
