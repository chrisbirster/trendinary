import test from "node:test";
import assert from "node:assert/strict";
import { checkedEdition, movement } from "../../src/edition/projection.ts";

function fixture() {
  const cutoff = Date.UTC(2026, 5, 12, 9);
  const generation = "edition-" + cutoff + "-example";
  const reason = "A fictional library added a second display.";
  const notes = [{
    id: "note", title: "Library bulletin", summary: reason,
    observed: cutoff - 90_000, topic: "library", generation,
  }];
  return {
    state: "current", message: "Test edition", cutoff, now: cutoff + 1000,
    published: cutoff + 1000, generation, digest: "a".repeat(64),
    cards: [{
      id: "library", rank: 1, category: "Books", name: "Wrapped books", reason,
      limit: "Attendance is unknown.", before: 3, after: 5, movement: 67, sourceID: "note", notes,
    }],
  };
}

test("frozen rows and source references are never rewritten", () => {
  const v = fixture(), original = structuredClone(v);
  assert.equal(checkedEdition(v), v);
  assert.equal(movement(v.cards[0], true), "3 → 5 hourly mentions · +67%");
  assert.deepEqual(v, original);
});

test("reject partial identity, reordered rows and unsupported claims as a unit", () => {
  for (const edit of [
    (v) => { delete v.digest; }, (v) => { v.generation = "wrong"; },
    (v) => { v.published++; }, (v) => { v.now = NaN; },
    (v) => { v.cards[0].rank++; }, (v) => { v.cards.push({ ...v.cards[0], rank: 2 }); },
    (v) => { v.cards = Array(21).fill(v.cards[0]); }, (v) => { v.cards[0].name = ""; },
    (v) => { v.cards[0].notes = []; }, (v) => { v.cards[0].notes.push(v.cards[0].notes[0]); },
    (v) => { v.cards[0].sourceID = "unknown"; }, (v) => { v.cards[0].notes[0].observed = v.now; },
    (v) => { v.cards[0].notes[0].topic = "foreign"; }, (v) => { v.cards[0].notes[0].generation = "other"; },
    (v) => { v.cards[0].reason = "The display caused a sale."; },
    (v) => { v.cards[0].movement = 999; }, (v) => { v.cards[0].before = -1; },
  ]) {
    const v = fixture();
    edit(v);
    assert.equal(checkedEdition(v), undefined, String(edit));
  }
});

test("an empty roster alone cannot prove quiet", () => {
  const v = fixture();
  assert.equal(checkedEdition({ ...v, state: "quiet" }), undefined);
  v.cards = [];
  assert.equal(checkedEdition(v), undefined);
  assert.equal(checkedEdition({ ...v, state: "quiet" }).state, "quiet");
  assert.equal(checkedEdition({ ...v, state: "unavailable" }), undefined);
});

test("source expiry, stale and display cutoff have separate boundaries", () => {
  const v = fixture();
  v.now = v.cutoff + 600_000;
  assert.equal(checkedEdition(v), v);
  v.now++;
  assert.equal(checkedEdition(v), undefined);
  v.state = "degraded";
  assert.equal(checkedEdition(v), v);
  v.now = v.cutoff + 900_001;
  assert.equal(checkedEdition(v), undefined);
  v.state = "stale";
  assert.equal(checkedEdition(v), v);
  assert.equal(movement(v.cards[0], false), "Last published position · Change unknown");
  v.now = v.cutoff + 3_600_001;
  assert.equal(checkedEdition(v), undefined);
});

test("no percentage on a zero baseline or a missing window", () => {
  for (const [before, after] of [[null, 3], [0, 4], [8, null]]) {
    const v = fixture();
    Object.assign(v.cards[0], { before, after });
    assert.equal(checkedEdition(v), undefined);
    v.cards[0].movement = null;
    assert.equal(checkedEdition(v), v);
    assert.match(movement(v.cards[0], true), /Change unknown$/);
  }
});

function withClaims() {
  const v = fixture();
  const [card] = v.cards;
  const h = 3_600_000;
  card.notes[0].origin = card.sourceID;
  card.support = "single";
  card.windows = [
    { from: v.cutoff - 2*h, through: v.cutoff - h, count: card.before },
    { from: v.cutoff - h, through: v.cutoff, count: card.after },
  ];
  card.answers = [
    ["When was it observed?", "The starting time of the trend is unknown."],
    ["Who took part?", "The number of independent participants is unknown."],
    ["Why now?", "One note cannot establish the cause."],
  ].map(([question, text]) => ({ question, text, refs: [card.sourceID] }));
  return v;
}

test("accept supplied unknowns, retain null windows and keep the plain projection compatible", () => {
  const v = withClaims();
  const [card] = v.cards;
  card.windows[0].count = card.before = card.movement = null;
  assert.equal(checkedEdition(v), v);
  assert.equal(checkedEdition(fixture()).state, "current");
  assert.equal(checkedEdition({ ...v, state: "degraded" }), undefined);
});

test("reject partial or misaligned answers, clocks and references without inferring a substitute", () => {
  for (const edit of [
    c => { delete c.support; }, c => { c.support = "conflict"; }, c => { delete c.answers; },
    c => { c.windows[1].through--; }, c => { c.windows[1].from++; }, c => { c.windows[0].count = 0; },
    c => { c.windows.pop(); }, c => { c.answers.reverse(); }, c => { c.answers[1].text = ""; },
    c => { c.answers[1].refs = []; }, c => { c.answers[0].refs = ["wrong"]; },
    c => { c.notes[0].kind = "withdrawn"; }, c => { c.notes[0].observed -= 7_200_000; },
    c => { c.notes.push({ ...c.notes[0], id: "mirror" }); c.support = "supported"; },
  ]) {
    const v = withClaims();
    edit(v.cards[0]);
    assert.equal(checkedEdition(v), undefined, String(edit));
  }
});

test("a second note cannot replace the exact citation for the observation time", () => {
  const v = withClaims(), c = v.cards[0];
  c.support = "supported";
  c.notes.push({ ...c.notes[0], id: "other", origin: "other", summary: "A different event." });
  for (const a of c.answers.slice(1)) a.refs.push("other");
  assert.equal(checkedEdition(v), v);
  c.answers[0].refs = ["other"];
  assert.equal(checkedEdition(v), undefined);
});
