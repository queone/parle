`a4aa8e97561efb11` - Retain F5, F6, and F7 at their reported severities.
Reject the blanket scope claim.

### Verified defects

- **F5 [High] - Release can push an unverified commit.**
  `internal/canon/assets/build-scan/release-core.sh:263-275` verifies the commit before the stack hook.
  The tag check compares against the current `HEAD`, so both can identify a different commit.
  This violates AT5 at `govna/ac113-shared-release-core.md:110-111`.
  `internal/buildtest/release_core_test.go:38` replaces the hook with a no-op.
  Retain the proposed commit-ID check and regression.

- **F6 [Medium] - Failed cleanliness checks can permit release.**
  `internal/canon/assets/build-scan/release-core.sh:143-146,235-238` discards the exit status of `git status`.
  Empty output on failure passes both guards.
  A fresh release or retry can proceed without establishing cleanliness.
  Lines 158-161 demonstrate the correct failure handling.
  Retain both proposed failure-injection cases.

- **F7 [Medium] - Rename detection can hide an unplanned deletion during prep.**
  `internal/canon/assets/build-scan/release-core.sh:510-531` compares names without disabling rename detection.
  When Git recognizes a rename to an absent optional lockfile, the output can omit the deleted source.
  Prep can accept that unplanned deletion, violating AT6 at `govna/ac113-shared-release-core.md:113-116`.
  `internal/buildtest/release_core_test.go:486-549` lacks this case.
  Retain `--no-renames` and the proposed regression.

### Prior findings

- **F1 [Medium]** - The correction is present in `internal/canon/assets/build-scan/release-core.sh:282-307,346-351`.
  Go's wrappers also use the external root at `internal/canon/assets/overlays/code/stacks/go/build.sh.tmpl:1045-1051,1283-1289`.
- **F2 [Medium]** - `internal/buildtest/release_core_test.go:15-54` covers all five corruption cases and checks refusal before push.
- **F3 [Low]** - `internal/canon/assets/overlays/code/stacks/rust/build.sh.tmpl:841-851` moves token scratch outside the worktree.
  `internal/buildtest/release_core_test.go:195-238` checks the printed token at prep.
- **F4 [Low]** - `internal/buildtest/release_core_test.go:146-187` injects prep refusal and checks scratch cleanup across stacks.

The AC records F1-F4 as corrected at `govna/ac113-shared-release-core.md:134`.

### Rejected overstatement and fix scope

- Reject "all three are implementation fixes" and "No new Director decision is needed."
  `govna/ac113-shared-release-core.md:91-94` explicitly excludes changes to Go's release behavior except F1.
- **F5 and F6** already exist in `base/internal/canon/assets/overlays/code/stacks/go/build.sh.tmpl:1185,1213-1225,1280`.
  Their shared fixes change Go's release behavior.
  Director approval is needed for that scope change.
- **F7** also exists in the base Go template at line 1667.
  The exclusion covers Go release behavior.
  The prep correction falls within AC113's planned-path requirement at lines 21-28 and 55-59.

### Unverified claims and additions

- Runtime success of F1-F4 remains unverified.
  Source inspection supports the corrections.
- The prior review's assertion that it did not repeat validation cannot be independently verified.
- No additional defects or duplicate findings.
  No numbered defect removed.

I recommend resolving F5-F7 before Ratify, with explicit approval for the Go release changes.
