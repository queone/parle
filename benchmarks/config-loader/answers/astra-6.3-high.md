Two rule violations and three test gaps.

1. Medium - `internal/consult/settings.go:30`. With `XDG_CONFIG_HOME=/a/link/..`
   and `link` pointing to `/b/c`, `filepath.Join` selects `/a/parle/config.json`.
   The filesystem resolves the configured path to `/b/parle/config.json`.
   `parle` can silently use the wrong pins, contrary to `arch.md:432`.

2. Medium - `internal/consult/consult.go:1023,1871`. If the stored model becomes
   unreadable, `readTrim` returns an empty string. A resumed ask loses its model
   pin and records an empty `requested_model`, contrary to `arch.md:437,557`.

3. Low - `internal/consult/settings_test.go:173`. The duplicate-key test repeats
   `model` only. Neither test file catches acceptance of two top-level `codex`
   objects, which could silently replace one reviewer's settings.

4. Low - `internal/consult/settings_test.go:190`. No test covers a regular file
   that passes `os.Stat` but fails `os.ReadFile` with permission denied.
   Silently using defaults on that failure would escape both suites.

5. Low - `cmd/parle/main_test.go:1776,1780`. Both environment override cases use
   `high`. An implementation that maps every valid `PARLE_EFFORT` override to
   `high` would pass. Neither suite tests `medium` from the file either.

I reviewed the six copies without running builds or tests. The reviewer CLI
argument builders were absent, so I could not independently verify the final
arguments or provider behavior.