# Source recovery quarantine

The v1.0.0 operator report identifies four failing sources: ABC Most Read,
JPL News, Deno Blog and GDELT. This change temporarily removes them from
default polling while preserving their registry identities for diagnostics.
It does not claim that the upstream endpoints are permanently unavailable.

- ABC Most Read: quarantine; existing ABC feeds remain.
- JPL News: quarantine; existing JPL CNEOS and other science feeds remain.
- Deno Blog: quarantine pending verification of https://deno.com/feed,
  including format, response size, freshness and permitted use.
- GDELT: quarantine by default; TRENDINARY_GDELT_ENABLED=1 permits a
  deliberate recovery trial, unless TRENDINARY_GDELT_DISABLED=1.

Re-enable only after a reviewed bounded endpoint check, offline regression
coverage, permission review and an observation of actual chart contribution.
Do not increase request budgets, bypass access restrictions or purchase access.
Historical evidence is not deleted. No new network requests or dependencies
are introduced by this change.

This is temporary quarantine, not proof of repair. The seven-day contribution
audit must separately report disabled sources, failures, and useful evidence.
