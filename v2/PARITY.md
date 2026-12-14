# V1 continuity and v2 comparison

V1 stays the sole public service. Phase 0 has no live connection. The source reference is main `8bb6f84086fee157b1a067deb5f767a5886d653b`. The branch base is dev `159b4bc0af0e1abb5b87d9d7de21843bc6b9b4bb`. Verify the deployed revision again before a future comparison.

## What is covered

The Node suite checks the inherited router and OpenAPI hashes against main, covering 16 UI entries including fallback and 31 documented API paths. A hash change requires review of the diff before repinning. It cannot establish that a handler works. The HTML is a design exercise with no compatible endpoints. All runtime parity rows remain open.

| V1 surface | Phase 0 analogue | Required verification before replacing v1 |
|---|---|---|
| / and GET trends | Six-row Billboard | Exact ordered IDs, ties, ranks, score representation, timestamps, eligibility, edition age and count including short or empty charts. Preserve the ordinary 20-entry case. |
| /trend/:slug and detail, history, propagation, explanation | Selected story | Direct navigation, back, canonical slug, unknown slug, provenance, missing fields and same-day history boundaries. Do not fill missing intervals. |
| /peep and GET peep | Curated Rising | Replay legacy published-only selection exactly as a control. Score proposed changes separately. Permit overlap. |
| /fomo and GET fomo | Three handpicked briefing items | Compare real order, exclusions, empty cases and seven-item bound independently. |
| /following and following endpoints | Temporary Radar | Isolated synthetic tests for identity separation, restore, delete, preferences, alerts, feedback, briefing, quality, read state and subscription lifecycle. No real sends. |
| Ask POST, signal feeds, source domain and methodology | Source notes only | Contract fixtures for citations, errors, unavailable sources and attribution. Stub model calls. |
| Health, readiness, streams | Simulated states | Check degraded and stale responses and cache semantics in local service tests. |
| Ten admin routes and fallback | None | Preserve access controls, private responses, deep links, redirects, unknown paths and operator workflows using isolated identities. Inventory additional server routes and clients before cutover. |

## Sequence

1. **Now** run the offline tests and try the prototype. Keep fixture values deterministic. A six-item invented list is never compared to today's chart.
2. **Next offline gate** build a v1-shaped synthetic response including full, short, empty, unknown, stale and incomplete cases. Exercise both renderers against the exact same bytes and clock. Compare visible facts, link targets, accessibility, schema, status and errors. Include a deliberately swapped rank that must fail. Check scanner parity separately by replaying the same scored input if authorized and available. Rendering parity alone cannot establish scoring parity.
3. **Later, with separate approval** use a bounded read-only public snapshot while v1 serves users. Agree on paths, request cap, redaction, deletion, stop conditions and allowed access first. Reuse a single response locally. Do not duplicate scans, proxy private traffic, replay writes, contact sources or add production instrumentation. Stop on degraded service or resource pressure. If generation, cutoff or completeness cannot be established, label cross-endpoint comparisons incomparable. Wall-clock proximity alone is insufficient.
4. **Review** record revisions, scenario, generation, compared fields, mismatches, intentional changes, unknowns and skipped checks. Require zero unexplained contract or NOW differences. Measure latency, memory and failures against an agreed budget including the existing 256 MiB machine constraint before any separately approved rollout. Keep v1 available and rehearse return to v1 without schema changes. No traffic switch is part of this work.

## Early discovery is a different test

Use blinded review of matched, complete generations. Compare useful leads, false alarms, time gained and reviewer uncertainty. Keep unknown usefulness separate. Published history cannot recover rejected candidates. A scored-shortlist comparison says nothing about topics outside that shortlist. Without confirmed observability the recall denominator is unknown. Do not infer improvement from the mock, new ranks or historical absences. Keep capture off.
