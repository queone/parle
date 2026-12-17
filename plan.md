# parle Plan

## Ideas To Explore

Highest IE number used: 40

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

- IE39: Shorten the note printed after each answer, about 165 words each time, and keep its
  placeholders. Deferred; the saving is unmeasured.
  - Design, from the dropped trial plan: compare fresh callers on one fixed answer, changing only
    the note. Score the counts, both times, requested settings, unlabeled and unresolved findings,
    and a logged `parle end` that succeeds.

### Open

- IE40: Watch the plan-size question in use. Each plan-review report says whether the question
  flagged the plan's size. Remove the question if it flags a plan that the Director judges right
  for its fault or gain. Evidence: `benchmarks/plan-size/`.

- IE37: Change caller text, and judge each change on matched cases before it ships:
  - lead `parle guide` with the file workflow, now under "Running parle";
  - add a request pattern to the guide: the user's words, settled decisions, the open question and
    evidence paths first, and labeled author claims last;
  - tell callers to check stderr for a missing or partial diff.
