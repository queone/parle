One path lookup can break `arch.md`. I found three test gaps.

1. Medium - `internal/consult/settings.go:30`. `filepath.Join` cleans `..` before
   the OS resolves symlinks. If `XDG_CONFIG_HOME` is `/a/link/../cfg` and
   `/a/link` points to `/b/sub`, `parle` reads `/a/cfg` instead of `/b/cfg`.
   It can silently use the wrong pins. This breaks `arch.md:432`.
2. Low - `internal/consult/settings.go:72`. No test repeats a top-level reviewer
   key. A regression accepting two `codex` objects could silently discard pins.
   The duplicate-key test covers only `model`.
3. Low - `internal/consult/settings.go:50`. No test makes `os.ReadFile` fail on
   an existing regular file. A regression ignoring permission errors could
   silently select defaults. The unreadable cases fail before the read.
4. Low - `internal/consult/settings.go:79,87`. No test supplies several invalid
   keys together. Removing either sort could make the first reported fault
   vary between runs.

I reviewed the six supplied copies without running builds or tests. I could not
check the installed release, actual filesystem behavior, or reviewer CLI calls.