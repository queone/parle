# parle Plan

## Ideas To Explore

Highest IE number used: 45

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

- IE43: Shorten `parle guide`.
  - It grew from 888 words in v0.26.0 to 1,183 at the audit and 1,326 in v0.43.3.
  - Cut repetition at the same decision. Keep each condition, exception and source of evidence beside
    its action. Reject a cut that loses a rule.
  - Source: point 4 of `benchmarks/review-effectiveness-audit.md`. Per-command help shipped in v0.37.0.

- IE44: Split `internal/consult` so each decision can be checked alone.
  - `consult.go` is 2,697 lines. `Config.ask` grew from 171 to 191 lines, and `buildReview` from 294
    to 330, since the audit.
  - Audit proposal: move question selection out of `Config.ask`; give stdout and file delivery one
    success path; keep failure handling apart; move base selection out of `buildReview`.
  - Change no behavior. Keep the exact tests for fixed rules.
  - Source: point 5 of `benchmarks/review-effectiveness-audit.md`.
