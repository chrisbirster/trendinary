import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'
import { sources, destinations, fixtureUseAllowed, fixtureObservation } from './source-ledger.mjs'

const read = path => readFileSync(new URL('../' + path, import.meta.url), 'utf8')
const byID = new Map(sources.map(s => [s.id, s]))
const cutoff = Date.parse('2026-06-12T00:03:00Z')

test('the offline inventory covers every Go registry ID, default RSS switch and interval', () => {
  assert.equal(byID.size, sources.length)
  const registry = read('internal/sourceregistry/registry.go')
  const entries = [...registry.matchAll(/\{ID: "([^"]+)", Name: .*?Kind: "(rss|api)", .*?Cadence: (?:(\d+) \* )?time\.(Minute|Hour), Enabled: (true|false)\}/g)]
  // Fail on catalog shape changes rather than dropping an unparsed record.
  assert.equal(entries.length, (registry.match(/\bID:/g) ?? []).length)
  assert.equal(entries.length, 63)
  assert.equal(entries.filter(m => m[2] === 'rss' && m[5] === 'true').length, 53)
  for (const [, id, kind, n, unit, enabled] of entries) {
    const row = byID.get(id)
    assert.ok(row, id)
    assert.equal(row.cadence, Number(n ?? 1) * (unit === 'Hour' ? 60 : 1) + 'm', id)
    if (kind === 'rss') assert.equal(row.registration, enabled === 'true' ? 'default' : 'disabled', id)
    else assert.equal(enabled, 'false', id)
  }
  const registered = new Set(entries.map(m => m[1]))
  assert.deepEqual(sources.filter(row => !registered.has(row.id)).map(row => row.id).sort(), [
    'bluesky-enrichment', 'bluesky-jetstream', 'custom-rss-*', 'github-api', 'hacker-news',
    'mastodon:*:links', 'mastodon:*:statuses', 'mastodon:*:tags', 'wikipedia'
  ])
})

test('runtime families cover fixed IDs, conditional adapters and registration templates', () => {
  const main = read('cmd/trendinary/main.go')
  const fixed = [...main.matchAll(/\bID:\s+"([^"]+)"/g)].map(m => m[1])
  assert.deepEqual(fixed.sort(), ['bluesky-jetstream', 'gdelt', 'github-api', 'hacker-news', 'newsdata-api', 'wikipedia', 'youtube-api'])
  for (const id of fixed) assert.ok(byID.has(id), id)
  assert.match(main, /sourceregistry\.EnabledRSS\(\)/)
  assert.match(main, /custom-rss-%d/)
  assert.match(main, /registerMastodonSources\(add\)/)
  assert.match(read('internal/scanner/v2.go'), /s\.bluesky\.Search\(/)
  assert.match(read('cmd/trendinary/gdelt_config.go'), /TRENDINARY_GDELT_ENABLED"\) == "1"/)
  assert.equal(byID.get('gdelt').registration, 'opt-in')
  for (const kind of ['Tags', 'Statuses', 'Links']) {
    assert.ok(read('cmd/trendinary/mastodon_sources.go').includes('mastodon.' + kind))
    assert.equal(byID.get('mastodon:*:' + kind.toLowerCase()).registration, 'optional')
  }
  assert.match(read('internal/ingest/mastodon/source.go'), /PollInterval\s+= 30 \* time\.Minute/)
  assert.equal(byID.get('google-trends-us').region, 'US')
  assert.equal(byID.get('newsdata-api').language, 'en')
  assert.equal(byID.get('wikipedia').timeBasis, 'previous UTC day')
})

const grant = {
  source: 'fixture-feed', fieldClass: 'fictional-observation', destination: 'headline',
  rights: 'approved', privacy: 'approved', reviewedAt: cutoff - 1, expiresAt: cutoff + 1
}
test('all actual sources remain unverified and every new use stays blocked', () => {
  for (const source of sources) {
    assert.equal(source.availability, 'unverified')
    for (const destination of destinations) {
      assert.equal(source.rights[destination], 'unknown')
      const forged = { ...grant, source: source.id, destination }
      assert.equal(fixtureUseAllowed(source.id, destination, grant.fieldClass, cutoff, forged), false)
    }
  }
})

test('fixture permission requires a matching field, destination, source, two reviews and valid interval', () => {
  const check = g => fixtureUseAllowed(grant.source, grant.destination, grant.fieldClass, cutoff, g)
  assert.equal(check(grant), true)
  assert.equal(check(null), false)
  for (const change of [
    { privacy: 'unknown' }, { rights: 'denied' }, { rights: 'unknown' }, { privacy: 'denied' },
    { source: 'fixture-stream' }, { destination: 'export' }, { fieldClass: 'private-label' },
    { expiresAt: cutoff }, { reviewedAt: cutoff + 1 }, { expiresAt: NaN }
  ]) assert.equal(check({ ...grant, ...change }), false)
  for (const field of ['credentials', 'private-post', 'handle', 'unknown', 'sensitive', 'minor']) {
    assert.equal(fixtureUseAllowed(grant.source, 'headline', field, cutoff, { ...grant, fieldClass: field }), false)
  }
  assert.equal(fixtureUseAllowed(grant.source, 'other', grant.fieldClass, cutoff, { ...grant, destination: 'other' }), false)
})

function sample(i) {
  return {
    source: i % 2 ? 'fixture-feed' : 'fixture-stream',
    content: 'sample-' + i, event: 'sample-' + i, revision: 1,
    publisher: 'sample-1', actor: i % 3 ? null : 'sample-1', root: null,
    url: 'https://example.invalid:443/books?id=' + i + '&utm_source=test#section',
    publishedAt: cutoff - 200_000 - i, observedAt: cutoff - 8_000, ingestedAt: cutoff - 100,
    activity: i
  }
}

test('30 fictional observations replay deterministically across a UTC day boundary', () => {
  const rows = Array.from({ length: 30 }, (_, i) => sample(i))
  const replay = input => input.map(r => fixtureObservation(r, cutoff))
  const result = replay(rows)
  assert.deepEqual(replay(structuredClone(rows).reverse()).reverse(), result)
  assert.equal(new Set(result.map(r => r.eventKey)).size, 30)
  assert.equal(result[0].activity, 0)
  assert.equal(result[0].timeComplete, true)
  assert.equal(result[0].publishedAt, Date.parse('2026-06-11T19:59:40-04:00'))
  assert.equal(result[0].observedAt, Date.parse('2026-06-12T00:02:52Z'))
  assert.equal(result[0].ingestedAt, cutoff - 100)
  assert.notEqual(result[0].actorKey, result[0].publisherKey)
  assert.equal(result[1].actorKey, null)
  assert.equal(result[0].rootKey, null)
  for (const field of ['publishedAt', 'observedAt', 'ingestedAt']) {
    const missing = fixtureObservation({ ...rows[0], [field]: null, activity: null }, cutoff)
    assert.equal(missing.timeComplete, false)
    assert.equal(missing[field], null)
    assert.equal(missing.activity, null)
  }
})

test('retry, edit, same-link and native identity have separate semantics', () => {
  const original = sample(0)
  const project = change => fixtureObservation({ ...original, ...change }, cutoff)
  const first = project({})
  const retry = project({ ingestedAt: cutoff })
  assert.equal(first.contentKey, retry.contentKey)
  assert.equal(first.eventKey, retry.eventKey)
  assert.equal(first.revisionKey, retry.revisionKey)
  const edit = project({ event: 'sample-9', revision: 2 })
  assert.equal(first.contentKey, edit.contentKey)
  assert.notEqual(first.revisionKey, edit.revisionKey)
  assert.notEqual(first.eventKey, edit.eventKey)
  assert.equal(first.comparisonURL, 'https://example.invalid/books?id=0')
  assert.notEqual(first.comparisonURL, project({ url: 'https://example.invalid/books?id=1' }).comparisonURL)
  assert.notEqual(first.contentKey, project({ source: 'fixture-feed' }).contentKey)
  assert.notEqual(first.contentKey, project({ content: 'sample-1' }).contentKey)
  assert.equal(first.contentKey, project({ content: 'sample-1', root: original.content }).rootKey)
})

test('future, out-of-order and late evidence cannot enter the earlier edition', () => {
  const row = sample(1)
  const late = { ...row, ingestedAt: cutoff + 1 }
  assert.throws(() => fixtureObservation(late, cutoff), /time/)
  assert.equal(fixtureObservation(late, cutoff + 1).publishedAt, row.publishedAt)
  for (const change of [
    { observedAt: cutoff - 300_000 }, { ingestedAt: NaN }, { publishedAt: 'yesterday' },
    { source: 'actual' }, { activity: -1 }, { raw: 'forbidden' }, { actor: 'missing' },
    { url: 'https://unrelated.invalid/' }, { url: 'https://example.invalid:8080/' },
    { url: 'https://unsafe@example.invalid/' }, { content: 'sample-' + '2'.repeat(50) }
  ]) assert.throws(() => fixtureObservation({ ...row, ...change }, cutoff), /fixture/)
})
