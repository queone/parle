# parle History

One section per release, newest first: what the release added, changed, removed, or deferred in the product, its design, and its code, and why. Governance, toolchain, and release mechanics stay in `CHANGELOG.md` and git. Settled design is in `arch.md`. Search it to learn why a release changed the product.

## v0.40.0

Changed:
- `parle guide` opens with `Running parle`, so a caller that reads only the first lines meets the file
  workflow: `parle folder`, the request file, `parle ask REQUEST ANSWER`, and `parle end`.
- The section keeps its words, and the other four sections keep their words and order.

Decisions:
- This part shipped with no matched-case trial: the heading order is fixed and tested, and a few caller pairs
  cannot measure a change this small. The trial stays with the request pattern and the stderr check.

Risks:
- No run shows that callers now pick the file form more often.
- After release, check that `git log -1 --format=%B` matches the release message, and that
  `git cat-file -t v0.40.0` prints `commit` for the plain tag at `HEAD`.

## v0.39.0

Added:
- The plan review questions gain a third line: "Is the plan's cost in proportion to the fault it fixes or the
  gain it can show? Count new files, mechanisms, runs and review rounds. Name what a smaller plan would lose,
  and whether its result could be told from noise." Every earlier question stays.
- `benchmarks/plan-size/` keeps the evidence: an over-built plan that the Director dropped, and three plan
  reviews. Each review used a fresh exchange, codex at `gpt-6.2-astra` and `high`, and one fixed request that
  names neither size nor cost.

Decisions:
- Two plans grew past what they could fix or show, and plan review questioned neither one's size.
- Run 1 reviewed the over-built plan with v0.38.1 and did not question its size; it asked to cut repeated
  labels and a copied protocol, a cut of words (`answer-1.md:20-21`).
- Run 2 reviewed the same plan with the new question, and called it too large for its gain (`answer-2.md:1`,
  lines 22-38).
- Run 3 reviewed the plan of this change with the new question, and called its own three-review check too
  costly for its evidence (`answer-3.md:2`, lines 30-32). That failed the rule set before the runs.
- The Director shipped the question anyway: three single reviews cannot tell an effect from chance, so the
  fault lay in the rule, not in the question. No run showed a loss.
- Runs 2 and 3 used one build whose non-test source differed from v0.38.1 in the new line alone.

Risks:
- No run measured the question's effect apart from chance. `plan.md` holds an idea to watch it in use, and to
  remove it if it flags a plan that the Director judges right for its fault or gain.
- After release, check that `git log -1 --format=%B` matches the release message, and that
  `git cat-file -t v0.39.0` prints `commit` for the plain tag at `HEAD`.

## v0.38.1

Changed:
- An error names the failed reviewer's log only while that log exists. A fallback and `compare` remove the
  failed session, and its log with it, so their messages now say "its log was removed with the failed session"
  and name no path. Before, they named a path that was gone.
- After a fallback, the note on the first reviewer's failure named the log path, which the second reviewer then
  wrote to. The note now says that the first reviewer's log was removed.
- An error after a failed retirement names the log only when the retirement left it.
- A failed plain `ask` still names its log, and the file is there.

Decisions:
- parle keeps no new file and changes no stored state for this. Each message reads the log's state once the
  failed session's retirement has ended.
- A plan that kept each failed call's log as a stored file was dropped: its cost was far above that of one
  error line.

Risks:
- After a fallback or a failed `compare` side, the failed reviewer's stderr is gone. The exchange record keeps
  the cause that the reviewer reported, if any.
- After release, check that `git log -1 --format=%B` matches the release message, and that
  `git cat-file -t v0.38.1` prints `commit` for the plain tag at `HEAD`.

## v0.38.0

Changed:
- When a new Codex review exits successfully without a session ID, `parle` now says it discarded
  any answer from that call. The old message said the answer stood. The call still fails and
  the usual fallback rules still apply.
- `parle answer` now rejects an empty saved answer or one containing only white space. It exits 1
  and writes nothing to stdout. Before, it printed the saved bytes and exited 0.
- New and saved answers use the same blank check. `parle answer` prints every other answer byte
  for byte and leaves the saved file in place.

Risks:
- `parle answer` holds one saved answer in memory so it can print the same bytes it checked.
- A nonblank answer left by an interrupted ask can still be incomplete.

## v0.37.1

Added:
- Six fresh reviews of the frozen release case compared the current question with a proposal to
  trace failures, challenge suspected defects and identify which regressions each assertion catches.
  The [assessment](benchmarks/govna-release-safety/runs/2026-12-17/wording/assessment.md) records
  the evidence, time and token counts for each review.
- The fourth change in the agent utility trial records how a matched comparison exposed a loss
  of known defect coverage.

Deferred:
- The proposed wording remains in `plan.md` with the trial result.
- The failed-call log fix remains open. The proposed fix names a log only when it survives.

Decisions:
- Keep the current question. The proposal caught the cleanup failure in two of three reviews,
  up from one. The rule required a gain of two.
- Two reviews with the current question found a gap in a path check. None with the proposal did.
- Drop the plan to keep an extra log for failed calls. The error message can change without a
  new stored file.

Risks:
- The trial used one frozen case and one model setting. The scorer knew which question each review used.

## v0.37.0

Added:
- `parle COMMAND --help`, `-h` or `-?`, and `parle help COMMAND`, print the help of that one command on stdout
  and exit 0. Before, `parle ask --help` was a usage error, and `parle help ask` printed the full help.
- A command's help holds the header of the full help, the command's row, each option row that its synopsis
  names, the help option's row, and each example of that command. parle builds it from the rows of the full
  help, so no text exists twice.
- Each command's help ends with one fixed line: "Run parle guide before the first ask, and parle --help for
  the notes and settings."
- `arch.md` Behavior has a Help part.

Changed:
- Each usage error that shows a synopsis takes it from the command's row of the full help. Before, each
  command held a second copy, and `sweep` a third.
- The `ask` synopsis names `--full`, as `[-d [--full] [-b REV]]`, in help and in usage errors.
- `parle help nosuch` is a usage error with exit 2. Before, it printed the full help and exited 0.
- `parle version --help` prints the help of `version`. Before, it printed the version.
- The `help` row of the full help names COMMAND.
- `README.md` Quick Start says that its three example asks are alternatives, and More names
  `parle COMMAND --help`.

Decisions:
- A help option counts only as the first argument after the command, and takes no argument after it. An
  argument after it, or a second argument after `parle help`, is a usage error with exit 2.
- Help comes before every `PARLE_*` setting and all state, so it works whatever they hold.
- A command's help leaves out the notes and the settings. The fixed last line names the guide, since a caller
  who reads only `parle ask --help` must still learn to run it before the first ask.
- `help` has no page of its own: `parle help help` and `parle help --help` print the full help.
- `guide`, `folder` and `version` have a help page too.
- `parle --help`, `-h` and `-?` as the first argument print the full help and ignore what follows, as before.
- The guide keeps its text, and so do the words of each usage error before its synopsis.

Risks:
- A help option after another argument, as in `parle ask -d --help`, stays an error that starts nothing.
- The `ask` synopsis is 110 columns wide in the full help, and 116 in its own help. Each other help line
  stays within 101.
- The Claude Code rule `Bash(parle help)` in `README.md` does not cover `parle help ask`, so that call asks
  for approval. `Bash(parle ask *)` covers `parle ask --help`.
- The `parle help` row of the `README.md` Commands table does not name COMMAND.
- No test proves that help reads no state, only that it changes none and works with a setting that `ask`
  refuses. No test watches `/tmp`, where `parle folder` makes its folder.
- After release, check that `git log -1 --format=%B` matches the release message, and that
  `git cat-file -t v0.37.0` prints `commit` for the plain tag at `HEAD`.

## v0.36.0

Changed:
- A reviewer call that ends without an error and leaves no answer, or one with no byte other than white
  space, is a failed call. Before, parle delivered it with the `answered by` line and exit 0.
- Each rule of a failed call applies. `parle ask` exits 1 and prints no `answered by` line, no byte reaches
  stdout, and no ANSWER file appears. On a first ask that names no reviewer, the fallback runs.
- After a blank answer to `ask -d`, the same command sends the same diff and questions again. Before, parle
  kept the diff as reviewed and used up its questions, so the same command sent neither.
- `parle compare` writes no file for a blank side and still writes the other side.
- The error ends with the command that recovers: "run the same parle ask command again", or "run the same
  parle compare command again with a new OUTDIR".
- The exchange record holds exit code -1 for a blank answer. Before, it held 0.
- parle removes the answer path before each reviewer call, so a file that an earlier call left is no answer.
- `parle ask` delivers the bytes that it judged. Before, it read the saved answer a second time.
- `arch.md` Behavior states the rule.
- The trial section in `gavel/development-guidelines.md` tags each recorded mistake as found by the first
  audit or later, names three more kinds of mistake to record, and records this change.

Deferred:
- `plan.md` holds four new ideas: help for each command, a Codex answer without a session ID, changes to
  caller text, and the log that a failed call names. The reviewer-question idea gains its wording and evidence.

Decisions:
- A blank answer gets no rule of its own. It is a failed call, and nothing more.
- Blank means no byte other than white space. parle delivers every other answer byte for byte.
- `compare` judges each side before it publishes that side, and may publish one side before the other runs.
- The record holds no `error` text of parle's own for a blank answer. A cause that the reviewer itself
  reported stays in that field.
- The error keeps the log path, as each failed reviewer call does.
- When the exchange limit ends the ask during a fallback, the limit's own message wins, with no retry ending.
- No stored format changes. The guide and help keep their text; the error names its own recovery.

Risks:
- `parle answer` still delivers a blank file that an earlier release, or a killed ask, left.
- parle does not defend against a process that changes the saved answer after the judgment. `compare`, and
  `parle answer` after a failed publish, read that file and trust it.
- A reviewer that read the diff and then gave a blank answer keeps what it read in its session. A later revert
  to the kept copies shows as no edit.
- When the exchange has no ask or no time left, the same command stops at the exchange limit.
- The error of a failed reviewer call names a log that `compare` and a fallback remove.
- An answer that holds text and no review, such as a refusal, still passes.
- The Codex message "named no session; its answer stands" is unchanged.
- After release, check that `git log -1 --format=%B` matches the release message, and that
  `git cat-file -t v0.36.0` prints `commit` for the plain tag at `HEAD`.

## v0.35.0

Changed:
- `parle ask -d --full` without `-b` compares with the base in the exchange's kept record. Before, it always
  compared with the last commit, so after `ask -d -b REV` it sent a different diff, or none on a clean tree.
- `--full` compares with the last commit only when the exchange has no record, the record cannot be read, the
  record belongs to another working tree, or its base names no commit now.
- The header and stderr name the kept base as "the base of this session's earlier ask -d".
- Each error of an `ask -d` that cannot use its kept copies ends with one hint that names both full-diff
  commands: `parle ask -d --full` with the kept base, and `parle ask -d -b REV` with the commit `REV`. Before,
  the hint named `--full` alone, and no base.
- `parle guide` states the base rule. It no longer says that a plain `ask` follows up on the same evidence:
  a plain `ask` attaches no diff, and the reviewer gets only the files that this ask names.
- `gavel/development-guidelines.md` holds a trial section of rules for a utility that agents run, with a record
  of the mistakes that each rule prevented.

Deferred:
- A reviewer question that asks to disprove each suspected defect waits for matched benchmark runs. `plan.md`
  holds the idea.

Decisions:
- This reopens the v0.33.0 line that `--full` "sends the whole diff again", which then meant against the last
  commit.
- A record that parle has marked as out of date still gives its base to `--full`. The mark is about the copies,
  and `--full` reads none. parle replaces a record whole, so a readable one holds a base that a delivered
  `ask -d` of the exchange used.
- A record of another working tree gives the last commit, also when git can read its base there.
- `--full` reads the record's version, working tree, and base only, and never waits on a record that is no
  regular file. A git failure other than a missing commit stops the ask, so no passing fault changes the base.
- The format of the kept record does not change.
- Help, `README.md`, and `arch.md` keep their text. The guide alone states the rule.

Risks:
- A caller who moves `HEAD` to other history inside an exchange, by a branch switch, reset, rebase, or pull,
  gets a `--full` diff against the old base, which can show reversed changes. `-b HEAD` starts from the new one.
- When the kept base is behind the last commit and a file goes back to the base's content, `--full` shows no
  change for that file. `-b HEAD` shows the revert.
- parle does not defend against a writer in the caller's state folder, or against a working tree replaced at
  its path during an exchange. A plain `ask -d` trusts both the same way.
- A record with no `base` field, or a null one, reads as the empty tree, as a plain `ask -d` reads it today.
- The guide and the hint say "the last commit" where a repository with no commit gives the empty tree.
- After release, check that `git log -1 --format=%B` matches the release message, and that
  `git cat-file -t v0.35.0` prints `commit` for the plain tag at `HEAD`.

## v0.34.1

Changed:
- The shared files move to gavel v0.52.0. `parle` commands, defaults and tests are unchanged.
- `AGENTS.md` narrows two rules. A reviewer's finding enters an AC only when it changes the scope, a
  decision, what a test proves, or a risk the Director must accept. An AC's Status holds only what a new
  session needs to continue.
- `gavel/ac-template.md` says to state each rule once, and not to list the cases it covers.
- `build.sh` pins gavel v0.51.0. The pin moves only in a gavel release that changes the build.

Risks:
- The first build on a machine needs the network, to install the pinned gavel.
- After release, check that `git log -1 --format=%B` matches the release message, and that
  `git cat-file -t v0.34.1` prints `commit` for the plain tag at `HEAD`.

## v0.34.0

Added:
- The diff of `ask -d` pairs a renamed file: it shows `rename from` and `rename to` with only the changed
  lines. Before, a renamed file showed as one removed file and one new file. In one review, about 1,000 old
  lines looked new, and a High on that unchanged code kept the loop going to the three-round cap.
- Each request with an attached diff asks the reviewer to mark as pre-existing each finding that the change
  did not introduce or expose. The change is all of the work under review, not only a later diff's edits.
- `parle guide` tells the caller when to stop a review loop. A later round on a change needs a High that the
  change introduced, exposed, or left unfixed. A pre-existing finding goes to the report as a follow-up.
  A round that would repeat a finding without new evidence does not run; the caller reports the risk and
  its trigger. Within the round limit, a plain `ask` settles one question, and `ask -d` checks one fix.

Changed:
- parle adds its plan questions once in an exchange, and its test and behavior questions once, until an ask
  that carried them is delivered. Before, every `ask -p` and every attached diff carried them, which drew
  new findings on work that the reviewer had passed. This replaces the v0.33.0 rule that the questions stay
  on each attached diff.

Decisions:
- git pairs the files in parle's masked copies only, with its default similarity. The step that reads the
  repository still asks for no renames, so no filter, hook, or diff program of the repository runs.
- When git writes anything to stderr while it pairs, such as above its file limit, the diff goes out with
  no pair.
- parle does not read findings or labels to spot a repeated finding; labels are too unreliable. The caller
  decides, by the guide.
- An ask whose reviewer gave no answer does not use up the questions.
- When parle could not deliver an answer, or could not note the questions in the exchange record, the next
  ask of that kind carries them once more, also after `parle answer` delivered the answer.

Risks:
- The tests check the text of the request. They do not show that a reviewer applies the pre-existing mark.
- No reviewer saw the four fixes from the code review, and no test covers a note that parle could not write.
- After release, check that `git log -1 --format=%B` matches the release message, and that
  `git cat-file -t v0.34.0` prints `commit` for the plain tag at `HEAD`.

## v0.33.0

Added:
- A later `parle ask -d` of an exchange sends only the edits since the exchange's last delivered `ask -d`.
  Before, each review round sent the whole diff again, so the reviewer read passed work twice.
- `ask -d --full` sends the whole diff again in a later round. `-b REV` does the same.
- After a delivered `ask -d`, parle keeps a masked copy of each reviewed file in the caller's state folder,
  with the base commit. A later `ask -d` compares each kept path with its copy, and every other path with
  that base. It checks every kept path, so a revert shows.

Changed:
- The report line gives the time that the final ask took. The time since the first ask goes in a sentence
  of its own, since it holds the caller's work between asks. An audit of one long session showed that
  readers took the old total for the reviewer's time.

Decisions:
- parle keeps its own masked copies, not a git tree. `git add` can pass raw bytes to a clean filter, and can
  save an edit that the reviewer never saw. Nothing goes into `.git`.
- Kept copies that parle cannot use stop the ask, and the error names `--full`. parle sends no silent full diff.
- The kept copies end with the exchange, so the first `ask -d` of each exchange is full.
- A `reviewed.stale` file marks the kept copies as out of date, from before a reviewer starts until the new
  copies are in place. While it is there, the next `ask -d` stops and names `--full`.
- An answer that parle could not deliver keeps that mark, since `parle answer` can still deliver it.
- A first `ask -d` whose save did not finish leaves no mark. The next `ask -d` sends the full diff.
- The record holds the size and SHA-256 of each kept copy, and a later `ask -d` checks each copy first.
  Kept copies count toward the source read limit, and stay out of every diff by their names.
- This reopens the v0.7.0 decision that the report uses the running total since the first ask.

Risks:
- A change that lies only inside masked values of a kept file does not show in a later diff.
- The record holds each kept path unmasked, in the state folder only.
- No reviewer saw the last three fixes: the name rule in any letter case, the name rule for a tree inside
  the kept copies, and a save that writes the checked bytes.
- After release, check that `git log -1 --format=%B` matches the release message, and that
  `git cat-file -t v0.33.0` prints `commit` for the plain tag at `HEAD`.

## v0.32.1

Changed:
- The shared build moves to gavel v0.50.0. `parle` commands, defaults and tests are unchanged.
- `build.sh` is now a short launcher. It runs the pinned gavel binary from a cache that only the user can
  write, and installs that binary on first use.
- `AGENTS.md` has one new review rule. When a kind of finding recurs in a later round, the agent shows why
  the next fix covers every case in scope, or asks the Director first.

Risks:
- The first build on a machine needs the network, to install the pinned gavel.
- After release, check that `git log -1 --format=%B` matches the release message, and that
  `git cat-file -t v0.32.1` prints `commit` for the plain tag at `HEAD`.

## v0.32.0

Changed:
- The note after each answer now says `reported <H> High, <M> Medium, <L> Low in TIME`, not
  `1 High, 2 Medium, 0 Low`. Callers read the old numbers as real counts.
- The `parle guide` example keeps real numbers, since it is marked as an example.

Risks:
- After release, check that `git log -1 --format=%B` matches the release message, and that
  `git cat-file -t v0.32.0` prints `commit` for the plain tag at `HEAD`.

## v0.31.4

Changed:
- The shared build moves to gavel v0.36.0. `parle` commands, defaults and tests are unchanged.
- The build now prints a drift notice on stderr when the `gavel` on `PATH` is a newer clean release.
  The notice never fails a build, and the build still runs only the pinned gavel from its cache.

Decisions:
- Run `gavel update` only with a clean gavel release. This update used one installed into a private
  temporary folder, since another session rebuilds the `gavel` on `PATH`.

Risks:
- After release, check that `git log -1 --format=%B` matches the release message, and that
  `git cat-file -t v0.31.4` prints `commit` for the plain tag at `HEAD`.

## v0.31.3

Added:
- `Config.Env` in `internal/consult`: the environment that parle reads and gives its child processes.
  `parle` leaves it nil, so it reads the process environment with the same calls as before.
- With a set `Env`, the `PATH` lookup searches only absolute entries and checks execute access as
  `exec.LookPath` does. git gets a private copy with `GIT_*` removed.
- A consult `TestMain` points `HOME`, `XDG_CONFIG_HOME`, `CODEX_HOME` and `CLAUDE_CONFIG_DIR` at an
  empty throwaway folder, and fails the run if anything lands there.

Changed:
- The consult test fixtures set variables in `Config.Env`, not the process. 264 tests run in parallel,
  and the consult tests take about 20s instead of 80s.
- 43 tests stay serial. In consult, each mark names `OwnerPID`, `StartTime`, `CLAUDE_PID`, the working
  folder, package state, a shared lock, or a timing bound.
- The stalled-read build test uses a 1s limit, not 0.2s, since parallel load passed the shorter one.

Decisions:
- A test whose child processes see only its own `Env` and folders can run in parallel.
- A test that times work against a short bound stays serial.

Risks:
- `TestEndKeepsFolderMarkedWhenArchiveFails` failed in parallel runs, likely because a child process that
  another test starts holds a copy of the folder lock for a moment. The cause is not confirmed. The test
  stays serial.
- After release, check that `git log -1 --format=%B` matches the release message, and that
  `git cat-file -t v0.31.3` prints `commit` for the plain tag at `HEAD`.

## v0.31.2

Changed:
- The shared build moves to gavel v0.34.0. It pins Go from `go.mod` and checks that each top-level
  test calls `t.Parallel()` or has a `//gavel:serial` mark with a reason. `parle` commands and
  defaults are unchanged.
- 39 tests run in parallel: help and doc text, parsers, credential masking and help rendering.
- 265 tests stay serial. Each mark names what the test changes: environment variables, the working
  folder, or signals to child processes.

Deferred:
- Pass settings to the code under test, so the tests serial for `t.Setenv` can run in parallel.
  It changes product code, so `plan.md` holds it as an idea for its own plan.

Decisions:
- A test that only reads a repository file that no test writes can run in parallel. Shared fixed
  paths, such as the real home folder, need a serial mark.

Risks:
- `./build.sh --help` now needs the pinned gavel in its cache, or Go and the network to install it.
- After release, check that `git log -1 --format=%B` matches the release message, and that
  `git cat-file -t v0.31.2` prints `commit` for the plain tag at `HEAD`.

## v0.31.1

Changed:
- The shared build and governance files move to gavel v0.33.1. `parle` commands and defaults are
  unchanged.

Risks:
- After release, check that `git log -1 --format=%B` matches the release message, and that
  `git cat-file -t v0.31.1` prints `commit` for the plain tag at `HEAD`.

## v0.31.0

Added:
- `README.md` has a Limits And Risks section: masked and unmasked formats, what a diff can expose,
  the Codex read exceptions, the compromised-binary gap, the checked CLI versions, a killed ask's
  incomplete answer, and the cleanup risks.
- `arch.md` has a `## Behavior` section at its end, with eleven short subsections that hold each
  edge case the README used to give.
- A doc test checks the README headings, and checks its Commands, Ask Options and Settings rows
  against `parle --help` and the default models.

Changed:
- `README.md` leads with the basics: Quick Start, a Commands table, an Ask Options table, one
  Settings table with defaults, and a short Safety list. The Codex Rules and Claude Code Rules
  are unchanged.
- Each README fact now lives in one place: the README, `parle --help`, `parle guide`, or
  `arch.md`. `arch.md` drops its copies of the facts that moved to Limits And Risks, and states
  the 60-second diff build limit once.
- The `parle guide` example reports name `gpt-6.2-astra`.

Removed:
- The README's Review Benchmark section and its rerun steps. The link to the past results moves to
  `arch.md` Records.

Decisions:
- No separate reference document. User limits and risks stay in the README; every other detail
  goes to `arch.md`.
- The README runs about 200 lines with no hard cap, since its intro, install and rules take 100.

Risks:
- The old README anchors `#usage` and `#reviewer-controls` are gone. No link in this repository
  used them.
- After release, read `README.md` and `arch.md` on GitHub: check that the tables render and that
  the Safety link to `arch.md#behavior` opens the Behavior section.

## v0.30.0

Added:
- Each reviewer type has a default model: `claude-opus-5-5` for Claude and `gpt-6.2-astra` for
  Codex. A new session without `-m` requests it, and a fallback reviewer requests its own. The
  caller's type plays no part. `-m` still overrides it, and a resume keeps the stored model.

Changed:
- Codex reports now name the requested model instead of `unknown model`.
- `requested_model` in `exchanges.jsonl` records the default model when the caller names none.
- `plan.md` drops the two model ideas that this release ships.

Decisions:
- Use built-in defaults, not a config file. Keep `high` as the default effort.
- Do not read Codex session files to confirm the model. A Codex model stays labeled requested.

Risks:
- A session started before this release has no stored model. It keeps the CLI's own model until
  `parle end`, and its report says `unknown model`.
- After release, run one Codex review without `-m` and check that it answers with
  `model requested "gpt-6.2-astra"`. If the account cannot run that model, the first ask fails
  and falls back to Claude.

## v0.29.5

Changed:
- The file-lock helpers are plain functions. Their behavior is unchanged, including the refusal
  of a lock that another caller holds.
- The former fuzz seeds are fixed masking tests with exact output and counts, recorded while the
  reference masker still existed. New tests also cover 64 KiB inputs, the owner lookup through
  the real `ps`, and the files and exchange record keys that two asks and `end` leave.
- `benchmarks/local-exchange.md` keeps every measurement. Its commands need a checkout of the
  `v0.29.4` tag.

Removed:
- The performance idea and its two remaining items leave `plan.md`.
- The step timing hooks, the local profiling tests and benchmarks, the reference masker and the
  fuzz comparison. They served only the performance work.

Decisions:
- Keep each check that tests behavior. Drop checks that only measure speed or call counts.
- Keep the masking correctness tests and the 5 s limit on 1 MiB. They guard security and hangs.

## v0.29.4

Added:
- `benchmarks/reviewer-cli-audit.md` ranks ways to get an equally useful review sooner. It uses
  the timings of completed working reviews, the installed CLI help and provider documents.
  It made no model call.
- The audit holds a desk check of the faster service tiers for `claude-opus-5-5` and
  `gpt-6.3-astra` at high effort: price, request and confirm steps, account access, and a rough
  ceiling on seconds saved. Claude fast mode costs 2x list price and has a rough ceiling of
  88.9 s per first ask. Codex Fast costs 2x allowance or credits and has a loose ceiling of 39.1 s.
- `plan.md` adds two ideas: report the model each reviewer actually used, and pin an explicit
  model for each reviewer with high effort by default. Both apply to every reviewer and caller.

Removed:
- `plan.md` drops two finished performance items: the reviewer CLI audit, and request delivery
  and reviewer process handling.

Decisions:
- Do not pursue Claude fast mode. It bills usage credits outside the subscription, and the
  Director will not pay for usage credits.
- Do not pursue Codex Fast. No known response field confirms the tier, and the value that
  selects it is unknown.
- Do not pursue inline delivery of a small attachment. It removes at most one read: about 3.0
  to 3.7 s per Codex command and 16.6 s per average Claude turn. One pair per provider cannot
  tell a gain this small from run-to-run variation.
- Keep the current reviewer invocations and production defaults.

Risks:
- Provider pages show no date. Prices, plans and tier behavior can change after 2026-12-15.

## v0.29.3

Changed:
- Go masking skips searches where a credential cannot start. On 64 KiB of source-like text,
  the median saving was 4.514 ms (87.34%). When the AWS search had to scan the full input,
  it was 2.265 ms (44.99%). Tests compare masked bytes and per-kind counts to the released
  masker. The optimized Go measurements in `benchmarks/local-exchange.md` are the Rust baseline.
- `plan.md` now lists the remaining performance work. The next item is the reviewer CLI audit.

Decisions:
- Keep the existing buffer growth policy. Reserving the full input size saved about 0.013 ms
  on mixed input but increased allocation from 448 to 65,920 bytes for one long token.

Risks:
- Timings cover synthetic inputs on one Mac. The gain varies with the content.

## v0.29.2

Changed:
- Diff setup now gets the working-tree status and root in one Git call. Eight alternating
  pairs on macOS showed a median saving of 4.695 ms (50.34%) per eligible root lookup.
- Caller discovery now reads the parent PID and command name with one `ps` call per ancestor.
  The two-level walk used two calls instead of three and saved a median 1.840 ms (33.54%).
  The walk also passed on Linux with procps-ng 4.0.4.

Risks:
- Both timings cover local discovery on one Mac. The process saving depends on the depth of
  the walk. A direct matching parent still needs one call, and the PID shortcut needs none.

## v0.29.1

Added:
- Offline tests and profiles measure command startup, process discovery, reviewer version checks,
  masking, attachment staging, Git diff generation and session storage. Reproduction commands
  and results are in `benchmarks/local-exchange.md`.

Decisions:
- Keep file-based state and masked snapshots. Keeping one 64 KiB snapshot in memory saved
  0.54 ms for one staging pass. Revisit this choice if reviews often stage many small files.
- The performance plan prioritizes combining Git root queries and process field queries.
  On the measured Mac, these saved 4.89 ms per eligible diff and 2.30 ms per two-level process
  lookup. Go masking comes next. The reviewer CLI audit will look for faster identity checks.

Risks:
- Query comparisons used a fixed order on one host. Cache and order can affect the timings.
- The snapshot tests preloaded the inputs. Their peak memory figures cannot establish the
  added memory that concurrent production callers would use.

## v0.29.0

Added:
- The reviewer study preserves its pilot, 12 fresh reviews, 12 checks and four scores. The offline
  scorer checks review times and costs against saved evidence. The launcher distinguishes credit
  failures from warnings and uses the verified executable for both review and archive.

Changed:
- The answer line identifies the reviewer, reported or requested model, and requested effort.
  The guide uses "reported" in final summaries and "no findings" for a completed review with none.
- The performance plan pairs a small local baseline with Go profiling and storage evaluation,
  then pairs the reviewer CLI audit with delivery improvements. Profiles guide the Rust decision.

Deferred:
- Further model benchmarks and parallel trials. The Director canceled the serial merges.

Decisions:
- Astra 6.3 low leads for routine reviews. It retained three recurring known defects and saved a
  median 27.202 seconds per checked pair. Production defaults stay unchanged.

Risks:
- Three pairs on one case limit generalization. Astra low missed one Low that medium found once.
  Host load rose during the final medium check. Fable medium repeated only one known defect.

## v0.28.2

Changed:
- `plan.md` now treats reviewer speed and parle's local performance as separate goals. The plan
  calls for a reviewer CLI audit, local benchmarks, storage and language comparisons, and checks
  for performance regressions. The commands and defaults are unchanged.

## v0.28.1

Added:
- A Go benchmark measures local work during the first ask, a resumed ask and `parle end` with
  fake reviewers. The timing hooks stay off in normal use.
- `benchmarks/local-exchange.md` records 21 exchanges per reviewer and file case. Median work after
  the reviewer returned took less than 1 ms. Scanning a 64 KiB file for secrets took about 5 ms.
- Median cleanup took about 1.2 ms with the Claude script and 8.5 to 8.7 ms with the Codex script.

Deferred:
- Read the timing fields from real asks before choosing what to speed up.

Risks:
- Each sample used fresh scripts. The first version check took 75 to 80 ms. Script timings cannot
  predict how long an installed reviewer takes to report its version or archive a session.

## v0.28.0

Added:
- Each new `exchanges.jsonl` record can show the reviewer version and whether the call resumed a session.
- The first reviewer call records parle's setup time. Claude reports request time, model time and turns.
  For Codex, parle records the time to the first event and the number of completed commands.
- A missing measurement leaves its field out. A measured zero stays in the record.

Changed:
- `parle ask`, `parle end` and limit messages show minutes and seconds to three decimal places, as in
  `1m 56.258s`.
- `PARLE_LIMIT_MS` and `PARLE_WINDOW_MS` take positive whole milliseconds. The defaults remain ten minutes
  per call and thirty minutes per exchange.
- A nonempty `PARLE_LIMIT` or `PARLE_WINDOW` stops `ask` and `compare` with instructions to change the setting.
  This prevents an old value in seconds from silently shortening a limit.

Deferred:
- Measure the time spent after the answer, in `parle end` and in each local step.

Decisions:
- Store measured times in milliseconds, print them to the millisecond and read both time limits in
  milliseconds. Keep the age in `parle sweep HOURS` in hours.
- Reconsider the default effort and whether to pin a reviewer model. Keep the current defaults until
  measurements support a change.

Risks:
- Check the new fields in `exchanges.jsonl` after a real ask of each reviewer. Codex passed.
  The Claude spending limit stopped the call. Check `setup_ms`, `resumed`, `cli_version` and the timing
  and turn fields Claude reports after the next successful ask.
- Check the times on the answer line and the `parle end` total. Both passed in a live exchange with
  the new build before release.

## v0.27.1

Changed:
- Tests now check that generated text omits both Gavel and Govna.
- The memory report test checks that file names containing either name stay intact.

## v0.27.0

Added:
- README's Claude Code rules allow `Edit` and `Read` in `parle.*` folders under `/tmp` and `/private/tmp`.
  Without them, Claude Code asks before it writes a request or reads an answer.

Changed:
- A failed compare publication still gives the saved answer's path.
  It now says that `parle end` clears it and `parle sweep` clears old ones.
- `parle end` removes the caller's saved compare answers, with or without `-k`.
  This applies even when the caller has no reviewer session.
- `parle sweep` removes saved compare answers of every caller once they are older than HOURS and at least
  one hour old.
- Both keep a saved compare answer while its comparison side's folder exists.
  Both print `parle: removed` or `parle: kept` for each such answer.

Decisions:
- parle adds no command to read a saved compare answer; the caller reads the file at the path in the error.
- `end` and `sweep` clear saved compare answers; a read does not delete them, so cut-off output loses nothing.
- In a live check in Claude Code's default mode, the `Write` and `Read` tools prompted in a `parle.*` folder.
  This held under both `/tmp` and `/private/tmp`.
  The `parle` commands did not prompt.
- With the four file rules, no step prompted, so parle does not handle exchange files itself.

Risks:
- The file rules let the caller read and write any file in any `parle.*` folder under either path.
- The warning for a state folder that parle cannot list has no test.

## v0.26.0

Changed:
- `parle guide` uses shorter paragraphs so callers can scan the review instructions.
- `parle --help` puts each command description below its syntax to keep long lines on screen.
- Help aligns continuation lines for options and environment variables.
- Both screens keep the same section order. Command behavior stays the same.

## v0.25.0

Changed:
- `parle guide` now tells callers to run at most two review rounds on a plan and three on a change.
- Each later round requires a High finding.
- If the last round still finds a High, callers must stop, list all open findings and ask the user whether to continue.

Decisions:
- Callers count rounds and assess findings. The existing exchange limits stay the same.

## v0.24.2

Changed:
- The full Go build runs inside the macOS Codex sandbox without a command rule.
- It uses temporary folders for command installs and for build caches it cannot write to.

## v0.24.1

Changed:
- Process start-time tests now check both success and failure when the sandbox blocks the system's `ps` command.
- A separate test checks the real start time when the system permits the lookup.

Deferred:
- Sandbox support for the build's cache and install writes waits for Govna's shared build script.

## v0.24.0

Added:
- `parle folder` creates a private request folder under `/tmp` and prints its path.
- `parle answer` reads the caller's saved ask answer without spending another ask.
- `-c` and `--caller` select the inherited Claude or Codex session by name.

Changed:
- Agent examples use literal arguments that Codex and Claude Code command rules can match.
- A failed answer publication prints the recovery command for the caller that made the ask.
- The guide asks for counts by label and one line per finding after a plan review.

Risks:
- If an ask stops before it finishes, its saved answer can be incomplete.

## v0.23.0

Added:
- Every ask and both sides of a comparison request a High, Medium, or Low label for each finding.
- Plan reviews ask which choices the original request did not name.
- Change reviews ask which behaviors the original request did not name and whether each test can fail.

Changed:
- The guide and reminder ask for counts by label and one line per finding stating what was wrong and what changed.
- Callers count unlabeled findings separately and give a reason for each finding they leave open or reject.

Decisions:
- High covers lost data, an exposed secret, or a broken promise of a shared plan in a setup it covers.
- With both flags, plan questions come first.
- Only the header names the diff path.
- Change questions repeat with each attached diff.

## v0.22.0

Added:
- `parle sweep` removes the `parle-capture-<digits>` and `parle-diff-<digits>` folders that a killed `ask` or
  `compare` left directly below a temp folder.
- Sweep removes such a folder only when it and every entry below it are unused for HOURS, and for at least one hour.
- Sweep prints `parle: removed` for each folder it removes, and `parle: kept` with the reason for each old one it keeps.

Changed:
- A call locks each capture folder and each diff folder that it makes, until it removes the folder or its process ends.
- A call that cannot lock its folder stops before any review, with an error that names `TMPDIR`.
- A call makes and locks its folder under the lock of the state folder, so it can wait a short time for a sweep.

Decisions:
- Sweep keeps a locked folder as in use, so a stuck call that still runs keeps its folders.
- Only `sweep` removes these folders; `parle end` removes none.
- Sweep matches only digits after the prefix, the form that parle makes.
- Sweep keeps a symlink, a folder of another user, a folder that other users can enter, and a folder on another device.
- Sweep keeps a folder that holds a symlink, a special file, an entry on another device, a temp folder,
  or session state.
- Sweep holds the lock of the state folder only while it checks and locks one folder.
- Sweep reads a folder's age again under the folder's lock.
- A folder that its call could not remove stays locked until the process ends.
- Sweep removes a folder's name only while that name still points at the folder it opened.

Risks:
- Sweep removes what a caller or another program put below an old capture or diff folder, such as an answer folder.
- Sweep removes an old folder that a user or another program gave one of these names.
- A diff build that runs past its time limit can make its folder again, with no lock.
- A sweep with another state folder can see a new folder before its lock; only the age rule protects it then.
- A call of an older parle version holds no lock, so sweep can remove its folder after one hour.
- A mount below a folder that shares the folder's device is not found.
- A failed `compare -f` can leave a new, empty state folder.

## v0.21.0

Added:
- `ask -d -b REV` and `ask -d --base REV` compare the working tree directly with the chosen commit.
- The review header names the resolved commit.

Changed:
- Every diff has a 100 MiB source read limit, including unchanged files and repeat reads.
- An ask that exceeds the limit stops before review or charge.
- A file tracked at the base and now untracked and ignored appears only as a deletion.

## v0.20.0

Added:
- `ask -p PLAN`, or `ask --plan PLAN`, shares a masked copy of a plan with the reviewer.
- The request includes questions about scope, side effects, summary promises, tests, and text the plan could cut.
- The guide tells callers to report each finding, how they handled it, and which decisions remain open.

## v0.19.0

Added:
- `ask -d` lists new or changed agent memory files on stderr for the caller to name in its report.
- Claude callers see project memory. Codex callers see the stores shared by their Codex home.

Decisions:
- The report uses file names, sizes, and modification times without reading memory file contents.
- Every file in the state folder belongs to parle.
- A delivered answer saves the list in `memory.json` for the next caller.
- parle preserves a record it cannot read in its expected format.
- A state folder at a working tree's top folder gets no memory report.

Risks:
- If the state folder becomes a working tree's top folder, its old record can enter the diff.
- A file that replaces the record between its last check and the rename can be overwritten.
- An unusual Git folder or worktree link can lead parle to the wrong Claude store.
- Replacing a tracked subfolder with a symlink and restoring it can make unchanged files appear new.

## v0.18.0

Added:
- `ask -d`, or `--diff`, builds the diff of the working tree against the last commit and attaches it as
  `review/changes.diff`.
- The diff covers the whole working tree, with each new file that git does not ignore.
- In a repository with no commit, every file is new against the empty tree.
- The request header lists what parle built under `Built by parle, not chosen by the caller:`.
- The header and stderr name each entry that parle left out.
- The header then tells the reviewer that it does not see all of the work.
- stderr names the diff, and each new file in it, before the reviewer starts.
- The help, the guide, and `README.md` describe `ask -d`; the guide has a section on reviewing a change.

Changed:
- Each temp folder of parle's has an absolute path with its links resolved, the folder of `-f` copies too.

Deferred:
- A plan option for `ask`, with default questions and a report rule in the guide.
- A base option for `ask -d`, with a limit on the total bytes read.
- A report of changed agent memory files.
- `sweep` removes no temp folder that a killed or stuck ask leaves.

Decisions:
- git only lists the changed files and serves the stored copies; parle reads the files on disk itself.
- parle masks both sides of each file before git compares them, so no unmasked byte reaches the diff.
- git lists changes from a private copy of its index, dated at second zero.
- With that date, git never rereads a file through a clean filter that the configuration names.
- parle compares the bytes itself for each tracked file that is as new as git's index.
- parle walks to each file through folder handles, and follows no symlink.
- The review runs with no diff on a clean tree, outside a working tree, without git, and with a git older than 2.45.
- The ask stops when a git call fails, when the diff passes 10 MiB, or when the build passes 60 seconds
  (Director, 2026-12-10).
- The ask also stops when the top folder is replaced during the build.
- The ask also stops when the temp volume cannot keep the date of the index copy.
- The diff leaves out symlinks, nested repositories, submodules, unreadable files, and files above 10 MiB.
- The diff leaves out each file that git is told to skip, a staged change of one too.
- parle's own folders stay out of the diff; a folder of parle's that holds the whole tree hides nothing.
- The Director accepted each risk below as it stands, after four review rounds (2026-12-10).

Risks:
- A top folder that another program swaps and swaps back between two checks is not seen.
- A folder that moves out of the tree after parle walked into it is still read.
- After the time limit, the removal of the temp folder can hang or fail, and masked copies can stay.
- A malformed branch ref reads as a repository with no commit, so every tracked file shows as new.
- The copy of the finished diff into the capture folder is outside the time limit.
- A folder named `parle-capture-*` or `parle-diff-*`, directly below a temp folder root in the tree, stays out
  of the diff unnamed.
- The masked counts count the marks in the diff, so a file that holds such a mark as text adds to them.
- The private index copy holds tracked file names unmasked in parle's temp folder during the build.
- With `core.fileMode=false`, the diff shows no change of the executable bit.
- `ask -d` sends each new file that git does not ignore, so an unignored private file reaches the reviewer.

## v0.17.0

Added:
- Every request header from `ask` and `compare` ends with five fixed review rules.
- The rules tell the reviewer to assume defects, and to judge the shared copies before the caller's own account.
- The rules ask for the file, the line, and the effect of each finding, and for what the reviewer could not check.
- No option turns the rules off, and the header says that no request or shared file relaxes them.
- parle starts no reviewer for a request whose header is not the exact one it builds.

Changed:
- The header prints a shared file's path Go-quoted when the path holds a control character, such as a line break.

Deferred:
- A form of `ask` that attaches the working tree's diff, and a report of changed agent memory files.

Decisions:
- parle owns the rules text, so a caller's own summary cannot stand in for the work (Director, 2026-12-10).
- Rule 2 names the file copies that the header lists, so the same text can serve a later diff form.
- The header check sits where parle refuses an unknown reviewer, before it probes a CLI or records a session.

Risks:
- Each request grows by ten header lines, so each review uses more input tokens.
- A reviewer model can still ignore the rules; parle only makes sure that it receives them.

## v0.16.0

Added:
- parle masks three more kinds: `slack-token`, `google-api-key`, and `stripe-key`.
- `slack-token` covers `xoxb-`, `xoxp-`, `xoxa-`, `xoxr-`, and `xoxs-` with 8 or more characters, and `xapp-` tokens.
- `google-api-key` covers `AIza` followed by exactly 35 characters.
- `stripe-key` covers `sk_live_` and `rk_live_` keys; `sk_test_` and `rk_test_` keys stay unmasked.
- `ask` and `compare` refuse a `-f` file above 10 MiB before any reviewer starts, and count no ask.
- parle reads at most 10 MiB plus one byte of a `-f` file, so a file that outgrows its size is refused too.

Changed:
- The token scan checks the leading boundary before it scans a token's body, so its time grows with the input size.
- v0.15.0 took 24 seconds on a 128 KB word of repeated `sk-proj-` prefixes, and four times longer at double the size.
- parle finds `aws-secret` values before tokens, so a token that swallows the secret's name leaves the value masked.
- `sk-ant-aws_secret_access_key=<value>` now masks the value; v0.15.0 left it visible.

Removed:
- `plan.md` no longer lists a remote adapter, an OS sandbox for reviewer CLIs, or NFS-safe state locks.

Decisions:
- The three kinds, their prefixes, and unmasked Stripe test keys (Director, 2026-12-09).
- A fixed 10 MiB limit for each `-f` file, with no setting to change it (Director, 2026-12-09).
- An `aws-secret` value is masked even when a token match swallows its name (Director, 2026-12-09).
- A variable-length token has no end boundary, so a key followed by `_fixture` masks only the key part.
- A file-form `ask` still records its answer folder before it copies files, so `parle end` removes that folder.
- The remote adapter, the OS sandbox, and NFS-safe locks are retired, not deferred (Director, 2026-12-09).

Risks:
- The `private-key` scan can be slow on crafted text with many rejected BEGIN markers.
- The masker's timing test has a 5-second bound, so a heavily loaded machine could fail it without a defect.
- A masked copy can be larger than its 10 MiB source, since a placeholder can be longer than its token.
- A secret format outside the nine kinds still reaches the reviewer.

## v0.15.0

Added:
- `ask` and `compare` mask six secret formats with `[REDACTED:<kind>]` in each new request and each `-f` copy.
- The kinds are `aws-key`, `aws-secret`, `github-token`, `anthropic-key`, `openai-key`, and `private-key`.
- The request header and one stderr line list the masked counts for the request and for each file.
- A masked private-key block keeps its markers and line breaks, so line numbers and JSON strings hold.
- A private-key BEGIN marker with no END marker of the same label masks to the end of the text.
- `internal/consult/redact.go` holds the patterns and the masker, which never changes its input.

Changed:
- parle builds the masked request once per call and reuses it for each attempt, fallback, and `compare` side.
- parle reads each `-f` file whole to mask it, where it copied the file as a stream before.
- The answer guidance asks for the final answer's time in the report's first sentence, not for each call's time.
- stderr still gives each call's time after each answer.

Deferred:
- More secret formats, such as Slack, Google API, and Stripe tokens.
- A size limit for `-f` files, since the limit is not yet decided.

Decisions:
- The six kinds, the placeholder, and no flag to turn masking off (Director, 2026-12-09).
- The `aws-secret` name matches inside a longer identifier, such as `TF_VAR_aws_secret_access_key`
  (Director, 2026-12-09).
- Any quote before a BEGIN marker counts, so a doubtful case masks too much instead of leaking (Director, 2026-12-09).
- Every other prefix must follow a character that is not a letter, digit, `_`, or `-`, to spare ordinary words.
- `openai-key` matches only known `sk-` shapes, since a bare `sk-` rule masked ordinary slugs.
- The exchange record keeps the hash of the caller's original request bytes.
- Masking applies to binary files too, since a leaked key costs more than a broken copy.
- Callers report one total time, since each call's time added noise to reports (Director, 2026-12-09).

Risks:
- A secret format outside the six kinds still reaches the reviewer.
- File paths, reviewer answers, and files a Codex reviewer reads outside its scratch folder are not masked.
- A reviewer session that an exchange opened before the upgrade keeps the unmasked text it already saw.
- A token glued directly to an END marker is not masked, because `-` counts as an identifier character.
- A very large `-f` file is held in memory twice before any reviewer starts.

## v0.14.0

Added:
- `parle end` removes the `parle.*` folders that the exchange registered, including folders of failed asks.
- `end -k, --keep` keeps those folders and prints a `kept` line for each.
- `parle sweep` removes the registered folders of each caller it retires, whatever their age.
- `parle sweep` removes stale private `parle.*` folders directly below `$TMPDIR` and `/tmp`, at least one hour old.
- A file-form ask records its answer folder before it copies shared files, so a failed ask still records it.
- Three platform files read a folder's birth time: `stat` on macOS, `statx` on Linux, none elsewhere.
- A Codex reviewer is told to run `/bin/sh` without a login shell, since a Homebrew login shell cannot start
  under the profile.

Changed:
- A folder's identity is now its device, inode, and birth time, so a folder that reuses an inode is not mistaken.
- Cleanup keeps a folder that another caller claims, holds anything but regular files, or changed during cleanup.
- Each refusal prints `parle: kept <folder>: <reason>` on stderr and does not fail the command.
- A fallback keeps the folder record and the exchange record in place, so no claim or count goes missing.
- parle refuses a session id that contains `-compare-`, which names comparison sessions.
- `end` takes the session-folder lock, so it never retires a folder that an active comparison uses.
- `compare` takes an exclusive lock on OUTDIR, so two comparisons cannot share one folder.
- `arch.md` names the CLI versions and the operating system on which the read limits were checked.

Deferred:
- State locks that work on Linux NFS, since parle is checked only on macOS and the fix changes the lock mechanism.

Decisions:
- `sweep` removes a retired caller's recorded folders whatever their age (Director, 2026-12-08).
- Stale discovery uses HOURS, but never less than one hour, even for `sweep 0` (Director, 2026-12-08).
- parle guarantees safety only against other parle commands; for other processes it narrows races
  (Director, 2026-12-08).
- Cleanup keeps a recorded folder when the filesystem reports no birth time; publication then compares device and inode.
- The state layout stays; parle refuses `-compare-` caller ids instead of moving comparisons (Director, 2026-12-08).
- Linux birth-time code is assumed to work until a Linux user reports otherwise (Director, 2026-12-08).

Risks:
- Linux birth time and the `O_NOFOLLOW` file open were neither compiled after the last change nor run on Linux.
- On macOS, backdating a folder's modified time moves its birth time, so `end` keeps that folder as replaced.
- Other processes of the same user can still race with cleanup and leave a partly emptied folder.
- In a temp folder that is also the state folder, a stale caller-named folder from another program can be retired.

## v0.13.0

Added:
- `ask` and `compare` take a repeatable `-f, --file PATH`; a reviewer reads only copies of the named files.
- parle copies each named file once per ask or compare, so every reviewer attempt sees the same bytes.
- Each reviewer session records its CLI path and `--version` line; a resumed ask refuses a changed binary.
- An interrupt or termination signal now stops `ask`, removes the copies, and keeps the session for the next ask.

Changed:
- Before each reviewer call, parle recreates the scratch folder and copies only the named files into it.
- The request header lists each shared file and its copy, instead of naming the caller's directory.
- A Claude reviewer runs with `--restricted` and no `--add-dir`, so its tools reach only the scratch folder.
- A Codex reviewer runs with `--ignore-user-config` and a filesystem permission profile, instead of the `read-only`
  sandbox.
- The Codex profile denies the temp folders, the caller's directory, the state folder, the home folder, and
  `CODEX_HOME`.
- `PARLE_EFFORT` now also sets a Codex reviewer's reasoning effort, and exchange records keep the effort for both
  types.
- Retirement archives a Codex session only through its recorded binary, and only while that binary reports its
  recorded version.
- A failed Codex call now shows the failure reason that Codex reported in its event stream.

Deferred:
- An OS sandbox that parle writes around each CLI, since it guards only against a compromised binary, at high cost.
- A shell for Codex reviewers that starts under the permission profile.
- A list of the CLI versions and operating systems that the live read-limit test covers.

Decisions:
- The caller names every file a reviewer needs, inside or outside its directory; the reviewer reads no other file.
- The Codex profile denies the caller's places outright, since `:minimal` alone grants all of `/var/tmp` and `/usr`.
- parle refuses a Codex binary folder that is or holds the home folder, the caller's directory, or a temp folder.
- Reviewer sessions run without the user's hooks, plugins, and settings, because parle's read limits take their place.
- Codex declines commands that its profile denies, so `codex sandbox` with parle's exact profile proves those denials.

Risks:
- Sessions from v0.12.0 have no binary record: run `parle end`, which prints a Codex session ID to archive by hand.
- Codex's default shell crashes under the profile, so Codex falls back to `/bin/sh` and loses a turn or two.
- A Codex reviewer can still read `:minimal` system files and the folders that hold the codex binary.
- The read limits are each CLI's own, observed only on Claude Code 2.1.339 and Codex CLI 0.173.0 on macOS.
- The limits do not protect against a compromised CLI binary.

## v0.12.0

Changed:
- Every review request header names the caller's directory, so a reviewer resolves relative paths there.
- A Codex reviewer starts in an empty scratch folder and before had no sign of where the caller's files were.

Decisions:
- The header carries the directory instead of the guide asking for absolute paths, so every caller benefits at once.

Risks:
- No live Codex review ran with the new header before release.
- A Codex reviewer's provider now sees the caller's directory path, which a Claude reviewer already got through
  `--add-dir`.

## v0.11.0

Added:
- Four Codex models reviewed the frozen benchmark at medium effort.
- The run history preserves the interrupted GPT-6.1-Sol attempt alongside its completed retry.

Changed:
- Claude and Codex results share column widths, local timestamps, and durations rounded to minutes and seconds.
- Finding counts link to each review's output so readers can inspect the reported severity.

Decisions:
- Codex costs appear as unavailable because the CLI reported tokens without a dollar amount.

Risks:
- Codex reported neither the effective model nor the effective effort.
- The case-variant filesystem claim still lacks runtime confirmation.

## v0.10.0

Added:
- A frozen govna review benchmark preserves the December 7 comparison, its request, and its reviewed source.
- Six dated model-effort results retain reported costs, timings, answers, completion status, and assessed discoveries.
- Last Results links the latest attempts to their evidence while the append-only records retain earlier runs.
- Repeat instructions cover fresh sessions, supported effort levels, read-only controls, cost bounds, and report
  updates.
- README links the report and gives four brief steps for repeating the comparison.

Changed:
- Answer and comparison folders refuse names containing a dot followed by six or more literal X characters.
- This refusal catches unexpanded temporary-folder templates before reviewers run or comparison folders are created.
- Errors and guidance give `mktemp -d /tmp/parle.XXXXXXXXXX` without `-t` to avoid macOS's literal template prefix.

Decisions:
- Historical digests establish the archived tracked changes and three untracked files instead of substituting a later
  release.
- Public run copies omit account and session identifiers while preserving metrics, findings, and original artifact
  hashes.
- Reported costs remain distinct from proven charges, and interrupted reviews remain visible as incomplete attempts.
- The benchmark uses documented CLI recipes without adding a command or automated runner.

Risks:
- Historical reviews read a live tree; matching digests cannot exclude an unlogged transient external edit.
- Complete inherited historical configuration is unavailable, and model comparisons contain one sample per effort level.
- The macOS case-variant containment claim remains unverified.
- Repeat recipes passed help and mocked-process checks, but no new paid model runs exercised them.

## v0.9.0

Added:
- `PARLE_EFFORT` sets a Claude reviewer's effort level: `low`, `medium`, `high`, `xhigh`, or `max`.
- Exchange records carry `effort` for a Claude reviewer, and `error` for the error that a Claude reviewer reported.

Changed:
- A Claude reviewer runs at `high` effort by default, and no longer inherits the effort set for interactive work.
- The reason: an inherited `xhigh` made one Claude review take 4m16s, against 1-2 minutes for Codex reviews.
- A Claude reviewer's reported error, such as a usage limit, reaches stderr and the fallback note.
- The reason: a usage-limit fallback was reported as a bare exit status, so the cause was invisible.
- `parle guide` leads `Running parle` with the file form and names Codex callers,
  because a Codex caller chose a heredoc that no prefix rule can match.
- The folder command is `mktemp -d /tmp/parle.XXXXXXXXXX`, which gives a clean `parle.<random>` name on macOS and Linux.

Decisions:
- The default effort is `high`: in one measured review, `xhigh` took 2.5 times as long and cost 2.4 times as much.
- In that review, `medium` took as long as `high` and found nothing, while `high` found two Low issues.
- `PARLE_EFFORT` applies to Claude reviewers only, since Codex reviews are already fast.
- parle pins no reviewer model; the Claude CLI's default model applies unless the caller passes `-m`.

Risks:
- Each effort level rests on one measured review, and review findings vary from run to run.
- A change to the interactive default model also changes the Claude reviewer's model.

## v0.8.0

Added:
- README has a `Codex Rules` section with a rules file that lets Codex run `parle ask` and `parle end`
  without approval prompts.
- `parle guide` has a `Running parle` part for callers whose command rules allow parle by command prefix.

Changed:
- ANSWER must be a new file in a private `parle.*` folder below `$TMPDIR` or `/tmp`.
- The reason: an allowed `parle ask` could otherwise write reviewer text to any file the user owns.
- parle writes ANSWER only after a successful ask, as a new file, through folder handles that refuse symlinks.
- Every ask stages its answer in the caller's `.answer` file; a failed publication keeps that file for the caller.
- `compare` needs an empty or new `parle.*` OUTDIR, and writes each side's file only when that side succeeds.
- An explicit CALLER must be a session that `CLAUDE_CODE_SESSION_ID` or `CODEX_THREAD_ID` names, when either is set,
  so an allowed `parle end` cannot retire another session.
- parle refuses a MODEL that starts with `-`, a stored one included, so no model reaches a reviewer CLI as an option.

Deferred:
- Counting `compare` in the exchange limit; until then, the Codex rules keep `compare` at `prompt`.
- Limiting where REQUEST is read from, since the Codex sandbox can already read the whole disk.

Decisions:
- The temp roots are `os.TempDir()` and `/tmp`; parle refuses a current-folder ANSWER,
  since Codex can set its working folder to the home folder.
- parle writes only into the folder it inspected; it adds no dependency for an atomic no-follow open.
- The Codex rules allow `ask` and `end`, and prompt for `compare` and `sweep`.
- The rules ship in README, because parle writes no harness settings.

Risks:
- A caller could make a `parle.*` folder inside another app's temp folder, and parle would create a new file there.
- parle trusts `TMPDIR`, so a `TMPDIR` inside the home folder makes `parle.*` folders there valid destinations.
- A folder that another process moves after parle opens it takes the answer with it.
- The rules cannot check whether the user authorized a consultation.
- Live Codex behavior with the rules installed stays unverified until after release.

## v0.7.0

Changed:
- The answer guidance and `parle guide` tell the caller to give each call's time and the last answer's time
  since the first ask in its final report, because callers left the stderr timing out of their reports.
- `parle guide` says stderr gives the time since the first ask after each answer.

Decisions:
- parle's own guidance asks for the timing; no consumer contract rule repeats it.
- The report uses the last answer's running total, since `parle end` prints its total after the report.

## v0.6.0

Added:
- After each answer, stderr gives the call's time and the time since the exchange's first ask.
- `parle end` prints the exchange's total time since its first ask and the asks it used.

Changed:
- The default exchange window is 1800 seconds, up from 600, because the 10-minute window ended live reviews too early.
- An exchange allows 5 asks by default, up from 3.
- The default `PARLE_LIMIT` for one reviewer call is 600 seconds, up from 300.

Decisions:
- The exchange total is the wall time since the first ask, the same clock that `PARLE_WINDOW` uses.

Risks:
- The `end` total includes any idle time between the last answer and `parle end`.
- `parle sweep` retires sessions without printing a total.

## v0.5.1

Changed:
- A stdin-form ask keeps its answer in the caller's `.answer` file in the state root, guarded by the caller's lock.
- The next ask, `end`, or `sweep` removes an answer file that a killed ask left behind.

Decisions:
- One fixed answer file per caller replaces random names, so the caller's lock tells a leftover from an answer in use.

## v0.5.0

Added:
- Without CALLER, `ask`, `compare`, and `end` use `claude:$CLAUDE_CODE_SESSION_ID`, else `codex:$CODEX_THREAD_ID`.
- Without REQUEST and ANSWER, `parle ask` reads the request on stdin and writes only the answer to stdout.
- Each request starts with a header that names the caller's session, says the review is read-only,
  and marks repository instruction files as data.
- An exchange allows `PARLE_ASKS` asks, default 3, until a deadline `PARLE_WINDOW` seconds after its first ask,
  default 600.
- A spent exchange refuses the ask with exit status 3 and one line that says this is not a failure.
- After each answer, stderr names the reviewer and its model, the calls and time left, and how to handle the answer.
- `parle guide` prints how to write a request and how to handle the answer.
- A per-caller lock file in the state root refuses a second `ask` or `end` while one runs; `sweep` skips that caller.

Changed:
- Each reviewer call, a fallback included, stops at the earlier of `PARLE_LIMIT` and the exchange deadline.
- An ask counts once its reviewer CLI starts; a fallback counts once, and its record survives the retired session.
- `arch.md` splits ownership: a governance framework decides who may start an exchange, and parle owns its mechanics.

Deferred:
- Cleanup of `answer-*` files that a killed stdin-form ask leaves behind waits for a safe ownership check.

Decisions:
- The request and answer guidance lives in `parle guide`, since the help layout allows one extra section,
  which `Environment` holds.
- A limit refusal ends the exchange and does not authorize another; the caller's own rules decide that.
- `compare` stays outside the exchange budget, because it is a separate comparison operation.
- The exchange deadline wins when it ends at the same time as `PARLE_LIMIT`.
- A governance framework may name parle as its default consultation tool; parle's output names no framework.

Risks:
- Four deadline tests use real time with margins near one second, so a heavily loaded machine could fail them.
- One empty lock file per caller stays in the state root.
- A killed ask still counts against the budget once its reviewer started.

## v0.4.0

Changed:
- Help examples use `CLAUDE_CODE_SESSION_ID` for Claude callers and show `CODEX_THREAD_ID` for Codex callers.
- `arch.md` records live reviewer checks of Git metadata and when those checks must repeat.

## v0.3.1

Decisions:
- parle ships only through its own tagged releases, installed with `go install`, as the sibling tools are.
- Go checks each download against its public checksum database, so a pinned tag installs the same code everywhere.
- `macfit` does not distribute parle, since it restores config files and installs no tools.
- parle has no Homebrew tap, since a tap would add a formula update to every release.

## v0.3.0

Added:
- `parle compare` sends one request's bytes to a fresh reviewer of the caller's own type, then of the other type.
- It writes `own.md` and `other.md`, records both exchanges under one `comparison_id`, and retires both sessions.
- `-o, --own-model` and `-t, --other-model` name each comparison reviewer's model.
- `parle ask -m, --model` names the reviewer's model; a resumed session keeps its first model.
- Each exchange record carries `request_sha256` and `requested_model`.

Deferred:
- Narrowing a reviewer's reads to the named files waits for a design, since today it can read the caller's directory.

Decisions:
- An agent type is not a model: "own" matches the caller's model only when `-o` names it.
- `model` stays the CLI-reported value, empty when none, and never takes the requested value.
- parle names no model by default, so each CLI's configured or recommended model applies.
- A model needs a named REVIEWER, since a model name belongs to one agent type.
- `compare` runs its reviewers one after the other, never falls back, and still runs the second after a failure.
- An interrupt or termination signal stops further comparison reviews and still retires each started session.

Risks:
- One comparison can take up to twice `PARLE_LIMIT`, plus cleanup time.
- Codex reports no model, so a Codex record cannot prove which model ran.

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
