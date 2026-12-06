# Mastodon expansion proposal — approval required

Reviewed 2026-12-05 (US Eastern). No configuration change authorized here.

Candidate origins: https://mastodon.social (existing pilot) and
https://mastodon.online (proposed second instance, not enabled).
Both are operated by Mastodon GmbH; expect substantial federation overlap,
not independent platform breadth. Prefer this single additional candidate
over a long list of unrelated volunteer servers.

Evidence:
- https://blog.joinmastodon.org/2026/07/announcing-new-terms-of-service-for-our-servers/
  confirms revised terms for both instances.
- https://mastodon.online/terms-of-service is the registered-user agreement;
  it does not establish permission for Trendinary's durable collection/reuse.
- https://mastodon.social/robots.txt was readable on review: wildcard rules
  disallow media_proxy, interact and instance/domain_blocks, not trend paths;
  separate crawler groups prohibit collection for LLM training.
- https://mastodon.online/robots.txt could not be retrieved in this review.
  No trend endpoint probe was performed there. Admission is blocked until
  the actual Trendinary user-agent policy and applicable terms are verified.
  Obtain operator clarification on retention, redistribution and deletion.

## Proposed bounds

| Setting | Limit |
| --- | --- |
| Instances | 2 total |
| Collector | One designated existing Fly machine |
| Endpoints | tags, statuses, links |
| Results | 10 per endpoint |
| Cadence | At least 30 minutes per endpoint |
| Trend API calls | 3 per instance per 30 min |
| robots calls | 3 per instance per 30 min |
| Response cap | 2 MiB per API response |
| robots cap | 64 KiB |
| Timeout | 5 seconds per request; 11 seconds discovery |
| Auth/media | None |
| Cached observations | 60 total |

At steady state one collector may make 12 HTTP calls per 30 minutes across
two instances (6 trend calls + 6 robots checks), or 576 per day. Increment
over one instance: 288 calls/day. These are nominal process-local bounds,
not a restart-safe distributed quota. If the approval requires three total
HTTP calls including robots per instance, this design does not meet it.
No extra machine, worker, database, API key or spend.

Existing four discovery slots bound simultaneous response payloads to at
most 8 MiB for Mastodon alone; JSON/string copies and decoded objects add
heap overhead. This is not a peak RSS estimate. Six endpoints cache at
most 60 compact observations; incremental cache is 30. Preserve 256 MB
VM and GOMEMLIMIT 192MiB. Before expansion review seven days of existing
Fly before/after scan memory, OOM/restart and latency logs. No Fly memory
measurement was available for this proposal. Require stable RSS headroom
and rollback on OOM, repeated timeouts, 429, policy denial or no useful
incremental culture coverage. Honor Retry-After; the current guard only
guarantees a process-local minimum interval, so longer retry directives
need explicit handling before expansion.

Keep canonical status deduplication and one Mastodon platform bucket.
Do not use aggregate account counts as independent publishers. Review
cross-instance tag duplication, deletion/retention and privacy before
approval. No media, linked-page fetch, auth, or archive replay.

Decision: Chris must approve the second instance and request accounting
after the outstanding policy and memory gates pass. Keep production
TRENDINARY_MASTODON_INSTANCES unchanged. Emergency disable remains
TRENDINARY_MASTODON_DISABLED=1.

## Approved implementation — 2026-12-06

Chris approved mastodon.online. Operator live checks: robots permits trends for Trendinary's non-training agent; registered-user terms reviewed for unauthenticated public trends; tags endpoint returned JSON. No account, media or timeline collection. Operator reports last-hour Fly dashboard total 209.8 MB, average used 77 MB, peak 95 MB, zero swap. These are supplied baseline observations, not post-expansion measurements. The historical proposal above is superseded for admission. Production manifest selects both origins; an existing Fly secret of the same name may override the manifest, so verify effective configuration during deployment. Keep one existing collector and verify six endpoints, deduplication, memory and rate-limit responses. Roll back to mastodon.social or disable on policy denial, repeated 429 or memory pressure. Per-process limits reset on restart; do not scale out collectors. Registered-user terms alone are not a blanket license to redistribute user posts; retain existing limited discovery purpose and review deletion/retention. Longer Retry-After handling remains follow-up; stop collection on repeated throttling.
