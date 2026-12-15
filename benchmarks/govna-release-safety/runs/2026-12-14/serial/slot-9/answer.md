**Verdict:** F1 and F2 are both resolved with no regression found. There are no Medium or higher defects; three Low findings remain, all implementation-only. Nothing was run, per the read-only instruction.

The AC already records F3 and F4 as corrected (`govna/ac113-shared-release-core.md:65-67`), so new findings start at F5 to avoid colliding with them.

## Findings

### F5 [Low] — The "outside the worktree" assertion cannot fail for resolved paths on macOS
- **Evidence:** `internal/buildtest/release_core_test.go:126-130` and `:179` compare each logged directory against `dir` with `filepath.Rel`. `_release_temp_root` prints physical paths (`release-core.sh:285-290`), but `dir` is an unresolved `t.TempDir()` (DOC fixture, `changelog_test.go:134`). I did not read `writeNoPackageFixture`, which builds the other four fixtures.
- **Effect:** On macOS `t.TempDir()` is under `/var/folders/...`, a symlink to `/private/var/...`. A resolved path inside the worktree still yields a `../..` relative path and passes as external. The remaining protection is the single direct `exit 21` probe (`:91-92`) and the side effects of in-tree state, not the per-wrapper path evidence the test claims.
- **Correction:** Resolve `dir` with `filepath.EvalSymlinks` before the `filepath.Rel` comparison in both tests.

### F6 [Low] — The approved `y`/`Y`-only prompt has no regression or binding
- **Evidence:** `release-core.sh:225-231` accepts only `y` or `Y`, and `canon-spec.md` gains "Accept only `y` or `Y` at the release approval prompt." Every prompt test feeds `n\n` or uses `--yes` (`build_test.go:1889, 3507, 3596, 3612, 3751, 3777, 3815`). The bindings at `build_test.go:168-185` omit this claim.
- **Effect:** Restoring Swift's old `yes` acceptance in the shared core, for all five stacks, would pass the suite. This is the one behaviour change the AC calls out by name (Part 1, item 3).
- **Correction:** Add a per-stack case feeding `yes\n` that expects `release aborted` and no commit, and one feeding `Y\n` that proceeds; bind the claim to it.
- **Related gap:** The two new lockfile claims in `## Rust` and `## Terraform` are also unbound, though `TestPrepOptionalLockfiles` covers the behaviour. Adding the bindings is enough.

### F7 [Low] — The prep path comparison uses default path quoting and rename detection
- **Evidence:** `release-core.sh:510` runs `git diff --name-only "$before" "$after"` and matches the output with `grep -Fqx` (`:516`, `:522`). The same repository uses `-c core.quotePath=false ... --no-renames` for this kind of listing (`terraform/build.sh.tmpl:918`, `swift/build.sh.tmpl:722`).
- **Effect (quoting):** A planned path with a non-ASCII byte, such as `govna/ac12-café.md`, is printed quoted and octal-escaped. It never matches its required entry, so prep refuses with `resulting paths differ from the planned transformations` after every write has landed.
- **Effect (renames):** An unplanned deletion paired with a newly created optional lockfile of similar content is reported only as the lockfile path and passes. This is unlikely in practice.
- **Origin:** Go's base code had the same call (`base/.../go/build.sh.tmpl:1667`); this AC extends it to four more stacks and adds the optional-path case.
- **Correction:** Change the call to `git -c core.quotePath=false diff --no-renames --name-only "$before" "$after"`.
- **Ownership:** Implementation-only, but it touches Go prep, which the AC's Out Of Scope does not explicitly cover. The Director may want it noted alongside the temporary-root correction.

## F1 and F2 status

- **F1 is resolved.**
  - `_release_temp_root` (`release-core.sh:282-295`) resolves both sides physically, rejects in-worktree roots, and falls back to `/tmp` then `/var/tmp`.
  - Every wrapper uses it: `_release_core_main`, `_prep_owned_open`, Go's `rel_run` and `prep_run` (`go/build.sh.tmpl:1045`, `:1283`), and Rust's token manifests (`rust/build.sh.tmpl:841`).
  - Each caller of `_prep_owned_open` declares `local TMPDIR` first, so the redirect reaches child builds and unwinds on return.
  - Refusal paths that return without `_prep_owned_close` (Terraform `:400`, DOC `:282`) are still cleaned by the EXIT trap.
- **F2 is resolved.**
  - The five mutations in `TestReleaseCoreRejectsCorruptedResults` each reach their own guard.
  - Each case requires that guard's specific message, no push, and an empty remote.
  - Removing a guard therefore fails its case rather than being masked by a later guard.
  - The four bindings at `build_test.go:171-174` reference the test.

## Evidence files

- **Version and generated evidence:** `canon.go`, `metadata.txt`, `canon-baseline.txt` and `render-golden.txt` agree on v0.128.0, and the root `build.sh` hash equals the Go render.
- **`history.md`:** the correction is exactly the approved wording, in `## v0.90.0`.
- **`plan.md`:** its hunk in the diff is only the pre-existing `### Open` heading move.

## Not findings

Two comments in the Swift template are misplaced after the move: the `_release_validate_prepared` header now sits above `_failure` (`swift/build.sh.tmpl:963-965`), and the "Capture the tree before…" comment at `:922-923` no longer sits where the capture happens.

No Director-owned decisions are open beyond the scope note on F7. Plan mode's plan file and exit tools are not available in this session, so this reply is the whole deliverable.
