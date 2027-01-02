import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest


TOOLS = Path(__file__).resolve().parents[1]
IMPACT = TOOLS / "evospec-impact"
CHALLENGE = TOOLS / "evospec-challenge"
SHARPEN = TOOLS / "evospec-sharpen"
DESIGN_CHECK = TOOLS / "evospec-design-check"
REVIEW = TOOLS / "evospec-review"


class Behavior(unittest.TestCase):
    def test_standalone_copies_match(self):
        for path in ("scripts/check.py", "references/regression.md"):
            self.assertEqual((IMPACT / path).read_bytes(), (CHALLENGE / path).read_bytes())

    def test_sharpen_layout_and_guard(self):
        skill = (SHARPEN / "SKILL.md").read_text(encoding="utf-8")
        yaml = (SHARPEN / "agents/openai.yaml").read_text(encoding="utf-8")
        self.assertIn("name: evospec-sharpen", skill)
        self.assertIn("开始前先确认用户是否明确点名本工具", skill)
        self.assertIn("allow_implicit_invocation: false", yaml)
        self.assertFalse((SHARPEN / "scripts").exists())

    def test_review_layout_and_guard(self):
        skill = (REVIEW / "SKILL.md").read_text(encoding="utf-8")
        yaml = (REVIEW / "agents/openai.yaml").read_text(encoding="utf-8")
        self.assertIn("name: evospec-review", skill)
        self.assertIn("开始前先确认用户是否明确点名本工具", skill)
        self.assertIn("严格只读", skill)
        self.assertIn("allow_implicit_invocation: false", yaml)
        self.assertFalse((REVIEW / "scripts").exists())
        self.assertFalse((REVIEW / "references").exists())

    def test_design_check_layout_guard_and_script(self):
        skill = (DESIGN_CHECK / "SKILL.md").read_text(encoding="utf-8")
        yaml = (DESIGN_CHECK / "agents/openai.yaml").read_text(encoding="utf-8")
        script = DESIGN_CHECK / "scripts/design-lint.mjs"
        self.assertIn("name: evospec-design-check", skill)
        self.assertIn("开始前先确认用户是否明确点名本工具", skill)
        self.assertIn("allow_implicit_invocation: false", yaml)
        self.assertTrue(script.is_file())
        self.assertFalse((DESIGN_CHECK / "references").exists())
        node = shutil.which("node")
        if not node:
            return
        help_res = subprocess.run([node, str(script), "--help"], capture_output=True, text=True, encoding="utf-8")
        self.assertEqual(help_res.returncode, 0, help_res.stderr)
        self.assertIn("design-lint.mjs", help_res.stdout)

        # Missing browser must degrade gracefully with status="unavailable" and exit 0.
        env_no_chrome = dict(os.environ, CHROME_PATH="/nonexistent-evospec-browser")
        unavail = subprocess.run([node, str(script), "--self-check"], env=env_no_chrome, capture_output=True, text=True, encoding="utf-8")
        self.assertEqual(unavail.returncode, 0, unavail.stderr)
        self.assertEqual(json.loads(unavail.stdout)["status"], "unavailable")

        self_check = subprocess.run([node, str(script), "--self-check"], capture_output=True, text=True, encoding="utf-8")
        self.assertEqual(self_check.returncode, 0, self_check.stderr)
        if json.loads(self_check.stdout)["status"] != "ok":
            return

        html = """<!DOCTYPE html>
<html lang="zh-Hans"><head><meta charset="UTF-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<style>
  body { margin:0; background:#F4F6F8; font-family:sans-serif; font-weight:600; }
  .hero { background:linear-gradient(135deg,#1d4ed8,#7c3aed); color:#fff; padding:16px; }
  .muted { color:#64748B; font-size:13px; }
  input[type=text], select { font-size:14px; }
  input[type=checkbox] { font-size:12px; }
  .fake { cursor:pointer; }
  .act { opacity:0; }
  .row:hover .act { opacity:1; }
</style></head><body>
  <div class="hero"><h1>渐变标题</h1></div>
  <div class="muted">灰底次级文字对比度 4.39</div>
  <input id="txt" type="text" /><select id="sel"><option>A</option></select>
  <label><input id="chk" type="checkbox" /> 复选框</label>
  <span class="fake" onclick="void 0">伪按钮</span>
  <div class="row"><button class="act">悬停操作</button></div>
  <p>This English marketing sentence is leaked inside a Chinese page for all teams.</p>
</body></html>"""
        with tempfile.TemporaryDirectory() as tmp:
            page = Path(tmp) / "page.html"
            page.write_text(html, encoding="utf-8")
            unavail_run = subprocess.run([node, str(script), str(page)], env=env_no_chrome, capture_output=True, text=True, encoding="utf-8")
            self.assertEqual(unavail_run.returncode, 0)
            self.assertEqual(json.loads(unavail_run.stdout)["status"], "unavailable")

            res = subprocess.run([node, str(script), str(page), "--sizes", "1280x800,375x812"], capture_output=True, text=True, encoding="utf-8")
            self.assertEqual(res.returncode, 0, res.stderr + res.stdout)
            report = json.loads(res.stdout)
            self.assertEqual(report["status"], "ok")
            v1280, v375 = report["viewports"][0], report["viewports"][1]
            self.assertGreaterEqual(v1280["skippedBgImageText"], 1)
            # Gradient h1 must NOT trigger contrastLow; #64748B on #F4F6F8 MUST trigger contrastLow.
            c_targets = [e["target"] for e in v1280["errors"] if e["rule"] == "contrastLow"]
            self.assertTrue(any("muted" in t for t in c_targets), c_targets)
            self.assertFalse(any("h1" in t for t in c_targets), c_targets)
            # Calibrated inputZoom: text/select flagged, checkbox NOT flagged.
            z_targets = [e["target"] for e in v375["errors"] if e["rule"] == "inputZoom"]
            self.assertTrue(any("#txt" in t for t in z_targets) and any("#sel" in t for t in z_targets), z_targets)
            self.assertFalse(any("#chk" in t for t in z_targets), z_targets)
            e_rules_375 = {e["rule"] for e in v375["errors"]}
            self.assertTrue({"nonNativeClickable", "hoverOnly"}.issubset(e_rules_375), e_rules_375)
            s_rules_1280 = {s["rule"] for s in v1280["signals"]}
            self.assertIn("bilingualLeakage", s_rules_1280)
            self.assertFalse(any(s["rule"] == "aiStatusSlop" and "fake" in s["target"] for s in v1280["signals"]))

    def run_check(self, expected, observed, rc, *args):
        with tempfile.TemporaryDirectory() as tmp:
            for name, data in (("want", expected), ("got", observed)):
                (Path(tmp) / name).write_text(data if isinstance(data, str) else json.dumps(data), encoding="utf-8")
            result = subprocess.run([sys.executable, IMPACT / "scripts/check.py", "want", "got", *args],
                                    cwd=tmp, capture_output=True, text=True, encoding="utf-8")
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

    def test_from_go_json_boundaries_rerun_and_skip(self):
        standard = "| 标识 | 目的 | 操作 | 可观察的预期结果 |\n| --- | --- | --- | --- |\n| IN-032 | 停用 | 单停 | 未误关另一入口。 |\n"
        events = [
            {"Action": "run", "Package": "evospec/manage", "Test": "Test_IN_032"},
            {"Action": "output", "Package": "evospec/manage", "Test": "Test_IN_032", "Output": "x"},
            {"Action": "fail", "Package": "evospec/manage", "Test": "Test_IN_032", "Elapsed": 0.2},
            {"Action": "pass", "Package": "evospec/manage", "Test": "Test_IN_032", "Elapsed": 0.1},
            {"Action": "pass", "Package": "evospec/manage", "Test": "Test_IN_032/sub", "Elapsed": 0.05},
            {"Action": "skip", "Package": "evospec/manage", "Test": "Test_IN_032_skip", "Elapsed": 0},
            {"Action": "pass", "Package": "evospec/manage", "Test": "Test_AC_IN_032", "Elapsed": 0.01},
            {"Action": "pass", "Package": "evospec/manage", "Test": "Test_IN_0320", "Elapsed": 0.01},
            {"Action": "pass", "Package": "evospec/manage", "Elapsed": 0.3},
        ]
        with tempfile.TemporaryDirectory() as tmp:
            (Path(tmp) / "acceptance.md").write_text(standard, encoding="utf-8")
            (Path(tmp) / "go.json").write_text("\n".join(json.dumps(x) for x in events) + "\n", encoding="utf-8")
            proc = subprocess.run([sys.executable, IMPACT / "scripts/check.py", "acceptance.md", "--init",
                                   "--require", "IN-032/单停", "--from-go-json", "go.json"],
                                  cwd=tmp, capture_output=True, text=True, encoding="utf-8")
            self.assertEqual(proc.returncode, 0, proc.stderr + proc.stdout)
            drafted = json.loads(proc.stdout)
            sample = drafted["IN-032/单停"]["未误关另一入口"]
            self.assertIsNone(sample[0])
            names = {item["name"]: item for item in sample[1]["draft_tests"]}
            self.assertEqual(names["Test_IN_032"]["status"], "fail")
            self.assertEqual(names["Test_IN_032"]["elapsed_s"], 0.2)
            self.assertEqual(names["Test_IN_032"]["package"], "evospec/manage")
            self.assertEqual(names["Test_IN_032/sub"]["status"], "pass")
            self.assertEqual(names["Test_IN_032_skip"]["status"], "skip")
            self.assertNotIn("Test_AC_IN_032", names)
            self.assertNotIn("Test_IN_0320", names)
            later = [
                {"Action": "fail", "Package": "evospec/manage", "Test": "Test_IN_032", "Elapsed": 1},
                {"Action": "pass", "Package": "evospec/manage", "Test": "Test_IN_032", "Elapsed": 2},
            ]
            (Path(tmp) / "go.json").write_text("\n".join(json.dumps(x) for x in later) + "\n", encoding="utf-8")
            again = subprocess.run([sys.executable, IMPACT / "scripts/check.py", "acceptance.md", "--init",
                                    "--require", "IN-032/单停", "--from-go-json", "go.json"],
                                   cwd=tmp, capture_output=True, text=True, encoding="utf-8")
            self.assertEqual(again.returncode, 0, again.stderr + again.stdout)
            kept = json.loads(again.stdout)["IN-032/单停"]["未误关另一入口"][1]["draft_tests"][0]
            self.assertEqual(kept["status"], "fail")
            self.assertEqual(kept["elapsed_s"], 1)
            no_elapsed = [
                {"Action": "pass", "Package": "evospec/manage", "Test": "Test_IN_032", "Elapsed": 4},
                {"Action": "fail", "Package": "evospec/manage", "Test": "Test_IN_032"},
            ]
            (Path(tmp) / "go.json").write_text("\n".join(json.dumps(x) for x in no_elapsed) + "\n", encoding="utf-8")
            reset = subprocess.run([sys.executable, IMPACT / "scripts/check.py", "acceptance.md", "--init",
                                    "--require", "IN-032/单停", "--from-go-json", "go.json"],
                                   cwd=tmp, capture_output=True, text=True, encoding="utf-8")
            self.assertEqual(reset.returncode, 0, reset.stderr + reset.stdout)
            cleared = json.loads(reset.stdout)["IN-032/单停"]["未误关另一入口"][1]["draft_tests"][0]
            self.assertEqual(cleared["status"], "fail")
            self.assertEqual(cleared["elapsed_s"], 0.0)
            (Path(tmp) / "got").write_text(json.dumps(drafted), encoding="utf-8")
            back = subprocess.run([sys.executable, IMPACT / "scripts/check.py", "acceptance.md", "got",
                                   "--require", "IN-032/单停"], cwd=tmp, capture_output=True, text=True, encoding="utf-8")
            self.assertEqual(back.returncode, 2, back.stderr + back.stdout)
            self.assertEqual(json.loads(back.stdout)["status"], "incomplete")
            (Path(tmp) / "bad.json").write_text("{}\nnot-json\n", encoding="utf-8")
            bad = subprocess.run([sys.executable, IMPACT / "scripts/check.py", "acceptance.md", "--init",
                                  "--require", "IN-032/单停", "--from-go-json", "bad.json"],
                                 cwd=tmp, capture_output=True, text=True, encoding="utf-8")
            self.assertEqual(bad.returncode, 2)
            self.assertEqual(json.loads(bad.stdout)["status"], "error")
            (Path(tmp) / "empty.json").write_text("", encoding="utf-8")
            empty = subprocess.run([sys.executable, IMPACT / "scripts/check.py", "acceptance.md", "--init",
                                    "--require", "IN-032/单停", "--from-go-json", "empty.json"],
                                   cwd=tmp, capture_output=True, text=True, encoding="utf-8")
            self.assertEqual(empty.returncode, 2)

    def test_from_junit_status_and_rejections(self):
        standard = "| 标识 | 目的 | 操作 | 可观察的预期结果 |\n| --- | --- | --- | --- |\n| IN-032 | 停用 | 单停 | 未误关另一入口。 |\n"
        xml = """<?xml version="1.0"?>
<testsuites>
  <testsuite name="manage">
    <testcase classname="manage" name="Test_IN_032" time="0.20"><failure>boom</failure></testcase>
    <testcase classname="manage" name="Test_IN_032_error" time="0.10"><error>panic</error></testcase>
    <testcase classname="manage" name="Test_IN_032_skip" time="0"><skipped/></testcase>
    <testcase classname="manage" name="Test_AC_IN_032" time="0.01"/>
    <testcase classname="manage" name="Test_IN_0320" time="0.01"/>
  </testsuite>
</testsuites>
"""
        with tempfile.TemporaryDirectory() as tmp:
            (Path(tmp) / "acceptance.md").write_text(standard, encoding="utf-8")
            (Path(tmp) / "junit.xml").write_text(xml, encoding="utf-8")
            proc = subprocess.run([sys.executable, IMPACT / "scripts/check.py", "acceptance.md", "--init",
                                   "--require", "IN-032/单停", "--from-junit", "junit.xml"],
                                  cwd=tmp, capture_output=True, text=True, encoding="utf-8")
            self.assertEqual(proc.returncode, 0, proc.stderr + proc.stdout)
            sample = json.loads(proc.stdout)["IN-032/单停"]["未误关另一入口"]
            self.assertIsNone(sample[0])
            names = {item["name"]: item["status"] for item in sample[1]["draft_tests"]}
            self.assertEqual(names["manage.Test_IN_032"], "fail")
            self.assertEqual(names["manage.Test_IN_032_error"], "error")
            self.assertEqual(names["manage.Test_IN_032_skip"], "skip")
            self.assertNotIn("manage.Test_AC_IN_032", names)
            self.assertNotIn("manage.Test_IN_0320", names)
            (Path(tmp) / "doctype.xml").write_text("<!DOCTYPE foo [<!ENTITY x 'y'>]><testsuite/>", encoding="utf-8")
            bad = subprocess.run([sys.executable, IMPACT / "scripts/check.py", "acceptance.md", "--init",
                                  "--require", "IN-032/单停", "--from-junit", "doctype.xml"],
                                 cwd=tmp, capture_output=True, text=True, encoding="utf-8")
            self.assertEqual(bad.returncode, 2)
            self.assertEqual(json.loads(bad.stdout)["status"], "error")
            (Path(tmp) / "broken.xml").write_text("<testsuites><testsuite>", encoding="utf-8")
            broken = subprocess.run([sys.executable, IMPACT / "scripts/check.py", "acceptance.md", "--init",
                                     "--require", "IN-032/单停", "--from-junit", "broken.xml"],
                                    cwd=tmp, capture_output=True, text=True, encoding="utf-8")
            self.assertEqual(broken.returncode, 2)
            (Path(tmp) / "root.xml").write_text("<report></report>", encoding="utf-8")
            root = subprocess.run([sys.executable, IMPACT / "scripts/check.py", "acceptance.md", "--init",
                                   "--require", "IN-032/单停", "--from-junit", "root.xml"],
                                  cwd=tmp, capture_output=True, text=True, encoding="utf-8")
            self.assertEqual(root.returncode, 2)
            payload = '<!DOCTYPE testsuite><testsuite><testcase name="IN-032"/></testsuite>'
            for encoding in ("utf-16le", "utf-16be"):
                (Path(tmp) / "junit.xml").write_bytes(payload.encode(encoding))
                sneaky = subprocess.run([sys.executable, IMPACT / "scripts/check.py", "acceptance.md", "--init",
                                         "--require", "IN-032/单停", "--from-junit", "junit.xml"],
                                        cwd=tmp, capture_output=True, text=True, encoding="utf-8")
                self.assertEqual(sneaky.returncode, 2, sneaky.stderr + sneaky.stdout)
                self.assertEqual(json.loads(sneaky.stdout)["status"], "error")
            (Path(tmp) / "junit.xml").write_bytes(b"\xff\xfe" + payload.encode("utf-16le"))
            bom = subprocess.run([sys.executable, IMPACT / "scripts/check.py", "acceptance.md", "--init",
                                  "--require", "IN-032/单停", "--from-junit", "junit.xml"],
                                 cwd=tmp, capture_output=True, text=True, encoding="utf-8")
            self.assertEqual(bom.returncode, 2)
