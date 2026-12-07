# M12 — Release readiness and handoff

## Implementation train versus product acceptance

Owner reports M1–M11 merged and v1.10.0 tagged. M12 prepares the final incremental release v1.11.0; this is not v2.0 or a claim of verified cultural trend detection. No production queries or external evidence retrieval were performed here.

| Milestone | Implementation reference | Remaining empirical evidence |
|---|---|---|
| M1 | ../ground-truth/baseline.md | reviewed labels, frozen holdout, agreed sample sizes |
| M2 | ../m2/observability.md | source availability and Google Trends recovery |
| M3 | ../m3/identity.md | live duplicate and collision rates |
| M4 | ../m4/extraction.md | textual recall and unsupported media |
| M5 | ../m5/clustering.md | measured merge/split quality |
| M6 | ../m6/participation.md | population coverage and independence |
| M7 | ../m7/ranking.md | held-out relevance and recall |
| M8 | ../m8/lifecycle.md | transition accuracy |
| M9 | ../m9/explanation.md | explanation usefulness and evidence truth |
| M10 | ../m10/surfaces.md | usability and alert effectiveness |
| M11 | ../m11/evaluation.md | operational reliability and security review |

The 103 retained labels (72 positive, 31 negative, zero non-trend) are not observed detections. The evaluation split and thresholds remain proposed; no historical observability or measured recall is inferred. Edge abuse controls remain deferred; inspect open risks and document explicit acceptance or resolution. No increase to the existing 256 MiB machine budget or 192 MiB Go memory limit; obtain actual memory evidence separately. Do not enable archive replay.

## Offline evidence gate

Run `node scripts/release-readiness.mjs /path/to/local-evidence.json`. Supply candidate with version and exact 40-character commit, as_of in UTC ISO format, and evidence array. Each evidence row has gate, status (pass/fail/unknown), commit, observed_at (UTC ISO), evidence_ref (bounded sanitized local reference). Omit unknown rows if no reference exists. References must not contain credentials or private content. No evidence is fetched or verified; this is a structured operator attestation checklist. All claims must refer to the candidate commit, including quality evidence collected against that candidate.

| Gate | Evidence required |
|---|---|
| metadata | VERSION, package.json, lock root and changelog match intended tag |
| exact_head_ci | green checks at exact merged dev commit |
| branch_flow | exact candidate branch/tag reachability verification |
| security | existing security and supply-chain gates |
| migration_plan | reviewed read-only plan and compatibility |
| published_release | matching tag and published release |
| deployment_identity | authorized deployment reports expected release and commit |
| production_smoke | existing full public smoke suite, expected release and commit |
| memory_budget | observed peak and sustained memory, no OOM/restarts, representative workload |
| source_health | actual observed source health, unresolved zero-signal/coverage issues recorded |
| holdout_split | reviewed frozen topic-group split and observation window |
| quality_thresholds | agreed thresholds and minimum denominators |
| quality_evaluation | actual reviewed outcomes and denominators, targets met; M11 evaluator plus classification, relevance and lag review |
| privacy_attribution | reviewed data retention, permissions, sources and attribution |
| deferred_risks | documented risk disposition including edge controls and unresolved coverage |

Exit 0 means every gate was reported passed and evidence is reviewable; exit 2 means incomplete or blocked; exit 1 means invalid input. Never treat reviewable as automatic authorization or independently verified readiness. Missing gates are unknown. No actual readiness manifest is committed. Synthetic fixtures verify checklist behavior only. Actual evidence must be reviewed, including consistency of the claimed version with the referenced commit and relevance of each reference.

## Release sequence

Follow ../../release-process.md: merge roadmap and implementation on green, merge v1.11.0 metadata PR, verify combined dev CI at exact commit, then owner tags that commit. Do not tag the pre-merge commit or move a published tag. Owner handles publishing/deploy authorization and smoke. A later v2.0 candidate needs its own exact commit evidence and reviewed go/no-go; no automatic major release. Continue separate 30-day journal without treating missing observations as failures.

Tasks 12.01–12.03: reconciliation and gate inventory; 12.04–12.14: candidate-specific gate evidence contract; 12.15–12.17: bounded offline report and CI fixtures; 12.18: this handoff. Unknowns: actual gate results, operational security, coverage, memory, quality and usability. No new dependencies, infrastructure, spend or production data.
