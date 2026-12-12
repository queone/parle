# parle Plan

## Ideas To Explore

- Write each idea as `- IE<N>: <text>`, under `### Open` or `### Deferred`.
  Number it one above the line below, then raise that line; never reuse a number.

Highest IE number used: 27

### Deferred

### Open

- IE25: Does Claude Code prompt when it writes a request or reads an answer under `/tmp/parle.*`?
  Check both operations in a live exchange, including the `/private/tmp` spelling on macOS.
  Use the result to judge whether parle should handle exchange files. Also cover how a caller reads and
  clears either saved compare answer after publication fails.

- IE26: Make `parle guide` and `parle --help` easier to read. Keep each section in its current place.
  Change only the wording, line breaks, and alignment. Show both proposed screens to the Director for
  review before applying the edits.

- IE27: Can parle carry the review round limit that two `AGENTS.md` lines set today? The contract allows at
  most two rounds on a plan and three on a change, each later round only after a High finding. When the last
  round still finds a High, the agent lists what is left and asks the Director whether to continue. parle
  caps an exchange at `PARLE_ASKS` asks, but it does not tell a plan from a change, count rounds, or check
  for a High. If parle can do this, both contract lines go.
