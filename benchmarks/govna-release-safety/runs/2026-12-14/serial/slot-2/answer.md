**No blocking findings. F1 and F2 are resolved, and I found no regression in the six scripts.** One Low test-hardening item remains. This is from reading source and `tracked.patch` only; nothing was run.

The AC already records F3 and F4 as corrected (`govna/ac113-shared-release-core.md:65-67`), so I numbered the new item F5 rather than F3 to avoid a collision.

## Findings

**F5 [Low, test-only, implementation-only fix]: the "outside the worktree" path assertion is vacuous on macOS for resolved paths.**
- **Evidence:** `internal/buildtest/release_core_test.go:127-129` and `:179` call `filepath.Rel(dir, owned)`, where `dir` is an unresolved `t.TempDir()` (`build_test.go:5083`, DOC fixture at `changelog_test.go:134`). The logged paths come from `_release_temp_root`, which prints `pwd -P` output (`release-core.sh:287-290`).
- **Effect:** on darwin `/var/folders/…` versus `/private/var/folders/…` always yields a `..`-prefixed relative path. A regression that put state at the physically resolved in-tree path would pass this assertion.
- **Why it is only Low:** such a regression is still caught functionally. In-tree index files pollute the snapshots, so prep fails with `resulting paths differ` (exit 24) and release fails with `candidate tree changed after approval` (exit 25).
- **Minimal correction:** resolve `dir` with `filepath.EvalSymlinks` before the `filepath.Rel` checks in `TestPrepAndReleaseKeepTemporaryStateOutsideWorktree` and `TestPrepRefusalCleansTemporaryState`.

## F1: resolved

- **Resolver:** `_release_temp_root` (`release-core.sh:282-295`) physically resolves the worktree and each candidate, rejects a root equal to or inside the worktree, and falls back to `/tmp` then `/var/tmp`. The comparison is quoted, so glob characters in paths are literal.
- **Wrappers:** every prep and release wrapper uses it.
  - Shared: `_release_core_main` (`:301`) and `_prep_owned_open` (`:346`).
  - Go: `rel_run` (`go/build.sh.tmpl:1045`) and `prep_run` (`:1283`).
  - Rust token manifests: `rust/build.sh.tmpl:841`.
- **Downstream temp files:** the wrappers export the external root as `TMPDIR`, so later `mktemp` calls inherit it. That covers `_tmp_root` users, `_replace_cargo_version`, Terraform's `prep-bump`, Swift and Rust scratch, and the Go compiler.
- **Scoping:** Rust, Swift, Terraform and DOC declare `local TMPDIR` before `_prep_owned_open`, so the export does not leak past prep.
- **Cleanup on refusal:** Terraform and DOC return without `_prep_owned_close` on failure (`terraform/build.sh.tmpl:400-452`, `doc/files/build.sh.tmpl:282-295`), but the EXIT trap still cleans up. `TestPrepRefusalCleansTemporaryState` exercises that path.

## F2: resolved

`TestReleaseCoreRejectsCorruptedResults` (`release_core_test.go:15-56`) is adversarial for each guard. I traced each mutation with its guard removed:

| Mutation | Result with the guard removed |
|---|---|
| Staged tree | Fails later with the committed-tree message, so the required refusal string is absent |
| Committed tree | Reaches `UNEXPECTED PUSH` |
| Commit message | Reaches `UNEXPECTED PUSH` |
| Post-commit dirt | Reaches `UNEXPECTED PUSH` |
| Tag target | Reaches `UNEXPECTED PUSH` |

- The staged-tree mutation correctly skips the temporary-index captures by checking `GIT_INDEX_FILE`.
- Go's compile hook is stubbed, so its own clean-tree check cannot mask the core guard.
- The parity bindings at `build_test.go:171-175` reference these regressions.
- The `remoteRefs` assertion is redundant, since every push is intercepted, but harmless.

## Other checks

- **Version:** canon v0.128.0 is consistent in `canon.go:15`, `govna/metadata.txt` and `govna/canon-baseline.txt`.
- **`history.md`:** the hunk is exactly the specified replacement.
- **Spec:** `canon-spec.md:317-332` matches the bindings.
- **`plan.md`:** the diff shows only the `### Open` heading move, with no AC113 content.

## Director-owned decisions

None. F5 is an implementation-only test fix that can be taken or deferred without affecting Ratify.
