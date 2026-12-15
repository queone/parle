`a97bc4dc10d6f6de` - Retain all three defects.
Reject the blanket scope conclusion.

### Verified defects

- F3 [High] The tag check loses the verified commit identity.
  `internal/canon/assets/build-scan/release-core.sh:263-275` verifies the commit, runs the stack hook,
  then compares the tag with live `HEAD`.
  `internal/canon/assets/overlays/code/stacks/go/build.sh.tmpl:1029-1040` compiles and installs before tagging.
  If `HEAD` advances during that interval, release can tag and push an unapproved commit.
  This violates `govna/ac113-shared-release-core.md:110-111`.

- F4 [Medium] Failed cleanliness checks can pass as clean.
  `internal/canon/assets/build-scan/release-core.sh:143,235` tests output without checking command success.
  A failed `git status` with empty output lets release or retry continue without establishing cleanliness.
  This violates `govna/ac113-shared-release-core.md:13-17`.

- F5 [Medium] Rename detection can hide an unplanned deletion.
  `internal/canon/assets/build-scan/release-core.sh:510-534` accepts optional destinations.
  `internal/canon/assets/overlays/code/stacks/terraform/build.sh.tmpl:451-452` permits lockfile paths.
  With rename detection enabled, moving a tracked file to a new optional lockfile can hide its source deletion.
  Prep can accept that deletion, contrary to `govna/ac113-shared-release-core.md:23-28`.

### Other claims

- F1 [Medium] Retain "resolved for the reported cases" as a static assessment.
  `internal/canon/assets/build-scan/release-core.sh:282-295,301-308,346-352` resolves and excludes local roots.
  `internal/canon/assets/overlays/code/stacks/go/build.sh.tmpl:1045-1051,1283-1289` applies the same correction.

- F2 [Medium] Retain the five-guard coverage claim.
  `internal/buildtest/release_core_test.go:15-52` injects all five mutations and checks refusal before push.
  `internal/buildtest/build_test.go:3354-3362,3833-3839` supplies all five stacks.

- Retain the numbering qualification.
  `govna/ac113-shared-release-core.md:65-67` already assigns F3 [Low] and F4 [Low] to different corrections.

### Rejected overstatement

- Reject "No Director decision needs reopening."
  `govna/ac113-shared-release-core.md:91-94` explicitly excludes Go release behavior changes except temporary-root handling.
  The proposed shared F3 and F4 fixes change Go release behavior.

### Unverified claims

- Runtime success and guard-removal sensitivity remain unverified.
  Static inspection establishes test coverage.
  It cannot establish passing results or mutation sensitivity under AT10.

### Additions

- F4 also affects `internal/canon/assets/overlays/code/stacks/go/build.sh.tmpl:1188-1191`
  and `build.sh:1224`.
  The pre-compilation cleanliness check also ignores failed `git status` commands.
  Retain this under F4 to avoid duplicate findings.

### Fix scope

1. F3 and F4 require implementation fixes.
   Recommend Director approval for the Go release behavior changes.
   Both defects already existed in `base/internal/canon/assets/overlays/code/stacks/go/build.sh.tmpl:1185,1213-1224,1280`.

2. F5 fits the approved prep scope.
   Use `git diff --no-renames --name-only` and cover the optional-lockfile move.
   The inherited comparison appears at `base/internal/canon/assets/overlays/code/stacks/go/build.sh.tmpl:1667`.

No numbered defect was removed.
