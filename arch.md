# parle Architecture

## Purpose

parle lets a working coding agent ask a separate reviewer agent for one bounded, read-only review, and returns the
reviewer's answer. A review from an agent that did not write the work is not anchored on the author's choices, and a
review from a different model adds a second set of blind spots instead of the same one.

Any supported agent can consult any supported agent, including its own type: Claude can consult a separate,
independent Claude session, and Codex a separate Codex session. The reviewer is always a separate session that shares
none of the working agent's context. Claude and Codex come first; the list of supported agents can grow.

## System Summary

The working agent sends parle one review request: the open questions, the context they need, and the files they
concern, named by path. parle starts or resumes the reviewer session, keeps the reviewer read-only through that
agent's own controls, and returns the answer attributed to the reviewer. It records each exchange's reviewer kind,
model, tokens, and time.

## Current Platform

- Go

## Major Components

Planned; the first implementation AC settles them:

- the command line that the working agent calls
- the contract layer: one authorized exchange, limited context, read-only review, attribution of the answer, and
  no transfer of the Director's approval; it stays the same for every adapter
- one adapter per agent type, which reaches its agent wherever the agent runs: a local CLI first, a remote service
  later
- the session store: one reviewer session per working-agent session, started, resumed, and retired by parle

## Core Files

- `AGENTS.md`: base governance contract
- `plan.md`: prioritized roadmap and approved direction
- `history.md`: per-release record of product changes, decisions, and risks, written during Package
- `build.sh`: self-contained build / release-prep / release script (Bash 3.2+, no external tools)
- `govna/development-cycle.md`: workflow from roadmap through release
- `govna/ac-template.md`: acceptance-criteria template for new work
- `govna/build-release.md`: build, test, and release rules

## Data And Control Flow

1. The Director sends `consult` to the working agent, which names the reviewer and writes the request.
2. parle starts the reviewer in an empty scratch folder, so the governed repository's `AGENTS.md` or `CLAUDE.md` is
   data to review and not the reviewer's own instructions, and gives it read-only access to the named files.
3. The reviewer answers; parle returns the answer to the working agent with the reviewer's name and model.
4. The working agent addresses each point and reports the exchange to the Director.

## AC Lifecycle Control Flow

The governed change path is `Draft → Audit → Refine → Implement → Ratify → Package`. Draft creates the AC; Audit, Refine, Implement, and Ratify are the four AC phases; Package is post-Ratify release preparation and is not a fifth phase.

Integrated audit adoption is the only command-mediated phase exception. It can advance one emitted adoption AC through immediate Audit and no-edit Refine, but it cannot enter Implement. Every unpackaged AC with implementation in the unreleased state enters the pending release batch, including work awaiting Ratify. A private pre-Implement calculation prevents that complete batch from growing beyond one 80-byte prefix-plus-summary message. Package requires every member to be Ratified, rejects excluded implemented work, and rechecks the complete batch before prep. A named request such as `Package AC<N>+AC<M>` establishes a fitting multi-AC batch; a standalone Package alias reuses the complete batch already established in the active session.

## Architecture Notes

- parle is a separate tool. Govna, parle, and gard each work alone, and every combination, including none, is a
  normal state.
- Govna's canon owns the consultation protocol, its `### Consultation` section. The protocol works by hand, with the
  Director relaying the request; parle only makes it faster.
- A repository opts in by naming parle as its consultation tool in its `## Project Rules`. The Govna canon never
  names parle.
- parle writes no harness settings. Hook or session-lifecycle wiring is opt-in, per repository or per user.
- parle must not bypass or reconfigure a guard hook such as gard. A headless reviewer cannot answer a permission
  prompt, so a guard ask in a reviewer session becomes a denial, which is safe while the reviewer only reads. Test
  parle with and without a guard hook installed.
- Each agent CLI already runs headless and resumes sessions (checked 2026-12-03: Claude Code 2.1.335 with `-p`,
  `--resume`, `--allowedTools`, `--permission-mode`, and `mcp serve`; Codex CLI 0.173.0 with `exec`, `resume`, and
  `-s` sandbox modes), so parle stays thin.
- The first release needs only local CLI adapters. A remote adapter, possibly over A2A, comes later and changes
  nothing in the contract layer.
- A review request sends repository content to a second AI provider, so every adopted dependency must carry less
  supply-chain and privacy risk than the owned code it replaces.

## Conventions

- update this document when architecture or major workflow changes materially
- keep implementation detail in code and stable architecture here
