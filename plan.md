# parle Plan

## Ideas To Explore

Highest IE number used: 28

### Deferred

### Open

- IE25: Does Claude Code prompt when it writes a request or reads an answer under `/tmp/parle.*`?
  Check both operations in a live exchange, including the `/private/tmp` spelling on macOS.
  Use the result to judge whether parle should handle exchange files. Also cover how a caller reads and
  clears either saved compare answer after publication fails.

- IE26: Make `parle guide` and `parle --help` easier to read. Keep each section in its current place.
  Change only the wording, line breaks, and alignment. Show both proposed screens to the Director for
  review before applying the edits.

- IE28: In the Codex sandbox, a focused `go test` still asks the Director for access to the Go build cache,
  though the full build runs there without a prompt since v0.24.2. Find a way for focused tests to run
  without that prompt.
