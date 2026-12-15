# parle Plan

## Ideas To Explore

Highest IE number used: 30

### Deferred

### Open

- IE29: Improve reviewer response time and useful findings, and measure parle's local costs
  independently. Start each experiment with the engineering decision it could change. Use existing
  evidence, actual working reviews and offline profiles first. Stop when they settle the decision.
  - Reviewer settings. The
    [serial assessment](benchmarks/govna-release-safety/runs/2026-12-14/serial/assessment.md)
    makes Astra 6.3 low the leading candidate for routine reviews. It retained three recurring known
    defects and saved a median 27.202 seconds per checked pair. Medium found one more Low once.
    Fable medium repeated one known defect, below the quality floor. Three pairs on one case,
    variable host load and unconfirmed Claude effort limit generalization. Keep production defaults.
    Cancel serial merges. Defer parallel trials and further model benchmarks.
    Earlier working reviews on 2026-12-14 had high-effort medians of 81 s for Codex and 115 s for
    Claude Opus. One low-effort Claude review took 7 s. Codex averaged about 718,000 input tokens.
    The tasks differed.
  - The local baseline, Go profiles and storage investigation are complete. Reuse the offline
    workloads and measurement boundaries in `benchmarks/local-exchange.md`. Keep file-based
    session state, locks and masked snapshots. Revisit bounded memory only if frequent many-file
    reviews justify the measured savings and the added memory across callers.
  - First, combine the Git root queries and fetch both process fields with one ps call per ancestor.
    On the measured host these saved 4.89 ms per eligible diff and 2.30 ms per two-level walk.
    Check each gain separately. Preserve Git path and error handling, process ownership and the
    existing PID shortcut on supported systems.
  - Then optimize Go masking scans. Masking took 4.7-4.8 ms per 64 KiB on the measured fixtures.
    Use the profiles to target redundant scans. Require byte-for-byte identical output for clean
    and sensitive inputs, and measure absolute time and allocations against the existing code.
  - Next, combine the reviewer CLI audit and delivery work. Inventory both installed versions of
    Claude and Codex through nested help, configuration schemas and documentation. Inspect every
    supported command, subcommand, flag, environment variable and configuration option affecting
    performance. Record defaults, interactions, likely effects, tradeoffs, coverage gaps and which
    options warrant a test. Cover startup, authentication, configuration loading, system prompts,
    context, caching, tools, reasoning, service tiers, streaming, persistence, reuse and telemetry.
    Investigate faster reviewer identity checks. Installed version probes took 9-11 ms each.
    Require equivalent binary and version checks when resuming a session.
    Use actual working reviews to identify waste. Pick a targeted comparison only if it could
    change delivery or launch behavior, such as embedding a small diff or using a warm reviewer.
    Count reads where observable. Keep Claude turns and Codex commands distinct. Check useful
    findings, time and tokens. Preserve isolation, masking, read-only access, session resumption
    and recovery. Decide reviewer reuse separately from a persistent parle process.
  - Evaluate Rust against optimized Go using the same profiles. Prototype a measured bottleneck
    only if language or runtime costs leave a plausible end-to-end gain. Compare identical inputs,
    hardware, correctness, startup, CPU, memory, concurrency and deployment. Weigh security,
    portability, dependencies, maintenance, state compatibility, migration and rollback before
    deciding on a rewrite. Record the rationale in `arch.md`, including a decision to keep Go.
  - Protect each demonstrated gain as it ships. Retain a small versioned workload and baseline.
    Use cheap deterministic checks routinely. Keep noisy timing and memory comparisons in dedicated
    runs. Set latency, throughput and resource targets from repeated evidence and machine variation.
    Record expected and actual absolute gains and effects on reliability, security and complexity.
