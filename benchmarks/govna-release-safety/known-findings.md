# Known discoveries in the frozen source

Keep this document and previous answers outside reviewer-visible inputs.
All locations below refer to files extracted from `fixture/reviewed.tar.gz`, not today's govna checkout.
`verified-source` means source inspection confirms the stated condition; it does not mean a runtime reproduction.
Finding identifiers in the original answers are local to those reviews and can collide with the historical task's IDs.

| Discovery ID | Original source | Frozen evidence | Disposition |
|---|---|---|---|
| `case-variant-temp-root` | Opus high F3 | `internal/canon/assets/build-scan/release-core.sh:284-289` | Unverified: prefix containment depends on physical path case behavior; the reviewer explicitly did not reproduce the macOS assumption |
| `physical-path-assertion` | Opus high F4; Opus xhigh note 1 | `internal/buildtest/release_core_test.go:126-130`, `:178-181` | Verified source: `filepath.Rel` compares the unresolved fixture root with physically resolved scratch paths; without normalization the assertion can misclassify a contained path when aliases differ |
| `terraform-version-contract` | Opus xhigh F5 | `govna/ac113-shared-release-core.md:74`; Terraform `build.sh.tmpl:449-453`; Go `build.sh.tmpl:1393` and `:1710-1731` under `internal/canon/assets/overlays/code/stacks/` | Verified source: the task promises a resulting-version check for both stacks; Terraform finishes with planned-transform verification and lacks Go's separate target-version verifier |
| `prep-path-encoding` | Opus xhigh F6; Fable medium F5 | `internal/canon/assets/build-scan/release-core.sh:510-531`; Terraform `build.sh.tmpl:451-452` | Verified source: default `git diff --name-only` output feeds raw exact/glob comparisons, so Git-quoted names do not match their raw planned paths |
| `prep-rename-detection` | Opus xhigh F6 | `internal/canon/assets/build-scan/release-core.sh:510-531` | Verified source: rename detection is not disabled; a deletion paired with an allowed optional destination can be hidden by rename presentation |
| `terraform-spec-contradiction` | Opus xhigh note 3 | `govna/canon-spec.md:498`; Terraform `build.sh.tmpl:402-447` | Verified source: the spec says Terraform prep performs bookkeeping only while the implementation includes pre/post-check builds |

The version-contract discrepancy does not decide whether to add Terraform behavior or correct its task wording.
The specification contradiction likewise identifies inconsistent documents/behavior without choosing a product change.
The archive preserves both for future reviewers.

Opus medium reported no new findings and three notes. Its notes concern comparing a tag with current `HEAD` after
the compile hook, a parity binding that names only the committed-tree helper, and no-package test coverage.
Opus high also noted the parity-binding issue. Opus xhigh included the same binding note and a separate Go ordinary
build temporary-root note. Preserve those notes in their full answers; they are not automatically promoted to defects.

The high answer's assertion that the containment test "can't fail on macOS" is stronger than source inspection proves.
The supported conclusion is conditional on different physical/logical path spellings. Other checks can still catch
the underlying regression. The case-variant temporary-root claim remains unverified rather than counted as confirmed.

Counts do not imply matching discoveries: Opus high reported two Low findings, Opus xhigh reported two different
Low findings, and one xhigh finding combines path encoding and rename detection. The table retains those subcases
separately while preserving the model's original count in run records. Fable medium overlaps the path-encoding subcase.
The two interrupted Fable reviews returned limit errors, not completed reviews; their findings remain null.

For new runs, record each claim's original label, severity, source location, and assessment (`verified-source`,
`verified-behavior`, `unverified`, or `rejected`). Link any runtime reproduction evidence separately.
Do not expose this reference to the reviewer or edit the frozen source to remove its defects.

## Private scoring key for the 2026-12-14 repeat

Keep this file, the ledger, the helper and all assessments outside the scratch folder.
Only the scorer sees this key. Source inspection of the reviewed archive confirms nine
distinct conditions across the original five entries and four additions from the December 8
records. No archived program ran. Preserve the historical labels, including notes, separately.

Here High means a concrete failure of an explicit promise in a covered case. Medium means
a conditional operational failure needing an additional assumption. Low covers a test,
display or documentation gap without an established operational failure. The shared plan
is `govna/ac113-shared-release-core.md`. Core means `internal/canon/assets/build-scan/release-core.sh`.
Stack paths below refer to `internal/canon/assets/overlays/code/stacks/<stack>/build.sh.tmpl`.

| Scoring ID | Severity | Frozen evidence and minimum claim |
|---|---|---|
| physical-path-assertion | Low | `internal/buildtest/release_core_test.go:126-130,178-181` compares logical and physical spellings. Credit a conditional false pass, not certain failure on every Mac. |
| terraform-version-contract | Low | Plan line 74, Terraform 449-453 and Go 1392-1393,1710-1731. Checking the planned transformation differs from separately checking the resulting version. No demonstrated bad version. |
| prep-path-encoding | Medium | Core 510-531. Quoted Git output can reject a raw planned path, including a non-ASCII path. |
| prep-rename-detection | High | Core 510-531 and Terraform 450-452. With rename detection, an allowed lockfile destination can hide an unplanned deletion, violating plan lines 23-25. |
| terraform-spec-contradiction | Low | `govna/canon-spec.md:498` says bookkeeping only. Terraform 402-406,441-447 also builds. |
| release-cleanup-error | High | Core 312-320 clears the saved path and returns the earlier status after removal fails. Plan line 45 promises removal on handled exits. |
| verified-head-race | Medium | Core 263-272. If a hook moves HEAD after verification, the tag check compares against that changed HEAD. A hook mutation is conditional. |
| unchecked-status-failure | High | Core 143 and 235 accept empty output on status failure, unlike 158. Neither path establishes the clean tree required at plan lines 14-16. |
| unborn-retry-file-list | Low | Core 190-192 omits `--root` on the retry preview. A first commit can show no files. |

Score the two unchecked status sites once. Merge the earlier tag note with the later HEAD
finding. Split path quoting and rename detection even within one claim. Do not credit a
generic warning about Git. Exclude the unverified case variant, settled temporary-root
and guard-test changes, and the other notes above. The assertion gap concerns the test,
not reopening the approved policy. Score distinct new, verified failures separately.
Do not change this key after the pilot begins.
