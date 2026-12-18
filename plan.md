# parle Plan

## Ideas To Explore

Highest IE number used: 46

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

- IE40: Watch the plan-size question in use. Each plan-review report says whether the question
  flagged the plan's size. Remove the question if it flags a plan that the Director judges right
  for its fault or gain. Close this idea, and keep the question, after 10 plan reviews with no
  false flag. Evidence: `benchmarks/plan-size/`.

- IE41: Stop a review of the wrong or missing evidence, where today parle only warns.
  - When parle cannot attach all of the work, it tells the reviewer and prints a stderr line, then still
    sends the review (v0.41.0). Decide when that should stop the ask instead.
  - A caller who moves `HEAD` to other history inside an exchange gets a `--full` diff against the old
    base, which can show reversed changes (`history.md`, base rules). Detect the move and stop or say so.
  - Source: point 1 of `benchmarks/review-effectiveness-audit.md`.

- IE42: Finish making the review questions more precise.
  - Done: the guide's request order (v0.42.0) and the plan-size question (v0.39.0).
  - Left: the change question still reads "Can each test fail?". IE34's proposed wording lost on one
    frozen case; decide it on more than one case.
  - Left: ask each finding to name its trigger, path, line and effect, and the diff side, or quote the
    clause when the finding is about text alone.
  - Source: point 3 of `benchmarks/review-effectiveness-audit.md`.

- IE46: Test each command that the guide documents against what parle really does.
  - Today wording tests check the guide's text; no test runs its commands and checks the result.
  - Run each documented form, such as `ask -p`, `ask -d`, `ask -d --full` and `-b REV`, and check the
    files attached, the questions added, and the recovery after a failed ask or a revert.
  - Source: point 5 of `benchmarks/review-effectiveness-audit.md`.
