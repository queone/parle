F1 and F2 are resolved as reported.
Four additional findings remain in the shared core.

1. **F3 [Medium] - Tag verification can accept an unverified commit.**
   `internal/canon/assets/build-scan/release-core.sh:263-275`
   The guard compares the tag with the current `HEAD`.
   If `HEAD` moves after verification and before tagging, both can identify the same unapproved commit.
   Save the verified commit ID and require both `HEAD` and the peeled tag to match it before pushing.
   Add a regression that moves `HEAD` inside the post-commit hook.

2. **F4 [Medium] - Failed Git status checks can pass as clean.**
   `internal/canon/assets/build-scan/release-core.sh:143-146,235-238`
   Both checks accept empty output when `git status` fails without writing to stdout.
   Release can proceed without establishing cleanliness.
   Check the command's exit status before examining its output.
   Add failure-injection cases for ordinary commits and retries.

3. **F5 [Medium] - Rename detection can hide an unplanned deletion.**
   `internal/canon/assets/build-scan/release-core.sh:510-531`
   `git diff --name-only` reports only the destination of a detected rename.
   Moving an unrelated tracked file to a permitted lockfile path can therefore pass prep.
   Add `--no-renames` and a regression that moves a tracked file to an optional lockfile path.

4. **F6 [Low] - First-commit retries display an empty file list.**
   `internal/canon/assets/build-scan/release-core.sh:190-192`
   `internal/buildtest/release_core_test.go:365-368`
   `git diff-tree` omits root commit changes without `--root`.
   The retry test checks the reuse message but never requires the candidate filename.
   Add `--root` and assert that the unborn retry displays `notes.txt`.

All four are implementation fixes under the existing safety requirements.
No new Director decision is needed.

The AC already uses F3 and F4 for earlier corrections.
I followed the requested numbering for this review.

Read-only source and diff review only.
No validation repeated.
