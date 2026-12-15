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

## Revised edition rehearsal

The direct HTML file above remains the original concept. To try the new views,
run `npm --prefix v2 run dev` and open <http://127.0.0.1:4173/#reader>.
You can also select Reader from Fictional data. This server assembles the
mock views in memory and listens on loopback only. A reload clears reader
choices. Stop it before running `npm --prefix tests/v2 test`.

1. Inspect the first book topic. At 09:00 UTC the two hourly counts are 29 and
   48. Open the evidence to see the 08:34 bulletin and the sales limitation.
   Choose Watch, then choose it again to undo.
2. Choose Earlier. The 08:00 chart only has the two topics with evidence at
   that cutoff. The book counts are 20 and 29. No later bulletin, choice,
   brief or interpretation may appear. The earlier fixture is illustrative.
3. Try Three examples. Distinguish a recurring format, a programme change and
   an invitation with unknown momentum. The last item has no prior count.
4. Compare No candidates, Partial and Stale with Current. The original
   timestamp and SHA-256 stay unchanged. No decision buttons appear for
   degraded or stale charts. Quiet requires an explicit complete zero result.
   Unavailable contains no rows.
5. Under Current, expand Practice a morning brief. Switch between six
   fictional audiences. Each option has an observation, a dated source, a
   suggested action, a reason to wait and a follow-up trigger. A source
   button opens its supporting topic. No brief is sent or stored.
6. Under /compare select Edition replay. Both columns come from the same
   fictional packet. Try the impaired examples. No differential is allowed.

The mock publisher accepts at most 20 rows and 128 KiB. It models a commit
and cache restart with one retained string, a digest and in-process writer
leases. This is neither a durable database nor a secure receipt. The source
age limits, 15-minute chart lifetime, one-hour display limit, statuses and
scores are demonstration inputs. The reader does not validate any live
identity, score, content truth, service level or permission. Do not confuse
replaying 30 model cycles with a constrained scanner test.

The comparator checks ten fields through a v1-shaped projection and a reader
projection of one fictional edition. It does not run the v1 server, scanner
or Solid client. Original prototype modes remain independent exercises.
