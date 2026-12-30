import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest


TOOLS = Path(__file__).resolve().parents[1]
IMPACT = TOOLS / "evospec-impact"
CHALLENGE = TOOLS / "evospec-challenge"


class Behavior(unittest.TestCase):
    def test_standalone_copies_match(self):
        for path in ("scripts/check.py", "references/regression.md"):
            self.assertEqual((IMPACT / path).read_bytes(), (CHALLENGE / path).read_bytes())

    def run_check(self, expected, observed, rc, *args):
        with tempfile.TemporaryDirectory() as tmp:
            for name, data in (("want", expected), ("got", observed)):
                (Path(tmp) / name).write_text(data if isinstance(data, str) else json.dumps(data))
            result = subprocess.run([sys.executable, IMPACT / "scripts/check.py", "want", "got", *args],
                                    cwd=tmp, capture_output=True, text=True)
            self.assertEqual(result.returncode, rc, result.stderr + result.stdout)
            return json.loads(result.stdout)

    def test_legal_changes_and_negative_case(self):
        expected = {"混版": {"有警告": True}, "修复后": {"有警告": False}}
        actual = {"修复后": {"有警告": False}, "混版": {"有警告": True, "耗时": 5}}
        self.assertEqual(self.run_check(expected, actual, 0)["status"], "passed")
        actual["混版"]["有警告"] = False
        self.assertEqual(self.run_check(expected, actual, 1)["failures"], [
            {"path": "混版", "field": "有警告", "expected": True, "actual": False}])

    def test_new_route_and_partial_observation(self):
        result = self.run_check({"初次": {"数量": 1, "回执": None}}, {"初次": {"数量": True}},
                                2, "--require", "重置再交")
        self.assertEqual(len(result["failures"]), 1)
        self.assertEqual({x["path"] for x in result["gaps"]}, {"初次", "重置再交"})
        plan = {"新增": {"结果": None}}
        self.assertEqual(self.run_check(plan, {}, 2)["status"], "incomplete")
        self.assertEqual(self.run_check(plan, plan, 0, "--require", "新增")["status"], "passed")
        self.assertEqual(self.run_check({"新增": {}}, plan, 2)["gaps"][0]["reason"], "缺少预期")
        self.assertEqual(self.run_check(plan, dict(plan, 意外={}), 2)["gaps"][0]["path"], "意外")

    def test_malformed_data_never_passes(self):
        for bad in ['[]', '{}', '{"a":1}', '{"a":{"x":NaN}}', '{"a":{"x":0,"x":1}}', '{"a":{']:
            self.assertEqual(self.run_check(bad, {}, 2)["status"], "error")
