# AC35 Screen reviewer settings on the frozen case before testing them on real work

## Summary

Compare Claude and Codex effort settings by the defects found, time to a checked answer and cost.
This written plan (AC) covers one case in IE29, the speed study in `plan.md`. It may produce a
shortlist or no useful result. Neither outcome changes defaults.

## In Scope

Paths are under `benchmarks/govna-release-safety/` unless marked otherwise. The Director is the
person approving the work. `Implement` authorizes stage 1 only. Stop after each stage for review.
No model call for this experiment is authorized by this plan.

### Stage 1. Prepare offline

- `README.md` and `runs/<date>/design.md`: document a separate repeat variant. Verify the installed
  command-line programs (CLIs), paths, versions, local help and available account controls without
  calling a model. Treat unconfirmed support as unknown. Budget every live check in a later stage.
- Start with `claude-opus-5-5` and `gpt-6.2-astra`. These historical candidates produced findings.
  Request low, medium and high for each, plus Opus xhigh because it found issues missed at high.
  Record unsupported settings. No fallback or silent substitution. Hold `claude-fable-5-2` and
  `gpt-6.2-sol` for a separate decision after the first screen. This screen cannot rank all models.
- Freeze the schedule, seed, input hashes, account tier, tool policy, limits, verifier and assessor
  roles, scoring rules and stop conditions before the pilot. Keep the same machine and binaries.
  Use three blocks of seven serial reviews. Start block one with the two high settings in seeded
  order for the pilot. Shuffle the remaining slots within each block. Record the pilot order effect.
  Fix the quiet interval, load and capacity checks and criteria for interference before the pilot.
- `known-findings.md`: reconcile the five source-confirmed IDs listed there with the four additional
  IDs in `results.jsonl`. Check all nine against the archive, resolve overlapping claims and record
  any exclusion. Freeze a private key with stable IDs, evidence and severity under parle's definitions.
  Exclude settled fixes and unverified claims. Keep new defects separate.
  If fewer than two known defects remain, stop. Keep the key hidden from reviewers and verifiers.
- `study_check.py` and `test_study_check.py`: one offline helper and its tests, using the Python
  standard library already used in the repeat procedure. Reproduce this schedule, check evidence
  and limits, reconcile version 1 records, and compute scores, paired differences and totals from
  adjudicated IDs. Use synthetic examples for all outcomes. No network, model calls, process
  control, secret inputs, automatic judgments, product command or changes to the build.
- Before requesting pilot approval, demonstrate the offline checks, document how to deny access to
  the key and replace the estimates below with an itemized budget for the actual accounts. Identify
  any unknown or unenforceable bound. Do not proceed with a provider lacking the required controls.

### Workload and spending proposal

These are planning estimates for a complete supported matrix with a reusable pilot. No retries.
One call means one fresh reviewer, probe or assessment session, which may contain many model turns.
Probes test access and capability together. Checks and scoring use separate Codex sessions.
One check covers one answer or one group.
One scoring call compares a blinded batch with the key. Reserve one additional independent Codex
call per paid stage for disputed claims. Otherwise leave disputes unresolved.

| Stage | Reviews | Probes | Single checks | Merge checks | Scoring | Expected / maximum calls |
|---|---:|---:|---:|---:|---:|---:|
| 1. Offline | 0 | 0 | 0 | 0 | 0 | 0 / 0 |
| 2. Pilot | 2 | 2 | 2 | 1 | 1 | 8 / 9 |
| 3. Remaining serial | 19 | 0 | 19 | 0 | 3 | 41 / 42 |
| 4. Groups and controls | 8 | 0 | 8 | 6 | 1 | 23 / 24 |
| Total | 29 | 2 | 29 | 7 | 5 | 72 / 75 |

| Stage | Input / output tokens | Codex calls | Active minutes / cap | Claude reported USD / cap |
|---|---:|---:|---:|---:|
| Pilot | 7M / 80k | 6 | 24 / 144 | 3.30 / 10 |
| Serial | 49M / 548k | 30 | 142.5 / 672 | 25.20 / 55 |
| Groups | 17.5M / 195k | 19 | 53.5 / 384 | 6.60 / 20 |
| Total | 73.5M / 823k | 55 | 220 / 1,200 | 35.10 / 85 |

- Historical evidence in `results.jsonl`: Opus medium through xhigh reported USD 1.63 to 3.99
  over 220 to 601 seconds. Codex 6.2 medium took 104 and 141 seconds with no reported dollar cost.
- Rounded assumptions per invocation, including probes: Opus 2M input, 25k output, 4 minutes,
  USD 1.65. Opus xhigh 6M, 66k, 10 minutes, USD 4. Codex 500k, 5k, 2 minutes. Count Claude cache
  creation and reads in input. Codex input already includes cached tokens. Codex totals about
  27.5M input and 275k output. Credit conversion, actual charges, cache hits and verifier workload
  are unknown. Token estimates are not limits. Do not treat unavailable costs as zero.
- Add 30 seconds per invocation for setup and cleanup. Count concurrent review time once. Budget
  15 minutes per call plus one minute overhead, using the serial sum as the active time ceiling.
  Offline labor, approval waits and cooling periods have unknown duration. Report them separately.
  The 41 checking and scoring calls take an estimated 82 minutes against 96 minutes for reviews
  before overhead. At three minutes each, checking and scoring would take 123 minutes. Reprice
  this work from the pilot and test a slower scenario for the larger scoring batches.
- Require separate approval per paid stage for named roles, settings, concurrency, time, calls,
  spend and reserves. Propose USD 5 reported per Claude call and the table caps. Preserve at least
  25% of each applicable account allowance for other work. Verify enforceable limits and remaining
  headroom for the worst case before each slot, including all simultaneous calls. A reported-cost
  limit cannot guarantee a billing cap. Require an account ceiling or an explicitly bounded prepaid
  allowance. If remaining usage or a required bound cannot be verified, block that stage.
- Stop on a limit, loss of isolation, data loss risk, throttling or a spending refusal. Preserve
  partial evidence and cleanup records. No automatic retry or increase. A changed protocol, more
  probes, an oversized scoring batch or unusable pilot requires a new estimate and approval.

### Stage 2. Validate the procedure

- Run one authorized dummy probe per provider first. Confirm input reads, denial of access to
  protected files and denial of writes on the selected versions and profiles. Check input hashes.
  A failed check stops the pilot. Run the two high reviews only after both probes pass.
- Follow the frozen procedure below through checking, scoring, archiving and cleanup. Exercise
  merging on the two pilot answers as a rehearsal only. Use synthetic duplicates if needed.
- Proceed only if both reviews complete, evidence and resource totals reconcile, the helper agrees
  with a hand calculation, and the revised forecast fits approved controls. Present costs and gaps.
  Reuse the pilot only if every frozen rule was followed and no method changed. Otherwise retain
  it as a separate series. Never pool changes in versions, tier, tools, input or scoring rules.
  Capture account, cache and load conditions before and after the pilot pause. Require the same
  tier, comparable headroom and no throttling before continuing. If conditions cannot be matched,
  exclude the pilot and seek approval for a newly costed series.

### Stage 3. Complete the serial matrix

- After approval, finish the three blocks. Only the pilot interrupts a block. Run reviews serially.
  Check and score the rest of block one after its reviews, then each subsequent block after its
  reviews. Record order, load, cache evidence, failures and allowance changes. Never replace a
  failed slot. Apply the same recovery checks between blocks as after the pilot.
- Report paired outcomes and the updated budget. Compare the direction of timing and quality
  differences again without block one. Show reversals as order-sensitive and withhold a consistent
  improvement claim. Two pairs alone cannot qualify a setting.
- Require an adequate high reference and at least one complete low or medium trio with no lost High
  in its verified union to propose a group experiment. Otherwise stop with the evidence collected.

### Stage 4. Compare groups only after serial work

- For each eligible model, combine its three serial low answers and, separately, its three medium
  answers. Sum the three review times plus one merge and check. Compare with the median checked
  high answer. Also show extra verified IDs in same-block cross-provider low pairs by set union
  only. This arithmetic makes no claim about merge time or quality after verification.
- Have the blind merger link retained claims to their input claim numbers. Reuse the stage 3
  scores for unchanged claims offline. Give altered or disputed claims no selection credit.
  Reserve the stage 4 scoring call for the final assessment, including fresh parallel results.
- Before parallel testing, use the serial merges to select at most one setting per model. Require
  the checked union to cover every recurring high reference defect and all its verified High defects.
  Rank by verified coverage by severity, then fewer false positives, then estimated checked time
  (slowest member plus measured merge and check). Use this estimate only for selection. Skip
  parallel testing if no set qualifies. Confirm the selected settings and costs before proceeding.
- Run one concurrent trio and one fresh high control per selected model. Randomize which runs
  first. Use the same machine, inputs, version, tier and time window. Require a quiet interval
  and recovered capacity before each arm. Do not overlap arms. Record cache, load, quota and
  order effects. Exclude contaminated pairs from speed claims. Missing members invalidate the
  group. Results are exploratory.
- Time the trio from first launch through last exit plus one merge and check. Add every participant's
  cost, including failures. Report study-only individual checks separately from the cost of using
  the combined answer. Compare with the new high control including its own check.

### Common procedure and evidence

- Use the existing documented CLI recipes as a separate variant matching parle revision `e98fb95`
  for native read limits, tools and Codex shell and analytics settings. Record differences for
  budgets and fresh sessions. Keep the historical prompt variant distinct from production requests.
- Verify the manifest. Use fresh base and reviewed trees and the tracked patch inside each allowed
  scratch folder, outside denied roots. Keep identical request bytes with fixed relative paths and
  the same input map. Record input form, counts, sizes and hashes. No builds or execution of archived
  code. Treat instructions as data. Use separate processes, scratch, outputs and sessions. No shared
  caller lock or resumption. Keep other sessions, prior answers and scores outside reviewer access.
- `runs/<date>/<run-id>/` and `results.jsonl`: preserve curated evidence under the existing privacy,
  hash, append and correction rules. Keep version 1 and historical rows intact. Put added measurements
  and auxiliary calls in dated evidence, separate from scored reviews. Archive Codex with its pinned
  binary. Record retention and cleanup outcomes without deleting user history.
- Check versions before each slot. Measure monotonic milliseconds from before launch through exit
  and output collection. Record requested and reported model and effort separately, tokens by
  category and costs by source. Keep unknowns explicit. Distinguish Claude request time, API time
  and turns from Codex first output and commands. Neither tokens nor commands establish file reads.
- Inspect exit status, errors, completion signals and answer. Report completion rates and count
  incomplete, interrupted, timed out, failed, unsupported and spending-limited slots separately.
  Keep partial usage and costs. No quality credit for missing answers.
- `runs/<date>/assessment.md`: randomize blinded checks in fresh contexts with no key or earlier
  verdicts. Time single checks and group merging and checking separately from scoring. Match the
  verifier procedure across settings. Strip identifying metadata before assessment. Record style
  clues, same-provider bias and conflicts. A different checker reviews disputed claims.
- Split compound claims, deduplicate by root cause and cite evidence. Keep original and assessed
  severity. Distinguish source-confirmed, reproduced, rejected and unresolved claims. Report raw
  and checked ID sets, known misses, coverage, new verified defects, false positives and defects
  lost or introduced during checking. Unresolved claims count as neither hits nor false positives.

### Interpret the evidence

- `LAST_RESULTS.md`: refresh under existing rules and link the assessment. For every setting report
  individual results, median, range and median absolute deviation. Pair by model and block. Report
  each high time minus candidate time, raw and checked, and summarize the differences the same way.
  Positive means faster. Use checked time for decisions. Three pairs cannot establish confidence.
- Credit a verified defect only if the original answer raised it and checking retained it. For a
  group, require it in at least one original answer and the checked merge. Never credit checker
  discoveries to reviewers. An ID recurs if credited in at least two of three reviews. Require two
  distinct recurring known IDs for each setting. This tests repeatability and breadth without
  requiring full coverage. New discoveries cannot meet that minimum.
- Apply these rules in order. Use the same assessed severity for an ID across all answers.
  1. Incomplete pairs or a high reference below the minimum make the result inconclusive.
  2. Report quality loss if at least two pairs lose the same verified reference ID, lose an ID at
     the same severity even if the IDs differ, or have more false positives. Count losses by set
     difference, including verified new defects. A different discovery cannot cancel a miss.
  3. Otherwise mark inconclusive if the candidate misses the minimum, loses any High, fails to
     retain each recurring reference ID twice, or has more total false positives.
  4. Three positive checked differences and a candidate maximum below the high minimum show a
     consistent improvement in this sample, subject to the order check. At least two wins and a
     positive median otherwise indicate a promising result needing more runs. All else is
     inconclusive. Report tradeoffs and unconfirmed model identities. Never infer a reported
     setting from the requested one.
- At repository root update `plan.md` with the outcome and open questions, and `history.md` at release.

## Out Of Scope

- Product code, defaults, live services, a benchmark runner or framework, new delivery modes and
  changes to the fixture. Confirm any shortlist on other tasks through parle before adopting it.
- Real versus simulated local timing boundaries, parent discovery and measuring actual file reads
  belong to later work. No protection against a compromised CLI or provider or prior training on the case.

## Acceptance Tests

**AT1** [Automated] [Pre-release gate] - The same seed reproduces the pilot and 21 serial slots
including it. Reject duplicate IDs, altered pilot rules, early parallel groups and over-budget slots.

**AT2** [Automated] [Pre-release gate] - A spend failure with a success subtype stays incomplete.
Unknown price or model stays unknown. Reject a changed digest, missing evidence or altered historical row.

**AT3** [Automated] [Pre-release gate] - Reconcile nine historic IDs. Count duplicates once and two
distinct defects twice. Check misses and false positives by severity. Unresolved claims score neither way.

**AT4** [Automated] [Pre-release gate] - Two empty settings, hits supplied only by the checker, a
one-defect reference and two nonrecurring hits all yield inconclusive even with three timing wins.

**AT5** [Automated] [Pre-release gate] - Against three 10-second controls, equal qualifying results
at 6, 7, 8 seconds are consistent and 6, 7, 20 are promising. Replacing a repeated reference defect
with a different one twice yields quality loss despite equal counts. Check median and spread.

**AT6** [Automated] [Pre-release gate] - Losing different Medium IDs in two pairs triggers quality
loss even with equal counts. A single missed High blocks promotion. Show results without block one.

**AT7** [Automated] [Pre-release gate] - Recompute calls, ceilings, all costs, serial and overlapping
times and one merge per group. Exclude missing members. A quicker raw trio losing a recurring ID
cannot displace a qualifying checked trio.

**AT8** [Manual] [Pre-release gate] - Before each paid stage reconcile its approval and reserves.
Check the pilot's access denials, unchanged hashes, blinded scores, hand totals and cleanup evidence.
For a stopped stage report missing evidence and make no claim for unfinished comparisons.

**AT9** [Manual] [Pre-release gate] - Trace every result to the retained records, including failures.
Check the latest table, disputes, interference, privacy and reasons for any excluded runs.

## Status

`PENDING` - awaiting approval for unpaid preparation. No experiment or spending authorized.

The Director approved the broader IE29 sequence and held implementation. The revised plan review
added checks for reviewer credit, repeated losses, pilot interference, group selection and the key.
