# parle Plan

## Ideas To Explore

Ideas captured for future reference. [`govna/development-cycle.md`](govna/development-cycle.md) `## Notes` holds the
rules for these items.

### Deferred

- IE3: Add a remote adapter, possibly over A2A, with no change to the contract layer; settle first how a remote reviewer
  stays read-only and keeps repository content private, since parle cannot use a local CLI's sandbox for an agent that
  runs elsewhere.

- IE5: Redact secrets from all text that parle sends to a reviewer, as Daption-ciray/claude-codex-consult does, since a
  review request carries repository content to a second AI provider; decide first which secret patterns to mask and how
  a reviewer learns a value was masked; depends on IE8, since parle sends only the request text and the reviewer reads
  the named files from disk, so redaction must apply to the copies that IE8 stages for the reviewer.

- IE11: Run each reviewer CLI inside an OS sandbox that parle writes, so the read limit holds even when the CLI binary
  is compromised or buggy, since the IE8 limits are enforced by the CLI itself: Claude in its own process, Codex in a
  sandbox it builds for its commands; deferred by the Director on 2026-12-08 because it guards against a compromised
  binary, a supply-chain threat already accepted for every tool on PATH, at a high cost: one mechanism per OS, Keychain
  access for Claude, and the network access each CLI still needs.

- IE16: Make parle's state locks work on Linux NFS, since an exclusive `flock` there needs a writable descriptor and
  parle locks the state folder through a read-only one, so `ask`, `compare`, and cleanup can fail on an NFS state root;
  deferred by the Director on 2026-12-08 because parle is checked only on macOS and the fix changes the lock mechanism.

### Open

