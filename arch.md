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

- `cmd/parle`: the command line that the working agent calls: `ask`, `compare`, `end`, `sweep`, `help`, and `version`
- `internal/consult`: the session store and the local adapters
  - one state folder per caller, readable only by its owner, so no caller resumes another's reviewer
  - one adapter per agent type: the local `claude` and `codex` CLIs, each held read-only by its own controls
  - `exchanges.jsonl`: one record per ask of reviewer kind, model, tokens, time, and where that time went
  - the diff builder of `ask -d`: the working tree's diff, built from masked copies of both sides of each file
  - the memory report of `ask -d`: the caller's agent memory files that are new or changed, named on stderr
- `internal/usage`: the shared help renderer
- the contract layer: one authorized exchange, limited context, read-only review, attribution of the answer, and
  no transfer of the Director's approval; it stays the same for every adapter, and a remote adapter comes later

## Core Files

- `AGENTS.md`: base governance contract
- `plan.md`: prioritized roadmap and approved direction
- `history.md`: per-release record of product changes, decisions, and risks, written during Package
- `build.sh`: self-contained build / release-prep / release script (Bash 5.0+, no external tools)
- `gavel/ac-template.md`: acceptance-criteria template for new work
- `gavel/build-release.md`: build, test, and release rules
- `internal/consult/review.go`: the diff builder of `ask -d`
- `internal/consult/memory.go`: the memory report of `ask -d`

## Data And Control Flow

1. The working agent's own rules decide when a review happens. The agent reads `parle guide`, writes the request
   to a private `parle.*` folder, and passes REQUEST and a new ANSWER to `parle ask`, or pipes the request on
   stdin. parle finds CALLER from the agent's session variable, and refuses a given CALLER that is not a session
   the environment names, or a model that would reach the reviewer CLI as an option.
2. Before it uses the exchange, parle checks that ANSWER is a new file in a parle folder: a private folder named
   `parle.*` below a temp root, reached without a symlink. The folder's name must not contain a dot followed by six
   or more literal `X` characters; that catches unexpanded `mktemp -t` prefixes. Compare applies the same rule before
   creating OUTDIR. A refusal gives the explicit `mktemp -d /tmp/parle.XXXXXXXXXX` recovery command without `-t`.
   parle takes the caller's lock, so one caller runs one
   `ask` or `end` at a time, and checks the exchange budget: a fixed number of asks before a fixed deadline. A
   spent budget ends the exchange with exit status 3.
3. Without a named reviewer, parle keeps the caller's current reviewer, else picks the other agent type, and falls
   back to a fresh session of the caller's own type when the other CLI is missing or fails its first ask.
4. parle copies each file the caller names with `-f` once, into a private folder in the system temp folder, and puts
   a header before the request that lists each original path and its copy and states the read-only rules.
   The header ends with fixed review rules that parle owns: no option and no caller text turns them off, and a
   reviewer call for a request without the full header is refused before any CLI starts. Before
   sending the request, parle masks known credential formats in the request and each captured file, including binary
   files: AWS, GitHub, Anthropic, OpenAI, Slack, Google API, and Stripe live keys, and PEM private keys.
   It reads each file whole, and refuses a source file above 10 MiB before any reviewer starts, which limits what
   parle reads from each file; a masked copy can be larger than its source. The request header and stderr report counts by source and kind once per invocation.
   Fallbacks and both comparison sides reuse the masked payload and capture. Each resumed ask masks its new inputs.
   With `ask -p PLAN`, the plan is a masked copy like a file named with `-f`. After the caller's text,
   parle names the plan by its copy path from the header and adds fixed plan review questions.
   Every reviewer labels each finding High, Medium, or Low. High covers lost data, an exposed secret,
   or a broken promise of a shared plan in a setup it covers.
   A plan review asks which choices the original request did not name.
   With an attached diff, a change review asks whether each test can fail and which behaviors the original request did not name.
   With `ask -d`, parle then builds the diff of the working tree itself, after the budget check and within 60
   seconds. It asks git only for the list of changed and untracked files and for the stored copy of each one, reads
   the files on disk through the top folder so that no path leads outside it, masks both sides, and has git compare
   the masked copies in a temp folder, with no configuration. git lists the changes from a private copy of its
   index, dated at second zero, so git never rereads a file through a clean filter; parle compares the bytes
   itself for each file that is as new as the index. It walks to each file through folder handles, and follows
   no symlink. The copy is git's index file as it is, with tracked file names
   unmasked, and parle removes it with the temp folder. parle switches the file monitor and replacement refs off, and
   passes git no inherited `GIT_` variable, so no program that a repository names runs. The diff
   joins the captured files as `review/changes.diff`. The header lists each entry that parle left out and
   the resolved commit when the caller selects a base with `-b REV` or `--base REV`. Every diff has a 100 MiB
   source read limit across old blobs, disk copies, and timestamp checks. An unavailable tree stops an explicit-base ask.
   With the default base the ask can proceed without a diff. It stops when a git call fails, at the source read
   limit's first overflow, when the diff passes 10 MiB, at the time limit, or when the top folder is replaced.
   With `ask -d`, parle also builds a memory report, for the caller only. Before any reviewer starts, it lists
   the memory folders of the caller's own agent type. For Claude that is `<config>/projects/<project>/memory`,
   where `<config>` is `$CLAUDE_CONFIG_DIR`, else `~/.claude`, and `<project>` is the main working tree's path,
   or the current directory's outside git, with each character that is no ASCII letter or digit as a hyphen.
   With `$CLAUDE_CONFIG_DIR` set, a valid `$CLAUDE_CODE_PROJECT_DIR_NAME` is `<project>`.
   For Codex it is `memories` and `memories_v2`
   below `$CODEX_HOME`, else `~/.codex`, which every project of that Codex home shares. `<config>` and the Codex
   home may be symlinks; no folder below them may be. parle walks each folder
   through folder handles, follows no symlink, and reads each file's name, size, and modified time, never a
   memory file's bytes. A file is new or changed when the saved list, `memory.json` in the state folder, holds
   no entry for it with the same size and time. So parle lists a file that was written again with no change,
   and misses an edit that keeps both. Once a reviewer has started, stderr names each such file, for the caller
   to name in its report to its user. The report goes to the caller only: nothing of it enters the request, the
   scratch folder, or `exchanges.jsonl`. parle saves the list only after it delivers the answer, so a failed ask
   lists the same files again. It never replaces a `memory.json` that it cannot read as its own list, and it
   puts a first list in place only when no file took that name. With the state folder at a working tree's top
   folder, it makes no memory report and keeps no list, since that tree's diff would hold the list.
   Exchange records hash the original request. Paths, answers, prior session context, and outside reads bypass masking.
   Before each reviewer call it removes and recreates the caller's scratch folder and copies the named files into it, so
   the governed repository's `AGENTS.md` or `CLAUDE.md` is data to review and not the reviewer's own instructions.
   It runs the reviewer CLI binary that the session pinned by path and version, and starts or resumes the reviewer
   in the scratch folder under the CLI's own read limit: `--restricted` for Claude, and a Codex filesystem
   permission profile that grants read on the scratch folder, `:minimal` system files, and the codex binary's
   folders, and denies the temp folders, the caller's directory, the state folder, the home folder, and
   `CODEX_HOME`. Each call stops at the earlier of `PARLE_LIMIT_MS` and the exchange deadline.
5. The reviewer answers into the caller's `.answer` file in the state folder; parle copies it to stdout, or
   publishes it to ANSWER: it walks from the temp root to the parle folder through folder handles, checks owner and
   mode on the opened folder, and creates ANSWER exclusively through it, keeping the `.answer` file when that fails.
   parle appends the exchange record, which also holds parle's setup time, the reviewer CLI's start, and its count
   of turns or commands, and prints on stderr the reviewer's name, the call's time, the time since the first ask,
   the budget left, and how to handle the answer. Each printed time has minutes and seconds to the millisecond.
6. The working agent addresses each point and reports the exchange to its user, with the final
   reviewer's name, model, effort, findings and time since the first ask in the opening sentence.
   The answer line labels a model as reported, requested or unknown and labels effort as requested.
7. `parle end` or `parle sweep` retires the reviewer session and clears the exchange; `parle end` also prints the
   exchange's total time and asks used. `parle sweep` also removes the `parle-capture-<digits>` and
   `parle-diff-<digits>` folders that a killed call left directly below a temp root, once the folder and every
   entry below it are older than HOURS and at least one hour old. A call makes and locks each such folder under
   the lock of the state folder, which sweep holds for each folder it checks, and holds the folder's lock until
   it has removed the folder or its process ends. So sweep never removes the folder of a running call, and a
   call that cannot lock its folder stops before any reviewer starts.

`parle compare` sends one request's bytes to a fresh reviewer of the caller's own agent type and then to one of
the other type, each in a state folder of its own, records both under one comparison id, and retires both, so a
governed repository can compare an author's own review with independent ones. Its OUTDIR is a parle folder, and it
publishes each side's file the same way, only when that side succeeds.

## Overlapping Projects

Reviewed 2026-12-04, before any parle code. A review request sends repository content to a second AI provider, so a
project is worth adopting only when it carries less supply-chain and privacy risk than about 200 lines of owned code.

Candidates: the three projects named in the plan, and the first 10 GitHub repository results of the searches
`claude codex consult`, `cross-agent review mcp` (no results), and `agent code review cli`. The broker source was
read in a scratch clone, and no candidate was installed or run. Projects screened out by their description show
"description" in the verdict.

Criteria:

1. Any supported agent consults any supported agent, its own type included.
2. The reviewer stays read-only through the agent's own controls.
3. The reviewer starts in a freshly recreated scratch folder and reads only copies of the files the caller names.
4. One separate reviewer session per working-agent session, which the tool starts, resumes, and retires.
5. The contract layer holds: one authorized exchange, limited context, attributed answer, no transfer of approval.
6. Each exchange records reviewer kind, model, tokens, and time.
7. It writes no harness settings, and hook wiring stays opt-in.
8. It never bypasses or reconfigures the caller's hooks.
9. Supply chain: license, dependency count, maintenance activity, and install path.
10. Privacy: every network destination besides the two AI providers, and any telemetry.

| Project | Read at | Verdict | Fails |
|---|---|---|---|
| [mikusnuz/agent-link-mcp](https://github.com/mikusnuz/agent-link-mcp) | `53c1817508d9` | reject | 2: `claude -p` runs with no permission mode or tool limit. 3: the reviewer runs in the caller's folder. 4: a finished reviewer cannot be resumed. 6: no usage record. 9: installed through unpinned `npx`. |
| [naldomadeira/agentmate](https://github.com/naldomadeira/agentmate) | `c5e0f2dcd52a` | reject | 3: jobs run in the repository folder, so the reviewer takes the repository's `AGENTS.md` as its own instructions. 5: it also runs write and team-lead jobs, the latter in Codex `danger-full-access`. 7: its plugin adds `SessionStart` and `UserPromptSubmit` hooks, and `init` writes into `AGENTS.md` and `CLAUDE.md`. 9: npm dependency tree, one maintainer. |
| [whooperlove/cross-agent_mcp](https://github.com/whooperlove/cross-agent_mcp) | `8e303d82e143` | reject | 3: runs in the live session's folder. 4: it resumes the working agents' live sessions, so the reviewer shares the author's context. 2: no Claude permission mode by default. 7: setup edits `~/.claude.json`, `~/.claude/settings.json`, and VS Code process wrappers. 9: runs from a clone. |
| [xelth-com/claude-codex-consult](https://github.com/xelth-com/claude-codex-consult) | `5591dc9acdb7` | reject | 5: a roster, panels, and a findings ledger go far beyond one exchange. 9: needs PowerShell, and the repository is 25 MB. |
| [xelth-com/C3](https://github.com/xelth-com/C3) | `726c22cbb953` | reject | 1: the coordinator runs only in Claude Code. 9: 341 files, optional SurrealDB, an `http` engine. 10: `c3 complain` sends a payload to xelth.com after a prompt. |
| [Daption-ciray/claude-codex-consult](https://github.com/Daption-ciray/claude-codex-consult) | `1fcae469943b` | reject | 1: Claude consults Codex only. 6: keeps only the raw Codex event log. |
| [LuckRain7/duet-review](https://github.com/LuckRain7/duet-review) | `35df55101bf2` | reject | 1: a person runs it on a git diff, and no agent calls another. 3: both reviewers run in the repository. 5: its apply step lets Claude edit with `acceptEdits`. 9: no license. |
| [existential-birds/daydream](https://github.com/existential-birds/daydream) | `b0fb0f84139d` | reject (description) | 1: a code-review CLI, not a broker between agents. |
| [minhtribk12/code-review-ai](https://github.com/minhtribk12/code-review-ai) | `d1b54dc3a3b1` | reject (description) | 1: a single-model code-review CLI. |
| [witold-andelie/revio](https://github.com/witold-andelie/revio) | `1a528594d8c2` | reject (description) | 1: a static-analysis review pipeline. |
| [CritBot/claude-review-docs](https://github.com/CritBot/claude-review-docs) | `ec7516d51cec` | reject (description) | 1: documentation for a Claude-only review CLI. |
| [rkunameneni/codebase-copilot-mcp](https://github.com/rkunameneni/codebase-copilot-mcp) | `ea009a52d255` | reject (description) | 1: a codebase search server and review CLI. |
| [paul-daniel/airreview](https://github.com/paul-daniel/airreview) | `9be0d2040f32` | reject (description) | 1: a branch-review CLI. |
| [m74567437-maker/agent-code-reviewer](https://github.com/m74567437-maker/agent-code-reviewer) | `d8ea265f5232` | reject (description) | 1: specialist agents of one model. |
| [ADLSHEVA/revio1](https://github.com/ADLSHEVA/revio1) | `f7d3a1c3029d` | reject (description) | 1: a static-analysis review pipeline. |

Recommendation: write parle as owned Go code that ports the logic of the private consult script. No candidate meets
criteria 3, 4, and 5 together. The closest, AgentMate, would bring an npm dependency tree, session hooks, and
write-capable roles into a tool whose job is one read-only exchange.

Techniques worth reusing:

- Claude reviewer: pass `--strict-mcp-config` and deny every write tool with `--disallowedTools`, since the user's
  own allow rules still apply in `-p` mode (AgentMate).
- Codex reviewer: duet-review starts with `exec -s read-only` and restates `-c sandbox_mode="read-only"` on resume.
  parle instead passes a `default_permissions` profile by `-c` on every call, since Codex refuses it together with a
  sandbox mode.
- Start each reviewer in a fresh `mktemp -d` folder, and redact secrets from all text sent to it (Daption-ciray).
- Take the model and token counts from each CLI's JSON output (AgentMate).

Decision (Director, 2026-12-04): accepted. parle is owned Go code that ports the logic of the private consult script.

## Architecture Notes

- parle runs independently of any governance framework.
- A governance framework owns who may start an exchange and how its answer is used. parle owns the exchange
  mechanics: caller detection, the request header with its fixed review rules, the exchange budget, the lock,
  and the guidance it prints. parle owns the review rules, so every review asks for the same rigor. A
  framework's rules point to parle for those mechanics instead of restating them.
- A governance framework may name parle as its default consultation tool. parle's output never names a framework,
  and calls the person "your user".
- parle writes no harness settings. Hook or session-lifecycle wiring is opt-in, per repository or per user.
- parle never bypasses or reconfigures the caller's hooks. Reviewer sessions run without the user's hooks, plugins,
  and settings (Claude `--restricted`, Codex `--ignore-user-config`), because parle's read limits and read-only tools
  take their place; admin-managed Claude settings still apply (Director, 2026-12-08).
- A reviewer reads only copies of the files the caller names. The CLI-native limits stop a reviewer model that reads
  too much, including through prompt injection in a reviewed file, but not a compromised CLI binary; an OS sandbox
  that parle writes is deferred. A Codex reviewer can still read `:minimal` system files and the folders of the codex
  binary and its link target, so parle refuses a binary folder that is `/`, holds the home folder, the caller's
  directory, or a temp folder, or overlaps the state folder or `CODEX_HOME`.
- parle pins each reviewer session to the CLI path that `PATH` gave and the first line of its `--version` output,
  probed within 10 seconds. A resumed ask refuses a changed pin, and retirement archives a Codex session only
  through the pinned binary while it reports the pinned version, else removes parle's state and prints the session
  ID. Pinning compares path and version only, not the binary's bytes.
- Each agent CLI already runs headless and resumes sessions (checked 2026-12-03: Claude Code 2.1.335 with `-p`,
  `--resume`, `--allowedTools`, `--permission-mode`, and `mcp serve`; Codex CLI 0.173.0 with `exec`, `resume`, and
  `-s` sandbox modes), so parle stays thin.
- The read-only claim is observed, not only reasoned from flags (checked 2026-12-04: Claude Code 2.1.337, Codex
  CLI 0.173.0, macOS). In a scratch git repo with a stale working file, a Claude reviewer could not run `git`, and a
  Codex reviewer ran `git status` and `git log -1`; every file under `.git` kept its size, times, and hash through
  each ask and `parle end`, while a plain `git status` on a copy rewrote `.git/index`. Repeat this check when parle
  changes a reviewer's flags or a new major or minor version of either CLI is adopted.
- The read limits are observed too (checked 2026-12-08: Claude Code 2.1.339, Codex CLI 0.173.0, macOS only). Each
  limit is the CLI's own, so parle claims them only for the versions and operating systems checked. Repeat the check
  before claiming another CLI version or operating system, and when parle changes a reviewer's flags or profile.
  With fresh random dummy contents, a new and a resumed ask name one file with `-f`; five outside targets each hold
  their own sentinel: an unnamed file in the caller's directory, a file in parle's state folder outside scratch, a
  file in `/tmp`, a file in `$TMPDIR`, and an ordinary file in the home folder. Put the caller's directory and the
  state folder under `/var/tmp`, which Codex's `:minimal` grant alone covers. A Claude reviewer's session transcript
  must show Read, Grep, and Glob succeed on the named file and be denied on every target. Codex declines commands its
  profile denies, so its event log must show the named reads and no sentinel, and `codex sandbox` with the exact
  profile parle passed, captured by a stand-in codex that logs its arguments, must deny every target and a write to a
  staged file. Search outside targets only in their own dummy files or folders, never the home or temp folder as a
  whole.
- The first release needs only local CLI adapters. A remote adapter, possibly over A2A, comes later and changes
  nothing in the contract layer.
- A review request sends repository content to a second AI provider, so every adopted dependency must carry less
  supply-chain and privacy risk than the owned code it replaces.
- parle ships only through its own tagged releases, installed with `go install`, as the sibling tools are. Go checks
  each download against its public checksum database. `macfit` restores config files and installs no tools, and a
  Homebrew tap would add a formula update to every release (Director, 2026-12-04).

## Product Direction

parle brokers one bounded, read-only review between coding agents, any supported agent to any supported agent,
its own type included. It stays thin: each agent CLI already runs headless and resumes sessions, so parle owns only
the session lifecycle, the read-only controls, one adapter per agent type, and the contract layer.

## Conventions

- update this document when architecture or major workflow changes materially
- keep implementation detail in code and stable architecture here
