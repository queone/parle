# parle Plan

## Product Direction

parle brokers one bounded, read-only review between coding agents, any supported agent to any supported agent,
its own type included. It stays thin: each agent CLI already runs headless and resumes sessions, so parle owns only
the session lifecycle, the read-only controls, one adapter per agent type, and the contract layer.

## Ideas To Explore

Ideas captured for future reference. [`govna/development-cycle.md`](govna/development-cycle.md) `## Notes` holds the rules for these items.

- IE3: Add a remote adapter, possibly over A2A, with no change to the contract layer; settle first how a remote reviewer stays read-only and keeps repository content private, since parle cannot use a local CLI's sandbox for an agent that runs elsewhere.

- IE5: Redact secrets from all text that parle sends to a reviewer, as Daption-ciray/claude-codex-consult does, since a review request carries repository content to a second AI provider; decide first which secret patterns to mask and how a reviewer learns a value was masked.

- IE8: Narrow what a reviewer can read to the files the request names: today a Claude reviewer gets `--add-dir` on the caller's whole directory and the Codex read-only sandbox can read the whole disk, so a reviewer could read sensitive files the request never named; a Codex reviewer raised this in the first live `parle compare`; weigh copying the named files into the scratch folder against per-agent read rules, and decide how the request names its files to parle.

- IE9: Clean up `answer-*` files that a killed stdin-form `parle ask` leaves in the state root; `sweep` skips them today because they are files, not caller folders; decide first how cleanup tells an abandoned file from one a running ask still holds, for example by checking the owner's lock.
