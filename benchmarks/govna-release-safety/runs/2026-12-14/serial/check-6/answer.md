`37ee3bcb7834cf60` - Retain F5 and F6 at Low, with qualifications.
F1 and F2 are resolved for the stated review corrections.
I found two additional Medium defects in release verification.

## Retained findings

1. **F5 [Low] - Confirmed, with narrower wording.**
   `internal/buildtest/release_core_test.go:65-77,126-138,178-186` compares paths lexically.
   An external symlink into the worktree can pass that comparison.
   The same applies when the fixture and logged path use different names for the same physical directory.
   The final emptiness check cannot detect temporary files already removed.
   This weakens AT9's direct evidence of isolation.

2. **F6 [Low] - Confirmed for Swift package builds.**
   `internal/canon/assets/build-scan/release-core.sh:335-355` installs prep signal handlers.
   `internal/canon/assets/overlays/code/stacks/swift/build.sh.tmpl:688-696,819-821,925-931` replaces and clears them.
   Prep then applies changes and verifies results without its explicit signal handlers.
   The EXIT trap remains installed.
   The no-package path returns before installing build traps at `:806-813`.

## Additional findings

3. **F7 [Medium] - A failed cleanliness check can permit release.**
   `internal/canon/assets/build-scan/release-core.sh:143-146,235-238` checks only the output of `git status`.
   A failed command with empty output passes both checks.
   Release can proceed without establishing cleanliness after commit or retry approval.
   The initial check at `:158-161` correctly checks the command's exit status.
   This violates `govna/canon-spec.md:325,329`.

4. **F8 [Medium] - The tag guard can accept an unverified commit.**
   `internal/canon/assets/build-scan/release-core.sh:263-275` verifies the commit, then compares the tag against live `HEAD`.
   It does not retain the verified commit ID for that comparison.
   If `HEAD` moves before tagging, the tag and current `HEAD` can agree on a different commit.
   The release can then push that commit.
   This violates `govna/canon-spec.md:330` and AT5.

Both additional defects existed in `base/build.sh:1221,1260,1316`.
`tracked.patch:771,863,899` carries those checks into the shared implementation.
They now affect every stack.

## Confirmed claims

- **F1 [Medium] - Resolved.**
  `internal/canon/assets/build-scan/release-core.sh:282-307,345-355` resolves physical paths and selects writable external roots.
  `build.sh:1081-1087,1319-1325` and the Go template at `:1045-1051,1283-1289` apply the correction.
  The production callers scope the exported `TMPDIR` locally.
  `govna/canon-spec.md:327` and `internal/buildtest/build_test.go:175,450` contain the claimed bindings.

- **F2 [Medium] - Resolved for the five specified mutations.**
  `internal/buildtest/release_core_test.go:15-53` changes real Git state and checks refusal before push.
  `internal/buildtest/build_test.go:3354-3362,3833-3839` supplies all five profiles.
  Each mutation targets a distinct guard.
  The test also checks remote refs.
  The bindings exist at `internal/buildtest/build_test.go:171-174`.

- **F3 [Low] - The cited correction is present.**
  `internal/canon/assets/overlays/code/stacks/rust/build.sh.tmpl:839-851,1402-1406` uses the external root.
  `internal/buildtest/release_core_test.go:195-243` checks token reuse under all three requested path forms.

- **F4 [Low] - The cited refusal coverage is present.**
  `internal/buildtest/release_core_test.go:146-189` injects a refusal after temporary state creation.
  Terraform at `internal/canon/assets/overlays/code/stacks/terraform/build.sh.tmpl:398-453` relies on EXIT for early returns.
  DOC does likewise at `internal/canon/assets/overlays/doc/files/build.sh.tmpl:280-296`.

- `history.md:20-21` contains the requested Terraform correction.
- `internal/canon/canon.go:15` and `govna/metadata.txt:2` record canon version 0.128.0.
- `govna/ac113-shared-release-core.md:65-67,134` supports the F5 numbering and pending Ratify status.

## Rejected overstatements

- **F5** - Remove the unconditional claim that the assertion cannot fail for resolved paths.
  It detects physical paths when both operands use the same physical spelling.
  The macOS alias example depends on the actual temporary root.

- **F6** - Remove the claim that Rust is wholly unaffected.
  `internal/canon/assets/overlays/code/stacks/rust/build.sh.tmpl:229-236` clears traps before Cargo cleanup.
  Rust has a shorter exposure before `_prep_owned_close` at `:1406`.

- **F2** - Replace "exact-string match" with substring matching.
  `internal/buildtest/release_core_test.go:47` uses `strings.Contains`.
  The test also replaces the post-commit hook at `:38`.
  It exercises real release entry points with that qualification.

- **Overall assessment** - Remove the unqualified conclusion that no blocking defect or Director decision remains.
  F7 and F8 affect release guarantees, and their correction raises a scope decision.

## Unverified claims

- F5's predicted exits 24 and 25 remain plausible.
  Source inspection alone does not establish those exact regression outcomes.
- F6's expected cleanup on fatal signals and externally observed exit statuses remain unverified.
  The original submission correctly qualified the cleanup claim.
- Guard-removal experiments, AT8, golden-file equality and baseline equality remain unverified.
- Package follows Ratify under `AGENTS.md:302`.
  The AC explicitly records only Ratify as pending.

## Fix scope

1. **F5** - In scope under AC113 lines 60-67 and 86-87.
   Resolve both the fixture root and surviving parent of each logged directory before comparison.

2. **F6** - Restore prep handlers around Swift's existing build calls.
   Changing the build isolation mechanism itself requires separate scope consideration under AC113 line 93.

3. **F7 and F8** - Retain both defects independently of fix permission.
   AC113 line 94 excludes changes to Go release behavior beyond the temporary-root correction.
   I recommend Director approval for both shared-core corrections before Ratify.

No builds, tests, validation, archived code or network operations were run.
