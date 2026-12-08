I couldn't view the diff itself. This session only had file-read and search tools, so I reviewed the working tree. Nothing was edited or run.

**Verdict:** F1 and F2 are fixed, with no regression I could find. I found two new Low issues. The AC file already uses F3 and F4 for the Rust-token and refusal-cleanup corrections (`govna/ac113-shared-release-core.md:65-67`), so I've numbered the new ones F5 and F6 to avoid a clash.

## Findings

**F5 [Low]: Terraform doesn't have the resulting-version check the AC says it keeps**
- **Evidence:**
  - `govna/ac113-shared-release-core.md:74` says "Go and Terraform: keep their check that each resulting version target holds the release version."
  - Go keeps its check: it calls `_prep_verify_version_targets` at `internal/canon/assets/overlays/code/stacks/go/build.sh.tmpl:1393`, defined at `:1710-1731`.
  - Terraform's prep ends at `internal/canon/assets/overlays/code/stacks/terraform/build.sh.tmpl:449-453` with only `_prep_plan_verify`. The template has no version-check or version-extract helper, and `_prep_verify_result` no longer exists anywhere.
  - Terraform still finds `programVersion` and `TemplateVersion` targets (`terraform/build.sh.tmpl:521-571`).
- **Effect:**
  - Terraform's bump is checked only against a copy made by the same `_prep_apply_version_bump`. Nothing independently confirms the result equals the release version.
  - Terraform's `_release_validate_prepared` (`:271-291`) doesn't check version targets either.
  - No test exercises a Terraform version target: the Terraform fixture from `changelogStacks()` has no package.
- **Correction:** first run `git show HEAD:internal/canon/assets/overlays/code/stacks/terraform/build.sh.tmpl | rg -n '_prep_verify_result|does not equal strict version'`.
  - If HEAD had the check, putting it back after `_prep_plan_verify` and adding a Terraform `programVersion` regression is an implementation-only fix.
  - If HEAD never had it, AC line 74 is wrong. Whether to reword it to "Go" or add the check as new Terraform behavior is a **Director decision**.

**F6 [Low]: The prep path comparison uses `git diff`'s default rename detection and path quoting**
- **Evidence:** `internal/canon/assets/build-scan/release-core.sh:510` runs `git diff --name-only "$before" "$after"`. The optional-path matching (`:520-531`) is new in AC113. Optional paths are passed at `rust/build.sh.tmpl:1337` and `terraform/build.sh.tmpl:451-452`.
- **Effect:**
  - **Can wrongly pass:** with rename detection on (Git's default), `--name-only` prints only the new name of a renamed file. Suppose prep creates a lock file that didn't exist (a new `Cargo.lock` or `*/.terraform.lock.hcl`), and a build deletes an unplanned tracked file with similar content. Git reports this as a rename, the deleted path disappears, and prep passes.
    - This is rare, and the release screen's `--name-status` would show the rename to the approver.
    - Go had no optional paths, so this gap is new.
  - **Wrongly refuses:** with the default `core.quotePath`, a planned path with non-ASCII bytes (such as an AC slug) prints escaped and never matches the raw planned path. Prep then always fails with `resulting paths differ`. This newly affects Rust, Swift, Terraform, and DOC prep.
- **Correction (implementation-only):** use `git -c core.quotePath=false diff --no-renames --name-only "$before" "$after"`. Add a Rust regression where `_refresh_cargo_lock` creates `Cargo.lock` while a similar tracked file is deleted, and require prep to refuse.

## F1: resolved
- `_release_temp_root` (`release-core.sh:282-295`):
  - It resolves the physical worktree and each candidate root.
  - It rejects any root inside the worktree, with a trailing `/` so `repo-tmp` doesn't match `repo`.
  - Otherwise it falls back to a writable `/tmp`, then `/var/tmp`.
- These all use it:
  - The shared release and prep wrappers (`:299-316`, `:344-356`).
  - Go's own release and prep wrappers (`go/build.sh.tmpl:1045-1056`, `:1283-1293`; the root `build.sh` matches).
  - Rust's token files (`rust/build.sh.tmpl:841`).
- The non-Go prep entries scope `TMPDIR` with `local` before `_prep_owned_open`, so the export doesn't leak.
- `TestPrepAndReleaseKeepTemporaryStateOutsideWorktree` (`release_core_test.go:60-142`) covers what it claims for all five stacks and all three `TMPDIR` forms.

## F2: resolved
- `release_core_test.go:15-56` trips each guard in every stack: staged tree, committed tree, message, dirty tree after commit, and tag target.
- Each case requires its own refusal text and no push attempt.
- Removing any guard makes its case fail. The staged-tree case would get the committed-tree refusal instead; the other four would reach `UNEXPECTED PUSH`.
- Bindings `build_test.go:171-174` name this test.

## Settled items, confirmed
- Canon v0.128.0 appears in `canon.go:15`, `metadata.txt:2`, and `canon-baseline.txt:2`.
- The Go `build.sh` hash in `render-golden.txt:21` matches `canon-baseline.txt:8`.
- The `history.md:20-21` correction is exact.
- The moved spec bullets (`canon-spec.md:317-332`) and the lock-file bullets (`:448`, `:461`) are present.

## Non-blocking notes
1. **Implementation-only:** in the F1 test, the `filepath.Rel` check (`release_core_test.go:127-129`) can't tell inside from outside on macOS. The test directory is under `/var/folders`, but the recorded paths are physical `/private/var/...`. The in-script `$PWD` check (`:92`) and the success of prep and release still prove the state stays outside. Optional fix: call `filepath.EvalSymlinks(dir)` first.
2. **Implementation-only:** the binding at `build_test.go:171` uses `_verify_release_commit` as its code marker, but that function holds only the committed-tree check. Optional fix: add a marker for `staged tree differs from the approved candidate`.
3. **Director decision:** `canon-spec.md:498` says "Go and Terraform prep perform bookkeeping only." That contradicts Terraform's pre- and post-check builds (`terraform/build.sh.tmpl:402-447`), the AC113 lock-file bullet (`:461`), and AT7.
4. **Director decision, outside AC113 scope:** Go's ordinary build still uses `_tmp_root` (`go/build.sh.tmpl:364`). With a repository-local `TMPDIR`, its compile directory lands inside the repository, although `canon-spec.md:397` calls it "external".
