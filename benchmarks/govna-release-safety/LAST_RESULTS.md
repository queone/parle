# Last Results

Latest attempt per model and effort for the frozen govna benchmark.

Last attempt ended: **2026-12-08T03:35:12.714Z** (historical reviewer-message boundary).
Table refreshed: **2026-12-08T13:14:46+00:00**.

Fixture tree SHA-256: `57bfac5a9a3f4f1fbf90962be29f46c25d228f1682262f863f885f51e26fcfce`.

## Historical Claude read-tools profile

Claude CLI `2.1.339`; plan mode; Read/Grep/Glob only; MCP disabled; inherited user configuration.
Effective effort was not returned; labels below are the explicit requested settings.
Opus inherited its model default; output confirmed `claude-opus-5-5`.
Fable explicitly requested and reported `claude-fable-5-2`.

| Reported model | Requested effort | Date/time last run (UTC) | Wall seconds | Reported USD | Status | Discoveries | Evidence |
|---|---|---|---:|---:|---|---|---|
| `claude-opus-5-5` | medium | 2026-12-08T02:53:01.203Z | 220 | $1.63 | completed | No new findings; three notes | [answer](runs/2026-12-07/opus-medium/answer.md), [output](runs/2026-12-07/opus-medium/output.json) |
| `claude-opus-5-5` | high | 2026-12-08T03:06:35.108Z | 239 | $1.64 | completed | One source-confirmed assertion gap; case-variant claim unverified | [answer](runs/2026-12-07/opus-high/answer.md), [output](runs/2026-12-07/opus-high/output.json) |
| `claude-opus-5-5` | xhigh | 2026-12-08T02:59:22.829Z | 601 | $3.99 | completed | Version-contract gap; path encoding/rename handling; assertion and spec notes | [answer](runs/2026-12-07/opus-xhigh/answer.md), [output](runs/2026-12-07/opus-xhigh/output.json) |
| `claude-fable-5-2` | medium | 2026-12-08T03:34:33.537Z | 201 | $2.96 | completed | Git-quoted path handling | [answer](runs/2026-12-07/fable-medium/answer.md), [output](runs/2026-12-07/fable-medium/output.json) |
| `claude-fable-5-2` | high | 2026-12-08T03:35:12.272Z | 240 | $3.93 | incomplete (spend limit) | No completed review | [answer](runs/2026-12-07/fable-high/answer.md), [output](runs/2026-12-07/fable-high/output.json) |
| `claude-fable-5-2` | xhigh | 2026-12-08T03:35:12.714Z | 240 | $4.07 | incomplete (spend limit) | No completed review | [answer](runs/2026-12-07/fable-xhigh/answer.md), [output](runs/2026-12-07/fable-xhigh/output.json) |

Times are transcript message boundaries; wall seconds come from separate shell timings.
Reported costs are CLI list-cost figures, not confirmed billed charges.
Both interrupted Fable attempts incurred reported cost but returned limit errors; they have no completed findings.
There is no earlier completed Fable high or xhigh attempt in the preserved history.

Original reported Low-finding counts were 0, 2, 2, and 1 for the four completed reviews.
Those counts differ from verified discovery counts: the high case-variant claim is unverified,
and the xhigh path-handling finding combines two subcases.
See [known findings](known-findings.md) for frozen source evidence and dispositions.

These are single samples with different concurrency: Opus medium/xhigh ran together, high alone,
and Fable efforts together. Runtime and discovery counts do not establish a universal model ranking.

[Full run history](results.jsonl) | [Repeat and refresh procedure](README.md) | [Fixture provenance](fixture/manifest.json)

Future permission, configuration, prompt, or fixture variants get separate tables.
A newer failure remains visible and links the last completed attempt; refreshing this table runs no model.
