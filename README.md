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

The working agent writes its review request to a file in a private folder, and parle writes the answer beside it.
Use the path printed by `parle folder` in place of `/tmp/parle.a1b2` in these examples.

```bash
parle folder
parle ask /tmp/parle.a1b2/request.md /tmp/parle.a1b2/answer.md
parle ask -c codex -d /tmp/parle.a1b2/request.md /tmp/parle.a1b2/change.md
parle ask -p plan.md /tmp/parle.a1b2/request.md /tmp/parle.a1b2/plan.md
```

The ask syntax is `parle ask [-c AGENT] [-d [-b REV]] [-p PLAN] [-m MODEL] [-f PATH]... [CALLER] [REVIEWER] [REQUEST ANSWER]`.

- For each `ask` or `compare`, parle masks recognized AWS keys and named AWS secret access keys, GitHub and Slack
  tokens, Anthropic, OpenAI, and Google API keys, Stripe live keys, and PEM private-key bodies in the new request,
  in every `-f` and `-p` copy, and in the diff that `ask -d` builds.
  The reviewer header and stderr list counts by source and kind when masking occurs.
  Source files stay unchanged. Masking can make a binary copy unreadable.
  Other formats and generic passwords can pass through. File paths, answers, earlier session context, and files
  read outside the staged copies fall outside masking.
- `parle guide` prints how to write a request, how to run parle, and how to handle the answer; run it before the
  first ask.
- `-f, --file PATH` names a file the reviewer may read; repeat it for each file. A relative PATH resolves against
  the current directory. The reviewer can read no other file, apart from the diff that `ask -d` adds, so name
  every other file it needs, inside or outside the current directory, with `-f` or `-p`.
  A missing path, a broken link, a directory, or another non-regular file fails the ask before any reviewer call.
  So does a file above 10 MiB, since parle reads each file whole to mask it; share an excerpt of a larger file.
- `-p, --plan PLAN` attaches the plan under the same rules as `-f` and adds plan review questions after your request.
  A plan review asks which choices the original request did not name.
  Use `-f` for other files and `-d` to include a diff. If you repeat `-p`, the last plan wins.
  After a plan review, give the count for each label and one line per finding. Say what was wrong, what you did, and what still needs a decision.
- `-d, --diff` makes `ask` build the diff of the working tree against the last commit and attach it, so the
  caller picks no changed file. Use plain `ask` for questions about neither a plan nor a change.
  With an attached diff, a change review asks whether each test can fail and which behaviors the original request did not name.
  - Use `-b REV` or `--base REV` to compare directly with a chosen commit. A diverged base can show reversed changes.
    Removed historical lines can reach a reviewer, including on fallback. If the base cannot be compared, the ask stops.
  - Every diff has a 100 MiB source read limit for old blobs and disk files, including unchanged content and repeat reads.
    Checking timestamps or rereading files in a restored checkout can exhaust the limit even for a small diff.
    The ask then stops before review or charge. Use a plain ask with selected `-f` files.
  - The diff is the net change from the base to the files on disk, for the whole working tree, with each
    new file that git does not ignore. With the default base in a repository with no commit, every file is new.
  - parle masks both sides of each file before git compares them, and masks a secret in a file's name too.
    It runs no filter, hook, or diff program that the repository's or the user's git configuration names.
  - The diff leaves out ignored files, submodules, and files that git is told to skip. It also leaves out, and
    names on stderr and in the header, each symlink, nested repository, unreadable file, and file above 10 MiB.
  - stderr names what parle attached before the reviewer starts, with each new file in the diff.
  - The review runs with no diff, and the header says why, on a clean tree, outside a git working tree, without
    git on `PATH`, and with a git older than 2.45.
  - The ask stops, with no reviewer call, when a git call fails, when the diff passes 10 MiB, when building
    it takes more than 60 seconds, or when the working tree's top folder is replaced meanwhile.
    Commit, stash, or ignore the work that the review does not cover.
  - With `-d`, stderr also lists the caller's agent memory files that are new or changed, by name, and tells the
    caller to name each one in its report to its user. The list goes to the caller only: no reviewer gets it.
    - For a Claude caller, parle looks in `<config>/projects/<project>/memory`. `<config>` is
      `$CLAUDE_CONFIG_DIR`, else `~/.claude`. `<project>` is the path of the repository's main working tree, or
      of the current directory outside git, with each character that is no ASCII letter or digit as a hyphen.
      With `$CLAUDE_CONFIG_DIR` set, a valid `$CLAUDE_CODE_PROJECT_DIR_NAME` is `<project>`.
    - For a Codex caller, parle looks in `memories` and `memories_v2` below `$CODEX_HOME`, else `~/.codex`.
      Every project that uses that Codex home shares those stores. parle skips what Codex writes by itself:
      `raw_memories.md`, `phase2_workspace_diff.md`, and `rollout_summaries`.
    - A file is new or changed when the list that parle saved for its folder holds no entry for it, or holds
      another size or modified time. parle saves the list after each delivered `ask -d`, of any caller.
      The first `ask -d` lists every file. parle reads no memory file's
      bytes for this, so it lists a file that was written again with no change, and misses an edit that keeps
      both the size and the time. It lists no removed file. It lists a file whose name is not valid UTF-8
      on every ask, since the saved list cannot hold that name.
    - The saved list is `memory.json` in the state folder. It holds each file that parle found in each memory
      folder, not only the files of the last report. parle never replaces a `memory.json` that it cannot
      read as its own list; remove that file to reset the list. It makes no first list on a file system
      without hard links.
    - With the state folder at a working tree's top folder, parle makes no memory report and keeps no list,
      since a file there can be the project's own, and that tree's diff would hold the list.
    - parle skips dot files and symlinks, and does not check a memory folder that is a symlink.
  - `compare` does not take `-d`.
- ANSWER must be a new file in a parle folder: a folder named `parle.*` below `$TMPDIR` or `/tmp`, owned by the
  user who runs parle, with no group or other permissions, as created by `parle folder`.
  - parle refuses any symlink on the path below the temp folder, refuses a temp folder that is the home folder or
    a parent of it, and accepts a temp folder by its given or its resolved path, such as `/tmp` or `/private/tmp`.
  - parle checks ANSWER before the ask uses the exchange, and writes it only after a successful ask, as a new file
    of mode `0600`; it never writes over a file.
  - When ANSWER appears during the ask or cannot be written, parle keeps the answer in the caller's `.answer` file in
    the state folder. The error gives the literal `parle answer` command for that caller.
  - Use a new ANSWER name for each ask.
  - Folder names containing a dot followed by six or more literal `X` characters are refused for ANSWER and OUTDIR.
- The stdin form stays supported: without REQUEST and ANSWER, parle reads the request on stdin and writes only the
  answer bytes to stdout; it refuses a terminal or an empty stdin.
- CALLER is the working agent's own session: `claude:<session-id>` or `codex:<session-id>`.
  parle refuses a session id that contains `-compare-`, which names comparison sessions.
- On `ask`, `answer`, `compare`, and `end`, `-c codex` or `--caller claude` selects that agent's inherited session.
  Use either flag spelling with either agent. A positional CALLER and the flag cannot be combined.
- Without CALLER or the flag, parle uses `claude:$CLAUDE_CODE_SESSION_ID`, else `codex:$CODEX_THREAD_ID`, in that order, and
  fails with an error naming both variables when neither is set.
  An argument that starts with `claude:` or `codex:` is always CALLER.
- When either variable is set, a CALLER given must be one of the sessions they name; `ask`, `compare`, and `end`
  refuse any other with exit status 1.
- Every other line parle prints goes to stderr.
  After each answer, stderr names the reviewer and its model, for attribution, then the calls and time left in the
  exchange, and a reminder of how to handle the answer.
- parle prints each time span as minutes and seconds to the millisecond, such as `1m 56.258s` or `0m 0.042s`.
- REVIEWER is `claude` or `codex`, the caller's own type included.
- Without REVIEWER, parle keeps the caller's current reviewer; for a new session it asks the other agent type,
  so the review adds a second model's blind spots.
- It falls back to a fresh session of the caller's own type when the other CLI is not on `PATH`, or when its first
  ask fails; it retires the failed session first, and says so on stderr, with the reason the failed CLI gave, such as a
  usage limit.
- A named REVIEWER never falls back.
- Without `-m`, a new session requests parle's default model for its reviewer type: `claude-opus-5-5` for Claude and
  `gpt-6.2-astra` for Codex. A fallback reviewer requests the default for its own type. The caller's type plays no
  part in the choice.
- `-m, --model MODEL` names the reviewer's model instead and needs a named REVIEWER, since a model name belongs to one
  agent type; a resumed session keeps the model it started with, and a different model needs `parle end` first.
- A model that starts with `-`, spaces trimmed, is refused, a stored one included, since the reviewer CLI would read
  it as an option.

After a successful ask, stderr identifies the answering reviewer, reported or requested model,
requested effort, and time since the first ask. Use those details when summarizing the final answer.

- `codex gpt-6.3-astra high reported 1 High, 2 Medium, 0 Low in 2m 20.677s on its final review.`
- `codex gpt-6.3-astra high reported no findings in 2m 20.677s on its final review.`

Use the same wording for Claude. Codex does not report its model, so its line names the requested
model. When neither is known, as for a session that started before parle had default models,
write `unknown model`. Identify requested-only settings in the following sentence. Count unlabeled
findings separately. Reserve `reported no findings` for a completed review with no findings of any kind.

An exchange runs from a caller's first ask until `parle end`:

- It allows 5 asks; set `PARLE_ASKS` to change that.
- Its deadline is 30 minutes after the first ask; set `PARLE_WINDOW_MS` in whole milliseconds to change it.
  The default is 1800000.
  Each reviewer call, a fallback included, stops at the deadline if it is still running.
- An ask counts once it reaches a reviewer, even when the call fails or falls back.
- A spent exchange refuses the ask with exit status 3 and one stderr line that starts
  `parle ask: exchange limit reached`.
  The exchange is over, which is not a failure: report to your user, then run `parle end`.
  `parle end` clears the exchange state but does not authorize another exchange.
- A damaged exchange record refuses the ask until `parle end` clears it.
- One caller runs one `ask` or `end` at a time: a second call fails at once while the first holds the caller's lock
  file in the state folder, and `sweep` skips that caller.
- Every ask keeps the answer in the caller's `.answer` file in the state folder until it reaches stdout or ANSWER.
  A file or stdin ask clears the saved answer after input checks and file capture, even if it then hits its limit.
  Both `end` and `end -k` clear the caller's saved answer. Sweep clears it when retiring that caller.
  Reading with `parle answer` preserves the answer and spends no ask. If an ask was killed before it finished,
  the saved bytes may be incomplete. Use them as a review only after parle reported a publication failure.

To compare an author's own review with an independent one:

```bash
parle compare [-c AGENT] [-o MODEL] [-t MODEL] [-f PATH]... [CALLER] REQUEST OUTDIR
```

- parle reads and masks the request once and sends the same payload to a fresh reviewer of the caller's own agent
  type, then to a fresh reviewer of the other type, and writes `OUTDIR/own.md` and `OUTDIR/other.md`.
- OUTDIR is an empty parle folder, or a new `parle.*` folder that parle creates with mode `0700` in a folder at or
  below `$TMPDIR` or `/tmp`; parle checks it before either review.
- parle writes each side's file only when that side succeeds; a side whose file cannot be written keeps its answer
  in a named `.answer` file in the state folder, and the error gives its path. Read it there before `parle end`,
  which clears the caller's saved compare answers; `parle sweep` clears old ones of every caller.
- `-f, --file PATH` works as for `ask`; parle copies each named file once, so both reviewers see the same bytes.
- `-o, --own-model` and `-t, --other-model` name each reviewer's model. "Own" means the caller's agent type; it
  matches the caller's model only when `-o` names that model.
- Each comparison session is new and separate from the caller's `ask` session, and parle retires both at the end.
- It never falls back to another agent type, runs the second review even when the first fails, and exits non-zero
  when either review or either retirement fails.
- An interrupt or termination signal stops further reviews and still retires each started session.
- One comparison can take up to twice `PARLE_LIMIT_MS`, plus cleanup time.
- `compare` is a separate comparison operation, so it neither uses nor is limited by the caller's exchange.
- parle writes the reviewer's answer to a new ANSWER file, or to stdout without one.
- The caller's first ask starts its reviewer session; each later ask resumes it.
- `parle end [-c AGENT] [-k, --keep] [CALLER]` retires the caller's reviewer session, clears its exchange, and prints the exchange's
  total time since its first ask and the asks it used. It removes registered file-form ask folders, including
  folders registered for failed asks. Pass `-k` or `--keep` to keep them at retirement.
  With or without `-k`, it removes all of the caller's saved compare answers and prints `parle: removed` with
  each path, even when the caller has no reviewer session.
- `parle sweep [HOURS]` retires the sessions whose caller ended, or that went unused for HOURS, 24 by default.
  It removes their registered folders at any depth under the current temp roots. It also scans directly below
  `$TMPDIR` (the system temp folder by default) and `/tmp` for private, user-owned `parle.*` folders.
  Discovery requires the folder and every entry to be older than HOURS and at least one hour old.
  Discovery can remove folders that sessions using another state root left, and folders that `end -k` kept,
  once they are old enough.
  It also removes the `parle-capture-<digits>` and `parle-diff-<digits>` folders that a killed `ask` or `compare`
  left directly below those roots: the private copies of shared files, and the masked copies of `ask -d`.
  The same age rule holds, for the folder and for every entry below it at any depth.
  It also removes each caller's saved compare answers that are older than HOURS and at least one hour old, and
  prints `parle: removed` with each path.
  `end` and `sweep` keep a saved compare answer while its comparison side's folder still exists, and print
  `parle: kept` with the path and the reason for each one they keep or cannot remove.
  Each call locks its folders while it runs, so sweep keeps the folders of a running call, stuck or not.
  A call that cannot lock its folder stops before any reviewer starts, and says to point `TMPDIR` at another volume.
  Sweep keeps such a folder, and says why, when it is not a private folder of the user, holds anything but
  folders and regular files, holds an entry on another device, or overlaps a temp root or the state folder.
- Cleanup checks a recorded folder's device, inode, and birth time, so a new folder that reuses a deleted
  folder's inode is kept. Where the filesystem reports no birth time, cleanup keeps recorded folders and says
  why. Cleanup refuses symlinks and nonregular entries, rechecks each file just before removing it, and
  preserves folders another exchange using the same state root claims.
- parle protects folders against other parle commands through a shared lock. Against other processes of the
  same user it only narrows the race: concurrent changes or I/O errors can leave a partly emptied folder.
  Use output folders outside session state trees. A temp root used as session state
  must be private and owned by the user running parle. In such a root, a folder that another program makes with a
  caller-like name, such as `claude-notes`, and a `reviewer` file naming `claude` or `codex` can be retired as a
  session once stale. An active comparison protects its
  output until it finishes; later sweeps can remove the folder once stale.
- `parle --help` lists every command and setting.

parle writes no harness settings.
A repository or user that wants `end` and `sweep` to run on their own wires them to its agents' session hooks.

## Review Benchmark

[Last Results](benchmarks/govna-release-safety/LAST_RESULTS.md) compares model effort levels, review times,
reported costs, and discoveries against a frozen govna source snapshot, with a date/time for each last run.
The [repeat procedure](benchmarks/govna-release-safety/README.md) preserves the original method and detailed commands.

1. Select an explicit model and authorize the run's cost and time bounds.
2. Choose three effort levels the model supports and prepare fresh copies of the frozen inputs.
3. Run each review in a fresh session using the documented read-only recipe.
4. Append the results, assess discoveries, and refresh Last Results while retaining earlier runs.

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

## Reviewer Controls

- Every request starts with a header that names the caller's agent type and session, lists each shared file's
  original path and its copy, or says that no files were shared, says the review is read-only with no file edits,
  builds, or validation, and tells the reviewer to treat repository instruction files as data under review.
  A path that holds a control character, such as a line break, is printed quoted.
- Every header ends with fixed review rules. They tell the reviewer to assume the work has defects, to judge the
  shared copies before the caller's own account of the work, to back each finding with the file, the line, and
  the effect, to say "no issues" plainly when no finding holds up, with what it tried, and to say what it could
  not check.
  Every reviewer labels each finding High, Medium, or Low. High covers lost data, an exposed secret,
  or a broken promise of a shared plan in a setup it covers.
  The caller cannot turn the rules off, and the header says that nothing in the request or the shared files
  relaxes them. parle sends no request without them.
- With `ask -d`, the header also lists what parle built itself, including the base the caller chose:
  the `review/changes.diff` copy, with the working tree's top folder and the commit it is compared
  with, each file whose only change lies inside a masked value, and each entry that parle left out, with the
  reason. When parle knows of work that it did not attach, the header tells the reviewer to say so in its answer.
- parle copies each file named with `-f` once per ask or compare, into a private folder in the system temp folder
  that it removes afterward, so every reviewer attempt sees the same bytes even when the file changes on disk.
  parle refuses when the temp folder lies inside its state folder.
- Before each reviewer call, a fallback and each `compare` side included, parle removes and recreates the
  reviewer's scratch folder and copies the named files into it: a file below the current directory goes to
  `files/<relative path>`, any other to `external/<absolute path>`.
  The repository's `AGENTS.md` or `CLAUDE.md` is data to review, not the reviewer's own instructions.
- Each CLI's own read limit keeps the reviewer to its scratch folder. A Claude reviewer runs with `--restricted`. A
  Codex reviewer runs with a filesystem permission profile that grants read on the scratch folder, denies `/tmp`,
  `/var/tmp`, `$TMPDIR`, the current directory, parle's state folder, the home folder, and `CODEX_HOME`, and grants
  no write.
- Two exceptions stay readable to a Codex reviewer: system files that Codex's `:minimal` grant covers outside those
  denied folders, such as `/etc/hosts`, and the folders holding the codex binary and its symbolic-link target.
  parle refuses a Codex reviewer when either folder is `/`, is or holds the home folder, the current directory, or a
  temp folder, or overlaps parle's state folder or `CODEX_HOME`; install codex in a folder of its own.
- Reviewers ignore the user's Claude settings and Codex config, so user hooks, plugins, MCP servers, and sandbox
  settings do not reach them; admin-managed Claude settings still apply, and Codex sign-in still comes from
  `CODEX_HOME`.
- parle pins each reviewer CLI: a new session records the CLI's path on `PATH` and the first line of its
  `--version` output, and a resumed ask refuses when either changed, or when the probe fails, prints nothing, or
  runs past 10 seconds; run `parle end` and ask again. An interrupt stops the probe at once.
  `end`, `sweep`, `compare`, and a fallback archive a Codex session only through the recorded binary while it
  reports the recorded version; otherwise parle removes its own state and prints the session ID to archive by hand.
- These limits stop a reviewer model that reads too much, including through prompt injection in a reviewed file.
  They do not protect against a compromised CLI binary.
- The read limits were checked live only on Claude Code 2.1.339 and Codex CLI 0.173.0, on macOS. Each limit is the
  CLI's own, so check it again before relying on another CLI version or operating system; `arch.md` describes the
  check.
- A Claude reviewer runs with `--permission-mode plan`, only the Read, Grep, and Glob tools, and no MCP server.
- A reviewer runs at parle's own effort level, `high` by default, so a review does not inherit the effort set for
  interactive work; set `PARLE_EFFORT` to `low`, `medium`, `high`, `xhigh`, or `max` to change it. It sets a Claude
  reviewer's `--effort` and a Codex reviewer's `model_reasoning_effort`.
  In one measured review, `xhigh` took 2.5 times as long and cost 2.4 times as much as `high`.
- A Codex reviewer is told, through Codex's `developer_instructions`, to pass `shell "/bin/sh"` and `login false` to
  `exec_command`, since Codex otherwise starts the user's login shell, and a login shell outside the system folders,
  such as a Homebrew shell, cannot start under the profile. This replaces any `developer_instructions` that a system
  Codex config sets; admin guidance that must coexist belongs in `additional_developer_instructions`.
- An interrupt or termination signal stops an ask, removes the copies, and keeps the reviewer session for the next
  ask to resume; a stopped ask never falls back.
- Each call has a ten-minute limit; set `PARLE_LIMIT_MS` in whole milliseconds to change it.
  The default is 600000.
- `ask` and `compare` stop when the old `PARLE_LIMIT` or `PARLE_WINDOW` is set, and name the new setting.
  Those held seconds, and parle never reads them as milliseconds.
  An empty setting, old or new, counts as unset.
  `end`, `answer`, and `sweep` read no time setting.
- State lives under `$PARLE_STATE`, else `$XDG_STATE_HOME/parle`, else `~/.local/state/parle`, readable only by its
  owner.
- `memory.json` there holds each memory file that `ask -d` found: its folder, path, size, and modified time.
- Each ask appends one line to `exchanges.jsonl` there: reviewer kind, tokens, time, whether parle chose the
  reviewer or fell back, the request's `request_sha256` (the caller's bytes, without the header), and a `compare`
  run's `comparison_id`.
- `requested_model` is the model parle requested, the caller's `-m` or parle's default, empty only for a session
  that started without one; `model` is the model the CLI reports, empty when it reports none, as Codex does.
- `effort` is the reviewer's effort level, and `error` is the error the reviewer reported, such as a usage
  limit, shortened to 300 bytes.
- Each line also shows where the ask's time went. parle leaves a field out only when its value is unknown.
  - `duration_ms` is the time of the reviewer call.
  - `setup_ms` is parle's own time before that call. Only the command's first reviewer call has it; a
    fallback's second reviewer and a `compare` run's second side leave it out.
  - A Claude reviewer adds `time_to_request_ms`, `api_ms` (the time spent in model calls), and `turns`, as
    Claude reports them.
  - A Codex reviewer adds `first_event_ms`, the time until parle saw its first event, which can read about
    10 ms late, and `commands`, the number of commands it completed.
  - `resumed` says whether parle asked the CLI to resume a session, and `cli_version` is the version line
    the CLI printed.

## Governance

See [the project agreement](AGENTS.md) for the rules on planning, reviewing and releasing changes.
