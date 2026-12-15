`2c4350c63ba1d874` - Retain F5, F6 and a qualified F7.
I found three additional implementation defects.
The submission's conclusion that no implementation defect remains does not hold.

## Retained findings

1. **F5 [Medium] Retry-path and no-candidate regression gaps.**
   `internal/canon/assets/build-scan/release-core.sh:176-185,234-247` contains the refusal checks.
   `internal/buildtest/build_test.go:180` binds the retry claim to `TestReleaseCoreCandidateAndRetry`.
   `internal/buildtest/release_core_test.go:320-338,365-376` exercises candidate mutation and successful retry.
   It lacks targeted negative cases for the retry guards and empty candidate.
   A regression could permit reuse of an unapproved commit.
   This exceeds AT10's explicit mutation list but remains a valid coverage finding.

2. **F6 [Low] The `y` or `Y` restriction lacks a binding and regression.**
   `govna/canon-spec.md:328` states the restriction.
   `internal/buildtest/build_test.go:167-185` omits its binding.
   The cancellation cases at lines 3751, 3777 and 3815 use `n` or empty input.
   `base/internal/canon/assets/overlays/code/stacks/swift/build.sh.tmpl:1022` accepted `yes` and `YES`.
   Restoring that behavior could escape these tests.

3. **F7 [Low] Containment assertions can miss physical paths inside the worktree.**
   `internal/buildtest/build_test.go:5083` and `internal/buildtest/changelog_test.go:134` use `t.TempDir()`.
   `internal/buildtest/release_core_test.go:92,127-129,179-180` compares paths without resolving both sides.
   `internal/canon/assets/build-scan/release-core.sh:284-289` resolves physical paths.
   A `/var` fixture and its `/private/var` equivalent can therefore appear unrelated.
   Retain the conditional defect and the qualification that indirect coverage remains.

## Additional findings

4. **F8 [Medium] Failed cleanliness checks can authorize release.**
   `internal/canon/assets/build-scan/release-core.sh:143-146,235-238` tests only the output of `git status`.
   A failed command with empty output satisfies the clean-tree condition.
   Release can continue after a commit or retry without establishing cleanliness.
   The initial check at lines 158-161 correctly handles command failure.
   The defect already exists in `base/internal/canon/assets/overlays/code/stacks/go/build.sh.tmpl:1185,1280`.
   The shared core extends it to every stack.

5. **F9 [Medium] Tag verification can accept a different commit from the verified commit.**
   `internal/canon/assets/build-scan/release-core.sh:263-275` verifies the commit, runs stack work, then compares the tag with current `HEAD`.
   `internal/canon/assets/overlays/code/stacks/go/build.sh.tmpl:1029-1039` performs compilation and installation before tagging.
   If `HEAD` moves during that interval, the tag and current `HEAD` can agree on an unverified commit.
   The release can push that commit despite `govna/canon-spec.md:330`.
   `base/internal/canon/assets/overlays/code/stacks/go/build.sh.tmpl:1222-1224` contains the same comparison.

6. **F10 [Medium] Rename detection can conceal an unplanned deletion during prep.**
   `internal/canon/assets/build-scan/release-core.sh:510-534` checks paths from `git diff --name-only`.
   With rename detection enabled, a rename can report only its destination.
   Rust allows `Cargo.lock` at `internal/canon/assets/overlays/code/stacks/rust/build.sh.tmpl:1337`.
   Terraform allows lockfile destinations at `internal/canon/assets/overlays/code/stacks/terraform/build.sh.tmpl:451-452`.
   Renaming an unrelated tracked file to an allowed lockfile can hide its deletion from the comparison.
   This violates `govna/ac113-shared-release-core.md:23-28`.

## Rejected overstatements

- **F5** - Remove the assertion that deleting any guard leaves the entire suite green.
  Missing targeted coverage does not establish that mutation result.
- **F5** - Rewording a commit changes its identity.
  The check at `internal/canon/assets/build-scan/release-core.sh:239-242` rejects it before the message check.
  A normal amend cannot isolate the latter guard.
- **F6** - Retain the missing restriction test.
  Remove the claim that all 16 bullets were moved.
  `tracked.patch:1217-1232` includes newly introduced requirements.
- **F7** - Remove the unconditional claim that containment assertions cannot fire on macOS.
  The failure depends on different path spellings.
- **Overall** - Remove the conclusion that every remaining correction is test-only.
  F8-F10 require implementation changes.

## Unverified claims

- **F1 [Medium]** - The correction is supported by inspection.
  `internal/canon/assets/build-scan/release-core.sh:282-314,344-355` resolves external roots and installs cleanup traps.
  `internal/canon/assets/overlays/code/stacks/go/build.sh.tmpl:1045-1057,1283-1294` applies the same approach.
  F7 limits confidence in the direct containment evidence.
- **F2 [Medium]** - The five requested mutations and refusal assertions exist at `internal/buildtest/release_core_test.go:15-55`.
  The temporary-index distinction agrees with `internal/canon/assets/build-scan/release-core.sh:113-122,255-257`.
  Actual guard-removal results remain unverified.
- **Other checks** - The lockfile exceptions, DOC annotation, Swift snapshot ordering, history correction and version declarations agree with the submission.
  The claim that the `plan.md` change predates this work lacks evidence.
  `tracked.patch:3067-3084` establishes only the change itself.
- The supplied files cannot establish prior review activity, plan mode, or the machine's actual fixture paths.

## Fix scope

- **F5-F7** - Test and binding corrections fit `govna/ac113-shared-release-core.md:86-87`.
  Changing AT10 itself requires a separate AC decision.
- **F8-F9** - Retain both defects despite the Go behavior exclusion at `govna/ac113-shared-release-core.md:94`.
  Correcting them across every stack requires approval to change Go's existing behavior.
- **F10** - Correcting the new optional-lockfile comparison fits the planned-path requirement.
  Any broader Go behavior change remains subject to the same exclusion.

I inspected `reviewed/`, `base/` and `tracked.patch` read-only.
I ran no builds, tests, validation, archived code or network operations.
