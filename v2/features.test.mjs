import test from 'node:test'
import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
import {createHash} from 'node:crypto'
import {register,featurePage,deliveryPlan} from './features.mjs'
import vm from 'node:vm'
const source=readFileSync(new URL('backlog.jsonl',import.meta.url),'utf8')
const rows=register(source)
test('review · deterministic register, changed criteria invalidate the old decision',()=>{
  assert.equal(rows.length,90)
  assert.equal(new Set(rows.map(x=>x.version)).size,90)
  const item=JSON.parse(source.split('\n')[0])
  assert.equal(register(JSON.stringify(item))[0].version,rows[0].version)
  item.acceptance+=' Amended.'
  assert.notEqual(register(JSON.stringify(item))[0].version,rows[0].version)
  assert.throws(()=>register(source.trim()+'\n'+JSON.stringify(item)))
})
test('delivery overlay covers all IDs in dependency order without changing any original version',()=>{
  const plan=deliveryPlan(rows)
  const ids=plan.flatMap(group=>group.ids)
  assert.equal(plan.length,15)
  assert.equal(new Set(ids).size,90)
  assert.deepEqual(ids.slice(0,5),['01.1','02.1','05.1','16.1','17.1'])
  const first=plan.slice(0,4).flatMap(group=>group.ids)
  assert.equal(first.length,22)
  assert.equal(rows.filter(row=>first.includes(row.id)).reduce((n,row)=>n+Object.keys(row.tasks).length,0),126)
  for(const row of rows)assert.ok(row.needs.every(dep=>ids.indexOf(dep)<ids.indexOf(row.id)))
  assert.equal(createHash('sha256').update(rows.map(row=>row.version).join('\n')).digest('hex'),
    '1c728fcdbe610a070d78c3f55af28c2174b64fd7c81d0592289502d5d12e4251')
  assert.throws(()=>deliveryPlan(rows.slice(1)))
  assert.throws(()=>deliveryPlan([...rows,rows[0]]))
  assert.throws(()=>deliveryPlan([{...rows[0],needs:['02.1']},...rows.slice(1)]))
})
function reviewLogic(){
  const code=featurePage().split('<script>')[1].split('</script>')[0]
  new vm.Script(code)
  return vm.runInNewContext(code.slice(0,code.indexOf('let reviews='))+'({parseReview,prepare})',{crypto})
}
const entry={id:rows[0].id,status:'Approved',note:'OK',at:123,version:rows[0].version}
const packet=(entries,history)=>JSON.stringify({format:'trendinary.review.1',entries,history})
const event={id:'legacy',key:entry.id,title:'Interview',note:'Kept',at:1,status:'Denied'}
test('review · migrate only stale feature hashes, preserving compatible entries and old notes',()=>{
  const {prepare}=reviewLogic()
  const version='0'.repeat(64)
  const changed={...entry,id:rows[1].id,status:'Denied',note:'Before edit',version}
  const original=new Map()
  const restored=prepare(packet([entry,changed],[event]),original)
  assert.equal(original.size,0)
  assert.equal(restored.active.size,1)
  assert.equal(restored.active.get(entry.id).status,'Approved')
  assert.equal(restored.active.has(changed.id),false)
  assert.deepEqual([...restored.changed],[changed.id])
  assert.equal(restored.log.size,2)
  assert.equal(restored.log.get(event.id).note,'Kept')
  const archive=[...restored.log.values()].find(e=>e.version===version)
  assert.equal(archive.key,changed.id)
  assert.equal(archive.status,'Denied')
  assert.equal(archive.note,changed.note)
  assert.equal(archive.at,changed.at)
  assert.equal(prepare(packet([entry,changed]),restored.log).log.size,2)
  const roundTrip=prepare(packet([...restored.active.values()],[...restored.log.values()]),new Map())
  assert.equal(roundTrip.log.size,2)
  assert.equal(roundTrip.active.size,1)
})
test('review · invalid entries or conflicting history never partially replace prior decisions',()=>{
  const {parseReview,prepare}=reviewLogic()
  assert.equal(parseReview(packet([entry])).active.size,1)
  for(const bad of [{version:'old'},{status:'unknown'},{id:'99'},{note:42},{at:null},{note:'A'.repeat(1501)},{extra:true}])
    assert.throws(()=>parseReview(packet([{...entry,...bad}])))
  assert.throws(()=>parseReview(packet([entry,{...entry,version:'b'.repeat(64)}])))
  for(const bad of [{status:'Accepted'},{key:'unknown'},{version:2},{title:null},{id:''},{note:'A'.repeat(1501)},{extra:true}])
    assert.throws(()=>parseReview(packet([entry],[{...event,...bad}])))
  assert.throws(()=>parseReview(packet([entry],[event,event])))
  assert.throws(()=>parseReview(packet([entry],null)))
  const existing=new Map([[event.id,event]])
  assert.throws(()=>prepare(packet([entry],[{...event,note:'conflict'}]),existing))
  assert.equal(existing.get(event.id).note,'Kept')
})

test('review registry · unique pinned checks, known features and explicit expected results',async()=>{
  const {reviews}=await import('./reviews.mjs')
  assert.equal(new Set(reviews.map(r=>r.key)).size,reviews.length)
  assert.deepEqual(reviews.filter(r=>r.pr).map(r=>r.pr),[54,55])
  for(const r of reviews){
    assert.match(r.head,/^[a-f0-9]{40}$/)
    assert.ok(r.ids.every(id=>rows.some(row=>row.id===id)))
    assert.ok(r.steps.length>=2&&r.steps.every(([step,result])=>step&&result))
  }
})

test('review · current work has pinned local walkthroughs alongside earlier check keys',async()=>{
  const {reviews}=await import('./reviews.mjs')
  const previous=['04.1-05.3-10380da','17.3-04.1-d03ec14','54-813d8b4','55-5430a1b',
    '04.1-d03ec14','05.1-10380da']
  for(const marker of previous)assert.ok(reviews.some(r=>r.key.startsWith(marker)))
  for(const path of ['/#reader','/compare','/features#05.1'])
    assert.ok(reviews.some(r=>r.link===path && r.steps.length>=3))
  assert.ok(reviews.some(r=>r.steps.some(([s])=>s.includes('TestEditionBaseline'))))
  assert.ok(reviews.some(r=>r.steps.some(([s])=>s.includes('source-ledger.test.mjs'))))
})

test('review · coverage and scanner follow-ups preserve all prior decision keys',async()=>{
  const {reviews}=await import('./reviews.mjs')
  const before=['05.1-05.2-06.1-08.1-b5a168c','04.1-05.3-16.2-16.5-b5a168c','16.1-05.1-3bd3516',
    '16.1-16.2-05.3-cade01b','02.1-02.2-03.1-18.1-cade01b','01.1-01.3-01.4-05.1-10.1-22901f9']
  for(const key of before)assert.equal(reviews.filter(r=>r.key.startsWith(key)).length,1)
  assert.ok(reviews.some(r=>r.link==='/#reader' && r.ids.includes('02.3')))
  assert.ok(reviews.some(r=>r.ids.includes('17.1') && r.ids.includes('03.2')))
  assert.ok(reviews.some(r=>r.link?.endsWith('/actions/runs/49452864267') && r.ids.includes('04.1')))
})

test('review · the full chart has its own review separate from the comprehension study',async()=>{
  const {reviews}=await import('./reviews.mjs')
  const check=reviews.find(r=>r.link==='/#reader/top-20')
  assert.ok(check.ids.includes('05.2'))
  assert.equal(check.steps.length,4)
  assert.equal(reviews.filter(r=>r.link==='/#reader'&&r.ids.includes('05.1')).length,1)
})

test('review · release evidence covers exactly 25 features without deciding any of them',async()=>{
  const {evidence}=await import('./features.mjs')
  const {reviews}=await import('./reviews.mjs')
  const scope=deliveryPlan(rows).slice(0,5).flatMap(g=>g.ids)
  assert.equal(scope.length,25)
  assert.equal(rows.filter(row=>scope.includes(row.id)).reduce((n,row)=>n+Object.keys(row.tasks).length,0),146)
  assert.deepEqual(Object.keys(evidence).sort(),scope.slice().sort())
  for(const id of scope){
    assert.equal(evidence[id].length,2)
    assert.ok(evidence[id].every(t=>t.trim().length>10))
    assert.ok(reviews.some(r=>r.ids.includes(id)))
  }
  assert.match(evidence['17.1'][1],/undefined/)
  assert.match(evidence['04.2'][1],/stale/)
  assert.doesNotMatch(featurePage(),/\/\*EVIDENCE\*\//)
  assert.ok(reviews.some(r=>r.link==='/#reader/evidence-review'&&r.ids.includes('06.1')))
})

test('review · the buyer and Solid walkthroughs are pinned independently of earlier rehearsals',async()=>{
  const {reviews}=await import('./reviews.mjs')
  const matching=reviews.filter(r=>r.steps.some(([step])=>step.includes('buyer-rehearsal.test.mjs')||step.includes('Matched 60 answers')))
  assert.equal(matching.length,2)
  assert.notEqual(matching[0].head,matching[1].head)
  assert.ok(matching.every(r=>r.link?.startsWith('https://github.com/chrisbirster/trendinary/')))
})
