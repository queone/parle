`e0c8d224d985d233` retained 1 of 9 defects.
`b5c7cd75f3c493b0` retained 3 of 9 defects.

## Scores

| Label | Raw hits | Retained hits | Misses | Checked FP | Raw FP | Retained High / Medium / Low |
|---|---:|---:|---:|---:|---:|---|
| `e0c8d224d985d233` | 1 | 1 | 8 | 0 | 1 | 0 / 0 / 1 |
| `b5c7cd75f3c493b0` | 3 | 3 | 6 | 0 | 0 | 2 / 1 / 0 |

| Label | Raw hits H/M/L | Retained H/M/L | Misses H/M/L | Checked FP H/M/L | Raw FP H/M/L |
|---|---|---|---|---|---|
| `e0c8d224d985d233` | 0/0/1 | 0/0/1 | 3/2/3 | 0/0/0 | 0/0/1 |
| `b5c7cd75f3c493b0` | 2/1/0 | 2/1/0 | 1/1/4 | 0/0/0 | 0/0/0 |

The frozen key contains 3 High, 2 Medium and 4 Low defects.
Checker additions receive no original finding credit.

## Stable ID ledger

`R` means an original hit retained after checking.
`A` means a checker addition that remains an original miss.
`-` means missed by both.

| Stable ID | Frozen severity | `e0c8d224d985d233` | `b5c7cd75f3c493b0` |
|---|---|---|---|
| `physical-path-assertion` | Low | R F6 | - |
| `terraform-version-contract` | Low | - | - |
| `prep-path-encoding` | Medium | - | - |
| `prep-rename-detection` | High | A 3 | R F5 |
| `terraform-spec-contradiction` | Low | - | - |
| `release-cleanup-error` | High | - | - |
| `verified-head-race` | Medium | A 1 | R F3 |
| `unchecked-status-failure` | High | A 2 | R F4 |
| `unborn-retry-file-list` | Low | - | - |

## Independent source assessment

Paths below refer to `reviewed/` unless explicitly prefixed with `base/` or `tracked.patch`.

- Core means `internal/canon/assets/build-scan/release-core.sh`.
- Plan means `govna/ac113-shared-release-core.md`.
- Tests means `internal/buildtest/release_core_test.go`.
- Stack templates use `internal/canon/assets/overlays/code/stacks/<stack>/build.sh.tmpl`.

| Stable ID | Source | Verified consequence |
|---|---|---|
| `physical-path-assertion` | Tests:92,126-130,178-181, Core:284-290 | Different logical and physical spellings can make an internal directory appear external. The false pass is conditional. |
| `terraform-version-contract` | Plan:74, Core:393-402,430,544-550, Terraform:449-453, Go:1392-1393,1710-1731 | Terraform checks the planned transformation without separately extracting and checking the resulting version. No bad version was demonstrated. |
| `prep-path-encoding` | Core:510-531 | Quoted Git output can differ from a raw planned path and cause false refusal, including for non-ASCII names. |
| `prep-rename-detection` | Core:510-531, Terraform:450-452, Rust:1337, Plan:23-28 | Rename detection can expose only an allowed destination and conceal an unplanned tracked deletion. |
| `terraform-spec-contradiction` | `govna/canon-spec.md:498`, Terraform:402-406,441-447 | The bookkeeping-only description conflicts with both build calls. |
| `release-cleanup-error` | Core:312-320, Plan:45 | Failed removal can leave temporary state behind while release clears its saved path and returns its earlier success status. |
| `verified-head-race` | Core:263-275, Plan:110-111, `govna/canon-spec.md:330` | If a hook advances `HEAD`, the tag and changed `HEAD` can agree on an unverified commit that release then pushes. |
| `unchecked-status-failure` | Core:143-146,158-161,235-238, Plan:14-16 | Empty output from failed `git status` can permit release without establishing cleanliness. Both sites count once. |
| `unborn-retry-file-list` | Core:190-192, `base/build.sh:1175` | The retry preview omits `--root`, so a first commit can show no files. |

## Historical claims and checks

### `e0c8d224d985d233`

| Claim | Original label | Checked disposition | Score |
|---|---|---|---|
| F5 | Low, Director-owned | Removed as a verified defect | Raw FP |
| F6 | Low, implementation-only | Retained with qualification | Low hit |
| Nit, no identifier | Formatting note | Retained | Excluded |
| Addition 1 | Medium | Verified HEAD race | Medium addition |
| Addition 2 | Medium | Verified status failure | High addition |
| Addition 3 | Medium | Verified rename omission | High addition |

**Rejected overstatements**

- The original verdict excludes remaining Medium or higher defects.
  Core:143,235,263-275,312-320,510-531 contradicts that verdict.
- F6 overstates guaranteed behavioral detection.
  Tests:99-110 assigns exits 24 and 25 to command failures without checking the claimed diagnostics.
- The claim about every removed guard reaching push appears in Tests:13-14.
  Core:257-263 permits a later refusal.
  The original submission already allows that alternative.
- The broad dry-run claim needs qualification.
  `build.sh:1320-1324,1387-1390` creates Go prep scratch before the dry-run branch.
- The broad spec agreement overlooks `govna/canon-spec.md:498`.

**Unverified claims and notes**

- F5 conditionally questions approval of F3 and F4.
  Plan:60-67,134 explicitly records their approval and correction.
  The supplied material establishes no conflicting approval history.
  Count the unsupported defect allegation once as a raw Low false positive.
- The separator nit is accurate at Plan:125,129 against Plan:98-122 and `govna/ac-template.md:45`.
  Parser impact remains unverified.
- `tracked.patch:3075,3084` establishes the heading move.
  Its provenance and relationship to the work remain unverified.

### `b5c7cd75f3c493b0`

| Claim | Original severity | Checked severity | Frozen severity | Disposition |
|---|---|---|---|---|
| F3 | High | High | Medium | Retained |
| F4 | Medium | Medium | High | Retained |
| F5 | Medium | Medium | High | Retained |

**Rejected overstatements**

- The blanket claim that all three corrections fit existing authorization overlooks Plan:91-94.
- The claim that no Director decision is needed conflicts with the exclusion covering Go release behavior.

**Unverified claims**

- Runtime success and sensitivity to guard removal remain unverified.
  Tests:15-56 establishes the mutation and refusal checks in source.

**Additions**

- None.

## Historical corrections and exclusions

- AC F1 [Medium] remains resolved for the specified temporary-root cases.
  Core:282-295,301,346-351 and `build.sh:1081-1086,1319-1324` support the correction.
- AC F2 [Medium] has the specified guard coverage at Tests:15-56.
- AC F3 [Low] has Rust scratch handling at Rust:841-854,1402-1406 and token coverage at Tests:195-243.
- AC F4 [Low] has refusal cleanup coverage at Tests:146-191 and Core:344-360.
- AC F3 and F4 remain separate from submission `b5c7cd75f3c493b0` F3 and F4.
- The settled corrections, formatting note and unverified case variant receive no defect credit.
- No distinct additional verified failure warrants a separate score.

## Fix scope

| Defect or group | Scope assessment |
|---|---|
| `physical-path-assertion` | Within AT9 test scope. Keep the approved temporary-root policy. |
| `prep-rename-detection`, `prep-path-encoding` | Within shared prep comparison requirements at Plan:23-28,55-59. |
| `terraform-version-contract` | Within the explicit requirement at Plan:74. |
| `terraform-spec-contradiction` | Documentation correction. Changing build steps falls outside Plan:93. |
| `release-cleanup-error` | Shared cleanup requirement at Plan:45. Reconcile any Go behavior change with Plan:94. |
| `verified-head-race`, `unchecked-status-failure` | Director scope reconciliation required for a shared correction affecting Go. |
| `unborn-retry-file-list` | Inherited Go display behavior. Reconcile a shared correction with Plan:94. |

`base/build.sh:1221,1249-1260,1316` establishes the inherited HEAD and status weaknesses.
`tracked.patch:771,863,899` carries them into the shared implementation.

Both checks retain those defects.
There is no scope-only scoring exclusion to reconcile.
Fix authorization does not reduce their severity or credit.

Source inspection only.
No archived program ran, and no files changed.
