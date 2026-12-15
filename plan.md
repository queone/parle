# parle Plan

## Ideas To Explore

Highest IE number used: 32

### Deferred

### Open

- IE29: Improve reviewer and local performance.
  - Evaluate Rust against optimized Go and document the decision.
  - Protect demonstrated performance gains against regressions.

- IE31: Report the model that each reviewer actually used in the review summary, in place of
  "unknown model".
  - Apply this to every reviewer and every caller alike. The type of the calling agent must have
    no bearing on it.

- IE32: Pin an explicit model for each reviewer, perhaps in a parle config file. Start with
  gpt-6.2-astra for Codex and claude-opus-5-5 for Claude. The default effort for both must
  always be high.
  - Apply this to every reviewer and every caller alike. The type of the calling agent must have
    no bearing on it.
