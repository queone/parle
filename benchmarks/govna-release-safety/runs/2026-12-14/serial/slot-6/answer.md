## Findings

**F1 is resolved and F2 is resolved; I found no regression and no blocking defect.** This is from reading source only; nothing was run, and I did not compare `render-golden.txt` or `canon-baseline.txt` byte-for-byte. Two Low items remain, both implementation-only. I number them from F5 because the AC already records F3 and F4 (`govna/ac113-shared-release-core.md:65-67`), so starting at F3 would collide.

### F5 [Low] The Go-side "outside worktree" assertion cannot fail for resolved or symlinked paths

- **Evidence:** `internal/buildtest/release_core_test.go:126-130` and `:179` call `filepath.Rel(dir, owned)` with `dir` straight from `t.TempDir()`.
- **Why it is blind:**
  - On macOS `dir` is `/var/folders/...`, while `_release_temp_root` emits physical `/private/...` paths, so an in-worktree physical path still yields a `..` prefix.
  - In the `symlink` case a regressed wrapper would log `<other tempdir>/linked-tmp/govna-*`, which is also `..`-relative on every platform.
  - The `local-tmp` emptiness check (`:135-138`) runs after cleanup, so it does not compensate.
- **Effect:** A wrapper that regressed to raw `TMPDIR` would still fail the test, but only indirectly: the owned directory would enter the snapshot and prep or release would refuse (exit 24/25). The assertion named in the AT9 evidence is not what catches it.
- **Minimal correction:** Apply `filepath.EvalSymlinks` to `dir` and to `filepath.Dir(owned)` before `Rel`, in both tests.

### F6 [Low] Swift prep loses its signal traps after the first build

- **Evidence:** `_prep_owned_open` installs HUP/INT/TERM traps (`release-core.sh:352-355`). Swift prep then calls `build_main` (`swift/build.sh.tmpl:925`), whose `_run_isolated` ends with `trap - HUP INT TERM` (`swift/build.sh.tmpl:695`).
- **Effect:** For `_prep_apply`, the gaps around the second build, and `_prep_plan_verify` (`:926-929`), a signal no longer reaches `_prep_signal_exit`. The EXIT trap survives and Bash runs it on a fatal signal, so `govna-prep.*` should still be removed; that is from memory of Bash behaviour, not tested here. What is lost is the conventional 129/130/143 exit path.
- **Not affected:** Rust clears the same traps (`rust/build.sh.tmpl:229`) but calls `_prep_owned_close` immediately after (`:1404-1406`).
- **Minimal correction:** Re-install the three prep signal traps after each `build_main` in Swift prep, or have `_run_isolated` restore the prior traps instead of clearing them.

## F1 — resolved

- **Resolver:** `_release_temp_root` (`release-core.sh:282-295`) resolves both sides with `pwd -P`, quotes the worktree in the `case` pattern so it matches literally, rejects a root equal to or inside the worktree, and falls back to `/tmp` then `/var/tmp`.
- **Callers:**
  - Shared wrappers: `_release_core_main` (`:301-307`) and `_prep_owned_open` (`:346-351`).
  - Go wrappers: root `build.sh:1081-1087` and `:1319-1325`; Go template `:1045-1051` and `:1283-1289`.
  - Rust token manifests: `rust/build.sh.tmpl:841`.
- **Other temp users:** The remaining `${TMPDIR:-/tmp}` and `_tmp_root` scratch files inside prep (`rust:1248`, `terraform:620`, root `:1780`, `:1815`, `:2417`, `:2512`) all run after `TMPDIR` is re-exported to the external root.
- **Scope of the override:** Each caller declares `local TMPDIR` first, so the export does not leak past prep or release.
- **Trap interplay:** No build path clears the EXIT trap during prep or release.
- **Spec and binding:** `canon-spec.md:327` and `build_test.go:175` are present, and `_release_temp_root` is in the helper list (`build_test.go:450`).

## F2 — resolved

- **Mutations are real:** Each one in `release_core_test.go:19-23` corrupts actual state through the `git` wrapper. The `GIT_INDEX_FILE` test correctly skips the temporary-index captures.
- **Each guard is individually load-bearing:** Removing any one either reaches the stubbed push (`UNEXPECTED PUSH`, status 99) or trips a different guard whose message fails the exact-string match.
- **Coverage:** All five profiles run through their real entry points, and the remote is checked for no refs.
- **Bindings:** `build_test.go:171-174` point at this regression.

## Other checks

- `history.md:20` carries the exact `terraform init` correction.
- Canon version is 0.128.0 in `canon.go:15` and `metadata.txt:2`.
- Terraform and DOC prep return after `_prep_owned_open` without `_prep_owned_close` (`terraform:400-445`, `doc:282-295`); the EXIT trap cleans up, and `TestPrepRefusalCleansTemporaryState` covers it.

## Director-owned decisions

None. Ratify and Package remain pending as stated.

This session is in plan mode, but the request is a read-only review, so I wrote no plan file and made no edits.
