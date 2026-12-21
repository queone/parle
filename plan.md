# parle Plan

## Ideas To Explore

Highest IE number used: 48

### Deferred

- IE34: Ask each reviewer to try to disprove each suspected defect, and to name the
  regression that each test would catch or miss, in place of the fixed question on whether
  each test can fail.
  - Keep the current question. In the December 17 trial, 2 of 3 reviews with the proposed
    wording caught the cleanup failure, up from 1 of 3. None caught a gap in a path check,
    down from 2 of 3. See the
    [scores](benchmarks/govna-release-safety/runs/2026-12-17/wording/assessment.md).
  - Proposed wording: "Trace a boundary or failure for each changed behavior through
    callers and cleanup where relevant. Try to disprove each suspected defect. Which
    regression would each relevant assertion catch or miss?"
  - Evidence: all 12 reviews of one frozen case missed a High cleanup defect; see
    `benchmarks/govna-release-safety/runs/2026-12-14/serial/assessment.md`.
  - Decide the question on more than one case. Trial: five small past changes with known
    test gaps, one review per wording each, in fresh sessions and random order. Fix a
    scoring rule before any review, and apply it blind to both answers; it settles a gain
    on one gap against a loss on another. The new wording wins a case when it scores
    higher. Five wins of five adopt it; any other result keeps the current question.

- IE48: Check the new reviewer models again, from December 24, 2026, after a few days of real use:
  `claude-opus-5-6` at `high` and `gpt-6.3-astra` at `low`.
  - Read the reviews since December 21 in `exchanges.jsonl`: the time, the failures and the
    fallbacks for each model.
  - Repeat the comparison on a second small change, more than one run per model, and check each
    finding against the code. The first benchmark has one run per model on one change; see
    `benchmarks/config-loader/`.
  - Decide whether Codex stays at `low`, and whether the built-in defaults, still
    `claude-opus-5-5` and `gpt-6.2-astra` at `high`, move to the new models.

### Open

- IE40: Watch the plan-size question in use. Each plan-review report says whether the
  question flagged the plan's size. Remove the question if it flags a plan that the
  Director judges right for its fault or gain. Close this idea, and keep the question,
  after 10 plan reviews with no false flag. Evidence: `benchmarks/plan-size/`.
