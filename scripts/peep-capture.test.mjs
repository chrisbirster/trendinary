import test from 'node:test';
import assert from 'node:assert/strict';
import { offlineSample } from './peep-capture.mjs';

const key = Buffer.alloc(32, 7); // fictional reproducibility only
const sample = () => offlineSample(key);
function fixture(n = 23, generation = 'fiction-01') {
  const cutoff = 3600;
  const rows = Array.from({ length: n }, (_, i) => ({
    generation, cutoff, id: 'item-' + i, score: 99 - i, peep: 40 + i,
    status: [0, 2, 21].includes(i) ? 'RISING' : 'COOLING',
    outcome: i === 2 ? 'snapshot-failure' : i <= 20 ? 'published' : 'reserve',
    topic: ['lights', 'rhythm', 'paper'][i % 3],
    evidence: { generation, cutoff, complete: true, start: 2400, split: 3000,
      prior: 1, recent: 3, platforms: 2, newest: 3540 },
  }));
  const published = rows.filter(r => r.outcome === 'published').map(r => r.id);
  const pin = { generation, cutoff, asOf: cutoff + 10, roster: rows.map(r => r.id) };
  return [{ generation, cutoff, complete: true, successful: true, scored: n, published, rows }, pin];
}

function freeze(o) {
  if (o && typeof o === 'object') {
    Object.values(o).forEach(freeze);
    Object.freeze(o);
  }
  return o;
}

test('unchanged frozen control, deterministic generation, correct reserve and backfill', () => {
  const inputs = freeze(fixture());
  const before = JSON.stringify(inputs);
  const result = sample()(...inputs);
  assert.deepEqual(result, sample()(...inputs));
  assert.equal(JSON.stringify(inputs), before);
  const { entries, legacy, shadow } = result.privatePacket;
  assert.deepEqual(entries.filter(e => e.rank).map(e => e.id), inputs[0].published);
  assert.equal(entries[2].outcome, 'snapshot-failure');
  assert.equal(entries[2].rank, null);
  assert.equal(entries[20].rank, 20);
  assert.equal(entries[21].outcome, 'reserve');
  assert.equal(entries[21].rank, null);
  assert.deepEqual(legacy, [entries[0].reviewId]);
  assert.deepEqual(shadow, [entries[21].reviewId, entries[0].reviewId]);
  assert.equal(result.blind.length, 22);
  assert(!result.blind.some(b => b.id === entries[2].reviewId));
  assert(entries.every(e => e.usefulness === 'unknown'));
  for (const [i, e] of entries.entries()) {
    assert.equal(e.score, inputs[0].rows[i].score);
    assert.equal(e.peep, inputs[0].rows[i].peep);
    assert.deepEqual(e.evidence, inputs[0].rows[i].evidence);
  }
  entries[0].evidence.prior = 999;
  assert.equal(JSON.stringify(inputs), before);
});

test('mixed scanner roster preserves all lifecycles independently of both early lists', () => {
  const [batch, pin] = fixture(25);
  const states = ['BREAKING', 'PEAKING', 'RESURFACING', 'COOLING'];
  for (const [i, row] of batch.rows.entries()) {
    row.id = 'tr_' + (0xabc000 + i).toString(16).padStart(16, '0');
    row.status = states[i % states.length];
    row.peep = 99; // non-early entries cannot qualify even with high scores
  }
  pin.roster = batch.rows.map(r => r.id);
  batch.published = batch.rows.filter(r => r.outcome === 'published').map(r => r.id);
  batch.rows[2].status = 'RISING'; // failed snapshot
  Object.assign(batch.rows[10], { status: 'EMERGING', peep: 65 });
  Object.assign(batch.rows[11], { status: 'RISING', peep: 70 });
  batch.rows[11].evidence.prior = 0; // legacy only
  Object.assign(batch.rows[21], { status: 'RISING', peep: 80 }); // reserve
  const { privatePacket: p, blind } = sample()(...freeze([batch, pin]));
  const ids = p.entries.map(e => e.reviewId);
  assert.deepEqual(p.entries.map(e => e.status), batch.rows.map(r => r.status));
  assert.deepEqual(p.entries.filter(e => e.rank).map(e => e.id), batch.published);
  assert.deepEqual(p.entries.filter(e => e.outcome === 'reserve').map(e => e.status),
    ['RISING', 'RESURFACING', 'COOLING', 'BREAKING']);
  assert.deepEqual(p.legacy, [ids[11], ids[10]]);
  assert.deepEqual(p.shadow, [ids[21], ids[10]]);
  assert.equal(blind.length, 24);
  for (const [i, e] of p.entries.entries()) {
    assert.equal(e.legacyEligible, i === 10 || i === 11);
    assert.equal(e.shadowEligible, i === 10 || i === 21);
    assert(!JSON.stringify(blind).includes(e.id));
  }
});

for (const status of ['ACTIVE', 'FALLING', 'STABLE', 'NEW', 'RE', 'UNRECOGNIZED']) {
  test('reject invalid reserve lifecycle ' + status, () => {
    const pair = fixture();
    pair[0].rows[22].status = status;
    assert.throws(() => sample()(...pair), /invalid or over-budget capture/);
  });
}

test('entity ID exception does not admit malformed IDs or loosen generation tokens', () => {
  for (const id of ['tr_abc', 'tr_0123456789abcdeg', 'arbitrary_identifier']) {
    const [batch, pin] = fixture();
    batch.rows[21].id = pin.roster[21] = id;
    assert.throws(() => sample()(batch, pin), /invalid or over-budget capture/);
  }
  assert.throws(() => sample()(...fixture(23, 'tr_0123456789abcdef')), /invalid or over-budget capture/);
});

test('blind output has only neutral allowlisted phrases and independent opaque order', () => {
  const [batch, pin] = fixture();
  const { blind, privatePacket } = sample()(batch, pin);
  for (const b of blind) {
    assert.deepEqual(Object.keys(b).sort(), ['evidence', 'id', 'topic']);
    assert.match(b.id, /^[a-f0-9]{32}$/);
    assert(['A paper craft challenge', 'A group rhythm exercise', 'A community lantern event'].includes(b.topic));
    assert.equal(b.evidence, 'Public activity across platforms');
  }
  const ids = blind.map(b => b.id);
  assert.equal(new Set(ids).size, ids.length);
  assert.deepEqual(ids, ids.slice().sort());
  assert.notDeepEqual(ids, privatePacket.entries.filter(e => e.rank || e.outcome === 'reserve').map(e => e.reviewId));
  const other = offlineSample(Buffer.alloc(32, 8))(batch, pin);
  assert(other.blind.every(b => !ids.includes(b.id)));
  batch.rows[21].status = 'COOLING';
  batch.rows[21].peep = 0;
  batch.rows[21].score = 77;
  assert.deepEqual(sample()(batch, pin).blind, blind);
});

test('untrusted descriptions are omitted, including exact-looking and secret-like text', () => {
  const [batch, pin] = fixture();
  const unsafe = ['@fictional', 'TEST_SECRET_ABCDE', 'Ana Example', 'raw post', 'paper\nrank 2', 'constructor', null];
  unsafe.forEach((s, i) => { batch.rows[i + 3].topic = s; });
  const result = sample()(batch, pin);
  assert.equal(result.blind.length, 22 - unsafe.length);
  for (const s of unsafe.filter(Boolean)) assert(!JSON.stringify(result).includes(s));
  assert(result.privatePacket.entries.slice(3, 10).every(e => e.topic === null && e.usefulness === 'unknown'));
});

test('a missing baseline is never inferred from a first sighting', () => {
  const [batch, pin] = fixture();
  batch.rows[21].evidence.prior = 0;
  const p = sample()(batch, pin).privatePacket;
  assert.deepEqual(p.legacy, p.shadow);
});

test('freshness boundary excludes stale observations without fabricating a scan failure', () => {
  const [batch, pin] = fixture();
  batch.rows[21].evidence.newest = 3420;
  assert.equal(sample()(batch, pin).privatePacket.entries[21].shadowEligible, false);
  batch.rows[21].evidence.newest++;
  assert.equal(sample()(batch, pin).privatePacket.entries[21].shadowEligible, true);
});

test('bounded top twelve and stable ties on a full shortlist', () => {
  const [batch, pin] = fixture(25);
  for (const r of batch.rows) { r.peep = 50; r.status = 'EMERGING'; }
  const p = sample()(batch, pin).privatePacket;
  assert.deepEqual(p.legacy, p.shadow);
  assert.deepEqual(p.shadow, p.entries.filter(e => e.rank).slice(0, 12).map(e => e.reviewId));
});

for (const [name, change] of [
  ['partial', b => { b.complete = false; }],
  ['failed', b => { b.successful = false; }],
  ['old complete scan', (_, p) => { p.asOf += 111; }],
  ['future cutoff', (_, p) => { p.asOf = 3599; }],
  ['mixed candidate', b => { b.rows[0].generation = 'other'; }],
  ['mixed evidence', b => { b.rows[21].evidence.generation = 'other'; }],
  ['stale evidence computation', b => { b.rows[21].evidence.cutoff--; }],
  ['missing field', b => { delete b.rows[0].evidence.prior; }],
  ['partial window', b => { b.rows[0].evidence.complete = false; }],
  ['shifted boundary', b => { b.rows[0].evidence.split++; }],
  ['future evidence', b => { b.rows[1].evidence.newest = 3601; }],
  ['invalid count', b => { b.rows[0].evidence.platforms = -1; }],
  ['missing score', b => { delete b.rows[0].score; }],
  ['nonfinite score', b => { b.rows[0].peep = NaN; }],
  ['unknown status', b => { b.rows[0].status = 'maybe'; }],
  ['duplicate id', (b, p) => { p.roster[1] = b.rows[1].id = b.rows[0].id; }],
  ['wrong pin', (_, p) => { p.roster.reverse(); }],
  ['sparse array', b => { delete b.rows[3]; }],
  ['custom serializer', b => { b.rows.toJSON = () => []; }],
  ['getter', b => { Object.defineProperty(b.rows[0], 'score', { get() { throw Error('unexpected read'); } }); }],
  ['short roster', b => { b.rows.pop(); }],
  ['fake ranking loss', b => { b.rows[2].outcome = 'reserve'; }],
  ['failure after capacity', b => { b.rows[21].outcome = 'snapshot-failure'; }],
  ['wrong published order', b => { b.published.reverse(); }],
  ['unexpected private field', b => { b.rows[0].handle = '@fiction'; }],
  ['overlong text', b => { b.rows[0].topic = 'a'.repeat(129); }],
]) {
  test('reject ' + name, () => {
    const pair = fixture();
    change(...pair);
    assert.throws(() => sample()(...pair), /invalid or over-budget capture/);
  });
}

test('reject packet overflow without truncating or consuming sample slots', () => {
  const capture = sample();
  assert.throws(() => capture(...fixture(26)));
  const large = fixture(25, 'x'.repeat(48));
  for (const r of large[0].rows) r.topic = '🪁'.repeat(64);
  assert(Buffer.byteLength(JSON.stringify(large[0])) > 12288);
  assert.throws(() => capture(...large));
  assert.throws(() => offlineSample(Buffer.alloc(4)));
  for (let i = 0; i < 10; i++) {
    const pair = fixture(25, 'batch-' + i);
    capture(...pair);
    assert.throws(() => capture(...pair));
  }
  assert.throws(() => capture(...fixture(25, 'batch-10')));
});

test('underfilled chart with no reserve and explicitly empty recent window', () => {
  const [batch, pin] = fixture(10);
  Object.assign(batch.rows[0].evidence, { recent: 0, platforms: 0, newest: null });
  const result = sample()(batch, pin);
  assert.equal(result.privatePacket.entries.filter(e => e.rank).length, 9);
  assert.equal(result.privatePacket.shadow.length, 0);
  assert.equal(result.privatePacket.legacy.length, 1);
  assert.equal(result.blind.filter(b => b.evidence === 'No recent public observations').length, 1);
});

test('identical topic keys in different scans are not linkable by review ID', () => {
  const capture = sample();
  const first = capture(...fixture(23, 'first')).blind;
  const second = capture(...fixture(23, 'second')).blind;
  assert(second.every(b => !first.some(a => a.id === b.id)));
});
