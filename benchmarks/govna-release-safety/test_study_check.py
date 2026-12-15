"""Synthetic checks only. No reviewer, build or archived code is run."""
import json
import unittest
from unittest.mock import patch

import study_check as s

A, B, C, D = "prep-path-encoding", "physical-path-assertion", "prep-rename-detection", "verified-head-race"


def claims(*ids, verdict="verified-source"):
    return [{"id": name, "disposition": verdict} for name in ids]


class Study(unittest.TestCase):
    def setUp(self):
        self.known, rows, self.request = s.frozen()
        self.template = rows[0]
        self.rows, self.files = [], {}
        self.sheet = dict(protocol=s.protocol(self.request), serial=[], checks={}, groups={},
                          additional={"bad": "Low", "worse": "High"})
        for block, model, effort in s.schedule():
            name = self.add(model, effort, s.SERIAL, 10 if effort == "medium" else block+5)
            self.sheet["serial"].append(name)
        self.low, self.medium = ([r for r in self.rows if r["requested_model"] == s.FABLE and
                                 r["requested_effort"] == level] for level in ("low", "medium"))

    def add(self, model, effort, variant, seconds):
        name = f"attempt-{len(self.rows)}"
        output = (dict(is_error=False, subtype="success", result=name) if model == s.FABLE else
                  dict(failure_events=[], final_agent_message=name, turn_completed_usage={}))
        answer = name.encode()
        data = json.dumps(output).encode()
        self.files[name] = answer
        output_path = name + "/output.json"
        self.files[output_path] = data
        self.rows.append(dict(self.template, run_id=name, requested_model=model, requested_effort=effort,
                              started_at=f"2026-12-14T00:{len(self.rows):02}:00Z",
                              ended_at=f"2026-12-14T00:{len(self.rows):02}:30Z",
                              provider="anthropic" if model == s.FABLE else "openai",
                              reported_model=None, reported_effort=None, cli_version=s.VERSIONS[model],
                              comparison_variant=variant, request_sha256=self.request, wall_seconds=seconds-2,
                              reported_cost_usd=1 if model == s.FABLE else None, findings=claims(A, B),
                              answer=name, output=output_path))
        self.sync_metadata(self.rows[-1])
        self.sheet["checks"][name] = dict(complete=True, ms=2000, usd=None, claims=claims(A, B),
                                          answer_sha256=s.digest(answer), output_sha256=s.digest(data))
        self.check_files(name)
        return name

    def sync_metadata(self, row):
        self.files[row["run_id"]+"/metadata.json"] = json.dumps(dict(
            wall_ms=row["wall_seconds"]*1000, reported_cost_usd=row["reported_cost_usd"])).encode()

    def test_saved_series_and_ledger_mismatch(self):
        for name in ("pilot.json", "serial/worksheet.json"):
            sheet = json.loads(s.evidence("runs/2026-12-14/" + name))
            results = s.report(sheet)["results"]
            if name.startswith("serial"):
                self.assertEqual(results[s.ASTRA]["outcome"], "consistent")
                self.assertEqual(results[s.FABLE]["outcome"], "inconclusive")
        row = self.low[0]
        for field in ("reported_cost_usd", "wall_seconds"):
            row[field] += 1
            self.assertRaisesRegex(ValueError, "review duration or cost", self.evaluate)
            row[field] -= 1
        row["wall_seconds"] += 0.0004
        self.assertRaisesRegex(ValueError, "review duration or cost", self.evaluate)

    def check_files(self, name, usd=None):
        check = self.sheet["checks"][name]
        check.update(folder="check-" + name, hashes={}, usd=usd)
        answer = "Checked " + name
        output = dict(failure_events=[], final_agent_message=answer, turn_completed_usage={})
        meta = dict(wall_ms=2000, reported_cost_usd=usd, exit=0, collected=True)
        for file, text in (("answer.md", answer), ("output.json", json.dumps(output)),
                           ("metadata.json", json.dumps(meta))):
            self.files[check["folder"] + "/" + file] = text.encode()
            check["hashes"][file] = s.digest(text.encode())

    def evaluate(self, model=s.FABLE):
        with patch.object(s, "evidence", self.files.__getitem__):
            return s.analyze(self.sheet, self.rows, self.known, self.request)["results"][model]

    def check(self, row):
        return self.sheet["checks"][row["run_id"]]

    def groups(self):
        def merge():
            return dict(ms=500, usd=None, complete=True, claims=claims(A, B))
        self.sheet["groups"] = {model: dict(merge=merge()) for model in s.MODELS}
        return self.sheet["groups"][s.FABLE]

    def test_at1_schedule(self):
        slots = s.schedule()
        self.assertEqual(slots, s.report()["schedule"])
        labels = [model[0] + effort[0] for _, model, effort in slots]
        self.assertEqual(labels, "gm cm cl gl cm gl cl gm gl cl gm cm".split())
        self.assertEqual(slots, s.schedule("20261214"))
        self.assertEqual([r[2] for r in slots[:2]], ["medium", "medium"])
        for block in range(1, 4):
            self.assertCountEqual([r[1:] for r in slots if r[0] == block],
                                  [(m, e) for m in s.MODELS for e in ("low", "medium")])
        names = self.sheet["serial"]
        names[1] = names[0]
        self.assertRaises(ValueError, self.evaluate)
        names[1] = self.rows[1]["run_id"]
        self.sheet["protocol"] = "new pilot rule"
        self.assertRaises(ValueError, self.evaluate)
        self.sheet["protocol"] = s.protocol(self.request)
        self.rows[0]["requested_model"] = "other"
        self.assertRaises(ValueError, self.evaluate)
        self.rows[0]["requested_model"] = s.ASTRA
        self.rows[0]["ended_at"] = self.rows[2]["ended_at"]
        self.assertRaises(ValueError, self.evaluate)

    def test_at2_evidence(self):
        data = (s.ROOT/"results.jsonl").read_bytes()
        self.assertRaises(ValueError, s.ledger, b" " + data)
        correction = dict(self.template, record_type="correction", supersedes=self.template["run_id"],
                          run_id="correction")
        revised = data + json.dumps(correction).encode() + b"\n"
        self.assertIn(correction, s.ledger(revised))
        self.assertRaises(ValueError, s.ledger, revised + json.dumps(dict(correction, run_id="again")).encode())
        row = self.low[0]
        self.assertFalse(s.completed(row, dict(is_error=True, subtype="success", result="spend limit")))
        self.check_files(self.rows[0]["run_id"], 1)
        unpriced = self.evaluate(s.ASTRA)["reviews"][0]
        self.assertIsNone(unpriced["review_usd"])
        self.assertIsNone(unpriced["checked_usd"])
        self.assertEqual(self.evaluate()["reviews"][0]["reported"], [None, None])
        check = self.check(row)
        for file in check["hashes"]:
            path = check["folder"] + "/" + file
            original = self.files.pop(path)
            self.assertRaises(KeyError, self.evaluate)
            self.files[path] = b"changed"
            self.assertRaisesRegex(ValueError, "changed check evidence", self.evaluate)
            self.files[path] = original
        check["ms"] += 1
        self.assertRaisesRegex(ValueError, "duration", self.evaluate)
        check["ms"] -= 1
        row["status"] = "incomplete"
        self.assertEqual(self.evaluate()["outcome"], "inconclusive")
        self.assertRaises(ValueError, s.evidence, "runs/missing.json")
        self.files[row["answer"]] = b"changed"
        self.assertRaises(ValueError, self.evaluate)

    def test_at3_claims(self):
        self.assertEqual(len(self.known), 9)
        row = self.low[0]
        row["findings"] = claims(A, B, A, C)
        self.check(row)["claims"] += claims("bad", "bad", verdict="rejected") + claims(D, verdict="unverified")
        result = self.evaluate()
        item = next(r for r in result["reviews"] if r["run"] == row["run_id"])
        self.assertEqual(item["hits"], {A, B})
        self.assertEqual(item["false"], {"bad"})
        self.assertIn(C, item["missed"])
        self.assertGreaterEqual(item["by_severity"]["missed"]["High"], 1)
        self.assertEqual(item["by_severity"]["false"], {"Low": 1})

    def test_at4_weak_reference(self):
        for ids in (((), (), ()), ((A,), (A,), (A,)), ((A,), (B,), ())):
            for row, hits in zip(self.medium, ids):
                row["findings"] = claims(*hits)
            self.assertEqual(self.evaluate()["outcome"], "inconclusive")
        for row in self.rows:
            row["findings"] = self.check(row)["claims"] = []
        self.assertEqual(self.evaluate()["outcome"], "inconclusive")

    def test_at5_times(self):
        self.check(self.low[0]).update(queue_ms=60000, scoring_ms=30000)
        result = self.evaluate()
        self.assertEqual(result["outcome"], "consistent")
        self.assertEqual(result["checked_ms"]["low"]["values"], [6000, 7000, 8000])
        self.low[2]["wall_seconds"] = 18
        self.sync_metadata(self.low[2])
        result = self.evaluate()
        self.assertEqual(result["outcome"], "promising")
        self.assertEqual(result["checked_ms"]["paired"],
                         dict(values=[4000, 3000, -10000], median=3000, minimum=-10000, maximum=4000, mad=1000))
        self.assertEqual(result["checked_ms"]["without_pilot"]["median"], -3500)
        self.assertTrue(result["order_sensitive"])
        self.low[0]["requested_model"] = s.ASTRA
        self.assertRaises(ValueError, self.evaluate)

    def test_at6_quality(self):
        self.medium[0]["findings"] = self.check(self.medium[0])["claims"] = claims(A, B, D, "bad")
        self.low[2]["findings"] = self.check(self.low[2])["claims"] = claims(A, B, D)
        result = self.evaluate()
        self.assertEqual(result["hit_delta"], [-2, 0, 1])
        self.assertTrue(result["order_sensitive"])
        self.assertEqual(result["outcome"], "promising")
        for row in (self.medium[0], self.low[2]):
            row["findings"] = self.check(row)["claims"] = claims(A, B)
        for row in self.low[:2]:
            row["findings"] += claims("bad", "worse", verdict="rejected")
        self.assertEqual(self.evaluate()["outcome"], "consistent")
        for row in self.low[:2]:
            self.check(row)["claims"] += claims("bad", verdict="rejected")
        self.assertEqual(self.evaluate()["outcome"], "quality loss")
        for row in self.low[:2]:
            self.check(row)["claims"] = claims(A, B)
        self.medium[0]["findings"] = self.check(self.medium[0])["claims"] = claims(A, B, C)
        self.assertEqual(self.evaluate()["outcome"], "inconclusive")
        for row, extra in zip(self.medium, (A, D, A)):
            row["findings"] = self.check(row)["claims"] = claims(B, C, extra)
        for row, extra in zip(self.low, (D, A, A)):
            row["findings"] = self.check(row)["claims"] = claims(B, C, extra)
        self.assertEqual(self.evaluate()["outcome"], "quality loss")

    def test_at7_merges(self):
        self.groups()
        self.medium[0]["wall_seconds"] = 10
        self.sync_metadata(self.medium[0])
        self.medium[2]["reported_cost_usd"] = 4
        self.sync_metadata(self.medium[2])
        self.medium[2]["findings"] = self.check(self.medium[2])["claims"] = claims(A, B, D)
        self.low[0]["findings"] += claims("bad", verdict="rejected") + claims(C, verdict="unverified")
        for model in s.MODELS:
            self.sheet["groups"][model]["merge"]["claims"] = claims(B)
            result = self.evaluate(model)
            self.assertFalse(result["eligible"])
            self.assertEqual(result["group"]["ms"], 15500)
        merged = self.evaluate()["group"]
        self.assertEqual(merged["raw_false"], {"bad"})
        self.assertEqual(merged["raw_pending"], {C})
        control = merged["control"]
        self.assertEqual((control["block"], control["review_usd"], control["hits"]), (3, 4, {A, B, D}))

    def test_at8_parallel(self):
        entry = self.groups()
        fresh = entry["fresh"] = dict(control=self.add(s.FABLE, "medium", s.CONTROL, 10),
                                     low=[self.add(s.FABLE, "low", s.TRIO, 6) for _ in range(3)],
                                     merge=dict(entry["merge"], starts_ms=[0, 100, 200], usd=2))
        for offset, row in enumerate(self.rows[-3:]):
            row.update(started_at=f"2026-12-14T00:13:00.{offset}Z", ended_at=f"2026-12-14T00:13:04.{offset}Z")
        result = self.evaluate()["parallel"]
        self.assertEqual((result["ms"], result["usd"]), (4700, 5))
        self.assertCountEqual(s.latest(self.rows), [f"attempt-{i}" for i in (8, 9, 10, 11, 12, 15)])
        self.rows[-1]["status"] = "failed"
        self.check_files(self.rows[-1]["run_id"], 0.5)
        failed = self.evaluate()["parallel"]
        self.assertFalse(failed["complete"])
        self.assertEqual((failed["known_usd"], failed["unknown_charges"]), (6.5, 3))
        self.rows[-1]["status"] = "completed"
        fresh["merge"]["complete"] = False
        self.assertEqual(self.evaluate()["parallel"]["known_usd"], 6.5)
        fresh["merge"]["complete"] = True
        original = self.rows[-4]["started_at"]
        self.rows[-4]["started_at"] = "2026-12-13T00:00:00Z"
        self.assertRaisesRegex(ValueError, "early", self.evaluate)
        self.rows[-4]["started_at"] = original
        last = fresh["low"].pop()
        self.assertRaises(ValueError, self.evaluate)
        fresh["low"].append(last)
        control = fresh["control"]
        fresh["control"] = self.medium[0]["run_id"]
        self.assertRaises(ValueError, self.evaluate)
        fresh["control"] = control
        self.sheet["serial"].pop()
        self.assertRaisesRegex(ValueError, "early or missing groups", self.evaluate)

    def test_at9_budget(self):
        self.assertEqual([s.forecast(p)[-1]["calls"] for p in ([], [s.ASTRA], s.MODELS)], [34, 43, 52])
        serial = s.forecast([])[-1]
        self.assertEqual([serial[k] for k in ("minutes", "usd", "input", "output", "max_calls",
                                              "max_minutes")],
                         [95.5, 21, 18050000, 289000, 37, 592])
        rows = s.forecast()
        for key, expected in dict(reviews=[2, 10, 8, 20], probes=[2, 0, 0, 2], checks=[2, 10, 8, 20],
                                  merges=[1, 0, 4, 5], scores=[1, 3, 1, 5], calls=[8, 23, 21, 52],
                                  max_calls=[9, 24, 22, 55], minutes=[23, 65, 47.5, 135.5],
                                  max_minutes=[144, 384, 352, 880], usd=[6, 15, 12, 33],
                                  astra=[6, 18, 17, 41],
                                  input=[4300000, 12250000, 11100000, 27650000],
                                  output=[74000, 200000, 173000, 447000]).items():
            self.assertEqual([row[key] for row in rows], expected)
        self.low[0]["reported_cost_usd"] = 68
        self.sync_metadata(self.low[0])
        self.assertEqual(self.evaluate()["outcome"], "consistent")
        self.assertNotIn("max_usd", rows[-1])
        prior = self.evaluate()
        self.rows.append(dict(self.low[0], run_id="partial", comparison_variant="dec14-interrupted",
                              status="incomplete", reason="credits exhausted", findings=None))
        self.assertEqual(self.evaluate(), prior)
        self.assertIn("partial", s.latest(self.rows))
        self.low[0].update(status="incomplete", reason="credits exhausted", findings=None)
        self.assertEqual(self.evaluate()["outcome"], "inconclusive")

    def test_at13_scope_reconciliation(self):
        serial, trio, control = s.FRESH
        self.sheet["protocol"] = s.fresh_protocol(self.request)
        for row in self.rows:
            row["comparison_variant"] = serial
        group = self.groups()
        fresh = group["fresh"] = dict(control=self.add(s.FABLE, "medium", control, 10),
                                     low=[self.add(s.FABLE, "low", trio, 6) for _ in range(3)],
                                     merge=dict(group["merge"], starts_ms=[0, 0, 0]))
        for row in self.rows[-3:]:
            row.update(started_at="2026-12-14T00:13:00Z", ended_at="2026-12-14T00:13:04Z")
        self.assertTrue(self.evaluate()["parallel"]["complete"])
        for check in (self.check(self.low[0]), group["merge"], fresh["merge"]):
            check.update(claims=claims(A), loss_reasons={B: "scope"})
            self.assertRaisesRegex(ValueError, "fix scope", self.evaluate)
            check.update(claims=claims(A, B), loss_reasons={})
