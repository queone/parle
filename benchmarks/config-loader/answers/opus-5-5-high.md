I found no High findings. The precedence rules match arch.md: `-m`/`-o`/`-t`, then the file, then the built-in default for the model, and `PARLE_EFFORT`, then the file, then `high` for effort. That holds in `settings.go:119-136` and `consult.go:1869-1882`, and a resumed session keeps its stored model. The tests check every fault that arch.md:438-441 lists. I checked that only ask and compare read the file (`main.go:313`, `main.go:627-634`), as you said. What's left is one silent-ignore gap, two arch.md text problems and some untested behaviour.

## Findings

**1. Low: a broken folder link above the file silently drops the user's pinning.** `settings.go:52-56`
- **Trigger:** `~/.config/parle` or `$XDG_CONFIG_HOME` is a symlink to a folder that no longer exists, for example a moved dotfiles checkout. arch.md:263 says `macfit` restores config files, so this setup is realistic.
- **Why it happens:** `os.Stat` returns ENOENT. `os.Lstat` also follows every folder in the path, so it returns ENOENT too, and `LoadReviewers` returns `nil, nil`.
- **Effect:** every ask uses the built-in model and effort, and nothing says the file was skipped. A broken link at `config.json` itself stops parle with exit 1. So the loader's own promise at `settings.go:36-37` breaks: "so a typo never leaves a setting silently unused".
- **Why only Low:** the stderr line still shows the requested model.
- **Tests:** none.

**2. Low (text): arch.md overstates what a repository can't do.** arch.md:433-434: "No repository file and no other setting names one, so a repository cannot weaken its own reviewer."
- **Why:** `ConfigPath` (`settings.go:26-27`) accepts any absolute `$XDG_CONFIG_HOME`, and that variable is itself a setting that names the file's folder. `PARLE_EFFORT` also overrides the file's effort (`settings.go:120-122`).
- **Effect:** a repository that shapes the agent's environment (for example a direnv `.envrc`) can set an absolute `XDG_CONFIG_HOME` into the repo, or simply `PARLE_EFFORT=low`. The relative-path guard only stops the working folder from supplying the file. The `PARLE_EFFORT` route predates this change, but the "cannot weaken" sentence is new.

**3. Low (text): arch.md doesn't say that a relative HOME skips the file.** `settings.go:39-41`
- **Trigger:** `HOME` is relative and `XDG_CONFIG_HOME` is unset, so `ConfigPath` gives a relative path.
- **Effect:** the loader quietly sets nothing. arch.md:432 says the file is `~/.config/parle/config.json`, and arch.md:441 lists only "A missing file sets nothing". Only the code comment and a test (`main_test.go:1880`) describe this case, so the arch.md section is incomplete about when the file is ignored.

**4. Low: loader behaviours that no test covers.**
- **A config file that is a symlink to a real file.** It works today because `os.Stat` follows the link (`settings.go:43`). If someone switches to `os.Lstat` to close the named-pipe race, every symlinked config, which is the `macfit` case, would start failing. No test would notice.
- **A file with mode 000 (permission denied).** Only a dangling link, a pipe and a folder are tested (`settings_test.go:190`, `main_test.go:1815`).
- **A repeated top-level key**, such as `{"codex":{},"codex":{}}`. Only a repeated nested key is tested (`settings_test.go:173`). Both rely on the decoder's duplicate-name default.
- **Invalid UTF-8**, which json/v2 rejects by default.
- **Spaces around effort.** The model is trimmed (`settings.go:103-110`) but effort isn't (`settings.go:97`). So `" gpt "` is accepted and `" high "` is refused. arch.md allows this, but no test fixes either behaviour in place.

**5. Low (pre-existing): a bad `PARLE_EFFORT` or `PARLE_ASKS` still blocks cleanup.** `main.go:618-625`
- `config()` checks `EffortFrom` and `AsksFrom` for every command, including `end`, `answer` and `sweep`.
- arch.md:442 keeps cleanup safe only from a bad config file. Now that effort can also live in the file, an invalid `PARLE_EFFORT` still makes `parle end` exit 1.
- arch.md doesn't forbid this, and this change didn't introduce it.

## What I did not check

- **`encoding/json/v2` as an import (`settings.go:4`).** I don't have `go.mod` or the toolchain version. If that Go release still needs `GOEXPERIMENT=jsonv2`, a plain `go install` of the release would fail to build, so this is worth confirming first.
- **The CLI argument code.** It isn't in the shared files, so I relied on `sentSettings` in the tests to confirm that the file's model and effort reach the CLI.
- **README.md "Settings".** Not shared, so I could only see what `TestHelpAndReadmeDescribeTheConfigFile` expects of it.
- **Error wording on a resume.** After a first call fails on a misspelled model from the config file, I couldn't check whether the next error mentions `parle end -k`.
- **Nothing was run.** I didn't build or run anything, so every json/v2 default I cite is from memory, not observed.