"""在工具根目录运行 python3 -B -m unittest discover -s tests -v。"""

import json
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

TOOLS = Path(__file__).resolve().parents[1]
IMPACT = TOOLS / "evospec-impact/scripts/compare.py"
ARENA = TOOLS / "evospec-challenge/scripts/arena.py"
YES = """import json
from pathlib import Path
p=Path("flag")
n=int(p.read_text())
p.write_text(str(n+1))
print(json.dumps({"control":[1,n],"cases":{"first":[1,n],"after":[1,int(p.read_text())]}}))
"""
DIFF = """from pathlib import Path
def run(source,changed,mark):
    value=[]
    p=Path("state")
    p.write_text((source/"flag").read_text())
    mark("start",value)
    value.append(1)
    if changed:p.write_text("2")
    mark("action",value)
    mark("next",p.read_text())
"""


class Tools(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.path = Path(temp.name).resolve()
        self.src = self.path / "input"
        self.src.mkdir()
        (self.src / "flag").write_text("1")
        self.job = self.path / "job"
        self.task = self.path / "task"
        self.task.write_text("同一题", encoding="utf-8")
        self.probe = self.path / "test.py"

    def cli(self, *args, exit=0):
        p = subprocess.run([sys.executable, *args], capture_output=True, text=True, encoding="utf-8", cwd=self.path)
        self.assertEqual(p.returncode, exit, p.stderr + p.stdout)
        return json.loads(p.stdout)

    def impact(self, code, exit=0):
        self.probe.write_text(code, encoding="utf-8")
        return self.cli(IMPACT, self.probe, "--source", self.src, exit=exit)

    def prepare(self):
        self.cli(ARENA, "prepare", self.src, self.job, self.task)

    def record(self, name, code=YES, exit=0):
        seat = self.job / name
        (seat / "probe.py").write_text(code, encoding="utf-8")
        return self.cli(ARENA, "record", seat, exit=exit)

    def test_impact_difference_and_mutable_value(self):
        out = self.impact(DIFF)
        self.assertEqual(out["status"], "comparable")
        self.assertEqual(out["runs"], 4)
        steps = out["steps"]
        self.assertEqual(steps["start"]["base"], [])
        self.assertEqual(steps["action"]["files"]["paths"], ["state"])
        self.assertEqual(steps["next"]["change"], "2")
        self.assertFalse((self.path / "state").exists())

    def test_preserve_seed_and_identical_arms(self):
        r = self.impact(
            DIFF.replace('if changed:p.write_text("2")', '(source/"flag").write_text("3")')
        )
        self.assertEqual(r["steps"]["next"]["files"]["count"], 0)
        self.assertEqual((self.src / "flag").read_text(), "1")

    def test_wrong_start(self):
        r = self.impact(DIFF.replace("value=[]", "value=[changed]"), 1)
        self.assertEqual(r["status"], "different-start")

    def test_noisy_value(self):
        r = self.impact(DIFF.replace("p.read_text()", "str(Path.cwd())"), 1)
        self.assertEqual(r["status"], "unstable")

    def test_other_checkpoints_and_bad_output(self):
        for s in [
            DIFF.replace('"action"', '"next"'),
            DIFF.split('    mark("next"')[0],
            'raise RuntimeError("bad")',
        ]:
            self.assertEqual(self.impact(s, 2)["status"], "error")

    def test_disjoint_seats_and_stable_case(self):
        self.prepare()
        a, b = self.job / "A", self.job / "B"
        self.assertEqual((a / "task.txt").read_bytes(), (b / "task.txt").read_bytes())
        for name in ["A", "B"]:
            self.record(name)
        (a / "source/flag").write_text("5")
        self.assertEqual((b / "source/flag").read_text(), "1")
        r = self.cli(ARENA, "replay", self.job, "A", "B")
        self.assertEqual(r["A"]["repeats"], 2)
        self.assertEqual(r["B"]["mismatches"], ["after"])
        self.assertEqual((self.job / "seed/flag").read_text(), "1")

    def test_untrusted_case_is_not_run(self):
        self.prepare()
        self.record("B")
        (self.job / "A/probe.py").write_text("raise RuntimeError('no')")
        r = self.cli(ARENA, "replay", self.job, "B", exit=1)
        self.assertEqual(r["A"]["status"], "skipped")
        self.assertEqual(r["B"]["status"], "reproduced")

    def test_failure_of_one_keeps_other(self):
        self.prepare()
        self.record("A", YES.replace('"control":[1,n]', '"control":[7,n]'))
        self.record("B", YES.replace('"after":[1,', '"after":[2,'))
        r = self.cli(ARENA, "replay", self.job, "A", "B", exit=1)
        self.assertEqual(r["A"]["status"], "bad-control")
        self.assertEqual(r["B"]["mismatches"], [])

    def test_source_program_or_observation_drift(self):
        self.prepare()
        for n in ("A", "B"):
            self.record(n)
        with (self.job / "A/probe.py").open("a") as f:
            f.write("\n# edited")
        b = self.job / "B/observed.json"
        old = json.loads(b.read_text(encoding="utf-8"))
        old["observed"]["cases"]["first"][1] = 900
        b.write_text(json.dumps(old), encoding="utf-8")
        r = self.cli(ARENA, "replay", self.job, "A", "B", exit=1)
        self.assertEqual(r["A"]["status"], "error")
        self.assertEqual(r["B"]["status"], "unstable")
        (self.job / "seed/flag").write_text("9")
        self.assertEqual(self.cli(ARENA, "replay", self.job, "B", exit=2)["status"], "error")

    def test_reject_invalid_or_duplicate_json(self):
        self.prepare()
        for c in [
            "print('{}')",
            "print('bad')",
            "raise RuntimeError('bad')",
            """print('{"control":[1,1],"cases":{"a":[2,2],"a":[1,1]}}')""",
        ]:
            self.assertEqual(self.record("A", c, exit=2)["status"], "error")

    def test_links_and_recursive_outputs(self):
        self.cli(ARENA, "prepare", self.src, self.src / "job", self.task, exit=2)
        (self.src / "other").symlink_to(self.task)
        self.cli(ARENA, "prepare", self.src, self.job, self.task, exit=2)
        self.impact(DIFF, exit=2)

    def test_types_remain_distinct(self):
        self.prepare()
        self.record("A", YES.replace('"first":[1,n]', '"first":[True,n]'))
        r = self.cli(ARENA, "replay", self.job, "A", exit=1)
        self.assertIn("first", r["A"]["mismatches"])


if __name__ == "__main__":
    unittest.main()
