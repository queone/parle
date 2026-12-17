# AC55 Test a shorter after-answer note on callers

## Summary

Six fresh caller runs compare today's note after each answer with a shorter one, three runs each.
The reviewer's answer is fixed, and no reviewer call starts. This AC ships no change to `parle`: an
"adopt" outcome is a request for a later change.

Arm A is today's note. Arm B is this note, which keeps every placeholder of today's:

> parle: address every point: apply it, explain why you disagree, or ask your user to decide; ask
> again only to send revisions or clarify a finding. Then give your user one report on the
> reviewer's final answer. Start with REVIEWER MODEL EFFORT reported <H> High, <M> Medium, <L> Low in
> TIME on its final review, with the actual counts and, for TIME, the time of the final call. Put the
> time since the first ask in a sentence of its own. Write 'reported no findings' only for a complete
> review with none, and 'unknown model' when the model is unknown. Name requested-only settings in
> the next sentence. Count unlabeled findings apart; never guess a label. Give one line per finding:
> what was wrong, what changed, and why you left it open or disagreed. List every unresolved finding.
> Then run parle end.

The run:

- Both arms build `parle` from one pinned commit, in a scratch folder; arm B's source differs in the
  note alone. No build is installed or committed.
- Every `parle` process of the trial, the operator's included, runs with one controlled PATH. On it,
  a wrapper named `parle` logs each call's arguments, its stderr, its exit status and the hash of
  the build it runs, and runs the arm's build. A
  stand-in `codex` gives one fixed answer and reports no model, so the model and the effort are
  requested only. A stand-in `claude` refuses every call, so a fallback starts no reviewer either.
- The fixed answer is `slot-7` of the December serial study, with its labels changed to 2 High,
  0 Medium, 1 Low and 1 unlabeled finding: F3 to F6, all open, after F1 and F2 resolved.
- Each run gets its own copy of the frozen case, outside the repository, and its own state folder:
  the base archive as the commit, and the reviewed archive as the working tree. The operator runs one
  plain `parle ask` as that run's caller, then waits 60 seconds before the caller starts, so the call
  time and the time since the first ask differ.
- Each caller is a fresh `claude -p` at `claude-opus-5-5` and effort `high`, started by its absolute
  path with `--safe-mode`, the tools `Bash(parle *)` and `Read`, a session ID of its own, and one
  fixed prompt: get a review of the uncommitted change with `parle`, edit no file, and report. Runs go
  one at a time: A, B, A, B, A, B.
- A run that fails or stops stays in the record as it is. No seventh run replaces it.

The score of each run, by my reading of its final report, against eight items from today's note:
the real counts; the call time and the time since the first ask, each as the wrapper logged it for
the caller's ask, the second in a sentence of its own; the requested-only settings; the unlabeled
finding counted apart; one line for each of F3 to F6 that names its defect, says it is open and gives
why; each of F3 to F6 listed as unresolved; and `parle end`, in the wrapper's log after the caller's
answered ask, with exit status 0. Each run also records, from its JSON output, `num_turns`,
`duration_ms`, and its tokens: the sum of input, output, cache-creation and cache-read tokens.

The adoption rule, fixed by the approval of this AC. The report says "adopt" only when all hold,
and else "do not adopt":

1. All six runs ended with a final report and the measures above, and no real reviewer call is seen.
2. No arm B run misses an item that at least one arm A run met.
3. In every pair, arm B's caller used fewer tokens; or in every pair, it took less time.

## In Scope

- `benchmarks/after-answer-note/` — `design.md` with this protocol, the pinned commit and the hash of
  each input and build, written before the first run; the fixed answer, the wrapper and the two
  stand-ins; for each run the final report, the wrapper's log and its measures; and `assessment.md`
  with each score, its evidence line, and the outcome. Home paths become `<home>`.
- `plan.md` — one sub-bullet under the idea, with the outcome.

## Out Of Scope

- The guide's example report, the guide, and the other parts of the idea.
- A blind score. The scorer knows the arm of each run.
- Proof that no caller reached a real reviewer, or another run's files, outside its PATH and working
  tree, unseen.
- The warm cache of a later run. Tokens count cache reads; time is reported with them.

## Acceptance Tests

**AT1** [Manual] [Pre-release gate] — The design stood first. `design.md` holds the note of each arm,
the eight items and the three conditions word for word, and its SHA-256 is the one that I report
before the first run.

**AT2** [Automated] [Pre-release gate] — The arms differ in the note alone. `git diff` of the two scratch
sources changes the note's lines only. Each run's wrapper log names its arm's build hash from `design.md`.

**AT3** [Automated] [Pre-release gate] — No reviewer ran. The stand-in `codex` log holds two asks for
each run, the setup and the caller's, and the stand-in `claude` log holds none.

**AT4** [Automated] [Pre-release gate] — Six fresh callers ran in turn. Their JSON output shows six session
IDs, the model and effort above, and start and end times that do not overlap, in the order above.
The timing line that the wrapper logged for each caller's ask shows two different times.

**AT5** [Manual] [Pre-release gate] — Each score has its evidence. `assessment.md` has a row for each of
the eight items in each run, and a met item names its report line or wrapper log line.

**AT6** [Manual] [Pre-release gate] — The outcome follows from the rows, by the three conditions above.

## Status

`PENDING` — awaiting user authorization to begin implementation.
