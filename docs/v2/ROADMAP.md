# Trendinary v2 roadmap

Owner authorization updated 2026-12-06: Chris approved M2–M12 sequentially after M1 and the v1.1.2 Google Trends fix; no additional routine owner approval required between milestones. Evidence gates still apply: distinguish code complete from operational verification and never fabricate results. 12 milestones × 18 tasks = 216 planned tasks. M1.12–1.18 were provisional reconstruction; M2 below is the newly defined implementation scope. M3–M12 titles are working scope, to be expanded sequentially. No paid APIs, new infrastructure or dependencies. Small PRs to dev, ready for review, merge only on green; owner releases and verifies. Keep the 30-day journal separate.

| Milestone | Proposed scope | Exit evidence |
| --- | --- | --- |
| M1 | Product definition and ground truth | Reviewed definitions, 100+ labeled examples, locked evaluation split and baseline |
| M2 | Source observability and coverage | Measured availability, permissions, health and missing-signal attribution |
| M3 | Signal normalization and identity | Stable identities, deduplication and bounded parsing |
| M4 | Cultural topic extraction | Replay evidence for phrases, hashtags, links and cultural cues |
| M5 | Topic clustering and canonical entities | Measured merge/split and naming quality |
| M6 | Attention and participation measurement | Calibrated source-aware acceleration and independence |
| M7 | Ranking and chart quality | Held-out recall and relevance improvements without quotas |
| M8 | Lifecycle and temporal intelligence | Evidence-backed emergence, cooling and resurfacing |
| M9 | Explanation and provenance | Traceable claims, uncertainty and attribution |
| M10 | Product surfaces and personal discovery | Usable NOW, PEEP, FOMO and Following experiences |
| M11 | Reliability, security and evaluation | Memory, API, privacy and regression acceptance |
| M12 | v2 release readiness | Owner-approved release candidate, docs and operational verification |

Each milestone reserves 18 tasks. Expand M3 after M2 code acceptance, then continue sequentially. M1 accepted by owner; unresolved empirical evaluation limitations carry forward. v1.1.2 deployment/readyz verified by owner; Google Trends nonzero production output not yet established.

## M1 — Product definition and ground truth

Unchecked means not yet accepted/merged. Drafted documents are linked; review before checking off.

- [ ] 1.01 [PRD](m1/1.01-prd.md)
- [ ] 1.02 [Definitions](m1/1.02-definitions.md)
- [ ] 1.03 [Users](m1/1.03-users.md)
- [ ] 1.04 [News popularity vs cultural participation](m1/1.04-news-vs-participation.md)
- [ ] 1.05 [Non-goals](m1/1.05-non-goals.md)
- [ ] 1.06 [Categories](m1/1.06-categories.md)
- [ ] 1.07 [Lifecycle states](m1/1.07-lifecycle.md)
- [ ] 1.08 [Source coverage matrix](m1/1.08-coverage.md)
- [ ] 1.09 [v1 gap analysis](m1/1.09-gap-analysis.md)
- [ ] 1.10 Owner supplies researched positive examples (schema/README ready for review)
- [ ] 1.11 Owner supplies researched non-trend and negative examples; 100+ unique total across batches
- [ ] 1.12 Review labels, ambiguity and evidence quality
- [ ] 1.13 Deduplicate topics and near-aliases across batches
- [ ] 1.14 Stratify by category, evidence kind and source observability
- [ ] 1.15 Freeze chronological/topic-grouped development and holdout split
- [ ] 1.16 Record v1 baseline with actual available evidence; unknowns separate
- [ ] 1.17 Agree measurable acceptance thresholds and privacy review
- [ ] 1.18 Owner reviews M1 exit evidence and authorizes next step

1.12–1.18 are proposed completion tasks, pending reconciliation with original roadmap. Do not fabricate data to close them. Google Trends zero-signal fix follows M1 as a separate bounded investigation; determine whether retrieval, namespace/parser, freshness or scheduling is responsible before changing behavior.

## M2 — Source observability and coverage

Implementation scope defined by owner authorization; existing source audit/quality snapshot reused. No new ingestion, polling, ranking, storage or API fields required for this milestone. Tasks 2.01–2.18 are code/documentation deliverables; operational data remains a separate owner verification requirement.

- [ ] 2.01 Inventory configured source families and policy status
- [ ] 2.02 Separate configuration from actual availability
- [ ] 2.03 Document source capabilities and unavailable modalities
- [ ] 2.04 Validate benchmark inventory and category/label strata
- [ ] 2.05 Track explicit unknown observability per label/category
- [ ] 2.06 Separate chart appearances from adapter evidence
- [ ] 2.07 Distinguish disabled, missing, scheduled and never attempted
- [ ] 2.08 Distinguish failing, stale, empty and producing
- [ ] 2.09 Preserve missing counters as unknown
- [ ] 2.10 Expose per-sample successful-poll and output evidence
- [ ] 2.11 Document process-local counters and cache caveats
- [ ] 2.12 Preserve source/channel/platform attribution separation
- [ ] 2.13 Report category/label coverage hypotheses without recall claims
- [ ] 2.14 Accept bounded operator-supplied offline evidence
- [ ] 2.15 Validate malformed/duplicate/oversize fixtures
- [ ] 2.16 Wire offline tests into existing CI
- [ ] 2.17 Document operator verification and Google Trends follow-up
- [ ] 2.18 Record M2 code acceptance and unresolved operational evidence

Two PRs: roadmap and offline observability report + fixtures/docs/CI. Acceptance: exact-head CI green, report preserves unknowns, fixtures cover absence vs zero, benchmark counts match actual batches, no network in report. Owner may tag after code acceptance; live measurements must not be represented as passed. M3 proposal follows M2.

## M3 — Signal normalization and identity

M2 merged per owner; M3 proceeds in separate PRs while v1.2.0 release metadata is reviewed. No historical IDs rewritten, no migration, no new network calls. Scope is bounded comparison identities and existing compaction boundary; topic extraction remains M4. Existing timestamp normalization is adapter-specific; do not invent dates.

- [ ] 3.01 Inventory existing source-native ID and actor contracts
- [ ] 3.02 Define identity versus topic equivalence versus independent evidence
- [ ] 3.03 Preserve persisted signal IDs and public API compatibility
- [ ] 3.04 Validate bounded UTF-8 identifiers without truncation
- [ ] 3.05 Preserve valid Unicode text at byte boundaries
- [ ] 3.06 Normalize web evidence URLs conservatively without rewriting stored URLs
- [ ] 3.07 Reject ambiguous URL credentials, ports and malformed references as identity keys
- [ ] 3.08 Strip only known tracking parameters from comparison keys
- [ ] 3.09 Keep semantic query parameters and case-sensitive paths distinct
- [ ] 3.10 Deduplicate exact source-native IDs within platform scope
- [ ] 3.11 Deduplicate same article across web discovery channels
- [ ] 3.12 Preserve distinct social posts that merely share a link
- [ ] 3.13 Preserve Google regional observations and Mastodon canonical status identity
- [ ] 3.14 Avoid treating aggregate metadata as mirrored article content
- [ ] 3.15 Use full bounded content fingerprints rather than shared prefixes
- [ ] 3.16 Preserve missing timestamps and document adapter-specific time semantics
- [ ] 3.17 Add offline regression fixtures for collisions, duplicates and bounds
- [ ] 3.18 Record code acceptance, limitations and operator verification

Acceptance: fixtures for identity collisions, same article across discovery channels, distinct social posts, Google geo and Mastodon identity, Unicode and byte bounds. Preserve source metadata for explanation; conservative subset for scoring. Exact-head CI and combined dev CI required; no measured production improvement claim. M4 follows M3 code acceptance.

## M4 — Cultural topic extraction

M3 accepted by owner; additional acceptance review waived for this run. M4 is textual candidate extraction only, not detection, classification or media analysis. Keep release v1.3.0 isolated.

- [ ] 4.01 Audit existing extraction pipeline
- [ ] 4.02 Define cultural reference extraction contract
- [ ] 4.03 Unicode-aware tokenization
- [ ] 4.04 Hashtag extraction
- [ ] 4.05 CamelCase hashtag segmentation
- [ ] 4.06 Multiword phrase extraction
- [ ] 4.07 Quoted phrase recognition
- [ ] 4.08 Slang recognition
- [ ] 4.09 Meme phrase recognition
- [ ] 4.10 Viral sound textual references
- [ ] 4.11 Dance and challenge references
- [ ] 4.12 Seasonal participation references
- [ ] 4.13 Shared URL references
- [ ] 4.14 Generic phrase suppression
- [ ] 4.15 Ambiguous topic handling
- [ ] 4.16 Deterministic extraction and resource limits
- [ ] 4.17 Offline ground-truth-derived regression fixtures
- [ ] 4.18 Acceptance and documentation

Acceptance: bounded deterministic fixtures, existing CI green, no benchmark topic dictionary in production, no fetches. Unknown actual recall, ambiguity, language coverage and memory impact remain separate.

## M5 — Topic clustering and canonical entities

M4 merged per owner. Extend existing complete-link event resolution, not a new entity database. Preserve historical IDs and existing scoring weights. No network or dependencies.

- [ ] 5.01 Audit lexical and semantic clustering paths
- [ ] 5.02 Define event identity versus entity identity
- [ ] 5.03 Preserve complete-link bridge protection
- [ ] 5.04 Precompute bounded semantic features
- [ ] 5.05 Bound per-signal clustering text
- [ ] 5.06 Bound canonical term cardinality
- [ ] 5.07 Preserve Unicode combining marks
- [ ] 5.08 Normalize aliases only at word boundaries
- [ ] 5.09 Keep distinct related entities separate
- [ ] 5.10 Recognize explicit hashtag spelling variants
- [ ] 5.11 Compare distinctive cultural reference phrases
- [ ] 5.12 Suppress generic engagement-only entity hints
- [ ] 5.13 Exclude source metadata and URL paths from entity matching
- [ ] 5.14 Preserve missing timestamp semantics
- [ ] 5.15 Deterministic input ordering and stable cluster tie handling
- [ ] 5.16 Preserve all signals and existing API/persistence contracts
- [ ] 5.17 Offline positive, negative, bridge and permutation fixtures
- [ ] 5.18 Document limits and acceptance evidence

Acceptance: exact-head CI, combined dev CI, bounded deterministic features and fixture checks; no claim of measured live merge/split quality. Merge after v1.4.0 tag is secured.

## M6 — Attention and participation measurement

Conditional on M5 #167 green and merged. Extend existing bounded social attention and cultural ranking measurement, not platform-wide popularity estimates. Preserve weights and thresholds. No new sources or fetches.

- [ ] 6.01 Audit existing attention and cultural ranking contracts
- [ ] 6.02 Distinguish observed accounts from platform-wide popularity
- [ ] 6.03 Unify eligible social observation rules
- [ ] 6.04 Exclude Mastodon aggregate metadata from actor evidence
- [ ] 6.05 Use platform-scoped stable post identities
- [ ] 6.06 Use platform-scoped stable account identities
- [ ] 6.07 Reject missing, oversized or invalid identities
- [ ] 6.08 Preserve actual event timestamps
- [ ] 6.09 Separate current and previous equal windows
- [ ] 6.10 Prefer recent evidence deterministically
- [ ] 6.11 Detect observation budget saturation
- [ ] 6.12 Fail closed on truncated attention comparisons
- [ ] 6.13 Deduplicate copied content and repeated posts
- [ ] 6.14 Count unique actors per reference and window
- [ ] 6.15 Preserve bounded acceleration and ranking adjustments
- [ ] 6.16 Keep aggregate search/news metadata separate from participation
- [ ] 6.17 Offline fixtures for independence, windows and saturation
- [ ] 6.18 Document operational unknowns and acceptance

Acceptance: fixture tests and exact-head/combined dev CI; unknown population coverage, cross-platform same-person identity, real recall and memory impact remain separate. Merge after v1.5.0 tag secured.

## M7 — Ranking and chart quality

M5 and M6 merged; owner reports v1.5.0 deployed and smoke-green. Improve shortlist correctness without a new score model, source expansion or category quota. Real held-out measurements require reviewed event-time evidence; synthetic fixtures test invariants only.

- [ ] 7.01 Audit shortlist eligibility, ranking and publication boundaries
- [ ] 7.02 Separate context evidence from ranking evidence
- [ ] 7.03 Apply identical eligibility checks before shortlist weighting
- [ ] 7.04 Prevent ineligible candidates consuming shortlist capacity
- [ ] 7.05 Keep display evidence intact
- [ ] 7.06 Retain conservative independent evidence deduplication
- [ ] 7.07 Compute ranking evidence once per candidate
- [ ] 7.08 Preserve publisher and platform breadth separately
- [ ] 7.09 Clamp individual negative engagement components
- [ ] 7.10 Prevent integer overflow in engagement aggregation
- [ ] 7.11 Keep existing logarithmic engagement weighting
- [ ] 7.12 Retain bounded participation bonus without category quotas
- [ ] 7.13 Keep single-platform diversity and sparse backfill
- [ ] 7.14 Deterministic ordering and tie behavior
- [ ] 7.15 Preserve strict corroboration versus emerging chart eligibility
- [ ] 7.16 Exercise existing replay and news-preservation fixtures
- [ ] 7.17 Add offline eligibility, overflow and sparse-chart fixtures
- [ ] 7.18 Document unknown held-out recall, relevance and acceptance

Acceptance: exact-head and combined dev CI, no fabricated recall/relevance. Owner authorized merge on green; release metadata must merge after implementation and tag must target the resulting dev commit.

## M8 — Lifecycle and temporal intelligence

M7 merged per owner; v1.6.0 tagged. Distinguish observed score transitions from unknown history, retain existing public lifecycle labels and thresholds where history is valid. No backfill, new storage, dependencies or external retrieval.

- [ ] 8.01 Audit lifecycle and calibration call paths
- [ ] 8.02 Define observed lifecycle versus global popularity
- [ ] 8.03 Keep existing public lifecycle vocabulary
- [ ] 8.04 Unify default and calibrated lifecycle decisions
- [ ] 8.05 Distinguish missing prior score from observed zero
- [ ] 8.06 Require observed history for score-delta transitions
- [ ] 8.07 Require observed cold history for resurfacing
- [ ] 8.08 Preserve current evidence for emerging candidates
- [ ] 8.09 Preserve evidence-based breaking criteria
- [ ] 8.10 Require observed stability for peaking
- [ ] 8.11 Preserve cooling for observed decline
- [ ] 8.12 Reject future or stale prior snapshots for transitions
- [ ] 8.13 Bound calibrated percentile inputs
- [ ] 8.14 Reject malformed percentile ordering
- [ ] 8.15 Preserve minimum calibration sample size
- [ ] 8.16 Keep persisted scores and API schema unchanged
- [ ] 8.17 Offline fixtures for missing history, transitions and calibration
- [ ] 8.18 Document temporal limitations and acceptance

Acceptance: existing and new offline tests, exact-head and combined dev CI. Unknown event-time coverage, actual transition accuracy and source gaps remain separate. Merge on green authorized; tag v1.7.0 only after release metadata and implementation merge.

## M9 — Explanation and provenance

M8 merged per owner; v1.7.0 tagged. Improve the accuracy and determinism of existing explanation fields without new API fields, ranking changes or external verification claims. Retained evidence is not proof of global popularity or truth.

- [ ] 9.01 Audit reason, quality and provenance output
- [ ] 9.02 Define retained evidence versus verified external truth
- [ ] 9.03 Separate display provenance from scoring evidence
- [ ] 9.04 Document publisher and platform identity semantics
- [ ] 9.05 Preserve discovery channel attribution
- [ ] 9.06 Distinguish signal count from independent evidence count
- [ ] 9.07 Make publisher label selection deterministic
- [ ] 9.08 Preserve GitHub breadth discount
- [ ] 9.09 Distinguish missing baseline from observed zero
- [ ] 9.10 Suppress unsupported baseline ratio claims
- [ ] 9.11 Suppress nonfinite baseline and velocity claims
- [ ] 9.12 Use actual positive baseline denominator
- [ ] 9.13 Describe measured account participation without inferring people
- [ ] 9.14 Describe confidence as evidence tier not truth certification
- [ ] 9.15 Preserve existing public response fields
- [ ] 9.16 Keep score and historical raw metrics unchanged
- [ ] 9.17 Offline fixtures for explanation and attribution invariants
- [ ] 9.18 Document remaining unknowns and acceptance

Acceptance: offline fixtures, exact-head and combined dev CI, no unsupported ratios or fabricated provenance. Merge on green authorized. Actual explanation usefulness and source truth remain unknown. Tag v1.8.0 only after release metadata and implementation merge.

## M10 — Product surfaces and personal discovery

M9 merged per owner; v1.8.0 tagged. Harden existing active NOW, PEEP, FOMO and Following routes, without new services, endpoints, ranking changes or fabricated content. Distinguish unavailable evidence from confirmed empty results. Existing radar and history infrastructure remains in use.

- [ ] 10.01 Audit active NOW, PEEP, FOMO and Following routes
- [ ] 10.02 Keep live API evidence as sole active chart data
- [ ] 10.03 Document distinction between public and personal briefings
- [ ] 10.04 Separate initial loading from empty successful responses
- [ ] 10.05 Separate failed requests from quiet successful responses
- [ ] 10.06 Provide explicit NOW empty state
- [ ] 10.07 Preserve NOW server ranking
- [ ] 10.08 Explain NOW weighted score and confidence correctly
- [ ] 10.09 Preserve PEEP server ordering and early-signal score
- [ ] 10.10 Keep PEEP empty states evidence-based
- [ ] 10.11 Preserve FOMO finite history-backed briefing
- [ ] 10.12 Distinguish unavailable briefing from no qualifying history
- [ ] 10.13 Guard invalid or future relative timestamps
- [ ] 10.14 Distinguish Following initialization from confirmed quiet
- [ ] 10.15 Prevent failed Following requests from implying zero alerts
- [ ] 10.16 Preserve existing Radar Key credential and alert controls
- [ ] 10.17 Add offline browser fixtures for empty/error/success states
- [ ] 10.18 Document limitations and exact-head acceptance

Acceptance: offline browser fixtures and existing exact-head/combined dev CI. Unknown live usability, alert effectiveness and coverage remain separate. Owner authorized merge on green; tag v1.9.0 only after implementation and release metadata merge.

## M11 — Reliability, security and evaluation

M10 merged per owner; v1.9.0 tagged. Harden shared response budget validation and add a bounded offline evaluator for explicitly reviewed benchmark observations. Existing API, memory, source admission, radar authorization, supply-chain and migration gates remain in place. No new infrastructure, dependencies, production requests or fabricated observations. Edge abuse controls remain a separate operator risk, not a completed gate.

- [ ] 11.01 Audit existing offline evaluation and release gates
- [ ] 11.02 Document reliability and security boundary
- [ ] 11.03 Preserve source response and scanner memory budgets
- [ ] 11.04 Reject invalid response read limits
- [ ] 11.05 Test exact and exceeded response limits offline
- [ ] 11.06 Preserve underlying reader errors
- [ ] 11.07 Use bounded operator-provided evaluation inputs
- [ ] 11.08 Require explicit per-topic observability
- [ ] 11.09 Require explicit detected/not-detected/unknown outcome
- [ ] 11.10 Reject unrecognized or duplicate benchmark topics
- [ ] 11.11 Separate observable positives from unknown positives
- [ ] 11.12 Report observable-positive recall with explicit denominator
- [ ] 11.13 Report negative chart appearances separately
- [ ] 11.14 Keep non-trend and negative labels distinct
- [ ] 11.15 Report unknown outcomes and coverage by label
- [ ] 11.16 Reject inconsistent or incomplete outcome claims
- [ ] 11.17 Wire offline evaluation fixtures into existing CI
- [ ] 11.18 Document operational risks and release acceptance

Acceptance: exact-head and combined dev CI, fixture-only evidence, missing outcomes kept unknown. No claim of measured recall without actual reviewed observations. Owner authorized merge on green; release v1.10.0 metadata follows implementation.

## M12 — v2 release readiness

M11 merged per owner; v1.10.0 tagged. Final implementation milestone prepares an offline release evidence gate and handoff; v1.11.0 is not a claim of v2.0 readiness. Owner authorization permits merge on green, not invention of empirical evidence or deployment approval. Preserve all unresolved quality, security and operational risks.

- [ ] 12.01 Reconcile M1–M11 merged deliverables and remaining evidence gaps
- [ ] 12.02 Define code completion separately from v2 release readiness
- [ ] 12.03 Inventory required release evidence gates
- [ ] 12.04 Require exact candidate commit identity
- [ ] 12.05 Require matching version metadata and tag evidence
- [ ] 12.06 Require exact-commit CI and branch-flow evidence
- [ ] 12.07 Require release security and migration evidence
- [ ] 12.08 Require published release evidence
- [ ] 12.09 Require deployed candidate identity and smoke evidence
- [ ] 12.10 Require operational memory and source health evidence
- [ ] 12.11 Require reviewed holdout split and observation coverage
- [ ] 12.12 Require agreed quality thresholds and actual denominators
- [ ] 12.13 Require documented privacy and attribution review
- [ ] 12.14 Require explicit resolution or acceptance of deferred risks
- [ ] 12.15 Keep missing, failed and passed gates distinct
- [ ] 12.16 Produce bounded offline readiness report without production calls
- [ ] 12.17 Add regression fixtures and integrate existing CI
- [ ] 12.18 Document owner release procedure and final go/no-go criteria

Acceptance: offline fixtures, exact-head and combined dev CI, no inferred pass for missing evidence. v1.11.0 metadata follows implementation; v2.0 promotion requires the separately documented evidence gates. No new dependencies, spend, infrastructure or external retrieval.
