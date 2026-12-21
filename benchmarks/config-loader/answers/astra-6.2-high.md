- Medium. `internal/consult/settings.go:43` follows symlinks. If the config path points
  into the repository, a checkout can change the next review's model or effort. That
  qualifies the claim that "a repository cannot weaken its own reviewer" (`arch.md:434`).
  `internal/consult/settings_test.go:186` covers a dangling link only.
- Medium. `cmd/parle/main.go:607` requires `HOME` before checking `XDG_CONFIG_HOME`.
  On macOS or Linux, an unset `HOME` makes `ask` and `compare` exit 1 even with valid,
  absolute config and state paths. The documented first choice is
  "`$XDG_CONFIG_HOME/parle/config.json`" (`arch.md:432`). Neither test file covers this.
- Low. `internal/consult/settings_test.go:173` tests a repeated `model` key only.
  The decoder at `internal/consult/settings.go:72` also rejects a repeated `codex` key.
  A regression that accepted the second reviewer object would pass both test files,
  despite the "repeated key" rule in `arch.md:439`.
- Low. `internal/consult/settings_test.go:190` covers a directory, pipe, and dangling
  link. None reaches `internal/consult/settings.go:50` as a regular file that fails to
  open. Silently using defaults after a permission error would pass both test files,
  despite the "unreadable file" rule in `arch.md:440`.

I checked the six supplied copies by inspection. I did not run builds, tests, or
reviewer CLIs, or compare the copies with the released binary.