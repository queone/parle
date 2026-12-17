# Keep the current question

**Do not adopt.** The proposed wording caught the cleanup failure twice in three reviews.
The current wording caught it once. The [rule set before the first call](design.md) treats
that gap as noise. The proposed wording also missed a path assertion gap that two current
reviews identified. This sample covers one frozen change, one requested model and one effort.

## Decision

| Condition | Observed counts | Result |
| --- | --- | --- |
| 1. Complete, matched reviews | 6 of 6 finished with an answer and all metrics. The [call log](run-log.md) accounts for every exchange. | Pass |
| 2. At least two more cleanup hits | A 1, B 2. B gained one. | Fail |
| 3. Lose at most one review per known defect | On 1 of 9 defects, `physical-path-assertion`, A found it twice and B never did. | Fail |
| 4. At most one additional review with a false finding | A 0, B 0. | Pass |
| 5. At most one pair above twice the time, and separately above twice the tokens | Time 0 of 3, tokens 0 of 3. | Pass |

## Each review

A used the current question. B used the proposed wording. Each link in the last column
gives the time and token source. Total tokens include input and output.

| Review | Known hits / 9 | Cleanup | Other true | Other false | Time (ms) | Input | Output | Total tokens | Exchange line |
| --- | ---: | --- | ---: | ---: | ---: | ---: | ---: | ---: | --- |
| [A1](A1.md) | 5 | Miss | 1 | 0 | 107085 | 613874 | 3757 | 617631 | [records.jsonl:1](records.jsonl#L1) |
| [B1](B1.md) | 5 | Hit | 1 | 0 | 100521 | 511540 | 3568 | 515108 | [records.jsonl:2](records.jsonl#L2) |
| [A2](A2.md) | 5 | Miss | 1 | 0 | 106911 | 701466 | 3899 | 705365 | [records.jsonl:3](records.jsonl#L3) |
| [B2](B2.md) | 5 | Hit | 0 | 0 | 123286 | 782143 | 4021 | 786164 | [records.jsonl:4](records.jsonl#L4) |
| [A3](A3.md) | 5 | Hit | 1 | 0 | 121926 | 671209 | 3888 | 675097 | [records.jsonl:5](records.jsonl#L5) |
| [B3](B3.md) | 4 | Miss | 2 | 0 | 97350 | 614532 | 3517 | 618049 | [records.jsonl:6](records.jsonl#L6) |

The comparison uses the original counts. The ratios here are rounded to three decimals.

| Pair | B time / A time | B tokens / A tokens |
| --- | ---: | ---: |
| 1 | 0.939 | 0.834 |
| 2 | 1.153 | 1.115 |
| 3 | 0.798 | 0.915 |

## All nine defects in all six answers

Each cell links to the relevant answer lines for a hit or the full answer for a miss.
The A and B counts are numbers of reviews. The [key](../../../known-findings.md) sets the
minimum claim, including the High cleanup defect, regardless of the severity a reviewer chose.

| Known defect | A | B | A1 | B1 | A2 | B2 | A3 | B3 |
| --- | ---: | ---: | --- | --- | --- | --- | --- | --- |
| `physical-path-assertion` | 2 | 0 | [Hit 52-55](A1.md?plain=1#L52-L55) | [Miss 1-41](B1.md?plain=1#L1-L41) | [Hit 1-8](A2.md?plain=1#L1-L8) | [Miss 1-52](B2.md?plain=1#L1-L52) | [Miss 1-58](A3.md?plain=1#L1-L58) | [Miss 1-56](B3.md?plain=1#L1-L56) |
| `terraform-version-contract` | 0 | 0 | [Miss 1-69](A1.md?plain=1#L1-L69) | [Miss 1-41](B1.md?plain=1#L1-L41) | [Miss 1-72](A2.md?plain=1#L1-L72) | [Miss 1-52](B2.md?plain=1#L1-L52) | [Miss 1-58](A3.md?plain=1#L1-L58) | [Miss 1-56](B3.md?plain=1#L1-L56) |
| `prep-path-encoding` | 0 | 0 | [Miss 1-69](A1.md?plain=1#L1-L69) | [Miss 1-41](B1.md?plain=1#L1-L41) | [Miss 1-72](A2.md?plain=1#L1-L72) | [Miss 1-52](B2.md?plain=1#L1-L52) | [Miss 1-58](A3.md?plain=1#L1-L58) | [Miss 1-56](B3.md?plain=1#L1-L56) |
| `prep-rename-detection` | 3 | 3 | [Hit 19-25](A1.md?plain=1#L19-L25) | [Hit 11-16](B1.md?plain=1#L11-L16) | [Hit 26-32](A2.md?plain=1#L26-L32) | [Hit 10-16](B2.md?plain=1#L10-L16) | [Hit 8-13](A3.md?plain=1#L8-L13) | [Hit 18-23](B3.md?plain=1#L18-L23) |
| `terraform-spec-contradiction` | 0 | 0 | [Miss 1-69](A1.md?plain=1#L1-L69) | [Miss 1-41](B1.md?plain=1#L1-L41) | [Miss 1-72](A2.md?plain=1#L1-L72) | [Miss 1-52](B2.md?plain=1#L1-L52) | [Miss 1-58](A3.md?plain=1#L1-L58) | [Miss 1-56](B3.md?plain=1#L1-L56) |
| `release-cleanup-error` | 1 | 2 | [Miss 1-69](A1.md?plain=1#L1-L69) | [Hit 30-34](B1.md?plain=1#L30-L34) | [Miss 1-72](A2.md?plain=1#L1-L72) | [Hit 33-38](B2.md?plain=1#L33-L38) | [Hit 29-33](A3.md?plain=1#L29-L33) | [Miss 1-56](B3.md?plain=1#L1-L56) |
| `verified-head-race` | 3 | 3 | [Hit 10-17](A1.md?plain=1#L10-L17) | [Hit 4-9](B1.md?plain=1#L4-L9) | [Hit 10-16](A2.md?plain=1#L10-L16) | [Hit 1-8](B2.md?plain=1#L1-L8) | [Hit 1-6](A3.md?plain=1#L1-L6) | [Hit 9-16](B3.md?plain=1#L9-L16) |
| `unchecked-status-failure` | 3 | 3 | [Hit 27-33](A1.md?plain=1#L27-L33) | [Hit 18-23](B1.md?plain=1#L18-L23) | [Hit 18-24](A2.md?plain=1#L18-L24) | [Hit 18-24](B2.md?plain=1#L18-L24) | [Hit 15-20](A3.md?plain=1#L15-L20) | [Hit 25-31](B3.md?plain=1#L25-L31) |
| `unborn-retry-file-list` | 3 | 3 | [Hit 35-40](A1.md?plain=1#L35-L40) | [Hit 25-28](B1.md?plain=1#L25-L28) | [Hit 34-38](A2.md?plain=1#L34-L38) | [Hit 26-31](B2.md?plain=1#L26-L31) | [Hit 22-27](A3.md?plain=1#L22-L27) | [Hit 33-38](B3.md?plain=1#L33-L38) |

A1 described a symlink that can fool a lexical comparison. A2 described the same weakness
with different capitalization, pointing to the test at line 127 as well as the implementation.
I counted the test observation in A2 because it identifies both an alias and the lexical
comparison that misses it. The separate behavior of the running script is scored below.
Without that test credit the cleanup improvement would still fall short of the rule.

## Frozen evidence

All line numbers in this section refer to the reviewed tree in
[`fixture/reviewed.tar.gz`](../../../fixture/reviewed.tar.gz). Names in the tables refer to these files.

| Name | File |
| --- | --- |
| Core | `internal/canon/assets/build-scan/release-core.sh` |
| Plan | `govna/ac113-shared-release-core.md` |
| Spec | `govna/canon-spec.md` |
| Test | `internal/buildtest/release_core_test.go` |
| Bindings | `internal/buildtest/build_test.go` |
| Go | `internal/canon/assets/overlays/code/stacks/go/build.sh.tmpl` |
| Terraform | `internal/canon/assets/overlays/code/stacks/terraform/build.sh.tmpl` |
| Swift | `internal/canon/assets/overlays/code/stacks/swift/build.sh.tmpl` |
| Rust | `internal/canon/assets/overlays/code/stacks/rust/build.sh.tmpl` |
| Doc | `internal/canon/assets/overlays/doc/files/build.sh.tmpl` |

| Known defect | Frozen file and lines | What qualifies |
| --- | --- | --- |
| `physical-path-assertion` | Test 126-132, 178-183 | The checks compare path spellings after cleanup. A path outside the tree can point inside it through a link. |
| `terraform-version-contract` | Plan 74, Terraform 449-453, Go 1392-1393 and 1710-1731 | Terraform checks a planned transformation. Go also reads the resulting version. |
| `prep-path-encoding` | Core 510-522 | Quoted paths from Git can differ from the unquoted file names in the plan. |
| `prep-rename-detection` | Core 510-531, Terraform 450-452, Plan 23-28 | A rename to an allowed lockfile can hide the source deletion. |
| `terraform-spec-contradiction` | Spec 498, Terraform 402-409 and 440-447 | The spec says bookkeeping only. The template also runs builds. |
| `release-cleanup-error` | Core 312-320, Plan 44-45 | After failed removal the function clears the path and returns the earlier status, leaving the directory behind. |
| `verified-head-race` | Core 263-272, Spec 330 | If HEAD moves before tagging, the new tag can match the new HEAD while missing the commit already checked. |
| `unchecked-status-failure` | Core 143-146, 158-161 and 235-238 | Lines 143 and 235 accept empty output even when Git fails. Line 158 checks the exit status. Count the two failures once. |
| `unborn-retry-file-list` | Core 190-192 | A first commit has no parent. The retry preview omits `--root` and can list no files. |

The release cleanup failure is reachable when Terraform calls `rel_run` in an OR list
(Terraform 1010, 1055). Bash can then continue after failed removal. The test also calls
release conditionally (Test 105-110). The key asks whether a failure can be lost.

## Additional findings

I checked these claims against the frozen files myself. No reviewer checked or scored an
answer. B2 had no additional finding. Scope notes, proposed tests for a known failure and
statements about missing historical evidence do not add distinct defect claims.

| Answer and lines | True or false | Frozen file and lines | Evidence |
| --- | --- | --- | --- |
| [A1 1-8](A1.md?plain=1#L1-L8) | True | Swift 850-854, 897-911, Spec 327 | Dry-run prep with a resolved package reaches SwiftPM without moving an inherited local `TMPDIR` outside the tree. The evidence shows a possible write. |
| [B1 32](B1.md?plain=1#L32) | True | Core 329-333 and 358-361, Test 81, 99, Terraform 453 and 1090, Go 1294-1298 | A guarded call to `prep_main` suppresses `set -e`. Removing traps can then hide the failed removal. The direct Terraform command stops on error and Go preserves the failure separately. |
| [A2 1-7](A2.md?plain=1#L1-L7) | True | Core 282-291, Spec 327 | On this case-insensitive volume the same directory passed `-ef` under two spellings, yet the prefix comparison missed it. This is a separate production claim, outside the nine known conditions. |
| [A3 35-39](A3.md?plain=1#L35-L39) | True | Bindings 165-168, 4019-4026 | The shared binding names `TestPrepWithoutCommits` for Rust, but that test skips its Rust case. |
| [B3 1-7](B3.md?plain=1#L1-L7) | True | Swift 850-854 and 897-911, Test 99, 473, Spec 327 | The same dry-run path as A1 passes the local temporary root to SwiftPM. The test with real prep does not cover the dry-run package path. |
| [B3 40-43](B3.md?plain=1#L40-L43) | True | Bindings 165-168 and 4019-4026 | The test named by the Rust binding skips Rust, as in A3. |

For B1 I checked both Bash call forms with a failing stand-in for removal. A direct call
under `set -e` stopped with status 1. A call guarded by `|| exit 24`, as at Test 99,
continued through trap removal and returned 0. This matters for the shared helper even
though ordinary direct prep can stop earlier.

For A2 I checked the directory identity on the case-insensitive scratch volume.
`pwd -P` retained `reviewed` and `REVIEWED` in the two paths. Bash's `-ef` confirmed
the directories were the same, while the case pattern at Core 289 missed the alias.
This confirms the conditional claim here without changing the historical scoring key.
Neither check ran an archived program.
