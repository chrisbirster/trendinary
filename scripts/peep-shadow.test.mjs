// Fictional, already-scored candidates. No app imports or scanner invocation.
import assert from 'node:assert/strict';
import test from 'node:test';
import { runInNewContext } from 'node:vm';

function fixture() {
  const generation = 'paper-kites-07';
  const cutoff = 120; // synthetic minutes, never wall time
  function topic(slug, score, peep, status) {
    const events = [101, 112, 115, 119].map((at, i) => ({
      generation, at, actor: 'actor-' + i, root: slug + '-' + i,
      platform: i % 2 ? 'orchard' : 'meadow', noise: false,
    }));
    return { slug, score, peep, status, generation, cutoff, events };
  }
  const candidates = [
    ...Array.from({ length: 19 }, (_, i) => topic('anchor-' + i, 99 - i, 99, 'ACTIVE')),
    topic('lantern-parade', 79, 70, 'RISING'),
    topic('paper-kite-duets', 62, 83, 'EMERGING'),
  ];
  return { generation, cutoff, complete: true, expected: candidates.length, candidates };
}

// Model only the successful finalization case and the default /peep ordering.
function compare(batch) {
  const { candidates, cutoff, generation } = batch;
  // The fixture manifest pins the intended scan independently of its rows.
  if (generation !== 'paper-kites-07' || cutoff !== 120 || batch.expected !== 21 ||
      batch.complete !== true || candidates.length !== batch.expected ||
      new Set(candidates.map(c => c.slug)).size !== batch.expected ||
      candidates.some(c => c.generation !== generation || c.cutoff !== cutoff ||
        c.events.some(e => e.generation !== generation || e.at > cutoff))) {
    return { comparable: false };
  }
  const order = (a, b) => b.score - a.score || (a.slug < b.slug ? -1 : a.slug > b.slug ? 1 : 0);
  const rank = (c, i) => ({ ...c, rank: i + 1 });
  const now = candidates.slice().sort(order).slice(0, 20).map(rank);
  const early = c => ['RISING', 'EMERGING'].includes(c.status.toUpperCase());
  const peep = pool => pool.filter(early).sort((a, b) => b.peep - a.peep || order(a, b))
    .slice(0, 12).map(rank);
  const legacy = peep(now);
  const before = JSON.stringify(now);

  function gate(c) {
    if (!early(c)) return 'lifecycle';
    if (!Number.isFinite(c.peep) || !Number.isFinite(c.score)) return 'unscored';
    // Count each original once, at first observation. Reposts cannot refresh it.
    const roots = new Map();
    for (const e of c.events) {
      if (e.noise || !e.root || !e.actor || !e.platform) continue;
      if (!roots.has(e.root) || roots.get(e.root).at > e.at) roots.set(e.root, e);
    }
    const observations = [...roots.values()];
    const prior = observations.filter(e => e.at > cutoff - 20 && e.at <= cutoff - 10);
    const recent = observations.filter(e => e.at > cutoff - 10 && e.at <= cutoff);
    const actors = rows => new Set(rows.map(e => e.actor)).size;
    if (!prior.length) return 'unknown momentum';
    if (!recent.some(e => e.at > cutoff - 3)) return 'stale';
    if (actors(recent) < 3 || new Set(recent.map(e => e.platform)).size < 2) return 'thin evidence';
    if (actors(recent) < 2 * actors(prior)) return 'weak growth';
    return 'eligible';
  }

  const decisions = candidates.map(gate);
  const shadow = peep(candidates.filter((_, i) => decisions[i] === 'eligible'));
  return { comparable: true, before, now, legacy, shadow, decisions };
}

function exercise(batch) {
  // Execute the actual comparison with data only, in a fresh context. No
  // module loader, scanner, network client, storage handle or host callbacks.
  const original = JSON.stringify(batch);
  const source = `"use strict";
    for (const key of ['process','require','fetch','WebSocket','XMLHttpRequest',
                       'localStorage','indexedDB','scanner','scoreClusterV3']) {
      if (key in globalThis) throw Error('unexpected capability: ' + key);
    }
    function freeze(value) {
      if (value && typeof value === 'object') {
        Object.values(value).forEach(freeze);
        Object.freeze(value);
      }
      return value;
    }
    const batch = freeze(JSON.parse(input));
    JSON.stringify((${compare.toString()})(batch));`;
  const result = JSON.parse(runInNewContext(source, { input: original }, {
    contextCodeGeneration: { strings: false, wasm: false }, timeout: 1000,
  }));
  assert.equal(JSON.stringify(batch), original);
  if (result.comparable) assert.equal(JSON.stringify(result.now), result.before);
  return result;
}

const slugs = rows => rows.map(c => c.slug);

test('an early reserve entry qualifies alongside an overlapping NOW entry', () => {
  const batch = fixture();
  const result = exercise(batch);
  assert.deepEqual(result, exercise(batch));
  assert.deepEqual(result.now, batch.candidates.slice(0, 20).map((c, i) => ({ ...c, rank: i + 1 })));
  assert.deepEqual(slugs(result.legacy), ['lantern-parade']);
  assert.deepEqual(slugs(result.shadow), ['paper-kite-duets', 'lantern-parade']);
  assert.equal(result.decisions.at(-1), 'eligible');
  assert.equal(result.now.at(-1).rank, 20);
  batch.candidates.reverse();
  const reversed = exercise(batch);
  for (const key of ['now', 'legacy', 'shadow']) assert.deepEqual(reversed[key], result[key]);
});

for (const [name, reason, edit] of [
  ['noise', 'thin evidence', c => { c.events[1].noise = true; }],
  ['copied original', 'thin evidence', c => { c.events[1].root = c.events[2].root; }],
  ['repeat actor', 'thin evidence', c => { c.events[1].actor = c.events[2].actor; }],
  ['single platform', 'thin evidence', c => { c.events.forEach(e => { e.platform = 'orchard'; }); }],
  ['first sightings only', 'unknown momentum', c => { c.events.shift(); }],
  ['no observations', 'unknown momentum', c => { c.events = []; }],
  ['stale at boundary', 'stale', c => { c.events[3].at = 117; }],
  ['weak growth', 'weak growth', c => {
    c.events.push({ ...c.events[0], at: 110, actor: 'another', root: 'distinct' });
  }],
  ['missing PEEP score', 'unscored', c => { delete c.peep; }],
]) {
  test(name + ' gives no additional discovery', () => {
    const batch = fixture();
    edit(batch.candidates.at(-1));
    const result = exercise(batch);
    assert.equal(result.decisions.at(-1), reason);
    assert.deepEqual(slugs(result.legacy), ['lantern-parade']);
    assert.deepEqual(result.shadow, result.legacy);
  });
}

for (const [name, edit] of [
  ['old but internally consistent scan', b => {
    b.cutoff -= 30;
    for (const c of b.candidates) {
      c.cutoff = b.cutoff;
      for (const e of c.events) e.at -= 30;
    }
  }],
  ['partial scan', b => { b.complete = false; }],
  ['missing candidate', b => { b.candidates.pop(); }],
  ['duplicate candidate', b => { b.candidates[20] = b.candidates[19]; }],
  ['mixed generation', b => { b.candidates[20].generation = 'other'; }],
  ['mixed evidence', b => { b.candidates[0].events[0].generation = 'other'; }],
  ['different cutoff', b => { b.candidates[20].cutoff--; }],
  ['future evidence', b => { b.candidates[20].events[0].at = 121; }],
]) {
  test(name + ' invalidates both arms', () => {
    const batch = fixture();
    edit(batch);
    assert.deepEqual(exercise(batch), { comparable: false });
  });
}

test('both arms use existing score and then slug for equal PEEP scores', () => {
  const batch = fixture();
  for (const c of batch.candidates.slice(-4)) {
    c.status = 'RISING';
    c.peep = 70;
  }
  batch.candidates[17].score = batch.candidates[18].score;
  batch.candidates.reverse();
  const result = exercise(batch);
  assert.deepEqual(slugs(result.legacy), ['anchor-17', 'anchor-18', 'lantern-parade']);
  assert.deepEqual(slugs(result.shadow), [...slugs(result.legacy), 'paper-kite-duets']);
});
