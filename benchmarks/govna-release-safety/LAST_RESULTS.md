# Last Results

Latest review for each model and effort on the frozen [govna](https://github.com/queone/govna) benchmark. Table times use America/New_York.

## December 17 review wording trial

**Do not adopt the proposed wording.** It caught the cleanup failure in two of three reviews.
The current question caught it in one of three. The [decision rule](runs/2026-12-17/wording/design.md)
required a gain of at least two. Two reviews with the current question spotted a gap in a path
check. None with the proposal did. See the [six scores](runs/2026-12-17/wording/assessment.md).

The final call ended at 11:35. This was a one-time exception to the benchmark deferral.
All six calls requested `gpt-6.2-astra` at `high` through `parle`. The earlier study used different
inputs and called the reviewer directly. Its tables remain separate.

## December 14 fresh serial reviews

Last run: **2026-12-14 18:23** · Table refreshed: **2026-12-14 18:37**

AC35 closed after the serial study. Both serial merges are canceled. Parallel and further model
benchmarks are deferred. Astra low is the leading routine-review candidate. Production defaults stand.

All 12 reviews completed. The table shows the latest attempt per setting in `ac35-v2-serial`.
See the [serial assessment](runs/2026-12-14/serial/assessment.md) for all three pairs per model,
checking time, coverage, variation and costs. Astra low merits confirmation on other cases.
Fable medium missed the quality minimum. Both pilot reviews remain separate.

| Model | Effort | End time | Review | USD | Status | Known + new retained | Evidence |
|---|---|---|---:|---:|---|---|---|
| gpt-6.3-astra | low | 2026-12-14 18:11 | 50.087s | unknown | completed | 3 + 0 | [Answer](runs/2026-12-14/serial/slot-8/answer.md) / [Output](runs/2026-12-14/serial/slot-8/output.json) |
| claude-fable-5-2 | low requested | 2026-12-14 18:16 | 289.309s | 3.4137456 | completed | 3 + 1 | [Answer](runs/2026-12-14/serial/slot-9/answer.md) / [Output](runs/2026-12-14/serial/slot-9/output.json) |
| gpt-6.3-astra | medium | 2026-12-14 18:17 | 68.542s | unknown | completed | 3 + 0 | [Answer](runs/2026-12-14/serial/slot-10/answer.md) / [Output](runs/2026-12-14/serial/slot-10/output.json) |
| claude-fable-5-2 | medium requested | 2026-12-14 18:23 | 388.732s | 5.00661 | completed | 1 + 3 | [Answer](runs/2026-12-14/serial/slot-11/answer.md) / [Output](runs/2026-12-14/serial/slot-11/output.json) |

## December 14 serial pilot

Only the two medium reviews count here. Both completed. The [assessment](runs/2026-12-14/assessment.md)
separates probes, checks, scoring and the merge rehearsal. Codex session records confirm its
configured effort. Claude returned the model but did not report effective effort.

| Model | Effort | End time | Review | Reported USD | Verified before / after checking | Evidence |
|---|---|---|---:|---:|---:|---|
| gpt-6.3-astra | medium | 2026-12-14 14:33 | 68.045s | unknown | 4 / 4 | [Answer](runs/2026-12-14/astra-review/answer.md) / [Output](runs/2026-12-14/astra-review/output.json) |
| claude-fable-5-2 | medium requested | 2026-12-14 14:38 | 279.357s | 3.2303192 | 2 / 1 | [Answer](runs/2026-12-14/fable-review/answer.md) / [Output](runs/2026-12-14/fable-review/output.json) |

## Historical variants

| Model                | Effort | Date/time        | Duration |        Cost | Findings                                                                           |
| -------------------- | ------ | ---------------- | -------: | ----------: | ---------------------------------------------------------------------------------- |
| **Anthropic Claude** |        |                  |          |             |                                                                                    |
| claude-opus-5-5      | medium | 2026-12-07 21:53 |   03m40s |       $1.63 | [0 findings](runs/2026-12-07/opus-medium/output.json) (three notes)                |
| claude-opus-5-5      | high   | 2026-12-07 22:06 |   03m59s |       $1.64 | [2 Low](runs/2026-12-07/opus-high/output.json) (1 unverified)                      |
| claude-opus-5-5      | xhigh  | 2026-12-07 21:59 |   10m01s |       $3.99 | [2 Low](runs/2026-12-07/opus-xhigh/output.json)                                    |
| claude-fable-5-2     | medium | 2026-12-07 22:34 |   03m21s |       $2.96 | [1 Low](runs/2026-12-07/fable-medium/output.json)                                  |
| claude-fable-5-2     | high   | 2026-12-07 22:35 |   04m00s |       $3.93 | [Incomplete](runs/2026-12-07/fable-high/output.json) (spend limit)                 |
| claude-fable-5-2     | xhigh  | 2026-12-07 22:35 |   04m00s |       $4.07 | [Incomplete](runs/2026-12-07/fable-xhigh/output.json) (spend limit)                |
| **OpenAI Codex**     |        |                  |          |             |                                                                                    |
| gpt-6.1-sol          | medium | 2026-12-08 10:09 |   01m08s | Unavailable | [0 findings](runs/2026-12-08/gpt-6.1-sol-medium-retry/output.json)                 |
| gpt-6.2-sol          | medium | 2026-12-08 09:28 |   02m21s | Unavailable | [3 Medium, 1 Low](runs/2026-12-08/gpt-6.2-sol-medium/output.json)                  |
| gpt-6.2-astra        | medium | 2026-12-08 09:30 |   01m44s | Unavailable | [4 Medium, 1 Low](runs/2026-12-08/gpt-6.2-astra-medium/output.json) (1 unverified) |
| gpt-6-luna           | medium | 2026-12-08 09:31 |   01m05s | Unavailable | [0 findings](runs/2026-12-08/gpt-6-luna-medium/output.json) (source review only)   |

## Anthropic Claude

Claude CLI `2.1.339` confirmed each model and recorded the requested effort. Opus used the default model.
The final transcript message supplies the end time, the shell measured duration, and the CLI reported list cost.

Some Claude reviews ran concurrently, which can affect duration. Findings count each issue as the reviewer reported it.
For example, Opus xhigh grouped two path-handling problems into one finding.
See the [source assessments](known-findings.md) for details.

## OpenAI Codex

Codex CLI `0.173.0` ran each review separately in a fresh, read-only session. Model and effort reflect the requested settings.
The CLI returned token counts for completed reviews but no dollar cost for these ChatGPT-account runs.

GPT-6.1-Sol completed on its second attempt after the first reached a usage limit.
The [full run history](results.jsonl) preserves both attempts and their outputs.

[Benchmark procedure](README.md) · [Fixture provenance](fixture/manifest.json)

Fixture tree SHA-256: `57bfac5a9a3f4f1fbf90962be29f46c25d228f1682262f863f885f51e26fcfce`.
