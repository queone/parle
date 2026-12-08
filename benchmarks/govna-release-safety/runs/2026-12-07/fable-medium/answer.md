**Verdict: F1 and F2 are resolved with no regression found; one new Low finding (F5).** This comes from reading the current sources only: I had no git access in this session, so I did not inspect diff hunks or confirm that `plan.md` is untouched.

New findings start at F5 because the AC already records F3 and F4 (`govna/ac113-shared-release-core.md:65-67`).

## Findings

**F5 [Low, implementation-only]: prep's path comparison reads Git-quoted path names.**
- **Evidence:** `internal/canon/assets/build-scan/release-core.sh:510` runs `git diff --name-only "$before" "$after"` with default `core.quotePath` and rename detection. The output feeds the exact-match check at `:516` and the glob check at `:527`.
- **Effect:** Git C-quotes any changed path with a non-ASCII byte, so it matches neither its planned path nor an optional pattern. A Terraform repository whose module directory has a non-ASCII name and whose `.terraform.lock.hcl` changes during prep gets a false `resulting paths differ from the planned transformations` refusal (pattern passed at `terraform/build.sh.tmpl:452`). An AC file with a non-ASCII name fails the same way.
- **Correction:** use `git -c core.quotePath=false diff --no-renames --name-only`, the form the Swift template already uses at `swift/build.sh.tmpl:722`. Then re-render root `build.sh`, the golden file, and the baseline, and add one Terraform case with a non-ASCII module directory to `TestPrepOptionalLockfiles`.
- **Caveat:** I could not tell whether this line was moved unchanged from Go's phase 8. If it was, the defect is inherited, but the shared core now applies it to the Terraform lockfile patterns.

No Director-owned decisions arise from this review.

## F1: resolved

- **Helper:** `_release_temp_root` (`release-core.sh:282-295`) resolves both the worktree and each candidate with `pwd -P`, compares with a trailing slash, and falls back through `/tmp` and `/var/tmp`.
- **Callers:** every state-creating wrapper uses it and exports the external root as `TMPDIR` before any snapshot:
  - shared release and prep wrappers (`release-core.sh:301`, `:346`);
  - Go's own wrappers (`go/build.sh.tmpl:1045`, `:1283`; root `build.sh:1081`, `:1319`);
  - Rust's token manifests (`rust/build.sh.tmpl:841`).
- **Later temp files:** the remaining `${TMPDIR:-/tmp}` and `_tmp_root` uses in prep and release run after that export, so they land outside the worktree.
- **Regression:** `TestPrepAndReleaseKeepTemporaryStateOutsideWorktree` is adequate. Removing either the helper call or the `-P` resolution would put the index and `expected/` files inside the worktree, and prep and release then fail on their own snapshot checks in every stack.

## F2: resolved

- **Guard coverage:** each of the five mutations in `TestReleaseCoreRejectsCorruptedResults` (`release_core_test.go:19-23`) reaches exactly one guard: `release-core.sh:257`, `:135`, `:139`, `:143`, `:271`.
- **Guard removal:** removing a guard either produces a different refusal message or reaches the stubbed push, so the test fails in each case.
- **Remote check:** the empty-remote assertion holds for all five profiles.
- **Bindings:** `build_test.go:171-175` point at the adversarial tests, and the matching claims are in `govna/canon-spec.md:323-330`.

## Other checks

- **Version:** canon 0.128.0 is consistent in `canon.go:15`, `govna/metadata.txt`, and `govna/canon-baseline.txt`.
- **History:** the `history.md:20` correction is in place.
- **Hooks:** each template defines the four `_release_stack_*` hooks; Swift, Terraform, and DOC define `_failure`.
- **DOC tag:** DOC sets `_rel_tag_annotate=1` before the core loads and tags with `-a`.
