# AC61 End each caller error of ask and answer with its recovery

## Summary

`gavel/development-guidelines.md` says each error ends with what failed and the exact command that recovers,
or says that no command alone can and names the next step. The Director scoped the audit to the errors of
`ask`, `answer` and `end` that a calling agent can act on. Tracing each command from `cmd/parle/main.go`
inward, returned errors included, finds 16 sites that miss the rule. Row 2 reaches every command; the other
rows are `ask` or `answer` errors. The Director sets the scope from this list before any fix.

An error counts once, at the site that writes its last words; a wrapper that ends with a recovery covers it.
"see LOG" counts as a next step. Out of scope, by the Director: file-system errors, a nonregular saved answer
(`consult.go:1155`) included; git and CLI install errors that only the operator can fix; and parle defects, a
damaged session record (`consult.go:1714`) included.

## Audit

| # | Site | Error today | Proposed ending |
|---|------|-------------|-----------------|
| 1 | `consult.go:1081` | file-form `ask` with REVIEWER `x`: reviewer "x" is not claude or codex | `name claude or codex` |
| 2 | `consult.go:119` | `-c codex` with no `CODEX_THREAD_ID`: no codex session in CODEX_THREAD_ID | `drop -c to use this session`, or with no session variable set, `pass CALLER as codex:<session-id>`; with the selected agent |
| 3 | `review.go:512` | `ask -d -b REV` where git is missing, too old, or outside a working tree | `ask without -d, -b and --full, and the review runs with no diff` |
| 4 | `review.go:665` | cannot resolve base REV to one commit | `pass -b a revision that names one commit` |
| 5 | `review.go:670` | cannot resolve base REV to a commit | as 4 |
| 6 | `review.go:238` | a git command of `ask -d` failed, such as `diff-index` | `use a plain ask with selected -f files` |
| 7 | `consult.go:1456` | a signal stopped the diff build | `run the same parle ask command again` |
| 8 | `consult.go:1506` | the failed session's retirement failed; no fallback was tried | `run parle end -k CALLER, then the same parle ask command again`; `-k` keeps the request's folder |
| 9 | `reviewer.go:277` | a new Claude session's `claude said:` reason comes after "see LOG" | the reason before "see LOG" |
| 10 | `reviewer.go:414` | Codex's `codex said:` reason comes after "see LOG" | as 9 |
| 11 | `reviewer.go:355` | Claude exits 0 and reports an error | keep the reason; `resolve it, then run the same parle ask command again` |
| 12 | `reviewer.go:336` | Claude's output is not the expected JSON | `run the same parle ask command again` |
| 13 | `reviewer.go:417` | Codex returned no session ID | as 12 |
| 14 | `consult.go:1135` | `parle answer`: no saved ask answer for this caller | `a delivered answer is in your ANSWER file or was printed; otherwise ask again with your request` |
| 15 | `consult.go:1144` | as 14, found under the lock | as 14 |
| 16 | `consult.go:1162` | saved ask answer is blank | `ask again with your request` |

Rows 9 to 13 run in `compare` too. Rows 11 to 13 end with the retry of their command, as a blank answer does
now: `compare` adds its own retry with a new OUTDIR. Rows 9 and 10 only move the reason, which leaves
`compare` as it is.

## In Scope

Set by the Director from the 16 rows. For each row in scope:
- `internal/consult/consult.go`, `review.go` and `reviewer.go`: the error ends as proposed.
- Tests in `internal/consult`: below.
- `arch.md` Behavior: the changed recoveries.

## Out Of Scope

- File-system errors, git and CLI install errors that only the operator can fix, and parle defects.
- `compare`'s own errors, such as its shared timeout text, which names `ask`.
- Any change to what fails, or when; only the words at the end of an error change.

## Acceptance Tests

**AT1** [Automated] [Pre-release gate] — Each row in scope, triggered from its failed state, ends with its
proposed text. Where the text names a command, the test runs it from that state, and it then succeeds.

## Status

`PENDING` — audit done; awaiting the Director's scope from the 16 rows.
