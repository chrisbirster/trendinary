# Offline PEEP evidence capture

No pilot has started. Only the synthetic test imports this module. Run
`node --test scripts/peep-capture.test.mjs` with Node 22.12+.
The fixture models a successful scan with a failed snapshot, a replacement at
rank 20 and two unused scored entries. Its scores, windows, topics, key and
labels are fictional. A passing test says nothing about real usefulness.

## Contract and limits

A caller must independently pin the scan ID, cutoff, capture time and ordered
scored roster from one completed invocation. The fixture supplies both sides.
The roster must already reflect score and slug tie order. No scoring, history
lookup, scanner call, clock read or storage occurs here. A caller mislabeling
both sides cannot be detected. No runtime adapter exists.

Accept only complete successful scans within 120 seconds of cutoff, up to 25
already-scored entries and 20 published entries. A successful scan may lose
individual candidates to snapshot failure before capacity. They stay private
and are excluded from both arms. Only unattempted entries after capacity are
reserves. Never treat identity or scoring failures as scored. Reject mismatched
publication, missing fields or windows, future events and oversize data.
Limits are 12 KiB each for the input batch and projected packet and 16 KiB for
the combined result, measured as UTF-8 JSON. These are fixture limits, not
measured runtime headroom.

Precomputed evidence assumes noise removal and earliest original per root.
Use distinct actors in adjacent ten-minute windows (left open, right closed),
recent platform count and newest recent observation, in seconds. Require
complete aggregates tied to the cutoff. Zero prior actors leaves momentum
unknown. For rising or emerging topics require at least three recent actors,
at least double the positive prior count, two platforms and age under 180
seconds. Compare up to 12 per arm by existing PEEP score with pinned tie order.
Overlap is allowed. No extrapolation to unscored clusters, source coverage,
recall, lead time, missed trends or resource capacity. Published history cannot
reconstruct these simultaneous inputs.

## Proposed pilot, separate approval required

- Preselect morning, afternoon and evening slots over 2–3 days, at most ten
  ordinary successful scans total. No triggered scans, extra polling, backfill,
  combining generations or replacing an unfavorable sample. Log omissions only
  as aggregate counts. Stop on incomplete evidence, privacy concerns or budget
  pressure. The ten-scan cap is per in-memory session. An approved operator
  would need to enforce the overall cap across restarts.
- First verify availability of trustworthy window counts, identity independence,
  cutoff, generation, outcome and ordering in memory. Missing inputs block the
  pilot. No new collection, persistence or wiring is authorized.
- Only release the blind list to reviewers, never the combined object. Mix safe
  entries across scans by opaque ID. Use a fresh private random 32-byte key for
  the pilot. Never reuse the test key. Only vetted neutral vocabulary is shown.
  Omit unsafe summaries, count omissions privately and allow useful, unhelpful
  or unknown. Keep labels locked before joining to private outcomes. Do not
  reward disagreement. Report overlap, missing evidence and unknowns separately.
- Proposed handling requires encrypted, access-limited private storage separate
  from reviewer copies and the key. No raw posts, logs, public artifacts,
  analytics, backups or credentials. Delete packets, join keys, exports and
  labels within seven days of the last scan or immediately on cancellation.
  Verify deletion and keep only approved nonidentifying totals.
- Resolve operator, reviewers, schedule, vocabulary, rubric, storage location,
  deletion owner, resource thresholds and stop procedure before separate
  approval. This prototype implements no live controls or retention service.
