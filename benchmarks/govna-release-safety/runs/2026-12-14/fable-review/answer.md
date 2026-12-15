**Verdict:** F1 and F2 are resolved in the implementation, with no regression found. Two Low findings remain: one on the strength of the F1 regression test, one on the retry screen. I ran nothing; everything below is from reading source.

The AC already records F3 and F4 as corrected findings (`govna/ac113-shared-release-core.md:65-67`), so I numbered the new ones F5 and F6 rather than reuse those identifiers.

## Findings

### F5 [Low] — The F1 regression test compares paths lexically, so it cannot see a leak through a symlink

- **Evidence:** `internal/buildtest/release_core_test.go:127-128` runs `filepath.Rel(dir, owned)` on unresolved paths, and the probe at `:92` compares against `$PWD`. `TestPrepRefusalCleansTemporaryState` has the same check at `:179`.
- **Symlink subtest, any platform:** `tmp` is `<other TempDir>/linked-tmp` (`:75`), which is lexically outside `dir`. If `_release_temp_root` lost its `pwd -P` (`release-core.sh:287`), state would land in `local-tmp` through the link, yet every logged path would still look external. The only other check is that `local-tmp` is empty at the end (`:135`), after cleanup has already run.
- **All three kinds on darwin:** `t.TempDir()` sits under `/var/folders/…`, a symlink to `/private/var/…`, and the fixtures do not resolve it (`changelog_test.go:134`). The script logs physical paths, so even if the worktree exclusion at `release-core.sh:289` were deleted, `Rel` would return a `..`-prefixed path and the test would pass.
- **Operational effect:** the test bound to the spec claim (`build_test.go:175`) does not, on the platform that produced the evidence, fail when the guard it names is removed. The resolver is caught indirectly by `TestRustBuildTokenStaysCurrentWithRepositoryLocalTMPDIR` and `TestGoReleaseKeepsCompilerTMPDIROutsideWorktree`. So today's behaviour is correct, but AT9's "outside the resolved worktree" is not proven by its own test.
- **Minimal correction (implementation-only, test code):**
  - Apply `filepath.EvalSymlinks` to `dir` before `Rel`.
  - Have the `mktemp` wrapper log `$(cd "$(dirname "$created")" && pwd -P)/$(basename "$created")`.
  - Compare against `$(pwd -P)` at `:92`.
  - Apply the same to `:179`.

### F6 [Low] — The retry screen shows an empty file list when the reused commit is the repository's first

- **Evidence:** `release-core.sh:192` runs `git diff-tree --no-commit-id --name-status -r HEAD`, which prints nothing for a root commit without `--root`.
- **Operational effect:** this happens when a first-commit release stops between the commit and the tag and is then rerun. The Director is asked to approve "reuse the displayed clean HEAD commit" under a blank `Retry commit files:` heading. The safety checks are unaffected.
- **Why it is new here:** the line is inherited from Go (base `go/build.sh.tmpl:1139`), and AC113 now carries it to Rust, Swift, Terraform and DOC. `TestReleaseCoreCandidateAndRetry` with `unborn=true` walks this path but asserts only the sequence line (`release_core_test.go:366`).
- **Minimal correction:** add `--root` at `release-core.sh:192` and assert that `notes.txt` appears in the unborn retry output.
- **Director-owned:** the one-token fix changes Go's release screen, which the AC puts out of scope. Fix it in AC113 or defer it.

## F1 — resolved

- **Resolver:** `_release_temp_root` (`release-core.sh:282-295`) physically resolves both the worktree and each candidate, skips any candidate equal to or under the worktree, and falls back to `/tmp` then `/var/tmp`.
- **Callers:** it is used by `_release_core_main` (`:301`), `_prep_owned_open` (`:346`), Go's `rel_run` and `prep_run` (`go/build.sh.tmpl:1045`, `:1283`) and Rust's `_validation_fingerprints` (`rust/build.sh.tmpl:841`).
- **Scratch files:** each wrapper exports the resolved root as `TMPDIR`, so later `mktemp` calls (`_tmp_root`, `cargo-version`, `prep-bump`) and child builds inherit it. The four non-Go prep callers declare `local TMPDIR` first, so the export does not leak past prep.
- **Cleanup on refusal:** Terraform and DOC return from prep failures without calling `_prep_owned_close`, but the EXIT trap removes the directory.
- **Signals:** Rust's `_run_isolated` and Swift's build replace the HUP/INT/TERM traps mid-prep; their handlers call `exit`, so the EXIT trap still cleans up.

## F2 — resolved

`TestReleaseCoreRejectsCorruptedResults` (`release_core_test.go:15-56`) drives all five profiles through the real entry points with five mutations.

- **Guard specificity:** each mutation reaches exactly one guard (`release-core.sh:257`, `:135`, `:139`, `:143`, `:271`), and the test requires that guard's own message. Removing a guard therefore fails the test, even where a later guard would also refuse.
- **Staged-tree case:** the `GIT_INDEX_FILE` test correctly skips the temporary-index captures.
- **Tag-target case:** it works for DOC's annotated tag because the forced lightweight tag points at `HEAD^`.
- **Push and remote:** the push stub and the `remoteRefs` check cover "no push, no remote mutation".
- **Bindings:** `build_test.go:171-174` reference this test.

## Other checks — no issues

- Each stack's hooks keep the base validation order, branch-push choice and tag form (DOC annotated via `_rel_tag_annotate=1`).
- Swift's plan capture precedes dependency resolution.
- Rust passes `Cargo.lock` as optional and Terraform passes both lockfile patterns.
- Dry runs return before `_prep_plan_begin` in every stack.
- Canon is 0.128.0 in `canon.go`, `metadata.txt` and the baseline.
- The `history.md` wording is corrected.
- AC status correctly leaves Ratify pending.
