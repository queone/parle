`49256266386c5c71` - Retain all four findings.
Reject the blanket claim that all four fixes need no new approval.

### Verified findings

1. **F3 [Medium] - Tag verification can accept an unverified commit.**
   - `internal/canon/assets/build-scan/release-core.sh:263-275`
   - Verification precedes `_release_stack_after_commit`.
   - The tag check compares against the current `HEAD` without retaining the verified commit ID.
   - Moving `HEAD` during that interval can allow an unverified commit to reach the remote.
   - This violates AT5 at `govna/ac113-shared-release-core.md:110-111`.

2. **F4 [Medium] - Failed Git status checks can pass as clean.**
   - `internal/canon/assets/build-scan/release-core.sh:143-146,235-238`
   - Both checks discard the exit status of `git status`.
   - A failure with empty stdout passes either cleanliness check.
   - Release can proceed without establishing cleanliness after a commit or during retry.
   - This violates `govna/canon-spec.md:325,329`.

3. **F5 [Medium] - Rename detection can hide an unplanned deletion.**
   - `internal/canon/assets/build-scan/release-core.sh:510-531,548`
   - With rename detection enabled, `git diff --name-only` can report only the destination.
   - `internal/canon/assets/overlays/code/stacks/terraform/build.sh.tmpl:450-452` permits optional lockfiles.
   - A detected rename to an absent permitted lockfile can conceal the source deletion.
   - This violates AT6 at `govna/ac113-shared-release-core.md:113-116`.

4. **F6 [Low] - First-commit retries display an empty file list.**
   - `internal/canon/assets/build-scan/release-core.sh:190-192`
   - `git diff-tree` omits root commit changes without `--root`.
   - `internal/buildtest/release_core_test.go:304-315,365-368` covers the retry but omits the filename assertion.
   - The user can approve reuse without seeing the first commit's files.
   - The defect affects disclosure during approval.

### Earlier corrections

- **F1 [Medium] - Supported by source.**
  `internal/canon/assets/build-scan/release-core.sh:282-308,344-352` resolves external temporary roots.
  Go applies the same correction at `internal/canon/assets/overlays/code/stacks/go/build.sh.tmpl:1045-1051,1283-1289`.
- **F2 [Medium] - Supported by source.**
  `internal/buildtest/release_core_test.go:15-56` exercises all five specified mutations and checks refusal before push.
  `internal/buildtest/build_test.go:3354-3361,3833-3838` includes all five stacks.
  F3 concerns a separate mutation that moves both references together.

### Rejected overstatements

- **All four fixes fall within existing scope.**
  `govna/ac113-shared-release-core.md:91-94` expressly excludes Go release behavior changes except temporary roots.
- **No new Director decision is needed.**
  Existing safety requirements establish the defects.
  They do not remove the explicit Go release exclusion.

### Fix scope

1. **F3, F4, F6** - I recommend explicit approval to change shared Go release behavior.
   Keep all three findings regardless of that decision.
2. **F5** - In scope under the shared prep path comparison at `govna/ac113-shared-release-core.md:55-59`.
   I recommend `--no-renames` and the proposed regression.

### Qualifications and removals

- All four defects predate extraction in `base/internal/canon/assets/overlays/code/stacks/go/build.sh.tmpl:1139,1185,1213-1224,1280,1667`.
- `tracked.patch:771,820,863,899,1138` preserves them in the shared implementation.
- The AC already assigns F3 and F4 to separate corrections at `govna/ac113-shared-release-core.md:65-67`.
  The submission's numbering remains unchanged.
- F3's proposed regression should move `HEAD` inside `_release_stack_after_commit`.
  A Git `post-commit` hook runs before the core verifies the commit.
- No defect removed or merged.
- No additional independent defect identified.

### Unverified

- Runtime success of F1 and F2, including the guard-removal requirement in AT10.
- Runtime reproduction of F3-F6 and effectiveness of the proposed fixes.

Read-only source and patch review.
No builds, tests, validation, archived code execution, or network operations.
