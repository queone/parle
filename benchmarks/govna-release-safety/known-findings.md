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
