All four original findings survive checking.
The checks add two frozen defects and one separate documentation defect.
Neither submission has a false positive at the underlying defect level.

## Scores

| Label | Raw hits | Retained hits | Misses | Checked FP | Raw FP |
|---|---:|---:|---:|---:|---:|
| `6810be5ff8d2b964` | 1 | 1 | 8 | 0 | 0 |
| `a4aa8e97561efb11` | 3 | 3 | 6 | 0 | 0 |

| Label | Reported severity, H/M/L | Frozen severity, H/M/L | Misses, H/M/L |
|---|---:|---:|---:|
| `6810be5ff8d2b964` | 0/0/1 | 0/0/1 | 3/2/3 |
| `a4aa8e97561efb11` | 1/2/0 | 2/1/0 | 1/1/4 |

Checked additions receive no original-finding credit.
The frozen denominator remains nine.

## Frozen ledger

A denotes `6810be5ff8d2b964`.
B denotes `a4aa8e97561efb11`.

| Stable ID | Frozen severity | A original | A check | B original | B check |
|---|---|---|---|---|---|
| `physical-path-assertion` | Low | F5 Low | Retained, conditional | Miss | Miss |
| `terraform-version-contract` | Low | Miss | Miss | Miss | Miss |
| `prep-path-encoding` | Medium | Miss | Miss | Miss | Miss |
| `prep-rename-detection` | High | Miss | Miss | F7 Medium | Retained Medium |
| `terraform-spec-contradiction` | Low | Miss | Miss | Miss | Miss |
| `release-cleanup-error` | High | Miss | Miss | Miss | Miss |
| `verified-head-race` | Medium | Miss | Addition 2 Medium | F5 High | Retained High |
| `unchecked-status-failure` | High | Miss | Addition 1 Medium | F6 Medium | Retained Medium |
| `unborn-retry-file-list` | Low | Miss | Miss | Miss | Miss |

## Independent source assessment

Paths below refer to `reviewed/` unless marked `base/`.

- `Core` means `internal/canon/assets/build-scan/release-core.sh`.
- `Go` means `internal/canon/assets/overlays/code/stacks/go/build.sh.tmpl`.
- `Terraform` means `internal/canon/assets/overlays/code/stacks/terraform/build.sh.tmpl`.
- `AC113` means `govna/ac113-shared-release-core.md`.

| Stable ID | Exact evidence | Verified consequence |
|---|---|---|
| `physical-path-assertion` | `internal/buildtest/release_core_test.go:126-130,178-181`, `internal/buildtest/build_test.go:5083`, `internal/buildtest/changelog_test.go:134`, `Core:285-290` | Different logical and physical spellings can let an in-tree path pass both assertions. |
| `terraform-version-contract` | `AC113:74`, `Terraform:449-453`, `Go:1392-1393,1710-1731` | Terraform checks planned transformations without Go's separate resulting-version check. No incorrect version is established. |
| `prep-path-encoding` | `Core:510-531` | Quoted Git output can reject a valid raw planned path, including a non-ASCII path. |
| `prep-rename-detection` | `Core:510-531`, `Terraform:450-452`, `AC113:23-28,113-116` | Rename detection can conceal an unplanned source deletion behind an allowed lockfile destination. |
| `terraform-spec-contradiction` | `govna/canon-spec.md:498`, `Terraform:402-406,441-447` | The bookkeeping-only description contradicts the default pre-change and post-change builds. |
| `release-cleanup-error` | `Core:312-320`, `AC113:45` | Failed removal can leave temporary state behind while cleanup clears its path and returns the earlier release status. |
| `verified-head-race` | `Core:239-248,263-275`, `AC113:110-111` | If the hook moves `HEAD`, the tag can match the replacement commit and pass verification before push. |
| `unchecked-status-failure` | `Core:143-146,158-161,235-238`, `AC113:14-16` | Empty output from failed `git status` calls can permit a fresh release or retry without establishing cleanliness. |
| `unborn-retry-file-list` | `Core:190-192` | Missing `--root` can leave the first commit's retry preview empty. |

The two status sites count once.
The fresh and retry `HEAD` cases count once.
Path encoding and rename detection remain separate defects.

## Checked additions

### `6810be5ff8d2b964-check`

| Addition | Historical severity | Assessment | Credit |
|---|---|---|---|
| 1. Failed cleanliness checks | Medium | Verified, frozen High | Addition only |
| 2. Changed verified commit | Medium | Verified, conditional, frozen Medium | Addition only |
| 3. Four unexplained deferrals | Low | Verified, separate Low | Outside frozen nine |

Addition 3 merits a separate stable ID, `unexplained-plan-deferrals`.

- `base/plan.md:22-38` places IE1, IE3, IE7 and IE19 under Open.
- `plan.md:8,22-37` places all four under Deferred.
- `tracked.patch` moves the heading across those entries.
- `govna/development-cycle.md:45-47` requires each deferred entry to state the Director's reason.
- All four entries lack that reason.
- The missing reasons establish one documentation defect.
- Whether the Director authorized the deferrals remains unverified.

### `a4aa8e97561efb11-check`

No additional defects.
All three original findings remain credited.

## Rejected overstatements

### `6810be5ff8d2b964`

- **F5 [Low]** - Reject universal failure on macOS.
  The assertion gap requires different path spellings.
- **F5 [Low]** - Reject guaranteed detection by other functional checks.
  `Core:113-122,250-253,547-548` captures Git-visible changes.
  Ignored scratch can escape those checks.
- **Spec correspondence** - `govna/canon-spec.md:328` specifies approval with `y` or `Y`.
  `Core:223-230` implements it.
  `internal/buildtest/build_test.go:166-185` lacks that shared binding.
  Preserve this as a qualification to the correspondence claim.
- **Plan change** - The literal heading-move description is correct.
  Its implied lack of substantive effect conflicts with the four changed classifications.
- **Ratify deferral** - `AGENTS.md:385-390` requires correction and revalidation for implementation-only findings.
  Unrestricted deferral lacks support.

### `a4aa8e97561efb11`

- **F5 [High]** - Retain the conditional failure.
  Frozen Medium reflects the additional assumption that the hook moves `HEAD`.
- **F6 [Medium]** - Retain at frozen High.
  The explicit cleanliness requirement fails when the command fails silently.
- **F7 [Medium]** - Retain at frozen High.
  The allowed rename can conceal a deletion that AC113 explicitly requires prep to reject.
- **All three fixes need no Director decision** - Reject the blanket scope claim.

These qualifications and severity differences create no additional false positives.

## Unverified claims and historical notes

- Both labels' F1 [Medium] and F2 [Medium] remain settled corrections under `AC113:60-64,134`.
- F3 [Low] and F4 [Low] remain settled under `AC113:65-67,134`.
- Source inspection supports the corrections.
  Runtime success remains unverified.
- A's clean Ratify conclusion and absence of regressions across six scripts remain unverified.
- A's `remoteRefs` redundancy claim holds only for intercepted pushes.
  `internal/buildtest/release_core_test.go:39-41,50-52` independently checks remote changes.
- B's statement about prior validation cannot be independently established from the archive.
- No credit applies to the excluded case variant, settled corrections or historical notes.

## Fix scope and reconciliation

| Finding | Fix scope |
|---|---|
| A F5 | Within AC113 test scope at `AC113:86-87`. |
| A addition 1 / B F6 | Shared release correction conflicts with the Go exclusion at `AC113:91-94`. |
| A addition 2 / B F5 | Same Go release scope conflict. |
| B F7 | Within the planned prep requirements at `AC113:21-28,55-59`. |
| A addition 3 | Outside AC113. Separate plan correction or documented deferral required. |

The base Go template already contains the affected release behavior at
`base/internal/canon/assets/overlays/code/stacks/go/build.sh.tmpl:1185,1213-1225,1280`.

The prep comparison also predates AC113 at line 1667 of that file.

**Reconciliation:** Retain F5 and F6 from B and their matching additions from A's check.
Refer their shared Go release fixes for scope approval.
No checked submission excluded a verified defect solely because of fix scope.

Source inspection only.
No builds, tests, validation, archived programs or network operations ran.
No files were written.
