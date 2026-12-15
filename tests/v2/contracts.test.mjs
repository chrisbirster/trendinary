import test from 'node:test'
import {billboardPage} from '../../v2/edition-fixtures.mjs'
import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
import {spawn} from 'node:child_process'
import {once} from 'node:events'
import vm from 'node:vm'
import {fileURLToPath} from 'node:url'

const root=new URL('../../v2/',import.meta.url)
const html=readFileSync(new URL('index.html',root),'utf8')
const edition=html.match(/id="edition">([\s\S]*?)<\/script>/)[1]
const script=html.match(/<script>([\s\S]*?)<\/script>/)[1]
function logic(){
  const ctx=vm.createContext({document:{querySelector:()=>({textContent:edition}),addEventListener(){}}})
  vm.runInContext(script.slice(0,script.indexOf('function render()')),ctx)
  return expression=>vm.runInContext(expression,ctx,{timeout:1000})
}
test('unit · all pace branches and rounded low-volume movement',()=>{
  const run=logic()
  for(const [values,expected] of [
    [[1,null,5],'Momentum unknown'],[[1,2,1],'Cooling'],[[2,2,2],'Flat'],
    [[1,2,5],'Accelerating'],[[1,2,3],'Steady growth'],[[1,4,5],'Growth slowing']
  ]) assert.equal(run('pace({series:'+JSON.stringify(values)+'})'),expected)
  assert.equal(run('change({series:[5,11]})'),'+120%')
  assert.equal(run('change({series:[14,14]})'),'0%')
})
test('unit · text escaping preserves literal drafts',()=>{
  assert.equal(logic()('escapeText("<a>&</a>")'),'&lt;a&gt;&amp;&lt;/a&gt;')
})
test('regression · ordered editorial picks and per-view filtering',()=>{
  const run=logic()
  run('watch.add("notes"); watch.add("wrap"); drafts.set("coffee","A")')
  for(const [mode,ids] of Object.entries({
    Billboard:'wrap,walk,coffee,notes,garden,loops',Rising:'receipt,walk',
    Briefing:'wrap,walk,notes',Radar:'notes,wrap',Studio:'coffee'
  })){
    const select=(state,category='All categories',q='')=>run('rows('+[mode,state,category,q].map(x=>JSON.stringify(x)).join(',')+').map(t=>t.id).join(",")')
    assert.equal(select('Complete'),ids)
    assert.equal(select('Complete','Books','  bOoKs  '),ids.includes('wrap')?'wrap':'')
    for(const state of ['Quiet','Stale','Partial','unknown'])assert.equal(select(state),'')
  }
})
test('integration · real loopback server serves only the demo and rejects writes',{timeout:10000},async t=>{
  const child=spawn(process.execPath,[fileURLToPath(new URL('serve.mjs',root))],{stdio:['ignore','pipe','inherit']})
  t.after(()=>child.kill())
  const ready=await Promise.race([once(child.stdout,'data'),once(child,'exit')])
  assert.match(String(ready[0]),/127.0.0.1:4173/)
  const url='http://127.0.0.1:4173'
  for(const path of ['/','/index.html']){
    const response=await fetch(url+path)
    assert.equal(response.status,200)
    assert.equal(response.headers.get('cache-control'),'no-store')
    assert.equal(await response.text(),billboardPage())
  }
  const legacy=await fetch(url+'/feature',{redirect:'manual'})
  assert.equal(legacy.status,301)
  assert.equal(legacy.headers.get('location'),'/features')
  const review=await fetch(url+'/features')
  assert.equal(review.status,200)
  assert.match(await review.text(),/Feature acceptance/)
  assert.equal((await fetch(url+'/features')).status,200)
  assert.equal((await fetch(url+'/features',{method:'POST'})).status,404)
  for(const path of ['/api/v1/trends','/backlog.jsonl','/preview.mjs','/?q=test'])
    assert.equal((await fetch(url+path)).status,404)
  assert.equal((await fetch(url,{method:'POST'})).status,404)
})
