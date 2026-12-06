# Trendinary v2 roadmap

Approved scope: M1 only, then a separate Google Trends zero-signal investigation/fix, then milestone-by-milestone decisions based on evidence. 12 milestones × 18 tasks = 216 planned tasks. The exact previous M2–M12 titles and M1.12–1.18 wording were not recoverable; the following is a provisional reconstruction, not a claim of prior approval. Do not start later milestones without the owner/data gate. No paid APIs, new infrastructure or dependencies. Small PRs to dev, merge only on green; owner releases and verifies. Keep the 30-day journal separate.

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

Each later milestone reserves 18 tasks; detailed tasks are intentionally not authorized or represented as recovered backlog. Expand the next milestone after M1 and the Google Trends fix.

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
