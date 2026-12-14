# Phase 0.1–0.4 · Preview verification

From a full v2 checkout use Node 22+ and npm. Stop any local demo on port 4173. Ports 4173 and 4188 are loopback only. For a shallow clone, fetch the reference commit listed in fixture-server.mjs first.

```sh
cd tests/v2
npm test
npm install --ignore-scripts --no-audit --no-fund
npx playwright install chromium firefox webkit
npm run browsers
```

Use the matching Playwright Noble image for the CI environment. Installation needs registry and browser access. After setup all application journeys use local fictional pages. Run `npm run all` for both suites or `npm run browsers -- --project=webkit-mobile` for one project. Open failures with `npx playwright show-report`. Do not run these journeys against a public site.

## Coverage and expectations

| Surface | Unit or integration | Browser and regression |
| --- | --- | --- |
| Billboard | Movement, known ordering, filters | Search, category, empty, restore |
| Rising | Overlap and early-only fixtures | Rank attribution, keyboard navigation |
| Briefing | Three exact picks | Enter and choose a story |
| Reports | All pace branches, limits and ranges | Seven topics, sources, focus and reflow |
| Radar | In-memory membership | Add, remove and reload |
| Studio | Escaping, source transfer and decisions | Multiple drafts, literal user input and reset |
| Availability | Unknown, quiet, stale and partial | Hidden reports, recovery and announcement |
| Transport | Actual HTTP boundary and staged files | Unexpected application requests and JS exceptions fail |

Each browser runs at 1440×900, 820×1180 and 390×844 CSS pixels. The smaller contexts enable touch. Physical devices still need separate testing. For each new feature add a unit expectation, a boundary or state transition, an end-to-end user outcome and a regression case. First reproduce a bug with a failing assertion. Include empty, incomplete or stale inputs where applicable. Preserve the v1 compatibility pins.

## Reviewing visual differences

The reference server materializes the published revision from Git into a temporary folder, stages it separately and removes the folder. Each project renders the reference and candidate through the same browser with identical state transitions. Playwright compares full-page screenshots for Billboard, Rising, Briefing, Radar, report, Studio and stale state. No snapshot update command is required. A change in the candidate cannot rewrite the pinned revision. Review expected, actual and diff images before moving the pin to an independently reviewed commit. Never accept a new baseline just to make a failing build green. Shared changes to rendering engines or fonts may affect both sides equally.

## Accessibility review

Automated checks use axe-core WCAG A/AA tags through 2.2, plus a keyboard and focus journey. Review manually with a screen reader, 200% zoom, 320 CSS pixel reflow, high contrast, touch, visible focus and reduced motion. Confirm source disclosure text, changes to filters, partial states and chart values are understandable without colour. Record environment, expected and actual behavior and missed checks. An automated pass alone cannot certify WCAG conformance.

The browser workflow is test only. It has no Cloudflare credentials, release steps or enforcement on the deployment workflow. This slice does not set coverage thresholds, certify performance, exercise real scanners or establish v1 runtime parity.
