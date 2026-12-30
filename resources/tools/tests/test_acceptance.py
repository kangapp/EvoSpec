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
                                  cwd=tmp, capture_output=True, text=True)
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
