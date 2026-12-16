# AC48 Send only the edits since the last reviewed tree in a later `ask -d`

## Summary

Today each `parle ask -d` sends the whole diff against the last commit or `-b REV`, so a later review round
re-sends work the reviewer already passed. After this change, a later `ask -d` in the same session sends only
the diff since the tree that the last delivered `ask -d` reviewed. A delivered ask is one whose answer reached
stdout or ANSWER. A new `--full` flag sends the whole diff, as today.

## In Scope

- `internal/consult/review.go`:
  - Each `ask -d` that compares a working tree writes a git tree object for what it reviewed, also when the
    tree is clean and no diff is attached. The tree is the base tree, with each file version that the ask read
    from disk, and without each file whose removal it reviewed.
  - A file that the ask left out keeps its base version, so the next round names it again. Where a left-out
    path and a reviewed path cannot share one tree, such as a file replaced by a folder, the reviewed path wins.
  - Writing the tree adds objects to the repository's object store only. It changes no index, ref, or stash.
  - When the session holds a saved tree and the ask has neither `--full` nor `-b`, that tree is the base.
    The header and stderr name the base as the tree that the last `ask -d` reviewed, with its id.
  - The diff then holds every edit since that tree, in any file, with the same limits and left-out rules.
  - When such an ask cannot read the saved tree, or the tree belongs to another working tree, the ask stops
    before any reviewer starts and before it counts. The error names `--full`. An ask with `--full` or `-b`
    never reads the saved tree.
- `internal/consult/consult.go`:
  - New state file `reviewed-tree` in the caller's state folder, with the working tree's top folder and the
    tree id. parle writes it once the answer is delivered, as it does for the memory list.
  - A session without the file, such as one started by an older parle, gets the full diff. `parle end`
    removes the file with the rest of the session.
  - `--full` without `-d` is refused, like `-b` without `-d`.
  - The test and behavior questions stay on every ask that attaches a diff.
- `cmd/parle/main.go`: the `--full` flag, the help text, and the guide. The guide says: the first `ask -d`
  sends the whole change; each later `ask -d` sends only the edits since the last reviewed tree; use
  `ask -d --full`, or `-b REV`, when the reviewer must see the whole change again.
- `README.md` option table and `arch.md` Diffs section: the same behavior, and the note under Out Of Scope.

## Out Of Scope

- `parle compare`, and a way to pick an older reviewed tree than the last one.
- Removing the tree objects. They stay loose in `.git/objects`, unmasked, until `git gc` prunes them. No ref
  names them. A file's bytes can so outlive the session, and the file itself when the caller deletes it.
- A `git gc` that prunes the saved tree between rounds. The ask then stops and names `--full`.
- A caller who edits files while the reviewer reads. The saved tree holds what the diff read, not later edits.

## Open Questions

1. Should `-b REV` alone, in a later round, give the full diff against `REV`? Recommended: yes (AT4).
2. Should the flag be `--full` with no short form? Recommended: yes. `-f` is taken.
3. Should a saved tree that cannot be read stop the ask, instead of a silent full diff? Recommended: stop (AT6).
4. May unmasked file bytes stay in `.git/objects` until `git gc`, as Out Of Scope says? Recommended: yes.

## Acceptance Tests

**AT1** [Automated] [Pre-release gate] — In one session, the first `ask -d` sends a change to `a.go`. The caller
then edits `b.go` and reverts one line of `a.go`. The second `ask -d` diff holds only those two edits, and the
header names the reviewed tree as base.

**AT2** [Automated] [Pre-release gate] — After a delivered `ask -d` in a repository with staged, unstaged, and
untracked files, the index file's bytes, `git for-each-ref`, and `git stash list` are the same as before.

**AT3** [Automated] [Pre-release gate] — `ask -d --full` in a later round sends the same diff as a first
`ask -d`, against the last commit. `--full` without `-d` is refused before any reviewer starts.

**AT4** [Automated] [Pre-release gate] — `ask -d -b REV` in a later round sends the full diff against `REV`,
with and without `--full`.

**AT5** [Automated] [Pre-release gate] — When the reviewer fails on the second `ask -d`, the third `ask -d`
still diffs against the tree of the first. A plain `ask` between rounds leaves the saved tree as it is.

**AT6** [Automated] [Pre-release gate] — With the saved tree's object removed, or with the second `ask -d` run
in another repository, the ask exits non-zero, names `--full`, starts no reviewer, and counts no ask.

**AT7** [Automated] [Pre-release gate] — A file above 10 MiB that the first `ask -d` left out, unchanged since,
is named as left out by the second `ask -d` too. A file that the first ask saw removed, and a small file in a
folder that replaced a left-out file, are absent from the second diff.

**AT8** [Automated] [Pre-release gate] — The request of a later `ask -d` with a diff ends with the test and
behavior questions. After `parle end`, the next `ask -d` sends the full diff.

**AT9** [Automated] [Pre-release gate] — The help, the guide, and `README.md` name `--full`, and the guide says
which form each round uses.

**AT10** [Automated] [Pre-release gate] — After a delivered `ask -d` of an edit, the caller reverts the edit.
A delivered `ask -d --full` then attaches no diff, and the next `ask -d` attaches none either.

## Status

`PENDING` — awaiting user authorization to begin implementation.
