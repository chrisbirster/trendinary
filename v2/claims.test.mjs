import test from 'node:test'
import assert from 'node:assert/strict'
import {resolveClaim,reviewExamples,explain} from './claims.mjs'
import {scenarios,cutoff,billboardPage} from './edition-fixtures.mjs'

const chart=scenarios()['Twenty topics']
const event={id:'note',topic:'festival',generation:'scan',observed:cutoff-1,
  origin:'programme',title:'Festival bulletin',summary:'One extra screening was added.',kind:'record'}
const sample={id:'festival',sourceID:'note',generation:'scan',cutoff,state:'current',
  statement:event.summary,records:[event]}
test('claims · all 20 frozen answers cite the right topic, two windows and only available notes',()=>{
  const before=structuredClone(chart)
  for(const t of chart.cards){
    const result=explain(chart,t)
    assert.equal(result.reason,t.notes.find(n=>n.id===result.sourceID).summary)
    assert.equal(result.windows.length,2)
    assert.equal(result.windows[0].through,result.windows[1].from)
    assert.equal(result.windows[1].through,cutoff)
    assert.equal(result.windows[0].from,cutoff-7200000)
    assert.deepEqual(result.windows.map(w=>w.count),[t.before,t.after])
    assert.equal(result.movement,t.movement)
    assert.equal(result.answers.length,3)
    for(const a of result.answers){
      assert.ok(a.refs.length)
      assert.equal(a.refs.length,new Set(a.refs).size)
      for(const ref of a.refs)assert.ok(t.notes.some(n=>n.id===ref&&n.observed<=cutoff&&n.topic===t.id))
    }
    assert.match(result.answers[1].text,/unknown/)
    assert.match(result.answers[2].text,/cannot be confirmed|do not establish/)
  }
  assert.deepEqual(chart,before)
  assert.throws(()=>explain(chart,{...chart.cards[0],movement:440}),/Movement/)
  assert.throws(()=>explain(chart,{...chart.cards[0],before:-1}),/count/)
})
test('claims · withdrawn or missing originals cannot be revived by copies or a different note',()=>{
  const copy={...event,id:'copy',kind:'copy'}
  const missing=resolveClaim({...sample,records:[copy]})
  assert.equal(missing.status,'missing')
  assert.deepEqual(missing.notes,[])
  const other={...event,id:'other',origin:'other'}
  const held=resolveClaim({...sample,records:[other,copy,{...event,kind:'withdrawn'}]})
  assert.equal(held.status,'withdrawn')
  assert.equal(held.actions,false)
  assert.doesNotMatch(JSON.stringify(held),/Festival bulletin|extra screening/)
  assert.equal(resolveClaim({...sample,records:[copy,event]}).status,'single')
})
test('claims · a contradiction is visible without promoting either side',()=>{
  const opposing={...event,id:'contrary',origin:'contrary',summary:'The screening was cancelled.',kind:'disputes'}
  for(const records of [[opposing,event],[event,opposing]]){
    const answer=resolveClaim({...sample,records})
    assert.equal(answer.status,'conflict')
    assert.equal(answer.actions,false)
    assert.equal(answer.sourceID,null)
    assert.equal(answer.notes.length,2)
    assert.doesNotMatch(answer.reason,/screening/)
  }
})
test('claims · reject mixed, ambiguous, duplicate, unknown, oversize and future evidence',()=>{
  for(const patch of [{id:''},{generation:'scan-b'},{topic:'b'},{kind:'forecast'},{observed:cutoff+1},
      {observed:NaN},{id:'note',origin:null},{summary:'x'.repeat(321)}])
    assert.throws(()=>resolveClaim({...sample,records:[{...event,...patch}]}))
  for(const records of [[event,event],[event,{...event,id:'duplicate'}],Array(9).fill(event)])
    assert.throws(()=>resolveClaim({...sample,records}))
  for(const state of ['degraded','quiet','stale','unavailable','bogus'])
    assert.equal(resolveClaim({...sample,state}).status,'impaired')
  assert.equal(resolveClaim({...sample,records:[{...event,observed:cutoff-7200000}]}).status,'stale')
  assert.equal(resolveClaim({...sample,statement:'The screening doubled local sales.'}).status,'unsupported')
})
test('claims · exercise never packages a withheld payload, fake sales explanation or claim actions',()=>{
  const exercise=reviewExamples(cutoff)
  assert.deepEqual(exercise,reviewExamples(cutoff))
  assert.deepEqual(exercise.cards.map(c=>c.status),['conflict','withdrawn','missing','single','stale','unsupported'])
  assert.deepEqual(exercise.cards.map(c=>c.notes.length),[2,0,0,1,0,0])
  assert.ok(exercise.cards.every(c=>!c.actions))
  const html=billboardPage()
  assert.ok(html.includes(exercise.digest))
  assert.doesNotMatch(html,/WITHDRAWN_FIXTURE_TEXT|MISSING_FIXTURE_TEXT|STALE_FIXTURE_TEXT|lottery caused a surge|\/\*REVIEW_SAMPLES\*\//)
})
