# Frozen review benchmark

Compare future models against the govna release-safety code reviewed on December 7, 2026.
Read [Last Results](LAST_RESULTS.md) for the latest attempts and [the run history](results.jsonl) for every imported run.
The archived code deliberately retains the defects and specification gaps the reviewers discussed.

## December 17 wording trial

The Director reopened the benchmark for [one comparison](runs/2026-12-17/wording/design.md).
Six fresh reviews alternated the current and proposed questions. The proposal gained one
cleanup detection, short of the two required. The [assessment](runs/2026-12-17/wording/assessment.md)
recommends keeping the current question. The [call log](runs/2026-12-17/wording/run-log.md)
and [records](runs/2026-12-17/wording/records.jsonl) are separate from the earlier study.
Further benchmarks remain deferred.

## December 14 disposition

The Director closed AC35 after the [serial results](runs/2026-12-14/serial/assessment.md).
Both serial merges are canceled. Parallel trials and further model benchmarks are deferred.
The operating instructions and forecasts below document the historical procedure.
The offline scorer reads the original pilot and serial worksheets and verifies review costs
and durations against their receipts. The launcher continues to pin its current tool versions.

## Two-effort repeat

Use the [December 14 design](runs/2026-12-14/design.md) for this study. Its two efforts,
relative path, isolation profile, stage approvals and cost tracking replace the three-effort
examples below. Do not use those examples as launch commands for this study.

From this directory, `python3 -B study_check.py` reads the pinned inputs, key and version 1
ledger and prints the protocol digest, schedule, active records and forecast.
`python3 -B -m unittest -v test_study_check` checks synthetic outcomes and the frozen files.
Neither command writes files, runs a model or executes archived code.

For offline calculations import `study_check` in Python and call `report(sheet)` with a local
dictionary. Use only curated data. The returned ID sets can be printed with
`json.dumps(result, default=sorted, sort_keys=True)`. See `test_study_check.py` for worked inputs.

- Use `forecast()` for workload estimates. No account limits are required for the December 14
  study. Log any credit interruption under `dec14-interrupted` outside the scored series.
  Keep the evidence and partial cost. Resume the unfinished slot when credits return.
- For scoring, use the frozen `protocol` digest, `serial` (active run IDs in schedule order),
  `additional` (new claim IDs mapped to adjudicated severity), `checks` by run ID and
  `groups` (empty until group comparisons). Append reviews under `dec14-serial`,
  `dec14-parallel` or `dec14-control` only. Record seconds with millisecond precision.
  Preserve original evidence. Use the existing Claude JSON and curated Codex output formats.
  Each check has `answer_sha256` and `output_sha256` of curated files, `complete`, `ms`,
  `usd` (null if unknown) and `claims` with the same IDs and dispositions as the run format.
  For completed checks supply the checker's relative `folder` and SHA-256 `hashes` by filename
  for `answer.md`, `output.json` and `metadata.json`. Compare the claims with the answer by hand.
  Keep auxiliary evidence separate from the version 1 review ledger.
- For both model IDs supply a serial `merge` with complete, ms, usd and claims. For a
  qualifying fresh trial add `fresh` with three `low` IDs, one `control` ID and a separate
  `merge` including `starts_ms` in member order relative to first launch. Only score unchanged
  adjudicated claims. Record modified or disputed claims as unresolved.

The operator must verify the claimed settings, identities, timestamps, isolation,
order, blinding, evidence links, auxiliary costs and cleanup. Keep a stopped or incomplete
attempt in the ledger even when validation prevents a comparison. Never infer missing costs.

## Post-pilot launcher

The December pilot stays in the ledger as historical evidence. Do not include either
review in the fresh series. The original data and the [pilot report](runs/2026-12-14/assessment.md)
remain unchanged. Two differences affect comparability.

- Both submissions correctly identified the missing preview. One checker dropped it solely
  because changing Go behavior needed approval. Both should retain it as a verified defect.
  That would give Fable two retained hits instead of one if everything else stayed constant.
  This is a sensitivity check only. Do not rescore the pilot.
- Fable said that two named tests catch the regression indirectly. Its blinded summary
  said they may catch it. The distinction affects verification even though that supporting
  claim earned no credit. Rechecking only that sentence would change the checking method.

The [design](runs/2026-12-14/design.md) permits reuse only under unchanged methods.
Retain the original seed, schedule, inputs, host, isolation, key and timing rules. Apply
the following checking procedure uniformly to a separate series. No new stage is approved
by this document.

### Usage

```text
run-stage v1
Launch one approved stage of the frozen December review
github.com/queone/parle

Usage
  run-stage serial
  run-stage groups

Commands
  serial  Run fresh reviews, checks and scoring. Write private session files.
  groups  Read serial evidence and run approved comparisons. Write private session files.

Options
  -h, -?, --help  Print this help without writing files.
  -v, --version   Print the version without writing files.

Examples
  ./benchmarks/govna-release-safety/run-stage serial
  ./benchmarks/govna-release-safety/run-stage groups
```

Invoke the exact executable from the repository root in a terminal only after approval
for that stage. Keep each permission specific to the two words shown. It grants no general
Python or shell access. The launcher accepts no alternate command, model, prompt or path.
The operator answers the in-process checkpoints. They do not request new tool permissions.
Use `python3 -B -m unittest -v test_run_stage` here for independent offline tests. They
use disposable local processes and test data, never live reviewers or account settings.

### Operating the two stages

1. Recheck pinned versions, both catalogs, same host and tiers, isolation, available
   capacity and no throttling or competing work. If the pilot probes no longer describe
   those conditions, stop before launch. Answer yes only after each check. Allow the
   five quiet minutes at each required boundary. The launcher does not observe account
   state or obtain the Director's approval for the operator.
   Use the pilot's exact Claude binary in the local versions directory. The default
   link can move after an automatic update. Both binary digests remain mandatory.
2. Serial uses the same first pair of medium slots, then two low slots and two blocks
   of four. It checks each answer once and scores each batch once. Confirm evidence
   and scope reconciliation before accepting any batch. Never include the earlier
   two medium answers. With six reviews per model and the same pilot time proxies,
   expect 28 calls, 13,785,628 input tokens, 198,748 output tokens and USD 19.38 of
   Claude list cost. The sessions alone would take about 50 minutes. Allow about
   64 minutes with setup and cleanup, plus quiet periods, approvals and manual work.
   Effective low effort usage and Codex charges remain unknown.
3. Groups requires completed serial work and separate approval. First check both serial
   trios. Before continuing, curate the serial records and both merges and prepare
   `runs/ac35-v2-selection.json` in this benchmark directory using the worksheet format.
   Check member IDs, scores, timings, retained source numbers and costs against the
   private evidence. Continue only for eligible models with approved fresh costs and
   concurrency. Confirm overlap of all three low reviews, separation from the control
   and recovery between arms. End with one blind assessment. No stage starts another.

Use the fixed private folder `Library/Application Support/parle/ac35-v2` under the user's
home. Each slot has separate numbered attempts with the request, uncurated output,
errors and receipt. Never publish that folder. Keep each private label map with it.
Use the original dated curation, privacy and ledger rules for retained records.
Record Codex session metadata and CLI events separately. Keep unavailable details unknown.
Only the operator curates results or decides a claim. The launcher does neither.

The command stops on an error or a declined checkpoint. Use the same stage command to
continue. A cancellation before launch leaves the slot available. The command reuses
completed calls only with matching evidence. After a credit interruption
report the partial usage separately and confirm restored credits before restarting the
unfinished slot. Do not replay failed or ambiguous attempts. A partial parallel trio
cannot be completed later with non-overlapping calls. Preserve it as incomplete and
report before considering another trial. Never delete a prior attempt to restart it.

### Consistent checks

Blind by shuffling fresh opaque labels and passing only answer bodies, encoded as JSON.
Decode each body and compare with the original. Preserve examples, named tests, modal
verbs, negations, severity and uncertainty. Withhold identifying metadata and all other
sessions. Inspect bodies at each checkpoint for identifiers and secrets that automated
checks may miss. Stop instead of paraphrasing. Only the scorer gets the key.

Use `study_check.fresh_protocol(study_check.report()["request"])` for the fresh worksheet
and `ac35-v2-serial`, `ac35-v2-parallel` and `ac35-v2-control` for the corresponding
variants. Continue to record interruptions separately. Keep the pilot worksheet unchanged.
Use the same rule for every defect ID across individual and merged answers. Permission to
fix a defect never determines its factual validity. Record scope advice separately.
If scope alone caused an exclusion, pause and reconcile it against the original evidence
before accepting a score. Never silently restore credit. For genuine losses include
`loss_reasons` on the check or merge, keyed by each lost ID, with `omitted`,
`factual disagreement` or `unresolved`. Document the actual explanation. Do not encode
a scope exclusion as an omission. Keep the existing independent dispute allowance.

## What was preserved

The baseline is `a76acdb50315ab8fbb80a536df4be0c5695ab4e6`, followed by 14 tracked modifications and three untracked
files. The reviewed tree contains 142 files. It is not the later released govna checkout.

[The manifest](fixture/manifest.json) inventories both trees, modes, content hashes, archive hashes, recovery
sources, and evidence limits. The untracked historical acceptance document is included because the reviewers read it.
[The patch](fixture/tracked.patch) contains tracked changes; the reviewed archive also contains the untracked files.

Recovery used the later public commit `d363088e75a195ca9e459997197134b0f627118e`, then reversed release bookkeeping:

1. Restore `CHANGELOG.md` and `cmd/govna/main.go` from the baseline.
2. Remove the later `v0.91.0` history section while retaining the earlier wording correction.
3. Recover the complete active acceptance document from the author's source read before Ratify changed its status.
4. Match the historical tracked-file content digest and the saved tracked-patch SHA-1.
5. Match the untracked-path digest and, after replaying that one later status change, the untracked-content digest.

The author's session records no code mutations during the measurement window. The Fable tracked-diff hashes match
before and after its attempts. Historical status shows no staged changes and three untracked files; the later
snapshot records no ignored files. These independent checks corroborate the reconstruction, including the untracked
inputs that `git diff` alone misses. The original measurements read a live tree, not per-run snapshots; an unlogged
transient edit by another process cannot be excluded. Do not describe this as six contemporaneous full-tree captures.

The six original output files, shell timing records, requests, and reviewer transcripts were available during
recovery. Public copies retain answers and metrics, omit session/account and credential-related fields, and replace
personal home paths with `<home>`. Each [run metadata file](runs/2026-12-07/opus-high/metadata.json) lists source
SHA-256 hashes and transformations. Full conversations, account settings, and credentials are not imported.
The source archives retain code bytes unchanged. They contain no live Git metadata or compiled output.

## Original method

Each review started a fresh Claude CLI session in an empty per-effort directory. The request was sent on stdin:

```text
claude -p --permission-mode plan --tools Read,Grep,Glob --disallowedTools mcp__* \
  --strict-mcp-config --output-format json --add-dir <fixture-root> --effort <effort>
```

Fable also received `--model claude-fable-5-2`; Opus inherited the CLI default. The output identifies the actual
reported models as `claude-opus-5-5` and `claude-fable-5-2`. Claude CLI version `2.1.339` is recorded in the reviewer
transcripts. Complete inherited configuration is unknown. MCP servers were disabled; tools were Read, Grep, and Glob.
The request prohibits edits, builds, tests, and validation, and treats repository instruction files as review data.

Opus medium and xhigh ran concurrently; high ran later alone. The three Fable efforts ran concurrently.
An initial three-effort Fable attempt returned credit-limit errors before reviewing; its output files were overwritten
by the authorized retry. Only the six surviving measurements are imported. That retry completed medium; high and
xhigh stopped at the monthly spend limit. They retain reported cost and duration but have no completed answer.

Wall times are integer seconds from `date +%s` before and after each process. Provider durations are separate fields.
Start/end timestamps come from the transcripts' first user and last assistant messages, not exact process boundaries.
Dates in the historical folder names use America/New_York; record timestamps use UTC with `Z`.
Reported USD costs are the CLI's list-cost figures, not proof of subscription or credit charges.

## Prepare a repeat

1. Obtain authorization for the named model, supported efforts and each stage. Set an execution timeout.
2. Check the installed interface's help and model capabilities without making a model call.
3. Select an explicit model identifier; avoid default aliases where possible. Record requested and reported identities.
4. Run attempts sequentially by default, each with fresh extracted inputs and an empty scratch directory.

Use an absolute path to this benchmark folder as `BENCHMARK`. Keep the output folder outside every directory given
to a reviewer. This Python block verifies all shipped input hashes, safely extracts fresh trees, verifies their
inventories, modes, symlink targets and content, and creates the runnable request. It calls no model:

```python
import hashlib, json, os, pathlib, stat, tarfile, tempfile

BENCHMARK = pathlib.Path("<parle-root>/benchmarks/govna-release-safety").resolve()
manifest = json.loads((BENCHMARK / "fixture/manifest.json").read_text())
sha = lambda data: hashlib.sha256(data).hexdigest()
work = pathlib.Path(tempfile.mkdtemp(prefix="review-inputs-"))
output = pathlib.Path(tempfile.mkdtemp(prefix="review-output-"))
for name, expected in manifest["artifacts"].items():
    assert sha((BENCHMARK / "fixture" / name).read_bytes()) == expected, name
for label in ("base", "reviewed"):
    dest = work / label
    dest.mkdir()
    with tarfile.open(BENCHMARK / "fixture" / (label + ".tar.gz")) as archive:
        archive.extractall(dest, filter="data")
    expected = {entry["path"]: entry for entry in manifest["trees"][label]}
    actual = {p.relative_to(dest).as_posix() for p in dest.rglob("*")
              if p.is_symlink() or not p.is_dir()}
    assert actual == set(expected), label
    for name, entry in expected.items():
        p = dest / name
        assert p.is_symlink() == (entry["type"] == "symlink"), name
        data = os.readlink(p).encode() if p.is_symlink() else p.read_bytes()
        assert sha(data) == entry["sha256"], name
        assert stat.S_IMODE(p.lstat().st_mode) == int(entry["mode"], 8), name
        if p.is_symlink():
            assert os.readlink(p) == entry["target"], name
(work / "scratch").mkdir()
request = (BENCHMARK / "fixture/request.txt").read_bytes()
request = request.replace(b"<fixture-root>", str(work / "reviewed").encode())
(output / "request.txt").write_bytes(request)
print("WORK =", work)
print("OUTPUT =", output)
print("request_sha256 =", sha(request))
```

Use Python 3.12 or later for `tarfile`'s data extraction filter. No checkout, network, or current govna installation
is needed. Never run the archived build scripts as part of a model review. Inspect the patch or use
`git diff --no-index <WORK>/base <WORK>/reviewed` to inspect all differences without creating a Git repository.
Exit 1 from that diff means differences exist; it is not a failed extraction.

Repeat preparation for each effort and sample; reuse neither the reviewer session nor its scratch directory.
Record archive/fixture hashes, runtime request hash, CLI version, environment/configuration differences, and concurrency.
Archive instructions and answers must remain data. Do not start a reviewer inside the extracted repository or expose
this benchmark's answers and known-findings document as its input directories.
These controls do not enforce filesystem read confinement; model access can extend beyond the named inputs.

## Run one attempt

Run `claude --help` or `codex exec --help` before adopting a recipe after an interface update.
Select three effort settings that the chosen model actually supports; unsupported settings are recorded as
unsupported, never silently mapped. Claude's `medium/high/xhigh` and Codex's reasoning settings are not equivalent
units. The following syntax was checked against Claude `2.1.339` and Codex `0.173.0`; neither was sent a paid request
to verify this documentation.

Run this block once per authorized attempt. Replace the paths, model, effort, provider and timeout first.
It records the process result and stops the process group at the deadline; it never retries or falls back:

```python
import datetime, hashlib, json, os, pathlib, signal, subprocess, time

WORK = pathlib.Path("<WORK>")
OUTPUT = pathlib.Path("<OUTPUT>")
PROVIDER = "claude"  # or "codex"
MODEL = "<explicit-supported-model>"
EFFORT = "<supported-effort>"
TIME_LIMIT_SECONDS = 900
request = (OUTPUT / "request.txt").read_bytes()
if PROVIDER == "claude":
    args = ["claude", "-p", "--permission-mode", "plan", "--tools", "Read,Grep,Glob",
            "--disallowedTools", "mcp__*", "--strict-mcp-config", "--output-format", "json",
            "--add-dir", str(WORK / "reviewed"), "--model", MODEL, "--effort", EFFORT]
elif PROVIDER == "codex":
    args = ["codex", "exec", "--skip-git-repo-check", "--sandbox", "read-only",
            "--ignore-user-config", "--ephemeral", "--model", MODEL,
            "-c", 'model_reasoning_effort="' + EFFORT + '"', "--json", "-"]
else:
    raise ValueError("Use the adapter checklist before adding an interface")
started_at = datetime.datetime.now(datetime.timezone.utc).isoformat()
start = time.monotonic()
status = "returned"
with (OUTPUT / "stdout.txt").open("wb") as out, (OUTPUT / "stderr.txt").open("wb") as err:
    process = subprocess.Popen(args, cwd=WORK / "scratch", stdin=subprocess.PIPE,
                               stdout=out, stderr=err, start_new_session=True)
    try:
        process.communicate(request, timeout=TIME_LIMIT_SECONDS)
    except (subprocess.TimeoutExpired, KeyboardInterrupt) as stop:
        status = "timeout" if isinstance(stop, subprocess.TimeoutExpired) else "cancelled"
        os.killpg(process.pid, signal.SIGTERM)
        try:
            process.wait(timeout=5)
        except subprocess.TimeoutExpired:
            os.killpg(process.pid, signal.SIGKILL)
            process.wait()
ended_at = datetime.datetime.now(datetime.timezone.utc).isoformat()
envelope = dict(requested_model=MODEL, requested_effort=EFFORT, provider=PROVIDER,
                started_at=started_at, ended_at=ended_at, wall_seconds=time.monotonic()-start,
                exit_code=process.returncode, process_status=status,
                request_sha256=hashlib.sha256(request).hexdigest(), command=args)
(OUTPUT / "envelope.json").write_text(json.dumps(envelope, indent=2) + "\n")
print(json.dumps(envelope, indent=2))
```

The wrapper writes result files. Record Claude's reported cost separately from actual charges. This Codex recipe uses ChatGPT-account authentication. Its JSONL reports
token usage but no per-call USD cost. ChatGPT-authenticated Codex uses plan allowances and applicable credits;
API-key authentication uses separate API pricing. Eligible Enterprise or Education workspaces may show credit usage
and an estimated per-chat cost in ChatGPT Desktop when an admin enables member cost visibility. Those estimates are
not invoices. See [Codex usage and billing](https://help.openai.com/en/articles/11369540-using-codex-with-your-chatgpt-plan)
and [viewing Work and Codex usage](https://help.openai.com/en/articles/20001478-reviewing-work-and-codex-usage-and-using-personal-analytics-in-chatgpt-desktop).
Every adapter needs a wall limit and authorization for the run. Preserve failed attempts and partial usage. Do not
infer success from exit 0 or a JSON `subtype` of `success` alone: the original interrupted Fable outputs have that
subtype but `is_error=true` and exit 1.

The repeat Claude recipe adds an explicit model to the historical arguments. Give it a new comparison
variant, such as `claude-read-tools-explicit-v1`. The Codex recipe uses its read-only shell sandbox and ignores user
configuration; use `codex-readonly-clean-config-v1`. They differ in tools and configuration and must appear separately.
Neither recipe passes resume/continue flags. CLI-level read-only controls supplement the request's no-edit/no-build
instructions; Codex's shell sandbox does not mechanically prohibit running read-only validation commands.

The archives omit `.git`. A shell reviewer can compare the supplied sibling baseline and reviewed trees. If the
reviewer needs an explicit baseline map, append only that input-location explanation to a copy of the request and
record a new prompt variant and hash. Preserve `fixture/request.txt` unchanged. Never supply earlier answers or
known discoveries to help a reviewer. Literal root replacement alone preserves the historical task.

For another frontier model, document an adapter before calling it:

- Confirm its explicit model selector and three supported effort values from its installed interface.
- Start a fresh session, disable unrelated integrations, and record read-only controls and their limitations.
- Give it only the task and frozen inputs; keep reference findings and prior answers outside the input directories.
- Record tool/configuration differences as a separate comparison variant.
- Set time limits and record exit status, completion flags, usage, and model identity.
- Mark absent reported identity, effort, cost, or usage as unavailable; never substitute the requested value as proof.

## Record and refresh

After a run, inspect its answer against the frozen source, outside the reviewer session.
[The known-findings reference](known-findings.md) explains the original discoveries and their current dispositions.
Retain new claims even if rejected or unverified; distinguish source-confirmed observations from reproduced behavior.
No archived defect is fixed by updating its result record.

1. Add a dated run folder with a unique run ID, curated output, answer, and metadata; use the historical folders as examples.
2. Preserve the original output's hash before curation. Omit session/account and credential-related metadata, normalize
   personal paths, and record every transformation without changing findings, timing, errors, usage, or cost.
3. Append one version-1 run record to `results.jsonl`. Follow the field definitions below.
4. Rebuild Last Results from those records. Review the table and links before saving the report.

`results.jsonl` contains one JSON object per line. Required fields follow the historical records:

| Fields | Meaning |
|---|---|
| `schema_version`, `record_type`, `run_id`, `benchmark_id` | Version 1; `run` for an attempt; unique identity and benchmark |
| `comparison_variant`, `fixture_tree_sha256` | Permission/configuration/prompt profile and frozen reviewed-tree identity |
| `request_sha256`, `portable_request_sha256` | Exact runtime input hash and the portable template hash |
| `provider`, `interface`, `cli_version` | Provider, entry point, and installed version; unknown version is null |
| `requested_model`, `reported_model`, `model_selection` | Requested and observed identities kept separate |
| `requested_effort`, `reported_effort`, `effort_evidence` | Requested and observed settings kept separate |
| `started_at`, `ended_at`, `timestamp_source` | Timezone-qualified message/process boundaries and evidence source |
| `wall_seconds`, `provider_duration_ms`, `exit_code`, `status`, `reason` | Measured time, exit, completion, and failure explanation |
| `turns`, `tokens`, `reported_cost_usd`, `cost_status` | Reported metrics; null plus `unavailable` explanation when absent |
| `reported_finding_count`, `findings` | Model's count and individually assessed claims; incomplete review uses null |
| `answer`, `output`, `supersedes` | Benchmark-relative evidence links and null for an ordinary new attempt |

Accept `completed`, `incomplete`, `timeout`, `cancelled`, `failed`, and `unsupported` statuses.
For Claude JSON, preserve `is_error`, `result`, `usage`, `modelUsage`, `total_cost_usd`, and duration fields.
For Codex JSONL, extract the final `agent_message` and `turn.completed` usage, preserve failure events, and leave
reported model/cost null if absent. Record `cost_status="unavailable"`; do not use zero. If a separate price estimate
is useful, add `estimated_cost_usd` and its dated rate source; never replace `reported_cost_usd` with an estimate.

Corrections append a complete `record_type="correction"` record with `supersedes` naming the active record's ID and
a new unique record ID. Copy the attempt's original timestamps and metrics unless that fact itself is corrected.
Resolve supersession chains before selecting rows; reject cycles, unknown targets, and ambiguous corrections.
A genuinely newer attempt uses `record_type="run"`, not a correction.

Select the latest attempt by `(ended_at, started_at, run_id)` using parsed timezone-aware timestamps within
`(benchmark_id, fixture_tree_sha256, comparison_variant, reported_model-or-requested_model, requested_effort)`.
Use requested model only as a clearly labeled grouping key if observed identity is unavailable.
Keep different fixture/profile/prompt variants in separate tables. A later import does not become a later attempt.
If the latest attempt failed, display it and link the last completed attempt separately; do not hide its cost.

Each Last Results row shows model, effort, date/time last run, wall seconds, reported USD, completion status,
verified discoveries, and links to the answer/output. Include the last attempt time and the table-refresh time
separately. Reconcile every cell with its active record. Historical evidence remains in its dated folders.
Refreshing the report schedules nothing and starts no model.

One sample is exploratory. The original high and xhigh reviews found different issues, with overlapping notes;
higher effort is not guaranteed to find everything. Compare repeated samples, verified discoveries, runtime,
completion, configuration, and reported cost rather than ranking models from a single finding count.
