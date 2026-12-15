**Verdict:** F1 and F2 are resolved with no regression found. Three new findings remain, none of which reopens a settled decision. This was a read-only review: I ran nothing and compared `reviewed/` against `base/` and `tracked.patch`.

**Numbering:** the AC already records F3 and F4 as corrected (`govna/ac113-shared-release-core.md:65-67`), so new findings start at F5 rather than F3 to avoid a collision.

## Findings

### F5 [Low] Swift release strands a commit when the message has trailing whitespace
- **Evidence:**
  - Swift passes the message untrimmed in `swift/build.sh.tmpl:887` (prep) and `:984-989` (release). Rust, Terraform and DOC trim it (for example `rust/build.sh.tmpl:1454-1455`, `:1554`).
  - `git commit -m` strips trailing whitespace, so the exact-message guard at `release-core.sh:139-142` fails after the commit exists.
  - A rerun is then refused at `release-core.sh:176-180`, because the tree is clean and the HEAD message differs.
- **Effect:** `./build.sh prep v1.2.3 "Fix thing "` followed by the printed release command passes every pre-approval check, creates the commit, then refuses. The repository holds an untagged commit that the tool will never reuse, and the refusal gives no recovery hint. In `base`, the same Swift input committed, tagged and pushed.
- **Scope:** Go has the same hazard (`go/build.sh.tmpl:2212-2214`), but it predates this AC.
- **Minimal correction, either of:**
  - Trim the message in Swift's `prep_main` and `release_main`, as the other three stacks do.
  - Refuse before the prompt in `_release_core_run` when `git stripspace` would change the message.
- **Owner:** Director. The first option changes Swift parsing; the second changes Go's release behaviour, which is out of scope.

### F6 [Medium] Retry-path guards have no adversarial regression in any stack
- **Evidence:**
  - Untested guards: the retry eligibility refusal at `release-core.sh:176-180` and the three post-approval retry checks at `:234-247`.
  - No test under `internal/buildtest` contains any of their refusal strings.
  - `TestReleaseCoreCandidateAndRetry` exercises only the successful retry (`release_core_test.go:365-376`).
  - The binding for "Reuse an approved retry commit only when…" names that test (`build_test.go:180`).
- **Effect:** this is the same class as F2. Deleting the eligibility check would let release tag and push any clean HEAD whose CHANGELOG row is already committed, in all five stacks, with every test still green.
- **Minimal correction:** add retry scenarios per stack, in the style of `TestReleaseCoreRejectsCorruptedResults`:
  - clean tree with a different HEAD message;
  - after approval: dirty the tree, move HEAD, and amend the message;
  - require each specific refusal, no tag, and no push;
  - point the retry binding at the new test.
- **Owner:** implementation-only.

### F7 [Low] The `y`/`Y`-only prompt change is unbound and untested
- **Evidence:**
  - The claim "Accept only `y` or `Y` at the release approval prompt." was added to `canon-spec.md` `## Release Command`, but has no entry in the bindings at `build_test.go:167-185`.
  - Every prompt test feeds only `n\n` (for example `build_test.go:3507`, `:3751`).
  - `base` Swift accepted `yes` and `YES` (`base/.../swift/build.sh.tmpl:1022`); the AC changes that (Summary item 3).
- **Effect:** widening the `case` at `release-core.sh:225-231` back to accept `yes`, or to accept anything, would pass the suite.
- **Minimal correction:** add a binding and a per-stack test that feeds `yes\n` and requires `release aborted` with unchanged Git state.
- **Related gap:** the two lock-file claims (Rust `Cargo.lock`, Terraform `.terraform.lock.hcl`) are also unbound. `TestPrepOptionalLockfiles` already covers them, so they only need bindings.
- **Owner:** implementation-only.

## F1 and F2

- **F1 resolved.**
  - `_release_temp_root` (`release-core.sh:282-295`) resolves both the worktree and the candidate root physically, skips roots inside the worktree, and falls back to `/tmp` then `/var/tmp`.
  - All ten prep and release wrappers use it, including Go's own (`go/build.sh.tmpl:1045`, `:1283`).
  - Each caller scopes the `TMPDIR` override with `local`, so it does not leak.
  - Cleanup survives the Rust and Swift builds resetting signal traps, because the EXIT trap stays installed.
- **F2 resolved.** Each of the five mutations in `TestReleaseCoreRejectsCorruptedResults` reaches push if its guard is removed, and each requires its specific refusal string. The temporary-index captures are correctly excluded from the staging mutation.

**Non-blocking note on the F1 test:** the direct containment assertions are lexical (`release_core_test.go:92`, `:127-128`). In the symlink case they cannot see a root that resolves into the worktree. That case is still caught indirectly, because state inside the worktree makes prep and release fail on their own path and candidate checks. Comparing physically resolved paths on both sides would make the assertion direct.

## Checked with no issues

- Core block identity and placement in all five templates and root `build.sh`.
- Hooks for each stack, including DOC's annotated tag.
- Rust `Cargo.lock` and Terraform lock patterns.
- Swift snapshot before dependency resolution.
- The `history.md` wording, the v0.128.0 version in `canon.go`, `metadata.txt` and baseline, and `plan.md` left untouched by this work.
