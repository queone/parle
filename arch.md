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
- `internal/consult/settings.go`: the config file and the choice of each reviewer's model and effort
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
   sending the request, parle masks the credential formats that `README.md` Limits And Risks lists in the request
   and each captured file, including binary files.
   It reads each file whole, and refuses a source file above 10 MiB before any reviewer starts, which limits what
   parle reads from each file; a masked copy can be larger than its source. The request header and stderr report counts by source and kind once per invocation.
   Fallbacks and both comparison sides reuse the masked payload and capture. Each resumed ask masks its new inputs.
   With `ask -p PLAN`, the plan is a masked copy like a file named with `-f`. After the caller's text,
   parle names the plan by its copy path from the header and adds fixed plan review questions.
   Every reviewer labels each finding High, Medium, or Low. High covers lost data, an exposed secret,
   or a broken promise of a shared plan in a setup it covers.
   A plan review asks which choices the original request did not name.
   With an attached diff, a change review asks whether each test can fail and which behaviors the original request did not name.
   parle adds each of these two sets of questions once in an exchange; see Behavior, Exchanges.
   Every request with an attached diff asks the reviewer to mark as pre-existing each finding that the change
   did not introduce or expose, where the change is all of the work under review, and to name the side,
   old or new, of each diff line number that a finding cites.
   With `ask -d`, parle then builds the diff of the working tree itself, after the budget check. It asks git only for the list of changed and untracked files and for the stored copy of each one, reads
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
   With the default base the ask can proceed without a diff only when `-p` names a plan or the tree is clean;
   an ask that could attach none of the work otherwise stops and names a plain ask with `-f` files. It stops
   when the last commit does not descend from the base of the exchange's earlier `ask -d`, and names `-b HEAD`,
   `-b REV`, or on a branch with no commit `parle end`. It stops when a git call fails, at the source read
   limit's first overflow, when the diff passes 10 MiB, when building it takes more than 60 seconds, or
   when the top folder is replaced.
   The error of an explicit base that git cannot serve says to ask without `-d`, `-b` and `--full`; a base that
   names no one commit says to pass `-b` a revision that names one. A failed git call says to use a plain ask with
   selected `-f` files, and a signal that stops the build says to run the same ask again.
   Once the answer is delivered, parle keeps the masked copy of each file in the diff in the caller's state
   folder, under `reviewed`. A later `ask -d` of the exchange, with neither `--full` nor `-b`, compares each kept
   path with its kept copy and every other path with the base of that ask, so its diff holds only the edits since.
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
   Exchange records hash the original request.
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
6. The working agent addresses each point and reports the exchange to its user: the outcome, then one line
   of facts on the final review, with no period, such as
   `Consultation · codex gpt-6.2-astra high · 1 High, 2 Medium, 0 Low · elapsed 9m 43s`, then a line per
   finding. Elapsed is the time since the first ask, which holds the agent's own work between asks; the
   line shows no other time. parle keeps no link between exchanges, so when the caller's workflow counts
   several exchanges as one review, the caller adds their elapsed times and rounds once.
   The answer line labels a model as reported, requested or unknown and labels effort as requested.
7. `parle end` or `parle sweep` retires the reviewer session and clears the exchange; `parle end` also prints the
   exchange's total time, asks used, the time of each ask whose answer `parle ask` delivered, and the sum of
   two or more such times. `parle sweep` also removes the `parle-capture-<digits>` and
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

Decision: accepted. parle is owned Go code that ports the logic of the private consult script.

## Architecture Notes

- parle runs independently of any governance framework.
- A governance framework owns who may start an exchange and how its answer is used. parle owns the exchange
  mechanics: caller detection, the request header with its fixed review rules, the exchange budget, the lock,
  and the guidance it prints. parle owns the review rules, so every review asks for the same rigor. A
  framework's rules point to parle for those mechanics instead of restating them.
- A governance framework may name parle as its default consultation tool. parle's output never names a framework,
  and calls the person "your user". The report line's label `Consultation` is the one allowed overlap with a
  framework's words; the verb "consult" stays out.
- parle writes no harness settings. Hook or session-lifecycle wiring is opt-in, per repository or per user.
- parle never bypasses or reconfigures the caller's hooks. Reviewer sessions run without the user's hooks, plugins,
  and settings (Claude `--restricted`, Codex `--ignore-user-config`), because parle's read limits and read-only tools
  take their place.
- A reviewer reads only copies of the files the caller names, apart from the exceptions that `README.md` Limits
  And Risks lists. The CLI-native limits stop a reviewer model that reads too much, including through prompt
  injection in a reviewed file; an OS sandbox that parle writes is deferred. parle refuses a codex binary folder
  that is `/`, is or holds the home folder, the caller's directory, or a temp folder, or overlaps the state folder
  or `CODEX_HOME`.
- parle pins each reviewer session to the CLI path that `PATH` gave and the first line of its `--version` output,
  probed within 10 seconds. A resumed ask refuses a changed pin, and retirement archives a Codex session only
  through the pinned binary while it reports the pinned version, else removes parle's state and prints the session
  ID.
- Each agent CLI already runs headless and resumes sessions (checked 2026-12-03: Claude Code 2.1.335 with `-p`,
  `--resume`, `--allowedTools`, `--permission-mode`, and `mcp serve`; Codex CLI 0.173.0 with `exec`, `resume`, and
  `-s` sandbox modes), so parle stays thin.
- The read-only claim is observed, not only reasoned from flags (checked 2026-12-04: Claude Code 2.1.337, Codex
  CLI 0.173.0, macOS). In a scratch git repo with a stale working file, a Claude reviewer could not run `git`, and a
  Codex reviewer ran `git status` and `git log -1`; every file under `.git` kept its size, times, and hash through
  each ask and `parle end`, while a plain `git status` on a copy rewrote `.git/index`. Repeat this check when parle
  changes a reviewer's flags or a new major or minor version of either CLI is adopted.
- The read limits are observed too (checked 2026-12-08, on the versions and system that `README.md` Limits And
  Risks names). Repeat the check before claiming another CLI version or operating system, and when parle changes
  a reviewer's flags or profile.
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
  Homebrew tap would add a formula update to every release.

## Product Direction

parle brokers one bounded, read-only review between coding agents, any supported agent to any supported agent,
its own type included. It stays thin: each agent CLI already runs headless and resumes sessions, so parle owns only
the session lifecycle, the read-only controls, one adapter per agent type, and the contract layer.

Its goal is the shortest time to an accurate, checked review. Judge each change against five standing goals,
from `benchmarks/review-effectiveness-audit.md`:

1. Review the right evidence: the intended base, with all of the work attached.
2. Never count a blank or unreadable answer as a review.
3. Ask questions that lead the reviewer to test and disprove its own findings.
4. Keep the guide, help and command syntax short enough to find the right command fast.
5. Keep the Go code in parts small enough to check one decision at a time.

That file's status table says what shipped for each goal and which `plan.md` idea holds the rest.

## Conventions

- update this document when architecture or major workflow changes materially
- keep implementation detail in code and stable architecture here

## Behavior

This part says how parle behaves, edge cases included. It adds to `parle --help`, `parle guide`, the sections
above, and `README.md` Limits And Risks, and repeats none of them.

### Help

- `parle COMMAND --help` and `parle help COMMAND` print the help of one command. parle reads a help option,
  `--help`, `-h` or `-?`, only as the first argument after the command, and takes no argument after it. It then
  reads no `PARLE_*` setting and no state, starts no reviewer and changes no file. `parle help help` prints the
  full help; a command that parle does not know, or one more argument, is a usage error with exit 2. parle
  reads no help option after another argument: `parle ask -d --help` is an error and starts nothing.

### Masking

- The reviewer header and stderr list masking counts only when masking occurs.
- Source files stay unchanged.

### Files

- A relative `-f` or `-p` PATH resolves against the current directory. A named file may lie inside or outside
  the current directory.
- A missing path, a broken link, a directory, or another non-regular file fails the ask before any reviewer call.
- If you repeat `-p`, the last plan wins.

### Diffs

- The diff of `ask -d` is the net change from the base to the files on disk. With the default base in a
  repository with no commit, every file is new.
- parle masks a secret in a file's name too.
- A renamed file shows as one pair, `rename from a/OLD` and `rename to b/NEW`, with only its changed lines.
  git pairs the masked copies in parle's temp folder, with its default similarity. The step that reads the
  repository still asks git for no renames, so no filter, hook, or diff program of the repository runs.
- When git warns that it skipped pairing, which it does above its file limit, the diff goes out with no pair:
  each renamed file is one removed file and one added file.
- The diff also leaves out files that git is told to skip. It names on stderr and in the header each symlink,
  nested repository, unreadable file, and file above 10 MiB that it leaves out.
- stderr names what parle attached before the reviewer starts, with each new file in the diff.
- With the default base, the review runs with no diff, and the header says why, on a clean tree. Outside a git
  working tree, without git 2.45 or newer on `PATH`, or when every changed file is left out or changed only
  inside masked values, it runs with no diff only with `-p`; without `-p`, the ask stops before it prints what
  it attached, counts no ask, starts no reviewer, and names each left-out file.
- A later `ask -d` or `--full` stops when the last commit does not descend from the exchange's earlier base,
  as after a reset to other history or a rebase. The error names `-b HEAD`, and `-b REV` with the commit the
  work starts from, which later asks reuse. On a branch with no commit, it names `parle end`.
- Checking timestamps or rereading files in a restored checkout can exhaust the 100 MiB source read limit even
  for a small diff.
- Commit, stash, or ignore the work that the review does not cover.
- The first `ask -d` of an exchange sends the full diff. That holds after `parle end`, and after the window or
  the ask limit ended the last exchange.
- A later `ask -d` sends only the edits since the exchange's last delivered `ask -d`, in any file. The header
  and stderr name the kept copies as the base. `--full` or `-b REV` sends the full diff again.
- parle keeps a file's masked copy only when the file was in a delivered diff. A file that it left out, or that
  changed only inside masked values, is compared with the base again, and so is named again.
- A later `ask -d` reads each kept path on disk, so a file that went back to its base content shows as an edit.
  It reads no kept path that git now ignores or is told to skip; an ignored one shows as removed.
- A kept copy is masked. A later `ask -d` cannot see a change that lies only inside a masked value of a kept
  file, and does not name that file.
- A plain `ask`, a failed `ask -d`, and an `ask -d` that compared no working tree leave the kept copies as
  they are. A delivered full diff replaces them all, also on a clean tree.
- When parle cannot read the kept copies, their base names no commit, or they belong to another working tree,
  the ask stops before any reviewer starts and counts no ask. Its error names `--full`.
- The record holds the size and SHA-256 of each kept copy. A later `ask -d` checks every kept copy against
  them before it builds its diff, also a copy whose file the diff then leaves out. A copy that is missing or
  changed stops the ask.
- Each kept copy counts once toward the 100 MiB source read limit of a later `ask -d`.
- parle marks the kept copies as out of date with a `reviewed.stale` file, from just before a reviewer starts
  on a compared diff until that ask's own copies have taken their place. An ask whose reviewer gives no answer
  takes its mark back. While the mark is there, a later `ask -d` stops and names `--full`.
- So a save that fails, or an ask that ends between the reviewer's answer and the end of the save, stops the
  next `ask -d`. Without the stop, a revert to an older kept copy would show as no edit. A failed save stops
  no ask by itself; stderr reports it.
- An answer that parle could not deliver leaves the mark as well, since `parle answer` can still deliver it.
- With no kept copies there is nothing to mark: after a first `ask -d` whose save did not finish, the next
  `ask -d` sends the full diff.
- The kept copies stay in the state folder until `parle end` or `parle sweep` clears the exchange. Their record
  holds each kept path as git names it, unmasked. They stay out of every diff by their names, in any letter
  case, also when the state folder holds the working tree, and when only a commit still holds them. A working
  tree inside them sends no file.

### Memory Report

- For a Codex caller, parle skips what Codex writes by itself: `raw_memories.md`, `phase2_workspace_diff.md`,
  and `rollout_summaries`.
- parle saves the list after each delivered `ask -d`, of any caller. The first `ask -d` lists every file.
- It lists no removed file. It lists a file whose name is not valid UTF-8 on every ask, since the saved list
  cannot hold that name.
- `memory.json` holds each file that parle found in each memory folder, not only the files of the last report:
  its folder, path, size, and modified time.
- To reset a `memory.json` that parle cannot read as its own list, remove that file.
- parle makes no first list on a file system without hard links.
- A state folder at a working tree's top folder gets no list also because a file there can be the project's own.
- parle skips dot files.

### Answers And Folders

- An ANSWER folder must be owned by the user who runs parle, with no group or other permissions, as
  `parle folder` creates it.
- parle refuses a temp folder that is the home folder or a parent of it, and accepts a temp folder by its given
  or its resolved path, such as `/tmp` or `/private/tmp`.
- parle writes ANSWER as a new file of mode `0600`.
- When ANSWER appears during the ask or cannot be written, the error gives the literal `parle answer` command for
  that caller.
- When the stdin form cannot write the answer to stdout, parle keeps the saved answer too, and the error ends with
  the same `parle answer` command. The ask is spent either way.
- Once a reviewer gives a good answer, parle removes its saved file only after delivery succeeds. Any step that
  then fails, such as a write of the exchange record or the session ID, keeps that answer and starts no fallback.
  The error of `ask` ends with the same `parle answer` command; `compare` keeps that side's answer beside its
  folder and names it, as when it cannot write to OUTDIR.
- The stdin form refuses a terminal or an empty stdin.

### Callers And Reviewers

- parle refuses a CALLER session id that contains `-compare-`, which names comparison sessions.
- A positional CALLER and the `-c` flag cannot be combined.
- Without CALLER or the flag, parle fails with an error naming both session variables when neither is set.
- An argument that starts with `claude:` or `codex:` is always CALLER.
- `ask`, `compare`, and `end` refuse a CALLER that the session variables do not name with exit status 1.
- After a successful ask, stderr names the answering reviewer, its reported or requested model, the requested
  effort, the call's time, and the time since the first ask. The report gives the outcome, then the line
  that starts `Consultation`, then the findings. The line shows one time, `elapsed`: the time since the
  first ask on the last answered-by line. By default it covers this exchange alone; when the caller's
  workflow joins earlier exchanges to the review, the caller adds each one's time, then rounds the sum
  once, to the second. It adds `, N unlabeled` after Low only when N is above zero.
- After `parle ask` delivers an answer, one write of the caller's exchange file saves the ask's time, the one
  its answered-by line showed, with the question flags. After a fallback from a reviewer that started, that
  time covers both reviewers. An ask that fails, or whose answer only `parle answer` delivers, adds no time.
  A failed write prints a note and stops no ask. Every write of the exchange file goes through a temporary
  file and a rename, so a failed write keeps the last good record. `parle end` lists the saved times after
  the total, as `; delivered asks took T1 + T2 = S`, with S the sum of the saved milliseconds, and an
  exchange file from an older parle lists none. A single time has no sum.
- Codex does not report its model, so a Codex summary line names the requested model. The line marks no setting
  as requested: the guide says once that effort is always requested, and so is a Codex model. A session that
  started before parle had default models has no model on record; write `unknown model` for it.
- Before a fallback, parle retires the failed session and says so on stderr, with the reason the failed CLI gave,
  such as a usage limit. An error puts that reason before the failed reviewer's log, so it still ends with its
  next step.
- When that retirement fails, no fallback starts, and the error ends with `parle end -k CALLER`, then the same
  `parle ask` command. `-k` keeps the registered folders.
- `-c AGENT` with no session in that agent's variable says to drop `-c` when the other agent's variable is set,
  and otherwise to pass CALLER. A file-form REVIEWER that is not claude or codex says to name one of them.
- An error names the failed reviewer's log only while that log exists. A fallback and `compare` remove the
  failed session, and its log with it, so their messages say that the log was removed and name no path.
- A named REVIEWER never falls back.
- The config file is `$XDG_CONFIG_HOME/parle/config.json`, else `~/.config/parle/config.json`. A relative
  `$XDG_CONFIG_HOME` counts as unset, and a relative home folder gives no file, so the working folder never
  supplies the file through a relative path. parle looks for no config file in a repository, but it does not
  check where the file really is. When the config folder is itself a repository, or the file is a link into one,
  a change there can change the next review's model and effort.
- A new session's model is the one that `-m`, `-o` or `-t` names, else the config file's for that reviewer type,
  else the built-in default. A call's effort is `PARLE_EFFORT`, else the config file's for the type that is
  called, else `high`. A resumed session keeps its model and uses the effort in force at that ask.
- `ask` and `compare` check the whole config file before any reviewer call, a value that a flag or variable
  overrides and the other reviewer's object included. An unknown or repeated key, a value that is not a string, a
  blank model or one that starts with `-`, an unknown effort level, broken JSON and an unreadable file each stop
  the command with exit 1. The error names the file and the fault. A missing file sets nothing, but a
  link whose target is gone, at the file or a folder above it, stops the command too.
- `end`, `answer` and `sweep` never read the config file, so a bad one blocks no cleanup.
- parle cannot tell whether a provider knows a model name. An unknown one fails at the reviewer CLI, and an ask
  that named no reviewer and has no session falls back, with the reason on stderr.
- A fallback reviewer requests the default model of its own type. The caller's type plays no part in the choice.
- A different model for a resumed session needs `parle end` first. That holds for a session whose first call
  failed on a misspelled model in the config file: fix the file, run `parle end -k`, which keeps the request's
  folder, and ask again.
- parle trims spaces before it refuses a model that starts with `-`, and checks a stored model too.

### Exchanges

- The caller's first ask starts its reviewer session; each later ask resumes it.
- An ask counts once it reaches a reviewer, even when the call fails or falls back.
- If a new Codex review exits 0 without a session ID, parle rejects the call and discards any answer
  it wrote. The usual fallback rules still apply.
- That error, Claude output that is not the expected JSON, and a Claude error reported with exit 0 end with the
  command to run again, as a blank answer does. A reported error says to resolve it first.
- A reviewer call that ends without an error and leaves no answer, or one with no byte other than white space,
  is a failed call, and each rule of a failed call applies, the fallback included. No `answered by` line names
  that reviewer, `compare` writes no file for that side, and the error ends with the command to run again.
  parle delivers every other answer byte for byte. The exchange record holds exit code -1 when parle could not
  use the reviewer's answer.
- A spent exchange refuses the ask with one stderr line that starts `parle ask: exchange limit reached`.
- A damaged exchange record refuses the ask until `parle end` clears it.
- parle adds its plan questions to each `ask -p` until one is delivered, and its test and behavior questions
  to each attached diff until one is delivered. A delivered ask is one whose answer reached stdout or ANSWER.
  The exchange record notes both. A record from an earlier release has no note, so the questions go once more.
  They also go once more when parle could not deliver the answer or could not write the note, also after
  `parle answer` delivered that answer; stderr reports a note that parle could not write.
- A later `ask -p` still names the plan, and every attached diff still asks for the pre-existing mark.
- While one call holds a caller's lock file in the state folder, a second `ask` or `end` for that caller fails at
  once, and `sweep` skips that caller.
- Every ask keeps the answer in the caller's `.answer` file in the state folder until it reaches stdout or ANSWER.
  A file or stdin ask clears the saved answer only when it tries to start a reviewer. An ask that holds the
  caller's lock and stops sooner, on its limit, a capture error, an `ask -d` stop, or another reviewer or model,
  keeps it, and its error ends with "an earlier answer is kept: run parle answer CALLER first".
  Both `end` and `end -k` clear the caller's saved answer. Sweep clears it when retiring that caller.
- `parle answer` leaves the saved file in place and spends no ask. It applies the same blank check
  as a new review. An empty file or one containing only white space gives exit 1 and empty stdout.
  Every other file prints byte for byte.
- With no saved answer, `parle answer` says that a delivered answer is in ANSWER or was printed, and otherwise
  to ask again with the request. A blank saved answer says to ask again.

### Compare

- OUTDIR is an empty parle folder, or a new `parle.*` folder that parle creates with mode `0700` in a folder at or
  below `$TMPDIR` or `/tmp`; parle checks it before either review.
- Each side's file holds the bytes that parle judged, whatever the staged file holds afterwards, as with `ask`.
- A side whose file cannot be written keeps its answer in a named `.answer` file in the state folder, and the
  error gives its path. Read it there before `parle end`, which clears the caller's saved compare answers;
  `parle sweep` clears old ones of every caller.
- "Own" means the caller's agent type; it matches the caller's model only when `-o` names that model.
- parle runs the second review even when the first fails, and exits non-zero when either review or either
  retirement fails.
- An interrupt or termination signal stops further reviews and still retires each started session.
- A side that passes `PARLE_LIMIT_MS` ends the error with "raise PARLE_LIMIT_MS or run the same parle compare
  command again with a new OUTDIR", since `compare` retires its sessions and has none to resume.
- `compare` neither uses nor is limited by the caller's exchange.

### Cleanup

- `end` prints `parle: removed` with each saved compare answer it removes, even when the caller has no reviewer
  session.
- `sweep` removes the registered folders of the sessions it retires, at any depth under the current temp roots.
- It also finds private, user-owned `parle.*` folders directly below `$TMPDIR` (the system temp folder by default)
  and `/tmp`, and removes one only when the folder and every entry in it are older than HOURS and at least one
  hour old.
- `sweep` prints `parle: removed` with each saved compare answer it removes.
- `end` and `sweep` keep a saved compare answer while its comparison side's folder still exists, and print
  `parle: kept` with the path and the reason for each one they keep or cannot remove.
- A call that cannot lock its folder says to point `TMPDIR` at another volume.
- Sweep keeps a folder, and says why, when it is not a private folder of the user, holds anything but folders and
  regular files, holds an entry on another device, or overlaps a temp root or the state folder.
- A repository or user that wants `end` and `sweep` to run on their own wires them to its agents' session hooks.

### Reviewer Limits

- When no files were shared, the header says so. It says the review allows no file edits, builds, or validation.
  A path that holds a control character, such as a line break, is printed quoted.
- The fixed review rules also tell the reviewer to back each finding with the file, the line, and the effect, and
  to say "no issues" plainly, with what it tried, when no finding holds up.
- With `ask -d`, the header names the working tree's top folder and the commit the diff is compared with, each
  file whose only change lies inside a masked value, and the reason for each entry that parle left out.
  When parle knows of work that it did not attach, the header tells the reviewer to say so in its answer.
- parle removes the copies of shared files after the ask or compare, and refuses when the temp folder lies inside
  its state folder.
- A fallback and each `compare` side count as reviewer calls. In the scratch folder, a file below the current
  directory sits at `files/<relative path>`, any other at `external/<absolute path>`.
- The temp folders that the Codex profile denies are `/tmp`, `/var/tmp`, and `$TMPDIR`. The profile grants no
  write. Install codex in a folder of its own.
- The user's MCP servers and sandbox settings do not reach a reviewer either. Codex sign-in still comes from
  `CODEX_HOME`.
- A resumed ask also refuses when the version probe fails, prints nothing, or runs past 10 seconds; run
  `parle end` and ask again. An interrupt stops the probe at once.
- `end`, `sweep`, `compare`, and a fallback are the paths that archive a Codex session; when parle prints the
  session ID, archive it by hand.
- A Claude reviewer runs with `--permission-mode plan`, only the Read, Grep, and Glob tools, and no MCP server.
- parle's own effort setting keeps a review from inheriting the effort set for interactive work. It sets a Claude
  reviewer's `--effort` and a Codex reviewer's `model_reasoning_effort`. In one measured review, `xhigh` took 2.5
  times as long and cost 2.4 times as much as `high`.
- A Codex reviewer is told, through Codex's `developer_instructions`, to pass `shell "/bin/sh"` and `login false` to
  `exec_command`, since Codex otherwise starts the user's login shell, and a login shell outside the system folders,
  such as a Homebrew shell, cannot start under the profile. This replaces any `developer_instructions` that a system
  Codex config sets; admin guidance that must coexist belongs in `additional_developer_instructions`.
- An interrupt or termination signal stops an ask, removes the copies, and keeps the reviewer session for the next
  ask to resume; a stopped ask never falls back.
- `ask` and `compare` stop when the old `PARLE_LIMIT` or `PARLE_WINDOW` is set, and name the new setting.
  Those held seconds, and parle never reads them as milliseconds. An empty setting, old or new, counts as unset.
  `end`, `answer`, and `sweep` read no time setting.

### Records

- The state folder itself is readable only by its owner.
- Each line of `exchanges.jsonl` also says whether parle chose the reviewer or fell back, and holds the request's
  `request_sha256`, of the caller's bytes without the header, and a `compare` run's `comparison_id`.
- `requested_model` is the model parle requested, the caller's `-m`, the config file's or parle's default, empty
  only for a session that started without one; `model` is the model the CLI reports, empty when it reports none, as
  Codex does.
- `effort` is the effort level that parle requested from that reviewer, and `error` is the error the reviewer
  reported, such as a usage limit, shortened to 300 bytes.
- parle leaves a field out only when its value is unknown.
  - `duration_ms` is the time of the reviewer call.
  - `setup_ms` is parle's own time before that call. Only the command's first reviewer call has it; a fallback's
    second reviewer and a `compare` run's second side leave it out.
  - A Claude reviewer adds `time_to_request_ms`, `api_ms` (the time spent in model calls), and `turns`, as Claude
    reports them.
  - A Codex reviewer adds `first_event_ms`, the time until parle saw its first event, which can read about 10 ms
    late, and `commands`, the number of commands it completed.
  - `resumed` says whether parle asked the CLI to resume a session, and `cli_version` is the version line the CLI
    printed.
- [Last Results](benchmarks/govna-release-safety/LAST_RESULTS.md) compares model effort levels, review times,
  reported costs, and discoveries of past review benchmark runs against a frozen govna source snapshot, with a
  date and time for each last run.
- [Config loader benchmark](benchmarks/config-loader/README.md) compares five reviews of one small change by old and new
  models, with each answer.
