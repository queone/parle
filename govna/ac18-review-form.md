# AC18 parle ask -d attaches the working tree's diff, with a plan and default questions

## Summary

`parle ask -d` attaches the diff of the whole working tree itself, takes a plan file with `-p`, and adds a
default set of questions, so the reviewer sees the work whatever the caller writes.
The guide's report rule and the reminder line also change, for every `ask`.
Part 1 is `ask -d`, and Part 2 is the guide, the help, and the docs.
This plan builds on `govna/ac20-review-rules.md`, which adds the review rules to every header.

## In Scope

### Part 1: `ask -d`

- `cmd/parle/main.go`: `ask` takes `-d, --diff`, `-p, --plan PATH`, and `-b, --base REV`:
  `parle ask -d [-p PLAN] [-b REV] [-m MODEL] [-f PATH]... [CALLER] [REVIEWER] [REQUEST ANSWER]`.
  The request, the other arguments, and the exchange rules stay those of `ask`.
- New `internal/consult/review.go`: builds `review/changes.diff` from git and the files on disk.
- `internal/consult/consult.go`: with `-d`, `ask` stages the diff and the plan, and the header names what
  parle built and holds the default questions.

The default questions start with this line:
`Default questions. Answer each one, then answer the request below. They add to it and do not limit your review:`

With a plan:

```text
1. Does the change stay inside the plan's scope?
2. What side effects does the change have?
3. Does the change keep each promise the plan makes?
4. Can each test fail without the change it proves?
Where the planned work is not in the diff yet, in part or in whole, answer these four for the plan itself:
its scope, the side effects of what it plans, its promises, and its planned tests.
5. Does the plan cover what was asked of it, in the request below or in a shared file, and nothing more?
6. Does each promise in the plan have work in scope and a test that proves it?
```

Without a plan:

```text
1. What side effects does the work have?
2. Can each test fail without the change it proves?
The caller named no plan, so say that you could not check the work against a plan's scope and promises.
```

### Part 2: guide, help, and docs

- `cmd/parle/main.go`: the help lists the `-d`, `-p`, and `-b` rows and two `ask -d` examples, and its note
  on the scratch folder names the plan and the diff.
- The guide gains a section on reviewing a change or a plan. It says:
  - use `ask -d` for a change or a plan, and plain `ask` for any other question;
  - parle attaches the diff, and the caller picks no changed file;
  - the diff holds each new file that git does not ignore, apart from the entries that stderr names as
    left out, and can reach a second provider on a fallback;
  - name the plan with `-p`, and run `ask -d -p PLAN` before any code exists;
  - the default questions, and that the request and `-f` add to them;
  - ignored files are left out, so name one with `-f` when the reviewer needs it;
  - `-b REV` covers a change that spans commits.
- The guide's report rule and the `reminder` line that parle prints after each answer ask for each finding
  and what the caller did with it: applied, declined with the reason, or left for the user.
  Today they ask for every unresolved finding.
- `README.md`: Usage gains the `ask -d` forms. Reviewer Controls names the `review/changes.diff` copy.
  Codex Rules says that its `ask` rule also allows `ask -d`, which sends new
  files that git does not ignore.
- `arch.md`: Major Components and Data And Control Flow gain the review package.
  Architecture Notes says parle owns the default questions.
- Tests: `internal/consult/consult_test.go`, new `internal/consult/review_test.go`, and
  `cmd/parle/main_test.go`. The word check is the tests' `frameworkWord` pattern, with `\bACs?[0-9]*\b` added.

## Out Of Scope

- The review rules; see `govna/ac20-review-rules.md`. The memory report; see `govna/ac19-memory-report.md`.
- `AGENTS.md`, the files under `govna/`, and `build.sh`.
- `-d` on `compare`, and an `ask -d` with no request.
- Whole copies of changed files in the package; the caller adds one with `-f`.
- A mode that prints the package and sends nothing.
- A change to the masker's rules, to `exchanges.jsonl`, or to a reviewer's flags, profile, or read limits.
- A secret filter beyond the masker's nine kinds; git's ignore rules are not one.
- A view of what is staged; the diff is the net change from the base to the files on disk.
- A change in a submodule or to its commit, or in a path that git skips: assume-unchanged, skip-worktree, sparse.
- Hiding the extra differences that line-ending conversion or a clean filter adds; parle compares stored bytes.
- A test of a repository that lacks some of its objects.
- Stopping git from renewing the modified time of a split index's shared file on each read.
- Keeping parle's own files out of a state or temp folder inside the working tree; parle only sends none of them.
- Masking file paths in the diff, as with `-f` today.

## Acceptance Tests

**AT1** [Automated] [Pre-release gate] — A file-form `ask -d`, a stdin-form `ask -d`, and a fallback `ask -d`
each send a request that holds the review rules once before the first `---` line.

**AT2** [Automated] [Pre-release gate] — An `ask -d` runs with a working tree folder and a left-out entry whose
names each hold a line break and `---`. The header's first `---` line is the real one, with each name in
Go-quoted form.

**AT3** [Automated] [Pre-release gate] — A repository holds a changed tracked file, a deleted file, two
untracked files, and a new file whose staged bytes differ from its bytes on disk. It holds three ignored
files: one by `.gitignore`, one by `.git/info/exclude`, and one by the user's own excludes file.
`ask -d` runs in a subfolder with one `-f` file, and stages `review/changes.diff` as a shared copy beside
the `-f` copy. The diff holds a known removed line and a known added line of the changed file, each with its
marker and three lines of context, the lines on disk of each new file, and the removed lines of the deleted
file. It holds no staged-only line and no ignored file's sentinel.
Under `Built by parle, not chosen by the caller:`, the header names the diff, the working tree's top folder,
and the full hash of `HEAD` as the last commit. Before the reviewer starts, stderr says what parle attached,
with the base, the file count, and the size, and names both untracked files.

**AT4** [Automated] [Pre-release gate] — With `-d -p PLAN` and a code change, the plan is staged under the `-f`
rules: a GitHub token in it is masked, and a plan above 10 MiB is refused. The header marks the plan
`(the plan)` and holds the default-questions line and the whole with-plan block, and a new plan file is in
the diff too. When the first reviewer fails, a hook changes the plan and a tracked file, and the fallback
reviewer still gets the bytes of the first diff and plan.
On a clean tree, the same command exits 0 after one reviewer call and stages no diff. The header and stderr
then say `parle attached no diff:` and the reason: no tracked file differs from the base, which they name,
no untracked file exists, and parle did not check submodules or files that git is told to skip.
The header then does not hold the line that AT11 quotes.

**AT5** [Automated] [Pre-release gate] — With `-d`, a code change, and no plan, the header holds the two
questions and the no-plan line, and no plan question. The same holds on a clean tree with one `-f` file.
The line `No files were shared; review the request text only.` appears only when nothing at all is shared.

**AT6** [Automated] [Pre-release gate] — With `-d`, the caller's request follows `---`, masked as today, and
the default questions come before it. An `ask` without `-d` runs no git call, and its header holds no default
question and no `Built by parle` line.

**AT7** [Automated] [Pre-release gate] — Outside a git working tree, with no git on `PATH`, and with a git older
than 2.45, `ask -d -p PLAN` exits 0 after one reviewer call. The header and stderr say that parle attached
no diff and why, and the header holds the line that AT11 quotes. The same holds when git names a top folder
other than the nearest folder, at or above the current directory, that holds a `.git` entry.
The cases are a `core.worktree` setting that names another folder, and one that names the parent folder:
for the diff, parle reads no file outside the checkout.
When git fails inside a working tree for another reason, as with a damaged `.git/index`, `ask -d` exits 1
with git's error and no reviewer call. So does a git call that runs past 60 seconds, a limit the test lowers.
With a cancelled context, `ask -d` fails with no reviewer call.

**AT8** [Automated] [Pre-release gate] — In a repository with no commit, the diff holds the lines of each
staged file and each untracked file as added lines, and the header says that the base is the empty tree.

**AT9** [Automated] [Pre-release gate] — With `-b REV`, a change committed after REV is in the diff,
and the header gives REV's full hash and says that the caller chose it. A REV that names no commit, and one
that starts with `-`, each exit 1 with the REV named, before any reviewer call.
When the files on disk match REV and differ from `HEAD`, parle attaches no diff, and the reason names REV.

**AT10** [Automated] [Pre-release gate] — The diff masks each of these: a removed line that starts with a
GitHub token; a new file that holds a PEM private key; and an `aws_secret_access_key` value beside a changed
plain line. No dummy token and no line of a dummy key is in the diff, and the changed plain line is intact.
A path that git lists as changed, with no hunk because both masked copies are equal, is named in the header
as changed only inside masked values. The cases are a long tracked PEM key with one changed body line, and a
file whose only change is a token's value; neither shows a dummy token or key line.
With those two as the only changes, the header does not say that the tree matches the base.
The header and stderr list the masked counts under `review/changes.diff`.
The fake reviewer finds no dummy secret in its scratch folder. After the `ask`, no temp folder of parle's
remains, and no file in the state folder holds a dummy secret.

**AT11** [Automated] [Pre-release gate] — Two new text files of 6 MiB each make `ask -d` exit 1 before any
reviewer call. The error names the 10 MiB limit and tells the caller to commit, stash, or ignore other work.
No ask is counted, and no temp folder of parle's remains.
With the limit lowered by the test to the size of a known diff, as it would be sent, `ask -d` stages that
diff, and one more byte in a changed file makes it exit 1. Without the hook, the limit is the 10 MiB of `-f`.
A new file of exactly 10 MiB of zero bytes is in the diff as a binary file.
A file above 10 MiB, new or in the base, is named in the header and on stderr as left out, with the reason.
Beside a small changed file, the diff holds the small file, and the header also holds this line:
`parle did not attach all of the work. Say so in your answer, and name what you did not see.`
With the large file as the only change, the `ask` goes on with no diff, and the header holds that line and
does not say that no file differs. When the files that parle has read pass 100 MiB in total, a limit the
test lowers, `ask -d` exits 1 as for the diff limit, and a hook shows that parle opened no further file.

**AT12** [Automated] [Pre-release gate] — An untracked symlink to a named pipe that has no writer, and an
untracked nested repository, are named in the header and on stderr as left out, and `ask -d` finishes;
reading the pipe would hang it. The header then holds the line that AT11 quotes.
A folder that a hook swaps for a symlink to an outside folder, after git listed a file in it, yields no
byte of the outside file, and the header names the file as left out, with the line that AT11 quotes.
A file with a NUL byte in its first 8000 bytes appears as git's
`Binary files ... differ` line only. A renamed file shows its old path as removed and its new path as added.
A file name with a line break works. A tracked file whose only change is its executable bit shows that change.
With a temp volume that folds case, set by a test hook, `Foo` and `foo` yield one file and one left-out name,
with the line that AT11 quotes.
The state folder, `$TMPDIR`, and `/tmp` are left out whole when they sit in the working tree: with
`PARLE_STATE` and `TMPDIR` there and not ignored, no state file and no file below `TMPDIR` is in the diff.

**AT13** [Automated] [Pre-release gate] — With `PARLE_ASKS=1`, an `ask -d` after an `ask` exits 3 with the
exchange-limit line, and a hook shows that parle ran no git call. So does an `ask -d` after the exchange's
deadline. An `ask -d` whose git call is still running at the deadline exits 3 with no reviewer call and no
ask counted. In a fresh exchange, an `ask -d` after an `ask` resumes the same reviewer session.

**AT14** [Automated] [Pre-release gate] — The repository's git configuration names a file monitor, an external
diff program, a text converter, a clean filter, and a filter process, and each would create a marker file.
The two filters are separate drivers, and a changed file uses each. A dirty submodule's configuration
names a file monitor with its own marker. Inherited `GIT_CONFIG_COUNT` variables name an external diff
program with a marker, and an inherited `GIT_DIR` names another repository.
The user's own git configuration sets `diff.noprefix` and `color.diff=always`.
After an `ask -d`, no marker exists, the diff is of the caller's repository in git's default format,
the bytes and modified time of `.git/index` are unchanged, and `.git/objects` lists the same entries.
A unit test checks that each git call on the caller's repository sets `GIT_NO_LAZY_FETCH=1` and
`GIT_OPTIONAL_LOCKS=0`, and that no git call carries an inherited `GIT_` variable.

**AT15** [Automated] [Pre-release gate] — `ask -d` with the request on stdin, `ask -d REQUEST ANSWER`,
`ask -d codex REQUEST ANSWER`, and `ask -d claude:s1 codex REQUEST ANSWER` each exit 0 with the answer on
stdout or in ANSWER, from the named reviewer. `--diff`, `--plan`, and `--base` work as the short forms do.
An `ask -d` with no request fails as `ask` does today, with no reviewer call. A `-p` or `-b` without `-d`,
and a second `-p` or `-b`, each exit 2 with the usage line. `compare` refuses `-d`, `-p`, and `-b` as it
refuses any unknown option.

**AT16** [Automated] [Pre-release gate] — The help, the guide, `README.md`, and `arch.md` each hold every item
that Part 2 lists for them. No line of the four says that the reviewer's files are only the ones that the caller
names. The help, the guide, the header of each form, the default questions, and each new stderr line pass the
word check.

**AT17** [Automated] [Pre-release gate] — The guide, and the `reminder` line after an `ask` answer and an
`ask -d` answer, hold the new report rule and still hold the time sentence.

**AT18** [Automated] [Pre-release gate] — Every test that exists today for `ask`, `compare`, `end`, and `sweep`
passes with no edit other than the report-rule text it expects.

**AT19** [Manual] [Pre-release gate] — From a Claude session in this repository, with this change in the working
tree, `parle ask -d -p PLAN` gets an answer from a real Codex reviewer that cites a line of the staged diff.
The request claims one change that the diff does not hold, and the answer calls that claim unchecked.

**AT20** [Manual] [Pre-release gate] — From a Codex session with the built binary on `PATH` and the README's
rule of today loaded, `parle ask -d -p PLAN REQUEST ANSWER`, with literal arguments and a new ANSWER in a
`parle.*` folder, runs without a prompt and writes ANSWER.

## Status

`PENDING` — awaiting user authorization to begin implementation.

Decided by the user:

- The form is an option on `ask`, named `-d, --diff`, and the Codex rule of today covers it.
- The review rules are in `govna/ac20-review-rules.md`, built and released first.
  The memory report stays in `govna/ac19-memory-report.md`.
- The guide's report rule and the `reminder` change.
- The plan questions 5 and 6 stay.
- `ask -d` may send each new file that git does not ignore, with no choice by the caller.

Open before approval: cut each test to three lines, a rule that is newer than this draft.
The rules text no longer names the files that parle built, so the header's own part for them must say
to judge them first.
