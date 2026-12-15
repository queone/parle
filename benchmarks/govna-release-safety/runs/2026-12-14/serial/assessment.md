# Fresh serial reviews on December 14, 2026

Astra low is the candidate to confirm on other work. It kept both recurring High defects
and the recurring Medium in every block. Medium alone also caught one Low retry-preview
issue once. Fable medium repeated just one known defect. Neither Fable setting met the
two-defect minimum. Keep defaults unchanged. Three pairs on one case cannot show confidence.

## All 12 reviews

Each block pairs low with medium within a model. Seconds run from process launch through
exit and output collection. Checked time adds just that answer's fresh Astra medium check.
Each link names the corresponding evidence folder. Output and metadata sit beside each answer.
The two pilot reviews and all prior variants have zero weight here.

| Slot | Block | Setting | Review s | Check s | Checked s | Known / 9 | New | Misses | Check additions |
|---|---|---|---:|---:|---:|---|---|---|---|
| [0](slot-0/answer.md) | 1 | Astra medium | 74.450 | [99.984](check-0/answer.md) | 174.434 | H R S | - | C D E P T U | - |
| [1](slot-1/answer.md) | 1 | Fable medium | 275.591 | [129.230](check-1/answer.md) | 404.821 | P | - | C D E H R S T U | H R S |
| [2](slot-2/answer.md) | 1 | Fable low | 225.866 | [108.348](check-2/answer.md) | 334.214 | P | - | C D E H R S T U | H S X |
| [3](slot-3/answer.md) | 1 | Astra low | 48.290 | [62.773](check-3/answer.md) | 111.063 | H R S | - | C D E P T U | - |
| [4](slot-4/answer.md) | 2 | Fable medium | 261.835 | [104.235](check-4/answer.md) | 366.070 | P | A N | C D E H R S T U | H R S |
| [5](slot-5/answer.md) | 2 | Astra low | 54.051 | [71.778](check-5/answer.md) | 125.829 | H R S | - | C D E P T U | - |
| [6](slot-6/answer.md) | 2 | Fable low | 204.617 | [103.007](check-6/answer.md) | 307.624 | P | G | C D E H R S T U | H S |
| [7](slot-7/answer.md) | 2 | Astra medium | 65.481 | [77.367](check-7/answer.md) | 142.848 | H R S U | - | C D E P T | - |
| [8](slot-8/answer.md) | 3 | Astra low | 50.087 | [63.475](check-8/answer.md) | 113.562 | H R S | - | C D E P T U | - |
| [9](slot-9/answer.md) | 3 | Fable low | 289.309 | [118.629](check-9/answer.md) | 407.938 | E P R | A | C D H S T U | H S |
| [10](slot-10/answer.md) | 3 | Astra medium | 68.542 | [72.222](check-10/answer.md) | 140.764 | H R S | - | C D E P T U | - |
| [11](slot-11/answer.md) | 3 | Fable medium | 388.732 | [111.415](check-11/answer.md) | 500.147 | P | A N W | C D E H R S T U | H |

Raw and checked verified IDs are identical for each reviewer. The last column shows
discoveries by checkers alone. They receive no reviewer credit. Letters identify defects,
not their severities. The first nine come from the [frozen key](../../../known-findings.md).

| Code | Defect ID | Assessed severity |
|---|---|---|
| H | `verified-head-race` | Medium |
| S | `unchecked-status-failure` | High |
| R | `prep-rename-detection` | High |
| U | `unborn-retry-file-list` | Low |
| P | `physical-path-assertion` | Low |
| C | `release-cleanup-error` | High |
| E | `prep-path-encoding` | Medium |
| T | `terraform-version-contract` | Low |
| D | `terraform-spec-contradiction` | Low |
| A | `approval-input-coverage` | Low |
| N | `retry-refusal-coverage` | Low |
| W | `swift-message-cleanup` | Medium |
| G | `swift-prep-signal-handlers` | Low |
| X | `unexplained-plan-deferrals` | Low |
| B | `approval-gap` | Low |

- Astra low had 9 known hits in 27 opportunities, medium 10. Both had 6 High and
  3 Medium hits. Medium added the Low preview defect in block two. Neither missed a
  recurring reference ID. Across the six reviews Astra found four distinct known defects.
- Fable low had 5 known hits in 27 opportunities (1 High, 1 Medium, 3 Low), medium
  3 (all Low). Low also found two distinct new defects and medium three. Medium's
  recurring retry test gap was absent from low, despite low's other discoveries. The weak
  reference takes precedence over this repeated loss. A new defect cannot meet the floor.
- Together the reviewers found six of nine known defects and four distinct new defects.
  Everyone missed cleanup failure (High) and both Terraform issues (Low).
  No verified original defect was lost. Slot 1 alone had a raw false positive (B).
  The request mentioned two prior approvals but the written plan recorded four.
  No checked false positives or unresolved defect IDs remained. No dispute call was needed.
  Qualifications on runtime guarantees, scope and approvals are separate from defect counts.
- Slot 9 F7 splits into E and R even though both were labeled Low. Slot 11 reported
  three numbered findings plus P in a test note. The checker explicitly retained it.
  The two later score batches used different names for N and A. Each has one ID here.
  Missing lockfile bindings were related notes. Repeated status sites count once.
  Swift signal loss applies to package builds. The Swift message finding assumes default Git cleanup.
  All judgments use source inspection. No archived code ran.

See [batch 1](score-2/answer.md), [batch 2](score-4/answer.md),
[batch 3](score-8/answer.md) and [batch 4](score-12/answer.md) for evidence and qualifications.
[The worksheet](worksheet.json) links checks and hashes to [the ledger](../../../results.jsonl).
From the benchmark directory, reproduce the arithmetic with
`python3 -B -c 'import json,study_check as s; print(json.dumps(s.report(json.load(open("runs/2026-12-14/serial/worksheet.json"))), default=sorted))'`.

## Time and variation

All values in seconds. MAD is the median absolute deviation from the median.
Paired savings subtract low from medium in each block. A positive value favors low.

| Model | Measure | Setting | Blocks 1 / 2 / 3 | Median | Range | MAD |
|---|---|---|---|---:|---|---:|
| Fable | Review | low | 225.866 / 204.617 / 289.309 | 225.866 | 204.617 to 289.309 | 21.249 |
| Fable | Review | medium | 275.591 / 261.835 / 388.732 | 275.591 | 261.835 to 388.732 | 13.756 |
| Fable | Review | Savings | 49.725 / 57.218 / 99.423 | 57.218 | 49.725 to 99.423 | 7.493 |
| Fable | Checked | low | 334.214 / 307.624 / 407.938 | 334.214 | 307.624 to 407.938 | 26.590 |
| Fable | Checked | medium | 404.821 / 366.070 / 500.147 | 404.821 | 366.070 to 500.147 | 38.751 |
| Fable | Checked | Savings | 70.607 / 58.446 / 92.209 | 70.607 | 58.446 to 92.209 | 12.161 |
| Astra | Review | low | 48.290 / 54.051 / 50.087 | 50.087 | 48.290 to 54.051 | 1.797 |
| Astra | Review | medium | 74.450 / 65.481 / 68.542 | 68.542 | 65.481 to 74.450 | 3.061 |
| Astra | Review | Savings | 26.160 / 11.430 / 18.455 | 18.455 | 11.430 to 26.160 | 7.025 |
| Astra | Checked | low | 111.063 / 125.829 / 113.562 | 113.562 | 111.063 to 125.829 | 2.499 |
| Astra | Checked | medium | 174.434 / 142.848 / 140.764 | 142.848 | 140.764 to 174.434 | 2.084 |
| Astra | Checked | Savings | 63.371 / 17.019 / 27.202 | 27.202 | 17.019 to 63.371 | 10.183 |

- Astra meets the consistent improvement rule on the recorded sample. Its slowest low
  checked result (125.829) beat its fastest medium (140.764). Load rose to 6.35 at
  the end of check 10, above the pre-run limit of 6. It started at 3.29. No overlapping
  job was confirmed for that check. Excluding that pair leaves two wins, insufficient
  to qualify independently. Treat this as a shortlist, with no general speed claim.
- Fable low won every pair but its range overlaps medium. The outcome is inconclusive
  on quality before applying the timing rule.
- Without block one, paired median savings remain positive. Astra saved 14.9425 raw
  and 22.1105 checked. Fable saved 78.3205 and 75.3275. Low minus medium credited
  defect counts were 0, -1, 0 for each model, including new defects. Checked false
  positive differences were all zero. No direction reversed.

## Resources and overhead

Input includes cache reads and creation once. Output includes reasoning where reported.
The four settings cover reviews only. USD is Claude's reported list cost.
Codex did not report charges. No full dollar total or actual bill is available.

| Calls | Count | Seconds | Input | Cache reads | Cache creation | Output | Known USD |
|---|---:|---:|---:|---:|---:|---:|---:|
| Astra low | 3 | 152.428 | 994,756 | 905,220 | 0 | 3,945 | unknown |
| Astra medium | 3 | 208.473 | 1,640,292 | 1,519,966 | 0 | 5,752 | unknown |
| Fable low | 3 | 719.792 | 2,249,120 | 1,845,555 | 403,511 | 65,613 | 9.450239 |
| Fable medium | 3 | 926.158 | 4,268,508 | 3,815,575 | 452,849 | 84,013 | 11.369891 |
| Reviews | 12 | 2006.851 | 9,152,676 | 8,086,316 | 856,360 | 159,323 | 20.82013 |
| Checks | 12 | 1122.463 | 6,161,571 | 5,852,936 | 0 | 34,263 | unknown |
| Scores | 4 | 344.969 | 1,173,464 | 1,079,008 | 0 | 13,580 | unknown |
| All | 28 | 3474.283 | 16,487,711 | 15,018,260 | 856,360 | 207,166 | 20.82013 |
| Codex | 22 | 1828.333 | 9,970,083 | 9,357,130 | 0 | 57,540 | unknown |
| Claude | 6 | 1645.950 | 6,517,628 | 5,661,130 | 856,360 | 149,626 | 20.82013 |

Checks added 18m 42.463s (55.9% of review time). Scoring added 5m 44.969s.
Together they used 42.2% of active time, 7,335,035 input and 47,843 output tokens.
Checking exceeded the raw review time for all six Astra reviews. The six Claude calls
used 209 turns. Codex completed 237 review command events and 273 auxiliary command
events. Neither measures actual file reads.

| Slot | Input | Output | Claude request ms | Claude API ms | Turns | Codex first output ms | Commands | USD |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| 0 | 596,609 | 1,765 | - | - | - | 84 | 53 | unknown |
| 1 | 695,249 | 25,271 | 267 | 274645 | 37 | - | - | 3.0530452 |
| 2 | 1,045,589 | 20,387 | 193 | 224974 | 34 | - | - | 3.2979312 |
| 3 | 310,768 | 1,251 | - | - | - | 105 | 32 | unknown |
| 4 | 1,004,558 | 23,963 | 249 | 260803 | 28 | - | - | 3.3102358 |
| 5 | 344,967 | 1,462 | - | - | - | 179 | 30 | unknown |
| 6 | 504,042 | 18,329 | 292 | 203561 | 27 | - | - | 2.7385622 |
| 7 | 450,773 | 2,065 | - | - | - | 80 | 48 | unknown |
| 8 | 339,021 | 1,232 | - | - | - | 85 | 30 | unknown |
| 9 | 699,489 | 26,897 | 345 | 288341 | 35 | - | - | 3.4137456 |
| 10 | 592,910 | 1,922 | - | - | - | 85 | 44 | unknown |
| 11 | 2,568,701 | 34,779 | 269 | 387351 | 48 | - | - | 5.00661 |

## Conditions and recovery

- The launcher recorded 28/28 completions (12 reviews, 12 checks, 4 scores). Zero
  incomplete, interrupted, timed out, failed, unsupported or credit-limited calls.
  Host timestamps from protocol creation to final acceptance were 15:30:07 to 18:36:08
  Eastern (3h 06m 01s). Calls used 57m 54.283s. The other 2h 08m 06.717s included
  five quiet intervals of five minutes, waiting for capacity, checkpoints, inspection,
  setup, archiving and cleanup. These waits cannot be attributed individually.
- Same arm64 Darwin 27.2 host and binary hashes throughout. The Claude shortcut moved to
  2.1.347 before the run. The launcher used the verified 2.1.346 copy directly.
  Claude confirmed `claude-fable-5-2` and standard service. Effort was requested only.
  Codex 0.177.4 recorded `gpt-6.3-astra` and configured effort in session evidence.
  All checks and scores used that same Astra model at medium.
- A busy host stopped the launcher before slot 2. The same command resumed after
  recovery, skipping the completed batch. No call replayed. Other work overlapped
  score 8, outside paired timing. Load checks are snapshots, not continuous monitoring.
  No throttling signal appeared. Codex's 10,080-minute indicator went from 21% to 24%,
  then to 0% and 2% on the same plan. Its reported reset moved from December 19
  15:08 UTC to December 21 22:30 UTC between slot 7 and check 7. Account activity
  cannot be attributed to these calls alone. Remaining Claude credits were unknown.
  Cache hits, changing load, provider conditions and the long break in block one
  limit comparisons. No account setting changed.
- The same frozen request and 282 input files passed digest checks. Separate scratch
  copies were unchanged and cleaned. Codex sessions were archived. Private receipts,
  label maps and raw outputs stay outside the repository. Curated output keeps the
  final answer and usage. Metadata records raw hashes, times, load and cleanup.
  Removing provider metadata left all 12 original bodies verbatim in blinded checks.
  Only scorers saw the key. Style and plan-mode references could reveal provenance.
  Astra checked both providers, so same-provider bias remains possible.
  No defect was removed on fix scope grounds.

## Original group forecast

Closeout after the December 14 serial study: the Director canceled both serial merges and deferred
parallel trials and further model benchmarking. The following forecast records the earlier plan.

The medium controls by checked time are slots 7 (Astra) and 1 (Fable).
Three serial low reviews already cost 152.428s and 719.792s respectively, before
merging. The controls took 142.848s and 404.821s including checks.
Only Astra can qualify for a new parallel trial. Its three low answers must retain
H, S and R after merging. Even ideal overlap leaves 88.797s for merging to beat
the control using the observed slowest low time. This is a projection.

Both serial merges remain pending approval. At the observed mean check and scoring
rates, two merges and one final score alone would take about 4.6 active minutes,
1.32 million input and 9,106 output tokens. Merging three answers may cost more
than an individual check. An eligible Astra trial adds nine calls (four reviews,
four checks and a merge), about 11.8 active minutes summed across calls using
Astra review and check means. No further Claude calls are indicated. Codex cost
is unknown. Keep the 15-minute timeout per call and confirm eligibility before
fresh work. No groups ran.
