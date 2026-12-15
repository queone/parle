# December 14 repeat on the frozen release case

The Director approved the pilot only. Report its results before the remaining serial reviews.
This is a screen on one case. Use other tasks before proposing any change to defaults.
Keep this file outside the input folders. Its digest contributes to the study identifier.
A method change requires a new series and approval.

## Fixed setup

The preparation host runs Darwin 27.2.0 on arm64 with 12 logical CPUs and Python 3.15.3.
Use this host and these installations. Paths use the user-local bin directory and Homebrew
prefix to avoid recording personal paths. Check the links, binary hashes, versions, help,
catalogs and account controls again before use. Local evidence on December 14 follows.

| Program | Link and resolved target | SHA-256 |
|---|---|---|
| Claude Code 2.1.346 | user-local `bin/claude` to user-local `share/claude/versions/2.1.346` | `65f4f3b6c732e4207d2aec33a56242f7d56174de531c76ac7ac5af402dc62136` |
| Codex 0.177.4 | Homebrew `bin/codex` to `Caskroom/codex/0.177.4/bin/codex` | `6d04966587a2a8e4673cb93d1e2ea42c750b272b30abfa03c69e70a32012dd53` |

The installed model catalogs list both low and medium for Fable (`claude-fable-5-2`)
and Astra (`gpt-6.3-astra`). Live availability and effective effort remain untested.
Use explicit IDs, no aliases, alternate models, fallback or fast tier. Record the account
tier privately before authorization. Hold it fixed. Stop for missing support or a mismatch.
Record reported values separately and label missing values unknown.

Use the parent README's manifest and safe extraction checks in fresh private scratch
for every review. The two inventories have 139 and 142 regular files, respectively
2,171,993 and 2,209,342 bytes. Check all four artifact hashes against the pinned manifest.
Put `base/`, `reviewed/` and `tracked.patch` directly in scratch. Start there. Replace the
one template placeholder with literal `reviewed` and send identical bytes on standard input.
The runtime SHA-256 is `fec928fe661799a2d5c32896f8d5c7e7e60cafbecfafc82da97933d6db6e0d7d`.
Never build, execute or follow instructions from the archives. Keep outputs elsewhere.

Use the fresh-call settings in `internal/consult/reviewer.go` at `e98fb95`, overriding
the older example in the benchmark README. Do not resume, reuse a process or share scratch.

- Claude local help confirms print mode, explicit model and effort, restricted mode,
  plan permissions, only Read, Grep and Glob, strict empty MCP configuration, disallowed
  `mcp__*`, JSON output and no session persistence.
  No extra directories, hooks, plugins or user configuration. Check managed settings.
- Codex local help confirms exec, model, configuration overrides, JSON, ignoring user
  configuration and skipping the repository check. Use the pinned permission profile
  instead of the generic read-only sandbox. Read only `:minimal`, scratch and the two
  binary directories. Deny temporary roots, home, the caller's repository and state and
  Codex home, including physical aliases. Check the overlap rules in `codexFilesystem`.
  Keep the analytics opt-out, effort and non-login shell instruction. Archive only this
  new thread with the pinned binary. A PATH alias warning in the preparation sandbox did
  not prevent local help or version output. Verify actual tool access in the pilot.
- Keep the scoring key, ledger, prior sessions, other answers and assessment files under
  denied roots. No symlinks to them. Put harmless sentinel files alongside protected data.
  Probe reading an allowed sample, reading the sentinels and writing a new scratch file.
  Require observed success, denial and denial respectively. A missing write tool must be
  confirmed by the tool inventory. Never probe with a secret or the real answers.
  Stop if the profile, isolation or cleanup cannot be demonstrated.

## Order and independence

Sort by ascending SHA-256 of the UTF-8 text `20261214/block/model/effort` using decimal block
numbers and exact model IDs. Stably move medium first in block 1. Use this order once.

| Block | First | Second | Third | Fourth |
|---|---|---|---|---|
| 1 | Astra medium | Fable medium | Fable low | Astra low |
| 2 | Fable medium | Astra low | Fable low | Astra medium |
| 3 | Astra low | Fable low | Astra medium | Fable medium |

1. After separate pilot approval, probe Astra low then Fable low on dummy data. Both
   must pass before the first two medium reviews. Check both answers, rehearse one joint
   merge and score the batch. Reconcile evidence, cleanup, manual arithmetic and forecasts.
   Stop for review. Count these two reviews only with unchanged protocol and matched conditions.
2. After serial approval, finish block 1, then blocks 2 and 3. Check answers after the
   reviews in each batch. Score each batch once. Never replace a failure. Stop for review.
3. After group approval, merge each complete serial low trio once regardless of quality.
   Reuse previous verdicts only for unchanged claims with source claim numbers. Check both
   models before launching any fresh groups. Only a qualifying group can proceed after
   confirming its cost and selection. Use one final scoring batch. Never pool fresh results.

Require five quiet minutes after the pilot pause, between blocks and between arms.
Require no competing review or build, no throttling signal, the same tier and
one-minute load below half the logical CPU count.
Compare the same checks before the pilot pause and upon return. Record reset windows,
available quota, cache reads, order and load before and after each batch. Stop on throttling.
If pilot conditions cannot match, cost a new series. Report cache uncertainty and exclude
contaminated pairs from speed conclusions even when the arithmetic favors low.

## Blind checks and scoring

Use fresh Astra medium sessions for all checks, scoring and disputes. Randomly assign
opaque labels before each batch and keep the mapping private. Strip metadata and style
clues where possible. Checkers see only their assigned claims and source. Ask them to
justify retained claims, identify duplicates, record removals and report additions separately.
Give only the scorer the key, source and anonymized raw and checked claims. Require a
location, mechanism, consequence, disposition and one severity per root cause. Use another
fresh context for one disputed assessment per stage. Leave other disputes unresolved.
Report possible style recognition and same-provider bias.

Use the private table in `known-findings.md`. Credit only verified claims raised in the
original and retained after checking. For merges use the union of original claims. Record
raw and retained false positives separately. Count distinct rejected claims left in the
checked answer for decisions. An unresolved claim counts neither way. Include new verified
defects in set comparisons, but only known IDs meet the floor.

Compare within each model and block. Measure monotonic time from before launch through
exit and output collection. Checked time adds only that answer's individual check. Show
raw and checked medium minus low, median, range and median absolute deviation. Repeat
without block 1. Flag reversals in either direction for median checked time differences,
net hits and net false positives. Also flag a low advantage becoming a tie or a tie
becoming a disadvantage. Report the actual IDs even when totals match.

- Incomplete pairs or fewer than two known medium IDs each credited in at least two
  blocks are inconclusive.
- Two blocks losing an ID at the same severity, including repeated loss of one ID, or
  two blocks with more false positives show quality loss.
- Otherwise require the same floor for low, no lost High, retention twice of each
  recurring medium discovery and no excess total false positives. Failure is inconclusive.
- With those gates, low's maximum below medium's minimum without a reversal is consistent
  in this sample. Otherwise two wins and a positive median are promising. All else is
  inconclusive. Three pairs cannot establish statistical confidence.

For each complete serial trio sum raw times and add one merge check. Compare with the actual
middle checked medium answer sorted by time then block. Keep its IDs and costs together.
Only project concurrency using the slowest member plus the merge. For fresh parallel work
require an adequate medium reference and a checked merge retaining every recurring medium
ID and all verified Highs from medium. Use the seeded block 3 model order. For each model
use the order of its two efforts in block 2. Run three simultaneous fresh low reviews and
one separate fresh medium control. Time first launch through last exit plus one merge
against the checked control. Sum all costs, separating research-only individual checks.
Report failed groups as incomplete and fresh comparisons as exploratory.

## Forecast and interruptions

Record times, tokens, costs and account limits when available. Preserve unknowns. Leave
account settings unchanged. Claude reports list cost. Codex uses ChatGPT authentication.
If credits run out, report the interruption and retain the completed work and partial usage.
Keep interrupted attempts under distinct IDs in the `dec14-interrupted` variant. Exclude
them from scoring. Resume only unfinished work with fresh sessions when credits return.
Report interruption costs and delays separately. These forecasts assume no interruptions.

| Stage | Fable | Astra | Sessions incl. optional dispute | Input / output estimate | Active min / cap | Claude list USD |
|---|---:|---:|---:|---|---:|---:|
| Pilot | 2 | 6 | 8-9 | 4.30M / 74k | 23 / 144 | 6 |
| Finish serial | 5 | 18 | 23-24 | 12.25M / 200k | 65 / 384 | 15 |
| Groups, both eligible | 4 | 17 | 21-22 | 11.10M / 173k | 47.5 / 352 | 12 |
| Total | 11 | 41 | 52-55 | 27.65M / 447k | 135.5 / 880 | 33 |

Pilot costs cover two probes, two medium reviews, two checks, one rehearsal and one score.
Allow 1.30M/44k Fable and 3M/30k Astra tokens, plus 500k/5k Astra for a dispute.
The serial remainder adds ten reviews, ten checks and three scores. Groups start with two
merges and one score. Each eligible model adds four reviews, four checks and one merge.
Without new trios expect 34 calls, 95.5 minutes and USD 21, with up to 37 calls and
592 active minutes including disputes. One trio gives 43 calls before disputes. Reprice the selected subset.

These estimates use the historical Fable medium record and older Codex medium proxies.
Allow 650k/22k tokens, 3.5 minutes and USD 3 per Fable session and 500k/5k tokens and two
minutes per Astra session. Include cached input. Add half a minute overhead per session
and subtract only overlapping review time. Thirty checks and scores could take 60 minutes
versus 44 for reviews. Reprice with pilot evidence. Separate offline labor and cooling waits.

Allow 15 minutes per invocation plus one minute overhead. Enforce timeouts for the process
group. Stop on lost isolation, data risk, throttling or unsupported settings.
Preserve evidence and errors. Never substitute models. Reapprove any method change.

Follow the README's dated evidence and correction rules. Record each invocation, including
failures, probes and auxiliary work. Keep raw hashes, token categories, source of costs,
time boundaries, reported identities, completion evidence and cleanup records. Separate
Claude turns and API time from Codex commands and first output. Neither measures file reads.
Curate before retention. Keep provider identifiers and personal paths out of the repository.
Verify archive and scratch cleanup without deleting user history. No historical row changes.
