import test from 'node:test'
import assert from 'node:assert/strict'
import {compareCharts,inspectChart} from './snapshot.mjs'
const clock={now:1000,maxAgeMs:100}
const rows=Array.from({length:20},(_,i)=>({slug:'topic-'+i,rank:i+1,name:'Example',category:'MEME',score:90,
  change:'+1',status:'RISING',confidence_tier:'low',reason:'private example',started:'08:00',sources:[{handle:'excluded'}]}))
const side=data=>({generation:'fixture',cutoff:900,complete:true,bytes:JSON.stringify({data})})
const full=side(rows)
test('snapshot · public response alone never proves a match',()=>{
  assert.deepEqual(inspectChart(full.bytes),{result:'incomparable',reason:'no matched generation',published:20})
  for(const bytes of ['{','{}',' '.repeat(2097153),side(null).bytes,side([...rows,rows[0]]).bytes,
    side([rows[1]]).bytes,side([rows[0],{...rows[0],rank:2}]).bytes,side([{...rows[0],score:101}]).bytes])
    assert.equal(compareCharts(full,{...full,bytes},clock).result,'incomparable')
})
test('snapshot · tied scores, short and empty charts, reordering, redacted field changes',()=>{
  for(const n of [0,3,20]){
    const a=side(rows.slice(0,n))
    assert.equal(compareCharts(a,a,clock).result,'published fields match')
    if(n<20)assert.equal(compareCharts(full,a,clock).result,'difference')
  }
  const changed=rows.map((r,i)=>i?r:{...r,score:91,reason:'changed',status:'NEW'})
  const out=compareCharts(full,side(changed),clock)
  assert.deepEqual(out.differences,[{position:1,fields:['score','status','reason']}])
  assert.doesNotMatch(JSON.stringify(out),/private example|excluded|topic-/)
  const reversed=rows.slice().reverse().map((r,i)=>({...r,rank:i+1}))
  assert.equal(compareCharts(full,side(reversed),clock).differences.length,20)
})
test('snapshot · isolate generations, enforce explicit clock and completeness',()=>{
  for(const patch of [{complete:false},{generation:'other'},{cutoff:901},{cutoff:899},{cutoff:1001},{generation:''}]){
    const a={...full,...patch}
    assert.equal(compareCharts(full,a,clock).result,'incomparable')
  }
  assert.equal(compareCharts(full,full).result,'incomparable')
})

test('comparison staging · same validator in browser and offline, no remote dependencies',async()=>{
  const {comparisonPage}=await import('./compare.mjs')
  const page=comparisonPage()
  assert.match(page,/function compareCharts/)
  assert.doesNotMatch(page,/\b(?:localStorage|sessionStorage|indexedDB)\b|<script src/)
  const vm=await import('node:vm')
  new vm.Script(page.split('<script>')[1].split('</script>')[0])
  for(const cutoff of [-1,Number.MAX_SAFE_INTEGER]){
    const a={...full,cutoff}
    assert.equal(compareCharts(a,a,clock).result,'incomparable')
  }
})
