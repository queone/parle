**F1 and F2 are fully resolved, and I found no regressions or new defects at Medium or Low severity.** There are no new findings, so nothing starts at F3. This was a read-only review: I edited nothing and ran no builds or tests.

## F1 — temporary state inside the worktree: resolved

- **The fix itself** (`internal/canon/assets/build-scan/release-core.sh:282-295`):
  - It resolves both the worktree and each candidate temporary root to their real paths, so a relative or symlinked `TMPDIR` is handled correctly.
  - It skips any root inside the worktree and falls back to `/tmp`, then `/var/tmp`, if writable. If neither works, it refuses with a clear message.
  - The worktree path is quoted in the prefix match, so special characters in it can't widen the match.
- **Every prep and release entry point uses it:**
  - Release in all stacks goes through the shared core: Rust at `rust/build.sh.tmpl:1533`, Swift at `:989`, Terraform at `:1010`, DOC at `:342`.
  - Rust, Swift, Terraform and DOC prep each set a function-local `TMPDIR` and then open their temporary directory through the shared core (Rust `:1402-1403`, Swift `:901-902`, Terraform `:398-399`, DOC `:280-281`). So child tools (cargo, terraform, swift) and helpers that call `mktemp` use the external root, and the change ends with the function.
  - Go's own prep and release wrappers use it too (`go/build.sh.tmpl:1045-1051` and `:1283-1289`), and the root `build.sh` matches at `:1081/1086` and `:1319/1324`.
- **The regression test would catch a revert.** `TestPrepAndReleaseKeepTemporaryStateOutsideWorktree` (`release_core_test.go:60-142`) logs every directory a run creates, including Go's own naming. It requires at least four (prep open, prep, release success, release refusal), checks each is outside the worktree and removed, and checks the local temporary root is empty. If `_release_temp_root` returned `TMPDIR` unchanged, the "inside worktree" check would fail. Go's compile step is covered separately (`:247-278`).
- **Parity binding:** `build_test.go:175`, with the matching spec claim at `canon-spec.md:327`.

## F2 — guards not exercised by adversarial cases: resolved

- **The tests make each guard the first thing that can refuse.** `TestReleaseCoreRejectsCorruptedResults` (`release_core_test.go:15-56`) checks for each guard's specific message, no push attempt, and an unchanged remote, in all five stacks:
  - **Staged tree:** the corruption is limited to the real index (the test's index-file check), so the candidate re-check before staging doesn't catch it first.
  - **Committed tree:** the amend keeps the same message, so only the tree check can fire.
  - **Message:** only the message changes.
  - **Post-commit dirt:** the tree and message are left matching, so only the clean-tree check can fire.
  - **Tag target:** for DOC, the annotated tag is replaced with a lightweight tag on the parent commit.
- **Removing any one guard fails its case.** Without the staged-tree guard, the committed-tree message appears instead of the staged-tree one. Without any of the other four, the release reaches push and the test sees `UNEXPECTED PUSH`.
- **Parity bindings** reference this test at `build_test.go:171-174`.
- **Swift's error handling doesn't weaken this.** Swift's release runs with exit-on-error suppressed, but every Swift release helper returns explicitly (`swift/build.sh.tmpl:825-840`, `:992-1012`), so nothing depended on it.

## Other items checked

- Canon v0.128.0 matches in `canon.go:15`, `metadata.txt:2` and `canon-baseline.txt:2`.
- The `history.md:20` wording correction is applied, and the Terraform comment at `:368` is fixed.
- The shared core block is identical in all six scripts, enforced by `release_core_test.go:281-301`.

## Notes (not findings, nothing blocks closure)

1. **Tag check compares with the current `HEAD`** (`release-core.sh:271`), not the commit verified at `:263`. If something committed during Go's compile step, the tag could land on an unverified commit and still pass. This comes from Go's original behaviour, and AC item 1 says "point at `HEAD`", so it stays as is. Recording the verified commit and comparing against it would be a small change, but it changes settled wording, so it's the **Director's call**.
2. **The staged-tree guard has no binding of its own.** The claim at `build_test.go:171` is anchored on `_verify_release_commit`, which only covers the committed tree. The test still catches a removal. **Implementation-only, optional:** add a binding whose implementation text is `staged tree differs from the approved candidate`.
3. **The F1 test uses fixtures with no package.** Rust's `Cargo.toml` rewrite (`rust/build.sh.tmpl:1248`) and Swift's dependency resolution aren't run with a repo-local `TMPDIR`. From the code, both run after the external `TMPDIR` is exported, so there's no defect, just less test coverage.
