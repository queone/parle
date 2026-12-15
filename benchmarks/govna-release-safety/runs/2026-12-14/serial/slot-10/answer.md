F1 and F2 are resolved for the reported cases.
I found three remaining implementation defects.

1. **F3 [Medium] - Release can push an unverified commit.**
   `internal/canon/assets/build-scan/release-core.sh:263-275`
   The tag check compares against the current `HEAD`, which can move after verification.
   A commit during the post-commit hook can become the release without passing verification.
   Save the verified commit ID and require both `HEAD` and the tag to match it before push.
   Add a regression that advances `HEAD` during the hook.

2. **F4 [Medium] - Clean-tree checks accept failed `git status` commands.**
   `internal/canon/assets/build-scan/release-core.sh:143,235`
   Both checks treat empty output as clean, even when `git status` fails.
   Release can proceed without establishing cleanliness after commit or during retry.
   Check the command's exit status separately, as lines 158-161 already do.
   Add failure injections for both checks.

3. **F5 [Medium] - Prep can miss an unplanned deletion.**
   `internal/canon/assets/build-scan/release-core.sh:510-532`
   Rename detection can make `git diff --name-only` report only the destination.
   Moving an unrelated tracked file to an optional lockfile path can therefore pass verification.
   Add `--no-renames` and test a rename into an optional lockfile path.

The F2 regression exercises all five requested corruptions.
The F1 coverage also includes refusal cleanup, Rust token stability, and Go compiler scratch.

All three findings are implementation-only corrections.
No Director-owned decision needs reopening.

Read-only review completed without running builds, tests, or validation.
