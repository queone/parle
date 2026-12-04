# parle History

One section per release, newest first: what the release added, changed, removed, or deferred in the product, its design, and its code, and why. Governance, toolchain, and release mechanics stay in `CHANGELOG.md` and git. Settled design is in `arch.md`. Search it to learn why a release changed the product.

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
