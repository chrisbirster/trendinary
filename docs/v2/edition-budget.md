# Offline scanner budget · 16.3

Run `bash scripts/edition-budget.sh` at the repo root on a Linux cgroup v2
runner with Docker, Go 1.27.5 and the pinned Go modules already cached. Image
setup may pull the official Ubuntu 24.04 image. The build runs outside the
measurement with module downloads off. The measured test process runs as
a nonroot user with the binary mounted read-only, no network, one CPU,
256 MiB of RAM, no swap, GOMAXPROCS 1 and GOMEMLIMIT 192 MiB. The test
checks the actual cgroup and Go limits. A missing run, missing metrics,
container failure or OOM exit fails the script. An ordinary package test
without explicit opt-in skips this exercise.

## Fixture

Thirty serial calls to the existing Go scanner share a single in-memory
SQLite history and chart. Each scan supplies 30 invented RSS items with
stable IDs, expects 25 shortlisted clusters and a published 20-row chart.
Each injected case is followed by at least one ordinary recovery scan.

| Scan | Injection | Required result |
| --- | --- | --- |
| 6 | A second source waits for its 30 ms timeout | Record a warning and continue with the complete primary fixture |
| 12 | Hold the only database connection until the pool reports a waiter | The prior chart is readable and unchanged while stalled. Release the connection and publish |
| 18 | Insert 3,000 repeated, ineligible stream records into a 1,501-slot window | The scanner reads at most its existing 1,500-entry cap |
| 24 | Hold an optional search, then return a synthetic error | Read the unchanged previous chart before release. Surface the warning and publish |

Use the runner log at the exact tested revision as the result. Per-scan
lines give wall time, resident memory, retained heap after forced GC, worker
and warning counts. The stage p95s use existing completed Go scanner events,
counted per occurrence. The final line reports nearest-rank p95 scan time,
a modeled start interval adding the configured two-minute post-completion
wait, process RSS high-water mark, the largest heap sample taken just after
a scan, and the number of completed direct scanner-to-history operations.
The latter counts calibration, identity, rolling evidence, signal writes,
membership, snapshot and chart calls. It excludes nested operations and
does not measure SQL statement or remote request counts.

## Bounds and gaps

Allow 15 seconds per synthetic scan, four minutes per test binary, two
seconds to observe an injected block and one second to serialize the prior
chart. Require zero occupied discovery slots and return to the initial
goroutine count or lower within one second. Fail if retained heap grows
more than 32 MiB above the peak of the first five post-GC samples. These
are fixture regression thresholds. Passing a finite run cannot exclude
slower leaks. Reproduce any failure at the same commit, inspect the failing
stage and resource counters, then rerun all 30 after a fix.

The loop verifies serial invocation in this harness. It does not exercise
the live scheduler, a full origin process, actual wall-clock freshness,
network adapters, an unbounded stream decoder or production database
contention. The fixed scan clock advances in two-minute steps without
sleeping. Peak heap between samples, SQL totals, a live v1 resource
comparison, representative throughput, and live headroom remain open.
No scanner tuning, collection, archive replay, deployment or migration.

## Paired reference mode

Run `bash scripts/edition-budget.sh --compare` with the independent
`release-reference` checkout from [the route comparison](edition-routes.md).
CI requires this mode. The pinned v1 source receives the same opt-in test
through a compiler overlay. Each binary gets its own empty in-memory database
and a separate constrained container. The 30 fictional invocations per build
are independent repetitions, with no production scanner hook.

Match each scheduled cutoff, injection, direct history operation count,
warning count and SHA-256 of all 20 ordered ten-field projections. The
ordered fields are slug, name, category, rank, score, change, status,
confidence tier, reason and started. The test checks rank continuity.
Random store IDs, private history and other fields are outside this
projection. Missing rows, divergent traces and skipped runs fail the check.
Per-run timings and memory are observations, not equality criteria. Both
builds exercise the inherited scanner. A match detects fixture drift and
does not prove the performance of a future integrated service.
