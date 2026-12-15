Five distinct findings remain from six submissions.
Three require a scope decision because they change inherited Go release behavior.

All paths below are relative to `reviewed/`.
`release-core.sh` is under `internal/canon/assets/build-scan/`.
The test files are under `internal/buildtest/`.

## Retained findings

1. **Medium - f18a F3 - Tag verification loses the verified commit identity.**
   - Evidence: `release-core.sh:263-275` verifies the commit, runs the stack hook, then compares the tag with current `HEAD`.
   - The retry path at `release-core.sh:235-248` also lacks a final comparison with the approved commit ID.
   - Consequence: If `HEAD` advances before tagging, both references can identify an unverified commit and pass the guard.
   - Minimum correction: Pin the commit ID used for verification.
     Require both `HEAD` and the peeled tag to match it before pushing.
     Test a hook that advances `HEAD`.
   - Scope: AT5 requires the verified commit, but the existing Go behavior creates a scope conflict.

2. **Medium - f18a F4 - Failed cleanliness checks can pass.**
   - Evidence: `release-core.sh:143-146,235-238` tests whether command output is empty and discards the exit status.
   - `release-core.sh:158-161` already handles this correctly during initial inspection.
   - Consequence: A failed `git status` with empty stdout permits release without establishing cleanliness.
   - Minimum correction: Capture and check the exit status before testing the output at both sites.
     Test each failure independently.
   - Scope: The correction changes inherited Go behavior.

3. **Medium - f18a F5 - Rename detection can hide an unplanned deletion.**
   - Evidence: `release-core.sh:510-531` uses `git diff --name-only` and accepts optional destination paths.
   - Rust allows `Cargo.lock` at `internal/canon/assets/overlays/code/stacks/rust/build.sh.tmpl:1337`.
   - Terraform allows lockfiles at `internal/canon/assets/overlays/code/stacks/terraform/build.sh.tmpl:451-452`.
   - Consequence: A detected rename into an absent optional lockfile can hide the tracked source deletion.
     Prep can accept an unplanned change under AT6.
   - Minimum correction: Add `--no-renames` to the path comparison.
     Test moving an unrelated tracked file into an absent optional lockfile.
   - Scope: Implementation correction within AC113.

4. **Low - a318 F5 - Temporary-state tests compare unresolved paths.**
   - Evidence: `release_core_test.go:75-77,92,127-135,179-186` compares path strings and checks directory contents after cleanup.
   - `release-core.sh:285-289` currently resolves both paths physically.
   - Consequence: The containment assertions can miss a symlink that places temporary state inside the worktree.
     Cleanup can erase the remaining evidence.
   - Minimum correction: Resolve the fixture directory and log each created directory's physical path before cleanup.
     Compare physical paths in both tests.
   - Scope: AT9 test correction within AC113.

5. **Low - a318 F6, f18a F6 - First-commit retry preview omits files.**
   - Evidence: `release-core.sh:190-192` invokes `git diff-tree` without `--root`.
   - `release_core_test.go:308-315,365-368` creates `notes.txt` but checks only the retry sequence.
   - Consequence: A clean retry of the first commit can display an empty file list before approval.
   - Minimum correction: Add `--root` and assert that the retry preview includes `notes.txt`.
   - Scope: The correction changes inherited Go behavior.

## Scope decision

`govna/ac113-shared-release-core.md:91-94` excludes changes to Go release behavior except the approved temporary-root correction.

The original Go template contains all three inherited defects at
`../base/internal/canon/assets/overlays/code/stacks/go/build.sh.tmpl:1139,1185,1212-1228,1280`.

- I recommend approving findings 1 and 2 as explicit safety corrections.
- I recommend deferring finding 5 unless the Director also approves the preview change.
- I would retain findings 3 and 4 within the settled scope.

## Removals and uncertainty

- **Duplicate removed:** Both F6 submissions describe the same defect.
- **Unsupported scope conclusion:** Remove f18a's blanket classification of the fixes as implementation-only.
- **Uncertain - a318 F5:** The claim that all three Darwin cases would pass without the exclusion is unproven.
  `changelog_test.go:134` establishes a temporary fixture, but does not establish its physical path or the full probe outcome.
  The unresolved containment checks remain a valid finding.
- **Previously resolved:** Neither submission establishes a recurrence of the original temporary-root or guard-test defects.
  `release-core.sh:282-295` contains the physical exclusion.
  `release_core_test.go:13-51` exercises all five guard mutations.

## New claims

None independently established beyond the five retained findings.

This was a static source review.
No builds, tests, validation commands, archived code execution, or network operations were performed.
