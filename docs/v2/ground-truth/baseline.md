# M1.12–1.18: v1 coverage baseline and evaluation plan

Status: proposed, conditional on batch 003 (PR #151). Repository baseline dev e1839281027e6724d1633bbfce24f3e0eca303ce; batch 003 head 5b4033c6e5457bd11969e962ba3b9be4291c0760. Static analysis only. No production queries, external evidence fetches, adapter execution or ranking replay. Counts are supplied dataset labels, not detection results.

## Inventory and evidence review (1.12–1.14)

103 records: 72 trend, 31 negative, 0 non-trend. Batch 001 excluded two child-centered records. All three batches passed inline structural checks and exact normalized topic uniqueness. Historical positive labels use secondary encyclopedia evidence and approximate dates; negative labels are owner-provided confounders, not proof of absence of attention. Five negatives have operator-reported chart appearances on Dec 6; the other 26 are supplied news/promotional examples, not known chart false positives. Review date semantics (launch vs peak vs revival), truncated titles, evidence relevance, primary/secondary distinctions (including corporate releases and official documents), ambiguous labels and privacy. Toy/song/event labels are not identifying child records; inspect evidence before any future retrieval. No evidence fetched for this analysis.

## Conditional category coverage

Counts by supplied label and category. H = relatively plausible pathway given suitable contemporaneous input; M = partial/indirect pathway; L = weak pathway; — = unavailable. These are ordinal engineering hypotheses, not probabilities, observed availability or recall. S = Bluesky live text/shared references; Masto = both approved Mastodon instances as one platform; G = Google Trends US RSS search-title proxy (configured, zero-signal issue unresolved); GV = Global Voices attributed headlines; RSS = news/tech RSS and HN. Wikipedia pageviews are context only; GitHub provides technical signals, optional keyed adapters are not assumed available. Direct TikTok/video/audio/dance recognition absent across all rows. For negative rows, coverage means potential to ingest/confound the chart, not a desired positive detection.

| Category | Trend | Negative | S | Masto | G | GV | RSS |
| --- | ---: | ---: | --- | --- | --- | --- | --- |
| ACTIVISM | 1 | 0 | H | M | M | H | M |
| AESTHETIC | 1 | 0 | M | L | M | L | L |
| ANIMALS | 1 | 0 | M | M | M | L | M |
| APPS | 2 | 0 | H | M | M | L | H |
| BUSINESS | 0 | 4 | M | L | M | L | H |
| CONSUMER | 9 | 0 | M | L | H | L | M |
| DANCE | 4 | 0 | L | L | M | L | L |
| ENTERTAINMENT | 6 | 0 | M | M | H | M | M |
| FASHION | 1 | 0 | M | L | M | L | L |
| FINANCE | 1 | 1 | M | M | H | L | M |
| FOOD | 5 | 0 | M | L | M | M | L |
| GAMES | 4 | 0 | H | M | H | L | H |
| LIFESTYLE | 1 | 0 | M | L | M | L | L |
| MEME | 11 | 0 | H | M | M | M | L |
| MUSIC | 12 | 0 | M | L | H | M | M |
| NEWS | 0 | 4 | H | M | H | M | H |
| PARTICIPATORY | 8 | 0 | H | M | M | L | L |
| POLITICS_ECON | 0 | 1 | M | M | M | M | H |
| POLITICS_LOCAL | 0 | 2 | L | L | L | L | M |
| PROMOTIONAL | 0 | 9 | M | L | L | L | M |
| SCIENCE | 0 | 1 | M | M | M | L | H |
| SEASONAL | 1 | 0 | H | M | H | M | L |
| SECURITY | 0 | 2 | M | M | M | L | H |
| SLANG | 3 | 0 | H | M | M | M | L |
| SPORTS_LOCAL | 0 | 1 | L | L | L | L | L |
| TECH | 0 | 6 | H | M | M | L | H |
| WORKPLACE | 1 | 0 | M | M | M | M | M |
| Total | 72 | 31 | | | | | |

Non-trend count is zero in every category. Unrepresented schema categories INTERNET, VIRAL_SOUND and VIRAL_MOMENT have zero examples; avoid interpreting absence as coverage failure. Labels and categories are evaluation facets rather than production taxonomy. FINANCE is the only category containing both positive and negative examples; category-only classifiers would exploit dataset construction bias. Positive historic dates and contemporary negatives are also confounded with date and evidence publisher. Do not train a classifier on category/date/URL shortcuts.

## Code-grounded interpretation

- internal/socialattention/window.go and extract.go: live Bluesky and eligible Mastodon statuses can surface shared text references; 24-minute sample, four current distinct actors, minimum growth two, smoothed ratio 1.5, bounded keys and promotion. No audio/video fingerprinting. Short slang, unnamed dances and platform-native formats are easily missed. Historical dates cannot be replayed from current live streams; Jetstream archive replay is intentionally prohibited.
- internal/ingest/mastodon/source.go and cmd/trendinary/mastodon_sources.go: public trend tags/statuses/links, six bounded endpoints across two instances, 10 results each, 30-minute minimum cadence, canonical status identity, robots and no media. Poll snapshots may miss short bursts; aggregates cannot establish independent actors.
- internal/ingest/rss/google_trends.go and internal/sourceregistry/registry.go: US trending RSS, 15-minute configured cadence, search metadata and bounded related links, not direct participation. Zero-signal issue means operational availability unknown; do not credit any observed detection. No historical search backfill.
- internal/ingest/rss/global_voices.go: hourly attributed headlines, up to 20 recent articles, 1 MiB cap, robots delay. Indirect international culture/civic context only. General RSS/HN favor publication and technical events; exact publisher inclusion is not guaranteed.
- internal/scanner/noise.go and cultural_ranking.go: author/domain/repetition suppression, candidate eligibility, evidence-weighted shortlist and soft platform diversity. Cultural bonus requires shared recent actors; no automatic culture quota. Coverage does not imply extraction, clustering, candidate eligibility or ranking success.

## Proposed split and acceptance (1.15–1.18)

1.15: Before tuning, review near-alias groups (seasonal recurring topics, songs vs dances, app launches vs adoption, overlapping journal leads) and freeze a versioned topic-grouped chronological development/holdout manifest. Proposed 70/30 split stratified where feasible by label/category, with latest episodes in holdout and entire alias groups assigned together. Sparse categories and date/label confounding require explicit review; no split assigned here. Journal days 21–30 remain separate holdout. All examples are already visible to the team, so this is a retrospective evaluation split, not a blind prospective test.

1.16: This is a static capability baseline, not measured recall. Every record's actual contemporaneous adapter observability is unknown. No true-positive/false-negative or precision denominator can be computed. Dec 6 journal snapshot showed 0/5 leads visible among 12 chart entries; all five observability/failure stages unknown. Do not combine those leads with this dataset or treat the chart sample as recall. Five operator-observed negative chart appearances from batch 001 are candidate relevance-review cases, not measured false-positive rate. Establish actual available observations with bounded source audit and independently reviewed journal later.

1.17: Proposed targets for owner discussion, not passed gates: >=80% chart recall among independently verified observable positives in a defined window, >=85% classification accuracy among reviewed detections, >=80% relevance on reviewed chart entries, median detection lag <12h among timestamp-supported detections; report denominators, unknowns and negative leakage separately. Do not enforce numerical targets on an empty or tiny denominator; define minimum sample and paired baseline before testing. No quotas or synthetic popularity. Review privacy, attribution, leakage and historical source availability. No measured result claimed.

1.18: Owner reviews labels and aliases, confirms taxonomy and split, agrees thresholds and baseline limitations, then authorizes next step. M1 not marked closed by this document. Next authorized technical investigation after M1 is Google Trends zero-signal retrieval/parser/freshness/scheduling diagnosis, not a source expansion or ranking change.

## Unknowns / blocked measurements

Actual live source health, historical availability and event-time observations, language/geography bias, direct participation on unsupported platforms, exact first-seen dates, alias overlap, evidence source classification and licensing, stage-specific losses, ranking outcome, false-positive rate, recall, delay, memory and operational availability. No production run or external fetch performed. No new infrastructure, dependencies or spend.
