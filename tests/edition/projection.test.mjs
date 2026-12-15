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
