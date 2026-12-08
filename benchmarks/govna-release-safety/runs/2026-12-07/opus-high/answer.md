## Findings

**F1 and F2 are resolved with no regressions.** I found two new Low findings. Both can be fixed in the implementation; neither needs a Director decision.

**F3 [Low] — `_release_temp_root` can miss a repository-local `TMPDIR` that differs only in letter case (macOS)**
- **Evidence:** `internal/canon/assets/build-scan/release-core.sh:284-289`.
  - The worktree path comes from `git rev-parse --show-toplevel` (line 284), which uses the on-disk letter case.
  - The `TMPDIR` path comes from Bash's `cd "$candidate" && pwd -P` (line 287). Bash's built-in `pwd -P` resolves symlinks but keeps the case the user typed.
  - Line 289 then compares the two as plain strings.
- **Effect:** on macOS's default case-insensitive disk, suppose `TMPDIR=<home>/Code/govna/tmp` while Git reports `<home>/code/govna`. The temp folder is accepted as external even though it is inside the worktree. That is the same failure as F1: candidate and prep index files and expected files go into the worktree.
  - If the folder isn't ignored, this usually fails safe, but confusingly. Release refuses with "candidate tree changed after approval", and prep refuses with "resulting paths differ…".
  - If the folder is git-ignored, it does no harm.
  - Rust's existing `_path_is_within` check, used for the Cargo target, has the same weakness. It predates this AC.
- **Fix:** check containment by file identity instead of string prefix. Walk up from `$resolved` and test each parent with `[ "$d" -ef "$worktree" ]`, keeping the current prefix check as well. Add a case-variant `TMPDIR` case to `TestPrepAndReleaseKeepTemporaryStateOutsideWorktree` (macOS only).
- **Caveat:** I reasoned about Bash's `pwd -P` and macOS `getcwd` case handling from their known behaviour. I did not reproduce it here, per the read-only scope.

**F4 [Low] — The F1 test's "outside the worktree" assertion can't fail on macOS**
- **Evidence:** `internal/buildtest/release_core_test.go:126-130`, and the same pattern at `:178-181`.
  - `dir` comes from `t.TempDir()`, so it is the unresolved `/var/folders/...` path.
  - The logged temp folders are fully resolved by `pwd -P` in `_release_temp_root`, so they start with `/private/...`.
  - `filepath.Rel(dir, "/private/var/folders/…/local-tmp/govna-prep.X")` returns `../../…`, so even a folder inside the worktree counts as "external". The removal and "local-tmp is empty" checks don't help, because successful cleanup removes in-worktree folders too.
- **Effect:** the assertion described in the F1 resolution ("verifies they are external") does nothing on macOS. Regressions are still caught another way:
  - Line 92 checks the shared function directly.
  - A temp folder inside the worktree breaks the snapshot, so prep fails with "resulting paths differ…" (exit 24) and release fails its candidate recheck (exit 25).

  So this is a weak test, not a hidden bug.
- **Fix:** resolve both sides before `filepath.Rel`: use `filepath.EvalSymlinks(dir)`, and `EvalSymlinks(filepath.Dir(owned))` joined with `filepath.Base(owned)`. Or log `$(cd "$(dirname "$created")" && pwd -P)/…` in the `mktemp` wrapper and compare against the resolved `dir`.

## F1 / F2 status

- **F1 — resolved.**
  - `_release_temp_root` is used by `_release_core_main` (`release-core.sh:301`) and `_prep_owned_open` (`:346`).
  - Go's `rel_run` and `prep_run` use it in both the template (`go/build.sh.tmpl:1045`, `:1283`) and root `build.sh` (`:1081`, `:1319`).
  - Rust's validation-token manifests use it too (`rust/build.sh.tmpl:841`).
  - Every wrapper exports the resolved folder as `TMPDIR` for its child processes. Rust, Swift, Terraform and DOC scope it with `local TMPDIR`; Go does the same in `rel_run` and `prep_run`.
  - Existing callers of `_tmp_root` and `${TMPDIR:-/tmp}` (Go `prep-bump`/`prep-readme`, Rust `cargo-version`, Terraform `prep-bump`) now get the external folder.
  - Residual gaps: only F3 and F4 above.
- **F2 — resolved.**
  - I traced each mutation in `release_core_test.go:19-23` through the real code:
    - The `GIT_INDEX_FILE` filter keeps the staged-tree mutation out of `_capture_worktree_tree`.
    - The `$1` matches hit only `_run_git`'s add, commit and tag calls.
  - Each one reaches its own guard (`release-core.sh:257`, `:135`, `:139`, `:143`, `:271`). With that guard removed, the case would reach `git push` and trip the `UNEXPECTED PUSH` check or the remote-refs check, which satisfies AT10.
  - The parity bindings (`build_test.go:171-175`) name these regressions.
  - Minor note, not a defect: binding 171's claim covers the staged check, but its implementation token `_verify_release_commit` only contains the committed-tree check. The regression test still guards the staged check.

## Other items checked (no issues)

- Root `build.sh` wrappers match the Go template.
- The `history.md` v0.90.0 line now reads "whose `terraform init` can write…".
- The Terraform comment at `terraform/build.sh.tmpl:368` is corrected.
- Optional lockfile patterns are passed correctly (`Cargo.lock`; `.terraform.lock.hcl` and `*/.terraform.lock.hcl`).
- Canon version is v0.128.0 in `canon.go`, `metadata.txt` and `canon-baseline.txt`.
- Spec claims are present in `canon-spec.md` at lines 323, 327, 330, 448 and 461.
- When Terraform or DOC prep is refused, the temp folder is left to the EXIT trap. F4 already covers that cleanup, so I treated it as settled.

All settled decisions above stay as they are. I ran no builds or tests, and I didn't edit any files.
