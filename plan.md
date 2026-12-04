# parle Plan

## Product Direction

parle brokers one bounded, read-only review between coding agents, any supported agent to any supported agent,
its own type included. It stays thin: each agent CLI already runs headless and resumes sessions, so parle owns only
the session lifecycle, the read-only controls, one adapter per agent type, and the contract layer.

## Ideas To Explore

Ideas captured for future reference. [`govna/development-cycle.md`](govna/development-cycle.md) `## Notes` holds the rules for these items.

- IE1: Review the third-party projects that overlap with parle, such as agent-link-mcp, AgentMate, and cross-agent_mcp, against the contract layer in `arch.md` before writing any code; adopt or wrap one only when it carries less supply-chain and privacy risk than about 200 lines of owned code, since a review request sends repository content to a second AI provider; a private consult script of about 180 lines of shell already serves one Claude and Codex pair, so port its logic, not its repository-specific session text, state path, or hooks.

- IE2: Support a review-depth comparison: run the same request through a fresh instance of the working agent's own model and through a different model, each started in an empty scratch folder, and record each exchange's reviewer kind, model, tokens, and time, so a governed repository can compare an author's own review with independent ones.

- IE3: Add a remote adapter, possibly over A2A, with no change to the contract layer; settle first how a remote reviewer stays read-only and keeps repository content private, since parle cannot use a local CLI's sandbox for an agent that runs elsewhere.

- IE4: Decide whether macfit distributes parle, or whether parle ships only through its own releases; confirm first that the name `parle` is free on Homebrew, if parle ships there.
