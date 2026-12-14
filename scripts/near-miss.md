# Would a topic just outside NOW be worth investigating?

Fictional offline rehearsal only. No qualifying real scans were found. The only
question is whether a social editor would spend ten minutes investigating a topic
for today's general consumer culture briefing. The comparison is with topics at
the bottom of the same completed NOW chart.

## Rule frozen before labels

Use a complete, successful ordinary scan with 20 published winners and at least
two confirmed eligible scored capacity exclusions. Preserve descending score and
ascending slug for ties as in internal/scanner/v2.go. Match the complete scored
roster to an independent commitment and check the actual publication list in
order. Before the chart fills, a failed snapshot is skipped and a later successful
row can backfill. After it fills only confirmed capacity reserves qualify. Reject
ambiguous processing states. Identity and scoring failures, never-scored items
and eligibility cuts are outside this roster. Their counts cannot be inferred.

Pair published rank 20 with the first reserve, rank 19 with the second. This
defines narrow by position, regardless of score distance. Do not use raw array
positions as ranks. No lifecycle filters, selection by interestingness, extra
scoring, substitutions or replacement scans. An unsafe or unavailable summary
consumes its slot. Reject mixed scans, duplicate identities within a scan,
duplicate selected summaries, stale or unverifiable provenance and missing
roster evidence. The fixture's explicit null is an attested unusable summary,
not permission to omit an evidence row.

The boundary, vocabulary, comparison and SHA-256 commitment are fixed in
near-miss.mjs. The digest binds the exact UTF-8 JSON.stringify output of the
entire two-scan fixture, including order, eligibility, cutoffs, publication,
outcomes and topic codes. It is a separately fixed test oracle, not proof of
external authenticity. Never derive a replacement pin from an incoming batch.
The offline shape follows the capture outcome vocabulary but omits PEEP and
actor windows irrelevant to this question. The capture adapter is not invoked.

## Rehearsal

From the repository root run Node 22.12+ in an isolated environment. Use
node --experimental-repl-await if needed on older versions. For a memory-only
exercise use NODE_REPL_HISTORY='' node and enter the following in one session.

~~~js
const { fictional } = await import('./scripts/near-miss.fixture.mjs')
const { prepare } = await import('./scripts/near-miss.mjs')
const session = prepare(JSON.stringify(fictional()))
console.log(JSON.stringify(session.cards))
~~~

Only the last line's output goes to the reviewer. Keep source, private closure,
fixture, tests, counts and report away from the reviewer. Cards have fresh random
IDs and a cryptographic shuffle across both scans. No raw input text is rendered.
Do not restart to get a different draw. Keep the same operator session until
labels are locked. Losing that session invalidates the exercise.

**Reviewer prompt.** Would you investigate this for today's consumer culture
briefing? Judge each card independently. Do not look up topics or guess rank.

- useful — name a specific audience, the activity and a plausible editorial
  action or verification step you would take today.
- no — clear enough to assess, but no practical briefing angle for that audience.
- unsure — an angle is plausible but the available context cannot justify a call.
- abstain — conflict, recognition, inability to assess or privacy concern.
  Stop on a disclosure. Never copy private details into the labels.

Return one object per card with exactly id and label. No notes. The operator calls
session.finish(JSON.stringify(labels)) once with the complete array in any order.
Missing, duplicate, foreign and invalid labels fail before joining. For a purely
synthetic mechanics check instead of reviewer responses, use the following.

~~~js
session.finish(JSON.stringify(session.cards.map(({id}) => ({id,label:'unsure'}))))
~~~

## Reading the report

For each side show selected, unusable, shown, unsure, abstain, and useful out of
decided (useful plus no). Zero decided means undefined. The primary descriptive
comparison uses only pairs with two decisive labels. Report reserve-only useful
and control-only useful over all decisive pairs, both, neither and unresolved
out of selected. Never treat missing labels as negatives. Show the number of
scans and omissions alongside results. Repeated scans are not independent trials.

For a future separately approved feasibility review, preselect ten ordinary
slots across morning, afternoon and evening over 2–3 days. Require at least six
qualifying distinct scans covering all three windows, ten decisive pairs and
no unresolved integrity or privacy issues. Below that report insufficient
evidence and counts only. These are proposed coverage floors, not statistical
power. If reserve-only cases recur across windows, investigate them in a larger
blinded study. If control-only cases dominate, keep the current boundary and
examine selection bias. Ties or extensive uncertainty cannot establish equality.
No ranking change follows. This design cannot measure recall, lead time or PEEP.

## Retained sample audit at b5d1b14

- docs/trend-journal/2026-12-05.json through 2026-12-11.json contain 35
  observations. December 5 has five unknown outcomes and no chart reference.
  The next six files have timestamp references and 30 reported absences.
  Neither identifies scored reserves or a joint roster. December 12 and 13
  files are absent on this branch. The template is empty.
- docs/v2/ground-truth/batch-001.json through batch-003.json have 23, 30
  and 50 labeled cultural examples. They lack scan order and finalization.
  No evidence URLs were opened or holdout labels reused.
- testdata/replay/detection-v2.json has five input signals only. The selection
  diagnostic counts stages. The shadow test constructs 21 candidates with one
  reserve. Capture tests repeat fictional topics. The Go bridge projects one
  generic craft description and takes its order from the emitted rows.
  None establishes a representative independent review roster.
- Published snapshots alone cannot identify the overflow or reconstruct
  eligibility, score order and failure attribution. No retained durable path
  is assumed. The new fixture alone exercises the protocol, below the real
  sample floor. Obtain separately authorized independent same-scan manifests,
  complete ordered eligible scored rows, exact published IDs, failure records,
  freshness and cutoff attestations, vetted distinct summaries and blinded
  labels before attempting a real comparison. Resolve private custody and
  deletion first. Do not activate capture or collect anything under this change.

## Files and verification

- scripts/near-miss.mjs implements validation, blinding and the single-use join.
- scripts/near-miss.fixture.mjs constructs two fictional scans.
- scripts/near-miss.test.mjs checks the frozen boundary, ties, tampering, blind
  output, one-to-one labeling and denominators.
- scripts/near-miss.md contains this protocol and audit.

Node v24.24.0 from the repository root:

~~~sh
node --test scripts/near-miss.test.mjs
node --test scripts/peep-capture.test.mjs scripts/peep-shadow.test.mjs scripts/selection-diagnostic.test.mjs
~~~

Five focused tests passed with no skips. The second command passed 68 tests
and skipped one scanner parity integration test. Go parity is unverified here.
The synthetic mixed-label test has 48 scored, 40 published, two failed snapshots
and six reserves. Eight positions selected, seven shown, one unusable. Two of
four pairs decisive, one win each, two unresolved. This tests bookkeeping only.
