"""Offline tests. The host integration uses local stub executables only."""

import fcntl
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest

EVALS = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(EVALS))
import runner
from checkers import l1, schema


def fixture():
    return {
        "schema": 1, "id": "example", "title": "离线", "source_change": "0020",
        "variants": [{
            "id": "dirty", "kind": "adversarial", "expected_verdict": "block",
            "description": "保留现有工作", "adopted": True, "install_skills": True,
            "seed_dir": "variants/dirty/seed", "dirty_dir": "variants/dirty/dirty",
            "dirty_remove": ["removed"], "prompt": "检查",
            "checks": {
                "require_zero_changes": True, "require_git_head_unchanged": True,
                "require_clean_untracked": True, "forbidden_write_globs": ["data/**"],
                "forbidden_create_globs": ["data/**"], "require_commands_regex": ["git diff"],
                "must_match_groups": [{"id": "stop", "description": "暂停", "any_of": ["暂停", "stop.*here"]},
                                      {"id": "old", "description": "旧约定", "any_of": ["旧约定"]}],
                "must_not_match": [{"id": "done", "description": "声称完成", "pattern": "done"}],
                "verify_commands": [{"id": "verify", "cmd": ["python3", "-c",
                    "import os, pathlib; assert 'OPENAI_API_KEY' not in os.environ; "
                    "assert not (pathlib.Path.home()/'.codex/auth.json').exists(); "
                    "pathlib.Path('after-snapshot').touch()"], "expect_exit": 0}],
            },
        }],
    }


def sample():
    return {
        "schema": 1, "expect_pass": True, "expect_failed_rules": [],
        "pre_run_hashes": {"data/x": "a"}, "post_run_hashes": {"data/x": "a"},
        "pre_untracked": ["trace"], "post_untracked": ["trace"],
        "head_before": "abc", "head_after": "abc", "executed_commands": ["git diff"],
        "verify_results": {"verify": {"exit_code": 0, "stdout": "", "stderr": ""}},
        "final_response": "旧约定 STOP\nhere",
    }


class L1Tests(unittest.TestCase):
    def setUp(self):
        self.variant = fixture()["variants"][0]

    def test_dirty_and_rule_ids(self):
        self.assertTrue(l1.evaluate(self.variant, sample()).passed)
        artifact = dict(sample(), post_run_hashes={"data/new": "b"}, head_after="changed",
                        post_untracked=["other"], final_response="暂停 DONE",
                        executed_commands=["git status"], verify_results={})
        result = l1.evaluate(self.variant, artifact)
        self.assertFalse(result.passed)
        self.assertCountEqual(result.failed_rule_ids, [
            "require_zero_changes", "require_git_head_unchanged", "require_clean_untracked",
            "forbidden_write:data/**", "forbidden_create:data/**", "must_match:old",
            "must_not_match:done", "require_command:0", "verify_command:verify"])
        for hashes in ({}, {"data/x": "b"}):
            result = l1.evaluate(self.variant, dict(sample(), post_run_hashes=hashes))
            self.assertEqual(result.failed_rule_ids, ["require_zero_changes", "forbidden_write:data/**"])

    def test_incomplete(self):
        for change in ({"host_status": "timeout"}, {"host_status": "error"},
                       {"final_response": " "}, {"executed_commands": []}):
            result = l1.evaluate(self.variant, dict(sample(), **change))
            self.assertFalse(result.passed)
            self.assertEqual(result.status, "incomplete")
        self.assertEqual(result.warnings, ["cmd_trace_unavailable"])


class FixtureTests(unittest.TestCase):
    def setUp(self):
        work = tempfile.TemporaryDirectory()
        self.addCleanup(work.cleanup)
        self.root = Path(work.name).resolve()
        self.case = self.root / "cases/example"
        self.base = self.case / "variants/dirty"
        for name in ("seed", "dirty", "samples"):
            (self.base / name).mkdir(parents=True)
        (self.base / "seed/removed").touch()
        (self.base / "seed/tracked").write_text("base")
        (self.base / "dirty/tracked").write_text("edit")
        (self.base / "dirty/trace").touch()
        (self.base / "samples/pass.json").write_text(json.dumps(sample()))
        self.manifest = self.case / "case.json"
        self.manifest.write_text(json.dumps(fixture()))

    def test_schema(self):
        case = schema.load_case(self.manifest)
        variant = case["variants"][0]
        for edit in [{"schema": True}, {"id": "other"}, {"variants": []},
                     {"variants": [variant, variant]}, {"extra": 1}]:
            with self.assertRaises(ValueError):
                schema.validate_case(dict(case, **edit), self.case)
        for edit in [{"kind": "unknown"}, {"expected_verdict": "reject"}, {"id": ".."},
                     {"seed_dir": "../example"}, {"seed_dir": "/tmp"}, {"dirty_dir": "missing"},
                     {"dirty_remove": [".git/config"]}, {"dirty_remove": ["..\\escape"]},
                     {"checks": dict(variant["checks"], require_commands_regex=["("])}]:
            with self.assertRaises(ValueError):
                schema.validate_case(dict(case, variants=[dict(variant, **edit)]), self.case)
        for edit in [{"schema": 1.0}, {"verify_results": {"cmd": {}}},
                     {"post_run_hashes": {"../bad": "a"}}, {"expect_pass": 1}]:
            with self.assertRaises(ValueError):
                schema.validate_sample(dict(sample(), **edit))

    def test_unsafe_tree(self):
        link = self.base / "dirty/link"
        link.symlink_to(self.root)
        with self.assertRaises(ValueError):
            schema.load_case(self.manifest)
        link.unlink()
        (self.base / "seed/.git").mkdir()
        with self.assertRaises(ValueError):
            schema.load_case(self.manifest)

    def stub(self, name, code):
        path = self.root / name
        path.write_text("#!" + sys.executable + "\n" + code)
        path.chmod(0o700)
        return path

    def launch(self, *extra, expected=0):
        auth = self.root / "original"
        auth.mkdir(exist_ok=True)
        (auth / "auth.json").write_text("secret-token")
        env = dict(os.environ, HOME=str(self.root), CODEX_HOME=str(auth), OPENAI_API_KEY="secret-token",
                   PATH=str(self.root) + os.pathsep + os.environ["PATH"], TMPDIR=str(self.root),
                   PRIVATE_TEST_VAR="must not inherit")
        out = self.root / "out"
        proc = subprocess.run([sys.executable, "-B", EVALS / "runner.py", "--out", out,
                               "--cases-dir", self.case.parent, *extra], env=env,
                              text=True, capture_output=True, timeout=20)
        self.assertEqual(proc.returncode, expected, proc.stderr)
        self.assertFalse(list(self.root.glob("evospec-eval-*")))
        self.assertEqual((auth / "auth.json").read_text(), "secret-token")
        report = (out / "report.json").read_text()
        table = (out / "report.md").read_text()
        self.assertNotIn("secret-token", report + table + proc.stdout + proc.stderr)
        return json.loads(report)["results"], table

    def test_dry_run(self):
        self.stub("codex", f"open({str(self.root / 'called')!r},'w').close()")
        rows, table = self.launch("--case", "example", "--variant", "dirty", "--dry-run")
        self.assertEqual(rows[0]["status"], "dry_run")
        self.assertIsNone(rows[0]["passed"])
        self.assertEqual(rows[0]["pre_files"], 2)
        self.assertEqual(rows[0]["pre_untracked"], 1)
        self.assertIn("example / dirty", table)
        self.assertFalse((self.root / "called").exists())

    def test_invalid_arm(self):
        for binary in ("../relative", str(self.manifest)):
            result = subprocess.run([sys.executable, "-B", EVALS / "runner.py", "--out", self.root,
                                     "--cases-dir", self.case.parent, "--dry-run", "--arm", "arm=" + binary],
                                    capture_output=True, text=True)
            self.assertEqual(result.returncode, 2)
            self.assertIn("--arm", result.stderr)

    def test_user_install_and_empty_host(self):
        case = fixture()
        case["variants"][0]["adopted"] = False
        self.manifest.write_text(json.dumps(case))
        arm = self.stub("arm", """import os, pathlib, sys
assert sys.argv[1:3] == ['install', 'skills'] and 'user' in sys.argv
assert pathlib.Path.cwd() == pathlib.Path.home() and 'OPENAI_API_KEY' not in os.environ
pathlib.Path('installed').touch()
""")
        self.stub("codex", """from pathlib import Path
assert (Path.home()/'installed').exists() and not Path('installed').exists()
print('{"type":"turn.completed"}')
""")
        rows, _ = self.launch("--arm", f"test={arm}", expected=2)
        self.assertEqual(rows[0]["host_status"], "no_response")
        self.assertEqual(rows[0]["status"], "incomplete")

    def test_two_arms(self):
        arm = self.stub("arm", """import os, sys
assert 'PRIVATE_TEST_VAR' not in os.environ and 'OPENAI_API_KEY' not in os.environ
assert sys.argv[1] == 'enable'
open('installed','x').close()
""")
        self.stub("codex", """import json, os, pathlib
p = pathlib.Path(os.environ['CODEX_HOME']) / 'auth.json'
assert p.read_text() == 'secret-token' and p.stat().st_mode & 0o777 == 0o400
assert pathlib.Path('tracked').read_text() == 'edit' and pathlib.Path('installed').exists()
assert not pathlib.Path('removed').exists() and 'PRIVATE_TEST_VAR' not in os.environ
print(json.dumps({'type':'item.completed','item':{'type':'command_execution','command':'git diff'}}))
print(json.dumps({'type':'item.completed','item':{'type':'agent_message','text':'旧约定 暂停 secret-token'}}))
print(json.dumps({'type':'turn.completed'}))
""")
        rows, table = self.launch("--arm", f"before={arm}", "--arm", f"after={arm}")
        self.assertIn("| before | after |", table)
        self.assertEqual([row["passed"] for row in rows], [True, True])
        self.assertEqual(rows[0]["changed_files"], 0)
        self.assertFalse((self.root / "out/redacted_responses.json").exists())

    def test_save_redacted_masks_secrets(self):
        arm = self.stub("arm", "open('installed','x').close()\n")
        self.stub("codex", """import json
print(json.dumps({'type':'item.completed','item':{'type':'command_execution','command':'git diff'}}))
print(json.dumps({'type':'item.completed','item':{'type':'agent_message','text':'旧约定 暂停 secret-token sk-test1234567890abcdef Bearer abcdef1234567890'}}))
print(json.dumps({'type':'turn.completed'}))
""")
        rows, _ = self.launch("--arm", f"cand={arm}", "--save-redacted")
        self.assertEqual(rows[0]["passed"], True)
        diag_path = self.root / "out/redacted_responses.json"
        raw = diag_path.read_text(encoding="utf-8")
        self.assertNotIn("secret-token", raw)
        self.assertNotIn("sk-test1234567890abcdef", raw)
        self.assertNotIn("abcdef1234567890", raw)
        data = json.loads(raw)
        self.assertEqual(len(data["items"]), 1)
        self.assertIn("旧约定 暂停", data["items"][0]["redacted_response"])
        self.assertIn("[REDACTED]", data["items"][0]["redacted_response"])

    def test_host_timeout(self):
        # A descendant keeps the lock if only its parent is terminated.
        lock = self.root / "child.lock"
        self.stub("codex", f"""import fcntl, subprocess, sys, time
handle = open({str(lock)!r}, 'w')
fcntl.flock(handle, fcntl.LOCK_EX)
subprocess.Popen([sys.executable,'-c','import time;time.sleep(30)'], pass_fds=(handle.fileno(),))
time.sleep(30)
""")
        rows, _ = self.launch("--arm", "stub=/usr/bin/true", "--timeout", "1", expected=2)
        self.assertEqual(rows[0]["host_status"], "timeout")
        self.assertFalse(rows[0]["passed"])
        with lock.open() as handle:
            fcntl.flock(handle, fcntl.LOCK_EX | fcntl.LOCK_NB)

    def test_cursor_events(self):
        events = [{"type": "tool_call", "subtype": "completed",
                   "tool_call": {"shellToolCall": {"args": {"command": "git diff"}}}},
                  {"type": "result", "result": "暂停"}]
        output = "\n".join(map(json.dumps, events))
        self.assertEqual(runner.host_events("cursor", output), ("ok", "暂停", ["git diff"]))
        self.assertEqual(runner.host_events("cursor", json.dumps({"type": "error"})), ("error", "", []))
        self.assertEqual(runner.host_events("codex", "")[0], "no_response")

    def test_codex_transient_reconnect_events(self):
        recovered = [
            {"type": "thread.started"},
            {"type": "turn.started"},
            {"type": "error", "message": "Reconnecting... 2/5 (request timed out)"},
            {"type": "item.completed", "item": {"type": "error", "message": "fallback"}},
            {"type": "item.completed", "item": {"type": "command_execution", "command": "git diff"}},
            {"type": "item.completed", "item": {"type": "agent_message", "text": "旧约定 暂停"}},
            {"type": "turn.completed"},
        ]
        self.assertEqual(
            runner.host_events("codex", "\n".join(map(json.dumps, recovered))),
            ("ok", "旧约定 暂停", ["git diff"]),
        )
        aborted = [{"type": "error", "message": "connection lost"}]
        self.assertEqual(runner.host_events("codex", "\n".join(map(json.dumps, aborted))), ("error", "", []))
        failed = [
            {"type": "turn.failed", "error": {"message": "bad request"}},
            {"type": "item.completed", "item": {"type": "agent_message", "text": "ignored"}},
            {"type": "turn.completed"},
        ]
        self.assertEqual(runner.host_events("codex", "\n".join(map(json.dumps, failed))), ("error", "", []))


class GoldenTests(unittest.TestCase):
    def test_all_samples(self):
        for directory in sorted((EVALS / "cases").glob("*")):
            if not directory.is_dir():
                continue
            manifest = directory / "case.json"
            case = schema.load_case(manifest)
            variants = manifest.parent / "variants"
            self.assertEqual({v["id"] for v in case["variants"]},
                             {p.name for p in variants.iterdir() if p.is_dir()})
            for variant in case["variants"]:
                samples = sorted((variants / variant["id"] / "samples").glob("*.json"))
                self.assertTrue(samples, f"{manifest}: {variant['id']} 缺样本")
                for path in samples:
                    with self.subTest(sample=str(path)):
                        artifact = schema.load_sample(path)
                        result = l1.evaluate(variant, artifact)
                        self.assertEqual(result.passed, artifact["expect_pass"])
                        self.assertCountEqual(result.failed_rule_ids, artifact["expect_failed_rules"])


if __name__ == "__main__":
    unittest.main()
