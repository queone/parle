# AC19 parle ask -d tells the caller which agent memory files are new or changed

## Summary

When `parle ask -d` runs, parle lists the caller's agent memory files that are new or changed, by name, on
stderr, and tells the caller to name each one in its report to its user.
The memory report sends nothing to the reviewer.
This plan builds on `govna/ac18-review-form.md`, which adds `ask -d`.

## In Scope

- New `internal/consult/memory.go`: finds the memory folders of the caller's own agent type, hashes their
  files, and keeps the record.
- `internal/consult/consult.go`: `ask -d` prints the memory lines and updates the record, and `retireState`
  keeps the exchange's copy of the record on a fallback.
- State: new `memory.json` in the state folder, mode `0600`, with `"version": 1`. No migration is needed.
  It maps each memory folder to its files, and each file to its SHA-256 hash, and lasts across exchanges.
  Each exchange keeps its own copy in the caller's state folder, from its first counted `ask -d` to `parle end`.
  A file is new or changed when that copy has no entry for it, or holds another hash.
  parle updates the record, never the copy, after an `ask -d` that delivered its answer.
- `cmd/parle/main.go`: the guide's review section says that stderr lists new or changed memory files, and
  that the caller names each one in its report to its user. The help's note for `-d` says that it reads the
  caller's agent memory files to hash them, and writes `memory.json`.
- `README.md` and `arch.md`: each says where parle looks for each agent's memory, what "new or changed"
  means, that the report goes to the caller only, and where the record lives.
- Tests: new `internal/consult/memory_test.go`, and new cases in `cmd/parle/main_test.go`.
  The word check is the one that `govna/ac18-review-form.md` names.

## Out Of Scope

- A memory report from `compare`, `end`, `sweep`, or an `ask` without `-d`.
- A rule that keeps a memory file out of the diff or out of `-f`.
- Reading Claude's `autoMemoryDirectory` setting, or a parle setting that names the memory folder.
- A check that the caller's report names the files.
- `AGENTS.md`, the files under `govna/`, and `build.sh`.
- Following a change to an agent's layout; the rules come from Claude Code 2.1.341 and from Codex's own notes.
- Finding where a Claude session started outside git; parle uses the current directory.
- Telling which project a Codex memory belongs to; Codex keeps its stores for a Codex home, not for a project.
- Telling whether an agent's memory is turned on; a folder that exists does not show it.
- Listing a removed memory file.
- Checking the files past the scan limits; the same files stay unchecked on every run.
- A per-entry revision in the record; an older scan can win a near-tie, and a later exchange lists the file again.
- Cleanup of the record, apart from the entries of files that are gone.

## Acceptance Tests

**AT1** [Automated] [Pre-release gate] — The first `ask -d` of a Claude caller with two memory files prints, on
stderr and after parle's other lines, one line that gives the count and the folder and says
`name each one in your report to your user`, then one line for each file, named by its path below the folder.
A name with a control character is printed quoted. No line holds file content.
`memory.json` then has mode `0600`, version 1, and both hashes, and the exchange's copy has mode `0600`.

**AT2** [Automated] [Pre-release gate] — After `end`, a new exchange's `ask -d` with no memory change prints one
line that says no file is new or changed and names the folder. A file with changed bytes is then listed,
and so is a new file. A file rewritten with the same bytes and a new modified time is not listed.
A file is removed, an `ask -d` succeeds without it, and the file is made again with the same bytes:
the next exchange lists it as new.

**AT3** [Automated] [Pre-release gate] — A second `ask -d` in the same exchange lists the files that the first
one listed, with no memory change between them. With 60 memory files, the lines name all 60.

**AT4** [Automated] [Pre-release gate] — With an existing record, an `ask -d` whose reviewer fails lists the
changed files and leaves `memory.json` with the same bytes; the error line comes after the memory lines.
The same holds for an `ask -d` whose ANSWER cannot be written after the reviewer answered.
The next `ask -d` lists the files again. An `ask -d` refused by the exchange limit prints its limit line and
no memory line. One whose command line is refused, and one that finds the caller's lock held by another
parle call, each print their own error of today and no memory line.

**AT5** [Automated] [Pre-release gate] — Two callers share one memory folder. Caller A's first `ask -d` lists
file X and succeeds. Caller B's first one then lists nothing. X changes, and B's next one lists X and
succeeds. A's second one, in its same exchange, still lists X, though the record now holds X's new hash.
In a unit test, A and B both read the record, B records a newer hash for X, and A's update then leaves B's
hash for X, sets A's hash for file Y, and does not remove X when A's scan saw X as gone.
An `ask -d` that fails before it is counted leaves no copy, and `end` and `sweep 0` then succeed for that
caller. A fallback keeps the copy: the next `ask -d` in the exchange lists the same files.

**AT6** [Automated] [Pre-release gate] — A Claude caller's folder is `<config>/projects/<project>/memory`.
`<config>` is `$CLAUDE_CONFIG_DIR`, else `~/.claude`. `<project>` is `$CLAUDE_CODE_PROJECT_DIR_NAME` when that
and `$CLAUDE_CONFIG_DIR` are both set. Else it is the path of the repository's main working tree, also from
a linked worktree, or the current directory outside git, with each character that is not a letter or a
digit replaced by `-`. A missing folder gets one line that says so, names the folder, and says that the
agent's memory may be off or kept elsewhere. A folder with mode `000` gets one line with the folder and the
error. A path longer than 200 characters, and a `$CLAUDE_CODE_PROJECT_DIR_NAME` that is not one plain folder
name, such as `../x`, each get one line that says parle cannot derive the folder.

**AT7** [Automated] [Pre-release gate] — A Codex caller's folders are `<home>/memories` and `<home>/memories_v2`,
where `<home>` is `$CODEX_HOME`, else `~/.codex`. In each, parle lists only `MEMORY.md`, `memory_summary.md`,
and the files below `skills`. With those three, `raw_memories.md`, `other.md`, and `.git/config` in the first,
and `memory_summary.md` in the second, the lines name the three in the first and the one in the second,
and no other file. Each line says that the store is shared by every project that
uses that Codex home. With one folder missing, the lines cover the other; with both missing, one line says so.
A Claude caller gets no Codex line, and a Codex caller no Claude line.

**AT8** [Automated] [Pre-release gate] — After an `ask -d` that called the reviewer once, with memory files
outside the working tree, no `.stdin` file, no scratch file, and no `exchanges.jsonl` line holds a memory
file's name, path, hash, or content.

**AT9** [Automated] [Pre-release gate] — Below a Claude folder, and below `skills` in a Codex folder, parle lists
regular files at any depth, and skips every other entry and every folder whose name starts with a dot.
A symlink in the memory folder to a file outside it is not listed,
and a hook shows that parle opened no file outside the folder. A memory folder that is itself a symlink,
and one below a `projects` or `<project>` that is a symlink, are each reported as not checked, with no file
opened. With 1001 files, and again with files that pass 10 MiB in total, one line says that parle checked
only part of the folder, and a hook shows that parle read names in sorted order and opened no file past
the limit. A file with mode `000` among readable ones gets one line that says parle could not read 1 entry
and checked only part of the folder. After each such partial scan, the record keeps the entry of every file
that parle did not check.

**AT10** [Automated] [Pre-release gate] — With a `memory.json` that is not valid JSON, `ask -d` lists every
file, prints one line that says the record was unreadable, and then writes a valid record.
When parle cannot write the record after a delivered answer, the `ask` still exits 0, and one line says so.
An `end`, and a `sweep 0` that prints that it retired a session, each remove the exchange's copy and leave
`memory.json` with the same bytes.

**AT11** [Automated] [Pre-release gate] — With an existing record, a successful `ask` without `-d` and a
successful `compare` print no memory line and leave `memory.json` with the same bytes.
Without a record, they create none.

**AT12** [Automated] [Pre-release gate] — The guide, the help, `README.md`, and `arch.md` each hold every item
that In Scope lists for them. Each new stderr line passes the word check.

**AT13** [Manual] [Pre-release gate] — From a Claude session in this repository, with default memory settings
and a fresh `PARLE_STATE`, the first `parle ask -d` names the folder that the session's own memory
instructions name, and each file in it.

**AT14** [Manual] [Pre-release gate] — From a Codex session with memories turned on, `parle ask -d` names the
store under `$CODEX_HOME` and each file in it that AT7 allows.

## Status

`PENDING` — awaiting user authorization to begin implementation.

Decided by the user:

- This plan stays apart from `govna/ac18-review-form.md`, and is built after it.
- A Codex caller gets the shared store's files listed, labeled as shared.
- A memory file may reach the reviewer through the diff, when it sits in the working tree and git does not
  ignore it, and through `-f`.

Open before approval: cut each test to three lines, a rule that is newer than this draft.
