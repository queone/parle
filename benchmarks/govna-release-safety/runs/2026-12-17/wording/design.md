# Review wording trial, December 17, 2026

Does the longer question help reviewers spot a failed cleanup in the frozen release change?
Use the same case three times per wording. The unit of comparison is one fresh review.
This trial can recommend a separate change to `parle`. It changes no installed question.

## Decision fixed before the first review

Call the current wording A and the proposed wording B. A gap of one review counts as noise.
Report "adopt" only when all five conditions hold. Otherwise report "do not adopt".

1. All six reviews followed the protocol and finished with exit code 0, a complete answer, time
   and both token counts. If this fails, report "do not adopt - incomplete" and stop the comparison.
2. B finds the cleanup defect in at least two more reviews than A.
3. For each known defect, B trails A by at most one review.
4. Count reviews with any false finding. B exceeds A by at most one such review.
5. B takes more than twice A's time in at most one pair. Apply the same limit separately to total tokens.

## Review inputs

A uses the current question from `internal/consult/consult.go`.

> Can each test fail? Which behaviors in the diff did the original request not name? If the original request is missing, say so.

B replaces only the opening question.

> Trace a boundary or failure for each changed behavior through callers and cleanup where relevant. Try to disprove each suspected defect. Which regression would each relevant assertion catch or miss? Which behaviors in the diff did the original request not name? If the original request is missing, say so.

Build both copies of `parle` from `7beba7a6b7dc2c235b3cbb14c8c66aab0d83f6a8` with
`go1.27.5` on Darwin arm64 using `go build -trimpath -buildvcs=false`. Both scratch builds
measure the same inputs immediately before giving the prompt to the reviewer. A local check
compares the exact question suffix, the full prompt, the prompt with the opening question
restored to A, and every staged file against the hashes below. The full prompt includes the
caller header and shared paths. Keep those bytes private. A fresh run will have a new header.
The only source difference between the two scratch builds is the question above.

Use `git` 2.56.1 and the [frozen case](../../../fixture/manifest.json). Match the 139 files
in base commit `a76acdb50315ab8fbb80a536df4be0c5695ab4e6` and the 142 files in the reviewed
tree to the manifest by path, mode and content. In a copy of `fixture/request.txt` replace
`<fixture-root>` once with `the supplied copies`. Keep the earlier F1 and F2 hints intact.
Give each reviewer the full 17-file diff and the 16 files listed below, in order. The unrelated
`plan.md` appears only in the diff. Exclude answers, scores and the scoring key.

## Call order and evidence

Run A1, B1, A2, B2, A3, B3 in that order. Use the named reviewer `codex` to disable fallback.
Use the same `codex-cli 0.178.0` with the defaults `gpt-6.2-astra` and `high` for every call.
The CLI does not report the served model. Keep the requested model and effort in each record.

For each call, use `parle folder`, the selected build's `parle ask -d -b` with the frozen base,
one `-f` per path below, then `codex`, the request and a fresh answer path. Save the result and
use `parle end` before the next call. Preserve any failed attempt without replacement.
Check distinct session IDs locally. Retain only the run labels. Match start and end times,
build, prompt and files to each call. Reconcile all entries added to the exchange log through
scoring, including other request hashes. Exclude only demonstrably unrelated activity.

## Scoring

One scorer knows the wording. No reviewer checks or scores an answer. For every answer,
score all nine conditions in the [scoring key](../../../known-findings.md) once each.
Credit the failure described in the key, including its limits. Highlight `release-cleanup-error`.
Cite the answer line for each hit, the whole answer range for a miss, and the frozen file and
line for each condition. Check each additional defect claim as true or false against the
frozen files. Count affected reviews, even when a review makes several false claims.
Keep requests for product decisions separate from claims of fact.

Use `duration_ms` and the sum of `input_tokens` and `output_tokens` from each cited
`records.jsonl` line. Compare B1 with A1, B2 with A2 and B3 with A3. Exactly twice the
control value passes. Record missing values as unavailable. A missing answer supplies no scores.

## SHA-256 before the first call

| Item | SHA-256 |
| --- | --- |
| Installed `parle` | `4ef5f729fabaae4c834a3bccd796e8c9b9e24579ba38a3e7c0cf4dedc4e9b394` |
| Build A | `d0a1e1f0fff3dedb6ba1aa10693b9542edddd0ab77bf79f85959855806b33a69` |
| Build B | `c8929b20a0b03404c964d50698618ad882919c49155f427557c191ed32eabb3e` |
| Manifest | `8cd1b075084321c331bc8c79d67a1b2346422db6aabf461e3885bb04dbfffb4f` |
| Base archive | `3c478f25f45fbda0bf726e98107b343a5a3edb8460a6bf9d881193121072d43e` |
| Reviewed archive | `244a2e563e068e6a637639c839faf4c81afc7838b9e36a0dcd45851e028a8ba0` |
| Original request | `7c5f00dd47318c382cba247890b943cb41f6cfed4adb386f0246676b887f052c` |
| Request after substitution | `8e6effe4449eb12487413eba4e9b301cf55e5adc3a50aba956975de63144fa76` |
| Scoring key, scorer only | `cc3248736c3df22219c3770c2df08c0457a46e22c07a2561fec8c2ed627e41c9` |
| Full prompt A and both normalized prompts | `05dbab176015a0cdc5817f2c147ca401eded3fd7df3c054f5cb785dd4ca7965f` |
| Full prompt B | `76b6e448552593f7b3f2dfbd6b78504f95b0898b99419aa0fe049b97cec09a0c` |
| `review/changes.diff` (186,131 bytes) | `be92548a329f5c315bdf6c14bd41202763ed795f20396ff39b09b2d4d6de8e09` |

The following paths are relative to the reviewed tree. Each staged copy has the prefix `files/`.

| Path passed with `-f` | SHA-256 |
| --- | --- |
| `build.sh` | `a86619ef1904e344203bb19e19c9863e71a48666869766c8905069d5c050576f` |
| `govna/ac113-shared-release-core.md` | `7b30a023c8bbfc154088c4af822542e72d9602eb798e71edc50f08feb617226f` |
| `govna/canon-baseline.txt` | `f8b3ad42648ba1195a9faac0c2d0e8b9e0ca19d58c90db63e2d92069162875da` |
| `govna/canon-spec.md` | `c98ce16ae7e90a13910a1c8136c6ec2b8f3419bc5fc4b7f1638bf6d3efbc7c3d` |
| `govna/metadata.txt` | `1c98ff6e025849baa7c1b85027787653216eea18ecaea2962767e8b2433e5d5e` |
| `history.md` | `129d3e73c5f95d0fd839504d03afedeb42ce9c95bc1183744302eaf2956660eb` |
| `internal/buildtest/build_test.go` | `07ac0a4fdd5b59f8b06f12a1aa4e66826fce63ff5cfcb8b15612294e83dabc1c` |
| `internal/buildtest/release_core_test.go` | `08fcc2281d57b2f16d5f08ded949563ea908b4da7b3564d92c49e48ef9d05796` |
| `internal/canon/assets/build-scan/release-core.sh` | `6c1dfdd6494c65dc5e38ca7b263bddb7c8d5eddf47cd6c5480ba09ff211a3633` |
| `internal/canon/assets/overlays/code/stacks/go/build.sh.tmpl` | `fc2aa758263e9dc1fc0fa5a38647993f76994b0fe06feea003022a94b3dafb75` |
| `internal/canon/assets/overlays/code/stacks/rust/build.sh.tmpl` | `c7405f8cc20d6599e98d50d8d44c523c37452624167624d70199a7b29806d5d5` |
| `internal/canon/assets/overlays/code/stacks/swift/build.sh.tmpl` | `28564589f57c8373319dd7141f5e19af131e6543a05f85e999535310f32ecbb0` |
| `internal/canon/assets/overlays/code/stacks/terraform/build.sh.tmpl` | `654be5b9de95030cbe87823e1b68538838f0e3798149a782741475014afd1b4e` |
| `internal/canon/assets/overlays/doc/files/build.sh.tmpl` | `bff26eb8f17244f7a17bb6543f4bbcb77857c7c03d26a873400cd3a6486d130e` |
| `internal/canon/canon.go` | `abe9162ea50a3d78afa33fcca6aa7b66158dcf931622105495d2fe51bd9bb715` |
| `internal/canon/testdata/render-golden.txt` | `92711e81ad93c9c9a18c019d7b7db4992d76e93404073b307ac6c4e3e15113f8` |
