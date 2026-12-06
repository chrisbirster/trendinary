# Seven-day source and quality audit

Use the existing public read-only endpoints, once daily, from an operator
machine or existing approved automation. No new scheduled GitHub Actions,
database tables, services or paid resources are required.

```sh
node scripts/quality-snapshot.mjs capture "$HOME/trendinary-audit"
node scripts/quality-snapshot.mjs report "$HOME/trendinary-audit"
node --test scripts/audit-sources.test.mjs scripts/quality-snapshot.test.mjs
```

Capture records one immutable sample per UTC day; report reads the latest seven
UTC dates (or an explicit ending date). Missing days are shown explicitly.
Each capture performs three sequential bounded requests using the existing audit.
Keep snapshots outside the repository; delete old files after the evaluation
period if no longer needed. A failed capture is a missing observation, not zero
activity. Do not fabricate historical samples.

Publisher domains, discovery channels and platforms are counted independently,
once per chart slot per day. Repeated daily appearances measure visibility,
not unique trends or causal discovery. Feed-level attribution is not available
from the public chart: do not assign publisher appearances to every RSS feed
from that publisher. The existing private source analytics can supplement this
with durable first-hit and solo-trend measurements where authorized.

Source state is sampled per process. Do not sum counters or infer global rates.
Check Mastodon source states and existing Fly machine memory logs (startup,
before/after scan, watchdog, OOM/restarts) separately. The public API does not
expose RSS memory, so memory must be marked unavailable if logs are inaccessible.
No new telemetry is added to production. Culture counts use current labels,
not a human-rated quality score. Human relevance/recall comes from the later
30-day journal.
