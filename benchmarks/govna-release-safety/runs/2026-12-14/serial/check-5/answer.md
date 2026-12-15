`08a23a033ee88406` - Retain all three reported defects.

F1 and F2 are resolved for the reported cases by source inspection.
The submission's F3 and F4 differ from AC113's existing F3 and F4.

### Verified defects

1. **F3 [High] - Release can push an unverified commit.**
   - `reviewed/internal/canon/assets/build-scan/release-core.sh:263-275` verifies the commit before the stack hook.
   - The tag check compares against the current `HEAD`.
   - If `HEAD` advances during the hook, the tag can identify an unverified commit and pass the check.
   - `reviewed/internal/buildtest/release_core_test.go:23,38` changes only the tag target and disables the hook.
   - This violates AT5 at `reviewed/govna/ac113-shared-release-core.md:110-111`.
   - Retain the proposed commit-ID check and regression.

2. **F4 [Medium] - Failed cleanliness checks can permit release.**
   - `reviewed/internal/canon/assets/build-scan/release-core.sh:143,235` checks output without checking command success.
   - A failed `git status` with empty output can pass the post-commit or retry check.
   - Lines 158-161 correctly handle inspection failure before approval.
   - This weakens the cleanliness requirements at `reviewed/govna/ac113-shared-release-core.md:13-17`.
   - Retain both proposed failure-injection regressions.

3. **F5 [Medium] - Rename detection can hide an unplanned deletion.**
   - `reviewed/internal/canon/assets/build-scan/release-core.sh:510-531` accepts optional destinations from `git diff --name-only`.
   - With rename detection enabled, moving a tracked file to an absent optional lockfile can hide the source deletion.
   - Rust permits `Cargo.lock` at `reviewed/internal/canon/assets/overlays/code/stacks/rust/build.sh.tmpl:1337`.
   - Terraform permits lockfiles at `reviewed/internal/canon/assets/overlays/code/stacks/terraform/build.sh.tmpl:450-452`.
   - Prep can accept an unplanned deletion, violating AT6 at `reviewed/govna/ac113-shared-release-core.md:113-116`.
   - Retain the proposed `--no-renames` correction and regressions.

### Resolution checks

- **F1 [Medium] - Resolved for the reported cases.**
  `reviewed/internal/canon/assets/build-scan/release-core.sh:282-295,299-308,344-355` resolves external temporary roots.
  Go applies the same correction at `reviewed/internal/canon/assets/overlays/code/stacks/go/build.sh.tmpl:1045-1051,1283-1289`.
- **F2 [Medium] - Resolved for the reported cases.**
  `reviewed/internal/buildtest/release_core_test.go:15-55` covers all five corruption scenarios across release profiles.
  It requires the expected refusal and checks that no push occurs.

### Fix scope

- **F3 and F4 require Director approval for Go behavior changes.**
  `base/internal/canon/assets/overlays/code/stacks/go/build.sh.tmpl:1185,1213-1228,1280` confirms both defects predate extraction.
  `reviewed/govna/ac113-shared-release-core.md:94` excludes those changes.
- **F5 is in scope.**
  AC113 lines 23-28 and 55-59 require exact planned-path checks while allowing optional lockfile changes.

### Rejected overstatements

- None.
  The submission preserves the conditional nature of all three failure cases.

### Unverified claims

- Runtime success of the F1 and F2 corrections remains unverified.
  Source inspection supports the reported resolutions.

### Additions

- F4 also affects Go's pre-compilation cleanliness check at `reviewed/internal/canon/assets/overlays/code/stacks/go/build.sh.tmpl:1188`.
  This is another instance of F4, with the same severity and scope restriction.

### Removals

- None.
  All three defects have distinct causes and consequences.

I recommend correcting F5 before Ratify and obtaining Director approval for F3 and F4.
