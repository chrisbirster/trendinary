# Phase 3 · Offline intelligence engine

Open Research → Engine on the [fictional preview](https://v2.trendinary.com/). Pick Receipt poetry at 09 UTC. It has 11 mentions after 5 and two recent labels. It is outside the six experimental NOW places but marked Review. Try 08 UTC. The cafe note is no longer visible. Try 04 UTC for an unknown baseline. Select Blind dates with books at 09 UTC to see a review candidate also leading NOW.

## How to read it

- The input is the frozen June 12 edition with preassigned topic IDs. It represents aggregate observations, not raw posts. The fixture adapter assigns one known clock to this edition only. Real entity resolution, alias handling, origin independence and ingestion remain open.
- Each ID has six hourly counts ending at 04 through 09 UTC. The replay reads the prefix through the selected hour. Missing counts remain unknown. A note must be in the last two hours, excluding the lower boundary. The latest note per trimmed, case-insensitive source label survives. This cannot detect syndication.
- Experimental NOW orders positive current counts with at least one recent note by volume then ID. PEEP evaluates the entire input before the rank cap. Review requires at least ten mentions, 50 percent growth over a positive baseline and two labels. These are illustrative choices. Review is not a verified signal. Neither list feeds the Billboard, Rising, drafts or downloads.
- The roster is retrospective. It cannot establish which topics were discoverable earlier. Only the 09 UTC fictional Billboard is a matched control. Other panels and reports always use the full edition.
- The input bounds are 100 topics, six hourly positions, 20 notes per topic and at most 20 ranks. The fixed edition is the only supported input. No remote source, new collector, operational capture, account or storage is connected.

## Verification boundaries

Run npm test in tests/v2 and follow its README for Playwright. The visual fixture pins the first Engine revision, protecting subsequent changes. Local tests construct a synthetic v1 TrendListResponse shape with a separate test envelope. They compare only ordered slugs and ranks at a fixed generation and cutoff. The 20, three and zero entry controls are constructed examples. Changing rank or order must produce a difference. Missing generation, mixed rows, stale cutoff, partial input or null response data are incomparable.

No v1 renderer or scanner runs in these tests. The synthetic comparison does not verify production schemas, response behavior, scoring, recall, lead time or operator usefulness. See [the remaining gates](../v2/PARITY.md). A real comparison needs separately authorized matched inputs, provenance and rights review, freshness and completeness checks, resource measurements and rollback verification. Keep collection and production changes off.
