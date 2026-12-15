# 03.2 · Distinguishing original activity from repeated coverage

Run `node --test scripts/independence.test.mjs` from the repository root.
The [fixture reducer](../../scripts/independence.mjs) takes one fictional
topic, a UTC millisecond cutoff and 1–128 [ledger observations](source-ledger.md).
Supply one revision per native item. Repeated event or content IDs invalidate
the batch. No production hook, persistent mapping, requests or scoring.

## What counts

The fixture author supplies explicit relation labels. These examples explain
the test inputs. They have not been independently adjudicated.

| Example | Review label | Treatment |
| --- | --- | --- |
| A shop wraps books by mood | original | Must point to its own source-scoped content ID |
| A publisher republishes the announcement or another account forwards it | syndication or repost | Keep its citation linked to the original. No new participant |
| A reader quotes the announcement without adding an example | quotation | Reference only |
| A library creates its own version | adaptation | Separate evidence and a participant if the actor is distinct |
| A second shop contributes its own demonstration | response | Separate evidence. A repeat by the same actor adds no new actor |
| Two posts share a headline with unclear authorship | unknown | Keep a tentative match separate from verified lineage |

Every non-original relation needs a direct pointer to the earlier or simultaneous,
retained, self-referencing original on the same fictional source. No transitive
guessing. The observation and its origin must have complete clocks. The reducer
preserves opaque revision citations for all records, including suppressed rows.
A citation can be joined back to the fixture in memory. The output omits
URLs, raw text, publisher handles, actor keys and source fingerprints.

`raw` counts input rows. `confirmed` separates original items, contribution
examples and distinct observed source-scoped actor IDs. A person may own
multiple accounts. There is no cross-platform linkage. `independentActors`
is null when lineage, control disposition, timing, review or a contributing
actor is unresolved. Inspect `missingActors` and `unresolved` separately.
Even complete fixture counts describe the sample only.

## Go control on the same synthetic rows

The original eight Node cases supply fictional control dispositions. A separate
bridge exercises the repository's Go deduplication, fixed-clock noise filter,
provenance digests and independent evidence reducer. Use cached modules only.

```sh
RUN_SCANNER_FIXTURE=1 node --test scripts/independence-control.test.mjs
```

The Go test streams only synthetic ordinals, shape, keep decisions, existing
content digests and control totals to the Node process. The bridge checks
row counts and order before applying separate scripted relation labels.
The CI run requires the named Go test to pass and zero Node skips. Without
the opt-in the bridge is explicitly skipped.

| Fixture | Input | Kept by noise filter | Go evidence items | Scripted contributors |
| --- | ---: | ---: | ---: | ---: |
| Syndicated across domains | 101 | 101 | 1 | 1 |
| Same domain | 4 | 3 | 1 | 1 |
| Original, adaptation and response | 3 | 3 | 3 | 3 |
| Two explicitly separate originals sharing text | 2 | 2 | 1 | 2 |

These are expected fixture values. Go collapses identical content in the
last case. Separate scripted roots explain the difference. This does not prove
that real identical posts are independent or justify changing the scanner.
All examples use fictional web sources. Live source behavior, adjudication,
unobserved authors and other platforms remain unverified.
