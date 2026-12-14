# parle Plan

## Ideas To Explore

Highest IE number used: 29

### Deferred

### Open

- IE29: Make reviews fast and reliable. Optimize reviewer performance and parle's own performance
  independently. Judge local costs in absolute units even if reviews get much faster. Use evidence to
  settle the architecture, document the reasons in `arch.md` and guard against regressions.
  - Evidence so far. New exchange records can show setup for the first reviewer call, session reuse,
    CLI version and reviewer-specific timings. The live Claude and Codex checks passed. Codex first
    output and command count differ from Claude request time and turns. Token counts cannot prove reads.
    `benchmarks/local-exchange.md` measures first and resumed asks and cleanup with scripts. It omits
    executable startup and parent discovery. Script version checks cannot predict installed CLI costs.
    Existing real and simulated intervals differ. Keep both as context, separate from new measurements.
    An early sample on 2026-12-14 had median high-effort times of 81 s for Codex and 115 s for Claude
    Opus. One low-effort Claude run took 7 s. Codex averaged about 718,000 input tokens. Tasks differed.
  - Reviewer models and effort. On the frozen case compare low with medium for `claude-fable-5-2`
    and `gpt-6.3-astra` only. Use medium as each model's reference. Run three serial repetitions per
    setting. Compare verified defects, omissions, false positives and severity at measured times and
    costs. Include merging and checking three low answers against one checked medium answer. No model
    substitution without the Director's approval. Confirm on different tasks before changing
    defaults. The Director reopened default high effort and the choice to leave models unpinned on
    2026-12-14. Neither decision has changed.
  - Permanent local baseline. Establish it before changing delivery or process behavior. Time an actual
    command from launch through exit, including executable startup, and match the same internal boundaries
    across real and simulated calls. Separate CPU work, filesystem activity, waits and overlapping child
    processes. Record cold and warm conditions, machine, OS, tools, revision, workload, sample counts,
    raw observations and uncertainty. Report medians and 95th percentiles with enough independent runs.
    Track CPU and wall time, peak and steady memory, allocations, bytes and filesystem operations.
    Cover first and resumed asks, compare, fallback, end, sweep, interruptions, concurrent callers and
    contended and uncontended locks. Include real parent discovery and process start checks, installed
    reviewer lookup, version probes, archive, state reads and writes, capture, masking, staging, diff
    generation, agent memory scans, parsing, publication, recovery and cleanup. Include small, large and
    many files and realistic diffs. Record input form, file count and byte sizes without logging contents.
    Use controlled reviewers for repeatability. Separate live checks from routine offline tests.
  - Request delivery. Compare staged files with embedded small files and diffs on matched tasks. Measure
    quality, time, tokens and actual reads where observable. Keep commands, reads and turns distinct.
    Check context limits, quoting, masking, path handling and untrusted content. Preserve isolation,
    read-only access, session resumption and the same evidence on retries and comparisons.
  - Reviewer processes. After the model study, audit both installed reviewer binaries, `claude` and
    `codex`. For each version inspect every supported command, subcommand, flag, environment variable
    and configuration option that could affect performance. Follow nested help, check configuration
    schemas and provider documentation, and reconcile differences with observed behavior. Record
    coverage, sources, version and platform limits, and anything that could not be verified.
    Cover cold and warm startup, authentication, configuration loading, system prompts, context
    management, caching, tools, reasoning, service tiers, streaming, session persistence, process
    reuse and telemetry. For each relevant option document its default, overrides and interactions,
    potential performance effect, tradeoffs and whether to benchmark it, with reasons. Distinguish
    predictions from measurements. Keep credentials and private configuration values out of reports.
    Test cold and warm startup separately from delivery. Preserve security, isolation, correctness
    and review quality. For Claude consider `--bare`, `--no-session-persistence`, `--system-prompt`,
    `--exclude-dynamic-system-prompt-sections`, `--fallback-model` and a warm `--input-format stream-json`
    process. For Codex consider `--ephemeral` and `exec --remote` with an app server. Check fast modes and
    service tiers for both. Reject weaker guarantees. Test cross-session leaks, cancellation and restart.
  - Go optimization. Profile the unchanged baseline first. Measure masking, allocations, repeated copies,
    parent lookup, subprocess launches, version checks, filesystem work, startup and cleanup. Separate
    time in external programs from the overhead of calling them. Keep binary pinning and failure behavior.
  - Storage and memory. Report a recommendation before a separate decision to change the architecture.
    Trace ownership, lifetime, sharing, recovery after interruption and restart, and concurrent access.
    Start with durable session IDs, models and binary pins, budgets, counts, deadlines, owner and folder
    claims, `exchanges.jsonl`, `memory.json`, pending answers and recovery records. Keep file locks for
    coordination while processes run. Test crash recovery after the OS releases a lock.
    Keep reviewer-readable scratch files for their required lifetime. Consider memory for request building,
    parsing, transient buffers, responses and calculations used by one invocation.
    Compare today's private capture and scratch copies with a bounded store for small masked attachments
    and generated diffs. Budget all live bytes per request, including expansion, temporary copies and
    concurrent demand. Spill larger payloads to private disk. Reuse identical masked snapshots across
    fallback and both comparison sides. Preserve limits, path checks, duplicate and case collisions,
    isolation, cleanup and recovery. Test many files, large diffs, memory pressure and interrupted writes.
    Evaluate other formats only against measured costs. A database or persistent parle process must
    justify synchronization, recovery, lifecycle, security and deployment costs. Decide separately from
    persistent reviewer processes.
  - Rust evaluation. Prototype expensive operations identified by profiling. Compare with optimized Go
    on identical hardware, inputs and correctness tests. Measure absolute latency, cold startup, CPU,
    peak and steady memory, allocations, masking throughput, filesystem and subprocess overhead and
    concurrency. Separate OS and external costs. Compare binary size, distribution, portability,
    dependencies, maintenance, complexity, reliability, security, migration and regression risk.
    Account for replacing the current `go install` release path, existing state and rollback. Require
    representative end-to-end evidence before a separate port decision. Keep Go as the control.
  - Permanent targets. Keep versioned workloads and results from the baseline onward. Set latency,
    masking and diff throughput, memory and allocation targets after measuring what is practical.
    Calibrate noise and machine differences. Separate cheap, stable build checks from dedicated timing
    runs. Document how to confirm regressions and when to update a baseline without losing history.
  - For every proposal record the measured problem and absolute cost, expected gain, measured change
    against the same baseline, correctness, security, reliability and maintenance effects, and whether
    the added complexity pays for itself. Prefer a simpler design when it performs as well.

