// Fictional, one-topic rehearsal. No live adapter, classification or scoring.
import { fixtureObservation } from './source-ledger.mjs'

const fields = ['observation', 'noise', 'fingerprint', 'review']
const contributions = new Set(['original', 'adaptation', 'response'])
const reviews = new Set([...contributions, 'quotation', 'repost', 'syndication', 'unknown'])

function project(row, cutoff) {
  if (!row || Object.keys(row).length !== fields.length || !fields.every(k => Object.hasOwn(row, k)) ||
      !['keep', 'suppress', 'unknown'].includes(row.noise) || !reviews.has(row.review) ||
      !(row.fingerprint === null || (typeof row.fingerprint === 'string' && /^[a-f0-9]{64}$/.test(row.fingerprint)))) {
    throw new Error('invalid independence fixture')
  }
  return {
    ...fixtureObservation(row.observation, cutoff),
    noise: row.noise, fingerprint: row.fingerprint, review: row.review
  }
}

// Only a direct link to an explicit self-original can verify lineage. An
// absent, ambiguous, circular or later origin cannot be repaired from text.
function classify(item, origin) {
  if (item.noise === 'suppress') return 'suppressed'
  if (item.noise === 'unknown') return 'unknown-control'
  if (!item.timeComplete) return 'unknown-time'
  if (item.review === 'unknown') return 'unknown-review'
  if (!origin || origin.noise !== 'keep' || !origin.timeComplete ||
      origin.review !== 'original' || origin.rootKey !== origin.contentKey ||
      (item === origin) !== (item.review === 'original') ||
      origin.publishedAt > item.publishedAt) return 'unknown-root'
  return contributions.has(item.review) ? 'contribution' : 'reference'
}

export function fixtureIndependence(rows, cutoff) {
  if (!Array.isArray(rows) || rows.length < 1 || rows.length > 128) {
    throw new Error('invalid independence sample size')
  }
  const content = new Map()
  const events = new Set()
  const fingerprints = new Map()
  const control = { keep: 0, suppress: 0, unknown: 0, missingFingerprint: 0 }
  for (const row of rows) {
    const item = project(row, cutoff)
    if (content.has(item.contentKey) || events.has(item.eventKey)) {
      throw new Error('duplicate independence fixture')
    }
    content.set(item.contentKey, item)
    events.add(item.eventKey)
    control[item.noise]++
    if (item.noise !== 'keep') continue
    if (item.fingerprint === null) control.missingFingerprint++
    else fingerprints.set(item.fingerprint, (fingerprints.get(item.fingerprint) ?? 0) + 1)
  }

  const actors = new Set()
  const evidence = []
  let originals = 0, examples = 0, missingActors = 0, unresolved = 0
  for (const item of content.values()) {
    const origin = content.get(item.rootKey)
    const status = classify(item, origin)
    if (status.startsWith('unknown-')) unresolved++
    if (status === 'contribution') {
      examples++
      if (item.review === 'original') originals++
      if (item.actorKey === null) missingActors++
      else actors.add(item.actorKey)
    }
    evidence.push({
      citation: item.revisionKey,
      origin: status === 'contribution' || status === 'reference' ? origin.revisionKey : null,
      review: item.review,
      status,
      // A shared fingerprint is a comparison clue, never proof of a root.
      textMatch: item.noise !== 'keep' || item.fingerprint === null ? null :
        fingerprints.get(item.fingerprint) > 1
    })
  }
  evidence.sort((a, b) => a.citation < b.citation ? -1 : a.citation > b.citation ? 1 : 0)
  return {
    raw: rows.length,
    control: { ...control, observedFingerprints: fingerprints.size },
    confirmed: { originals, examples, sourceScopedActors: actors.size },
    independentActors: unresolved || missingActors ? null : actors.size,
    unresolved, missingActors, evidence
  }
}
