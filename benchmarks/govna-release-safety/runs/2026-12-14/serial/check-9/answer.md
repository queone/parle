`d3484ed5861f4c8d` - Retain F5, F6 and F7 with qualifications.
F1 and F2 are corrected in the source.
Two additional Medium defects prevent accepting the overall verdict.

All references below are relative to `reviewed/` unless marked otherwise.
`release-core.sh` refers to `internal/canon/assets/build-scan/release-core.sh`.

## Retained findings

1. **F5 [Low] - The worktree assertion can accept internal paths.**

   `internal/buildtest/release_core_test.go:126-130,179` compares physical temporary paths with unresolved fixture paths.

   `internal/buildtest/changelog_test.go:125-134` and `internal/buildtest/build_test.go:5081-5083` confirm all five fixtures use `t.TempDir()`.

   `release-core.sh:284-290` resolves physical paths.
   When the fixture uses a symlinked prefix, `filepath.Rel` can classify an internal directory as external.

   The direct probe at `internal/buildtest/release_core_test.go:91-92` also uses unresolved `$PWD`.

   Fix scope - Test-only, within AT9.
   Resolve the fixture directory before comparison.

2. **F6 [Low] - Missing approval regression and spec bindings.**

   `release-core.sh:217-231` implements the required `y` and `Y` restriction.
   `govna/canon-spec.md:328` states it.
   `internal/buildtest/build_test.go:168-185` omits its binding.

   No identified regression distinguishes `yes` from `y` or establishes uppercase `Y` acceptance.
   Restoring the former Swift acceptance could escape the behavioral tests.

   Retain the related missing lockfile bindings for `govna/canon-spec.md:448,461`.
   `internal/buildtest/release_core_test.go:486-545` exercises their behavior.

   Fix scope - Test-only.
   Add approval cases and bindings.
   AC113:86 explicitly requires bindings for moved claims.
   It does not expressly require every newly added claim to have one.

3. **F7 [Low] - Prep compares paths using quoted names and rename detection.**

   `release-core.sh:384-387,493-503,510-533` compares literal planned paths with formatted `git diff` output.
   `internal/canon/assets/build-scan/ac-cleanup.sh:16-26` accepts non-ASCII AC filenames.

   With default quoting, a planned `govna/ac12-café.md` deletion can trigger refusal after prep writes its changes.

   With rename detection enabled, an unplanned deletion paired with a sufficiently similar new optional lockfile can escape detection.
   This remains an unlikely but valid failure case.

   `base/internal/canon/assets/overlays/code/stacks/go/build.sh.tmpl:1667` confirms the inherited comparison.
   AC113 extends its reach.

   Fix scope - Shared prep implementation and regression tests.
   Disable rename detection and use unambiguous path handling.
   The proposed `core.quotePath=false` addresses non-ASCII quoting but leaves other escaped filenames unresolved.

## Additional findings

4. **F8 [Medium] - A failed cleanliness check can authorize release.**

   `release-core.sh:143-146,235-238` checks whether `git status` produced empty output while discarding its exit status.

   If `git status` fails without stdout, both checks accept the result as clean.
   Release can proceed to tagging and pushing without establishing cleanliness.

   `release-core.sh:158-162` already distinguishes command failure during the initial status check.

   This violates `govna/ac113-shared-release-core.md:13-17`.
   The behavior existed in `base/internal/canon/assets/overlays/code/stacks/go/build.sh.tmpl:1185,1280`.

   Fix scope - Shared release implementation and adversarial tests.
   Changing Go release behavior requires a scope decision under AC113:94.

5. **F9 [Medium] - The tag check does not preserve the verified commit identity.**

   `release-core.sh:129-146,263-275` verifies the commit, runs the stack's post-commit hook, then compares the tag with current `HEAD`.

   `internal/canon/assets/overlays/code/stacks/go/build.sh.tmpl:1029-1039` runs compilation and installation before tagging.

   If `HEAD` moves during that interval, the tag and current `HEAD` can agree on an unverified commit.
   Both pushes can proceed.

   `internal/buildtest/release_core_test.go:23,38` tests a displaced tag while disabling the post-commit hook.
   It does not cover movement of both references.

   This violates AC113:110-111.
   The comparison was inherited from `base/internal/canon/assets/overlays/code/stacks/go/build.sh.tmpl:1225`.

   Fix scope - Preserve the verified commit ID and require both references to match it.
   Changing Go release behavior requires the same scope decision as F8.

## Accepted corrections

- **F1 [Medium] - Corrected.**
  `release-core.sh:282-315,344-354` resolves external roots, exports `TMPDIR` and installs cleanup traps.
  Go's wrappers at `internal/canon/assets/overlays/code/stacks/go/build.sh.tmpl:1045-1057,1283-1289` use the resolver.
  Terraform and DOC early returns retain EXIT cleanup.
  F5 concerns the regression evidence.

- **F2 [Medium] - Corrected.**
  `internal/buildtest/release_core_test.go:15-56` supplies five distinct mutations, matching refusal messages, push interception and remote checks.
  `internal/buildtest/build_test.go:171-174` contains the four bindings.
  The source supports guard-specific failure detection.

- **F3 [Low] and F4 [Low] - Correction status supported.**
  AC113:65-67,134 records both corrections.
  Rust manifest allocation appears at `internal/canon/assets/overlays/code/stacks/rust/build.sh.tmpl:841-851`.
  `internal/buildtest/release_core_test.go:144-190,193-240` covers refusal cleanup and printed-token reuse.

## Rejected overstatements

- **F5:** Remove the categorical macOS claim.
  The failure depends on differing physical and lexical prefixes.
  The direct probe also lacks guaranteed physical normalization.

- **F6:** Remove the claim that every prompt test uses `n` or `--yes`.
  `internal/buildtest/build_test.go:1940,1957,2107` supplies lowercase `y`.

- **F7:** Remove the implication that changing Go prep necessarily requires expanded approval.
  AC113:94 excludes Go release behavior.
  AC113:52-59 expressly covers the shared prep comparison.

- **Overall verdict:** Remove the assertion that no Medium defects remain.
  F8 and F9 independently contradict it.

## Other claims

- The version declarations agree at `internal/canon/canon.go:15`, `govna/metadata.txt:2` and `govna/canon-baseline.txt:2`.
  The recorded root and Go render hashes agree at `govna/canon-baseline.txt:8` and `internal/canon/testdata/render-golden.txt:21`.

- `history.md:5,20-21` contains the approved correction.
  `tracked.patch:1302-1316` confirms its wording.

- `tracked.patch:3067` shows only the `### Open` heading move in `plan.md`.
  Its claimed pre-existing origin remains unverified.

- Both misplaced Swift comments are supported by `internal/canon/assets/overlays/code/stacks/swift/build.sh.tmpl:903,922-923,963-966`.
  Retain them as editorial observations without defect severity.

- Claims about unavailable plan tools and prior execution are unverified and irrelevant to defect disposition.
  The assertion that no further Director decisions remain conflicts with F8 and F9's fix scope.

**Not checked:** Runtime behavior, actual root-file hash, generated output, guard-removal experiments and AT8.
The review used static inspection only.
