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

## Quick Start

The working agent writes its review request to a file in a private folder, and parle writes the answer beside it.
Use the path printed by `parle folder` in place of `/tmp/parle.a1b2`, and read each answer before `parle end`.
The three `parle ask` lines are alternatives: the first asks a question, `-d` reviews a change, and `-p` reviews a
plan.

```bash
parle folder
parle ask /tmp/parle.a1b2/request.md /tmp/parle.a1b2/answer.md
parle ask -c codex -d /tmp/parle.a1b2/request.md /tmp/parle.a1b2/change.md
parle ask -p plan.md /tmp/parle.a1b2/request.md /tmp/parle.a1b2/plan.md
parle end
```

## Commands

| Command | What it does |
|---|---|
| `parle ask` | Sends the request to the caller's reviewer and writes the answer to ANSWER or stdout. |
| `parle compare` | Asks a fresh reviewer of the caller's type, then one of the other type. |
| `parle end` | Retires the caller's reviewer session, clears its exchange, and removes its folders. |
| `parle sweep` | Retires ended or idle sessions and removes old parle folders. |
| `parle folder` | Creates a private request folder under `/tmp` and prints its path. |
| `parle answer` | Prints the caller's saved answer. |
| `parle guide` | Prints how to write a request and handle the answer. |
| `parle help` | Prints every command, option, and setting. |
| `parle version` | Prints the version. |

## Ask Options

| Option | What it does |
|---|---|
| `-f, --file PATH` | Shares a copy of one file, up to 10 MiB; repeat it for each file. |
| `-p, --plan PLAN` | Attaches a plan and adds plan review questions. |
| `-d, --diff` | Attaches the working tree's diff against the last commit and adds change review questions. |
| `-b, --base REV` | With `-d`, compares with this commit instead. |
| `--full` | With `-d`, sends the full diff again. A later `ask -d` of an exchange sends only the edits since the last one. |
| `-m, --model MODEL` | Names the reviewer's model; needs a named REVIEWER. |
| `-c, --caller AGENT` | Selects the inherited `claude` or `codex` session. |

## Settings

| Setting | Default | What it sets |
|---|---|---|
| `PARLE_ASKS` | `5` | Asks per exchange. |
| `PARLE_WINDOW_MS` | `1800000` (30 minutes) | Time from the first ask to the exchange deadline. |
| `PARLE_LIMIT_MS` | `600000` (10 minutes) | Time limit of each reviewer call. |
| `PARLE_EFFORT` | `high` | Reviewer effort: `low`, `medium`, `high`, `xhigh`, or `max`. |
| `PARLE_STATE` | `$XDG_STATE_HOME/parle`, else `~/.local/state/parle` | State folder. |
| `-m` | `claude-opus-5-5` for Claude, `gpt-6.2-astra` for Codex | Model of a new reviewer session. |

An optional file, `$XDG_CONFIG_HOME/parle/config.json`, else `~/.config/parle/config.json`, sets the default model
and effort of each reviewer type, so you can move to a new model without a parle release:

```json
{
  "claude": {"model": "claude-opus-5-5", "effort": "high"},
  "codex": {"model": "gpt-6.2-astra", "effort": "high"}
}
```

Every key is optional. `-m`, and `-o` and `-t` of `compare`, win over the file's model, and `PARLE_EFFORT` wins over
its effort. The file wins over the defaults in the table. `ask` and `compare` stop on a fault in the file and name it.
An open reviewer session keeps its model until `parle end`.

## Safety

- Masking: parle masks known credential formats in the request, the shared files, and the diff.
- Read-only reviewers: a reviewer reads copies of the shared files and writes nothing.
- Isolation: each reviewer is a separate session in a fresh scratch folder, under its CLI's own read limit,
  without the user's settings, hooks, plugins, or MCP servers.
- Binary pinning: a session records the CLI's path and version, and a resumed ask refuses a change.
- Details: [how parle behaves](arch.md#behavior).

## Limits And Risks

- parle masks recognized AWS access keys and named AWS secret access keys, GitHub and Slack tokens, Anthropic,
  OpenAI, and Google API keys, Stripe live keys, and PEM private-key bodies. Other formats and generic passwords
  can pass through, and masking can make a binary copy unreadable.
- The paths of shared files, answers, earlier session context, and files read outside the staged copies are not
  masked.
- The diff of `ask -d` covers the whole working tree, so each new file that git does not ignore can reach the
  reviewer, and a second provider on fallback, apart from the entries that parle leaves out and names.
- With `-b`, a diverged base can show reversed changes, and removed historical lines can reach a reviewer,
  a fallback included.
- A Codex reviewer can also read system files that Codex's `:minimal` grant covers outside the denied folders,
  such as `/etc/hosts`, and the folders holding the codex binary and its symbolic-link target.
  Admin-managed Claude settings still apply to a Claude reviewer.
- No read limit protects against a compromised CLI binary. Pinning compares the path and version only, not the
  binary's bytes.
- The read limits were checked live only on Claude Code 2.1.339 and Codex CLI 0.173.0, on macOS. Each limit is
  the CLI's own, so check it again before relying on another CLI version or operating system; `arch.md`
  describes the check.
- If an ask was killed before it finished, its saved answer may be incomplete. Use it as a review only after
  parle reported a publication failure.
- Cleanup checks a recorded folder's device, inode, and birth time, so a new folder that reuses a deleted
  folder's inode is kept. Where the filesystem reports no birth time, cleanup keeps recorded folders and says
  why. Cleanup refuses symlinks and nonregular entries, rechecks each file just before removing it, and
  preserves folders another exchange using the same state root claims.
- parle protects folders against other parle commands through a shared lock. Against other processes of the
  same user it only narrows the race: concurrent changes or I/O errors can leave a partly emptied folder.
- Use output folders outside session state trees. A temp root used as session state must be private and owned by
  the user running parle. In such a root, a folder that another program makes with a caller-like name, such as
  `claude-notes`, and a `reviewer` file naming `claude` or `codex` can be retired as a session once stale.
- An active comparison protects its output until it finishes; later sweeps can remove the folder once stale.
- `parle sweep` can remove folders that `end -k` kept, and folders that sessions using another state root left,
  once they are old enough.

## Codex Rules

Codex runs each command in its sandbox, where parle cannot start a reviewer, so it asks for approval on every parle
call.
These rules let Codex run parle outside its sandbox without that prompt.
Save them as a `.rules` file in `$CODEX_HOME/rules/`, `~/.codex/rules/` by default, then restart Codex.

```python
# parle: let Codex run consultations outside its sandbox.
prefix_rule(
    pattern = ["parle", ["ask", "answer", "end"]],
    decision = "allow",
    justification = "ask, answer, and end run a consultation, read its saved answer, or retire it",
    match = ["parle ask /tmp/parle.a1b2/request.md /tmp/parle.a1b2/answer-1.md", "parle answer -c codex", "parle end"],
    not_match = ["parle compare request.md out", "parle sweep"],
)

prefix_rule(
    pattern = ["parle", ["guide", "help", "version", "--help", "-h", "--version"]],
    decision = "allow",
    justification = "these parle commands print text and change no files",
    match = ["parle guide", "parle --version"],
    not_match = ["parle ask", "parle sweep"],
)

prefix_rule(
    pattern = ["parle", ["compare", "sweep"]],
    decision = "prompt",
    justification = "compare runs two reviewers outside the exchange limit; sweep retires other callers' sessions",
    match = ["parle compare request.md /tmp/parle.cmp", "parle sweep 0"],
    not_match = ["parle ask", "parle end"],
)
```

- The allowed commands run outside the Codex sandbox, and parle itself keeps them to a consultation: ANSWER and
  OUTDIR must be parle folders, CALLER must be the session the environment names, and MODEL may not look like an
  option.
- The allowed `parle end` removes the exchange's registered folders by default.
- The `ask` rule also allows `parle ask -d`, which sends the reviewer each new file that git does not ignore.
- `compare` prompts because it runs two reviewers outside the exchange limit; `sweep` prompts because it retires
  other callers' sessions.
- A parle command that these rules do not name falls to Codex's other policies.
- The `match` and `not_match` lines are tests that Codex runs when it loads the file; their paths limit nothing.
- The rules cannot check whether the user authorized a consultation, so the caller's own rules decide when an
  exchange may start, a new one after `parle end` included.
- The CALLER check limits which session a call may name; it does not prove which agent runs.
- Codex matches a rule only on a plain command, so run parle as `parle guide` describes, with literal arguments.

Residual risks:

- A caller could make a `parle.*` folder inside another app's temp folder, and parle would create a new file there.
- parle trusts `TMPDIR`, which a command that these rules allow cannot change; a `TMPDIR` outside conventional temp
  storage, such as one inside the home folder, makes `parle.*` folders there valid destinations.
- A process that moves a parle folder after parle opens it moves the answer with it, so a sandboxed caller can place
  an answer only where its sandbox could already move that folder.

Run `parle folder` inside the Codex workspace sandbox with writable `/tmp`.

## Claude Code Rules

Add these entries to the corresponding permission lists in Claude Code settings.
See [Claude Code permission rules](https://code.claude.com/docs/en/permissions).
Without the `Edit` and `Read` rules, Claude Code asks before it writes a request or reads an answer in a
`parle.*` folder. It checks `/tmp` and `/private/tmp` paths separately, so the rules name both.
The rules let the caller read and write any file in any `parle.*` folder directly below either path.

```json
{
  "permissions": {
    "allow": [
      "Bash(parle folder)", "Bash(parle guide)", "Bash(parle help)", "Bash(parle --help)",
      "Bash(parle -h)", "Bash(parle version)", "Bash(parle --version)",
      "Bash(parle ask *)", "Bash(parle answer *)", "Bash(parle end *)",
      "Edit(//tmp/parle.*/**)", "Edit(//private/tmp/parle.*/**)",
      "Read(//tmp/parle.*/**)", "Read(//private/tmp/parle.*/**)"
    ],
    "ask": ["Bash(parle compare *)", "Bash(parle sweep *)"]
  }
}
```

## More

- `parle --help` lists every command, option, and setting; `parle COMMAND --help` shows one command; `parle guide`
  shows how to write a request and handle the answer.
- [The architecture](arch.md) describes how parle is built and how it behaves, edge cases included.
- See [the project agreement](AGENTS.md) for the rules on planning, reviewing and releasing changes.
