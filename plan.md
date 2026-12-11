# parle Plan

## Ideas To Explore

Ideas captured for future reference. [`govna/development-cycle.md`](govna/development-cycle.md) `## Notes` holds the
rules for these items.

### Deferred

### Open

- IE19: Let `parle sweep` remove the `parle-diff-*` and `parle-capture-*` folders that a killed or stuck ask
  leaves in the temp folder. Nothing removes them today.

- IE21: Give `ask -d` a base option, `-b REV`, with a limit on the total bytes that parle reads.

- IE23: Make every parle step run with no approval prompt once the caller's agent is allowed to run parle.
  Audit each command that the guide, the help, `README.md`, and parle's own messages tell an agent to run, and
  each check that a plan asks for. Find every form that a command rule cannot match: an environment assignment
  such as `PARLE_STATE`, a pipe, a redirect, a substitution, or a second command such as `mktemp`. Give each
  one a form that starts with `parle` and takes literal arguments, or remove the need for it. Cover Codex
  command rules and Claude Code permission rules. First case: a fresh state folder, which only `PARLE_STATE`
  can set. A folder that the caller names with no prompt would widen the risk of a state folder inside a
  working tree, which the reviews raised.
  Also make `./build.sh` pass inside the Codex sandbox, so that a build needs no rule at all. With the Go build
  cache writable there, one test still fails: `TestOwnerPIDPrefersClaudePID` reads the process start time, and
  the sandbox blocks that.
