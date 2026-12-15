// Test-only publication model. It accepts a disposable fixture connection,
// never a path, connection string, production packet or notification client.
import { createHash } from 'node:crypto'

const minute = 60_000
export const bounds = Object.freeze({
  lease: 5_000, bytes: 128 * 1024, rows: 20,
  notes: 10 * minute, fresh: 15 * minute, display: 60 * minute
})
const timestamp = t => Number.isSafeInteger(t) && t > 0 && t < 8.64e15
const hash = bytes => createHash('sha256').update(bytes).digest('hex')
const unavailable = () => ({state:'unavailable', snapshot:null, canAlert:false})

// Closed fixture vocabulary. Reconstruct the expected bytes on every read.
// A no-shortlist attempt never supplies a packet, even an empty one.
export function sample({slot, token}, count, published) {
  if (!Number.isInteger(count) || count < 0 || count > bounds.rows) throw Error('fixture row count')
  const generation = 'fictional-' + slot + '-' + token
  return JSON.stringify({
    schema: 'recovery-fixture-1', generation, cutoff: slot, published, complete: true,
    zeroEligible: count === 0,
    coverage: ['notes','counts'].map(source => ({source, through: slot, polled: slot, generation})),
    rows: Array.from({length:count}, (_, i) => ({
      rank: i + 1, topic: 'example-' + (i+1), generation, score: 95 - i,
      evidence: 'note-' + (i+1), reason: 'Fictional event ' + (i+1)
    }))
  })
}

function decode(bytes, lease, published) {
  if (typeof bytes !== 'string' || Buffer.byteLength(bytes) > bounds.bytes ||
      !timestamp(lease.slot) || !Number.isSafeInteger(lease.token) || lease.token < 1 ||
      !timestamp(published) || published < lease.slot || published - lease.slot > bounds.notes) return null
  let p
  try { p = JSON.parse(bytes) } catch { return null }
  if (!Array.isArray(p?.rows) || p.rows.length > bounds.rows) return null
  return bytes === sample(lease, p.rows.length, published) ? p : null
}

function transaction(db, begin, job) {
  db.exec(begin)
  try {
    const result = job()
    db.exec('COMMIT')
    return result
  } catch (error) {
    if (db.isTransaction) db.exec('ROLLBACK')
    throw error
  }
}

const write = (db, job) => transaction(db, 'BEGIN IMMEDIATE', job)
const control = db => db.prepare('SELECT * FROM demo_control WHERE id=1').get()

// Only a successful reservation advances the writer token. A process lost
// before commit leaves a pending attempt, never a new publication time.
export function reserve(db, owner, slot, now) {
  if (!['a','b'].includes(owner) || !timestamp(slot) || !timestamp(now) ||
      slot > now || now - slot > bounds.notes) return null
  return write(db, () => {
    const prior = control(db)
    if (prior.attempted > now || slot < prior.slot ||
        (prior.phase === 'pending' && now < prior.attempted + bounds.lease) ||
        db.prepare('SELECT 1 FROM demo_snapshot WHERE slot >= ? OR published > ?').get(slot, now)) return null
    const row = db.prepare(`UPDATE demo_control SET owner=?, slot=?, attempted=?,
        token=token+1, phase='pending' WHERE id=1 RETURNING owner, slot, token`).get(owner, slot, now)
    return Object.freeze({...row})
  })
}

export function finish(db, lease, bytes, now, checkpoint = () => {}) {
  const outcome = write(db, () => {
    const c = control(db)
    if (!lease || c.phase !== 'pending' || c.token !== lease.token || c.owner !== lease.owner ||
        c.slot !== lease.slot || !timestamp(now) || now < c.attempted ||
        now >= c.attempted + bounds.lease) return 'fenced'
    const p = decode(bytes, lease, now)
    if (!p) {
      db.exec("UPDATE demo_control SET phase='failed' WHERE id=1")
      return 'rejected'
    }
    db.exec('DELETE FROM demo_chart')
    const insert = db.prepare('INSERT INTO demo_chart(rank, body) VALUES(?,?)')
    for (const row of p.rows) insert.run(row.rank, JSON.stringify(row))
    checkpoint('rows-written')
    db.prepare(`INSERT OR REPLACE INTO demo_snapshot(id,slot,token,published,bytes,digest,notice)
                VALUES(1,?,?,?,?,?,0)`).run(c.slot, c.token, now, bytes, hash(bytes))
    db.exec("UPDATE demo_control SET phase='published' WHERE id=1")
    checkpoint('before-commit')
    return 'published'
  })
  // No cache exists in this harness. This hook is before any reader refresh.
  if (outcome === 'published') checkpoint('after-commit')
  return outcome
}

function readCommitted(db, now) {
  const s = db.prepare('SELECT * FROM demo_snapshot WHERE id=1').get()
  const c = control(db)
  if (!s || !c || !timestamp(now) || now < s.published || now < c.attempted ||
      now - s.slot > bounds.display || s.digest !== hash(s.bytes)) return unavailable()
  const snapshot = decode(s.bytes, s, s.published)
  if (!snapshot || c.token < s.token || c.slot < s.slot ||
      (c.phase === 'published' && (c.slot !== s.slot || c.token !== s.token))) return unavailable()
  const rows = db.prepare('SELECT rank,body FROM demo_chart ORDER BY rank LIMIT 21').all()
  if (rows.length !== snapshot.rows.length || rows.some((row, i) =>
    row.rank !== i+1 || row.body !== JSON.stringify(snapshot.rows[i]))) return unavailable()
  const age = now - s.slot
  const state = age > bounds.fresh ? 'stale'
    : c.phase !== 'published' || age > bounds.notes ? 'degraded'
    : snapshot.zeroEligible ? 'quiet' : 'current'
  return {state, snapshot, digest:s.digest, attempted:c.attempted,
    canAlert:state === 'current' && s.notice === 0}
}

export function read(db, now) {
  try { return transaction(db, 'BEGIN', () => readCommitted(db, now)) }
  catch (error) {
    if (error.code === 'ERR_SQLITE_ERROR') return unavailable()
    throw error
  }
}

// Simulate one reservation per generation. No outbox, transport or send.
export function claimNotice(db, generation, now) {
  return write(db, () => {
    const view = readCommitted(db, now)
    if (!view.canAlert || view.snapshot.generation !== generation) return false
    return db.prepare('UPDATE demo_snapshot SET notice=1 WHERE id=1 AND notice=0').run().changes === 1
  })
}
