# parle Plan

## Ideas To Explore

Ideas captured for future reference. [`govna/development-cycle.md`](govna/development-cycle.md) `## Notes` holds the
rules for these items.

### Deferred

- IE3: Add a remote adapter, possibly over A2A, with no change to the contract layer; settle first how a remote reviewer
  stays read-only and keeps repository content private, since parle cannot use a local CLI's sandbox for an agent that
  runs elsewhere.

- IE11: Run each reviewer CLI inside an OS sandbox that parle writes, so the read limit holds even when the CLI binary
  is compromised or buggy, since the IE8 limits are enforced by the CLI itself: Claude in its own process, Codex in a
  sandbox it builds for its commands; deferred by the Director on 2026-12-08 because it guards against a compromised
  binary, a supply-chain threat already accepted for every tool on PATH, at a high cost: one mechanism per OS, Keychain
  access for Claude, and the network access each CLI still needs.

- IE16: Make parle's state locks work on Linux NFS, since an exclusive `flock` there needs a writable descriptor and
  parle locks the state folder through a read-only one, so `ask`, `compare`, and cleanup can fail on an NFS state root;
  deferred by the Director on 2026-12-08 because parle is checked only on macOS and the fix changes the lock mechanism.

### Open

- IE17: Mask more secret formats, such as Slack, Google API, and Stripe tokens, since a format outside the six kinds
  still reaches the reviewer with no masking line; each format costs one pattern and one test.

- IE18: Refuse a `-f` file above a size limit with a clear error, since parle reads each named file whole to mask it,
  so a multi-gigabyte file is held in memory twice before any reviewer starts; decide the limit first.
