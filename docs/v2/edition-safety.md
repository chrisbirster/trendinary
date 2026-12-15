# Offline correction and cache drill · 18.3 and 16.4

Run `node --test scripts/edition-safety.test.mjs` in a full checkout on Node 24.
The [drill](../../scripts/edition-safety.mjs) has a fixed fictional edition, two
synthetic tenants and a simulated clock. All state is discarded on exit.
The test never sends an alert, contacts a host or writes a configuration.
Node may print a warning for its built-in TypeScript stripping API.

## Review and removal

Reporting a single allowlisted category immediately hides the item on the chart,
detail, both cached briefs and both alert queues. A review ticket names the
assigned role and target time. The simulated duty editor has four hours.
The safety editor has fifteen minutes for uncertain identities, sensitive
rumors or minors. An appeals editor handles appeals within four hours.
These are rehearsal defaults. Ownership, staffing and escalation still need
approval. The fixture checks the assignment and deadline, without a scheduler.

| Cases | Trigger | Expected final state |
| --- | --- | --- |
| 1–4 | Timing, attribution, merged topics, disputed claim | A new evidence version on all four surfaces |
| 5–10 | Uncertain identity, sensitive rumor, minor, permission withdrawal, withdrawn source, duplicate | No story, brief, shared copy or pending alert |
| 11 | Removal after dispute, appeal upheld in favor of removal | Remains suppressed |
| 12 | Identity concern, removal reversed on appeal | Reviewed replacement only |

The fixture accepts no reporter details or free text. The private queue holds
one ticket. The bounded audit retains only category and action. Reports clear
both cache keys and invalidate in-flight fills. Delivery checks the exact
pending receipt for the tenant again. Correction never refreshes the observation
cutoff or publication time. An expired alert cannot reappear after restoration.
A copy already downloaded outside the model cannot be recalled by this drill.

## Route review

The reference is [81dca80](https://github.com/chrisbirster/trendinary/tree/81dca8006954d37d3ec0fc19413f0740d768b49c).
The suite compares [Go public routes](../../internal/httpapi/server.go) to
[OpenAPI](../openapi.yaml), reads [admin](../../internal/httpapi/admin.go),
[integration](../../internal/httpapi/integration.go) and the
[UI router](../../src/router.tsx), and runs the pinned
[Worker](../../infra/edge.ts) with a stubbed upstream. That Worker marks
assets immutable and passes origin API cache directives through. The
fictional policy below is separate. No new edge behavior has been deployed.

| Surface | Scope | Fictional shared-cache decision |
| --- | --- | --- |
| Trend list and detail | 2 public API path templates | Only exact anonymous GET requests for the list and one fixed fictional slug |
| Other API | 14 public templates including discovery, health, signals, methodology and Ask | Bypass |
| Following | 15 personalized API templates | Bypass, including public key |
| Admin and integration | 26 registered admin methods plus GET integration notes | Bypass |
| Frontend | 16 UI entries including ten admin entries and fallback | Bypass HTML |

Only a fixed JSON projection can be cached. Any request headers, query
parameters, extra fields, non-GET method or unknown path bypass it. A response
must have status 200, the exact public expiry and JSON type. Extra headers,
including Set-Cookie or Vary, forbid insertion. The two fixture keys expire
15 seconds after publication. A timeout can surface an explicitly stale
copy for a further 30 seconds. Filling the cache never restarts this clock.
Real source freshness, per-user authorization and distributed invalidation
are outside the model.

## Rollback decision

The simulated Worker and Go artifact pair must pass a reference read before
promotion. The previous reader must support the expanded schema and the next
reader must support the previous one. Restore verifies the original generation,
cutoff, publication time, revision and story bytes. A correction or a removal
blocks reinstatement of the old snapshot. The fake clock accepts exactly
900,000 ms and flags 900,001 ms as late.

Before release, test the actual previous and candidate binaries, data and cache
compatibility, permissions, tenant separation, distributed purge and cold restore
in an approved isolated environment. Time that rollback independently. Neither
the measured 15-minute objective nor production route behavior is established
by these tests.
