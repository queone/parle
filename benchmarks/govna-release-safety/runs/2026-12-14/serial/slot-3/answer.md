F1 and F2 are resolved as reported.
I found three remaining safety gaps.
The reviewed AC already records F3 and F4 as corrected, so I continued at F5.

1. **F5 [High] - Release can push an unverified commit.**
   `internal/canon/assets/build-scan/release-core.sh:263-275` verifies the commit, runs the stack hook, then compares the tag against the current `HEAD`.
   If `HEAD` moves during that interval, the tag and `HEAD` can agree on an unverified commit.
   `internal/buildtest/release_core_test.go:38` replaces the hook with a no-op.
   Save the verified commit ID and require both `HEAD` and the peeled tag to match it before pushing.
   Add a regression that moves `HEAD` inside the hook.

2. **F6 [Medium] - Failed cleanliness checks can permit release.**
   `internal/canon/assets/build-scan/release-core.sh:143-146,235-238` checks only the output of `git status`.
   A failed command with empty output passes both guards.
   Capture the command status separately, as lines 158-161 already do.
   Add failure-injection cases for fresh commits and retries.

3. **F7 [Medium] - Rename detection can hide an unplanned deletion during prep.**
   `internal/canon/assets/build-scan/release-core.sh:510-531` uses `git diff --name-only` with rename detection enabled by default.
   Moving an unrelated tracked file to an optional lockfile path can report only the allowed destination.
   Prep can then accept the missing source file.
   Add `--no-renames` and cover this case in `internal/buildtest/release_core_test.go:485-549`.

All three are implementation fixes under the approved safety requirements.
No new Director decision is needed.
I recommend correcting them before Ratify.

Reviewed source and the supplied diff only.
I did not repeat validation.
