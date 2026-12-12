// Offline only. No scanner, route, persistence, clock or I/O dependencies.
import { createHmac } from 'node:crypto';

// internal/engine/calibration.go emits these canonical Trend.Status values.
// Chart movement (NEW/RE) and PEEP eligibility are separate concerns.
const lifecycles = new Set(['BREAKING', 'EMERGING', 'RESURFACING', 'PEAKING', 'COOLING', 'RISING']);
const topics = new Map([
  ['paper', 'A paper craft challenge'],
  ['lights', 'A community lantern event'],
  ['rhythm', 'A group rhythm exercise'],
]);
const check = ok => { if (!ok) throw new Error('invalid or over-budget capture'); };
const integer = (n, min, max) => Number.isSafeInteger(n) && n >= min && n <= max;
const token = s => typeof s === 'string' && /^[a-z0-9-]{1,48}$/.test(s);
// Keep the original fictional tokens and accept history.newEntityID exactly.
const candidateId = s => token(s) || (typeof s === 'string' && /^tr_[0-9a-f]{16}$/.test(s));
function list(a, n) {
  if (!Array.isArray(a) || Object.getPrototypeOf(a) !== Array.prototype ||
      a.length !== n || Reflect.ownKeys(a).length !== n + 1) return false;
  for (let i = 0; i < n; i++) {
    const d = Object.getOwnPropertyDescriptor(a, i);
    if (!d?.enumerable || !('value' in d)) return false;
  }
  return true;
}
function fields(o, names) {
  check(o && typeof o === 'object' && Object.getPrototypeOf(o) === Object.prototype);
  const keys = names.split(' ');
  check(Reflect.ownKeys(o).length === keys.length &&
    keys.every(k => Object.hasOwn(o, k) && Object.getOwnPropertyDescriptor(o, k).enumerable &&
      'value' in Object.getOwnPropertyDescriptor(o, k)));
}

// Windows are (cutoff-1200, cutoff-600] and (cutoff-600, cutoff], in seconds.
// Input counts are distinct actors and platforms on deduplicated originals.
// A stale observation is a valid negative. Stale computation is invalid.
function evidence(e, generation, cutoff) {
  fields(e, 'generation cutoff complete start split prior recent platforms newest');
  check(e.generation === generation && e.cutoff === cutoff && e.complete === true &&
    e.start === cutoff - 1200 && e.split === cutoff - 600);
  for (const n of [e.prior, e.recent, e.platforms]) check(integer(n, 0, 250));
  check(e.recent === 0 ? e.platforms === 0 && e.newest === null :
    e.platforms > 0 && integer(e.newest, e.split + 1, cutoff));
  return { ...e };
}

function capture(batch, pin) {
  fields(pin, 'generation cutoff asOf roster');
  fields(batch, 'generation cutoff complete successful scored published rows');
  const { generation, cutoff, scored, published, rows } = batch;
  check(token(generation) && pin.generation === generation && pin.cutoff === cutoff &&
    integer(cutoff, 1200, 4102444800) && integer(pin.asOf, cutoff, cutoff + 120));
  check(batch.complete === true && batch.successful === true && integer(scored, 1, 25) &&
    list(rows, scored) && list(pin.roster, scored) && Array.isArray(published) &&
    integer(published.length, 1, 20) && list(published, published.length));
  const seen = new Set();
  const entries = [];
  let rank = 0;
  for (let i = 0; i < scored; i++) {
    const row = rows[i];
    fields(row, 'generation cutoff id score peep status outcome topic evidence');
    const { id, score, peep, status, outcome, topic } = row;
    check(row.generation === generation && row.cutoff === cutoff &&
      candidateId(id) && pin.roster[i] === id && !seen.has(id));
    seen.add(id);
    check(integer(score, 0, 100) && integer(peep, 0, 100) &&
      lifecycles.has(status));
    check(topic === null || (typeof topic === 'string' && topic.length <= 128));
    // The pin preserves scanner order, including its slug tie break.
    check(i === 0 || score <= entries[i - 1].score);
    if (rank === 20) check(outcome === 'reserve');
    else if (outcome === 'published') check(published[rank++] === id);
    else check(outcome === 'snapshot-failure');
    entries.push({
      id, score, peep, status, outcome, rank: outcome === 'published' ? rank : null,
      topic: topics.has(topic) ? topic : null,
      evidence: evidence(row.evidence, generation, cutoff),
    });
  }
  check(rank === published.length && Buffer.byteLength(JSON.stringify(batch)) <= 12288);
  const packet = { generation, cutoff, complete: true, successful: true, scored, entries };
  check(Buffer.byteLength(JSON.stringify(packet)) <= 12288);
  return packet;
}

// Separate projections. Only the blind list is intended for a reviewer.
// Use the same opaque ID for an overlapping item. Never export input order.
function review(packet, key) {
  const privateRows = [];
  const blind = [];
  const ids = new Set();
  for (const row of packet.entries) {
    const id = createHmac('sha256', key).update(JSON.stringify([packet.generation, packet.cutoff, row.id]))
      .digest('hex').slice(0, 32);
    check(!ids.has(id));
    ids.add(id);
    const e = row.evidence;
    // Mirror the public route's lifecycle filter only on published rows.
    const early = row.status === 'EMERGING' || row.status === 'RISING';
    const legacyEligible = row.outcome === 'published' && early;
    const usable = row.outcome !== 'snapshot-failure';
    const shadow = usable && early && e.prior > 0 && e.recent >= 3 &&
      e.recent >= 2 * e.prior && e.platforms >= 2 && e.newest > packet.cutoff - 180;
    privateRows.push({ ...row, reviewId: id, legacyEligible,
      shadowEligible: shadow, usefulness: 'unknown' });
    if (!usable || !topics.has(row.topic)) continue;
    blind.push({
      id, topic: topics.get(row.topic),
      evidence: e.platforms > 1 ? 'Public activity across platforms' :
        e.platforms === 1 ? 'Public activity on one platform' : 'No recent public observations',
    });
  }
  blind.sort((a, b) => a.id < b.id ? -1 : 1);
  // Stable sort preserves the pinned score/slug ordering for equal PEEP scores.
  const select = flag => privateRows.filter(row => row[flag])
    .sort((a, b) => b.peep - a.peep).slice(0, 12).map(row => row.reviewId);
  return { privatePacket: { ...packet, entries: privateRows,
    legacy: select('legacyEligible'), shadow: select('shadowEligible') }, blind };
}

// One session per fictional sample. Only successful scan identities are retained.
export function offlineSample(key) {
  check(Buffer.isBuffer(key) && key.length === 32);
  const salt = Buffer.from(key);
  const accepted = new Set();
  return (batch, pin) => {
    check(accepted.size < 10);
    const packet = capture(batch, pin);
    check(!accepted.has(packet.generation));
    const result = review(packet, salt);
    check(Buffer.byteLength(JSON.stringify(result)) <= 16384);
    accepted.add(packet.generation);
    return result;
  };
}
