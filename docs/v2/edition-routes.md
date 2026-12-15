# 16.1 · Offline route comparison

Run this check when changing the reader or server. It compares the existing
application in a candidate checkout against source for v1.11.1 at
`8bb6f84086fee157b1a067deb5f767a5886d653b`. Both runs print the two Git IDs.
It cannot establish which artifact is deployed or whether a replacement
reader implements all of the original user journeys.

## Reproduce in a disposable workspace

Use a clean candidate checkout with a second, independent Git checkout of the
exact reference at `release-reference/`. Prepare the locked dependencies for
both trees and the root Playwright Chromium shell before the offline run.
Use Node 24, Go 1.27.5 and a populated Go module cache. No server, accounts,
environment secrets, production configuration or database file are needed.

```sh
# Dependency preparation only
npm ci --ignore-scripts --no-audit --no-fund
npm --prefix release-reference ci --ignore-scripts --no-audit --no-fund
npm run test:e2e:install

# Checks with downloads disabled or dependencies already present
RUN_SCANNER_FIXTURE=1 node --test scripts/edition-routes.test.mjs
npm run build:web
npm --prefix release-reference run build:web
node scripts/edition-routes-browser.mjs
```

Keep the CI output with both commit IDs. Without `RUN_SCANNER_FIXTURE=1`,
the Go comparison is skipped, so a green inventory alone is insufficient.
A changed reference, inventory, dependency lock or inherited contract suite
requires review before updating the pins.

## What a pass means

| Check | Required observation | Boundary |
| --- | --- | --- |
| Inventory | SHA-256 of the router and OpenAPI document, 16 ordered UI entries including fallback, 31 documented paths and 33 method/path pairs match. | Source check only. |
| Go API | Each checkout passes the same six existing contract tests plus one new projection. Every method/path pair has one ordered matching status, header digest and JSON digest. | A single deterministic request per pair. This intentionally exercises unavailable private services, missing history and invalid feed queries. Successful authenticated operations have separate contract assertions. |
| Chromium | Both production-mode Solid builds pass direct entry and reload for all 16 entries, a missing trend and a denied inbox. Check expected headings or error text, selected empty states and the fictional citation link. Compare main text, links and sorted request lists across builds and reloads. | Local HTML fallback and mocked APIs. The browser never tests real admin access, edge routing, notifications or source availability. |

Go uses `httptest` recorders, the existing demo fixtures, in-memory contract
databases and stubbed transports. A temporary Go compiler overlay adds the
same projection test to the reference without editing its files. Only the
validated health and readiness clock fields are removed from comparisons.
Both handlers receive a fixed build identity. Missing, skipped, duplicate
or reordered operation traces fail the comparison.

Chromium receives documents and build assets in memory at a synthetic
loopback origin. It blocks service workers, refuses unexpected requests and
websockets, and never follows the fictional external link. The harness
supplies HTML for each deep link, so real host rewrites need an independent
check. There is no combined browser-to-Go test here. A successful run also
leaves real data equivalence, ranking quality, recovery, accessibility,
full interaction coverage and any rollout decision open.
