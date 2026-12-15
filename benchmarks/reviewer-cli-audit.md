# Can parle get an equally useful review sooner?

We are not pursuing a faster service tier for either reviewer. Claude fast mode bills usage
credits outside the subscription, and the Director will not pay for usage credits. Codex Fast is
also not pursued. The desk check below records each tier's price, a ceiling on its gain and the
facts still unknown. Inline delivery of a small attachment is a small estimated gain that we are
not pursuing. Neither has a measured completion-time gain at equal review quality in parle. Keep
production defaults.

## What working reviews show

At the audit cutoff, before consultation on this report, the local `exchanges.jsonl` contained
360 records. Of those, 351 calls exited zero with no reported error.
The table uses the 55 on the installed CLI versions with a known first/resumed flag. Nine older
Claude calls and 287 calls without a recorded CLI version fall outside it. These are working
requests of differing sizes and difficulty, not matched trials. All five rows requested high effort.
Claude reported `claude-opus-5-5` with no model specified. Codex did not confirm a model.

| CLI and model request | Ask | Calls | Median duration, s (min-max) | Median early interval, s (% of duration) | Median turns or commands |
|---|---|---:|---:|---:|---:|
| Claude 2.1.347, default | First | 25 | 148.975 (76.867-475.528) | 0.215 (0.092%) | 9 turns |
| Codex 0.177.4, default | First | 11 | 146.248 (91.365-284.142) | 0.102 (0.070%) | 40 commands |
| Codex 0.177.4, default | Resumed | 6 | 78.932 (17.873-152.419) | 0.223 (0.262%) | 15.5 commands |
| Codex 0.177.4, gpt-6.3-astra | First | 9 | 117.289 (44.019-271.105) | 0.092 (0.082%) | 39 commands |
| Codex 0.177.4, gpt-6.3-astra | Resumed | 4 | 47.881 (26.603-61.920) | 0.197 (0.432%) | 13.5 commands |

`duration_ms` runs from entry into the reviewer adapter through child exit, parsing and session
ID handling. Setup, including staging and version checks, precedes it. Session archiving runs
outside the review interval and contributes nothing to these figures. The early interval is
Claude's reported time to request or time until parle saw Codex's first event byte (10 ms polling).
Each percentage is the median of the interval divided by the same call's duration. Neither
interval measures time to a useful answer. No tagged resumed Claude calls support an estimate.

The separate [frozen reviews](govna-release-safety/runs/2026-12-14/serial/assessment.md)
recorded 209 Claude turns and 237 completed Codex commands across six reviews each at low or
medium effort. Neither counter identifies file reads. Of 9,152,676 input tokens, 8,086,316
were cache reads, 856,360 cache creation and 210,000 other input. The working ledger combines
input categories. Token totals cannot price an avoidable read in seconds.

## Changes worth checking

1. **Both CLIs: consider an optional faster service tier for the same model and effort.**
   This ranks first for potential seconds saved because it targets generation on every eligible
   turn. Claude reported a median 148.109 s of API time (median 99.42% of the same call's duration)
   on Opus first asks. Parle currently requests no tier. Implementation is small, but provider
   and billing changes add upkeep. The gain is unmeasured. The desk check below gives the price,
   the request step, the confirm step where known, and a rough ceiling against the 148.975 s Claude
   first-ask median and
   the explicit Astra first/resumed medians of 117.289/47.881 s. The ledger cannot establish
   eligibility for default-model Codex calls.
2. **Claude: test prompt-cache reuse only if repeated fresh requests show sizeable cache creation.**
   The installed help says `--exclude-dynamic-system-prompt-sections` moves machine-specific text
   into the first user message. It defaults off. This can share a longer system prefix across
   sessions without removing the fixed review rules. It does not shorten the input. Claude already
   reuses its system prompt within a conversation by default. Cache creation attributable to
   that prefix is unknown on Opus high. Neither seconds nor percentage saved can be inferred
   against the 148.975 s first-ask median. Fable's separate token counts cannot fill this gap.
   One flag, low upkeep. Compare fresh, written and cached tokens alongside completion time on
   independent first asks. Do not pool callers' session state or relax scratch boundaries.

**Smallest useful validation.** For a tier or cache test, if authorized, use one short
representative review with known defects per affected CLI, and change one setting at a time.
Keep input, CLI, model and requested effort fixed, use fresh sessions and reverse order on a repeat
if promising. Match prior context for a resume check. Compare time to completed answer and the
available cache categories. In a tier test, record the tier that each response reports. Score verified
defect identities, misses and false positives blind to the setting.
For every candidate, repeat the read/write and cross-caller isolation checks with personal
configuration, hooks and extra tools excluded. Check explicit session IDs, timeout and error
handling, interrupted-answer recovery, final answer, usage and timing fields against today's
adapter. One pair screens a candidate; require a repeatable gain and comparable findings before
adoption.

## Faster service tiers: desk check

Checked on 2026-12-15 against provider documents, the installed help, each CLI's status command
and saved results, for `claude-opus-5-5` and `gpt-6.3-astra` at high effort. The check made no
model call. "Unknown" marks a fact that these sources do not settle. The provider pages show no
publication date.

Sources: [Claude Code fast mode](https://code.claude.com/docs/en/fast-mode),
[Claude API fast mode](https://platform.claude.com/docs/en/build-with-claude/fast-mode),
[Claude pricing](https://platform.claude.com/docs/en/about-claude/pricing),
[Codex speed](https://learn.chatgpt.com/docs/agent-configuration/speed),
[Codex pricing](https://learn.chatgpt.com/docs/pricing),
[versioned Codex settings](https://github.com/openai/codex/blob/rust-v0.177.4/codex-rs/core/config.schema.json)
and the [frozen reviews](govna-release-safety/runs/2026-12-14/serial/assessment.md).

### Claude 2.1.347: fast mode

- **Availability.** The status command reports a claude.ai login on a Max plan. The documents
  offer fast mode to Max plans through usage credits only, and the account must have usage
  credits turned on. Status does not show that setting, so confirmed access is unknown.
- **Price.** Opus 5.5 costs $8 input and $40 output per million tokens in fast mode, against $4
  and $20 at standard speed: 2x on every token class, with cache multipliers on top. A
  subscription pays from usage credits even when plan usage remains, while standard reviews draw
  on the plan allowance. So each fast review is billed in full. The saved Opus high review
  reported $1.64 at list price, about $3.29 at fast rates. Fast and standard speed keep separate
  prompt caches, so a fast review cannot reuse a cache written at standard speed.
- **Request.** Add `--settings '{"fastMode":true}'` to each `claude -p` call. It applies to that
  process alone and is not saved. It needs v2.1.205 or later. The installed help says `--settings`
  still applies under `--restricted`. Set it from the first ask: turning it on later bills the
  conversation so far as a fast cache write. The documents do not cover `--resume`: unknown.
- **Confirmation.** The API documents `usage.speed` as `fast` or `standard`. The CLI's final JSON
  holds that field, and all 14 saved Claude outputs record `standard`. That the CLI reports
  `fast` there is likely but unconfirmed. Parle does not read the field today. On a fast rate
  limit or empty usage credits the CLI continues at standard speed and price. The documents
  describe a notice for stream-json output only, and parle uses json, so `usage.speed` is the one
  signal we know of. Whether it shows a fallback partway through a call is unknown.
- **Isolation and sessions.** The documents name no effect on tools, permissions, session IDs,
  resume or recovery. The CLI checks availability with a request to `api.anthropic.com`.

The documents say fast mode raises output tokens per second by up to 2.5x, and that the gain is
in that rate, not in the time to a first token. Saved outputs count thinking as output. At 2.5x,
generation takes 40% of its standard time, so a rough ceiling is 60% of API time:
0.6 x 148.109 = 88.9 s on the median first ask, 59.7% of the 148.975 s median. It holds only if
the workload stays the same. The saved results do not split API time between generation and
waiting. The 25 first asks reported a median 15,740 output tokens, at a median 105.8 tokens per
API second (79.1-109.4), and the three saved Opus reviews gave 106.6 to 110.0. That steady rate
fits generation filling most of the time, but does not prove it. Each second that is not
generation lowers the saving by 0.6 s. No resumed Claude cohort exists, so the resumed ceiling
is unknown.

### Codex 0.177.4: Fast speed

- **Availability.** The status command reports a ChatGPT login and no plan. The documents say Fast
  works in the Codex CLI with ChatGPT sign-in and supports GPT-6.3 Astra, and that "the speeds you
  see depend on your plan and permissions". The plan and confirmed access are unknown.
- **Price.** Fast costs 2x the standard rate for GPT-6.3 Astra, for included plan usage and for
  credits. Standard rates are 200, 10 and 1,000 credits per million input, cached input and output
  tokens. Fast uses more of the plan's allowance or credits; past the included limits, available
  credits let work continue. ChatGPT Business pays the standard rate through 2026-12-31. The
  saved Astra medium reviews work out to about 15 credits
  each at standard rates and 30 at Fast. Codex reports no charge, and the ledger combines input
  classes, so the cost of a working review is unknown.
- **Request.** Add a `-c 'service_tier="..."'` override to each `codex exec` and
  `codex exec resume` call. The versioned schema describes the key as the tier "for new turns",
  gives `default`, `priority` and `flex` as examples, and says legacy `fast` also works. Parle
  passes `--ignore-user-config`, so a saved `/fast` choice never reaches a review. The speed page
  names `/fast` alone. Which value selects Fast, `priority` or `fast`, is unknown. The installed
  help marks `-c` as a deprecated override and offers no tier flag.
- **Confirmation.** Unknown. The documents name no response field, and neither the saved Codex
  outputs nor the events that parle parses hold one.
- **Limits, fallback, isolation, sessions and recovery.** Not documented: unknown.

The documents list Fast as 1.5x the standard speed of the same model, in generated tokens.
Generation then takes two thirds of its standard time, so a rough ceiling is one third of the
duration: 39.1 s of the 117.289 s first-ask median and 16.0 s of the 47.881 s resumed median. It
holds only if the workload stays the same. This ceiling is loose. First asks ran
a median 39 commands, and command time gains nothing. The saved results do not split generation
from commands. First asks reported a median 3,446 output tokens, 29.4 per second of duration, and
the documents give no standard rate to turn that count into seconds. A tighter ceiling is unknown.

### Trial or not

- **Claude: not pursued.** Premium 2x list price, billed in full to usage credits outside the
  subscription, about $3.29 for a review the size of the saved Opus high run. The Director will
  not pay for usage credits. Rough ceiling 88.9 s per first ask (59.7%).
- **Codex: not pursued.** Premium 2x allowance or credits, or none on ChatGPT Business
  through 2026-12-31. Rough ceiling 39.1 s per first ask (33.3%) and 16.0 s per resumed ask, both
  loose. We know of no response field that confirms the tier served.

## Where an invocation change has little support

- **Inline delivery of one small attachment: a small estimated gain, not pursued.** Today the
  request names a staged copy, so the reviewer must fetch it. Putting its masked snapshot in stdin
  removes at most one read, and the reviewer may still reread the staged copy. Each figure here
  is an average from the table above, not a strict bound. Codex first asks average
  146.248 / 40 = 3.7 s (2.5%) per command on the default model and 117.289 / 39 = 3.0 s (2.6%) on
  `gpt-6.3-astra`. Claude first asks average 148.975 / 9 = 16.6 s (11.1%) per turn. A read that
  removed a whole average turn would pass a screen of 5 s and 10%. Claude can batch reads within
  a turn, so a smaller saving is likely, but the evidence does not settle it. The
  [frozen reviews](govna-release-safety/runs/2026-12-14/serial/assessment.md) on identical input
  ranged from 65.5 to 74.5 s (Astra medium) and from 262 to 389 s (Fable medium), three runs each.
  One pair per provider cannot reliably tell a gain this small from run-to-run variation. No such
  runs exist for Opus or for high effort. We spent no paid calls on it.
- **Startup and authentication.** `internal/consult/reviewer.go` launches a fresh pinned process
  in scratch. Claude uses `-p --restricted`, plan permissions, only Read/Grep/Glob, strict MCP
  config and an MCP tool denylist. Codex uses `exec -C` or `exec resume`, ignores user config,
  skips the Git check, disables analytics and supplies a read-only profile and shell instructions.
  Preserve these settings. Claude's `--bare` skips keychain reads and changes supported auth.
  Replacing the default system prompt or disabling read tools could suppress useful findings.
  Even eliminating the entire measured pre-request interval would save a median 0.215 s on Claude
  first asks. Installed version checks took 0.010 s (Claude) and 0.009 s (Codex) before reviewer
  timing. Keep the identity check on each call. [Local measurements](local-exchange.md).
- **Response handling.** Claude returns final JSON with answer, errors and usage. Codex already
  streams JSON events and writes the final answer with `-o`. Parle uses those events for thread
  ID recovery, errors, command counts and timing. Streaming partial prose advances visibility;
  no evidence shows it advances a verified, publishable answer. Keep final-answer publication.
- **Process reuse.** Both adapters already resume by explicit ID in a fresh process. Claude's
  streaming input/output and a Codex app server over stdio are possible transports for a live
  process. In the explicit Astra resume cohort the entire pre-event interval was only 0.197 s
  (0.432%) at the median. Later initialization and context loading are unmeasured. The shorter
  resumed durations cannot establish a warm-process benefit. Defer both transports unless the
  same session shows material avoidable delay. A future prototype must prove per-caller process
  ownership, scratch refresh, pinned identity, timeouts, crash/restart recovery, session IDs,
  error and usage reporting before replacing either one-shot adapter.
  [Codex app server](https://developers.openai.com/codex/app-server/).

The installed help checks used a temporary home and working directory, an empty inherited
environment, a network-denied sandbox and a ten-second timeout. The audit used aggregate
ledger fields, public documentation and existing shareable results. It required no model calls.
The tier desk check also ran each CLI's status command in the real home. It kept the login type
and plan name alone.
