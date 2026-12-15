`b5c7cd75f3c493b0` - Retain all three defects.
Reject the blanket claim that no Director decision is needed.

### Verified findings

1. F3 [High] Release can push an unverified commit.
   - `internal/canon/assets/build-scan/release-core.sh:263-275`
   - Verification precedes `_release_stack_after_commit`.
   - If `HEAD` advances before tagging, the tag and current `HEAD` can match an unverified commit.
   - The push proceeds, violating AT5 in `govna/ac113-shared-release-core.md:110-111`.
   - The proposed regression and commit ID check address this defect.

2. F4 [Medium] Failed cleanliness checks can pass.
   - `internal/canon/assets/build-scan/release-core.sh:143-146,235-238`
   - Both checks accept empty output when `git status` fails.
   - A failed inspection can permit tagging and pushing on either release path.
   - The initial check at lines 158-161 correctly handles failure.
   - The proposed exit-status checks and failure injections address both paths.

3. F5 [Medium] Prep can miss an unplanned deletion.
   - `internal/canon/assets/build-scan/release-core.sh:510-531`
   - With rename detection enabled, `git diff --name-only` can report only the destination.
   - An allowed lockfile destination can conceal an unplanned source deletion.
   - This violates `govna/ac113-shared-release-core.md:23-28,113-116`.
   - `internal/buildtest/release_core_test.go:486-523` covers lockfile changes but omits renames.
   - The proposed `--no-renames` correction and regression address this defect.

### Fix scope

- F3 and F4 predate the extraction.
  `base/build.sh:1221,1249-1260,1316` contains the same weaknesses.
  `tracked.patch:771,863,899` carries them into the shared implementation.
- `govna/ac113-shared-release-core.md:91-94` excludes changes to Go's release behavior except the temporary-root correction.
- F3 and F4 remain valid defects.
  Correcting them across every stack requires a Director scope decision.
- F5 falls within the approved prep requirements at `govna/ac113-shared-release-core.md:55-59,75-78`.

### Resolved findings

- F1 [Medium] Supported as originally reported.
  `internal/canon/assets/build-scan/release-core.sh:282-315,344-351` resolves external temporary roots.
  `build.sh:1081-1086,1319-1324` applies the correction to Go's wrappers.
- F2 [Medium] Supported as originally reported.
  `internal/buildtest/release_core_test.go:15-56` exercises all five mutations and checks refusal before push.
- The temporary-root coverage claim is supported by `internal/buildtest/release_core_test.go:60-191`.

### Rejected overstatements

- Remove "All three remaining findings need implementation corrections under the existing requirements."
  It overlooks the explicit Go release exclusion.
- Remove "No Director decision is needed."
  The proposed shared F3 and F4 corrections exceed that exclusion.

### Unverified claims

- Runtime success and guard-removal sensitivity remain unverified.
  Source inspection establishes regression coverage only.

### Additions

- None.
- The submission's F3 and F4 differ from AC113's earlier F3 and F4 at `govna/ac113-shared-release-core.md:65-67`.
  Keep their identities separate.

I recommend fixing F5 before Ratify and obtaining a Director decision on F3 and F4.
