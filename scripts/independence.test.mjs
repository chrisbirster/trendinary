import assert from 'node:assert/strict'
import test from 'node:test'
import { fixtureObservation } from './source-ledger.mjs'
import { fixtureIndependence } from './independence.mjs'

const cutoff = Date.parse('2026-06-12T12:00:00Z')
function sample(i, review = 'original', changes = {}) {
  const id = 'sample-' + i
  return {
    observation: {
      source: 'fixture-stream', content: id, event: id, revision: 1,
      publisher: id, actor: id, root: review === 'original' ? id : 'sample-1',
      url: 'https://example.invalid/story?id=' + i,
      publishedAt: cutoff - 3000 + i, observedAt: cutoff - 200, ingestedAt: cutoff - 1,
      activity: null, ...changes
    },
    review, noise: 'keep', fingerprint: i.toString(16).padStart(64, '0')
  }
}
const run = rows => fixtureIndependence(rows, cutoff)
const cite = row => fixtureObservation(row.observation, cutoff).revisionKey

test('one original and 100 mirrored publisher copies retain every citation and one contributor', () => {
  const first = sample(1)
  const copies = Array.from({ length: 100 }, (_, i) => ({
    ...sample(i + 2, i % 2 ? 'syndication' : 'repost'), fingerprint: first.fingerprint
  }))
  const rows = [first, ...copies]
  const result = run(rows)
  assert.equal(result.raw, 101)
  assert.equal(result.control.observedFingerprints, 1)
  assert.deepEqual(result.confirmed, { originals: 1, examples: 1, sourceScopedActors: 1 })
  assert.equal(result.independentActors, 1)
  assert.deepEqual(result.evidence.map(r => r.citation), rows.map(cite).sort())
  assert.ok(result.evidence.every(r => r.origin === cite(first) && r.textMatch))
  assert.equal(result.evidence.filter(r => r.status === 'reference').length, 100)
  assert.deepEqual(run(rows.toReversed()), result)
})

test('quotation is a reference, adaptations and independent responses have separate evidence', () => {
  const rows = [sample(1), sample(2, 'quotation'), sample(3, 'adaptation'),
    sample(4, 'response'), sample(5, 'response', { actor: 'sample-4' })]
  const result = run(rows)
  assert.deepEqual(result.confirmed, { originals: 1, examples: 4, sourceScopedActors: 3 })
  assert.equal(result.independentActors, 3)
  assert.equal(result.evidence.find(r => r.citation === cite(rows[1])).status, 'reference')
  for (const row of rows.slice(2)) {
    assert.equal(result.evidence.find(r => r.citation === cite(row)).status, 'contribution')
  }
  assert.doesNotMatch(JSON.stringify(result), /sample-|example\.invalid|actorKey|publisherKey/)
})

test('similar headlines without verified lineage cannot merge originals or certify a copy', () => {
  const first = sample(1)
  const second = { ...sample(2), fingerprint: first.fingerprint }
  const possibleCopy = { ...sample(3, 'unknown', { root: null }), fingerprint: first.fingerprint }
  const result = run([first, second, possibleCopy])
  assert.equal(result.confirmed.originals, 2)
  assert.equal(result.control.observedFingerprints, 1)
  assert.equal(result.independentActors, null)
  assert.equal(result.unresolved, 1)
  const unclear = result.evidence.find(r => r.citation === cite(possibleCopy))
  assert.equal(unclear.origin, null)
  assert.equal(unclear.textMatch, true)
})

test('source-scoped actor and root IDs do not imply cross-platform identity', () => {
  const a = sample(1)
  const b = sample(1, 'original', { source: 'fixture-feed' })
  assert.equal(run([a, b]).independentActors, 2)
  const response = sample(2, 'response', { source: 'fixture-feed' })
  assert.equal(run([a, response]).independentActors, null)
  assert.equal(run([a, b, response]).independentActors, 3)
})

test('unknown identity never substitutes a publisher or a content ID', () => {
  const result = run([sample(1), sample(2, 'adaptation', { actor: null })])
  assert.equal(result.missingActors, 1)
  assert.equal(result.confirmed.sourceScopedActors, 1)
  assert.equal(result.independentActors, null)
  assert.equal(run([sample(1), sample(2, 'repost', { actor: null })]).independentActors, 1)
})

test('unresolvable roots, missing clocks and unknown controls prevent a complete count', () => {
  for (const rows of [
    [sample(1, 'original', { root: null })],
    [sample(1), sample(2, 'syndication', { root: 'sample-3' })],
    [sample(1), sample(2, 'response', { publishedAt: cutoff - 4000 })],
    [sample(1, 'repost', { root: 'sample-2' }), sample(2, 'repost')],
    [sample(1), sample(2, 'adaptation', { observedAt: null })],
    [{ ...sample(1), noise: 'unknown' }],
    [{ ...sample(1), noise: 'suppress' }, sample(2, 'repost')]
  ]) {
    const result = run(rows)
    assert.equal(result.independentActors, null)
    assert.ok(result.unresolved > 0)
  }
})

test('suppression retains citation and missing fingerprints stay unknown', () => {
  const result = run([{ ...sample(1), fingerprint: null }, { ...sample(2), noise: 'suppress' }])
  assert.equal(result.raw, 2)
  assert.equal(result.independentActors, 1)
  assert.equal(result.control.suppress, 1)
  assert.equal(result.control.missingFingerprint, 1)
  assert.equal(result.evidence.length, 2)
  assert.ok(result.evidence.every(r => r.textMatch === null))
})

test('reject malformed, duplicate, over-budget or future inputs without partial evidence', () => {
  const max = Array.from({ length: 128 }, (_, i) => sample(i + 1))
  assert.equal(run(max).independentActors, 128)
  for (const rows of [
    [], [...max, sample(129)], [sample(1), sample(1, 'original', { event: 'sample-9' })],
    [sample(1), sample(2, 'original', { event: 'sample-1' })],
    [sample(1, 'guess')], [sample(1, 'original', { ingestedAt: cutoff + 1 })],
    [{ ...sample(1), rawPost: 'excluded' }], [{ ...sample(1), noise: 'invalid' }],
    [{ ...sample(1), fingerprint: 'text' }]
  ]) assert.throws(() => run(rows), /fixture|duplicate|sample size/)
})
