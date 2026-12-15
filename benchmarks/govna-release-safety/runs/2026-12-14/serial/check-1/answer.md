**`e0c8d224d985d233` - Retain F6 and the nit. Remove F5 as a defect.**
Three additional Medium defects contradict the verdict that none remain.

Paths below refer to `reviewed/` unless prefixed with `base/`.

## Retained findings

- **F6 [Low, implementation-only] - Worktree containment assertions can pass incorrectly.**
  `internal/buildtest/release_core_test.go:92,127-129,179` compares paths without resolving both sides.
  `internal/buildtest/build_test.go:5081-5083` and `internal/buildtest/changelog_test.go:134` use `t.TempDir()`.
  A logical `/var/...` path and physical `/private/var/...` path can identify the same directory.
  The assertions can therefore accept temporary state inside the worktree.
  This weakens AT9 independently of whether the production resolver works.
  Fixing the assertions falls within AC113's test scope.

- **Nit, no identifier - Inconsistent AT separators.**
  `govna/ac113-shared-release-core.md:125,129` uses hyphens.
  Lines 98-122 and `govna/ac-template.md:45` use em dashes.
  The formatting difference is verified.
  Parser impact remains unverified.

## Additional findings

1. **[Medium] Release can push a commit that never passed verification.**
   `internal/canon/assets/build-scan/release-core.sh:263-275` verifies the commit before the stack hook.
   The tag check then compares the tag with the current `HEAD`.
   If `HEAD` advances between verification and tagging, both references can identify the new, unverified commit.
   The release can push it despite AC113 AT5 and `govna/canon-spec.md:330`.
   `base/build.sh:1260` already had this weakness in Go.
   The shared core extends it to every stack.

2. **[Medium] Failed cleanliness checks can permit release.**
   `internal/canon/assets/build-scan/release-core.sh:143,235` checks whether `git status` prints anything.
   It discards the command's exit status and suppresses diagnostics.
   A failed command with empty output passes both the post-commit and retry checks.
   Release can proceed without establishing cleanliness.
   Lines 158-161 correctly handle this failure during initial inspection.
   `base/build.sh:1221,1316` contains the inherited Go defect.

3. **[Medium] Rename detection can hide an unplanned deletion during prep.**
   `internal/canon/assets/build-scan/release-core.sh:510-534` uses `git diff --name-only` with rename detection enabled when configured.
   A rename can report only its destination.
   `internal/canon/assets/overlays/code/stacks/rust/build.sh.tmpl:1337` permits `Cargo.lock`.
   `internal/canon/assets/overlays/code/stacks/terraform/build.sh.tmpl:450-452` permits Terraform lock files.
   Moving an unplanned tracked file to an absent optional lock path can therefore escape the path check.
   This violates AC113 AT6.
   `base/build.sh:1703` already used the same diff form.
   The new optional paths expose this specific failure.

**Fix scope**

- Additions 1 and 2 affect AC113's shared guarantees.
  Changing inherited Go release behavior requires reconciling `govna/ac113-shared-release-core.md:94`.
  That scope restriction does not reduce either defect's severity.
- Addition 3 falls within the shared prep comparison at AC113 lines 55-59.
  Disable rename detection for that comparison.
- I recommend addressing all three before Ratify.

## Rejected overstatements and removals

- **F5 [Low, Director-owned] - Remove as a verified defect.**
  `govna/ac113-shared-release-core.md:60-67` explicitly records approval for F1-F4.
  Line 134 records their correction.
  Mentioning two earlier findings does not establish that approval excluded F3 and F4.
  The conditional concern remains valid only if separate evidence contradicts the AC.
  No such evidence appears in the supplied material.

- **F6 qualification - Reject guaranteed behavioral detection.**
  `internal/buildtest/release_core_test.go:99-110` assigns exits 24 and 25 to any respective command failure.
  It does not require either claimed diagnostic.
  Ignored temporary files can also escape the Git snapshots.
  The behavioral checks provide additional coverage without guaranteeing detection of every containment regression.

- **F2 qualification - Reject the claim that every removed guard would reach push.**
  Removing the staged-tree guard can trigger committed-tree verification instead.
  `internal/canon/assets/build-scan/release-core.sh:257-263` establishes that sequence.
  The submitted explanation correctly allows this alternative.
  The test comment at `internal/buildtest/release_core_test.go:13-14` overstates it.

- **Verdict - Reject the absence of remaining Medium defects.**
  The three additions above provide independent counterexamples.

## Verified corrections

- **F1 [Medium] - Resolved for the specified temporary-root cases.**
  `internal/canon/assets/build-scan/release-core.sh:282-295,301,346-351` resolves physical paths and selects writable external roots.
  The Go template uses the resolver at lines 1045 and 1283.
  `build.sh:1081,1319` mirrors those calls.
  Rust, Swift, Terraform and DOC scope `TMPDIR` at their respective template lines 1402, 901, 398 and 280.
  Swift skips directory creation through its conditional at lines 897-905.
  Go opens its own directory before the dry-run branch at `build.sh:1320,1387`.
  DOC retains annotated tags at `internal/canon/assets/overlays/doc/files/build.sh.tmpl:17,338`.

- **F2 [Medium] - Resolved for the five specified mutations.**
  `internal/buildtest/release_core_test.go:15-56` checks distinct refusals, unsuccessful execution, attempted push and remote references.
  `internal/buildtest/build_test.go:3354-3362,3833-3839` supplies all five profiles.
  The staged mutation excludes temporary Git indexes.
  The parity bindings and helper registration appear at `internal/buildtest/build_test.go:171-175,450`.
  These tests do not cover the additional failure modes above.

- **F3 [Low] - Implementation and regression coverage present.**
  `internal/canon/assets/overlays/code/stacks/rust/build.sh.tmpl:841-854,1402-1406` places manifests and prep scratch outside the worktree.
  `internal/buildtest/release_core_test.go:195-243` passes the printed token into prep and checks that it remains current.

- **F4 [Low] - Regression coverage present.**
  `internal/buildtest/release_core_test.go:146-191` injects a prep refusal and checks cleanup.
  `internal/canon/assets/build-scan/release-core.sh:344-360` installs the cleanup trap.
  Terraform and DOC can return before explicit cleanup.
  Their EXIT trap covers process termination.
  F6 still qualifies the containment assertions.

## Other evidence and limits

- The spec changes match `govna/canon-spec.md:317-332,448,461,501`.
- `history.md:20-21` corrects the Terraform description.
- `internal/canon/canon.go:15,164-168,261`, `govna/metadata.txt:2` and `govna/canon-baseline.txt:2` agree on the version and rendering setup.
- `tracked.patch:3075,3084` moves the `plan.md` heading.
  The patch establishes the move.
  Its provenance and relationship to the work remain unverified.
- The AC, shared fragment and regression file exist in `reviewed/` and are absent from `base/` and `tracked.patch`.
  The patch alone omits those three files.

**Not checked:** Runtime behavior, mutation results, build success, generated baseline accuracy and independent approval history.
This was a read-only source review.
