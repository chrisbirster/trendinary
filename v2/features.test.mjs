import test from 'node:test'
import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
import {register,featurePage} from './features.mjs'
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
test('review · validate backup before changing any decisions',()=>{
  const code=featurePage().split('<script>')[1].split('</script>')[0]
  new vm.Script(code)
  const parse=vm.runInNewContext(code.slice(0,code.indexOf('let reviews='))+'parseReview')
  const entry={id:rows[0].id,status:'Approved',note:'OK',at:123,version:rows[0].version}
  const packet=entries=>JSON.stringify({format:'trendinary.review.1',entries})
  assert.equal(parse(packet([entry])).size,1)
  for(const bad of [{version:'old'},{status:'unknown'},{id:'99'},{note:42},{at:null},{}])
    assert.throws(()=>parse(packet([entry,{...entry,...bad}])))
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
