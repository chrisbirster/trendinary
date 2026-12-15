// Offline exercises only. All records, tenants, clocks and artifact pairs are
// defined here. No handlers, user inputs, network, storage, timers or delivery.
const minute = 60_000
const cutoff = Date.UTC(2026, 5, 12, 9)
const published = cutoff + 1000
const resources = new Map([
  ['/api/v1/trends', 'chart'],
  ['/api/v1/trends/paper-kites', 'detail']
])
const tenants = ['indigo', 'amber']
const corrections = new Set(['timing', 'attribution', 'merged-topics', 'disputed-claim'])
const removals = new Set(['uncertain-identity', 'sensitive-rumor', 'minor', 'permission-withdrawn',
  'source-withdrawn', 'duplicate'])
const emergency = new Set(['uncertain-identity', 'sensitive-rumor', 'minor'])
const original = 'A shop announced a kite workshop on Saturday.'
const amended = {
  timing:'The shop moved its kite workshop to Sunday.',
  attribution:'A library organized the workshop. The shop provided space.',
  'merged-topics':'The kite workshop and the Sunday folding class are separate events.',
  'disputed-claim':'The shop posted an invitation. Attendance is unknown.'
}
const replacement = 'A reviewed replacement notice confirms a paper-folding session.'

function exact(value, fields) {
  return value !== null && typeof value === 'object' && Object.getPrototypeOf(value) === Object.prototype &&
    Reflect.ownKeys(value).length === fields.length &&
    fields.every(k => Object.hasOwn(value, k) && Object.hasOwn(Object.getOwnPropertyDescriptor(value, k), 'value'))
}

// Fixed fictional host, two keys total. Reject cookies, auth, query strings,
// tenant context and any extra fields on either side of the shared boundary.
export function sharedKey(request) {
  if (!exact(request, ['method', 'path', 'headers']) || request.method !== 'GET' ||
      !exact(request.headers, [])) return null
  return resources.get(request.path) ?? null
}

function cacheable(response) {
  return exact(response, ['status', 'headers']) && response.status === 200 &&
    exact(response.headers, ['content-type', 'cache-control']) &&
    response.headers['content-type'] === 'application/json' &&
    response.headers['cache-control'] === 'public, max-age=15'
}

export function safetyDrill() {
  let now = published, revision = 0, evidenceVersion = 0, state = 'visible', pending = null
  const audit = [], cache = new Map(), fills = new Map(), briefs = new Map(), alerts = new Map()
  let chart, detail

  function apply(next, note) {
    state = next
    revision++
    // No completed or outstanding cache entry can cross this revision.
    cache.clear()
    fills.clear()
    briefs.clear()
    alerts.clear()
    chart = detail = null
    if (state !== 'visible') return
    evidenceVersion++
    const item = Object.freeze({generation:'fiction-09', cutoff, published, revision, evidenceVersion, note})
    chart = Object.freeze([item])
    detail = item
    for (const tenant of tenants) {
      briefs.set(tenant, Object.freeze({tenant, topic:item}))
      if (now < published + 15_000) alerts.set(tenant, Object.freeze({tenant, topic:item}))
    }
  }
  apply('visible', original)

  function report(reason) {
    const appeal = reason === 'appeal'
    if (pending || audit.length >= 32 || (appeal ? state !== 'removed' :
      state !== 'visible' || (!corrections.has(reason) && !removals.has(reason)))) {
      throw Error('invalid fixture report')
    }
    pending = Object.freeze({
      reason, owner:appeal ? 'appeals editor' : emergency.has(reason) ? 'safety editor' : 'duty editor',
      dueBy:now + (emergency.has(reason) ? 15 : 240) * minute
    })
    apply('held')
    return pending
  }

  function review(ticket, owner, action) {
    if (!pending || ticket !== pending || owner !== pending.owner) throw Error('invalid fixture assignment')
    const {reason} = pending
    const allowed = reason === 'appeal' ? ['restore', 'uphold'] :
      corrections.has(reason) ? ['correct', 'remove'] : ['remove']
    if (!allowed.includes(action)) throw Error('invalid fixture action')
    if (action === 'restore') apply('visible', replacement)
    else if (action === 'correct') apply('visible', amended[reason])
    else apply('removed')
    audit.push(Object.freeze({reason, action}))
    pending = null
  }

  // Captures the issued public projection. Never cache a caller-supplied body.
  function startFill(request) {
    const key = sharedKey(request)
    const ticket = Symbol()
    const body = key === 'chart' ? chart : detail
    if (key && body) fills.set(key, ticket)
    return response => {
      if (!key || fills.get(key) !== ticket) return false
      fills.delete(key)
      if (sharedKey(request) !== key || !cacheable(response)) {
        cache.delete(key)
        return false
      }
      if (now >= published + 15_000) return false
      cache.set(key, body)
      return true
    }
  }

  function read(request, timeout = false) {
    const body = cache.get(sharedKey(request))
    const age = now - published
    if (!body || age >= 45_000 || (age >= 15_000 && !timeout)) return null
    return {state:age >= 15_000 ? 'stale' : 'current', body}
  }

  return {
    report, review, startFill, read, queue:() => pending, audit:() => audit.slice(),
    chart:() => chart, detail:() => detail,
    brief:tenant => briefs.get(tenant) ?? null,
    alert:tenant => now < published + 15_000 ? alerts.get(tenant) ?? null : null,
    canDeliver:(tenant, receipt) => now < published + 15_000 && alerts.has(tenant) && alerts.get(tenant) === receipt,
    advance(ms) {
      if (!Number.isSafeInteger(ms) || ms < 0 || ms > 24 * 60 * minute) throw Error('invalid fixture clock')
      now += ms
    }
  }
}

// In-process, reversible Worker/Fly pair. This models only the decision to
// promote and roll back. No deployment or database is involved.
const pairs = {
  stable: {worker:'edge-1', fly:'go-1', schema:1, reads:[1, 2]},
  additive: {worker:'edge-2', fly:'go-2', schema:2, reads:[1, 2]},
  breaking: {worker:'edge-3', fly:'go-3', schema:3, reads:[3]}
}
export function rollbackDrill(source) {
  let active = pairs.stable, schema = active.schema, reference, started
  function probe(pair) {
    const row = source.detail()
    if (!row || !pair.reads.includes(schema) || source.chart()?.[0] !== row) throw Error('incompatible edition')
    return JSON.stringify(row)
  }
  function checkPrevious() {
    if (active !== pairs.stable) throw Error('unexpected active pair')
    reference = probe(active)
  }
  function promote(name, at) {
    const next = Object.hasOwn(pairs, name) && pairs[name]
    if (!Number.isSafeInteger(at) || at < 0 || !next || active !== pairs.stable ||
        next === active || reference !== probe(active) || !active.reads.includes(next.schema) ||
        !next.reads.includes(schema) || reference !== probe(next)) throw Error('unverified or incompatible pair')
    schema = next.schema
    active = next
    started = at
  }
  function restore(at) {
    if (active !== pairs.additive || !Number.isSafeInteger(at) || at < started) throw Error('invalid rollback')
    // Never roll back the moderation revision or restore a removed story.
    const stable = pairs.stable
    if (probe(stable) !== reference) throw Error('changed edition')
    active = stable
    reference = undefined
    const elapsedMs = at - started
    return {elapsedMs, withinTarget:elapsedMs <= 15 * minute}
  }
  return {checkPrevious, promote, restore, current:() => ({worker:active.worker, fly:active.fly, schema})}
}
