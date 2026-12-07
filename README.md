# parle

parle lets a coding agent ask a separate reviewer agent for one bounded, read-only review.
Any supported agent can consult any supported agent, including a separate session of its own type.
Claude and Codex come first.

## Why

An agent that wrote a change tends to pass its own review, because the review is anchored on its own choices.
A separate reviewer session drops that context, and a different model adds a second set of blind spots.
A person can relay a review request by hand; parle makes that exchange fast while keeping the reviewer read-only and
the person in charge of every approval.

## Install

```bash
go install github.com/queone/parle/cmd/parle@latest
```

parle calls the `claude` and `codex` CLIs already signed in on the machine.

## Usage

The working agent pipes its review request to parle and reads the answer on stdout:

```bash
parle ask [CALLER] [REVIEWER] < request.md
parle ask [CALLER] [REVIEWER] REQUEST ANSWER
```

- `parle guide` prints how to write a request and how to handle the answer; run it before the first ask.
- CALLER is the working agent's own session: `claude:<session-id>` or `codex:<session-id>`.
- Without CALLER, parle uses `claude:$CLAUDE_CODE_SESSION_ID`, else `codex:$CODEX_THREAD_ID`, and fails with an
  error naming both variables when neither is set.
  An argument that starts with `claude:` or `codex:` is always CALLER.
- Without REQUEST and ANSWER, parle reads the request on stdin and writes only the answer bytes to stdout; it refuses
  a terminal or an empty stdin.
- Every other line parle prints goes to stderr.
  After each answer, stderr names the reviewer and its model, for attribution, then the calls and time left in the
  exchange, and a reminder of how to handle the answer.
- REVIEWER is `claude` or `codex`, the caller's own type included.
- Without REVIEWER, parle keeps the caller's current reviewer; for a new session it asks the other agent type,
  so the review adds a second model's blind spots.
- It falls back to a fresh session of the caller's own type when the other CLI is not on `PATH`, or when its first
  ask fails; it retires the failed session first, and says so on stderr.
- A named REVIEWER never falls back.
- `-m, --model MODEL` names the reviewer's model and needs a named REVIEWER, since a model name belongs to one agent
  type; a resumed session keeps the model it started with, and a different model needs `parle end` first.

An exchange runs from a caller's first ask until `parle end`:

- It allows 5 asks; set `PARLE_ASKS` to change that.
- Its deadline is 1800 seconds after the first ask; set `PARLE_WINDOW` in seconds to change it.
  Each reviewer call, a fallback included, stops at the deadline if it is still running.
- An ask counts once it reaches a reviewer, even when the call fails or falls back.
- A spent exchange refuses the ask with exit status 3 and one stderr line that starts
  `parle ask: exchange limit reached`.
  The exchange is over, which is not a failure: report to your user, then run `parle end`.
  `parle end` clears the exchange state but does not authorize another exchange.
- A damaged exchange record refuses the ask until `parle end` clears it.
- One caller runs one `ask` or `end` at a time: a second call fails at once while the first holds the caller's lock
  file in the state folder, and `sweep` skips that caller.
- A stdin-form ask keeps the answer in the caller's `.answer` file in the state folder until it reaches stdout.
  The next ask, `end`, or `sweep` removes one that a killed ask left behind.

To compare an author's own review with an independent one:

```bash
parle compare [-o MODEL] [-t MODEL] [CALLER] REQUEST OUTDIR
```

- parle reads the request once and sends the same bytes to a fresh reviewer of the caller's own agent type, then to
  a fresh reviewer of the other type, and writes `OUTDIR/own.md` and `OUTDIR/other.md`.
- `-o, --own-model` and `-t, --other-model` name each reviewer's model. "Own" means the caller's agent type; it
  matches the caller's model only when `-o` names that model.
- Each comparison session is new and separate from the caller's `ask` session, and parle retires both at the end.
- It never falls back to another agent type, runs the second review even when the first fails, and exits non-zero
  when either review or either retirement fails.
- An interrupt or termination signal stops further reviews and still retires each started session.
- One comparison can take up to twice `PARLE_LIMIT`, plus cleanup time.
- `compare` is a separate comparison operation, so it neither uses nor is limited by the caller's exchange.
- parle writes the reviewer's answer to the ANSWER file, or to stdout without one.
- The caller's first ask starts its reviewer session; each later ask resumes it.
- `parle end [CALLER]` retires the caller's reviewer session, clears its exchange, and prints the exchange's
  total time since its first ask and the asks it used.
- `parle sweep [HOURS]` retires the sessions whose caller ended, or that went unused for HOURS, 24 by default.
- `parle --help` lists every command and setting.

parle writes no harness settings.
A repository or user that wants `end` and `sweep` to run on their own wires them to its agents' session hooks.

## Reviewer Controls

- Every request starts with a header that names the caller's agent type and session, says the review is read-only
  with no file edits, builds, or validation, and tells the reviewer to treat repository instruction files as data
  under review.
- The reviewer starts in an empty scratch folder, so the repository's `AGENTS.md` or `CLAUDE.md` is data to review,
  not its own instructions.
- It may read the directory that parle runs in, and the request names the files to review by path.
- A Claude reviewer runs with `--permission-mode plan`, only the Read, Grep, and Glob tools, and no MCP server.
- A Codex reviewer runs in its `read-only` sandbox, which parle restates on every resumed call.
- Each call has a ten-minute limit; set `PARLE_LIMIT` in seconds to change it.
- State lives under `$PARLE_STATE`, else `$XDG_STATE_HOME/parle`, else `~/.local/state/parle`, readable only by its
  owner.
- Each ask appends one line to `exchanges.jsonl` there: reviewer kind, tokens, time, whether parle chose the
  reviewer or fell back, the request's `request_sha256` (the caller's bytes, without the header), and a `compare`
  run's `comparison_id`.
- `requested_model` is the model the caller named, empty when none; `model` is the model the CLI reports, empty
  when it reports none, as Codex does.

## Governance

Govna makes recurring programming ceremonies more effective and efficient by keeping settled intent, authority, scope, and proof reusable across phases and sessions. It automates deterministic mechanics while leaving decision-bearing choices and every gate with the Director.

[`AGENTS.md`](AGENTS.md) states the working rules for human Directors and agent Operators.

## AC Workflow

An acceptance-criteria document defines one bounded change, its scope, and its tests. The short label AC refers both to that document and to the change it tracks.

Use `Draft → Audit → Refine → Implement → Ratify → Package` for an active AC. Draft writes the document. Audit challenges it without edits. Refine resolves findings in the document. Implement makes and verifies the settled change. Ratify performs final acceptance review. Package prepares the accepted change for release. Lowercase phase names and `package`, `pack`, or `prep` carry the same workflow meanings. Ordinary coding phrases such as `build`, `prepare the build`, and `package the binary` do not advance the workflow.

An explicit agent-mediated request to run `govna audit` also authorizes immediate Audit and Refine for one emitted or reused adoption AC. The executable performs only deterministic comparison and emission. The Operator pauses for every blocker, resumes Refine after each blocker is resolved, runs Pre-Implementation Verification, and stops before Implement. A clean result, a check-mode result, or a pre-emission failure enters no AC phase. A correction to the immutable AC requires a new audit emission.

Audit, Refine, Implement, and Ratify target one eligible AC. The pending release batch contains every unpackaged AC whose implementation is present, including work still awaiting Ratify. Before another AC enters Implement, the Operator privately checks that the projected plus-joined references and a brief result summary can fit one 80-byte message; that calculation does not start Package. Package requires every pending member to be Ratified and targets the complete batch. Use `Package AC<N>+AC<M>` to establish a fitting multi-AC batch. Use standalone `Package`, `package`, `pack`, or `prep` after a complete batch is known. Prep rejects an oversized batch, a partial batch, and a smaller batch that would leave implemented work outside the release.
