import test from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { createHash } from 'node:crypto'
import vm from 'node:vm'

const read = name => readFileSync(new URL(name,import.meta.url),'utf8')
const html = read('index.html')
const edition = html.match(/id="edition">([\s\S]*?)<\/script>/)[1]
const records = JSON.parse(edition)

// Run the same handlers as the page. A minimal DOM double does not test layout or focus.
function demo() {
  const nodes = new Map()
  function get(key) {
    if (!nodes.has(key)) {
      nodes.set(key,{
        value:'', textContent:'', focus(){}, replaceChildren(){this.innerHTML=''},
        set selectedIndex(i){this.value=this.options[i]}, get selectedIndex(){return this.options.indexOf(this.value)}
      })
    }
    return nodes.get(key)
  }
  get('#edition').textContent=edition
  get('#category').options=['All categories','Books']
  get('#scenario').options=['Complete','Quiet','Partial','Stale']
  get('#scenario').selectedIndex=get('#category').selectedIndex=0
  const events={}
  const ctx=vm.createContext({
    document:{querySelector:get,addEventListener:(name,fn)=>events[name]=fn},
    matchMedia:()=>({matches:false})
  })
  const run=code=>vm.runInContext(code,ctx,{timeout:1000})
  run(html.match(/<script>([\s\S]*?)<\/script>/)[1])
  function click(id='',dataset={}) {events.click({target:{closest:()=>({id,dataset})}})}
  return {get,run,click,go:page=>click('',{page}),input:events.input,
    list:()=>get('#list').innerHTML, detail:()=>get('article').innerHTML}
}

test('pinned v1 UI and API inventories are unchanged from 8bb6f84',()=>{
  for (const [file,hash] of [
    ['../src/router.tsx','ac83497a1beec65d774d4fa1a1117d6780f51c1fcee549d4720230a2970e1710'],
    ['../docs/openapi.yaml','74c964faab83450842cfc9121d034a89dad3f124e4879a51ab3230f171db2573']
  ]) assert.equal(createHash('sha256').update(read(file).replaceAll('\r\n','\n')).digest('hex'),hash)
  assert.equal(Object.keys(JSON.parse(read('../docs/openapi.yaml')).paths).length,31)
  assert.equal(read('../src/router.tsx').match(/path: "/g).length,16)
})
test('offline page has a restrictive network policy and no runtime integrations',()=>{
  assert.match(html,/default-src 'none'/)
  assert.doesNotMatch(html,/\b(fetch|XMLHttpRequest|WebSocket|EventSource|localStorage|sessionStorage|indexedDB|sendBeacon)\b|\b(src|href)=/i)
})
test('unique edition and evidence per topic',()=>{
  assert.equal(new Set(records.map(t=>t.id)).size,records.length)
  assert.deepEqual(records.filter(t=>t.rank).map(t=>t.rank),[1,2,3,4,5,6])
  for (const t of records) {
    assert.ok(t.limit && t.why && t.sources.length && t.sources.every(s=>s.length===3 && s.every(Boolean)))
    assert.equal(t.series.length,6)
    assert.ok(t.series.every(n=>Number.isInteger(n)&&n>=0))
  }
})
test('change uses adjacent hours and leaves missing or zero baseline unknown',()=>{
  const d=demo()
  assert.match(d.list(),/\+66%/)
  assert.match(d.list(),/-14%/)
  for (const pair of ['0,1','null,2','3,null']) assert.equal(d.run('change({series:['+pair+']})'),'Unknown')
})
test('handpicked lead and overlap preserve NOW order and detail evidence',()=>{
  const d=demo(), initial=d.list()
  assert.doesNotMatch(initial,/Receipt poetry/)
  d.go('Rising')
  assert.match(d.detail(),/Outside NOW/)
  assert.match(d.list(),/Receipt poetry[\s\S]+one-colour walk/)
  d.click('',{id:'walk'})
  assert.match(d.detail(),/NOW #2/)
  assert.match(d.detail(),/Photo club/)
  d.go('Briefing')
  assert.equal(d.list().match(/data-id=/g).length,3)
  d.go('Billboard')
  assert.equal(d.list(),initial)
})
test('watch and remove, draft and decide, reset in memory',()=>{
  const d=demo()
  d.click('watch'); d.go('Radar')
  assert.match(d.list(),/Blind dates/)
  d.click('pitch')
  assert.match(d.detail(),/Film three/)
  d.input({target:{id:'draft',value:'</textarea><img src=x>'}})
  d.click('',{choice:'Monitor'})
  assert.match(d.list(),/Monitor/)
  assert.match(d.detail(),/&lt;img/)
  assert.doesNotMatch(d.detail(),/<img/)
  d.go('Radar'); d.click('watch')
  assert.equal(d.get('article').hidden,true)
  d.click('reset'); d.go('Studio')
  assert.equal(d.get('article').hidden,true)
})
test('search and category intersect without renumbering or leaking detail',()=>{
  const d=demo()
  d.get('#query').value='SYNTH'
  d.input({target:d.get('#query')})
  assert.match(d.detail(),/NOW #6/)
  d.get('#category').selectedIndex=1
  d.get('#category').onchange()
  assert.match(d.list(),/No matches/)
  assert.equal(d.detail(),'')
})
test('stale, incomplete and quiet states suppress every view, including saved selections',()=>{
  const d=demo()
  d.click('watch'); d.click('pitch')
  for (const state of ['Stale','Partial','Quiet']) {
    d.get('#scenario').value=state
    d.get('#scenario').onchange()
    for(const page of ['Billboard','Rising','Briefing','Radar','Studio']) {
      d.go(page)
      assert.equal(d.get('#warning').hidden,false)
      assert.doesNotMatch(d.list(),/data-id=/)
      assert.equal(d.detail(),'')
    }
  }
})
test('backlog totals and dependency references',()=>{
  const items=read('backlog.jsonl').trim().split('\n').map(line=>JSON.parse(line))
  assert.equal(new Set(items.map(i=>i.epic)).size,18)
  const ids=new Set(items.map(i=>i.id))
  assert.equal(ids.size,90)
  assert.equal(items.length,90)
  assert.ok(items.every(i=>i.needs.every(parent=>ids.has(parent))))
  const tasks=items.flatMap(i=>Object.keys(i.tasks))
  assert.equal(tasks.length,544)
  assert.equal(new Set(tasks).size,544)
})

test('all seven reports separate attribution, observation and advice',()=>{
  const d=demo()
  for(const t of records) {
    d.go(t.rank?'Billboard':'Rising')
    d.click('',{id:t.id})
    d.click('story')
    for(const fact of [t.what,t.why,t.who,t.check,t.measure,t.limit,t.idea,'Future peak unknown','starting point are unknown',...t.sources.flat()]) {
      assert.ok(fact && d.detail().includes(fact),t.id+' missing '+fact)
    }
    assert.ok(t.sources.every(([time],i)=>time<='09:00' && (!i || time>t.sources[i-1][0])))
    d.click('back')
    assert.equal(d.run('selected'),t.id)
    assert.match(d.detail(),/Explore trend/)
  }
})
test('range switch shows the observed high and preserves adjacent-hour comparison',()=>{
  const d=demo()
  d.click('',{id:'notes'}); d.click('story')
  assert.match(d.detail(),/30 at 07:00 UTC/)
  assert.match(d.detail(),/-14% · Cooling/)
  d.click('',{hours:'3'})
  assert.doesNotMatch(d.detail(),/04h/)
  assert.match(d.detail(),/28 → 24 \(-4\)/)
  d.click('',{hours:'6'})
  assert.match(d.detail(),/04h/)
  assert.equal(d.run('pace({series:[1,null,2]})'),'Momentum unknown')
})
test('early story carries small counts, checks and sources into an editable draft',()=>{
  const d=demo()
  d.go('Rising'); d.click('story')
  assert.match(d.detail(),/5 → 11 \(\+6\)/)
  d.click('watch');d.click('pitch')
  assert.match(d.detail(),/07:46 UTC Zine digest/)
  assert.match(d.detail(),/Count readers/)
  d.input({target:{id:'draft',value:'Keep my changes'}})
  d.click('story'); d.click('pitch')
  assert.match(d.detail(),/Keep my changes/)
  d.go('Radar');d.click('story');d.click('watch')
  assert.equal(d.detail(),'')
  assert.equal(d.run('reading'),false)
})
test('incomplete edition clears the report and restores navigation',()=>{
  const d=demo()
  d.click('story')
  d.get('#scenario').value='Partial'
  d.get('#scenario').onchange()
  assert.equal(d.detail(),'')
  assert.equal(d.get('.grid').className,'grid')
  d.click('reset')
  assert.match(d.detail(),/Explore trend/)
})
