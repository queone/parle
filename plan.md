# parle Plan

## Product Direction

parle brokers one bounded, read-only review between coding agents, any supported agent to any supported agent,
its own type included. It stays thin: each agent CLI already runs headless and resumes sessions, so parle owns only
the session lifecycle, the read-only controls, one adapter per agent type, and the contract layer.

## Ideas To Explore

Ideas captured for future reference. [`govna/development-cycle.md`](govna/development-cycle.md) `## Notes` holds the rules for these items.

### Deferred

- IE3: Add a remote adapter, possibly over A2A, with no change to the contract layer; settle first how a remote reviewer stays read-only and keeps repository content private, since parle cannot use a local CLI's sandbox for an agent that runs elsewhere.

- IE5: Redact secrets from all text that parle sends to a reviewer, as Daption-ciray/claude-codex-consult does, since a review request carries repository content to a second AI provider; decide first which secret patterns to mask and how a reviewer learns a value was masked; depends on IE8, since parle sends only the request text and the reviewer reads the named files from disk, so redaction must apply to the copies that IE8 stages for the reviewer.

- IE8: Narrow what a reviewer can read to the files the request names: today a Claude reviewer gets `--add-dir` on the caller's whole directory and the Codex read-only sandbox can read the whole disk, so a reviewer could read sensitive files the request never named; a Codex reviewer raised this in the first live `parle compare`; weigh copying the named files into the scratch folder against per-agent read rules, and decide how the request names its files to parle; a later review found that copying alone enforces no limit, since the Codex sandbox still reads the whole disk, that a staged `AGENTS.md` or `CLAUDE.md` could load as reviewer instructions, and that a resumed session keeps files an earlier ask staged, so a narrower request may need a fresh session.

### Open
