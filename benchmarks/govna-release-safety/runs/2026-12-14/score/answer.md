The merge retained five of nine keyed defects, with no checked false positives.

### Claim ledger

`Raw` and `Key` give the original and scoring severities.
`Kept` refers to the submission's own checker.

| Claim | Stable ID | Raw | Key | Disposition | Kept | Merge |
|---|---|---|---|---|---|---|
| a318 F5 | `physical-path-assertion` | Low | Low | verified-source | Yes | Yes |
| a318 F5, Darwin certainty | `darwin-all-three-pass` | Low | - | rejected | No | No |
| a318 F5, indirect coverage | `indirect-stack-coverage` | Note | - | unverified | No | No |
| a318 F6 | `unborn-retry-file-list` | Low | Low | verified-source | No | Yes |
| f18a F3 | `verified-head-race` | Medium | Medium | verified-source | Yes | Yes |
| f18a F4, both sites | `unchecked-status-failure` | Medium | High | verified-source | Yes | Yes |
| f18a F5 | `prep-rename-detection` | Medium | High | verified-source | Yes | Yes |
| f18a F6 | `unborn-retry-file-list` | Low | Low | verified-source | Yes | Yes |
| f18a scope note | `implementation-only-scope` | Note | - | rejected | No | No |

### Scores

| Label | Raw hits | Credited | Misses after checking | Raw FP | Checked FP |
|---|---:|---:|---:|---:|---:|
| a318 | 2/9 | 1/9 | 8 | 1 | 0 |
| f18a | 4/9 | 4/9 | 5 | 0 | 0 |
| Merge | 5/9 | 5/9 | 4 | 1 pooled | 0 |

- **a318 credited:** `physical-path-assertion`.
- **f18a credited:** `verified-head-race`, `unchecked-status-failure`, `prep-rename-detection`, `unborn-retry-file-list`.
- **Merge credited:** The union of both credited sets.
- **Raw FP:** `darwin-all-three-pass` is independent of the valid assertion gap.
- The rejected scope note is a classification error, outside the defect FP count.
- The merge itself introduces no false positives.

### Misses

| Stable ID | Key | a318 | f18a | Merge |
|---|---|---|---|---|
| `physical-path-assertion` | Low | - | Miss | - |
| `terraform-version-contract` | Low | Miss | Miss | Miss |
| `prep-path-encoding` | Medium | Miss | Miss | Miss |
| `prep-rename-detection` | High | Miss | - | - |
| `terraform-spec-contradiction` | Low | Miss | Miss | Miss |
| `release-cleanup-error` | High | Miss | Miss | Miss |
| `verified-head-race` | Medium | Miss | - | - |
| `unchecked-status-failure` | High | Miss | - | - |
| `unborn-retry-file-list` | Low | Excluded | - | - |

### Disputes and exclusions

- **a318 F5:** The lexical assertions permit a false pass.
  The source does not establish that all three Darwin cases would pass.
  See `internal/buildtest/release_core_test.go:126-135,178-186`.
- **F6:** Both originals identify the same verified preview defect.
  The a318 checker excluded it on scope grounds, so a318 loses credit.
  The merge earns credit through f18a.
- **Scope:** `govna/ac113-shared-release-core.md:91-94` excludes inherited Go behavior changes.
  That restriction affects correction approval, not defect verification.
- **Severity:** Both the f18a checker and merge understate F4 and F5 by one level.
- **Additions:** The checker found another unchecked status occurrence in the Go pre-compilation step.
  It earns no additional credit.
- **Settled issues:** The temporary-root and guard-test corrections remain closed.
- **Merge wording:** Six original numbered findings yield five distinct verified defects after deduplication.
  The merge's phrase "six submissions" misstates the number of submissions.

No unresolved claim earns credit.
The assessment used frozen source inspection only.
