# parle Plan

## Ideas To Explore

Ideas captured for future reference.

- [`govna/development-cycle.md`](govna/development-cycle.md) `## Notes` holds the rules for these items.
- Number a new idea one above the highest IE number in this file's history: `git log --all -p -- plan.md`.
- Separate ideas with one blank line.

### Deferred

- IE23: The build's cache and install writes need sandbox-writable paths. This waits for Govna's shared
  build script to support those writes in the Codex sandbox without a command rule.

### Open

- IE25: Does Claude Code prompt when it writes a request or reads an answer under `/tmp/parle.*`?
  Check both operations in a live exchange, including the `/private/tmp` spelling on macOS.
  Use the result to judge whether parle should handle exchange files. Also cover how a caller reads and
  clears either saved compare answer after publication fails.

- IE26: Make `parle guide` and `parle --help` easier to read. Keep each section in its current place.
  Change only the wording, line breaks, and alignment. Show both proposed screens to the Director for
  review before applying the edits.
