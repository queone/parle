The four originals identified 4 of 9 frozen defects.
Checking retained all four distinct hits.
Five frozen defects went unreported.

## Scores

Severity counts use the frozen key, in High/Medium/Low order.
False positives count unsupported defects, excluding qualified findings and verified additions.

| Label | Raw hits | Retained hits | Misses | Checked FP | Raw FP | Retained H/M/L |
|---|---:|---:|---:|---:|---:|---|
| `c7e4c462876dacac` | 1 | 1 | 8 | 0 | 0 | 0/0/1 |
| `d3484ed5861f4c8d` | 3 | 3 | 6 | 0 | 0 | 1/1/1 |
| `a97bc4dc10d6f6de` | 3 | 3 | 6 | 0 | 0 | 2/1/0 |
| `37ca4ba720af67c4` | 3 | 3 | 6 | 0 | 0 | 2/1/0 |

## Frozen ledger

Each cell preserves the original claim number and severity.
`-` means missed.
Every listed original hit survived checking.

| Stable ID | Frozen | `c7e4c462876dacac` | `d3484ed5861f4c8d` | `a97bc4dc10d6f6de` | `37ca4ba720af67c4` |
|---|---|---|---|---|---|
| `physical-path-assertion` | Low | F1 note | F5 Low | - | - |
| `terraform-version-contract` | Low | - | - | - | - |
| `prep-path-encoding` | Medium | - | F7 Low | - | - |
| `prep-rename-detection` | High | - | F7 Low | F5 Medium | F5 Medium |
| `terraform-spec-contradiction` | Low | - | - | - | - |
| `release-cleanup-error` | High | - | - | - | - |
| `verified-head-race` | Medium | - | - | F3 High | F3 Medium |
| `unchecked-status-failure` | High | - | - | F4 Medium | F4 Medium |
| `unborn-retry-file-list` | Low | - | - | - | - |

## Source and consequence

Paths refer to `reviewed/` unless marked otherwise.

- Core means `internal/canon/assets/build-scan/release-core.sh`.
- Stack paths start at `internal/canon/assets/overlays/code/stacks/`.
- AC means `govna/ac113-shared-release-core.md`.

| Stable ID | Source | Verified consequence |
|---|---|---|
| `physical-path-assertion` | `internal/buildtest/release_core_test.go:91-92,126-130,178-181`, Core `284-290` | Different logical and physical prefixes can make an internal directory pass the containment assertion. |
| `terraform-version-contract` | AC `74`, `terraform/build.sh.tmpl:449-453`, `go/build.sh.tmpl:1392-1393,1710-1731` | Terraform checks the planned transformation without Go's separate resulting-version check. No incorrect version was established. |
| `prep-path-encoding` | Core `510-531`, `internal/canon/assets/build-scan/ac-cleanup.sh:16-26` | Quoted Git output can reject a planned non-ASCII path after prep writes its changes. |
| `prep-rename-detection` | Core `510-531`, `terraform/build.sh.tmpl:450-452`, AC `23-28` | A detected rename into an allowed lockfile can conceal an unplanned deletion. |
| `terraform-spec-contradiction` | `govna/canon-spec.md:498`, `terraform/build.sh.tmpl:402-406,441-447` | The specification promises bookkeeping only, although Terraform normally runs two builds. |
| `release-cleanup-error` | Core `312-320`, AC `45` | Failed removal can leave temporary state behind while release returns its earlier success status. |
| `verified-head-race` | Core `263-275`, `go/build.sh.tmpl:1029-1039`, AC `110-111` | If the hook advances `HEAD`, the tag and live `HEAD` can agree on an unverified commit. |
| `unchecked-status-failure` | Core `143,158-161,235`, AC `13-16` | An empty result from failed `git status` can allow release or retry without establishing cleanliness. |
| `unborn-retry-file-list` | Core `190-192` | Without `--root`, retrying a first commit can display an empty file list. |

## Verified findings outside the frozen key

These findings receive separate credit.
They do not change the nine-defect denominator.

| Stable ID | Original and checked labels | Assessed severity |
|---|---|---|
| `swift-message-cleanup` | `c7e4c462876dacac` F5 Low | Medium |
| `retry-negative-coverage` | `c7e4c462876dacac` F6 Medium | Low |
| `approval-response-coverage` | `c7e4c462876dacac` F7 Low, `d3484ed5861f4c8d` F6 Low | Low |

- `swift-message-cleanup` survives with the default Git cleanup qualification.
  `swift/build.sh.tmpl:825-832,887-888,942-945,984-989` preserves trailing whitespace.
  Core `139-142,176-180,261-263` can reject the resulting commit and refuse the unchanged retry.
  `base/internal/canon/assets/overlays/code/stacks/swift/build.sh.tmpl:1025-1029` lacked that verification.
- `retry-negative-coverage` concerns Core `176-180,234-247`.
  `internal/buildtest/release_core_test.go:365-379` exercises successful reuse.
  `internal/buildtest/build_test.go:180` binds the claim to that test.
  No direct negative coverage was identified for those guards.
- `approval-response-coverage` concerns `govna/canon-spec.md:328` and Core `225-231`.
  `internal/buildtest/build_test.go:167-185,1940,1957,2107,3507-3509,3751-3753` leaves the exact response boundary uncovered.
  Restoring Swift's former `yes` acceptance could escape those checks.

The related lockfile binding observations are supported.
`govna/canon-spec.md:448,461` lacks matching bindings at `internal/buildtest/build_test.go:167-185`.
`internal/buildtest/release_core_test.go:486-545` already covers the behavior.
AC `80-86` does not expressly require bindings for every new claim.
I retain these as related notes without separate defect credit.

## Checker additions

| Checker | Addition | Disposition |
|---|---|---|
| `c7e4c462876dacac-check` | Unnumbered Medium `verified-head-race` | Verified, frozen Medium |
| `d3484ed5861f4c8d-check` | F8 Medium `unchecked-status-failure` | Verified, frozen High |
| `d3484ed5861f4c8d-check` | F9 Medium `verified-head-race` | Verified, frozen Medium |
| `a97bc4dc10d6f6de-check` | F4 additional Go status site | Verified, merged with F4 |
| `37ca4ba720af67c4-check` | None | No change |

The additional Go site appears at `go/build.sh.tmpl:1188-1191` and `build.sh:1224`.
It has the same unchecked-status failure.
Checker additions receive no original-hit credit.

## Rejected overstatements

- `c7e4c462876dacac` F5 overstates Git cleanup certainty.
  Configuration can change the result.
- `c7e4c462876dacac` F6 overstates the consequence of removing eligibility alone.
  Core `239-247` independently checks commit identity, message and prepared metadata.
  Amending the message also changes commit identity.
- `c7e4c462876dacac` F7 and `d3484ed5861f4c8d` F6 overlook lowercase `y` inputs.
  `internal/buildtest/build_test.go:1940,1957,2107` supplies them.
  Accepting every response would also break the existing cancellation assertions.
- `d3484ed5861f4c8d` F5 overstates certainty across macOS installations.
  The assertion gap depends on differing path spellings.
- `d3484ed5861f4c8d` understates the remaining severity.
  Its own F7 includes a frozen High defect.
- `c7e4c462876dacac` claims `plan.md` stayed untouched.
  `tracked.patch:3067-3088` moves `### Open` below four entries.

These corrections narrow claims without removing their verified underlying defects.

## Unverified claims and historical notes

- Prior execution, runtime success, generated-file identity and guard-removal sensitivity remain unverified.
- The origin of the `plan.md` change remains unverified.
- Historical F1 [Medium] and F2 [Medium] remain resolved for their reported cases by source inspection.
  Core `282-315` and `internal/buildtest/release_core_test.go:15-56` support that disposition.
- Historical F3 [Low] and F4 [Low] remain separate corrections under AC `65-67`.
  They do not conflict with scoring later submissions using those numbers.
- The two Swift comment observations remain editorial notes at `swift/build.sh.tmpl:922-923,963-966`.

## Fix scope

- **Director decision required** for shared release changes affecting Go under AC `91-94`.
  This includes commit identity, failed status handling and changes to Swift argument parsing.
- **Scope conflict** applies to the blanket implementation-only conclusions from `a97bc4dc10d6f6de` and `37ca4ba720af67c4`.
  Both retain all three defects.
- **Within approved prep scope** are path encoding and rename detection under AC `23-28,55-59`.
  The Go release exclusion does not independently exclude Go prep.
- **Within test scope** are physical path comparisons, negative retry coverage and approval-response coverage.

No verified defect was excluded solely because its fix requires approval.

I used read-only source inspection.
No builds, tests, validation, archived programs or network operations ran.
No files were written.
