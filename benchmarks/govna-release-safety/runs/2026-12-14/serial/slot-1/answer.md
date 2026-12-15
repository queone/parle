**Verdict:** F1 and F2 are both resolved, and I found no regression from either fix and no remaining defect of Medium or higher severity. This is from reading the source and `tracked.patch` only; nothing was run.

New findings start at F5 rather than F3, because the AC already records its own F3 and F4 (`reviewed/govna/ac113-shared-release-core.md:65-67`).

## Findings

**F5 [Low, Director-owned] — the AC records four Director-approved corrections; the review request names two.**
- Evidence: `ac113-shared-release-core.md:60-67` lists F1–F4 under "Review corrections approved by the Director", and line 134 says "F1-F4 corrected". The request says the Director authorized "both earlier review findings".
- Effect: if F3 (Rust token manifests and prep scratch) and F4 (prep refusal cleanup) were not separately approved, the AC overstates its authorization at Ratify.
- The code for both is sound: `rust/build.sh.tmpl:841`, and `TestPrepRefusalCleansTemporaryState` and `TestRustBuildTokenStaysCurrentWithRepositoryLocalTMPDIR` in `release_core_test.go:146,195`.
- Correction: the Director confirms F3 and F4, or line 60 is reworded to separate Director-approved from implementer-initiated corrections. No code change.

**F6 [Low, implementation-only] — the worktree-containment assertions can be vacuous on macOS.**
- Evidence: `release_core_test.go:127-129` and `:179` call `filepath.Rel(dir, owned)` with `dir` taken unresolved from `t.TempDir()`. On macOS that is `/var/folders/...`, while `_release_temp_root` emits physical paths (`/private/var/...`) via `pwd -P`.
- Effect: a physically resolved path inside the worktree would come out as `../../..` and pass as external. The probe check at line 92 has the same weakness if `$PWD` is logical.
- The tests still catch a real F1 regression through behavior. In-worktree state contaminates the snapshots, so prep fails with "resulting paths differ" (exit 24) and release with "candidate tree changed" (exit 25). Only the direct path assertion is weak, and only where the temp directory is symlinked.
- Correction: resolve `dir` with `filepath.EvalSymlinks` before the `Rel` calls in both tests, and compare against `$(pwd -P)` in the probe.

**Nit, no identifier:** AT9 and AT10 (`ac113-shared-release-core.md:125,129`) use ` - ` where AT1–AT8 and `govna/ac-template.md:45` use ` — `. I did not check whether any tool parses AT lines.

## F1 — resolved

- **Resolver:** `_release_temp_root` (`release-core.sh:282-295`) physically resolves the worktree and each candidate, requires it writable, rejects anything inside the worktree, and falls back to `/tmp` then `/var/tmp`. Relative and symlinked `TMPDIR` are handled by the `cd … && pwd -P`.
- **Callers:** every wrapper uses it: `_release_core_main` (`:301`), `_prep_owned_open` (`:346`), and Go's `rel_run` and `prep_run` (`go/build.sh.tmpl:1045,1283`, mirrored in root `build.sh:1081,1319`).
- **Scoping:** each non-Go prep caller declares `local TMPDIR` before `_prep_owned_open` (rust `:1402`, swift `:901`, terraform `:398`, doc `:280`), so the exported external root reaches later `mktemp` users and does not leak past the call.
- **Before the directory opens:** nothing writes temp files except Rust's `_validation_fingerprints`, which resolves its own external root.
- **No regression:** dry runs return before `_prep_owned_open`, and the DOC annotated tag (`doc/build.sh.tmpl:17,338`) is unaffected.
- **Failure paths:** Terraform and DOC return without `_prep_owned_close`; the EXIT trap covers this, and `TestPrepRefusalCleansTemporaryState` exercises it.

## F2 — resolved

- **Guards covered:** `TestReleaseCoreRejectsCorruptedResults` (`release_core_test.go:15-56`) reaches each guard through the real entry point in all five profiles:
  - staged tree: `release-core.sh:257`
  - committed tree: `:135`
  - commit message: `:139`
  - post-commit cleanliness: `:143`
  - tag target: `:271`
- **Not vacuous:** each case requires its own refusal string, so removing a guard either surfaces a different message or reaches the stubbed push, and both fail the test. The staged-tree mutation skips the `GIT_INDEX_FILE` captures, so it hits only the real `git add`.
- **Bindings:** the parity bindings at `build_test.go:171-175` point at these regressions, and `_release_temp_root` is in the helper list (`:450`).

## Evidence files

The spec (`canon-spec.md:317-332`, the Rust and Terraform lock bullets, the prep phase 2 wording), the `history.md` v0.90.0 correction, canon 0.128.0 in `canon.go:15`, `metadata.txt` and the baseline, and the `{{RELEASE_CORE}}` wiring all match the AC. The `plan.md` hunk is the unrelated heading move and is untouched by this work.
