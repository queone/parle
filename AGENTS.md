# AGENTS.md

## Language

- Write every reply, AC, report, and doc in simple language.
- Use short, common words.
- Put one idea in each sentence.
- Lead with the answer, the result, or the question.
- Skip preambles, recaps, and jargon.
- Explain each term from this file the first time you use it.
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
- Search `history.md` and `plan.md` for the paths, commands, and terms the change touches before you write the AC.
- Treat each decision recorded in `history.md` as settled until the Director reopens it.
- List each path in In Scope with what changes in it; leave how it is built to the code.
- State each behavior once, as a test.
- Name in Out Of Scope each setup and each attacker that the change does not defend against.
- Write each test in the AC in at most three lines: the behavior and its check.
- Send the AC to a reviewer, under `## Consultation`, before you show it to the Director.
- Fix each problem that has one right answer.
- Add a reviewer's finding to the AC only when it changes the scope, a decision, or a test.
- Bring each other problem to the Director with the AC, as a numbered question with a recommendation.
- Tell the Director when an AC passes 150 lines: propose a split, or say why it must be that long.
- Make no implementation edit for that change until the Director approves the AC.
- Record each decision the Director gives with the approval in the AC, and make its tests match, before you start.
- End each reply with `Awaiting Implement.` while a plan waits for approval.
- Treat `Implement`, sent as a command, as approval of the plan with each of your recommendations.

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
- Run `./build.sh --markdown` to validate when every file changed since the last commit is a Markdown file.
- Otherwise, skip the build when the last full build passed and every edit since then is to a Markdown file.
- Otherwise, run `./build.sh`.
- Treat an edit as unverified until a build that checks it passes.

## Review

- Send the AC and the full diff to a reviewer, under `## Consultation`, before you report a change.
- Skip both reviews for a direct change.
- Fix each defect inside the approved scope, then follow the build rules in `## Changes`.
- Lead the report with findings ordered by severity.
- Cite the file, line, and concrete effect for each finding.
- Report a defect you found and left as a finding, never as a residual risk.
- Report "no issues" directly when none exist.
- Report every change that differs from the AC.
- Report every failed, skipped, or unrun check and every residual risk.
- Name each check that only the Director can make.
- Name each follow-up idea in the report; write it to `plan.md` only when the Director says so.
- Say what the reviewer found and what you did with each finding.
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
- Just before prep, run the full `./build.sh` unless the last full build passed after the last edit.
- Stop when a required check fails or a Director decision is open.
- Write the release's `history.md` section in plain words, with no bare AC number, before `./build.sh prep` runs.
- Match the release message's AC references to the batch before prep.
- Remove an idea from `plan.md` in the release that ships it.
- Treat the release request as approval for prep to remove those AC files.
- Run only the command that a successful prep prints, after you check its preview.
- Report the error and stop when the release command fails; retry nothing.

## Consultation

- Use `parle` for every review exchange, and follow `parle guide`.
- Let `parle` choose the reviewer.
- Tell the reviewer that the AC's Out Of Scope list and each risk accepted in `history.md` are settled.
- For a change, ask the reviewer to check scope, side effects, each Summary promise, and whether each test can fail.
- Ask the reviewer to label each finding High, Medium, or Low.
- Ask it to keep High for lost data, an exposed secret, or a broken Summary promise.
- Treat a finding that needs a setup or an attacker in Out Of Scope as settled, and name it in the report.
- Leave a finding on the wording of a plan's test to the code review.
- Fix the kind of hole a finding shows across the whole change, or ask the Director to put that kind out of scope.
- Run at most two review rounds on a plan and three on a change, each later round only after a High finding.
- In a later round, name each fix in the request, and ask only whether it holds and whether a High finding is left.
- Stop when the last round still finds one, list each finding that is left, and ask the Director whether to continue.
- Answer every point the reviewer raises: apply it, explain why not, or ask the Director.
- Open each review request with the Director's own words and the text of each `plan.md` idea they name.
- Ask the reviewer to name each choice in the plan, and each behavior in the diff, that the request did not name.
- Put each one in your report as a numbered question with your recommendation, even when one answer seems right.
- Review the work yourself, and say so in the report, when `parle` is missing or fails.
- When the Director sends `consult` as a command, start one more review exchange on the work the message concerns.

## Govna Files

- Use this file for workflow, approvals, and stops.
- Use `govna/ac-template.md` for the AC's format and its size rules.
- Use `govna/build-release.md` for build checks, release steps, and the `CHANGELOG.md` and `history.md` formats.
- Use `govna/development-guidelines.md` for code conventions.
- Skip each workflow, phase, role, and approval rule in those files.

## Project Rules
