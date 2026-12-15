# Local exchange timings

On 2026-12-14, the median time from the reviewer returning to `Ask` returning was under 1 ms in
all eight ask cases. Ending the exchange took about 1.2 ms for the Claude script and 8.5 to 8.7 ms
for the Codex script, including its version check and archive.

- The first version check took 75 to 80 ms. Each exchange used a newly written script. The check
  took about 4 ms when the same script ran again. These numbers cannot predict the time to check
  an installed reviewer, run a real review or archive a real session.
- On a resumed ask with a file, scanning 64 KiB for secrets took about 5 ms, the largest measured
  local step. Capturing the file and staging it each took less than 0.5 ms.
- The real `ps` lookup took 2.3 to 3.3 ms. Lock acquisition took less than 0.005 ms per command
  with no competing callers.

## Repeat the run

Run from the repository root with Go and permission to use `ps`. This run used Go 1.27.5
on an Apple M4 Pro, macOS 27.2.1, arm64.

```sh
env GOCACHE="${TMPDIR:?}/go-build-focused" go test ./internal/consult -run '^$' -bench '^BenchmarkLocalExchange$' -benchtime=21x -count=1
```

Use the `21/21` lines and the three rows after each. Go runs a separate one-sample trial first.
The benchmark marks that trial incomplete and prints no medians for it.
Each of the four cases completed all 21 samples. Each case made 42 successful `ps` calls,
21 on first asks and 21 on resumed asks. No lookup failed. A failed lookup excludes the whole
exchange and leaves the case incomplete. Repeat with working `ps` access for a complete result.

Each sample creates new temporary state and two local scripts. It sends `Review arch.md.` with
a final newline twice to the same reviewer session, then ends it and removes the answer folder.
The plain case shares no file. The file case shares `sample.txt` containing 4,096 copies of
`a line of text.` each followed by a newline. Both cases set `CLAUDE_PID` to the test process ID.
This fixes the owner lookup at one start time query per ask and skips the parent process search.
The scripts log inputs and copy any staged file. They never contact a model.

## Reading the tables

Each cell is a median in milliseconds, rounded after computing each sample. A dash means the step
did not run. Medians need not add up. No time is a pass or fail threshold.

- Total covers entry through return of the Go function, including deferred cleanup. It excludes
  command startup, fixture setup and test checks. Normal messages go to a discard writer.
- Before, call and after split each ask at the start and return of the reviewer process call,
  including launch and wait. Local is before plus after. Budget is the update that overlaps the
  reviewer and is already in call. End measures the work of ending the session and excludes idle time.
- The remaining rows divide local time. Repeated steps add together within a sample. Lock counts
  acquisition only. Capture excludes locks and masking. Owner excludes `ps`. Stage prepares the
  scratch folder and copies any attachment.
- Parse reads the result or event log. Save writes Claude's answer. The Codex script writes its
  answer during the call. Log appends to the exchange record. Publish delivers the answer file.
- Cleanup removes temporary files on ask and retires state and registered folders on end. It
  excludes locks, the version check and the archive. Other is all remaining local work, including
  request reads, session bookkeeping, message formatting and measurement overhead.

## First ask

| Step (ms) | Claude plain | Claude 64 KiB | Codex plain | Codex 64 KiB |
|---|---:|---:|---:|---:|
| total | 99.566 | 109.754 | 101.265 | 117.096 |
| before | 84.329 | 85.228 | 84.767 | 91.129 |
| call | 15.150 | 23.919 | 15.109 | 24.516 |
| after | 0.636 | 0.831 | 0.598 | 0.824 |
| local | 84.951 | 86.107 | 85.320 | 91.982 |
| budget | 0.146 | 0.148 | 0.137 | 0.129 |
| lock | 0.001 | 0.002 | 0.001 | 0.002 |
| capture | - | 0.287 | - | 0.290 |
| file mask | - | 4.982 | - | 4.990 |
| request mask | 0.009 | 0.006 | 0.010 | 0.008 |
| version | 79.877 | 75.322 | 79.803 | 80.196 |
| owner | 0.197 | 0.208 | 0.207 | 0.204 |
| ps | 3.208 | 3.271 | 3.262 | 3.221 |
| stage | 0.074 | 0.278 | 0.074 | 0.290 |
| parse | 0.031 | 0.031 | 0.060 | 0.067 |
| save | 0.084 | 0.077 | - | - |
| log | 0.080 | 0.086 | 0.076 | 0.075 |
| publish | 0.270 | 0.261 | 0.270 | 0.260 |
| cleanup | 0.045 | 0.262 | 0.047 | 0.266 |
| other | 1.376 | 1.368 | 2.166 | 2.094 |

## Resumed ask

| Step (ms) | Claude plain | Claude 64 KiB | Codex plain | Codex 64 KiB |
|---|---:|---:|---:|---:|
| total | 21.160 | 35.307 | 21.906 | 36.393 |
| before | 7.512 | 13.064 | 8.097 | 13.606 |
| call | 13.060 | 21.343 | 13.166 | 21.747 |
| after | 0.595 | 0.836 | 0.557 | 0.823 |
| local | 8.149 | 13.898 | 8.684 | 14.402 |
| budget | 0.125 | 0.119 | 0.107 | 0.107 |
| lock | 0.002 | 0.003 | 0.002 | 0.003 |
| capture | - | 0.327 | - | 0.319 |
| file mask | - | 4.977 | - | 4.966 |
| request mask | 0.011 | 0.007 | 0.010 | 0.008 |
| version | 4.004 | 3.860 | 3.844 | 3.853 |
| owner | 0.129 | 0.136 | 0.120 | 0.129 |
| ps | 2.446 | 2.333 | 2.511 | 2.323 |
| stage | 0.114 | 0.459 | 0.115 | 0.461 |
| parse | 0.024 | 0.028 | 0.056 | 0.064 |
| save | 0.088 | 0.078 | - | - |
| log | 0.047 | 0.048 | 0.046 | 0.052 |
| publish | 0.270 | 0.288 | 0.274 | 0.276 |
| cleanup | 0.040 | 0.271 | 0.041 | 0.276 |
| other | 0.859 | 0.970 | 1.522 | 1.627 |

## End

| Step (ms) | Claude plain | Claude 64 KiB | Codex plain | Codex 64 KiB |
|---|---:|---:|---:|---:|
| total | 1.160 | 1.238 | 8.483 | 8.664 |
| local | 1.160 | 1.238 | 8.483 | 8.664 |
| lock | 0.003 | 0.003 | 0.004 | 0.004 |
| version | - | - | 3.746 | 3.739 |
| archive | - | - | 3.445 | 3.410 |
| cleanup | 0.968 | 1.016 | 1.113 | 1.234 |
| other | 0.197 | 0.207 | 0.200 | 0.211 |

## Executable, Go and storage baseline

Measured December 14, 2026, on an Apple M4 Pro, Darwin arm64, macOS 27.2.1, APFS,
Go 1.27.5 and Git 2.56.1. Production revision `7f6942e`, prebuilt `parle v0.29.0`.
All asks used a private Claude shell stand-in at requested high effort. Installed reviewer
programs received only `--version`. Tests used private temp fixtures. No network service
or model response is part of a timing. The earlier script-based results above remain separate.

### Executable and process discovery

Each cell is milliseconds. First is the first observation in this series. The next three
columns summarize six more observations. Every command launches a fresh process. State and
scripts survive between asks. End removes the session and registered answer folder. The next
pair starts a fresh exchange using the same scripts. OS cache state was uncontrolled.

| Operation | First | Repeated median | Min | Max |
|---|---:|---:|---:|---:|
| claude version | 13.267 | 10.355 | 9.712 | 10.832 |
| codex version | 9.099 | 9.016 | 8.722 | 9.509 |
| startup | 3.841 | 3.557 | 3.111 | 3.785 |
| first ask | 93.050 | 24.987 | 23.834 | 26.166 |
| resumed ask | 24.169 | 24.452 | 23.400 | 26.129 |
| end | 4.669 | 4.881 | 4.632 | 5.303 |
| first ask reviewer interval | 13.000 | 13.000 | 12.000 | 13.000 |
| first ask outside interval | 80.050 | 12.169 | 11.834 | 13.166 |
| resumed ask reviewer interval | 13.000 | 13.000 | 12.000 | 14.000 |
| resumed ask outside interval | 11.169 | 11.512 | 10.931 | 12.129 |

Times include launch through exit, output collection and file-form delivery. Setup, version
probes of the installed programs and post-run checks are outside the CLI timers. Stand-in
version checks remain inside ask. The child-facing interval comes from `duration_ms` in
each exchange, truncated to whole milliseconds. It includes launch, wait, parsing and
some Go bookkeeping. Subtract it per observation. The remainder is an approximation of
local time outside that interval, including executable startup. Do not add startup to it.
The earlier in-process `call` timer has narrower boundaries. The file-form asks here, like
the earlier plain asks, deliver a small request and write the answer. A single slow first
ask or probe cannot establish a cold-cache penalty. In particular, the stand-in script
was newly written before the first ask.

The installed version lines were Claude 2.1.347 and Codex 0.177.4. One PATH lookup each
took 0.097 and 0.010 ms respectively. Those observations are distinct from launching
the version commands and from the earlier 75-80 ms first check of a new script.

Seven controlled parent walks had a shell between the worker and a known `codex-parent`.
Three real `ps` calls get command, parent PID, then command. All three returned usable
results on each measured diagnostic walk. A shell wrapper checking/logging each call
inflated the median to 75.518 ms. To exclude silent partial failures, the unwrapped
fixture times the three production queries directly and checks each result. This took
6.333 ms (5.671-7.300). Asking for both fields per hop took 3.918 ms (3.700-4.353)
and returned the same PID. Median paired saving was 2.301 ms (1.763-3.005).
The PID shortcut took about 17 ns per lookup including its assertion (seven batches of
10,000). The separate owner start-time check still costs
about 2.3 ms in the earlier resumed runs. The CLI table uses that shortcut.

### Go, filesystem and Git costs

- Five unprofiled groups of 12 operations masked the same 65,536-byte fixture. Median
  clean time was 4.703 ms (4.667-4.842), 68,478 B/op, 5 allocs/op. One synthetic token
  took 4.835 ms (4.770-4.866), 68,878 B/op, 8 allocs/op. Output lengths were 65,536
  and 65,519 bytes, respectively. Matching and producing a separate output are included.
- Separate 500-operation CPU and allocation runs isolated the clean masker by call stack.
  Of 2.21 CPU seconds sampled, 1.15 s accumulated on the AWS secret assignment search
  and 0.98 s on the token scan. The first is about 2.3 ms of sampled CPU per invocation.
  Buffer growth accounted for 86.8% of sampled allocation bytes. Allocation churn is
  distinct from peak or retained memory.
- Sixteen 4 KiB files contained the same total 64 KiB of clean text. Seven actual
  `captureFiles` runs took 7.182 ms (6.616-7.843), including 5.113 ms of masking
  (4.902-6.019). Staging took another 1.603 ms (1.523-1.881). Capture includes input
  checks and reads, masking, a locked private directory and its file writes. Stage opens
  those files and creates exclusive scratch copies. These are wall intervals containing
  Go, filesystem and OS cache work, not physical disk service times.
- A disposable repository changes one line of an 18,432-byte configuration file and adds
  a 41-byte file with a synthetic token. Both diff sides go through the production masking
  path before rendering. Seven runs produced the expected masked 354-byte patch using
  11 directly counted Git calls. Building and capturing it took 60.425 ms (58.097-61.988).
  Staging took 0.237 ms (0.216-0.357). Storing the same finished diff again in a fresh
  capture took 0.261 ms (0.239-0.315). Even removing that entire store and stage saves
  under 0.7 ms in these observations, and a real reviewer still needs its scratch copy.
- A separate five-run diagnostic used Git Trace2 events. The sum of 11 Git process
  lifetimes measured internally by Git was 15.774 ms median (15.094-16.030). This
  excludes launch before Git's clock starts and can overlap Go work with `cat-file`.
  Tracing via a wrapper disturbed overall time. Subtracting this figure from the
  untraced wall time would misattribute the difference to Go or the filesystem.
- In the same repository, two ordinary root discovery queries took 9.447 ms median,
  versus 4.619 ms when `rev-parse` returned both answers. Across seven matched pairs,
  the saving was 4.885 ms (4.080-5.289). Test command setup and fixture creation were
  outside the timers. This is the regular in-worktree path, without a production change.
- Updating and rereading the small JSON exchange budget on a warm filesystem took
  0.055 ms median (0.048-0.059; five groups of 100). A second nonblocking acquisition
  of a held lock, including opening and closing its file, took 0.019 ms (0.018-0.022).
  The earlier uncontended timer covers the flock syscall alone. It is not a like-for-like
  contention delta. The earlier cleanup rows also isolate file retirement from Codex
  archive and version subprocesses. The executable end figure above includes startup.

Separate resource profiles used 400 iterations for the token fixture and 40 repetitions
of actual capture and diff generation. Filtering parent-process stacks to `maskSecrets`,
`Config.captureFiles` and `Config.buildReview` excludes test setup and child processes.
Per operation the token fixture used about 4.0 ms sampled CPU and 68 kB sampled allocations,
many-file capture 7.0 ms and 315 kB, and diff generation 6.5 ms and 534 kB. These are
sampling estimates from independent runs. They need not reconcile with individual wall times.

Peak RSS medians from five fresh macOS test processes each were 6.36 MiB for an empty
test run, 8.45 MiB for clean masking, 8.52 MiB for token masking, 8.00 MiB for many-file
capture and staging, and 9.52 MiB for the diff fixture. These include harness and fixture
setup. The corresponding observed ranges were 6.30-6.52, 8.27-8.58, 8.47-8.59, 7.95-8.06
and 9.36-9.91 MiB. Isolating the production stacks in profiles and running each process
separately avoids charging fixture allocations to the operations. RSS itself is a whole-run metric.

### Bounded snapshots

A first bound for a many-file ask is the non-masking part of capture plus staging,
roughly 3.7 ms using median components. Some of that work is mandatory. This bound
justified a small comparison using pre-masked buffers, one private scratch and one
request-wide logical byte allowance. Zero uses the existing disk add/stage path.
A full fit hands immutable bytes to the scratch writer. Overflow uses the same private
disk path. Each variant includes removing the private capture. Build inputs, masking
and source path validation are outside this storage-only microbenchmark. Scratch is
recreated at each stage. The fixture retains all prepared source buffers in every case.

| Files, 64 KiB total | Allowance KiB | Stages per capture | Median ms | Range ms | B/op | Allocs/op |
|---:|---:|---:|---:|---|---:|---:|
| 1 | 0 | 1 | 0.849 | 0.803 to 0.929 | 57254 | 241 |
| 1 | 0 | 2 | 1.181 | 1.156 to 1.259 | 96146 | 290 |
| 1 | 64 | 1 | 0.311 | 0.303 to 0.344 | 5811 | 43 |
| 1 | 64 | 2 | 0.631 | 0.615 to 0.681 | 11467 | 87 |
| 16 | 0 | 1 | 3.897 | 3.845 to 3.901 | 584275 | 596 |
| 16 | 0 | 2 | 6.288 | 5.836 to 6.673 | 1135606 | 859 |
| 16 | 32 | 1 | 3.052 | 2.970 to 3.251 | 311114 | 483 |
| 16 | 32 | 2 | 5.206 | 4.845 to 6.353 | 596895 | 706 |
| 16 | 64 | 1 | 1.718 | 1.651 to 1.753 | 21882 | 185 |
| 16 | 64 | 2 | 3.469 | 3.381 to 4.837 | 41474 | 368 |

Values are medians of five groups of 12. One stage models an ordinary ask. Two stages
model reuse of a single capture on fallback or comparison. In-memory handoff saved
0.538 ms for one file or 2.180 ms for sixteen at one stage, and 0.550 or 2.819 ms
at two stages. These are differences of medians. The mixed case saved 0.845 ms
at one stage. The 32 and 64 KiB settings exercise the boundary. Neither is a
recommended production limit.

For a retained file, source inspection gives one avoided temporary-file write plus
one avoided temporary-file read per stage. With 16 retained files at one stage this
removes 16 payload writes and 16 reads of 4 KiB each. Scratch still needs 16 writes.
With two stages, the avoided reads double, but the avoided writes stay at 16. These
are payload operations and logical bytes, not traced kernel calls or device I/O.
At 32 KiB exactly eight files fit. The budget test covers exact fit, overflow and
mutation of the original before two staging passes.

Peak resident memory on macOS, five fresh matched test processes per storage case,
one operation, 16 files and one stage: disk median 9.33 MiB (9.11-9.53), half fit
9.00 MiB (8.92-9.50), full fit 8.80 MiB (8.66-9.06). These are whole-process high
water marks including runtime and fixture setup. The small differences do not measure
the incremental peak cost of retaining snapshots in production. Both variants keep the input
buffers alive, including the disk control. The full-fit fixture holds references to 64 KiB of already allocated
payload. Ten simultaneous such requests would retain 640 KiB of logical snapshots,
plus metadata, slice capacity, in-flight reads, mask expansion, diff construction and
Go runtime overhead. A production cap must account for those costs or bound them separately.

### Engineering decisions

Priorities below weigh absolute time per affected operation against implementation and
ongoing maintenance. Figures cover different command paths and must not be summed.

| Rank | Candidate | Potential saving on this host | Complexity / maintenance | Decision |
|---:|---|---|---|---|
| 1 | Combine Git root queries | 4.885 ms measured per eligible diff | Low-medium / low | Pursue first. Preserve bare, nested and replaced-tree checks, path parsing and failure behavior. |
| 2 | Fetch both process fields per hop | 2.301 ms measured on the two-level walk. No saving on the PID shortcut. | Low-medium / low | Pursue with tests for spaces in process paths, missing parents and each supported OS. |
| 3 | Narrow masking scans in Go | 4.7-4.8 ms total per 64 KiB is the ceiling. The AWS scan alone used about 2.3 ms CPU on clean text. | Medium / medium-high | Test a necessary-condition fast path and byte-for-byte equivalence on all secret formats. The achievable gain is unknown and depends on input. |
| 4 | Keep small masked snapshots in memory | 0.538 ms for one file or 2.180 ms for sixteen, one stage. Up to 2.819 ms in the two-stage cases. | Medium-high / medium | Retain disk for now. Revisit if actual work frequently stages many small files. |
| 5 | Reduce startup work | 3.56 ms repeated startup reference, only part potentially recoverable | Unclear / unclear | No specific removable work identified. Recheck only if a profile points to it. |
| 6 | Change session storage or locks | About 0.055 ms per budget round trip and 0.019 ms per held-lock refusal | High / high for a new backend | Keep the current format and OS locks. |

Repeated installed version checks cost about 9-11 ms each, more than an individual
candidate above. Skipping them would break resumed-session binary/version checks.
The full time is an upper bound for an equivalent faster identity check, not an
achievable saving established here. Keep the probes. During the planned CLI audit,
look for an equally reliable, supported check. A permanent daemon solely to avoid
startup or probes would add lifecycle, coordination and recovery costs.

Keep reviewer IDs, model choices, binary/version pins, budgets, process ownership,
folder claims, pending retirement and undelivered answers on disk across invocations.
Keep cross-process locks beside the state they protect. Keep exchange history in
`exchanges.jsonl` and the last delivered memory scan in `memory.json`. Scratch files
must exist for the reviewer. Retain request construction, parsed answers and transient
calculations in invocation memory. Closing or killing a process releases OS locks.
A later sweep can reclaim unlocked stale capture/diff folders. Losing an in-memory
snapshot on exit cannot replace the durable record required for answer recovery.

**Storage recommendation:** keep the current file-based architecture. Before adopting
any future hybrid, demonstrate real many-file demand and an aggregate memory bound,
including slice capacity and file counts. Preserve file-size limits, path and duplicate
checks (including filesystem aliases), masking, exclusive writes, cleanup and identical
snapshot bytes on fallback and both comparison sides. This prototype exercises timing,
byte preservation and spilling. It is not a replacement for those production controls.

The strongest later Rust question is masking throughput after optimizing Go. Use the
same clean and sensitive bytes and correctness cases if a material Go CPU cost remains.
Git, version checks and process lookup are dominated by external calls or include OS
costs that a language change alone cannot remove. No production change is proposed here
without a matching correctness test and a repeat of the affected measurement.

### Reproduce the offline measurements

Use the same filesystem, an installed Git 2.45 or newer and a comparable host. Run
serially from the repository root. The query comparisons run the original form first in each
pair. Their results establish candidates on this fixture, with possible order and cache effects.
Use a private temporary directory for the test
binary and profiles. For the CLI run, point at a prebuilt production binary from the
revision being compared. Only `--version` is sent to installed reviewers. Every ask
is explicitly directed to the stand-in in the test's private PATH.

```sh
work=$(mktemp -d)
export GOCACHE="${TMPDIR:?}/go-build-focused"
go test -c -o "$work/local.test" ./internal/consult
testbin="$work/local.test"
PARLE_PROFILE_CLI="$(command -v parle)" "$testbin" -test.run '^TestLocalExecutable$' -test.v
"$testbin" -test.run '^TestLocal(MaskFixture|Snapshot)$' -test.v
"$testbin" -test.run '^TestLocal(OwnerChain|DiffAndLock|ManyAttachments)$' -test.count=7 -test.v
PARLE_PROFILE_GIT_TIMES=1 "$testbin" -test.run '^TestLocalDiffAndLock$' -test.count=5 -test.v
"$testbin" -test.run '^$' -test.bench '^BenchmarkLocal(Mask|Snapshot)$' -test.benchtime=12x -test.count=5
"$testbin" -test.run '^$' -test.bench '^BenchmarkLocalBudget$' -test.benchtime=100x -test.count=5 -test.benchmem
"$testbin" -test.run '^$' -test.bench '^BenchmarkLocalMask$/token=false' -test.benchtime=500x -test.cpuprofile="$work/cpu"
"$testbin" -test.run '^$' -test.bench '^BenchmarkLocalMask$/token=false' -test.benchtime=500x -test.memprofile="$work/alloc"
go tool pprof -list='consult.maskCredentials$' "$testbin" "$work/cpu"
go tool pprof -alloc_space -focus='consult.maskSecrets' -top "$testbin" "$work/alloc"
for repeat in 1 2 3 4 5; do
  for budget in 0 32768 65536; do
    /usr/bin/time -l "$testbin" -test.run '^$' -test.bench "^BenchmarkLocalSnapshot$/^files=16$/^budget=$budget$/^stages=1$" -test.benchtime=1x
  done
done
```

For the additional resources, repeat the two mask profile commands with `token=true`
and `-test.benchtime=400x`. Profile `-test.run '^TestLocal(ManyAttachments|DiffAndLock)$'`
with `-test.count=40` and no benchmark selector. Collect CPU and allocation profiles
separately, setting `-test.memprofilerate=1024` for the allocation run. Use `pprof -top
-cum -focus=Config.captureFiles` or `Config.buildReview` on those profiles. Divide cumulative
samples by 40. For the additional RSS series repeat `/usr/bin/time -l` five times for
each single test, an empty test selection and each single mask benchmark with one iteration.

Check PASS, fixture assertions and any SKIP or unavailable messages before using rows.
The unwrapped ancestor walk needs permission to run real `ps`. A restricted host can
run the remaining cases. RSS flags and units above apply to macOS. Profiling and RSS
runs are separate from latency samples. Keep private paths and raw profiles local.

### Combined Git root and process queries

Measured on December 14, 2026 against the query sequences in `v0.29.1` (`5036edf`).
Both variants ran in the same Go 1.27.5 test executable on an Apple M4 Pro, arm64,
macOS 27.2.1, APFS, Git 2.56.1 and the system `ps`. The historic fixed-order
measurements above can be reproduced with the test code from that tag.

Each Git pair queried the same ordinary working tree in the diff fixture, using the real Git
binary and the same runner. The separate calls requested work-tree status and top folder in
turn. The combined call requested both. Each result had to match the expected status and exact
path. The timer covered subprocess launch through output collection. A separate production-path
check counted ten Git commands for the complete 354-byte diff, down from eleven, including one
root query. The full diff and its safety checks are outside the paired timing.

The process comparison ran the previous query sequence and the production owner walk in the same
child. The old-sequence fixture also rejected an empty command name to expose incomplete samples;
all measured names were nonempty. Both walks had to find the same grandparent above a shell. The PID
shortcut was unset. The walk went from three calls to two. A separate trace checked every
argument and PID. The paired samples used the real `ps` without tracing. Both the real walk
and the error-case tests also passed on Linux arm64 with procps-ng 4.0.4. The trace wrapper used
`/bin/ps` on both hosts. Other BSD implementations, BusyBox and other tool locations were untested.

Run from the repository root with permission to run `ps`:

```sh
PARLE_PROFILE_DISCOVERY=1 go test ./internal/consult -run '^TestLocal(DiffAndLock|OwnerChain)$' -count=1 -v
```

Check that both tests pass without skips. Odd pairs ran the old sequence first, even pairs
the new sequence first. Times are milliseconds. Each saving is old minus new, and the
percentage is that difference divided by old. Values are rounded after calculation.

| Pair | Git old | Git new | Saved | Saved % | Walk old | Walk new | Saved | Saved % |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| 1 | 9.729 | 4.623 | 5.106 | 52.48% | 5.723 | 3.925 | 1.798 | 31.41% |
| 2 | 8.735 | 4.714 | 4.021 | 46.04% | 5.270 | 3.317 | 1.953 | 37.06% |
| 3 | 9.426 | 4.084 | 5.342 | 56.67% | 4.866 | 3.643 | 1.223 | 25.13% |
| 4 | 10.368 | 4.468 | 5.900 | 56.91% | 5.296 | 3.676 | 1.620 | 30.59% |
| 5 | 9.250 | 5.628 | 3.622 | 39.16% | 5.143 | 3.232 | 1.911 | 37.16% |
| 6 | 9.439 | 4.890 | 4.549 | 48.20% | 5.781 | 3.620 | 2.162 | 37.39% |
| 7 | 9.116 | 4.275 | 4.841 | 53.11% | 5.275 | 3.394 | 1.881 | 35.66% |
| 8 | 8.611 | 4.564 | 4.047 | 47.00% | 5.335 | 3.719 | 1.616 | 30.28% |

All sixteen pairs returned the expected results. The median paired Git saving was 4.695 ms
(50.34%), ranging from 3.622 to 5.900 ms (39.16-56.91%). The earlier fixed-order saving
was 4.885 ms. The median paired walk saving was about 1.840 ms (33.54%), ranging from
1.223 to 2.162 ms (25.13-37.39%). The earlier fixed-order saving was 2.301 ms.

Old-first and new-first median savings were about 4.974 and 4.298 ms for Git, and 1.840
and 1.787 ms for the walk. Each order had only four pairs. These figures describe one host,
one eligible diff path and a two-level walk. A direct matching parent still takes one call
and the positive PID shortcut takes none. Reviewer response time was outside the measurements.

### Optimized Go masking baseline

Measured December 14, 2026 on the same Apple M4 Pro, arm64, APFS, macOS 27.2.1, Go 1.27.5.
The reference is the masker in `v0.29.2` (`4b26864`), identical to the one in the earlier
profile (`7f6942e`, blob `6a668ce5`). The earlier medians were 4.703 ms clean and 4.835 ms
with one token. The new comparison measures both versions with identical warm-up and process
boundaries. The optimized Go implementation and the fixtures below are the baseline for Rust.

The first five inputs contain 65,536 bytes. Clean and single reuse the original text, with zero matches
and one GitHub token respectively. Source repeats configuration code with separators, ordinary
identifiers and two rejected token prefixes per complete line. It has zero matches. Mixed uses
the same bytes with four spaced replacements: one AWS assignment, GitHub token, AWS key and
Slack token. Late ends the source fixture with `// success`, forcing a full AWS search with no
match. Short is 640 bytes of space-separated candidate initials, also with no matches. An
early candidate slowed this short case by a median 26 microseconds. Checking for the second
identifier byte before calling the regex removed that regression. The benchmark includes
producing an independently owned output and count map.
A separate test checks the bytes and per-kind counts for every fixture.

Each row gives medians across six serial pairs. Time ranges are in parentheses. The saved time
and percentage are medians of individual paired differences and percentages. Throughput is
decimal MB/s. Twelve timed masks followed one untimed warm-up in each fresh process.

| Input | Old ms (range) | Go ms (range) | Saved ms | Saved % | Old / Go MB/s |
|---|---:|---:|---:|---:|---:|
| clean | 5.070 (4.802-6.987) | 0.074 (0.066-0.083) | 4.996 | 98.59% | 12.9 / 889.0 |
| single | 5.093 (5.035-5.259) | 0.078 (0.062-0.081) | 5.022 | 98.48% | 12.9 / 840.2 |
| source | 5.184 (4.855-5.523) | 0.657 (0.632-0.679) | 4.514 | 87.34% | 12.6 / 99.8 |
| mixed | 5.104 (4.918-5.270) | 0.689 (0.659-0.725) | 4.412 | 86.60% | 12.8 / 95.1 |
| late | 5.070 (4.966-5.157) | 2.768 (2.681-2.978) | 2.265 | 44.99% | 12.9 / 23.7 |
| short | 0.051 (0.050-0.054) | 0.001 (0.001-0.001) | 0.050 | 97.37% | 12.5 / 470.2 |

All 36 final pairs improved. For source, old-first and Go-first groups saved median 4.475 and
4.543 ms. For mixed, they saved 4.455 and 4.369 ms. Late saved 2.195 and 2.335 ms.
These are local masker timings on synthetic inputs. The frequency and position of ordinary
words containing "cc" affect the gain on real source. Use late as well as source and mixed
when comparing Rust. None of these numbers measures reviewer response time.

| Input | Old / Go bytes per mask | Old / Go allocs per mask | Old / Go peak MiB | Peak change |
|---|---:|---:|---:|---:|
| clean | 65,584 / 65,584 | 2 / 2 | 9.172 / 8.781 | -0.391 (-4.26%) |
| single | 65,984 / 65,984 | 5 / 5 | 8.953 / 8.891 | -0.063 (-0.70%) |
| source | 65,584 / 65,584 | 2 / 2 | 9.031 / 8.938 | -0.094 (-1.04%) |
| mixed | 216,448 / 216,448 | 11 / 11 | 9.188 / 9.250 | 0.063 (0.68%) |
| late | 65,584 / 65,584 | 2 / 2 | 8.906 / 9.000 | 0.094 (1.05%) |
| short | 688 / 688 | 2 / 2 | 8.813 / 8.875 | 0.063 (0.71%) |

Median allocation counts and bytes stayed equal in each workload (zero absolute and percentage
change). Peak RSS is the median of five fresh processes per version and fixture, with one
warm-up and one measured mask. Both sets of regular expressions initialize in every process.
The empty harness measured 6.766 MiB (6.750-6.969). The clean peak fell by 0.391 MiB on this
run. The other five workloads had overlapping peak ranges. These small whole-process changes
do not establish a reduction in retained production memory.

The AWS search stops when no later name can contain an adjacent case-folded pair of C's.
The token matcher checks candidate initial bytes and the original left boundary before running
the existing format expressions at that position. It also checks the next identifier byte
and preserves right boundaries on fixed-length keys. In separate 400-mask CPU profiles the
old clean fixture sampled 0.77 s in the AWS assignment search and 1.02 s in token masking.
Old mixed sampled 0.86 and 0.87 s respectively. On late, old sampled 0.85 s for AWS and
1.00 s for tokens; the new implementation sampled 0.76 and 0.15 s for the same 400 masks.
The AWS search still runs over the full late input. These are sampled costs, separate from wall time.

Output buffer growth accounted for about 97% of sampled allocated bytes on mixed input
in both versions. A separate experiment added `out.Grow(len(data))` at the start of
`maskSecrets` and compared against the scan-only change. Four pairs of 12 masks alternated
order on the earlier scan candidate. Mixed median wall time moved from 0.690 to 0.677 ms
(paired saving 0.013 ms), from 216,448 to 66,240 B/op and from 11 to 7 allocations. A 64 KiB synthetic
OpenAI token, which contracts to one placeholder, went from 448 to 65,920 B/op with 4 allocations
in both versions. Its median wall time moved from 1.478 to 1.687 ms (paired slowdown
0.024 ms). Reserving a full input copy for a single shrinking token scales with input size.
The mixed allocation benefit came with that cost and only a small timing gain. Keep the
existing buffer growth policy. Clean input needs its own output copy.

#### Reproduce the comparison

Run the checks and benchmarks from the repository root. Use a private temporary directory
for the test binary and profiles. Check the fuzz result for a pass; the seed corpus repeats,
while generated mutations vary.

```sh
work=$(mktemp -d)
bin="$work/mask.test"
export GOGC=100 GOMAXPROCS=12
go test -c -o "$bin" ./internal/consult
"$bin" -test.run '^(TestMask.*|TestComparisonMaskInputs|FuzzMaskEquivalence)$'
go test ./internal/consult -run '^$' -fuzz '^FuzzMaskEquivalence$' -fuzztime=30s -parallel=2
for w in clean single source mixed late short; do
  for pair in 1 2 3 4 5 6; do
    case "$pair" in 1|3|5) order='old go';; *) order='go old';; esac
    for v in $order; do
      "$bin" -test.run '^$' -test.bench "^BenchmarkMaskComparison$/^$v$/^$w$" -test.benchtime=12x
    done
  done
done
```

For RSS repeat five times on macOS. Run `/usr/bin/time -l "$bin" -test.run '^$'` for the
control. Prefix each benchmark command with `/usr/bin/time -l` and set `-test.benchtime=1x`.
Use the maximum resident set size in bytes. Alternate version order across repetitions.
For the buffer experiment use the `mixed` and `contract` workloads and select `go` in both
binaries. For separate CPU profiles use `-test.cpuprofile="$work/cpu"` with 400 masks for
old clean, mixed and late, 12,000 for Go clean, 1,600 for Go mixed and 400 for Go late. Collect allocation profiles
with 300 masks, `-test.memprofilerate=1024` and `-test.memprofile="$work/alloc"`.
Inspect cumulative CPU and allocation space with `go run cmd/pprof`, focusing stacks on
`maskref.MaskSecrets` or `consult.maskSecrets`. The frozen reference is test-only; compare
its source to `git show v0.29.2:internal/consult/redact.go` after reversing the package
and entry-point renames.
