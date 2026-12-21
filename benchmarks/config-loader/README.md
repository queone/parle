# Config loader benchmark

On 2026-12-21, five reviews of one small change compared the new reviewer models with the ones they replace.
Each reviewer got the same [request](request.md) and the same six files, as they were at the tag `v0.53.0`.

| Model | Effort | Time | Input tokens | Output tokens | Findings | Answer |
|---|---|---|---|---|---|---|
| `claude-opus-5-5` | `high` | 2m 34s | 384,722 | 16,204 | 5 Low | [answer](answers/opus-5-5-high.md) |
| `claude-opus-5-6` | `high` | 1m 29s | 328,711 | 10,441 | 1 Medium, 4 Low | [answer](answers/opus-5-6-high.md) |
| `gpt-6.2-astra` | `high` | 0m 33s | 147,161 | 1,206 | 2 Medium, 2 Low | [answer](answers/astra-6.2-high.md) |
| `gpt-6.3-astra` | `high` | 2m 5s | 1,019,795 | 2,388 | 2 Medium, 3 Low | [answer](answers/astra-6.3-high.md) |
| `gpt-6.3-astra` | `low` | 0m 41s | 308,350 | 877 | 1 Medium, 3 Low | [answer](answers/astra-6.3-low.md) |

[The records](records.jsonl) hold the exact times and the CLI versions. Codex does not report its model, so its
model is the one that parle requested. Findings are the reviewers' own counts and labels.

## Who found what

| Finding | Opus 5.5 | Opus 5.6 | Astra 6.2 | Astra 6.3 `high` | Astra 6.3 `low` |
|---|---|---|---|---|---|
| A broken link above the config file hides it; fixed in v0.54.0 | Low | Medium | - | - | - |
| `..` after a link in `$XDG_CONFIG_HOME` names another file | - | - | - | Medium | Medium |
| An unreadable saved model is dropped on resume | - | - | - | Medium | - |
| An unset `HOME` stops `ask` even with an absolute `$XDG_CONFIG_HOME` | - | - | Medium | - | - |
| A path below something that is not a folder stops `ask` | - | Low | - | - | - |
| `arch.md` claims too much about repositories | Low | Low | Medium | - | - |
| No test makes the read of a regular file fail; added in v0.54.0 | Low | Low | Low | Low | Low |
| No test repeats a top-level key | Low | - | Low | Low | Low |

Each reviewer also raised smaller points that only its own answer holds. The broken link was confirmed by a test.
The other faults come from reading the code, and nobody has reproduced them.

## What it shows

- Opus 5.6 found the same main fault as Opus 5.5 in 42% less time, and rated it higher.
- Astra 6.3 at `low` kept the `..` fault that `high` found, in a third of the time. It missed the saved model.
- No model found every fault, and neither Astra model found the broken link.

## Limits

- Each row is one run on one small change, and findings vary from run to run.
- The first four runs used `parle compare`. The `low` run used `parle ask` with `PARLE_EFFORT=low`.
- The request lists three settled points, so no reviewer had to find those.

## Repeat a run

Extract the tag into an empty folder, such as with `git archive v0.53.0 | tar -x -C FOLDER`. From that folder, send
[request.md](request.md) with `parle ask -m MODEL` or `parle compare`, and one `-f` for each of these files:

- `internal/consult/settings.go`
- `internal/consult/settings_test.go`
- `internal/consult/consult.go`
- `cmd/parle/main.go`
- `cmd/parle/main_test.go`
- `arch.md`
