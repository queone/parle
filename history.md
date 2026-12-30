# parle History

One section per release that made a decision or accepted a risk, newest first, with the reason for each. What a release changed is in `CHANGELOG.md` and git, and settled design is in `arch.md`. Search this file before you ask to reopen a decision.

The full text up to v0.40.0, with the blocks that some bullets here refer to, is in `git show v0.40.0:./history.md`, run from this folder.

## v0.55.0

Decisions:
- `ask` and `compare` ignore the old `PARLE_LIMIT` and `PARLE_WINDOW`, which held seconds, and no longer
  refuse them, since no user still sets them.
- Tests no longer prove that withdrawn behavior stays gone, by gavel's test rule.

Risks:
- A user who still sets an old name gets the default time in silence.

## v0.54.1

Decisions:
- Keep the built-in models and `high` effort until a second benchmark. The first has one run per model on one
  small change.

Risks:
- parle does not check where the config file really is. When it sits in or links into a repository, a change
  there can change the next review.

## v0.54.0

Decisions:
- A config file whose link, or whose folder's link, has lost its target stops `ask` and `compare`. Before,
  parle used the built-in models with no error.

Risks:
- An `$XDG_CONFIG_HOME` that holds `..` after a link can name another file, since parle shortens the path
  before it opens the file.
- When a session's saved model file becomes unreadable, a resumed ask sends no model. The fault is older than
  the config file, and rare.

## v0.53.0

Decisions:
- One optional user file sets each reviewer's model and effort, since models now change more often than
  parle should be released. The built-in defaults stay, `high` effort included.
- Flags and `PARLE_EFFORT` win over the file, so one call can still differ.
- No repository file, and no relative path, so a repository cannot weaken its own reviewer.
- Any fault in the file stops `ask` and `compare`, so a mistyped key or effort is never ignored.
- Only `ask` and `compare` read the file, so a bad one blocks no cleanup.

Risks:
- parle cannot check a model name. A misspelled one fails at the reviewer CLI, can cause a fallback, and stays
  with the session until `parle end -k`.
- A file swapped for a named pipe during the read can hang parle.
- No test proves that a bad file stops parle before its CLI version probe.

## v0.52.0

Decisions:
- The caller's report gives the outcome, then the one `Consultation` line, then the
  findings. Two parle lines above the outcome read poorly.
- Elapsed covers the whole review. By default that is this exchange alone; the caller adds
  each exchange its workflow joins to the review, then rounds once.
- parle keeps no link between exchanges, so the caller's workflow decides which exchanges
  make one review.
- The reminder's word cap rises from 120 to 130, for the sum rule.
- The guide shows one example line, so a caller copies one; the "no findings" rule stays
  as prose.

Risks:
- A caller that rounds each exchange before adding can report a sum a second off.
- The guide is at its 1,390-word cap, so the next guide change must cut words.

## v0.51.0

Decisions:
- The caller's report opens with its one line of facts. Callers put the
  line last, where a reader met it only after the findings. (replaced in v0.52.0)
- The line starts with the fixed label `Consultation`, so a reader sees
  that it covers one parle exchange, not all of the work.
- One label serves every kind of review; a label per kind was more than the fault needed.
- `Consultation` is the one framework word that parle's output may use.
  Tests drop only that exact label before the framework-word check.
- `parle end` adds the sum of two or more saved ask times. A caller can add these sums
  across the exchanges of one piece of work.

Risks:
- A script that splits the `parle end` times on commas breaks, since the times now join
  with ` + `.

## v0.50.0

Decisions:
- The report's last line shows one time, `elapsed`: the time since the first ask. Two
  labeled times still confused readers.
- `parle end` lists the time of each delivered ask, so a caller can give each time when its
  user asks.
- The caller's exchange file keeps these times. `exchanges.jsonl` names only the caller type, so it cannot
  tell one session's calls from another's.
- Every write of the exchange file goes through a temporary file and a rename, so a failed write keeps the
  last good record.

Risks:
- An ask whose answer only `parle answer` delivers adds no time to the list.
- After a fallback, one listed time covers both reviewers and the failed reviewer's retirement.
- A script that parses the `parle end` line exactly sees a longer line.

## v0.48.0

Decisions:
- Rule 3 asks each finding for what triggers the defect, and asks a finding about text alone to quote the
  clause. Every request carries it.
- The sentence that asks a finding to name the diff side, old or new, of a line number it cites goes with the
  pre-existing mark, so only a request with an attached diff carries it.
- The change question "Can each test fail?" stays, as v0.37.1 decided. The proposed wording
  is decided only by a trial on five past changes, and adopted only if it wins all five.

Risks:
- No check confirms that a reviewer follows the new format.

## v0.47.1

Decisions:
- One test runs the guide's workflow through the command line, in two exchanges within the ask limit, and
  checks what a Codex reviewer received at each ask: files, diff, question blocks and answer. It found parle
  doing what the guide says at every step, so no production code or guide text changed.
- The test hides only the blob IDs of a diff, and accepts `a/` or `b/` as the old side of a file header.

Risks:
- parle's diff of a new file opens with `b/FILE b/FILE`, where git writes `a/FILE b/FILE`. This predates the
  test, and the guide promises neither.
- What a Claude reviewer receives is not checked this way, since its fake does not run in the shared folder.

## v0.47.0

Decisions:
- This replaces the v0.5.1 rule that the next ask removes the caller's saved answer first. An ask now removes
  it only when it tries to start a reviewer, so an ask that stops sooner keeps an answer the caller never saw.
- An ask that holds the caller's lock and stops before that attempt, while a saved answer exists, ends its
  error with "an earlier answer is kept: run parle answer CALLER first". A caller who follows
  a stop's own advice, such as `parle end`, then knows to read the answer first.
- `parle end` and a retiring `sweep` still clear the saved answer.

Risks:
- With the state folder at the working tree's top, a kept answer can enter a later diff, as parle's other
  state files already do there.
- An ask whose reviewer launch fails after setup has still removed the earlier answer, since the removal comes
  just before the launch.

## v0.46.0

Decisions:
- This reopens the v0.18.0 decision that the review runs with no diff outside a working tree, without git,
  and with a git older than 2.45. An `ask -d` that could attach none of the work now stops,
  names each file it left out and its reason, and names a plain ask with `-f` files. With `-p` and no `-b`,
  it still runs with no diff, since the plan is evidence of its own. A clean tree still runs.
- This closes the v0.35.0 moved-`HEAD` risk. A later `ask -d` or `--full` stops when the last commit does not
  descend from the base of the exchange's earlier `ask -d`, as after a reset or rebase. The error names
  `-b HEAD`, and `-b REV` with the commit the work starts from, which later asks reuse; on a branch with no
  commit, it names `parle end`.
- Both stops come before parle prints what it attached. They count no ask, start no reviewer, and leave the
  kept copies and record as they are.
- The check runs only when the base comes from the exchange: the kept copies or the `--full` record. The
  default last commit and `-b` need none.
- No flag overrides either stop.
- The guide's word cap rises from 1,340 to 1,390 for the two stops.
- Keeping an undelivered answer until a reviewer is about to write a new one became a plan idea of its own.

Risks:
- A partial diff still runs, with its warning to the reviewer and on stderr.
- The v0.35.0 risk that a file back at its base content shows no change under `--full` stands.
- With `-b`, a diverged base can still show reversed changes; the caller chose it.
- Each ask with a kept base costs two more git calls.

## v0.45.0

Decisions:
- `parle guide` follows the AOES text rules: cut a sentence only when no reader's next
  action changes, never cut a condition, limit or recovery, and keep each condition in the sentence of its
  action. Under them only repeats went, from 1,354 words to 1,336; two plan reviews rejected five cuts
  that lost a rule.
- A test caps the guide at 1,340 words, so a new rule must make room by stating another once. The guide
  grew 52% after v0.26.0.
- The guide opens with its commands, and the line on who uses the file form follows them. This keeps the
  v0.40.0 aim that a caller who reads only the first lines meets the file workflow.
- This part shipped with no matched-case trial.
- A plan idea records the audit's command-level tests, and the audit gains a status table for its five
  points.

Risks:
- The cap leaves 4 words of room. The next guide change must state a rule once elsewhere or raise the cap.
- No run shows that callers do better with the new guide.

## v0.44.1

Decisions:
- Question selection, answer delivery and base selection each get a function of their own, so each can be
  checked alone. The code stays in `internal/consult`, with no new package and no file moves:
  a package split would move about 2,700 tightly linked lines for little gain.
- No test file changed, so the unchanged suite is the proof that behavior did not change.
- The audit's command-level tests and the other long functions stay out.

## v0.44.0

Decisions:
- The caller's report leads with the outcome and a line per finding, and ends with one line of facts, with
  " · " between its parts and no period. Three sentences of facts at the start made each
  report wordy, and callers worded the settings sentence differently each time. (replaced in v0.51.0)
- The line labels its two times `call` and `exchange`. This replaces the v0.33.0 rule that the time since
  the first ask gets a sentence of its own; the labels still keep a reader from taking the total for the
  reviewer's time. (replaced in v0.50.0)
- The line marks no setting as requested. The guide says once that effort is always
  requested, and so is a Codex model, so most lines would need two marks.
- Times round to the second, so the line fits the guide's 92 columns.
- An unlabeled count follows Low only when it is above zero.
- The note after each answer shrinks from 165 words to at most 120, and its template stands on a line of its
  own, so callers copy it whole. This closes the deferred idea to shorten the note.
- This part shipped with no matched-case trial.
- `arch.md` Product Direction states five standing goals, from the December 17 review-effectiveness audit.
  The audit was never committed and was lost, and later work drifted from it; it is restored
  to `benchmarks/`.

Risks:
- Two lines of the note do not start with `parle: `. A tool that expects that prefix on each stderr line
  breaks.
- No run shows that callers now write the shorter report.

## v0.43.3

Decisions:
- A `compare` side that passes `PARLE_LIMIT_MS` ends with "raise PARLE_LIMIT_MS or" and the compare retry.
  `compare` retires its sessions, so ask's "ask again to resume" was wrong there. `ask`
  keeps its own wording, since its session stays.
- The pinned-codex end test keeps the default probe limit, except in its hang case. A slow
  machine can no longer look like a hung codex, and a hung probe still ends at 300 ms.

## v0.43.2

Decisions:
- parle moves to gavel v0.65.0. Its `AGENTS.md` gains the rule that a request to run `gavel update`
  approves the run and the steps it prints under `finish by hand`. A step that needs a project rule, a
  release and a publication still wait for the Director.
- The update ran with gavel v0.65.0 installed into a private temporary folder, as v0.31.4 requires.

## v0.43.1

Decisions:
- parle moves to gavel v0.64.0: the build pin and the launcher's Go cache for a tier build in `build.sh`, and
  the owner line in `AGENTS.md`. The v0.61.0 children rule does not apply, since parle names no child.
- The update ran with gavel v0.64.0 installed into a private temporary folder, as v0.31.4 requires, since
  another session worked in the gavel repository.

Risks:
- parle's tests do not cover gavel's tier-build cache or its refusal of a project below its Git root. Those
  are gavel's checks, and parle uses no tier and sits at its Git root.

## v0.43.0

Decisions:
- A good answer leaves its saved file only once delivery succeeds, in `ask` and in `compare`.
  The `parle answer` hint is added in one place, so a new error path cannot lose an answer.
- `compare` publishes the bytes that parle judged, as `ask` does, and no longer reads the staged file again.
- Each caller error of `ask`, `answer` and `end` that the audit found now ends with its recovery:
  all 16 rows. File-system errors, operator-only git and CLI errors, parle defects and `compare`'s
  own errors stay out of scope.
- Row 6, a failed git command of `ask -d`, also covers the cat-file read and the diff of masked copies, since
  they are the same kind of failure.
- The error of a failed retirement before a fallback keeps the failed call's error as text only,
  so `ask` adds no second retry. No caller reads its cause.

Risks:
- A staged `compare` answer that something outside parle changes, before a failed publication, is lost, and
  the error names the changed file. Accepted as a file-system case.

## v0.42.2

Decisions:
- Once a reviewer gives a good answer, a failed local write of the exchange record or the session ID keeps
  that answer and starts no fallback. A second reviewer would replace an answer that parle
  already has. The `ask` error ends with the `parle answer` command, as in v0.42.1.
- `compare` follows the same rule. It keeps that side's answer beside its folder and names it, as when it
  cannot write to OUTDIR, since the same loss applied there.
- The idea to watch the plan-size question closes after 10 plan reviews with no false flag, and the
  question stays.

Risks:
- After a failed session-ID write, the next ask cannot resume that session. After a failed exchange-record
  write, the record lacks that exchange. The answer matters more than either.

## v0.42.1

Decisions:
- A stdin-form ask whose answer cannot reach stdout keeps the saved answer, as a failed publish to ANSWER
  does, since the ask is spent either way. Both errors end with one shared `parle answer` hint.

Risks:
- Part of the answer can reach stdout before the write fails. `parle answer` then prints the whole answer
  again.

## v0.42.0

Decisions:
- The guide gives one order for a request: the user's own words, relevant settled items, the open question
  and its evidence, and the caller's own labeled claims last. The order replaces the line that only marked
  settled items, so the rule is stated once.
- The first step keeps "without personal details", so it stays safe when quoted alone.
- This part shipped with no matched-case trial: enough runs to show an effect would cost far
  more than the change.

Risks:
- No run shows that requests written in this order get better reviews.

## v0.41.0

Decisions:
- The guide's stderr check names two lines that parle already prints: "the reviewer is told that parle did
  not attach all of the work" and "Changed only inside masked values". parle's output does not change.
- It says what each line means when present, and claims no more: an old git prints the first line on any
  tree, and a later `ask -d` shows no change inside masked values of a kept file.
- This part shipped with no matched-case trial: it adds one instruction to text the guide
  already has.

Risks:
- No run shows that callers now report what the reviewer missed.

## v0.40.1

Decisions:
- parle moves to gavel v0.60.0, and this file keeps only decisions and accepted risks. The trim shipped with
  the update, since the update prints it as a step to finish by hand.
- The trial section for agent-run utilities leaves the development guide. gavel v0.60.0 is the guide it
  waited for: gavel kept four of its rules and dropped the rest on the trial's evidence, and the trial ended
  after five changes.
- A kept decision gets a `(replaced in ...)` mark when a dropped bullet changed what it decided. Two v0.29.x
  decisions that keep the production defaults stay unmarked, since they judged speed tiers, not the model.

Risks:
- The marks rest on one reading of every dropped bullet. A decision that a later release replaced in other
  words can still read as current; `git show v0.40.0:./history.md` holds the full text.

## v0.40.0

Decisions:
- This part shipped with no matched-case trial: the heading order is fixed and tested, and a few caller pairs
  cannot measure a change this small. The trial stays with the request pattern and the stderr check.

Risks:
- No run shows that callers now pick the file form more often.

## v0.39.0

Decisions:
- Two plans grew past what they could fix or show, and plan review questioned neither one's size.
- Run 1 reviewed the over-built plan with v0.38.1 and did not question its size; it asked to cut repeated
  labels and a copied protocol, a cut of words (`answer-1.md:20-21`).
- Run 2 reviewed the same plan with the new question, and called it too large for its gain (`answer-2.md:1`,
  lines 22-38).
- Run 3 reviewed the plan of this change with the new question, and called its own three-review check too
  costly for its evidence (`answer-3.md:2`, lines 30-32). That failed the rule set before the runs.
- The question shipped anyway: three single reviews cannot tell an effect from chance, so the
  fault lay in the rule, not in the question. No run showed a loss.
- Runs 2 and 3 used one build whose non-test source differed from v0.38.1 in the new line alone.

Risks:
- No run measured the question's effect apart from chance. `plan.md` holds an idea to watch it in use, and to
  remove it if it flags a plan that the Director judges right for its fault or gain.

## v0.38.1

Decisions:
- parle keeps no new file and changes no stored state for this. Each message reads the log's state once the
  failed session's retirement has ended.
- A plan that kept each failed call's log as a stored file was dropped: its cost was far above that of one
  error line.

Risks:
- After a fallback or a failed `compare` side, the failed reviewer's stderr is gone. The exchange record keeps
  the cause that the reviewer reported, if any.

## v0.38.0

Risks:
- `parle answer` holds one saved answer in memory so it can print the same bytes it checked.
- A nonblank answer left by an interrupted ask can still be incomplete.

## v0.37.1

Decisions:
- Keep the current question. The proposal caught the cleanup failure in two of three reviews,
  up from one. The rule required a gain of two.
- Two reviews with the current question found a gap in a path check. None with the proposal did.
- Drop the plan to keep an extra log for failed calls. The error message can change without a
  new stored file.

Risks:
- The trial used one frozen case and one model setting. The scorer knew which question each review used.

## v0.37.0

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

## v0.36.0

Decisions:
- A blank answer gets no rule of its own. It is a failed call, and nothing more.
- Blank means no byte other than white space. parle delivers every other answer byte for byte.
- `compare` judges each side before it publishes that side, and may publish one side before the other runs.
- The record holds no `error` text of parle's own for a blank answer. A cause that the reviewer itself
  reported stays in that field.
- The error keeps the log path, as each failed reviewer call does. (replaced in v0.38.1)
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

## v0.35.0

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
  gets a `--full` diff against the old base, which can show reversed changes. `-b HEAD` starts from the new one
  (replaced in v0.46.0).
- When the kept base is behind the last commit and a file goes back to the base's content, `--full` shows no
  change for that file. `-b HEAD` shows the revert.
- parle does not defend against a writer in the caller's state folder, or against a working tree replaced at
  its path during an exchange. A plain `ask -d` trusts both the same way.
- A record with no `base` field, or a null one, reads as the empty tree, as a plain `ask -d` reads it today.
- The guide and the hint say "the last commit" where a repository with no commit gives the empty tree.

## v0.34.1

Risks:
- The first build on a machine needs the network, to install the pinned gavel.

## v0.34.0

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

## v0.33.0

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

## v0.32.1

Risks:
- The first build on a machine needs the network, to install the pinned gavel.

## v0.31.4

Decisions:
- Run `gavel update` only with a clean gavel release. This update used one installed into a private
  temporary folder, since another session rebuilds the `gavel` on `PATH`.

## v0.31.3

Decisions:
- A test whose child processes see only its own `Env` and folders can run in parallel.
- A test that times work against a short bound stays serial.

Risks:
- `TestEndKeepsFolderMarkedWhenArchiveFails` failed in parallel runs, likely because a child process that
  another test starts holds a copy of the folder lock for a moment. The cause is not confirmed. The test
  stays serial.

## v0.31.2

Decisions:
- A test that only reads a repository file that no test writes can run in parallel. Shared fixed
  paths, such as the real home folder, need a serial mark.

Risks:
- `./build.sh --help` now needs the pinned gavel in its cache, or Go and the network to install it.

## v0.31.0

Decisions:
- No separate reference document. User limits and risks stay in the README; every other detail
  goes to `arch.md`.
- The README runs about 200 lines with no hard cap, since its intro, install and rules take 100.

Risks:
- The old README anchors `#usage` and `#reviewer-controls` are gone. No link in this repository
  used them.

## v0.30.0

Decisions:
- Use built-in defaults, not a config file. Keep `high` as the default effort.
  (replaced in v0.53.0)
- Do not read Codex session files to confirm the model. A Codex model stays labeled requested.

Risks:
- A session started before this release has no stored model. It keeps the CLI's own model until
  `parle end`, and its report says `unknown model`.

## v0.29.5

Decisions:
- Keep each check that tests behavior. Drop checks that only measure speed or call counts.
- Keep the masking correctness tests and the 5 s limit on 1 MiB. They guard security and hangs.

## v0.29.4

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

Decisions:
- Keep the existing buffer growth policy. Reserving the full input size saved about 0.013 ms
  on mixed input but increased allocation from 448 to 65,920 bytes for one long token.

Risks:
- Timings cover synthetic inputs on one Mac. The gain varies with the content.

## v0.29.2

Risks:
- Both timings cover local discovery on one Mac. The process saving depends on the depth of
  the walk. A direct matching parent still needs one call, and the PID shortcut needs none.

## v0.29.1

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

Decisions:
- Astra 6.3 low leads for routine reviews. It retained three recurring known defects and saved a
  median 27.202 seconds per checked pair. Production defaults stay unchanged.

Risks:
- Three pairs on one case limit generalization. Astra low missed one Low that medium found once.
  Host load rose during the final medium check. Fable medium repeated only one known defect.

## v0.28.1

Risks:
- Each sample used fresh scripts. The first version check took 75 to 80 ms. Script timings cannot
  predict how long an installed reviewer takes to report its version or archive a session.

## v0.28.0

Decisions:
- Store measured times in milliseconds, print them to the millisecond and read both time limits in
  milliseconds. Keep the age in `parle sweep HOURS` in hours.
- Reconsider the default effort and whether to pin a reviewer model. Keep the current defaults until
  measurements support a change. (replaced in v0.30.0)

Risks:
- Check the new fields in `exchanges.jsonl` after a real ask of each reviewer. Codex passed.
  The Claude spending limit stopped the call. Check `setup_ms`, `resumed`, `cli_version` and the timing
  and turn fields Claude reports after the next successful ask.
- Check the times on the answer line and the `parle end` total. Both passed in a live exchange with
  the new build before release.

## v0.27.0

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

## v0.25.0

Decisions:
- Callers count rounds and assess findings. The existing exchange limits stay the same.

## v0.24.0

Risks:
- If an ask stops before it finishes, its saved answer can be incomplete.

## v0.23.0

Decisions:
- High covers lost data, an exposed secret, or a broken promise of a shared plan in a setup it covers.
- With both flags, plan questions come first.
- Only the header names the diff path.
- Change questions repeat with each attached diff. (replaced in v0.34.0)

## v0.22.0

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

## v0.19.0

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

Decisions:
- git only lists the changed files and serves the stored copies; parle reads the files on disk itself.
- parle masks both sides of each file before git compares them, so no unmasked byte reaches the diff.
- git lists changes from a private copy of its index, dated at second zero.
- With that date, git never rereads a file through a clean filter that the configuration names.
- parle compares the bytes itself for each tracked file that is as new as git's index.
- parle walks to each file through folder handles, and follows no symlink.
- The review runs with no diff on a clean tree, outside a working tree, without git, and with a git older than 2.45
  (replaced in v0.46.0).
- The ask stops when a git call fails, when the diff passes 10 MiB, or when the build passes 60 seconds.
- The ask also stops when the top folder is replaced during the build.
- The ask also stops when the temp volume cannot keep the date of the index copy.
- The diff leaves out symlinks, nested repositories, submodules, unreadable files, and files above 10 MiB.
- The diff leaves out each file that git is told to skip, a staged change of one too.
- parle's own folders stay out of the diff; a folder of parle's that holds the whole tree hides nothing.
- Each risk below is accepted as it stands, after four review rounds.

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

Decisions:
- parle owns the rules text, so a caller's own summary cannot stand in for the work.
- Rule 2 names the file copies that the header lists, so the same text can serve a later diff form.
- The header check sits where parle refuses an unknown reviewer, before it probes a CLI or records a session.

Risks:
- Each request grows by ten header lines, so each review uses more input tokens.
- A reviewer model can still ignore the rules; parle only makes sure that it receives them.

## v0.16.0

Decisions:
- The three kinds, their prefixes, and unmasked Stripe test keys.
- A fixed 10 MiB limit for each `-f` file, with no setting to change it.
- An `aws-secret` value is masked even when a token match swallows its name.
- A variable-length token has no end boundary, so a key followed by `_fixture` masks only the key part.
- A file-form `ask` still records its answer folder before it copies files, so `parle end` removes that folder.
- The remote adapter, the OS sandbox, and NFS-safe locks are retired, not deferred.

Risks:
- The `private-key` scan can be slow on crafted text with many rejected BEGIN markers.
- The masker's timing test has a 5-second bound, so a heavily loaded machine could fail it without a defect.
- A masked copy can be larger than its 10 MiB source, since a placeholder can be longer than its token.
- A secret format outside the nine kinds still reaches the reviewer.

## v0.15.0

Decisions:
- The six kinds, the placeholder, and no flag to turn masking off.
- The `aws-secret` name matches inside a longer identifier, such as `TF_VAR_aws_secret_access_key`.
- Any quote before a BEGIN marker counts, so a doubtful case masks too much instead of leaking.
- Every other prefix must follow a character that is not a letter, digit, `_`, or `-`, to spare ordinary words.
- `openai-key` matches only known `sk-` shapes, since a bare `sk-` rule masked ordinary slugs.
- The exchange record keeps the hash of the caller's original request bytes.
- Masking applies to binary files too, since a leaked key costs more than a broken copy.
- Callers report one total time, since each call's time added noise to reports.
  (replaced in v0.33.0)

Risks:
- A secret format outside the six kinds still reaches the reviewer.
- File paths, reviewer answers, and files a Codex reviewer reads outside its scratch folder are not masked.
- A reviewer session that an exchange opened before the upgrade keeps the unmasked text it already saw.
- A token glued directly to an END marker is not masked, because `-` counts as an identifier character.
- A very large `-f` file is held in memory twice before any reviewer starts.

## v0.14.0

Decisions:
- `sweep` removes a retired caller's recorded folders whatever their age.
- Stale discovery uses HOURS, but never less than one hour, even for `sweep 0`.
- parle guarantees safety only against other parle commands; for other processes it narrows races.
- Cleanup keeps a recorded folder when the filesystem reports no birth time; publication then compares device and inode.
- The state layout stays; parle refuses `-compare-` caller ids instead of moving comparisons.
- Linux birth-time code is assumed to work until a Linux user reports otherwise.

Risks:
- Linux birth time and the `O_NOFOLLOW` file open were neither compiled after the last change nor run on Linux.
- On macOS, backdating a folder's modified time moves its birth time, so `end` keeps that folder as replaced.
- Other processes of the same user can still race with cleanup and leave a partly emptied folder.
- In a temp folder that is also the state folder, a stale caller-named folder from another program can be retired.

## v0.13.0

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

Decisions:
- The header carries the directory instead of the guide asking for absolute paths, so every caller benefits at once.
  (replaced in v0.13.0)

Risks:
- No live Codex review ran with the new header before release.
- A Codex reviewer's provider now sees the caller's directory path, which a Claude reviewer already got through
  `--add-dir`.

## v0.11.0

Decisions:
- Codex costs appear as unavailable because the CLI reported tokens without a dollar amount.

Risks:
- Codex reported neither the effective model nor the effective effort.
- The case-variant filesystem claim still lacks runtime confirmation.

## v0.10.0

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

Decisions:
- The default effort is `high`: in one measured review, `xhigh` took 2.5 times as long and cost 2.4 times as much.
- In that review, `medium` took as long as `high` and found nothing, while `high` found two Low issues.
- `PARLE_EFFORT` applies to Claude reviewers only, since Codex reviews are already fast. (replaced in v0.13.0)
- parle pins no reviewer model; the Claude CLI's default model applies unless the caller passes `-m`.
  (replaced in v0.30.0)

Risks:
- Each effort level rests on one measured review, and review findings vary from run to run.
- A change to the interactive default model also changes the Claude reviewer's model.

## v0.8.0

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

Decisions:
- parle's own guidance asks for the timing; no consumer contract rule repeats it.
- The report uses the last answer's running total, since `parle end` prints its total after the report.
  (replaced in v0.33.0)

## v0.6.0

Decisions:
- The exchange total is the wall time since the first ask, the same clock that `PARLE_WINDOW` uses.

Risks:
- The `end` total includes any idle time between the last answer and `parle end`.
- `parle sweep` retires sessions without printing a total.

## v0.5.1

Decisions:
- One fixed answer file per caller replaces random names, so the caller's lock tells a leftover from an answer in use.

## v0.5.0

Decisions:
- The request and answer guidance lives in `parle guide`, since the help layout allows one extra section,
  which `Environment` holds.
- A limit refusal ends the exchange and does not authorize another; the caller's own rules decide that.
- `compare` stays outside the exchange budget, because it is a separate comparison operation.
- The exchange deadline wins when it ends at the same time as `PARLE_LIMIT`.
- A governance framework may name parle as its default consultation tool; parle's output names no framework.
  (replaced in v0.51.0)

Risks:
- Four deadline tests use real time with margins near one second, so a heavily loaded machine could fail them.
- One empty lock file per caller stays in the state root.
- A killed ask still counts against the budget once its reviewer started.

## v0.3.1

Decisions:
- parle ships only through its own tagged releases, installed with `go install`, as the sibling tools are.
- Go checks each download against its public checksum database, so a pinned tag installs the same code everywhere.
- `macfit` does not distribute parle, since it restores config files and installs no tools.
- parle has no Homebrew tap, since a tap would add a formula update to every release.

## v0.3.0

Decisions:
- An agent type is not a model: "own" matches the caller's model only when `-o` names it.
- `model` stays the CLI-reported value, empty when none, and never takes the requested value.
- parle names no model by default, so each CLI's configured or recommended model applies. (replaced in v0.30.0)
- A model needs a named REVIEWER, since a model name belongs to one agent type.
- `compare` runs its reviewers one after the other, never falls back, and still runs the second after a failure.
- An interrupt or termination signal stops further comparison reviews and still retires each started session.

Risks:
- One comparison can take up to twice `PARLE_LIMIT`, plus cleanup time.
- Codex reports no model, so a Codex record cannot prove which model ran.

## v0.2.0

Decisions:
- The default prefers the other agent type, so a review adds a second model's blind spots.
- A failed first ask also triggers the fallback, so a signed-out CLI still yields a review.
- parle retires the failed session before it falls back, so a caller keeps one reviewer type.
- A named REVIEWER never falls back, and an empty REVIEWER is a usage error.

Risks:
- A fallback sends the request to a second provider without asking.
- A fallback after a timeout can take up to two call limits.

## v0.1.0

Decisions:
- parle is owned Go code that ports the private consult script, since no reviewed project met criteria 3, 4, and 5.
- A caller may consult a fresh session of its own agent type.
- parle does not pass Claude's `--restricted`, because that flag skips user-level guard hooks.
  (replaced in v0.13.0)
- Codex calls pass `--skip-git-repo-check`, because the scratch folder is not a Git repository.

Risks:
- Only fake CLIs tested a resumed ask; the first real `consult` or a short live test must confirm it.
- Codex reports no model, so its exchange records leave the model empty.

## v0.0.1

Decisions:
- parle is written in Go.
- `go.mod` arrives with the first Go code, since the build fails on a module with no Go code.
