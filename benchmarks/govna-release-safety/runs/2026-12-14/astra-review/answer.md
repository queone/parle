1. **F3 [Medium] - Release can push an unverified commit.**
   `internal/canon/assets/build-scan/release-core.sh:263-275`
   The tag guard compares the tag with the current `HEAD`.
   If `HEAD` advances after verification but before tagging, both can identify the same unapproved commit.
   Capture the verified commit ID and require both references to match it before pushing.
   Add a regression that advances `HEAD` in `_release_stack_after_commit` and requires refusal before push.

2. **F4 [Medium] - Failed cleanliness checks can allow a release.**
   `internal/canon/assets/build-scan/release-core.sh:143-146,235-238`
   Both checks treat empty `git status` output as clean, even when the command fails.
   A failed inspection can therefore permit tagging and pushing.
   Check the exit status explicitly before accepting empty output.
   Add regressions for failed inspections after commit and during retry.

3. **F5 [Medium] - Rename detection can hide an unplanned deletion.**
   `internal/canon/assets/build-scan/release-core.sh:510-531`
   `git diff --name-only` can report only the destination of a detected rename.
   Moving an unrelated tracked file to an optional lockfile path can therefore pass prep.
   Use `git diff --no-renames --name-only` and add a regression covering that move.

4. **F6 [Low] - First-commit retries can display an empty file list.**
   `internal/canon/assets/build-scan/release-core.sh:190-192`
   `internal/buildtest/release_core_test.go:365-368`
   `git diff-tree` omits root commit changes without `--root`.
   The retry test checks the reuse message but misses the empty review list.
   Add `--root` and assert that the unborn retry displays a known candidate file.

**F1 and F2 are resolved as originally reported.**
The temporary-root correction covers all five stacks, including Go's wrappers and Rust's validation token.
The five adversarial regressions exercise their specific guards and prohibit push attempts.

All four new findings are implementation-only fixes under the existing safety requirements.
I recommend correcting them before Ratify.
No settled Director decision needs reopening.

This was a read-only source and diff review.
I did not repeat validation.
