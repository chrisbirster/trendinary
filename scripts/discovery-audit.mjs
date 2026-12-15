// Offline 17.1. Never load journal records or infer a row from an aggregate.
const ratio = (numerator, denominator) => ({
  numerator, denominator, value: denominator > 0 ? numerator / denominator : null
})

export function checkpoint() {
  // Cumulative through Dec 13. Do not add the earlier checkpoint.
  const observations = 45, reportedAbsent = 40, unknownOutcome = 5
  const confirmedVisible = 0
  return {
    source: 'cea84ff10a48f60ac6b3d1034bac687bf14cde70/v2/backlog.jsonl#17.1',
    through: '2026-12-13', basis: 'reported aggregates',
    observations, reportedAbsent, unknownOutcome,
    reportedPresent: observations - reportedAbsent - unknownOutcome,
    // The criterion supplies no assessed count and no unique topic count.
    coverage: ratio(confirmedVisible, null),
    conditionalChartRecall: ratio(0, confirmedVisible),
    uniqueTopics: null
  }
}

const labels = ['positive', 'visible', 'detected', 'onChart', 'useful']
const fields = ['family', 'possibleAlias', 'observedAt', ...labels]
const timestamp = t => Number.isSafeInteger(t) && t >= 0
const token = id => typeof id === 'string' && /^fiction-[a-z0-9]{1,24}$/.test(id)

// One fictional comparison window. Family IDs represent exact, preassigned
// matches. Never pick the most favorable label among conflicting repeats.
export function auditFixture({ asOf, snapshotAt, complete, leads }) {
  if (!timestamp(asOf) || (snapshotAt !== null && (!timestamp(snapshotAt) || snapshotAt > asOf)) ||
      typeof complete !== 'boolean' || (complete && snapshotAt === null) ||
      !Array.isArray(leads) || leads.length > 500) throw Error('invalid comparison window')
  const families = new Map()
  const pending = new Set()
  for (const lead of leads) {
    if (!lead || !token(lead.family) || !timestamp(lead.observedAt) || lead.observedAt > asOf ||
        !fields.every(k => Object.hasOwn(lead, k)) || Object.keys(lead).length !== fields.length ||
        labels.some(k => !['yes', 'no', 'unknown'].includes(lead[k]))) throw Error('invalid fictional lead')
    const { family, possibleAlias } = lead
    if (possibleAlias !== null) {
      if (!token(possibleAlias) || possibleAlias === family) throw Error('invalid alias')
      pending.add(family)
      pending.add(possibleAlias)
    }
    const prior = families.get(family)
    if (prior && labels.some(k => lead[k] !== prior[k])) pending.add(family)
    if (!prior || lead.observedAt < prior.observedAt) families.set(family, lead)
  }

  const counts = Object.fromEntries(labels.map(k => [k, { yes: 0, no: 0, unknown: 0 }]))
  let adjudication = 0, eligible = 0, hits = 0
  for (const lead of families.values()) {
    if (pending.has(lead.family)) {
      adjudication++
      continue
    }
    const chart = complete && snapshotAt >= lead.observedAt ? lead.onChart : 'unknown'
    for (const key of labels) counts[key][key === 'onChart' ? chart : lead[key]]++
    if (lead.positive === 'yes' && lead.visible === 'yes' && chart !== 'unknown') {
      eligible++
      if (chart === 'yes') hits++
    }
  }
  return {
    basis: 'fictional', asOf, snapshotAt, complete, observations: leads.length,
    repeats: leads.length - families.size, familiesAwaitingReview: adjudication,
    resolvedFamilies: families.size - adjudication, counts,
    coverage: ratio(counts.visible.yes, counts.visible.yes + counts.visible.no),
    conditionalChartRecall: ratio(hits, eligible)
  }
}
