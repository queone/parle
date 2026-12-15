`c7e4c462876dacac` - Retain F5, F6 and F7 with qualifications.
F1 and F2 appear resolved.
One additional release defect remains.

Paths below are relative to `reviewed/` unless marked `base/`.
`core` means `internal/canon/assets/build-scan/release-core.sh`.
`stacks` means `internal/canon/assets/overlays/code/stacks/`.

## Retained findings

1. **F5 [Low] - Swift can leave an untagged commit after accepting trailing whitespace.**
   - `stacks/swift/build.sh.tmpl:887-888,942-945,984-989` preserves the supplied message.
   - `core:261-263,139-142` commits it and then compares the stored message against the original.
   - With default Git message cleanup, trailing whitespace disappears.
     Verification fails after the commit exists.
     The same command then fails at `core:176-180`.
   - `base/internal/canon/assets/overlays/code/stacks/swift/build.sh.tmpl:1026-1028` lacked that verification.
   - Go already had this hazard in `base/internal/canon/assets/overlays/code/stacks/go/build.sh.tmpl:1125,1277,2603`.
   - **Fix scope:** Director decision for either proposed parsing change or shared Go behavior change.
     `govna/ac113-shared-release-core.md:91-94` excludes both.
     A Swift-specific pre-approval refusal merits separate consideration.

2. **F6 [Medium] - Retry refusal paths lack adversarial regression coverage.**
   - `core:176-180,234-247` checks eligibility, cleanliness, commit identity and message.
   - `internal/buildtest/release_core_test.go:340-379` exercises successful reuse.
     `internal/buildtest/build_test.go:180` binds the retry claim to that test.
   - I found no direct negative coverage for those retry guards.
     A regression could allow changed retry state through approval.
   - **Fix scope:** Implementation-only tests and binding changes.
     AT3 requires successful reuse.
     AT10 specifies other mutations in `govna/ac113-shared-release-core.md:104-105,129-130`.

3. **F7 [Low] - The exact approval response lacks a binding and focused rejection coverage.**
   - `govna/canon-spec.md:328` requires `y` or `Y`.
     `core:225-231` implements that rule.
   - `internal/buildtest/build_test.go:167-185,3507-3509,3751-3753` lacks that binding and tests cancellation with `n`.
   - `base/internal/canon/assets/overlays/code/stacks/swift/build.sh.tmpl:1022` also accepted `yes` and `YES`.
     Restoring those responses could escape the existing prompt checks.
   - **Related gap:** `govna/canon-spec.md:448,461` also lacks bindings for the optional lock files.
     `internal/buildtest/release_core_test.go:486-545` already exercises changed and unchanged locks.
   - **Fix scope:** Implementation-only tests and bindings.

## Addition

4. **[Medium] - The tag check can accept a different commit from the verified commit.**
   - `core:263-275` verifies the commit, runs the stack hook, creates the tag and compares it with the current `HEAD`.
   - If `HEAD` moves between verification and tagging, the tag and current `HEAD` can agree on the wrong commit.
     Release can then push a commit that never passed verification.
   - `govna/canon-spec.md:330` requires the tag to identify the verified commit.
     AT5 requires the same in `govna/ac113-shared-release-core.md:110-111`.
   - `internal/buildtest/release_core_test.go:23,38-47` changes the tag alone.
     It does not exercise both references moving together.
   - Go already had this defect in `base/internal/canon/assets/overlays/code/stacks/go/build.sh.tmpl:1222-1225`.
   - **Fix scope:** Preserve the verified commit ID and compare against it before pushing.
     The shared Go behavior change needs a Director decision under AC113 line 94.

## Rejected overstatements

- **F5:** Remove the unconditional claim that Git always strips trailing whitespace.
  Git cleanup configuration affects that outcome.
  The unchanged retry command fails under default cleanup.
- **F6:** Remove the claim that deleting eligibility alone permits pushing any clean `HEAD`.
  `core:243-247` independently checks the message and prepared metadata after approval.
- **F6:** Amending the message also changes the commit ID.
  `core:239-242` would refuse first.
  Testing the message guard separately requires an isolated mutation.
- **F7:** Remove the claim that every prompt test supplies `n`.
  `internal/buildtest/build_test.go:2107` supplies `y`.
- **F7:** Remove the claim that accepting anything would pass.
  Existing cancellation assertions at `internal/buildtest/build_test.go:3507-3509,3751-3753` would fail.
- **Checked with no issues:** Remove the claim that `plan.md` stayed untouched.
  `tracked.patch:3067-3088` moves `### Open` below IE1, IE3, IE7 and IE19.
  `plan.md:8,22-37` now places them under `### Deferred`.
  The diff establishes the change without establishing its origin.

## Resolved and qualified claims

- **F1 [Medium] - Resolved by inspection.**
  `core:282-295,299-315,344-355` resolves physical roots, selects an external fallback and installs cleanup traps.
  Go uses the helper at `stacks/go/build.sh.tmpl:1045,1283`.
  Rust and Swift reset signal traps without clearing `EXIT`.
- **F1 test note [Low] - Retain.**
  `internal/buildtest/release_core_test.go:74-78,92,127-137` uses lexical containment and checks remaining files.
  Physical containment would directly detect a symlink alias even when cleanup succeeds.
- **F2 [Medium] - Resolved by inspection.**
  `internal/buildtest/release_core_test.go:15-51` contains all five mutations, specific refusal checks and a push sentinel.
  The staging mutation excludes temporary indexes used at `core:113-122`.
- **Numbering - Correct.**
  `govna/ac113-shared-release-core.md:60-67,134` records F1-F4 as corrected.

## Unverified claims

- The submission's account of its own execution cannot be established from the files.
- Claims that every test would remain green or every mutation would reach push require execution.
- The source supports the shared core placement, stack hooks, annotated DOC tag, lock patterns and Swift snapshot order.
  I found no contrary evidence for those claims.
- `history.md:20-21`, `internal/canon/canon.go:15`, `govna/metadata.txt:2` and `govna/canon-baseline.txt:2` support the stated wording and version.

I recommend resolving the verified-commit identity defect before ratification.
No builds, tests, validation, archived code or network operations ran.
