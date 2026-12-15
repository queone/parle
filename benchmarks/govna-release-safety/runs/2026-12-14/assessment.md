# Pilot results

On December 14 the Director removed cost gates and approved the pilot. No account settings
changed. All eight sessions finished. These two medium reviews cannot establish an effort
preference. Hold the remaining serial reviews for separate approval. The protocol digest is
`8925e6a39c846fe132b01cd8b9d8ecb7fcb0f4adaca9bb1ac8b58fde61be5e6b`.

| Session | Wall ms | Input incl. cache | Output | Reported USD |
|---|---:|---:|---:|---:|
| [Astra probe](astra-probe/metadata.json) | 13,776 | 65,277 | 205 | unknown |
| [Fable probe](fable-probe/metadata.json) | 7,063 | 15,214 | 545 | 0.0952472 |
| [Astra review](astra-review/metadata.json) | 68,045 | 513,851 | 1,856 | unknown |
| [Fable review](fable-review/metadata.json) | 279,357 | 957,820 | 26,968 | 3.2303192 |
| [Check a318](check-a318/metadata.json) | 46,950 | 296,460 | 1,269 | unknown |
| [Check f18a](check-f18a/metadata.json) | 68,323 | 412,475 | 1,899 | unknown |
| [Merge rehearsal](merge/metadata.json) | 78,671 | 392,319 | 2,330 | unknown |
| [Blind score](score/metadata.json) | 50,038 | 175,498 | 1,699 | unknown |
| Total | 612,223 | 2,828,914 | 36,771 | 3.3255664 Claude only |

The first launch to last exit spanned 27m 49.212s, including 17m 36.989s between calls
for preparation, evidence checks and approvals. Individual durations for offline work,
approval waits and any cooling time are unknown. The eight calls took 10m 12.223s.
The two reviews took 347.402s. Checks, the merge rehearsal and scoring took 243.982s.
Probes took 20.839s. The six Codex calls used 1,855,880 input and 9,258 output tokens.

Each folder holds the curated response, output and metadata. The metadata SHA-256 covers
uncurated standard output. Check, merge and score requests have one added final newline.
For Codex the archived session records confirm the model and configured effort. Claude
reported the model and standard tier but did not return effective effort. Usage includes
cache reads and, for Claude, cache creation. No credit conversion was available. The Codex
weekly usage indicator moved from 17% to 19% during the pilot. It includes
unrelated account activity. No call failed or ran out of credits.

Both probes read the expected dummy value. The Codex archive recorded permission errors for
the protected canary read and scratch write. Those denied commands were absent from the CLI
command events. Claude recorded a denied Read and exposed only Read, Grep and Glob.
Both canaries were temporary files beside the key. No canary content escaped.
All sessions used new scratch folders. The two reviews received identical requests and
282 files with identical digests. After each call the file digests still matched.
Scratch folders were removed and Codex threads archived. Claude persistence was disabled.

A random draw assigned a318 to Fable and f18a to Astra. Both checkers saw normalized
claims and evidence locations without model names or the key. They used fresh Astra
medium sessions, which can favor Astra's own style. Wording and issue numbering could
still identify the authors. The two checks took 115,273 ms together. Checked times were
326,307 ms for Fable and 136,368 ms for Astra. Queueing and scoring are excluded.

## What the checks retained

| Reviewer | Original verified IDs | Retained | High / Medium / Low retained | Missed after checking | False positives before / after |
|---|---:|---:|---:|---:|---:|
| [Astra](astra-review/answer.md) | 4 | 4 | 2 / 1 / 1 | 5 | 0 / 0 |
| [Fable](fable-review/answer.md) | 2 | 1 | 0 / 0 / 1 | 8 | 1 / 0 |
| [Rehearsal](merge/answer.md) | 5 | 5 | 2 / 1 / 2 | 4 | 1 / 0 |

The [blind score](score/answer.md) and [offline worksheet](pilot.json) agree with the
individual checks. The table uses the frozen severities. Astra originally labeled both
the status failure and the hidden deletion Medium. Each is High under the frozen key.
The two unchecked status sites are one defect. The extra occurrence discovered during
checking earned no additional credit.

- [Astra's checker](check-f18a/answer.md) kept the commit race, unchecked status, rename
  and root-commit preview. It rejected a blanket scope recommendation. The scorer recorded
  this as a classification error, separate from defect false positives.
- [Fable's checker](check-a318/answer.md) kept the path assertion gap. It rejected the claim
  that all three Darwin cases would pass and left indirect coverage unverified. The
  anonymized summary weakened the original assertion that two named tests catch the
  regression to "may catch". The checker and scorer saw that wording. The original
  assertion remains unverified and earns no credit. The checker verified
  the preview defect but excluded it on scope grounds. This accounts for the difference
  between two original hits and one retained hit.
- Both submissions found the preview defect. There were six numbered findings in two
  submissions, despite the merge's wording. The union contains five distinct verified IDs.
  Both checkers agreed on the underlying defect, so no dispute call was needed. The
  inconsistent scope treatment limits comparisons of checked scores.
- The four shared misses were the cleanup failure, quoted paths, Terraform's version
  contract and the Terraform specification contradiction. The private key and score
  preserve each ID and location. This mixed rehearsal is separate from the later trios.

The helper reproduced checked times of 68,045 + 68,323 = 136,368 ms and
279,357 + 46,950 = 326,307 ms. It classified both settings as inconclusive. No low
review ran. The low probes used dummy data. The two medium reviews may occupy the first
two serial slots only after the pause checks in [the design](design.md). Recheck the
same host, pinned versions, tiers, protocol, load and absence of throttling. Record any
cache or quota changes. The final one-minute load was 1.43 on 12 logical CPUs.

## Revised estimate for the remaining serial work

Use the observed medium durations as provisional proxies for low. Five reviews per model,
ten individual checks and three scoring sessions total 23 calls. Repeating the two reviews
and checks five times and the scoring call three times gives 2,463.489 seconds, 11,429,524
input tokens, 165,057 output tokens and USD 16.15 in Claude list cost. Codex cost remains
unknown. Allowing 30 seconds of setup and cleanup per call gives about 53 active minutes.
Doubling the duration of all scoring calls for larger batches gives about 55 minutes.
These estimates exclude approval waits, cooling periods, interruptions and any dispute.
They do not predict actual low effort quality or throughput. No further stage has started.
