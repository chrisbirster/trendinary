# NOW / PEEP selection diagnostic

Offline tests only. Run from the repository root with Node 22.12+.

~~~sh
node --test scripts/selection-diagnostic.test.mjs
RUN_SCANNER_FIXTURE=1 node --test scripts/selection-diagnostic.test.mjs
~~~

The first command checks synthetic stage sequences. Its skipped integration case is **not a pass**. The second requires the repository Go toolchain and cached modules. It runs only TestSelectionDiagnosticParity with module downloads disabled. Use an offline checkout without production configuration. No data import, production logs or service connection is needed.

The Go fixture uses the existing Top 20 test source, isolated in-memory stores, fixed entity IDs and a fixed scanner clock. It compares the entire serialized result and chart with logging discarded versus captured. The Node test reads a filtered stream from the observed run in memory. Single-signal clusters bypass the cultural shortlist bonus that uses wall time. This test cannot establish real-world freshness.

## Counting contract

Count clusters after noise filtering and clustering, then the chart gate and existing strongest-cluster shortlist. Eligibility and shortlist losses are aggregate differences. Existing events cannot distinguish which specific gate predicate or platform cap caused a loss. Never assign a score to either group.

Count successful scoring completions, successful snapshots and completed memory publication separately. Identity, score and snapshot failures remove candidates. Calibration, evidence, membership and decoration warnings can coexist with publication. Only classify unattempted scored entries as capacity exclusions after the chart fills and publication completes. Reject partial, cancelled or combined traces. A zero shortlist means zero newly published entries, irrespective of prior memory contents.

The overflow fixture expects 30 clusters, 25 shortlisted and scored, then 20 finalized and published. These are test expectations, not observations. No change to limits, scoring, candidate persistence, requests or PEEP selection.

## Gates for further work

- Keep NOW as the verified current chart. Judge PEEP by independently reviewed early usefulness. Chart difference is not a success metric. Independent selection remains a fixture-only hypothesis.
- Compare the same generation, candidate universe, cutoff and evidence windows. Require freshness checks, including stale input, late arrivals and partial source outages. Do not join charts from different scans.
- Preserve isolation from NOW state, ranking, caches and failure paths. Require measured CPU, memory, scan latency and storage headroom before expanding any budget. No presumed allowance for eight more candidates.
- Published history cannot recover rejected candidates or same-generation pools. The reported 30 misses, five unknown outcomes and unknown observability denominator cannot establish recall. Leave the journal and holdout frozen.
- Stop before collecting new data, changing live behavior, running migrations or introducing persistent decisions. Those steps require a separate decision.
