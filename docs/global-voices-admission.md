# Global Voices admission

Operator-supplied live verification (2026-12-06): robots.txt allows /feed/
with 10 second crawl delay; RSS channel Global Voices, en-US, last build
November 30, 2026; attribution policy permits CC BY reuse with original
story and author attribution. No independent live byte measurement was
provided. Runtime enforces 1 MiB decoded feed and 64 KiB robots caps;
a failed probe produces no new evidence. No article or media fetching.
Only headline, canonical original link, publisher, author and timestamp
are retained. Missing author or foreign-origin link is rejected. No
description/body reuse. See https://globalvoices.org/about/global-voices-attribution-policy/
for terms and exceptions. Before broader reuse review third-party
exceptions and display attribution. Existing Evidence.Author and URL
carry attribution; no schema changes.

One robots request then a cancellable 10 second delay then one feed
request, at most once per hour per collector process (including failures).
No redirects, no auth; longer crawl delays or restrictive/unknown robots
rules fail closed. Process restarts and multiple collectors do not share
a distributed quota. Keep one existing collector for a strict site-wide
cadence; never provision another. No new paid resources. Emergency
disable: TRENDINARY_GLOBAL_VOICES_DISABLED=1. Only 20 fresh attributed
headlines retained per poll. A weekly publisher is context, not direct
evidence of viral participation. Pitchfork, Variety, Billboard, Guardian,
Polygon and the two ABC candidates remain unadmitted.

The operator's live review is the admission evidence; synthetic fixtures
verify enforcement, not actual feed content or cultural recall. Verify
source health, chart contribution and memory after an approved deploy.
