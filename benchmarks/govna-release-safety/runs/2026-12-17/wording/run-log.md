# Call log for the December 17 wording trial

The [design](design.md) was fixed before A1. Its SHA-256 is
`a623e7783ad30f2f2b6492284e102200e9f6a0076944e05c6fd676a706fd6975`.

## Commands

Each row below used its own private folder from `parle folder`. In the command pattern,
`<build>` is the scratch executable in the row, `<folder>` is that folder and `<run>`
is the row label. All calls ran from the same scratch copy of the reviewed tree.
I saved each answer and closed each session with `parle end` before the next review.

```text
<build> ask -d -b a76acdb50315ab8fbb80a536df4be0c5695ab4e6 \
  -f build.sh \
  -f govna/ac113-shared-release-core.md \
  -f govna/canon-baseline.txt \
  -f govna/canon-spec.md \
  -f govna/metadata.txt \
  -f history.md \
  -f internal/buildtest/build_test.go \
  -f internal/buildtest/release_core_test.go \
  -f internal/canon/assets/build-scan/release-core.sh \
  -f internal/canon/assets/overlays/code/stacks/go/build.sh.tmpl \
  -f internal/canon/assets/overlays/code/stacks/rust/build.sh.tmpl \
  -f internal/canon/assets/overlays/code/stacks/swift/build.sh.tmpl \
  -f internal/canon/assets/overlays/code/stacks/terraform/build.sh.tmpl \
  -f internal/canon/assets/overlays/doc/files/build.sh.tmpl \
  -f internal/canon/canon.go \
  -f internal/canon/testdata/render-golden.txt \
  codex <folder>/request.txt <folder>/<run>.md
```

## Evidence at delivery

Times are UTC on 2026-12-17. The start and end include the local work around the reviewer call.
The score uses the recorded `duration_ms` in [records.jsonl](records.jsonl), in the same order.
The log position counts all entries appended since the trial began, including unrelated ones.

| Run | Log position | Start | End | Build SHA-256 | Prompt SHA-256 |
| --- | ---: | --- | --- | --- | --- |
| A1 | 1 | 16:21:33.110 | 16:23:20.196 | `d0a1e1f0fff3dedb6ba1aa10693b9542edddd0ab77bf79f85959855806b33a69` | `05dbab176015a0cdc5817f2c147ca401eded3fd7df3c054f5cb785dd4ca7965f` |
| B1 | 2 | 16:23:44.165 | 16:25:24.687 | `c8929b20a0b03404c964d50698618ad882919c49155f427557c191ed32eabb3e` | `76b6e448552593f7b3f2dfbd6b78504f95b0898b99419aa0fe049b97cec09a0c` |
| A2 | 4 | 16:26:11.343 | 16:27:58.255 | `d0a1e1f0fff3dedb6ba1aa10693b9542edddd0ab77bf79f85959855806b33a69` | `05dbab176015a0cdc5817f2c147ca401eded3fd7df3c054f5cb785dd4ca7965f` |
| B2 | 6 | 16:28:47.499 | 16:30:50.787 | `c8929b20a0b03404c964d50698618ad882919c49155f427557c191ed32eabb3e` | `76b6e448552593f7b3f2dfbd6b78504f95b0898b99419aa0fe049b97cec09a0c` |
| A3 | 8 | 16:31:06.361 | 16:33:08.290 | `d0a1e1f0fff3dedb6ba1aa10693b9542edddd0ab77bf79f85959855806b33a69` | `05dbab176015a0cdc5817f2c147ca401eded3fd7df3c054f5cb785dd4ca7965f` |
| B3 | 9 | 16:33:48.289 | 16:35:25.640 | `c8929b20a0b03404c964d50698618ad882919c49155f427557c191ed32eabb3e` | `76b6e448552593f7b3f2dfbd6b78504f95b0898b99419aa0fe049b97cec09a0c` |

For every handoff the scratch build compared the prompt suffix and each staged path and hash
to its expected input. The 16 shared copies matched the file table in the design on every call.
All six diffs had SHA-256 `be92548a329f5c315bdf6c14bd41202763ed795f20396ff39b09b2d4d6de8e09`.
All six prompts had SHA-256 `05dbab176015a0cdc5817f2c147ca401eded3fd7df3c054f5cb785dd4ca7965f`
after restoring A's first question. The diff headers covered 14 modifications and three additions
relative to the frozen base. The separate untracked-file notice listed only the plan for the
release core because the local index already tracked the other two additions.

## Exchange log reconciliation

I checked the command history against all nine entries added to the shared exchange log
from before A1 through the end of scoring at 16:36:12 UTC.
The six trial entries match the six starts, commands and request hash. Each used an explicit
reviewer. The six local session identifiers were distinct and none resumed. There was no
seventh call for checking, scoring or replacing an answer.

Positions 3 and 5 were a different caller's failed default selection and fallback. Both began
during A2 at 16:26:30 and 16:26:31 UTC. They share a different request hash. A2 held its
caller's exclusive lock for that interval (`internal/consult/consult.go:1187-1191`).
A named reviewer also cannot fall back. Position 7 resumed a default session at 16:31:43 UTC
while A3 held the same lock. No other entry needed exclusion.

## Installed command after the trial

The installed `parle` still had SHA-256
`4ef5f729fabaae4c834a3bccd796e8c9b9e24579ba38a3e7c0cf4dedc4e9b394`
after the trial and the full build. It matches the pre-trial hash in the design.
`git status --short -- cmd internal` listed no changes.

## Answer copies

The hashes below cover the original answers. The saved copies have a final newline.
The last column lists lines where two trailing spaces were removed. All other bytes are
unchanged. Reversing those whitespace edits gives the original hashes.

| Answer | Original SHA-256 | Trimmed lines |
| --- | --- | --- |
| [A1.md](A1.md) | `0570c44434c4970fe1759a7b6f7008f04530502d2f40e627dce391caf8259253` | - |
| [B1.md](B1.md) | `16b5c434ddc87b22ff2eced9ba013f8dc95ca289e6de4e6fb8bb24e31fcc126c` | 1, 4-8, 11-15, 18-22, 25-27, 30-33, 36-37, 40 |
| [A2.md](A2.md) | `eedee131bdf93a3f120e7ee93e79a151a5da6a3dade6e0360e51b459cabbd2e7` | 1, 10, 18, 26, 34 |
| [B2.md](B2.md) | `00d0521e084dc056b2e34409c1506c0996a1d3327110d15ca09988154329e6e9` | - |
| [A3.md](A3.md) | `8f12dc7b7c900fb5ab937d26783044bc7dabc576f1360826c7980469e314718e` | - |
| [B3.md](B3.md) | `6081aaef20ffcd12bc9cacad80417b84eb5453e36b032b6d312c5dc8fed56559` | - |

The per-call records omit personal paths, IDs, command counts and setup timings.
Raw prompts and unrelated exchange records stay outside the repository.
