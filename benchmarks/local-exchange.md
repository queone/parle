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
