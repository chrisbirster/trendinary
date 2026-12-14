# Open the fictional edition

Open `v2/index.html` directly or run these commands at the repository root with Node 22+ and npm. No install, keys, environment file or database is needed.

```sh
npm --prefix v2 test
npm --prefix v2 run dev
```

Visit http://127.0.0.1:4173 and stop with Ctrl+C. Only the demo HTML is served. Refresh or use Reset demo to erase edits. Do not enter private material. Avoid the root application's startup and release commands.

## Three-minute walkthrough

1. Open **Blind dates with books**. Expand the library bulletin. The last two hourly counts are 29 and 48, up 66% rounded. No sales evidence exists.
2. Watch it, open Radar, then draft a pitch. Edit the idea and mark Monitor. Return to Studio to check the decision.
3. Open Rising. Receipt poetry is outside NOW. The one-colour walk appears in both. The examples were chosen by hand to explain the question. The heading on the first column always refers to NOW rank.
4. Open Briefing for three picks. Switch to Quiet, Partial, then Stale. Explain how a valid empty edition differs from a missing input and an expired edition. Complete restores the example. No real polling occurs.

## Design and data contract

Start with one chart and one selected story. Use ink for facts, blue for interaction, text and signs for direction. A narrow viewport stacks the story after the list. Topic selection moves focus to the story on small screens. Every graph has numeric values in detail. The design still needs real device and accessibility review.

The embedded JSON is the only input. Every record has a stable fictional id, topic, category, nullable NOW rank, six counts for hourly windows ending at 04–09 UTC, a reason, timestamped source notes, a limitation and a suggested pitch. A null rank means outside the chart. Missing or zero comparison bases yield unknown change. Scenarios simulate availability across views. Drafts, decisions and watches exist only in page memory.

```mermaid
flowchart TD
  F[Fictional edition] --> G{Complete and current?}
  G -->|No| X[Availability message]
  G -->|Yes| N[Ranked NOW]
  G -->|Yes| P[Curated Rising]
  G -->|Yes| B[Briefing]
  N --> T[Topic with evidence]
  P --> T
  B --> T
  T --> W[In-memory Radar]
  W --> T
  T --> D[Draft and decision]
```

Proposed read boundary for the next offline slice, with no HTTP routes implemented here

- `edition()` returns generation ID, UTC cutoff, completeness, freshness, ordered NOW IDs and a separately labeled list of early ideas with provenance.
- `topic(generation, id)` returns only that edition's evidence, window definitions and uncertainties. Missing versions return unavailable. Never substitute the latest detail.
- Keep watch and decision state outside public records. Do not put user drafts into markup without escaping. Avoid third-party assets and remote calls. Keep the static prototype independent of the future production framework.

[See comparison and release gates](PARITY.md)
