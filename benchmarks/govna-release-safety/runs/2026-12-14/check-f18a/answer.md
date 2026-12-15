Retain F3-F6 as source-verified findings.
Three are Medium and one is Low.

Locations below use `internal/canon/assets/build-scan/release-core.sh` unless stated otherwise.

## Retained findings

- **F3 Medium** - Lines 129-146, 239-247, 263-275.
  The tag check compares two live references.
  If `HEAD` advances after verification and before tagging, both can identify the same unverified commit.
  The release can push that commit.
  Capture the commit ID before verification, verify that ID, and compare both references against it.
  Test an advance in `_release_stack_after_commit` on both release paths.
  This correction still leaves a race after the final check.

- **F4 Medium** - Lines 143-146, 235-238.
  Both cleanliness checks discard the exit status of `git status`.
  A failed command with empty stdout passes either check.
  Release can proceed without establishing cleanliness.
  The initial check at lines 158-161 handles failure correctly.
  Use that pattern at both sites and test each failure independently.

- **F5 Medium** - Lines 508-535, 544-550.
  With rename detection enabled, `git diff --name-only` can report only the destination of a detected rename.
  Moving an unplanned tracked file to an absent optional lockfile can hide its deletion.
  Prep can accept the result if all required paths and content checks pass.
  Add `--no-renames` and test an identical-content move.
  The optional paths come from the Rust template at line 1337 and Terraform template at lines 451-452.

- **F6 Low** - Lines 190-192.
  A root commit has no parent, so `git diff-tree` without `--root` can print no files on retry.
  The approval screen loses its file preview.
  Commit reuse and tag verification remain intact.
  Add `--root` and assert that the retry preview includes `notes.txt`.
  `internal/buildtest/release_core_test.go:304-315,365-368` covers this case but checks only the reuse message.

## Exclusions and duplicates

- **Rejected** - The blanket claim that all fixes are implementation-only.
  `govna/ac113-shared-release-core.md:91-94` explicitly excludes changes to Go release behavior beyond the temporary-root correction.
  F3, F4 and F6 inherit existing Go behavior from `base/build.sh:1175,1221,1260,1316`.
  F3 and F4 concern stated safety guarantees.
  F6 changes the inherited display behavior and merits separate scope treatment.
- **Duplicates** - None among F3-F6.
  F3 covers movement of both references.
  The existing tag-target test changes only the tag.
- The submission's F3 and F4 numbers refer to different issues from AC113's settled F3 and F4.

## Additions and limitations

- **F4 additional occurrence** - `internal/canon/assets/overlays/code/stacks/go/build.sh.tmpl:1188-1191` and `build.sh:1224-1227`.
  Go's pre-compilation cleanliness check repeats the same failure mechanism.
  Count this under F4.
- **Verified by source** - The original temporary-root and guard-test corrections are present.
  See `release-core.sh:282-315,347-351` and `internal/buildtest/release_core_test.go:15-58,60-280`.
- **Unverified** - Runtime reproduction, test results, and whether removing each guard independently breaks its regression test.
  This review used frozen source only.
