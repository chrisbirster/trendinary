# Free edge rate limiting

Reviewed 2026-12-05. Cloudflare documents one zone rate limiting rule on
Free, IP counting, 10-second counting and mitigation periods, and path
matching. Sources:
https://developers.cloudflare.com/waf/rate-limiting-rules/
https://developers.cloudflare.com/waf/rate-limiting-rules/parameters/

Use the zone dashboard Security > Security rules > Rate limiting rules.
Check that the zone is on Free and the single free rule is unused; do not
replace another rule or upgrade. Proposed settings are recorded in
edge-rate-limit-free.json. Match all /api/v1/ paths, 100 requests per
10 seconds per IP, block for 10 seconds. Use default HTTP 429. This is a
conservative starting point, not a measured threshold. Shared IPs and
location-local counters mean false positives and overshoot are possible.

No SST change: current docs describe RateLimit bindings but exact pinned
SST 4.17.1 support and provider 6.15.0 deployment were not verified.
Do not introduce a per-isolate map or paid service. The dashboard rule
does not require a Worker redeployment. No account access was available
to verify the slot, deploy or test the rule. Owner approval and a
controlled verification are required. Check normal chart, Following,
readiness and smoke; use an isolated test or approved low-threshold
controlled trial for 429, not a production load test. Disable the rule
if false positives occur. Direct trendinary.fly.dev bypass remains open,
and zone protection does not cover a separate workers.dev hostname.
Keep #48 open; this is a partial mitigation, not complete origin security.
