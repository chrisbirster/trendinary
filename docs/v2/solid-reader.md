# Isolated Solid reader · 05.2, 05.3, 06.1 and 08.1

`src/edition/EditionReader.tsx` accepts one read-only `edition` prop. The supplier
owns publication, generation identity, digest calculation and source coverage.
The component checks its typed input before rendering. It cannot authenticate
a digest or reconstruct completeness from rows. A rejected projection shows
unavailable. An impaired projection keeps its original date and citation,
with change suppressed. Only a verified quiet state explains an empty edition
as a period without qualifying topics.

This is an unmounted Solid component with local search, native evidence
disclosures and digest-specific fragment links to the primary source.
Only the test entry imports it. There is no router change, source call, shared
cache, account data, model request, persistence or real chart fallback.

## Claims and citations

The fixture builder owns the text and resolves conflicts, copies and
withdrawals. The test harness passes the exact sealed reader JSON to Solid.
The component checks the edition, primary note, two hourly windows, ordered
questions, unique source roots and every citation reference. It rejects
partial bundles and impaired views with current answers. It preserves
explicit unknowns. A null observation count differs from an observed zero.
It does not independently certify the truth of editorial text or reclassify
the underlying records. The separate adverse-review examples are never
mixed into the published chart.

## Reproduce the checks

Use the existing locked dependencies in a disposable baseline checkout and
Chromium matching the root Playwright version. The reference checkout at
`preview/` must be `0d951bff585abbc4037aa1dcdcde9fbce79f898f`. The runner
executes the fixture generator from that checked-out source. Never point it
at an untrusted file.

```sh
npm run typecheck
node --test tests/edition/projection.test.mjs
node tests/edition/verify.mjs preview/v2/edition-fixtures.mjs
```

The Node tests require Node 24 with native TypeScript stripping. The DOM
harness compiles the separate test entry using the root Vite configuration
in memory. Chromium receives only intercepted, in-memory assets. Unexpected
browser requests or page errors fail the check. No production server starts.

The checks compare the pinned static reader and Solid on the same fictional
inputs. They inspect status labels, titles and movement, then compare the
Solid rows to the supplied reasons, IDs, citation targets and cutoff. Verify
the 20-row, three-row and verified quiet editions, six source gaps, earlier
and unavailable editions. Search for pocket kites and expect rank 20 with
unknown growth. Open the note with Enter. Clear search, activate the bakery
link and inspect the record club citation. Both phone and desktop widths
must fit.

On Twenty topics, compare all 60 supplied answers and 40 count windows to
the rendered static pages. Each link must target the cited note of its own
row. Use Enter to follow the first Why now reference on the bakery example
and verify focus on the earlier sign. The prior non-enriched projection
remains supported. To exercise it, supply the fixture generator from
`7f8fba6fe073281e48794a8ea496934ebad788fa` with the extra CLI argument
`--legacy`. The default check requires answers on every current row.

An isolated render cannot certify legacy route parity, real source rights,
freshness, browser history behavior in an integrated router, accessibility
with assistive technology, human comprehension or recovery after a service
restart. Those require separate checks before a route is mounted.
