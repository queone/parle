# parle Plan

## Product Direction

parle brokers one bounded, read-only review between coding agents, any supported agent to any supported agent,
its own type included. It stays thin: each agent CLI already runs headless and resumes sessions, so parle owns only
the session lifecycle, the read-only controls, one adapter per agent type, and the contract layer.

## Ideas To Explore

Ideas captured for future reference. [`govna/development-cycle.md`](govna/development-cycle.md) `## Notes` holds the rules for these items.

- IE2: Support a review-depth comparison: run the same request through a fresh instance of the working agent's own model and through a different model, each started in an empty scratch folder, and record each exchange's reviewer kind, model, tokens, and time, so a governed repository can compare an author's own review with independent ones.

- IE3: Add a remote adapter, possibly over A2A, with no change to the contract layer; settle first how a remote reviewer stays read-only and keeps repository content private, since parle cannot use a local CLI's sandbox for an agent that runs elsewhere.

- IE4: Decide whether macfit distributes parle, or whether parle ships only through its own releases; confirm first that the name `parle` is free on Homebrew, if parle ships there.

- IE5: Redact secrets from all text that parle sends to a reviewer, as Daption-ciray/claude-codex-consult does, since a review request carries repository content to a second AI provider; decide first which secret patterns to mask and how a reviewer learns a value was masked.

- IE6: Verify a resumed ask with the real CLIs: a second `parle ask` from the same caller must resume the Claude session from its scratch folder with `--resume`, and the Codex session with `exec resume` in its read-only sandbox; only fake CLIs tested resume before the first release, so check it on the first real `consult` or in a short live test.
