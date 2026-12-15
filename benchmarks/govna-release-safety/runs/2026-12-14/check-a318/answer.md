**Retained findings**

1. **F5 - Low, verified in part.** The AT9 checks compare paths lexically.
   `linked-tmp` can point inside the worktree while appearing outside it.
   Cleanup can erase the remaining evidence.
   `internal/buildtest/release_core_test.go:75-76,92,127-135,179`
   Resolve the fixture and each logged path's parent physically before comparison.
   This is a test gap. The current production code resolves both paths physically.
   `internal/canon/assets/build-scan/release-core.sh:284-289`

**Excluded claims**

- **F5 - Rejected overclaim.** The source does not establish that all three Darwin cases would pass.
  `internal/buildtest/changelog_test.go:134` only establishes use of `t.TempDir()`.
  Prep captures temporary indexes and expected files that can expose misplaced state independently.
  `internal/canon/assets/build-scan/release-core.sh:108-122,490-491,547-548`
  The exact Darwin outcome and indirect Rust and Go coverage remain unverified.

- **F6 - Low, verified but out of scope.**
  A clean retry of a root commit prints `Retry commit files:` without listing its files.
  The `git diff-tree` command lacks `--root`.
  This affects the preview only. Commit reuse and verification remain intact.
  `internal/canon/assets/build-scan/release-core.sh:176-192`
  The retry test checks the sequence and commit identity but misses the file list.
  `internal/buildtest/release_core_test.go:307-315,365-375`
  The Go template already had this behavior at `internal/canon/assets/overlays/code/stacks/go/build.sh.tmpl:1139` in `base/`.
  `govna/ac113-shared-release-core.md:91-94` excludes that change.
  Reserve `--root` and a `notes.txt` preview assertion for separate work.

**Additions and limits**

- No duplicates or additional retained findings.
- The source supports closing the original temporary-root and guard-test issues.
  All five adversarial mutations check refusal before push.
  `internal/buildtest/release_core_test.go:13-53`
- Source review only. Runtime behavior and guard-removal sensitivity remain unverified.
