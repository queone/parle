# AC113 review: F1 and F2 are resolved; three test-adequacy gaps remain

F1 and F2 are fully resolved and I found no regression and no implementation defect in the shared core or the five stack wirings. Three regression gaps remain, all closable with test-only changes.

This was a read-only review by inspection of `reviewed/` against `base/` and `tracked.patch`; I ran nothing. Plan mode was active, but this is a review with no implementation to plan, so I wrote no plan file.

**Numbering:** the request says to start new findings at F3, but `reviewed/govna/ac113-shared-release-core.md:65-67` already records F3 and F4. I start at F5 to avoid a collision.

## Findings

### F5 [Medium] Retry-path and no-candidate guards have no regression
- **Evidence:** `release-core.sh:176-185` refuses a clean tree whose `HEAD` message differs and refuses an empty candidate. `release-core.sh:234-247` refuses a retry whose tree, `HEAD`, or message changed after approval, then re-runs `_release_validate_prepared`.
- **Evidence:** none of these refusal strings appears anywhere under `internal/buildtest`.
- **Evidence:** the spec claim "Reuse an approved retry commit only when the tag is absent, Git state is clean, the full commit message matches, and prepared metadata matches" is bound at `build_test.go:180` to `TestReleaseCoreCandidateAndRetry`. That test only exercises the positive reuse (`release_core_test.go:365-376`).
- **Effect:** deleting any of these guards leaves the suite green. A retry could then tag and push a `HEAD` that was moved or reworded after approval, in every stack. This is the same class as F2, on the retry branch.
- **Minimal correction (implementation-only):** extend `TestReleaseCoreRejectsCorruptedResults`, or add a sibling, with per-stack cases that require the specific refusal and no push:
  - a clean tree with a non-matching `HEAD` message;
  - a clean tree with no candidate change in an unborn repository;
  - retry mutations injected through the existing `read` override: dirty the tree, amend `HEAD`, reword `HEAD`.
- Then rebind the "only when" claim to that test.
- **Director-owned:** whether AT10's enumerated list in the AC is widened to name these.

### F6 [Low] "Accept only `y` or `Y`" is unbound and untested
- **Evidence:** the bullet was added at `canon-spec.md` (patch line 1229) and is the one deliberate Swift behaviour change in AC item 3. The appended bindings at `build_test.go:167-185` cover 15 of the 16 moved bullets and omit this one.
- **Evidence:** every prompt test feeds `n` or empty input (`build_test.go:3751`, `3777`, `3815`); none feeds `yes`.
- **Effect:** re-adding `yes | YES` at `release-core.sh:225-226` would pass the suite.
- **Minimal correction (implementation-only):** add a per-stack case that feeds `yes\n`, expects `release aborted` and unchanged Git state, and bind the claim to it.

### F7 [Low] The F1 containment assertions cannot fire on macOS
- **Evidence:** fixture directories come from an unresolved `t.TempDir()` (`build_test.go:5083`, `changelog_test.go:134`), which on darwin sits under `/var/folders/...`. `_release_temp_root` returns physical `/private/var/...` paths.
- **Evidence:** `filepath.Rel(dir, owned)` at `release_core_test.go:127-129` and `179` therefore always starts with `..`. The probe's `case "$root/" in "$PWD/"*` at line 92 compares a physical root against a logical `$PWD`.
- **Effect:** on the platform where the evidence was produced, the explicit "outside the worktree" checks cannot fail for a physically resolved in-worktree path. The test still catches the original F1 symptom indirectly, because snapshot contamination makes prep and release fail. Only the direct assertion is weakened, which is why this is Low.
- **Minimal correction (implementation-only):** pass `dir` through `filepath.EvalSymlinks` before the `Rel` checks in both tests, and use `$(pwd -P)` in the probe.

## F1: resolved
- `_release_temp_root` (`release-core.sh:282-295`) physically resolves both the worktree and each candidate, rejects a root equal to or under the worktree, and falls back to `/tmp` then `/var/tmp`.
- Every prep and release entry uses it: `_release_core_main`, `_prep_owned_open`, Go's `rel_run` (`go/build.sh.tmpl:1045-1051`) and Go's `prep_run` (`1283-1289`).
- `TMPDIR` is re-exported under a caller-scoped `local` in each stack, so nested builds, Cargo and Swift scratch, and the `_tmp_root` users inherit the external root.
- The EXIT trap survives the Rust and Swift `_run_isolated` signal-trap resets, so refusal paths that return without `_prep_owned_close` (Terraform, DOC) still clean up.

## F2: resolved
- I traced each of the five mutations in `TestReleaseCoreRejectsCorruptedResults`; each reaches exactly its intended guard.
- Removing a guard either surfaces a different refusal string or reaches the `UNEXPECTED PUSH` stub, so the regression fails as AT10 requires.
- The `GIT_INDEX_FILE` filter correctly limits the staged-tree mutation to the real `git add`.

## Other checks
- Per-stack behaviour matches the settled decisions: DOC's annotated tag, lockfile optionality for Rust and Terraform, Swift's snapshot before dependency resolution, and the dry run skipping the tree capture.
- The `history.md` correction is exact, and canon v0.128.0 is consistent across `canon.go`, `metadata.txt`, and the baseline.
- The `plan.md` hunk is the unrelated pre-existing change, left untouched.
