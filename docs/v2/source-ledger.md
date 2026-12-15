# Source and time ledger

First checks 03 for features 02.1, 02.2, 03.1 and 18.1. The reference is dev at
`48deb8e43c2b1ce42c2b479dc7162de097427967`. This is an offline inventory and
fixture contract. Nothing imports it into the scanner. No source was contacted.

Run from the repository root with Node 22.12 or later.

```sh
node --test scripts/source-ledger.test.mjs
node --input-type=module -e "import {sources} from './scripts/source-ledger.mjs'; console.table(sources, ['id','registration','cadence','timeBasis','language','region','availability'])"
```

## What the code could observe

[Registration](../../cmd/trendinary/main.go) adds scheduled sources around
[the catalog](../../internal/sourceregistry/registry.go). There are 58 catalog
RSS entries, 53 enabled by default, plus five catalog APIs marked inactive.
The application can conditionally register three of those APIs. The
[ledger](../../scripts/source-ledger.mjs) also lists nine non-catalog entries
or templates. Its 72 rows do not count live connections or independent publishers.

| Family | Registration and nominal cadence | Evidence and limitations |
| --- | --- | --- |
| Hacker News | Scanner, default two-minute interval | Story time and discussion signals. A successful scan cannot date a story. |
| Bluesky | Default Jetstream post stream, conditional enrichment per eligible scan | Post text and creation time when present. Search and hydration can revisit the same post. No archive replay. |
| GitHub | Default API, 15 min | Recently created repositories and star signals. Creation time does not date later activity. |
| Google Trends | Default US RSS, 15 min. Alpha API disabled | Feed publication and US search interest. No inferred participant counts. |
| Global Voices | Default dedicated RSS parser, 60 min | Headline and publication date. Separate disable switch. |
| Publisher RSS | Default mix of 15, 20, 30, 45, 60 and 120 min. Custom feeds optional at 30 min by default | Titles, links and feed metadata. Atom can use update time. ABC Entertainment, GMA, Most Read, JPL News and Deno are disabled. |
| Wikipedia | Default, six hours | English Wikipedia pageviews for the previous UTC day. A fresh poll cannot establish current-minute activity. |
| Mastodon | Optional per instance, 30 min per endpoint | Status creation is separate from aggregate tag and link history dates. See [registration](../../cmd/trendinary/mastodon_sources.go). |
| GDELT | Explicit opt-in, 10 min | Query-limited article matches with provider seen dates. The disable switch takes precedence. |
| YouTube | Conditional API, 60 min | US default region, most popular category 28, title and statistics. No audio matching or all-category sample. |
| NewsData | Conditional API, two hours | English news metadata and publication dates. A quota or cache can limit new evidence. |
| AP | Disabled catalog entry, 60 min metadata | No active adapter in the reviewed registration path. |

Unknown geography and language remain explicit in the inventory. Host location
does not establish audience geography. The Fly configuration names two Mastodon
hosts. Only a separately reviewed deployment could establish which, if any,
were active, reachable or permitted. This inventory grants no permission.
All availability fields remain unverified. Recheck the code when changing the
catalog, adapter defaults or scanner registration. The tests compare the
catalog entries and key registration patterns with the checked-in Go files.

## Five cultural gaps

These prompts are capability checks. Actual observability and detection are
unknown for all five. No posts, journal entries or media are inputs.

| Prompt | Potential text clue | Evidence still missing |
| --- | --- | --- |
| Fergie sound | Song name or caption | Authorized audio reference and independent uses. Sound matching is uncovered. |
| Pink sweater meme | Distinctive quoted phrase | Visual template and verified adaptations. Image matching is uncovered. |
| Wrenleigh name discussion | Spelling variants in posts or headlines | Reviewed grouping, independent roots and separation from unrelated namesakes. |
| Spotify Wrapped twin | Recurring caption or hashtag | Evidence of separate recreations. No access to listening history or visual matches. |
| Vlogmas | Hashtag or title | Comparable independent participation across years. No seasonal inference from one December or a narrow video category. |

## Separate the clocks

A source time may describe publication, an update, a measurement day or a
provider sighting. Preserve its meaning. [Signal](../../internal/model/model.go)
has a publication field but does not carry a complete per-item observation
and ingestion history. [Scheduled discovery](../../internal/scanner/schedule.go)
can return cached observations. A later attempt cannot fill a missing clock.

The fictional projection uses UTC epoch milliseconds, explicit nulls and a
fixed cutoff. Publication, first observation and ingestion must be ordered
whenever present. A missing clock prevents a complete-time claim even with
known zero activity. A late item can enter a later edition only. Source-scoped
content, revision, event, publisher, actor and root keys stay distinct. The
comparison URL discards only fixture tracking parameters and fragments. It
does not replace native IDs. This does not rekey v1 or infer independent actors.

## Proposed boundaries for new uses

Every actual source has unknown rights for fetch, storage, headline, quotation,
media, embedding, model processing, archive, export and resale. All are blocked
by this rehearsal. Existing v1 access is unchanged. The only positive fixture
requires a fictional source and field, matching destination, explicit separate
rights and privacy reviews and an unexpired interval.

| Data | Proposed owner and purpose | Destination and deletion |
| --- | --- | --- |
| Fictional observations | Data engineering, identity and clock tests | Process memory during replay, discarded on exit |
| Public source observations | Data governance, future chart evidence | New destinations blocked pending per-source rights, attribution, removal, review date and retention decisions |
| Watches and decisions | Product privacy, future workspace fit | Excluded here. Require scoped access, export and deletion before any new use |
| Private labels and mapping | Evaluation lead, future blind review | Excluded here. Require separate custody, deadline and verified purge before collection |
| Private posts, credentials, handles, sensitive material or information about minors | Trust operations, exclusion or manual review | Reject in this exercise. No copying into fixtures, reports or model inputs |

The tests cover synthetic decisions only. A qualified reviewer still needs to
confirm each source's allowed methods, limits, destinations and retention.
Operational enforcement, collection, migrations and live quality measurements
remain outside this change.
