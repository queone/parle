- F3 [High] The tag check compares against live `HEAD`, losing the verified commit identity.
  `internal/canon/assets/build-scan/release-core.sh:263-275`
  If `HEAD` advances during compilation or installation, release can tag and push an unapproved commit.
  Save the verified commit ID and require both `HEAD` and the peeled tag to match it before pushing.
  Add a regression that advances `HEAD` in `_release_stack_after_commit`.

- F4 [Medium] Failed cleanliness checks can pass as clean.
  `internal/canon/assets/build-scan/release-core.sh:143,235`
  A failed `git status` with empty output allows release or retry to continue.
  Check the command's exit status before testing its output.
  Add regressions that inject a failed status check at both points.

- F5 [Medium] Rename detection can hide an unplanned deletion.
  `internal/canon/assets/build-scan/release-core.sh:510`
  `internal/canon/assets/overlays/code/stacks/terraform/build.sh.tmpl:451-452`
  Moving a tracked file to a new optional lockfile path can report only the destination.
  Prep can then accept the missing source file.
  Use `git diff --no-renames --name-only` and add a regression covering that move.

F1 and F2 are resolved for their reported cases.
The adversarial tests exercise all five requested guards across all stacks.

All three remaining findings need implementation fixes.
No Director decision needs reopening.

The reviewed AC already uses F3 and F4 for earlier corrections.
I followed the requested numbering for this review.
