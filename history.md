# parle History

One section per release, newest first: what the release added, changed, removed, or deferred in the product, its design, and its code, and why. Governance, toolchain, and release mechanics stay in `CHANGELOG.md` and git. Settled design is in `arch.md`. Search it to learn why a release changed the product.

## v0.2.0

Added:
- `parle ask CALLER REQUEST ANSWER` picks the reviewer: the caller's current reviewer, else the other agent type.
- It falls back to a fresh session of the caller's own type when the other CLI is missing or fails its first ask.
- Each `exchanges.jsonl` line records `choice`, explicit or default, and `fallback`.

Changed:
- A live test with the real CLIs confirmed that a second ask resumes each reviewer's session.

Decisions:
- The default prefers the other agent type, so a review adds a second model's blind spots.
- A failed first ask also triggers the fallback, so a signed-out CLI still yields a review.
- parle retires the failed session before it falls back, so a caller keeps one reviewer type.
- A named REVIEWER never falls back, and an empty REVIEWER is a usage error.

Risks:
- A fallback sends the request to a second provider without asking.
- A fallback after a timeout can take up to two call limits.

## v0.1.0

Added:
- `parle ask` sends one review request file to a separate Claude or Codex reviewer and writes its answer to a file.
- A caller's first ask starts its reviewer session; each later ask resumes it.
- `parle end` retires one caller's reviewer session; `parle sweep` retires the sessions that ended callers left.
- Each reviewer starts in an empty scratch folder, with read access to the caller's directory.
- A Claude reviewer runs in plan mode with only Read, Grep, and Glob, and no MCP server.
- A Codex reviewer runs in its read-only sandbox, which parle restates on every resumed call.
- `exchanges.jsonl` records the reviewer kind, model, tokens, and time of each ask.
- `arch.md` records a review of 15 overlapping projects against parle's contract.

Deferred:
- Secret redaction of reviewer-bound text waits for a choice of patterns.

Decisions:
- parle is owned Go code that ports the private consult script, since no reviewed project met criteria 3, 4, and 5.
- A caller may consult a fresh session of its own agent type.
- parle does not pass Claude's `--restricted`, because that flag skips user-level guard hooks.
- Codex calls pass `--skip-git-repo-check`, because the scratch folder is not a Git repository.

Risks:
- Only fake CLIs tested a resumed ask; the first real `consult` or a short live test must confirm it.
- Codex reports no model, so its exchange records leave the model empty.

## v0.0.1

Added:
- `arch.md` records parle's design: one bounded, read-only review between any two supported agents,
  Claude and Codex first.
- The design starts each reviewer in an empty scratch folder, so the reviewed contract stays data, not instructions.
- The design keeps one contract layer for every adapter, local or remote.
- parle must work with and without a guard hook, and is tested both ways.
- `plan.md` lists the overlap review, the review-depth comparison, the remote adapter, and distribution.

Deferred:
- Code waits for the review of overlapping projects, since an adopted project could replace owned code.

Decisions:
- parle is written in Go.
- `go.mod` arrives with the first Go code, since the build fails on a module with no Go code.
