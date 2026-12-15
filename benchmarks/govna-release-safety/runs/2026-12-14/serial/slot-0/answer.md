1. F3 [High] Release can push an unverified commit.
   `internal/canon/assets/build-scan/release-core.sh:263-275`
   The tag check compares against current `HEAD`.
   If `HEAD` advances after verification but before tagging, both references can identify the new commit.
   Save the verified commit ID and require both references to match it before pushing.
   Add a regression that advances `HEAD` in `_release_stack_after_commit`.

2. F4 [Medium] Failed cleanliness checks can pass.
   `internal/canon/assets/build-scan/release-core.sh:143-146,235-238`
   Both checks treat empty output from a failed `git status` as clean.
   A failed inspection can therefore permit tagging and pushing.
   Check the command's exit status before checking its output.
   Inject a failing `git status` with empty output on both release paths.

3. F5 [Medium] Prep can miss an unplanned deletion.
   `internal/canon/assets/build-scan/release-core.sh:510-531`
   Git rename detection can report only the destination under `--name-only`.
   Renaming a tracked file to an allowed lockfile can hide the source deletion.
   Add `--no-renames` and exercise that case in `TestPrepOptionalLockfiles`.

F1 and F2 are resolved as originally reported.
The new regressions exercise the specified mutations and temporary-root cases.

All three remaining findings need implementation corrections under the existing requirements.
No Director decision is needed.

I recommend correcting them before Ratify.
This review used source and diff inspection only.
