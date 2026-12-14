# parle Plan

## Ideas To Explore

Highest IE number used: 29

### Deferred

### Open

- IE29: Make each `parle ask` answer as close to real time as it can, and make an exchange start and end fast.
  Measure first: split one ask into parle's work before the reviewer starts, the reviewer CLI's start, the
  model's turns, and parle's work after the answer. The first step shipped: each line of `exchanges.jsonl`
  now holds parle's setup time, the CLI's start, and the count of turns or commands. The local measurements
  in `benchmarks/local-exchange.md` cover first and resumed asks, work after the answer and `parle end`
  with fake reviewers. Next, read the new fields from real asks before choosing an area.
  On 2026-12-14 the exchange records held about 280 asks:
  the median was 81 seconds for Codex at `high` and 115 seconds for Claude Opus at `high`, and the one
  Claude ask at `low` took 7 seconds. Then explore four areas, in this order.
  First, the fastest model and effort pair for each reviewer type, measured on the frozen benchmark, and
  whether several fast asks, merged, find as much as one slow ask in less time.
  Second, fewer reviewer turns: Codex asks average 718,000 input tokens, which points to many file reads, so
  test the diff and small `-f` files placed in the request text.
  Third, reviewer CLI options: for Claude, `--bare`, `--no-session-persistence`, `--system-prompt`,
  `--exclude-dynamic-system-prompt-sections`, `--fallback-model`, and one warm process fed through
  `--input-format stream-json`; for Codex, `--ephemeral` and `exec --remote` to a running app server; for
  both, a fast mode or service tier, if the command line can set one.
  Fourth, parle's own path: the `--version` probe and the `ps` calls on every ask, the locks, the staging
  copy, the masking scan, and the `codex archive` call in `parle end`. Judge a Rust rewrite only from these
  numbers. On 2026-12-14 the Director reopened two settled decisions for this idea: the `high` default
  effort, and that parle pins no model.

