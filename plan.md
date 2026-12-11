# parle Plan

## Ideas To Explore

Ideas captured for future reference. [`govna/development-cycle.md`](govna/development-cycle.md) `## Notes` holds the
rules for these items.

### Deferred

### Open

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

- IE24: Give the fixed review rules a meaning for High: lost data, an exposed secret, or a broken promise of the
  plan, in a setup the plan covers. Take "Can each test fail?" out of the questions that `ask -p` adds for a
  plan, and ask it for a change with `ask -d`. Add a question that makes the reviewer name each choice that the
  request did not name. The caller's contract carries all three until then.
