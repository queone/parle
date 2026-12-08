# Frozen review benchmark

Compare future models against the govna release-safety code reviewed on December 7, 2026.
Read [Last Results](LAST_RESULTS.md) for the latest attempts and [the run history](results.jsonl) for every imported run.
The archived code deliberately retains the defects and specification gaps the reviewers discussed.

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

1. Obtain authorization for the named model, three supported effort settings, and each paid attempt's cost/time bounds.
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

Run this block once per authorized attempt. Replace the paths, model, effort, provider, and bounds first.
It records the process result and stops the process group at the deadline; it never retries or falls back:

```python
import datetime, hashlib, json, os, pathlib, signal, subprocess, time

WORK = pathlib.Path("<WORK>")
OUTPUT = pathlib.Path("<OUTPUT>")
PROVIDER = "claude"  # or "codex"
MODEL = "<explicit-supported-model>"
EFFORT = "<supported-effort>"
TIME_LIMIT_SECONDS = 900
CLAUDE_MAX_REPORTED_USD = "5.00"  # choose the authorized bound
request = (OUTPUT / "request.txt").read_bytes()
if PROVIDER == "claude":
    args = ["claude", "-p", "--permission-mode", "plan", "--tools", "Read,Grep,Glob",
            "--disallowedTools", "mcp__*", "--strict-mcp-config", "--output-format", "json",
            "--add-dir", str(WORK / "reviewed"), "--model", MODEL, "--effort", EFFORT,
            "--max-budget-usd", CLAUDE_MAX_REPORTED_USD]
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

Python and the wrapper, not the model, write result files. The Claude budget option bounds reported API spend;
it does not establish actual billed cost. This Codex recipe uses ChatGPT-account authentication. Its JSONL reports
token usage but no per-call USD cost. ChatGPT-authenticated Codex uses plan allowances and applicable credits;
API-key authentication uses separate API pricing. Eligible Enterprise or Education workspaces may show credit usage
and an estimated per-chat cost in ChatGPT Desktop when an admin enables member cost visibility. Those estimates are
not invoices. See [Codex usage and billing](https://help.openai.com/en/articles/11369540-using-codex-with-your-chatgpt-plan)
and [viewing Work and Codex usage](https://help.openai.com/en/articles/20001478-reviewing-work-and-codex-usage-and-using-personal-analytics-in-chatgpt-desktop).
Every adapter needs a wall limit and an authorized spending bound. Preserve failed attempts and partial usage. Do not
infer success from exit 0 or a JSON `subtype` of `success` alone: the original interrupted Fable outputs have that
subtype but `is_error=true` and exit 1.

The repeat Claude recipe adds an explicit model and budget to the historical arguments. Give it a new comparison
variant, such as `claude-read-tools-budgeted-v1`. The Codex recipe uses its read-only shell sandbox and ignores user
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
- Set time and provider-side cost limits; record exit status, completion flags, usage, and model identity.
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
