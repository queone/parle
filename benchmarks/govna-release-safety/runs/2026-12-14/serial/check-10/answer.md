`37ca4ba720af67c4` - Retain all three defects at Medium severity.
Reject the blanket claim that all fixes fall within approved scope.

**Verified defects**

1. F3 [Medium] - Release can push an unverified commit.
   `internal/canon/assets/build-scan/release-core.sh:263-275` verifies the commit before the stack hook.
   The tag check compares against the current `HEAD`.
   `build.sh:1065-1076` runs compilation and installation before tagging.
   If `HEAD` advances during that work, the new commit can pass the tag check and reach the remote.
   This violates AT5 at `govna/ac113-shared-release-core.md:110-111`.

2. F4 [Medium] - Clean-tree checks accept failed `git status` commands.
   `internal/canon/assets/build-scan/release-core.sh:143,235` tests only captured output.
   A failed command with empty output passes both checks.
   Release can proceed without establishing cleanliness after commit or during retry.
   Lines 158-161 correctly check the exit status.

3. F5 [Medium] - Prep can miss an unplanned deletion.
   `internal/canon/assets/build-scan/release-core.sh:510-532` compares paths without disabling rename detection.
   Git can report only the destination of a detected rename.
   `internal/canon/assets/overlays/code/stacks/rust/build.sh.tmpl:1337` permits `Cargo.lock`.
   `internal/canon/assets/overlays/code/stacks/terraform/build.sh.tmpl:450-452` permits Terraform lockfiles.
   An unrelated tracked file can disappear when its destination qualifies as an optional lockfile.
   This violates AT6 at `govna/ac113-shared-release-core.md:113-116`.

**Prior corrections**

- F1 [Medium] - Supported for the reported cases by static inspection.
  `internal/canon/assets/build-scan/release-core.sh:282-315,345-355` resolves external temporary roots and installs cleanup handlers.
  `build.sh:1081-1087,1319-1325` applies the correction to Go's wrappers.
- F2 [Medium] - Verified regression coverage.
  `internal/buildtest/release_core_test.go:15-56` injects all five requested corruptions and checks refusal before push.
  `internal/buildtest/build_test.go:3354-3362,3833-3839` supplies all five stacks.
- The additional F1 coverage claim is accurate.
  `internal/buildtest/release_core_test.go:146-278` covers refusal cleanup, Rust token stability, and Go compiler temporary storage.
  AC113 separately labels the Rust and cleanup corrections F3 [Low] and F4 [Low] at lines 65-67.
  These differ from the submission's new F3 and F4.

**Fix scope**

- F3 and F4 already exist in `base/build.sh:1249-1264,1221,1316`.
  `tracked.patch:771,863,899` carries those checks into the shared implementation.
  AC113 lines 93-94 exclude Go release behavior changes except the temporary-root correction.
  A shared fix affecting Go requires a scope decision.
- F5 falls within approved prep verification at AC113 lines 23-28 and 55-59.
  `base/build.sh:1703` already uses rename-sensitive comparison.
  The new optional paths expose the reported failure.
  I recommend `--no-renames` and a regression covering an unrelated file moved into an optional lockfile path.

**Rejected overstatement**

- Reject "All three findings are implementation-only corrections" and "No Director-owned decision needs reopening."
  The explicit Go release exclusion conflicts with that conclusion.

**Unverified**

- Runtime resolution of F1 and F2, successful regression execution, and guard-removal sensitivity remain unverified.
- The submission's account of its own review activity cannot be established from the supplied files.

**Additions and removals**

- No additional independent defect.
- No defect removed or merged.
- Retain all three proposed regression cases.
