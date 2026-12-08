# Last Results

Latest review for each model and effort on the frozen [govna](https://github.com/queone/govna) benchmark. Table times use America/New_York.

Last run: **2026-12-08 10:09** · Table refreshed: **2026-12-08 10:28**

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
