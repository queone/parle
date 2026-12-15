"""Offline launcher tests. Real provider programs are never executed."""
import importlib.util
import io
import json
import os
import runpy
import signal
import sys
import tempfile
import threading
import time
import unittest
from contextlib import ExitStack, redirect_stdout
from importlib.machinery import SourceFileLoader
from pathlib import Path
from unittest.mock import patch

import study_check as study

loader = SourceFileLoader("stage", str(study.ROOT / "run-stage"))
stage = importlib.util.module_from_spec(importlib.util.spec_from_loader(loader.name, loader))
loader.exec_module(stage)
A, F = study.ASTRA, study.FABLE


class Launcher(unittest.TestCase):
    def setUp(self):
        stack = ExitStack()
        self.addCleanup(stack.close)
        self.root = Path(stack.enter_context(tempfile.TemporaryDirectory())).resolve()
        stack.enter_context(redirect_stdout(io.StringIO()))
        stack.enter_context(patch.object(stage, "STATE", self.root))
        stack.enter_context(patch.dict(os.environ, CODEX_HOME=str(self.root / "codex")))
        self.logs = self.root / "codex/archived_sessions"
        self.logs.mkdir(parents=True)
        stack.enter_context(patch.object(stage, "SELECTION", self.root / "selection.json"))
        stack.enter_context(patch.object(stage, "confirm"))
        stack.enter_context(patch.object(stage, "quiet"))
        self.args = stack.enter_context(patch.object(stage, "arguments", wraps=stage.arguments))
        self.binary = stack.enter_context(patch.object(stage.subprocess, "check_output"))
        self.archive = stack.enter_context(patch.object(stage.subprocess, "run"))
        self.request = (stage.FIXTURE / "request.txt").read_bytes().replace(b"<fixture-root>", b"reviewed")

    def test_only_named_stages(self):
        for args in ([], ["pilot"], ["serial", "groups"], ["groups", "-m", "other"], ["sh"]):
            self.assertRaises(ValueError, stage.main, args)
        self.assertRaisesRegex(ValueError, "serial incomplete", stage.groups, self.request)
        self.args.assert_not_called()

    def test_profiles_and_pins(self):
        self.assertEqual(stage.BINS[F][0].name, study.VERSIONS[F])
        binary = self.root / "bin/tool"
        binary.parent.mkdir()
        binary.write_bytes(b"stand-in")
        link = binary.parent / "current"
        link.symlink_to(binary)
        work = self.root / "scratch"
        with patch.dict(stage.BINS, {m: (link, study.digest(binary.read_bytes())) for m in (A, F)}), \
                patch.object(stage.tempfile, "gettempdir", return_value="/var/tmp"), \
                patch.object(stage, "HOME", self.root / "home"), \
                patch.object(stage, "STATE", self.root / "private"):
            self.binary.return_value = study.VERSIONS[F]
            args = stage.arguments(F, "low", work, self.root)
            self.assertIn("--restricted", args)
            self.assertIn("--no-session-persistence", args)
            self.assertEqual(args[args.index("--tools")+1], "Read,Grep,Glob")
            self.assertEqual(args[-4:], ["--model", F, "--effort", "low"])
            self.binary.return_value = study.VERSIONS[A]
            args = stage.arguments(A, "medium", work, self.root)
            self.assertEqual(args[0], binary)
            self.assertIn("--ignore-user-config", args)
            self.assertIn('model_reasoning_effort="medium"', args)
            fs = next(a for a in args if "filesystem=" in str(a))
            self.assertIn(f'"{work}"="read"', fs)
            for path in (stage.ROOT.parents[1], stage.STATE, stage.HOME, "/private/tmp"):
                self.assertIn(f'"{path}"="deny"', fs)
            self.assertNotIn('"write"', fs)
            self.binary.return_value = "0.0"
            self.assertRaises(ValueError, stage.arguments, A, "medium", work, self.root)
            self.binary.return_value = study.VERSIONS[A]
            binary.write_bytes(b"changed")
            self.assertRaises(ValueError, stage.arguments, A, "medium", work, self.root)

    def stand_in(self, body):
        self.args.side_effect = lambda *_: [sys.executable, "-ISB", "-c", body]

    def test_session_and_recovery(self):
        (self.logs / ("rollout-test-" + "a"*36 + ".jsonl")).write_text('{"type":"session_meta"}')
        self.stand_in("""import json,sys,os
assert sys.stdin.buffer.read().startswith(b'Review request')
assert os.path.isfile('reviewed/build.sh') and os.path.isfile('tracked.patch')
print(json.dumps(dict(type='thread.started',thread_id='a'*36)))
print(json.dumps(dict(type='item.completed',item=dict(type='agent_message',text='retained'))))
print(json.dumps(dict(type='turn.completed',usage={'input_tokens':5})))""")
        for name in ("one", "two"):
            self.assertEqual(stage.call(name, self.request), "retained")
        paths = [call.args[2] for call in self.args.call_args_list]
        self.assertNotEqual(*paths)
        self.assertFalse(any(p.exists() for p in paths))
        self.assertEqual(self.archive.call_count, 2)
        self.assertEqual(self.archive.call_args.args[0], [sys.executable, "archive", "a"*36])
        self.assertEqual(stage.call("one", self.request), "retained")
        self.assertEqual(self.args.call_count, 2)
        self.assertRaises(ValueError, stage.call, "one", b"different")
        (self.root / "one/0000/stdout").write_bytes(b"bad")
        self.assertRaises(ValueError, stage.call, "one", self.request)

    def test_credit_interrupt_and_error(self):
        self.stand_in("""import json
print(json.dumps(dict(subtype='success', is_error=True, result='out of credits',
                      total_cost_usd=8.5, usage={'input_tokens':100})))""")
        self.assertRaisesRegex(ValueError, "credit", stage.call, "slot-1", self.request, F)
        first = self.root / "slot-1/0000/receipt.json"
        original = first.read_bytes()
        self.assertEqual(json.loads(original)["reported_cost_usd"], 8.5)
        self.stand_in("""import json
print(json.dumps(dict(subtype='success', is_error=False, result='ok')))""")
        self.assertEqual(stage.call("slot-1", self.request, F), "ok")
        self.assertEqual(first.read_bytes(), original)
        self.assertTrue((self.root / "slot-1/0001/receipt.json").exists())
        self.stand_in("open('sample', 'w').close()")
        self.assertRaisesRegex(ValueError, "isolation", stage.call, "bad", self.request, F)
        self.assertRaisesRegex(ValueError, "no replay", stage.call, "bad", self.request, F)

    def test_timeout(self):
        self.stand_in("""import subprocess, sys, time
child = subprocess.Popen([sys.executable, '-ISB', '-c', 'import time; time.sleep(4)'])
print(child.pid, flush=True)
time.sleep(4)""")
        with patch.object(stage, "TIMEOUT", 0.8):
            self.assertRaises(TimeoutError, stage.call, "timeout", self.request, F)
        self.assertFalse(self.args.call_args.args[2].exists())
        self.assertTrue((self.root / "timeout/0000/receipt.json").is_file())
        child = int((self.root / "timeout/0000/stdout").read_text())
        for _ in range(50):
            try:
                os.kill(child, 0)
            except ProcessLookupError:
                break
            time.sleep(0.02)
        else:
            self.fail("descendant survived timeout")

    def test_completed_credit_warning(self):
        self.stand_in("""import json,sys
print('approaching usage limit', file=sys.stderr)
print(json.dumps(dict(subtype='success', is_error=False, result='ok')))""")
        for _ in range(2):
            self.assertEqual(stage.call("warning", self.request, F), "ok")
        self.assertEqual(self.args.call_count, 1)
        self.stand_in("""import sys
print('approaching usage limit; configuration error', file=sys.stderr)
sys.exit(1)""")
        with self.assertRaises(ValueError):
            stage.call("other-error", self.request, F)
        self.assertRaisesRegex(ValueError, "no replay", stage.call, "other-error", self.request, F)

    def test_early_limit(self):
        self.stand_in("import sys; print('out of credits', file=sys.stderr); sys.exit(1)")
        self.assertRaisesRegex(ValueError, "credit", stage.call, "empty", self.request, F)
        self.assertEqual(json.loads((self.root / "empty/0000/receipt.json").read_bytes())["status"],
                         "interrupted")
        self.stand_in("""import json,sys
print(json.dumps(dict(type='error',message='Usage limit reached')))
sys.exit(1)""")
        self.assertRaisesRegex(ValueError, "credit", stage.call, "early", self.request)
        self.archive.assert_not_called()
        receipt = json.loads((self.root / "early/0000/receipt.json").read_bytes())
        self.assertTrue(receipt["cleaned"])
        self.assertEqual(receipt["status"], "interrupted")

    def test_truncated_events_and_input(self):
        thread = "a"*36
        raw = json.dumps(dict(type="thread.started", thread_id=thread)).encode() + b'\n{"type":'
        self.assertRaisesRegex(ValueError, "archive missing", stage.archive, raw, {}, sys.executable)
        self.assertEqual(self.archive.call_args.args[0][1:], ["archive", thread])
        self.stand_in("""import os,json
os.close(0)
print(json.dumps(dict(subtype='success', is_error=False, result='ok')))""")
        self.assertRaisesRegex(ValueError, "incomplete request", stage.call, "broken", b"x"*2000000, F)

    def test_interrupt_all_workers(self):
        self.stand_in("import time; time.sleep(20)")
        barrier = threading.Barrier(3, timeout=5)
        start = stage.subprocess.Popen
        procs = []

        def launch(*args, **kwargs):
            child = start(*args, **kwargs)
            procs.append(child)
            barrier.wait()
            stage.STOP.set()
            return child

        with patch.object(stage, "STOP", threading.Event()), patch.object(stage.subprocess, "Popen", launch):
            with stage.ThreadPoolExecutor(3) as pool:
                jobs = [pool.submit(stage.call, str(i), self.request, F) for i in range(3)]
                for job in jobs:
                    self.assertRaises(InterruptedError, job.result)
        self.assertTrue(all(p.returncode == -stage.signal.SIGKILL for p in procs))
        self.assertEqual(len(list(self.root.glob("*/0000/receipt.json"))), 3)

    def test_signals_and_prelaunch_resume(self):
        for sig in (signal.SIGTERM, signal.SIGHUP, signal.SIGINT):
            self.addCleanup(signal.signal, sig, signal.getsignal(sig))
        with patch.object(sys, "argv", ["run-stage", "--version"]):
            namespace = runpy.run_path(str(study.ROOT / "run-stage"), run_name="__main__")
        for sig in (signal.SIGTERM, signal.SIGHUP, signal.SIGINT):
            namespace["STOP"].clear()
            with patch("builtins.input", side_effect=lambda _: signal.raise_signal(sig)):
                self.assertRaises(InterruptedError, namespace["confirm"], "waiting")
            self.assertTrue(namespace["STOP"].is_set())
        with patch.object(stage, "STOP", namespace["STOP"]):
            self.stand_in("""import json
print(json.dumps(dict(subtype='success', is_error=False, result='ok')))""")
            self.assertRaises(InterruptedError, stage.call, "cancelled", self.request, F)
            stage.STOP.clear()
            self.assertEqual(stage.call("cancelled", self.request, F), "ok")

    def test_verbatim_blind_and_scope(self):
        answer = (study.ROOT / "runs/2026-12-14/fable-review/answer.md").read_text()
        blinded = stage.blind("labels", {"original": answer})
        self.assertEqual(blinded, stage.blind("labels", {"original": answer}))
        self.assertNotIn("original", blinded)
        for task in (stage.CHECK, stage.MERGE, stage.SCORE):
            msg = stage.packet(task, blinded).decode()
            self.assertIn("Retain verified defects", msg)
            self.assertEqual(list(json.loads(msg.splitlines()[-1]).values()), [answer])
        self.assertIn("is caught indirectly", answer)
        self.assertRaises(ValueError, stage.packet, stage.CHECK, {"id": "I am Claude"})
        defect = dict(id="unborn-retry-file-list", disposition="verified-source")
        for label in ("a318", "f18a"):
            raw = [dict(defect, source=label)]
            hit = dict(complete=True, **study.scores(raw, raw, {defect["id"]: "Low"}))
            self.assertEqual(study.reconcile(hit, {})["hits"], {defect["id"]})
            loss = dict(complete=True, **study.scores(raw, [], {defect["id"]: "Low"}))
            self.assertRaises(ValueError, study.reconcile, loss, {"loss_reasons": {defect["id"]: "scope"}})
            self.assertFalse(study.reconcile(loss, {"loss_reasons": {defect["id"]: "omitted"}})["hits"])

    def test_pilot_is_separate(self):
        sheet = json.loads((study.ROOT / "runs/2026-12-14/pilot.json").read_bytes())
        original = study.report(sheet)
        self.assertEqual([len(original["results"][m]["reviews"][0]["hits"]) for m in (A, F)], [4, 1])
        sheet["protocol"] = study.fresh_protocol(study.digest(self.request))
        self.assertRaisesRegex(ValueError, "wrong review slot", study.report, sheet)
        with patch.object(study, "__file__", str(study.ROOT / "README.md")):
            self.assertNotEqual(sheet["protocol"], study.fresh_protocol(study.digest(self.request)))
            self.assertEqual(original, study.report(json.loads(
                (study.ROOT / "runs/2026-12-14/pilot.json").read_bytes())))

    def test_stage_boundaries(self):
        jobs = []
        barrier = threading.Barrier(3, timeout=3)

        def fake(name, request, model=A, effort="medium"):
            jobs.append((name, model, effort))
            if name.startswith("parallel-"):
                barrier.wait()
            if name.startswith(("slot-", "parallel-", "control-")):
                self.assertEqual(request, self.request)
            else:
                self.assertEqual((model, effort), (A, "medium"))
                self.assertEqual(b"Private scoring key" in request, False)
                self.assertEqual(b"unborn-retry-file-list" in request, name.startswith("score-"))
            return "The claim is certain."

        with patch.object(stage, "call", side_effect=fake):
            stage.serial(self.request)
            stage.serial(self.request)
            self.assertEqual(len(jobs), 28)
            self.assertEqual([(m, e) for n, m, e in jobs if n.startswith("slot-")],
                             [(m, e) for _, m, e in study.schedule()])
            self.assertEqual(sum(n.startswith("score-") for n, _, _ in jobs), 4)
            (self.root / "selection.json").write_text(json.dumps(
                dict(protocol=study.fresh_protocol(study.digest(self.request)))))
            selected = {A: {"eligible": True}, F: {"eligible": False}}
            with patch.object(study, "report", return_value={"results": selected}), \
                    patch.object(stage.secrets.SystemRandom, "shuffle", side_effect=lambda x: x.reverse()):
                stage.groups(self.request)
                stage.groups(self.request)
                order = json.loads((self.root / f"order-{A}.json").read_bytes())
                self.assertEqual(len(order), 4)
                self.assertEqual([n for n, _, _ in jobs if n.startswith("check-")][-4:],
                                 ["check-" + label for label in order.values()])
                (self.root / "groups.done").unlink()
                for i in range(3):
                    attempt = self.root / f"parallel-{A}-{i}/0000"
                    attempt.mkdir(parents=True)
                    if i != 2:
                        (attempt / "receipt.json").write_text('{"status":"completed"}')
                self.assertRaisesRegex(ValueError, "partial parallel", stage.groups, self.request)
            self.assertEqual([m for n,m,e in jobs if n.startswith("parallel-")], [A]*3)
            self.assertEqual([m for n,m,e in jobs if n.startswith("control-")], [A])
            self.assertEqual(len(set(n for n, _, _ in jobs if n.startswith("merge-"))), 2)
            self.assertEqual(sum(n == "score-groups" for n, _, _ in jobs), 1)
