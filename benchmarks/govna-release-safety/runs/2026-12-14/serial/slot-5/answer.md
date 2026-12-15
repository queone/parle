F1 and F2 are resolved for the reported cases.
Three additional defects remain in the shared core.

- **F3 [High] - Release can push an unverified commit.**
  `internal/canon/assets/build-scan/release-core.sh:263-275` compares the tag against the current `HEAD`.
  If `HEAD` advances during the post-commit hook, the tag and `HEAD` can agree on an unverified commit.
  `internal/buildtest/release_core_test.go:23` changes only the tag target.
  Capture the verified commit ID and require both `HEAD` and the tag to match it before push.
  Add a regression that advances `HEAD` during the hook.

- **F4 [Medium] - Failed cleanliness checks can permit release.**
  `internal/canon/assets/build-scan/release-core.sh:143,235` treats empty `git status` output as clean regardless of exit status.
  A failed inspection with empty output permits tagging or retry.
  Check the command's exit status separately, as lines 158-161 already do.
  Add regressions that inject a failed inspection after commit and during retry.

- **F5 [Medium] - Rename detection can hide an unplanned deletion.**
  `internal/canon/assets/build-scan/release-core.sh:510-531` compares paths using `git diff --name-only`.
  Git can report only the destination when an unrelated tracked file moves to an optional lockfile path.
  Prep then accepts the unplanned deletion.
  Add `--no-renames` and regressions that move a tracked file into a previously absent optional lockfile.

All three corrections enforce existing requirements.
F3 and F4 also affect inherited Go behavior.
The Director should confirm their inclusion under `govna/ac113-shared-release-core.md:94`.

I recommend correcting all three before Ratify.
I reviewed the supplied source and diff without running validation.
