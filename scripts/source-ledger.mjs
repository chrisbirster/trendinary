// Offline proposal for new uses only. This module has no scanner call site.
import { createHash } from 'node:crypto'

export const destinations = Object.freeze([
  'fetch', 'store', 'headline', 'quotation', 'media', 'embedding',
  'model', 'archive', 'export', 'resale'
])

const unknownRights = Object.freeze(Object.fromEntries(destinations.map(d => [d, 'unknown'])))

// IDs with * are templates for configured sources. Cadence is scheduling
// metadata, never evidence that a poll ran or that its contents are current.
const inventory = []
function register(ids, family, registration, cadence, evidence, timeBasis, language = 'unknown', region = 'unknown') {
  for (const id of ids.split(' ')) {
    inventory.push(Object.freeze({
      id, family, registration, cadence, evidence, timeBasis, language, region,
      availability: 'unverified', rights: unknownRights
    }))
  }
}

register('hacker-news', 'hacker-news', 'default', 'scan (2m)', 'stories', 'item time')
register('bluesky-jetstream', 'bluesky', 'default', 'stream', 'post text', 'post created time')
register('bluesky-enrichment', 'bluesky', 'conditional', 'eligible scan', 'search and hydration', 'post creation if present')
register('github-api', 'github', 'default', '15m', 'repository activity', 'repository creation')
register('wikipedia', 'wikipedia', 'default', '360m', 'pageviews', 'previous UTC day', 'en')
register('mastodon:*:statuses', 'mastodon', 'optional', '30m', 'public status text', 'status creation')
register('mastodon:*:links mastodon:*:tags', 'mastodon', 'optional', '30m', 'aggregate popularity', 'history day')
register('custom-rss-*', 'rss', 'optional', '30m', 'configured feed metadata', 'feed date if present')

register('gdelt', 'gdelt', 'opt-in', '10m', 'article matches', 'provider seen date')
register('newsdata-api', 'newsdata', 'optional', '120m', 'news metadata', 'item publication', 'en')
register('youtube-api', 'youtube', 'optional', '60m', 'popular video metadata, category 28', 'video publication', 'unknown', 'US default')
register('ap-media-api', 'ap', 'disabled', '60m', 'no active adapter', 'unknown')
register('google-trends-api', 'google-trends', 'disabled', '60m', 'no active adapter', 'unknown')
register('google-trends-us', 'google-trends', 'default', '15m', 'search interest', 'feed publication', 'unknown', 'US')
register('global-voices', 'global-voices', 'default', '60m', 'headline metadata', 'feed publication')

function rss(cadence, ids, registration = 'default') {
  register(ids, 'rss', registration, cadence, 'publisher metadata', 'feed publication or update if present')
}
rss('15m', 'abc-top')
rss('20m', 'wired-top wired-ai wired-security ars-all abc-us abc-international abc-politics techcrunch bleepingcomputer')
rss('30m', 'wired-business wired-culture wired-science ars-tech ars-policy ars-science abc-business abc-technology abc-health')
rss('30m', 'cisa-news cisa-advisories aws-news github-blog cloudflare-blog krebs')
rss('45m', 'wired-gear wired-ideas ars-gadgets ars-apple ars-gaming aws-security')
rss('60m', 'wired-backchannel wired-guides ars-features ars-cars nist-news nist-cyber nist-it cisa-blog aws-architecture mozilla-blog mozilla-hacks')
rss('60m', 'go-blog node-blog typescript-blog swift-blog vercel-blog supabase-blog stripe-blog google-developers')
rss('120m', 'jpl-cneos')
rss('20m', 'abc-most-read', 'disabled')
rss('60m', 'abc-entertainment abc-gma jpl-news deno-blog', 'disabled')

export const sources = Object.freeze(inventory)

const fixtureSources = new Set(['fixture-feed', 'fixture-stream'])
const epoch = ms => Number.isSafeInteger(ms) && ms >= 0 && ms <= 8_640_000_000_000_000

// Positive examples are limited to a fictional observation class. Neither a
// policy label nor a synthetic approval can unlock an actual source.
export function fixtureUseAllowed(source, destination, fieldClass, at, grant) {
  return fixtureSources.has(source) && destinations.includes(destination) &&
    fieldClass === 'fictional-observation' && epoch(at) &&
    grant?.source === source && grant.destination === destination && grant.fieldClass === fieldClass &&
    grant.rights === 'approved' && grant.privacy === 'approved' &&
    epoch(grant.reviewedAt) && epoch(grant.expiresAt) && grant.reviewedAt <= at && at < grant.expiresAt
}

const fields = [
  'source', 'content', 'publisher', 'actor', 'root', 'event', 'revision',
  'url', 'publishedAt', 'observedAt', 'ingestedAt', 'activity'
]
const token = value => typeof value === 'string' && /^sample-[0-9]{1,5}$/.test(value)
const key = (...parts) => createHash('sha256').update(JSON.stringify(parts)).digest('hex')

// Comparison only. The native content ID remains authoritative. Restrict input
// to the fictional host, discard tracking keys and preserve semantic query order.
function comparisonURL(raw) {
  if (typeof raw !== 'string' || raw.length > 256 ||
      !/^https?:\/\/example\.invalid(?::(?:80|443))?\/[a-zA-Z0-9/?=&#_-]*$/.test(raw)) {
    throw new Error('invalid fixture URL')
  }
  const url = new URL(raw)
  if (url.port) throw new Error('invalid fixture port')
  url.hash = ''
  for (const name of [...url.searchParams.keys()]) {
    if (name.startsWith('utm_')) url.searchParams.delete(name)
  }
  return url.href
}

// Times are integer UTC milliseconds or explicit null. No date parsing, current
// clock, event-time repair or implicit zero is allowed in this fixture.
export function fixtureObservation(row, cutoff) {
  if (!row || Object.keys(row).length !== fields.length || !fields.every(k => Object.hasOwn(row, k)) ||
      !fixtureSources.has(row.source) || !token(row.content) || !token(row.event) ||
      ![row.publisher, row.actor, row.root].every(v => v === null || token(v)) ||
      !Number.isSafeInteger(row.revision) || row.revision < 1 ||
      !(row.activity === null || (Number.isSafeInteger(row.activity) && row.activity >= 0))) {
    throw new Error('invalid fixture observation')
  }
  const times = [row.publishedAt, row.observedAt, row.ingestedAt].filter(t => t !== null)
  if (!epoch(cutoff) || times.some((t, i) => !epoch(t) || t > cutoff || (i > 0 && t < times[i - 1]))) {
    throw new Error('invalid fixture time')
  }

  return {
    source: row.source,
    contentKey: key(row.source, 'content', row.content),
    eventKey: key(row.source, 'event', row.event),
    revisionKey: key(row.source, 'content', row.content, row.revision),
    publisherKey: row.publisher === null ? null : key(row.source, 'publisher', row.publisher),
    actorKey: row.actor === null ? null : key(row.source, 'actor', row.actor),
    rootKey: row.root === null ? null : key(row.source, 'content', row.root),
    comparisonURL: comparisonURL(row.url),
    publishedAt: row.publishedAt, observedAt: row.observedAt, ingestedAt: row.ingestedAt,
    timeComplete: times.length === 3, activity: row.activity
  }
}
