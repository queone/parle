# parle Plan

## Ideas To Explore

Highest IE number used: 38

### Deferred

- IE34: Ask each reviewer to try to disprove each suspected defect, and to name the regression that
  each test would catch or miss, in place of the fixed question on whether each test can fail.
  - Keep the current question. In the December 17 trial, 2 of 3 reviews with the proposed
    wording caught the cleanup failure, up from 1 of 3. None caught a gap in a path check,
    down from 2 of 3.
    See the [scores](benchmarks/govna-release-safety/runs/2026-12-17/wording/assessment.md).
  - Proposed wording: "Trace a boundary or failure for each changed behavior through callers and
    cleanup where relevant. Try to disprove each suspected defect. Which regression would each
    relevant assertion catch or miss?"
  - Evidence: all 12 reviews of one frozen case missed a High cleanup defect; see
    `benchmarks/govna-release-safety/runs/2026-12-14/serial/assessment.md`.

### Open

- IE36: Settle a Codex answer that arrives without a session ID. Today the message says "its answer
  stands", yet the ask fails and `parle` discards the answer: deliver it, or correct the message.
  Also judge a saved answer in `parle answer` as an ask judges a new one, so a blank file that an
  older release left never reaches the caller.

- IE37: Change caller text, and judge each change on matched cases before it ships:
  - lead `parle guide` with the file workflow, now under "Running parle";
  - shorten the note after each answer, about 165 words each time, and keep its placeholders, both
    times, requested settings, unlabeled findings and cleanup;
  - add a request pattern to the guide: the user's words, settled decisions, the open question and
    evidence paths first, and labeled author claims last;
  - tell callers to check stderr for a missing or partial diff.

- IE38: The error of a failed reviewer call names a log that `compare` and a fallback remove.
  - The smallest fix names the log only where it stays, and keeps no new file.
