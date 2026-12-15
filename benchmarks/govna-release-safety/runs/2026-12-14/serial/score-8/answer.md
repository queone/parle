Five of the nine frozen defects appear in the original submissions.
Checking retains all five.
Four defects remain missed across all submissions.

## Scores

Severity counts use the frozen key in High, Medium, Low order.
False positives exclude verified findings outside the frozen key.

| Label | Raw hits | Retained hits | Misses | Checked FP | Raw FP | Retained H/M/L | Verified extras |
|---|---:|---:|---:|---:|---:|---:|---:|
| `49256266386c5c71` | 4 | 4 | 5 | 0 | 0 | 2/1/1 | 0 |
| `37ee3bcb7834cf60` | 1 | 1 | 8 | 0 | 0 | 0/0/1 | 1 |
| `08a23a033ee88406` | 3 | 3 | 6 | 0 | 0 | 2/1/0 | 0 |
| `2c4350c63ba1d874` | 1 | 1 | 8 | 0 | 0 | 0/0/1 | 2 |

Checker additions receive no original credit.
Rejected overstatements do not invalidate an independently verified underlying defect.

## Frozen ledger

Each claim number below represents both a raw and a retained hit.
A dash means a miss.

| Stable ID | Severity | `49256266386c5c71` | `37ee3bcb7834cf60` | `08a23a033ee88406` | `2c4350c63ba1d874` |
|---|---|---|---|---|---|
| `physical-path-assertion` | Low | - | F5 | - | F7 |
| `terraform-version-contract` | Low | - | - | - | - |
| `prep-path-encoding` | Medium | - | - | - | - |
| `prep-rename-detection` | High | F5 | - | F5 | - |
| `terraform-spec-contradiction` | Low | - | - | - | - |
| `release-cleanup-error` | High | - | - | - | - |
| `verified-head-race` | Medium | F3 | - | F3 | - |
| `unchecked-status-failure` | High | F4 | - | F4 | - |
| `unborn-retry-file-list` | Low | F6 | - | - | - |

## Independent source assessment

Paths below are relative to `reviewed/` unless marked otherwise.

- Core means `internal/canon/assets/build-scan/release-core.sh`.
- Stack means `internal/canon/assets/overlays/code/stacks/<stack>/build.sh.tmpl`.
- AC113 means `govna/ac113-shared-release-core.md`.

| Stable ID | Source | Verified consequence |
|---|---|---|
| `physical-path-assertion` | `internal/buildtest/release_core_test.go:92,126-138,178-181`, Core `284-289` | Different logical and physical spellings can hide an in-worktree directory from the direct assertion. |
| `terraform-version-contract` | AC113 `74`, Terraform `449-453`, Core `548-550`, Go `1392-1393,1710-1731` | Terraform checks the planned transformation without Go's separate resulting-version check. No incorrect version is established. |
| `prep-path-encoding` | Core `510-531` | Git can quote a non-ASCII filename. Comparing that output with the raw planned path can reject a valid prep. |
| `prep-rename-detection` | Core `510-531,548`, Terraform `450-452`, Rust `1337`, AC113 `23-28` | Rename detection can hide an unrelated deletion behind an allowed lockfile destination. |
| `terraform-spec-contradiction` | `govna/canon-spec.md:498`, Terraform `402-406,441-447` | The specification says bookkeeping only. Terraform prep also runs pre-check and post-check builds by default. |
| `release-cleanup-error` | Core `312-320`, AC113 `44-45` | Failed removal can leave temporary state while clearing its saved path and returning the earlier release status. |
| `verified-head-race` | Core `263-275`, Go `1029-1035`, AC113 `110-111` | If the stack hook moves `HEAD`, the tag and current `HEAD` can agree on an unverified commit. |
| `unchecked-status-failure` | Core `143-146,158-161,235-238`, AC113 `13-16` | Empty output from a failed status command can satisfy either cleanliness check. |
| `unborn-retry-file-list` | Core `190-192`, `internal/buildtest/release_core_test.go:365-376` | Missing `--root` can leave the first commit's retry preview empty. The retry test omits the filename assertion. |

## Original and checked claims

### `49256266386c5c71`

| Claim | Original | Checked | Frozen | Disposition |
|---|---|---|---|---|
| F3 | Medium | Medium | Medium | Retain `verified-head-race` |
| F4 | Medium | Medium | High | Retain `unchecked-status-failure` |
| F5 | Medium | Medium | High | Retain `prep-rename-detection` |
| F6 | Low | Low | Low | Retain `unborn-retry-file-list` |

- F3 requires movement after verification.
  A Git `post-commit` hook runs too early for the proposed reproduction.
  Core `263-269` identifies the relevant stack hook.
- Reject the blanket assertion that every correction needs no further approval.
- No checker-only defect was added.

### `37ee3bcb7834cf60`

| Claim | Original | Checked | Assessed | Disposition |
|---|---|---|---|---|
| F5 | Low | Low | Low | Retain `physical-path-assertion`, conditional |
| F6 | Low | Low | Low | Retain separate Swift signal-handler gap |
| F7 | - | Medium | High | Checker addition, `unchecked-status-failure` |
| F8 | - | Medium | Medium | Checker addition, `verified-head-race` |

- F5 survives with the path-spelling qualification.
- F6 survives for Swift package builds.
  The source establishes lost explicit handlers.
  It does not establish failed cleanup or an incorrect observed process status.
- F7 and F8 receive no original credit.

### `08a23a033ee88406`

| Claim | Original | Checked | Frozen | Disposition |
|---|---|---|---|---|
| F3 | High | High | Medium | Retain `verified-head-race` |
| F4 | Medium | Medium | High | Retain `unchecked-status-failure` |
| F5 | Medium | Medium | High | Retain `prep-rename-detection` |

- F3 depends on movement during the interval after verification.
  The frozen severity remains Medium.
- The checker found another F4 occurrence at Go `1188-1191`.
  A failed inspection can pass the pre-compilation check.
  Count it under the existing defect.

### `2c4350c63ba1d874`

| Claim | Original | Checked | Assessed | Disposition |
|---|---|---|---|---|
| F5 | Medium | Medium | Low | Retain separate retry coverage gap |
| F6 | Low | Low | Low | Retain separate approval coverage gap |
| F7 | Low | Low | Low | Retain `physical-path-assertion`, conditional |
| F8 | - | Medium | High | Checker addition, `unchecked-status-failure` |
| F9 | - | Medium | Medium | Checker addition, `verified-head-race` |
| F10 | - | Medium | High | Checker addition, `prep-rename-detection` |

- F5 establishes missing targeted coverage.
  The supplied implementation contains the relevant refusal checks.
- F6 establishes a missing approval restriction regression and binding.
- F7 receives the same qualification as `37ee3bcb7834cf60` F5.
- F8-F10 receive no original credit.

## Verified additions outside the frozen key

These three distinct findings remain separate from the nine frozen conditions.

| Stable ID | Label and claim | Severity | Source and consequence |
|---|---|---|---|
| `swift-prep-signal-handlers` | `37ee3bcb7834cf60` F6 | Low | Core `335-355`, Swift `688-696,806-813,819-821,925-931`. Package builds clear prep's signal handlers before later prep work. The EXIT trap remains. |
| `retry-refusal-coverage` | `2c4350c63ba1d874` F5 | Low | Core `176-185,234-247`, `internal/buildtest/build_test.go:180`, `internal/buildtest/release_core_test.go:320-338,365-376`. The bound regression lacks targeted retry refusal and empty-candidate cases. |
| `approval-input-coverage` | `2c4350c63ba1d874` F6 | Low | `govna/canon-spec.md:328`, `internal/buildtest/build_test.go:167-185,3751,3777,3815`, Core `225-226`. The restriction lacks a binding and targeted rejection of `yes`. |

The prior Swift behavior at `base/internal/canon/assets/overlays/code/stacks/swift/build.sh.tmpl:1022`
supports the approval coverage finding.

## Rejected overstatements

- `49256266386c5c71` F3-F6 overstates fix permission.
  AC113 `91-94` excludes most Go release behavior changes.
- `37ee3bcb7834cf60` F5 and `2c4350c63ba1d874` F7 overstate macOS certainty.
  Matching physical spellings allow the assertion to work.
- `37ee3bcb7834cf60` F6 overstates Rust's immunity.
  Rust `229-236,1404-1406` clears handlers before cleanup and closing prep state.
- `37ee3bcb7834cf60` F2 describes exact matching.
  `internal/buildtest/release_core_test.go:38,47` replaces the stack hook and uses substring matching.
- `2c4350c63ba1d874` F5 overstates the effect of deleting individual guards.
  Core `239-245` checks commit identity before the message.
  An ordinary reword changes that identity.
- `2c4350c63ba1d874` F6 overstates the number of moved requirements.
  `tracked.patch:1229` adds the approval restriction.
- The claims that no implementation defects remain conflict with the verified core failures.

## Unverified claims

- Exact macOS fixture spellings and predicted exits 24 and 25.
- Swift fatal-signal cleanup and externally observed exit statuses.
- Guard-removal outcomes, runtime regression results and proposed fix effectiveness.
- Golden-file equality and baseline equality.
- The claim that the `plan.md` change predates this work.
  `tracked.patch:3067-3084` establishes the change alone.
- Prior review activity, plan mode and other session history.

## Fix scope and reconciliation

| Defect or group | Scope assessment |
|---|---|
| Physical containment assertions and additional coverage gaps | Test and binding work fits AC113 `86-87`. Expanding AT10 requires a separate AC decision. |
| Terraform resulting-version check | Explicitly covered by AC113 `74`. |
| Path encoding and rename detection | Shared prep comparison fits AC113 `23-28,55-59`. |
| Terraform specification contradiction | Documentation correction. Preserve the existing build behavior. |
| Release cleanup failure | AC113 `44-45` explicitly promises removal. Reconcile any change affecting excluded Go release behavior. |
| HEAD race, unchecked status and retry preview | AC113 `94` excludes inherited Go release behavior changes. Obtain a scope decision for shared corrections affecting Go. |
| Swift signal handlers | Restoring prep handlers addresses the gap. Changing build isolation itself raises AC113 `93`. |

The inherited behavior is visible in `base/internal/canon/assets/overlays/code/stacks/go/build.sh.tmpl:1139,1185,1213-1224,1280,1667`.

`tracked.patch:771,820,863,899,1138` carries those checks into the shared core.

**Scope-only exclusion conflicts: 0.**
The checked submissions retain the defects despite the permission questions.

## Historical notes

- AC113 F1 [Medium] and F2 [Medium] remain settled for the reported cases.
  Core `282-308,344-355` and `internal/buildtest/release_core_test.go:15-53` support the corrections.
- AC113 F3 [Low] and F4 [Low] remain distinct historical corrections at AC113 `65-67`.
- The physical assertion finding concerns test evidence only.
  It does not reopen the temporary-root policy.
- The earlier tag note merges into `verified-head-race`.
- Both shared status sites count once.
- The unverified case variant receives no credit.
- AC113 `134` records Ratify as pending.

No builds, tests, validation, archived code or network operations ran.
I wrote no files.
