import test from 'node:test';
import assert from 'node:assert/strict';
import { prepare } from './near-miss.mjs';
import { fictional } from './near-miss.fixture.mjs';

const start = () => prepare(JSON.stringify(fictional()));
const votes = cards => cards.map(({ id }) => ({ id, label: 'unsure' }));

test('blind cards have fresh opaque joins and only reviewed vocabulary', () => {
  const a = start(), b = start();
  assert.equal(a.cards.length, 7);
  assert.equal(new Set(a.cards.map(x => x.summary)).size, 7);
  for (const card of a.cards) {
    assert.deepEqual(Object.keys(card), ['id', 'summary']);
    assert.match(card.id, /^[a-f0-9-]{36}$/);
    assert.ok(!b.cards.some(x => x.id === card.id));
    assert.match(card.summary, /^[A-Za-z .,\-]{40,110}$/);
    assert.doesNotMatch(card.summary, /reserve|rank|published|score|control|item-|morning|evening/i);
  }
  assert.throws(() => a.finish(JSON.stringify(votes(b.cards))));
});

test('synthetic labels join by ID, preserve backfill and separate uncertainty', () => {
  const { cards, finish } = start();
  const labels = cards.map(({ id, summary }) => ({ id, label: ({
    Book:'no', Gardeners:'useful', Illustrators:'no', Home:'useful',
    Dance:'abstain', Lunch:'unsure', Repair:'useful',
  })[summary.split(' ')[0]] })).reverse();
  const result = finish(JSON.stringify(labels));
  assert.deepEqual(result, {
    synthetic:true, scans:2, scored:48, published:40, snapshotFailures:2, reserves:6,
    control:{ selected:4, unusable:0, shown:4, useful:1, no:1, unsure:1, abstain:1, decided:2 },
    reserve:{ selected:4, unusable:1, shown:3, useful:2, no:1, unsure:0, abstain:0, decided:3 },
    paired:{ selected:4, decided:2, both:0, neither:0, controlOnly:1, reserveOnly:1, unresolved:2 },
  });
  assert.throws(() => finish(JSON.stringify(labels)));
});

test('missing, repeated, unknown, extra and invalid labels fail atomically', () => {
  const { cards, finish } = start();
  const v = votes(cards);
  for (const labels of [v.slice(1), [...v,v[0]], ...[v[1],null,{id:'unknown',label:'no'},
    {...v[0],label:'skip'}, {...v[0],note:'text'}].map(x => [x,...v.slice(1)])])
    assert.throws(() => finish(JSON.stringify(labels)));
  assert.equal(finish(JSON.stringify(v)).paired.unresolved, 4);
});

test('no evidence substitution, order changes, partial batches or forged roster', () => {
  for (const edit of [
    a=>a.pop(), a=>a[1]=a[0], a=>a[0].complete=false, a=>a[1].successful=false,
    a=>a[0].published.reverse(), a=>a[0].published.pop(), a=>a[0].rows.pop(),
    a=>a[0].rows[21].generation='evening', a=>a[0].rows[21].cutoff++,
    a=>a[0].rows[21].score=null, a=>a[0].rows[21].eligible=false,
    a=>a[0].rows[21].outcome='snapshot-failure', a=>a[0].rows[18].outcome='reserve',
    a=>a[0].rows[21].id='item-20', a=>a[0].rows[21].slug='item-00',
    a=>a[0].rows[21].topic='garden', a=>a[0].rows[21].topic='@unsafe',
    a=>delete a[0].rows[21].topic, a=>a[0].rows[21].raw='post',
    a=>a[0].rows[21].id='different', a=>a[0].rows[23].score--,
    a=>{a[0].rows[19].id='fake';a[0].published[18]='fake';},
  ]) {
    const a=fictional();
    edit(a);
    assert.throws(()=>prepare(JSON.stringify(a)),String(edit));
  }
  for (const bad of ['{','x'.repeat(32769),'null']) assert.throws(()=>prepare(bad));
});

test('all decisive matched pairs tie when every exposed card gets the same vote',()=>{
  for(const label of ['useful','no']){
    const {cards,finish}=start();
    const result=finish(JSON.stringify(cards.map(({id})=>({id,label}))));
    assert.equal(result.paired[label==='useful'?'both':'neither'],3);
    assert.equal(result.paired.unresolved,1);
  }
});
