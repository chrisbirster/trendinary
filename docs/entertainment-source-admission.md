# First entertainment feed candidates

ABC News publishes a headline RSS directory for aggregators:
https://abcnews.go.com/Site/page/rss-feeds-3520115.

The first candidates are ABC Entertainment and Good Morning America, which
can provide entertainment and lifestyle context. They are not independent
publishers and must not be counted as separate platform corroboration.

Both remain disabled pending a live bounded endpoint probe (including
confirmation of the exact GMA URL), robots and terms review for the intended
use, valid fresh timestamps, and a representative response within the
existing 1 MiB RSS cap. No requests are made by this PR.

Proposed cadence: one poll per hour per running scanner per feed; two
machines would make at most four nominal feed polls per hour across both
feeds, excluding scheduler retry and redirects. Do not represent this as
a strict distributed quota. Do not fetch article pages or media.

If admission succeeds, enable one feed first and compare weekly
contribution against existing ABC feeds. Retire it if it adds no value.
No new dependencies, paid subscriptions, credentials or resources.

CBS/NPR and other restricted feeds are not enabled merely because they
are publicly reachable. Review their applicable reuse terms first.
