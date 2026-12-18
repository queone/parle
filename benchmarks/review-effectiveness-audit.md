# Faster, more reliable reviews with `parle`

Restored on 2026-12-18 from the session log that read it; the file was never committed. Its text below
the status table is unchanged. Each path and line number points at `v0.34.1`, not at the current tree. Its five
recommendations are the standing goals in `arch.md` Product Direction.

## Status at v0.45.0

| Point | Shipped | Left |
|---|---|---|
| 1. Wrong evidence | `--full` keeps the exchange's base (v0.35.0); the guide's stderr check for a partial diff (v0.41.0); an `ask -d` stops on missing work or a moved `HEAD` (v0.46.0) | Nothing |
| 2. Blank reviews | A blank answer fails the ask (v0.36.0) and a blank saved answer too (v0.38.0); a good answer stays until delivered (v0.42.1-v0.43.0) | Nothing |
| 3. Disprove findings | The request order in the guide (v0.42.0); the proposed question wording, tried and kept out (v0.37.1); each finding names its trigger, and its diff side (v0.48.0) | A sharper change question, decided by a five-case trial: IE34 |
| 4. Find the right command | Workflow first in the guide (v0.40.0); help per command from one synopsis (v0.37.0); a 118-word note and a one-line report (v0.44.0); the guide cut to its repeats under AOES and capped at 1,340 words (v0.45.0) | Nothing planned |
| 5. Code easy to verify | Question choice, delivery and base choice each in a function of their own (v0.44.1); a test that runs the guide's commands and checks what the reviewer gets (v0.47.1) | Nothing |

`v0.34.1` (`feb5967`), 2026-12-17. **Optimize for time to an accurate, checked review.**
Clearer instructions can prevent a review against the wrong commit. An output check can
prevent a blank review from passing. Stop compressing before a cut hides a condition,
exception or source of evidence. Speed gains remain unmeasured.

## How agents read

People use experience and can [look back to resolve ambiguity](https://pmc.ncbi.nlm.nih.gov/articles/PMC6802794/).
I use learned patterns to generate a response from the current context, one
[token](https://help.openai.com/en/articles/4936856-understanding-and-counting-tokens)
at a time. One identifier may span several tokens.
I can attend to earlier text, but [moving evidence within a long input can change accuracy](https://aclanthology.org/2024.tacl-1.9/).
Both readers can infer the wrong intent. An agent can also mistake quoted instructions for
orders or lose a condition when a conversation is summarized. Label evidence, keep conditions
beside actions and use one term per state.

Cut repetition at the same decision. Keep reminders where forgetting costs another review.
Abbreviations can cost more tokens. Counts below are words from CLI output and Go strings.

| Reader | What reaches it | Where to economize |
|---|---|---|
| Caller | `guide` 1,183 / `help` 834 if opened / reminder 165 per answered ask | Put the workflow first. Trim repeated reporting prose. |
| Reviewer | 195 fixed rule words plus access rules, file list, request and applicable questions | Remove redundant claims. Keep evidence, restrictions and exceptions. |

Shorter help saves the caller tokens. Neither screen enters the review automatically.
The header treats instruction files as data. Each attached diff asks which defects predate
the whole change. Codex also gets shell guidance (`internal/consult/consult.go:464-490,1355-1358`,
`internal/consult/reviewer.go:54-55,382`).

## Recommendations by impact

### 1. Prevent reviews of the wrong evidence

Start here because every revision depends on the base and available files.
On a clean checkout, `ask -d -b HEAD^` sent a fake reviewer a six-file diff. The next
`-d` found no edits. `-d --full` also found none because it switched to current `HEAD`.
Repeating `-d -b HEAD^` restored all six files in the diff.
Neither form resets the questions (`internal/consult/review.go:616-663`,
`internal/consult/consult.go:1263-1276`).

Replace 86 words at `cmd/parle/main.go:161-166` with 56. Give both recovery options in
`internal/consult/reviewed.go:30`. Use the resolved commit ID if the reference can move.

> The first `ask -d` per exchange sends the full change against HEAD by default
> (empty tree before any commit). For revisions, `-d` sends edits since the last delivered comparison.
> Unusable copies stop the ask. To resend everything, use `-d --full` for current HEAD or
> `-d -b REV` for a chosen commit. Check the base on stderr.

`cmd/parle/main.go:153` suggests plain follow-up on the same evidence. The conversation
resumes but each call replaces the scratch files (`internal/consult/consult.go:915-944`).
Use plain follow-up for clarification.
Reattach what needs rereading with `-f`, including relevant unchanged callers, tests and the plan.
Use `-p` to review the plan itself. Without a shared plan, only lost data or an exposed secret
can rate High and justify another round. Check stderr for missing or partial diffs.
Keep exit 3, cleanup and review limits explicit (`cmd/parle/main.go:202-233`).

### 2. Reject blank reviews before claiming success

Temporary Go probes used the repository's fake reviewers. Live frequency is unknown. Of
548 exit-zero records without a recorded error, three reported 1-10 output tokens. Token
counts cannot establish whether a final answer was blank.

| Simulated result | Observed effect |
|---|---|
| Missing or empty Claude result, whitespace Codex file | File asks succeeded. Stream and both `compare` sides also accepted blanks. |
| Blank first answer with plan and diff, same flags on retry | Saved copies advanced. Plain `-d` skipped the diff. Repeating `-b` resent it. Neither retry repeated plan or change questions. |
| Missing Codex file on a later full diff | `answered by` preceded failure. The ask counted. Copies stayed marked stale. Only the next plain `-d` gave the recovery hint. |
| Valid Codex text without a session ID | Despite "its answer stands", naming Codex delivered nothing. On a Claude caller's first automatic ask, Claude answered after Codex failed. One ask counted. |

See `internal/consult/reviewer.go:284-292,335-357,397-419` and
`internal/consult/consult.go:1211-1220,1302-1343,1436-1480`. The failed-call rule in
`history.md:46` leaves successful blank output unspecified.

Check for readable, nonblank output after `pick` returns, before `answered by`,
and before publishing either comparison side. This avoids a new fallback that could send
the request to another provider. Preserve valid bytes. Count a started ask once. On invalid
output, advance no delivery state and explain recovery immediately. Correct the missing-ID
message. Test the table, unnamed reviewers and `parle answer` after failed file publication.

### 3. Ask the reviewer to disprove its findings

All 12 reviews of one frozen case missed a High cleanup defect. One questioned two recorded
approvals because the request omitted them. The checker rejected that inference. These are
test cases from an earlier prompt (`benchmarks/govna-release-safety/runs/2026-12-14/serial/assessment.md:51-65`
and `benchmarks/govna-release-safety/runs/2026-12-14/serial/check-1/answer.md:61-66`).

Give callers a request pattern. Lead with the user's words, settled decisions, open question
and evidence paths. Put labeled author claims last. Keep read-only limits, independent judgment,
severity rules, unchecked work and permission to find nothing. The header check verifies text
before launch. A reviewer can still ignore it (`internal/consult/consult.go:510-522,1606-1611`).

A test can fail for the wrong reason. Try replacing "Can each test fail?" at
`internal/consult/consult.go:1352` while preserving the original-request question and its timing.

> Trace a boundary or failure for each changed behavior through callers and cleanup where relevant.
> Try to disprove each suspected defect. Which regression would each relevant assertion catch or miss?

For example, ask for the trigger, path, line and effect. Identify the diff side or quote a
clause for text alone. Extra reasoning per call may prevent a miss or another round.

### 4. Make the right command easy to find

- Move the file workflow from `guide` line 73 to the top. Label the three asks at
  `README.md:27-33` as alternatives. Show plan, change and clarification examples first.
- `parle ask --help` exits 2. `parle help ask` prints all 116 lines. Both ask synopses omit
  `--full` (`cmd/parle/main.go:38,80,247-251,366-369`). Share one synopsis between help and errors.
  Offer focused help through both spellings. Test stdout, exit status and no reviewer launch.
- Keep a short answer reminder with placeholders. Callers once copied example counts
  (`history.md:109-111`). Preserve call versus exchange times, requested settings, unlabeled
  findings, incomplete reviews, unresolved decisions and cleanup (`internal/consult/consult.go:947-956`).

### 5. Make the Go code easier to verify

Separate question selection from the 171-line `Config.ask`. Give stdout and file delivery
one success path for saving memory, copies and questions. Keep failure handling distinct
(`internal/consult/consult.go:1175-1345`). Isolate base selection in the 294-line `buildReview`.
These boundaries let agents check one decision with less unrelated code. Retain exact tests
for fixed rules. Supplement wording checks (`cmd/parle/main_test.go:1656-1694`) by testing
documented commands against actual attachments, questions and recovery after failure or revert.

## How to judge a cut

In 185 local calls, median setup took 56 ms and median reviewer time was 41.924 s. Setup was
under 1% of their combined time in every case. Avoid wasted calls first. Cache reads count toward
input, so token savings cannot predict seconds (`benchmarks/reviewer-cli-audit.md:34-38`).

Both samples use the first 558 local `exchanges.jsonl` records. Of the 548 above, 185
non-comparison calls had setup and resume data and requested high effort with
`gpt-6.2-astra` (178) or `claude-opus-5-5` (7). Tasks and versions vary. The times omit caller work.

Compare one change at a time on matched cases with fixed tools, model and effort. Score correct
commands, evidence, verified defects by severity, false positives and unnecessary rounds.
Reject cuts that lose a rule or a known High. Require repeatable gains in tokens or end-to-end
time without worse accuracy. No live comparison ran. Keep model defaults.
