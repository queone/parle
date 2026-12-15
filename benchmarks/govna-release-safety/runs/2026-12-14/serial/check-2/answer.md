`6810be5ff8d2b964` - Retain F5 [Low], with a narrower claim.
F1 and F2 are resolved for their specified cases.
I found three additional defects.
I would withhold a clean Ratify.

## Retained findings

- **F5 [Low, test-only, implementation-only fix] - Verified, conditional.**
  `internal/buildtest/release_core_test.go:127-129,179-180` compares unresolved fixture paths with physical paths.
  `internal/buildtest/build_test.go:5083` and `internal/buildtest/changelog_test.go:134` use `t.TempDir()`.
  `internal/canon/assets/build-scan/release-core.sh:285-290` returns physical paths.
  When `/var` aliases `/private/var`, `filepath.Rel` can classify an in-tree directory as external.
  Both tests share this defect.
  Resolve the fixture directory before comparing paths.

## Resolved findings

- **F1 [Medium] - Verified for the specified temporary-root cases.**
  `internal/canon/assets/build-scan/release-core.sh:282-315,344-356` resolves roots, rejects in-tree paths,
  tries external fallbacks and exports `TMPDIR`.
  `internal/canon/assets/overlays/code/stacks/go/build.sh.tmpl:1045-1057,1283-1295` covers Go.
  `build.sh:1081,1319,2840-2853` carries the correction.
  Rust, Swift, Terraform and DOC scope their prep exports locally.

- **F2 [Medium] - Verified by source tracing.**
  `internal/buildtest/release_core_test.go:15-56` exercises all five mutations across all five profiles.
  `internal/buildtest/build_test.go:3354-3362,3833-3839` establishes profile coverage.
  The staged-tree mutation bypasses temporary indexes.
  Removing that guard produces the wrong refusal.
  Removing each other guard reaches the intercepted push.
  The compile stub prevents Go's later checks from masking the result.
  `internal/buildtest/build_test.go:171-175` contains the claimed bindings.

- **F3 [Low] - Supported.**
  `internal/canon/assets/overlays/code/stacks/rust/build.sh.tmpl:841-851,1248,1402-1406` covers manifest and prep scratch.
  `internal/buildtest/release_core_test.go:195-243` checks the printed token and rejects fallback validation.

- **F4 [Low] - Supported for handled process exits.**
  `internal/buildtest/release_core_test.go:146-191` injects refusal and checks cleanup after process exit.
  `internal/canon/assets/build-scan/release-core.sh:329-355` supplies the cleanup trap.
  Terraform and DOC rely on that trap for early returns.
  `govna/ac113-shared-release-core.md:65-67,134` records F3 and F4 as corrected.

## Additions

1. **Medium - Failed cleanliness checks can permit release.**
   `internal/canon/assets/build-scan/release-core.sh:143-146,235-238` tests whether `git status` prints anything.
   A failed command with empty output satisfies both checks.
   Release can proceed without establishing cleanliness after commit or during retry.
   Lines `158-161` correctly check the command's exit status during initial inspection.
   The defect already exists in `base/internal/canon/assets/overlays/code/stacks/go/build.sh.tmpl:1185,1280`.
   AC113 extends it to the other stacks.
   It conflicts with `govna/canon-spec.md:325,329`.

2. **Medium - The tag check can accept a different commit.**
   `internal/canon/assets/build-scan/release-core.sh:263-275` verifies the commit, runs the stack hook,
   creates the tag and compares it with the current `HEAD`.
   It never saves the verified commit ID for that comparison.
   If `HEAD` moves between verification and tagging, both references can identify the replacement commit.
   Release can then push an unverified commit.
   The retry path has the same gap after lines `239-248`.
   This inherits the comparison at `base/internal/canon/assets/overlays/code/stacks/go/build.sh.tmpl:1224`.
   It conflicts with `govna/canon-spec.md:330`.

3. **Low - Four plan items move to Deferred without recorded reasons.**
   `base/plan.md:22` places IE1, IE3, IE7 and IE19 under Open.
   `plan.md:8,22-37` places them under Deferred.
   `govna/development-cycle.md:45-47` requires a Director decision and a recorded reason for each deferral.
   The four entries lack those reasons.
   The heading move changes their status despite leaving their text intact.

## Rejected overstatements

- **F5 is always vacuous on macOS.**
  Remove "always."
  The failure requires different path spellings.
  A fixture already rooted under `/private/var` avoids that mismatch.

- **F5's functional checks always catch the regression.**
  Remove that guarantee.
  `internal/canon/assets/build-scan/release-core.sh:113-122,250-253,490-491,547-548` captures Git-visible changes.
  Ignored scratch can escape both snapshots.
  The refusal test also stops before final verification.
  Exit codes 24 and 25 identify probe stages, not guaranteed failure causes.

- **The spec matches every binding.**
  Narrow this claim.
  `govna/canon-spec.md:328` requires only `y` or `Y`.
  `internal/canon/assets/build-scan/release-core.sh:223-230` implements it.
  `internal/buildtest/build_test.go:166-185` lacks a corresponding shared parity binding.

- **The plan change is only a heading move.**
  Retain the literal diff description.
  Remove the implication that it has no substantive effect.
  Addition 3 explains the change.

- **F5 can be deferred without affecting Ratify.**
  `AGENTS.md:385-390` directs inline correction and revalidation for implementation-only findings.
  The stated unrestricted deferral does not follow those rules.

## Unverified claims

- **No blocking findings, no regression in six scripts, and no Director-owned decisions.**
  The additions prevent those conclusions.
  Static inspection also cannot establish AT8 or actual runtime outcomes.

- **Every intercepted push makes `remoteRefs` redundant.**
  The current probe intercepts ordinary `git push` calls at `internal/buildtest/release_core_test.go:39-41`.
  Lines `50-52` independently detect remote changes if a later implementation bypasses that function.
  Retain the assertion.

## Other verified claims

- Canon version `0.128.0` agrees across `internal/canon/canon.go:15`, `govna/metadata.txt:2`
  and `govna/canon-baseline.txt:2`.
- `history.md:20-21` makes the replacement required by `govna/ac113-shared-release-core.md:84-85`.
- `tracked.patch` omits the new core and test files.
  Both exist in `reviewed/` and are absent from `base/`.
  I assessed their supplied contents separately.

## Fix scope

1. F5 fits the approved test scope in `govna/ac113-shared-release-core.md:86-87,125-127`.
   I recommend correcting it.
2. Additions 1 and 2 require release behavior changes.
   The shared implementation affects Go, whose behavior AC113 excludes at lines `91-94`.
   I recommend Director review before changing that behavior.
3. Addition 3 falls outside AC113.
   I recommend restoring the previous grouping unless the deferrals and their reasons are confirmed.

Read-only source review only.
No builds, tests, validation, archived code or network operations ran.
