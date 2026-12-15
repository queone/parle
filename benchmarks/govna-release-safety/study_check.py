"""Offline arithmetic for the December 14 frozen review. Never runs a reviewer."""
import hashlib
import json
import math
import re
from collections import Counter
from datetime import datetime
from pathlib import Path
from statistics import median

ROOT = Path(__file__).resolve().parent
FABLE, ASTRA = MODELS = ("claude-fable-5-2", "gpt-6.3-astra")
VERSIONS = {FABLE: "2.1.346", ASTRA: "0.177.4"}
SEED = "20261214"
SERIAL, TRIO, CONTROL = ("dec14-serial", "dec14-parallel", "dec14-control")
FRESH = ("ac35-v2-serial", "ac35-v2-parallel", "ac35-v2-control")
MANIFEST = "8cd1b075084321c331bc8c79d67a1b2346422db6aabf461e3885bb04dbfffb4f"
HISTORY = "6e05cb8cdab070cd08323338cf894f4130c0c5c97be9439c70f36756e0cc2def"
KEY = "cc3248736c3df22219c3770c2df08c0457a46e22c07a2561fec8c2ed627e41c9"


def require(ok, reason):
    if not ok:
        raise ValueError(reason)


def digest(data):
    return hashlib.sha256(data).hexdigest()


def schedule(seed=SEED):
    slots = []
    for block in range(1, 4):
        pairs = [(model, effort) for model in MODELS for effort in ("medium", "low")]
        pairs.sort(key=lambda p: digest(f"{seed}/{block}/{p[0]}/{p[1]}".encode()))
        if block == 1:
            pairs.sort(key=lambda p: p[1] == "low")
        slots.extend((block, *pair) for pair in pairs)
    return slots


def forecast(parallel=MODELS):
    """Each row includes one optional Astra dispute in the caps only."""
    require(len(set(parallel)) == len(parallel) and set(parallel) <= set(MODELS), "groups")
    n = len(parallel)
    stages = []
    for reviews, probes, merges, scores, fable in (
        (2, 2, 1, 1, 2), (10, 0, 0, 3, 5), (4*n, 0, 2+n, 1, 4*int(FABLE in parallel))
    ):
        calls = 2 * reviews + probes + merges + scores
        astra = calls - fable
        stages.append(dict(reviews=reviews, probes=probes, checks=reviews, merges=merges,
                           scores=scores, calls=calls, fable=fable, astra=astra,
                           input=650000*fable + 500000*astra, output=22000*fable + 5000*astra,
                           minutes=3.5*fable + 2*astra + calls/2, usd=3*fable,
                           max_calls=calls+1, max_minutes=16*(calls+1)))
    stages[-1]["minutes"] -= (7 if FABLE in parallel else 0) + (4 if ASTRA in parallel else 0)
    return stages + [{k: sum(row[k] for row in stages) for k in stages[0]}]


def evidence(path):
    file = (ROOT / path).resolve()
    require(file.is_relative_to(ROOT / "runs") and file.is_file() and file.stat().st_size, path)
    return file.read_bytes()


def ledger(data):
    lines = data.splitlines(keepends=True)
    require(digest(b"".join(lines[:11])) == HISTORY, "historical records changed")
    active, seen = {}, set()
    for line in lines:
        row = json.loads(line)
        name, target = row["run_id"], row["supersedes"]
        require(name and name not in seen and row["schema_version"] == 1, "record identity")
        seen.add(name)
        if row["record_type"] == "correction":
            require(target in active, "superseded or unknown record")
            del active[target]
        else:
            require(row["record_type"] == "run" and target is None, "unexpected record")
        active[name] = row
    return list(active.values())


def latest(rows):
    selected = {}
    for row in rows:
        key = (row["benchmark_id"], row["fixture_tree_sha256"], row["comparison_variant"],
               row["reported_model"] or row["requested_model"], row["requested_effort"])
        dates = [datetime.fromisoformat(row[k]) for k in ("ended_at", "started_at")]
        require(all(d.utcoffset() is not None for d in dates) and dates[0] >= dates[1], "time")
        selected[key] = max(selected.get(key, ()), (*dates, row["run_id"]))
    return [value[-1] for value in selected.values()]


def frozen():
    fixture = ROOT / "fixture"
    data = (fixture / "manifest.json").read_bytes()
    require(digest(data) == MANIFEST, "manifest")
    manifest = json.loads(data)
    for path, expected in manifest["artifacts"].items():
        require(digest((fixture / path).read_bytes()) == expected, path)
    key = (ROOT / "known-findings.md").read_bytes()
    require(digest(key) == KEY, "scoring key")
    known = dict(re.findall(r"^\| ([a-z-]+) \| (High|Medium|Low) \|", key.decode(), re.M))
    data = (ROOT / "results.jsonl").read_bytes()
    original = ledger(b"".join(data.splitlines(keepends=True)[:11]))
    ids = {f["id"] for row in original for f in row["findings"] or []
           if f["disposition"] == "verified-source"}
    require(ids == known.keys() and len(ids) == 9, "known IDs")
    rows = ledger(data)
    for row in rows:
        require(original[0].keys() <= row.keys(), "missing version 1 fields")
        for field in ("benchmark_id", "fixture_tree_sha256", "portable_request_sha256"):
            require(row[field] == original[0][field], field)
        evidence(row["answer"])
        evidence(row["output"])
    request = (fixture / "request.txt").read_bytes().replace(b"<fixture-root>", b"reviewed")
    return known, rows, digest(request)


def completed(row, output):
    if row["status"] != "completed" or row["exit_code"] != 0:
        return False
    if row["provider"] == "anthropic":
        return (output.get("is_error") is False and output.get("subtype") == "success"
                and bool((output.get("result") or "").strip()))
    return (output.get("failure_events") == [] and output.get("turn_completed_usage") is not None
            and bool((output.get("final_agent_message") or "").strip()))


def scores(raw, checked, severity):
    def split(claims):
        groups = {"verified-source": set(), "verified-behavior": set(),
                  "rejected": set(), "unverified": set()}
        for claim in claims:
            name = claim["id"]
            require(name in severity and claim["disposition"] in groups, "unassessed claim")
            groups[claim["disposition"]].add(name)
        hits = groups["verified-source"] | groups["verified-behavior"]
        rejects, pending = groups["rejected"], groups["unverified"]
        require(not (hits & rejects or (hits | rejects) & pending), "conflicting claims")
        return hits, rejects, pending

    before, raw_false, raw_pending = split(raw)
    after, false, pending = split(checked)
    return dict(raw=before, retained=after, hits=before & after, added=after-before,
                lost=before-after, raw_false=raw_false, false=false, raw_pending=raw_pending,
                pending=pending)


def recurring(rows):
    counts = Counter(name for row in rows for name in row["hits"])
    return {name for name, count in counts.items() if count >= 2}


def stats(values):
    mid = median(values)
    return dict(values=values, median=mid, minimum=min(values), maximum=max(values),
                mad=median(abs(x-mid) for x in values))


def compare(rows, known, severity):
    result = dict(outcome="inconclusive")
    if len(rows) != 6 or any(not row["complete"] for row in rows):
        return result
    low, medium = ([r for r in rows if r["effort"] == effort] for effort in ("low", "medium"))
    require(len({r["model"] for r in rows}) == 1 and
            all([r["block"] for r in arm] == [1, 2, 3] for arm in (low, medium)), "pairing")
    for metric in ("raw_ms", "checked_ms"):
        a, b = ([r[metric] for r in arm] for arm in (low, medium))
        diff = [y-x for x, y in zip(a, b)]
        result[metric] = dict(low=stats(a), medium=stats(b), paired=stats(diff),
                              without_pilot=stats(diff[1:]))
    misses = [m["hits"]-l["hits"] for l, m in zip(low, medium)]
    extra = [len(l["false"])-len(m["false"]) for l, m in zip(low, medium)]
    losses = Counter(level for ids in misses for level in {severity[i] for i in ids})
    quality = [len(l["hits"]) - len(m["hits"]) for l, m in zip(low, medium)]
    def reversal(values, summarize):
        overall, later = summarize(values), summarize(values[1:])
        return (overall < 0 < later or overall > 0 > later or
                overall == 0 > later or overall > 0 == later)

    sensitive = (reversal(quality, sum) or reversal([-x for x in extra], sum) or
                 reversal(diff, median))
    result.update(misses=misses, extra_false=extra, hit_delta=quality, order_sensitive=sensitive)
    if len(recurring(medium) & known.keys()) < 2:
        return result
    if any(count >= 2 for count in losses.values()) or sum(x > 0 for x in extra) >= 2:
        result["outcome"] = "quality loss"
    elif (len(recurring(low) & known.keys()) < 2 or losses["High"] or
          recurring(medium) - recurring(low) or sum(extra) > 0):
        return result
    elif max(a) < min(b) and not sensitive:
        result["outcome"] = "consistent"
    elif median(diff) > 0:
        result["outcome"] = "promising"
    return result


def amount(value, limit=math.inf):
    require(type(value) in (int, float) and math.isfinite(value) and 0 <= value <= limit, "amount")
    return value


def total(values):
    return None if None in values else sum(values)


def verify_check(check):
    """Verify the files behind a completed check. Claim judgments remain manual."""
    files = {}
    for name in ("answer.md", "output.json", "metadata.json"):
        data = evidence(check["folder"] + "/" + name)
        require(digest(data) == check["hashes"][name], "changed check evidence")
        files[name] = data
    meta = json.loads(files["metadata.json"])
    output = json.loads(files["output.json"])
    require(meta["wall_ms"] == check["ms"] and meta["reported_cost_usd"] == check["usd"],
            "check duration or cost")
    require(completed(dict(provider="openai", status="completed", exit_code=meta["exit"]), output)
            and meta["collected"] is True and files["answer.md"].decode().strip() ==
            output["final_agent_message"].strip(), "incomplete check evidence")


def review(row, check, slot, variant, request, severity):
    block, model, effort = slot
    require((row["requested_model"], row["requested_effort"], row["comparison_variant"]) ==
            (model, effort, variant), "wrong review slot")
    require(row["provider"] == ("anthropic" if model == FABLE else "openai") and
            row["cli_version"] == VERSIONS[model] and row["request_sha256"] == request, "protocol")
    require(row["reported_model"] in (None, model) and row["reported_effort"] in (None, effort),
            "reported mismatch")
    output = evidence(row["output"])
    require(digest(output) == check["output_sha256"] and
            digest(evidence(row["answer"])) == check["answer_sha256"], "changed evidence")
    complete = completed(row, json.loads(output)) and check["complete"] is True
    if complete:
        verify_check(check)
    cost = row["reported_cost_usd"]
    if cost is not None:
        amount(cost)
    if check["usd"] is not None:
        amount(check["usd"])
    raw_ms = round(amount(row["wall_seconds"])*1000)
    meta = json.loads(evidence(str(Path(row["output"]).with_name("metadata.json"))))
    require(meta["wall_ms"] / 1000 == row["wall_seconds"] and meta["reported_cost_usd"] == cost,
            "review duration or cost")
    item = dict(run=row["run_id"], model=model, block=block, effort=effort, complete=complete,
                status=row["status"], reason=row["reason"],
                reported=[row["reported_model"], row["reported_effort"]], raw_ms=raw_ms,
                review_usd=cost, check_usd=check["usd"], checked_usd=total([cost, check["usd"]]))
    if complete:
        require(0 < raw_ms <= 900000 and 0 < amount(check["ms"], 900000), "timing")
        item["checked_ms"] = raw_ms + check["ms"]
        item.update(scores(row["findings"], check["claims"], severity))
    return item


def group(low, control, merge, severity, parallel):
    require(len(low) == 3 and len({r["run"] for r in low + [control]}) == 4 and
            len({r["model"] for r in low + [control]}) == 1, "group members")
    if merge["usd"] is not None:
        amount(merge["usd"])
    costs = [r["review_usd"] for r in low] + [merge["usd"]]
    checks = [r["check_usd"] for r in low]
    charges = costs + checks + [control["review_usd"], control["check_usd"]]
    result = dict(complete=False, members=low, control=control, merge_usd=merge["usd"],
                  usd=total(costs), study_checks_usd=total(checks),
                  known_usd=sum(c for c in charges if c is not None),
                  unknown_charges=charges.count(None))
    if merge["complete"] is not True or not all(r["complete"] for r in low + [control]):
        return result
    raw = [{"id": name, "disposition": verdict}
           for field, verdict in (("raw", "verified-source"), ("raw_false", "rejected"),
                                  ("raw_pending", "unverified"))
           for r in low for name in r[field]]
    result.update(scores(raw, merge["claims"], severity))
    elapsed = [r["raw_ms"] for r in low]
    start = [amount(t) for t in merge["starts_ms"]] if parallel else []
    if parallel:
        require(len(start) == 3 and min(start) == 0 and max(start) < min(
            t+d for t, d in zip(start, elapsed)), "trio did not overlap")
    span = max(t+d for t, d in zip(start, elapsed)) if parallel else sum(elapsed)
    check = amount(merge["ms"], 900000)
    require(check > 0, "merge time")
    result.update(complete=True, ms=span+check, projected_ms=max(elapsed)+check)
    return result


def check_order(active, serial, groups):
    """Verify actual launch order independently of the supplied slot labels."""
    arms = [[name] for name in serial]
    for model in (ASTRA, FABLE):
        fresh = groups.get(model, {}).get("fresh")
        if fresh:
            low, control = fresh["low"], [fresh["control"]]
            require(len(low) == 3, "missing parallel member")
            arms.extend((low, control) if model == ASTRA else (control, low))
    previous = None
    for arm in arms:
        starts = [datetime.fromisoformat(active[name]["started_at"]) for name in arm]
        ends = [datetime.fromisoformat(active[name]["ended_at"]) for name in arm]
        require(previous is None or previous <= min(starts), "early or overlapping arm")
        if len(arm) > 1 and all(active[name]["status"] == "completed" for name in arm):
            require(max(starts) < min(ends), "nonconcurrent reviews")
        previous = max(ends)


def reconcile(item, evidence):
    """Do not let permission to change code decide which defects were found."""
    if item["complete"]:
        reasons = evidence.get("loss_reasons", {})
        require(reasons.keys() == item["lost"] and
                set(reasons.values()) <= {"omitted", "factual disagreement", "unresolved"},
                "reconcile missing verified IDs independently of fix scope")
    return item


def analyze(sheet, rows, known, request):
    # Keep the completed series readable under its original tool hashes.
    archived_pins = ("d1dfe0be0405ee998bef6a9c0b96247190ee2f28b463d47c0c4e5edb5b211c7e"
                     "d4a937dd5cc05d047cbf67924f8bc25b49eaa3c6177ab85908b7eb5e93aa7e4e")
    archived_protocol = digest((protocol(request) + archived_pins).encode())
    fresh_series = sheet["protocol"] in (archived_protocol, fresh_protocol(request))
    require(fresh_series or sheet["protocol"] == protocol(request), "changed protocol")
    serial_variant, trio_variant, control_variant = FRESH if fresh_series else (SERIAL, TRIO, CONTROL)
    severity = known | sheet["additional"]
    require(not known.keys() & sheet["additional"].keys() and
            set(severity.values()) <= {"Low", "Medium", "High"}, "severity")
    active = {row["run_id"]: row for row in rows}
    used = set()

    def take(name, slot, variant):
        require(name in active and name not in used, "missing or repeated review")
        used.add(name)
        check = sheet["checks"][name]
        item = review(active[name], check, slot, variant, request, severity)
        return reconcile(item, check) if fresh_series else item

    slots = schedule()
    names = sheet["serial"]
    require(len(names) <= len(slots), "extra slots")
    serial = [take(name, slot, serial_variant) for name, slot in zip(names, slots)]
    groups = sheet["groups"]
    require(not groups or (len(serial) == 12 and set(groups) == set(MODELS)), "early or missing groups")
    check_order(active, names, groups)
    results = {}
    for model in MODELS:
        sample = [r for r in serial if r["model"] == model]
        result = results[model] = compare(sample, known, severity)
        result["reviews"] = sample
        if not groups:
            continue
        entry = groups[model]
        low = [r for r in sample if r["effort"] == "low"]
        medium = [r for r in sample if r["effort"] == "medium"]
        if not all(r["complete"] for r in sample):
            require("fresh" not in entry, "incomplete serial set")
            result["group"] = dict(complete=False, merge_usd=entry["merge"]["usd"])
            continue
        control = sorted(medium, key=lambda r: (r["checked_ms"], r["block"]))[1]
        merged = result["group"] = group(low, control, entry["merge"], severity, False)
        if fresh_series:
            reconcile(merged, entry["merge"])
        needed = recurring(medium)
        highs = {i for r in medium for i in r["hits"] if severity[i] == "High"}
        result["eligible"] = bool(merged["complete"] and len(needed & known.keys()) >= 2
                                  and (needed | highs) <= merged["hits"])
        if "fresh" in entry:
            require(result["eligible"], "failed quality gate")
            fresh = entry["fresh"]
            trio = [take(name, (0, model, "low"), trio_variant) for name in fresh["low"]]
            ref = take(fresh["control"], (0, model, "medium"), control_variant)
            result["parallel"] = group(trio, ref, fresh["merge"], severity, True)
            if fresh_series:
                reconcile(result["parallel"], fresh["merge"])
    require(set(sheet["checks"]) == used == {name for name, row in active.items()
            if row["comparison_variant"] in (serial_variant, trio_variant, control_variant)},
            "unmatched reviews or checks")
    for result in results.values():
        items = result["reviews"] + [result[k] for k in ("group", "parallel") if k in result]
        if "parallel" in result:
            items += result["parallel"]["members"] + [result["parallel"]["control"]]
        for item in items:
            if item["complete"]:
                item["missed"] = known.keys() - item["hits"]
                item["by_severity"] = {k: Counter(severity[i] for i in item[k])
                                       for k in ("hits", "missed", "false")}
    return dict(results=results, severity=severity, latest=latest(rows))


def protocol(request):
    design = ROOT / "runs/2026-12-14/design.md"
    return digest(json.dumps([SEED, schedule(), VERSIONS, KEY, request, MANIFEST,
                              digest(design.read_bytes())]).encode())


def fresh_protocol(request):
    pins = digest((ROOT / "run-stage").read_bytes()) + digest(Path(__file__).read_bytes())
    return digest((protocol(request) + pins).encode())


def report(sheet=None):
    known, rows, request = frozen()
    if sheet is None:
        return dict(protocol=protocol(request), request=request, schedule=schedule(),
                    forecast=forecast(), active=len(rows), latest=latest(rows), known=len(known))
    return analyze(sheet, rows, known, request)


if __name__ == "__main__":
    print(json.dumps(report(), sort_keys=True))
