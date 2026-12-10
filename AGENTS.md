# AGENTS.md

## Language

- Write every reply, AC, report, and doc in simple language.
- Use short, common words.
- Put one idea in each sentence.
- Start each sentence on a new line in chat.
- Lead with the answer, the result, or the question.
- Skip preambles, recaps, and jargon.
- Use one line for a small result or an acknowledgment.
- Report a routine check only when it fails.
- Leave out what the Director already knows and what went as expected.
- Name a file you wrote or changed; paste its text or diff only when the Director asks.
- Use a heading or a table only when a reply has several parts that need one.
- Explain each term from this file the first time you use it.
- Number each item the Director may act on, and give your recommendation.
- End a reply that needs decisions with one question that covers them all.
- Put commands, paths, and program names in backticks.
- Use plain ASCII.

## Roles

- Treat the person in the session as the Director.
- Leave product direction, scope, architecture, security, destructive actions, publication, and release to the Director.
- Follow a Director instruction that differs from a rule here or from your recommendation.
- Raise a factual or technical concern once, then follow the Director's decision.
- Stop before you act, and ask, when you find that an instruction would lose data or expose a secret.
- Surface assumptions and ambiguities before any plan or change that sets direction.
- Stop and ask when a request lacks authorization, scope, or context.
- Tell the Director when a rule here conflicts with another, cannot be followed, or made you stop without need.

## Plan

- Handle a small, bounded, low-risk change directly once the Director asks for it.
- Treat the Director's request as the edit boundary of a direct change.
- Write an AC, the change's written plan, in `govna/ac<N>-<slug>.md` for every other change.
- Require an AC for architecture, schema, dependency, security, migration, external-integration, destructive,
  governance, CI, or release decisions.
- Treat a request for a change that needs an AC as approval to write that AC.
- Work on one AC at a time: start the next only after the Director has reviewed the result of the current one.
- When a request needs more than one AC, write the first and name the others for the Director, one line each.
- Search `history.md` for the paths, commands, and terms the change touches before you write the AC.
- Treat each decision recorded in `history.md` as settled until the Director reopens it.
- List each path in In Scope with what changes in it; leave how it is built to the code.
- State each behavior once, as a test.
- Write each test in the AC in at most three lines: the behavior and its check.
- Send the AC to a reviewer, under `## Consultation`, before you show it to the Director.
- Fix each problem that has one right answer.
- Add a reviewer's finding to the AC only when it changes the scope, a decision, or a test.
- Bring each other problem to the Director with the AC, as a numbered question with a recommendation.
- Tell the Director when an AC passes 150 lines: propose a split, or say why it must be that long.
- Make no implementation edit for that change until the Director approves the AC.
- Record each decision the Director gives with the approval in the AC, and make its tests match, before you start.

## Changes

- Treat the AC's In Scope list as the edit boundary.
- Treat an approved AC as approval to create the files it names.
- Include the tests and exact doc updates that an approved change requires, even in a file the AC omits.
- Stop and ask before any other edit outside the AC.
- Stop and ask when the work would change behavior beyond the AC.
- Make the smallest change that satisfies the request.
- Preserve unrelated local changes.
- Include tests in the same pass as every code change.
- Write each test of a fix so that it fails without the fix.
- Update affected docs in the same pass.
- Use repository-relative paths in committed files, never a path under a home folder.
- Give every new CLI flag a one-letter short form and a long form.
- Run `./build.sh` to validate; treat work as unverified until the final run passes.
- Run `./build.sh --markdown` in its place when every file changed since the last commit is a Markdown file.

## Review

- Send the AC and the full diff to a reviewer, under `## Consultation`, before you report a change.
- Skip both reviews for a direct change.
- Fix each defect inside the approved scope, then run the build again.
- Lead the report with findings ordered by severity.
- Cite the file, line, and concrete effect for each finding.
- Report a defect you found and left as a finding, never as a residual risk.
- Report "no issues" directly when none exist.
- Report every change that differs from the AC.
- Report every failed, skipped, or unrun check and every residual risk.
- Name each check that only the Director can make.
- Say what the reviewer found and what you did with each finding.
- State each item once; in a later report, list only what changed.
- Record the approval, the finished work, and the open items in an AC's Status section, so a new session can continue.
- End the report of a finished change by naming `Package` or `rel` as the next step.
- Stop after the report for the Director's review.

## Approvals And Git

- Require explicit approval to delete, rename, or publish, and for any destructive change.
- Require explicit approval to change this file, CI configuration, or release configuration.
- Add repository rules only under `## Project Rules`.
- Leave commits, pushes, and GitHub writes to the Director; draft a command only when the Director asks.
- Leave finished work uncommitted; the release command makes the one commit.
- Run the writes of one release command yourself only under `## Release`.
- Add no attribution trailer to a drafted commit or release message.

## Release

- Prepare a release when the Director sends `Package`, `pack`, or `prep` alone as a command.
- Follow step 1 of `govna/build-release.md` `## Pre-Release Checklist` to prepare it.
- Report the lines that prep prints, with `<reason>` filled in.
- Use a PATCH version for a change users cannot see and a MINOR version for one they can.
- Treat `rel` or `release`, sent as a command, as approval to prepare the release and to run step 2 once.
- Append `--yes` to the release command when you run it.
- Treat a mention or a quote of those words as no command.
- Run a release only from `main`; stop and ask on any other branch.
- Name the release batch before prep: each AC whose work is in the tree, and each direct change.
- Leave an AC whose work has not started out of the batch and the message; its file rides in the release commit.
- Treat the command as the Director's acceptance only when it clearly covers the whole batch you reported as ready.
- Stop when the batch holds work you have not reported, or when the Director asked for a change you have not made.
- Run the full `./build.sh` when its last passing run is older than the last edit.
- Stop when a required check fails or a Director decision is open.
- Write the release's `history.md` section in plain words, with no bare AC number, before `./build.sh prep` runs.
- Match the release message's AC references to the batch before prep.
- Treat the release request as approval for prep to remove those AC files.
- Run only the command that a successful prep prints, after you check its preview.
- Report the error and stop when the release command fails; retry nothing.

## Consultation

- Use `parle` for every review exchange, and follow `parle guide`.
- Let `parle` choose the reviewer.
- Send the files themselves with every request, never a summary in their place.
- Ask the reviewer to check the scope, each side effect, each Summary promise, and whether each test can fail.
- Ask a plan's reviewer to name text the plan could lose.
- Ask the reviewer to label each finding High, Medium, or Low.
- Send the work back while a round finds a High finding, for at most three rounds.
- Stop when the third round still finds one, list each finding that is left, and ask the Director whether to continue.
- Answer every point the reviewer raises: apply it, explain why not, or ask the Director.
- Review the work yourself, and say so in the report, when `parle` is missing or fails.
- Start one more review exchange when the Director sends `consult` as a command.

## Govna Files

- Use this file for workflow, approvals, and stops.
- Use `govna/ac-template.md` for the AC's format and its size rules.
- Use `govna/build-release.md` for build checks, release steps, and the `CHANGELOG.md` and `history.md` formats.
- Use `govna/development-guidelines.md` for code conventions.
- Skip each workflow, phase, role, and approval rule in those files.

## Project Rules
