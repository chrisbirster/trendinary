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
const program=html.match(/<script>([\s\S]*?)<\/script>/)[1]
const metrics=process.env.V2_GATE==='1'?await import('../tests/v2/quality.mjs'):null
const executable=metrics?metrics.instrument(program):program
if(metrics)test.after(()=>metrics.verify())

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
    __coverage__:metrics?.shared,
    setInterval:fn=>{events.tick=fn;return 1},clearInterval:()=>{delete events.tick},
    document:{querySelector:get,addEventListener:(name,fn)=>events[name]=fn},
    matchMedia:()=>({matches:false})
  })
  const run=code=>vm.runInContext(code,ctx,{timeout:1000})
  run(executable)
  function click(id='',dataset={}) {events.click({target:{closest:()=>({id,dataset})}})}
  return {get,run,click,events,go:page=>click('',{page}),input:events.input,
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

test('Ask unit · instructions, counts and distinct evidence lanes',()=>{
  const d=demo()
  for(const [q,pattern] of [['compare',/overlap/],['peak',/unknown/],['channel',/channel/],['why',/origin/],['something else',/cannot answer/]]){
    const a=d.run('answer(data[0],data[1],'+JSON.stringify(q)+',"Creator")')
    assert.match(a.takeaway,pattern)
    assert.equal(a.notes.length,q==='compare'?4:2)
    assert.equal(a.facts.length,q==='compare'?2:1)
  }
  for(const [q,role,pattern] of [['wine ideas','Creator',/three bottles/],['ideas','Bookshop',/staff pick/],['ideas','Creator',/challenge/]]){
    assert.match(d.run('answer(data[0],data[1],"'+q+'","'+role+'").idea'),pattern)
  }
  for(const values of [[1,1,1],[1,2,3],[1,3,4],[4,3,1],[1,2,4]])d.run('pace({series:'+JSON.stringify(values)+'})')
  assert.equal(d.run('change({series:[1,1]})'),'0%')
})
test('Ask integration · topic selection, compare and restore without overwriting edits',()=>{
  const d=demo()
  d.go('Rising');d.click('askTopic')
  assert.equal(d.run('subject'),'receipt')
  d.run('ask("compare")')
  assert.match(d.get('#ask').innerHTML,/Zine digest/)
  d.click('',{prompt:'2'})
  d.click('',{history:'1'})
  d.run('drafts.set("receipt","Hand edited")')
  d.click('saveAnswer');d.go('Ask');d.click('saveAnswer')
  assert.match(d.detail(),/Hand edited/)
  assert.equal(d.run('drafts.get("receipt").split("Zine digest").length'),2)
  d.go('Ask');d.click('clearAsk')
  assert.equal(d.run('historyItems.length'),0)
})
test('Ask regression · bounded text, history, stale guard, unsupported questions and reset',()=>{
  const d=demo()
  d.go('Ask')
  d.run('ask("   ")')
  assert.equal(d.run('historyItems.length'),0)
  d.run('for(let i=0;i<15;i++)ask("<img>"+"!".repeat(300))')
  assert.equal(d.run('historyItems.length'),12)
  assert.equal(d.run('historyItems[0].question.length'),200)
  assert.doesNotMatch(d.get('#ask').innerHTML,/<img>/)
  d.get('#scenario').value='Stale'
  d.get('#scenario').onchange()
  d.run('ask("why")')
  assert.equal(d.get('#ask').innerHTML,'')
  assert.equal(d.run('historyItems[0].question.length'),200)
  d.click('reset');assert.equal(d.run('historyItems.length'),0)
})
test('Ask form · two topics, role changes, first topic fallback and retained input',()=>{
  const d=demo()
  d.go('Ask')
  const submit=value=>{
    d.get('#question').value=value
    d.events.submit({target:{id:'questionForm'},preventDefault(){}})
  }
  submit('Compare Receipt poetry vs Blind dates with books')
  assert.equal(d.run('subject'),'receipt')
  assert.equal(d.run('rival'),'wrap')
  submit('Compare Blind dates with books vs Receipt poetry')
  assert.equal(d.run('subject'),'wrap')
  assert.equal(d.run('rival'),'receipt')
  submit('Why Receipt poetry?')
  assert.equal(d.run('subject'),'receipt')
  submit('where?')
  for(const [id,value] of [['subject','wrap'],['rival','coffee'],['audience','Wine shop']]){
    d.events.change({target:{id,value}})
    assert.equal(d.get('#question').value,'where?')
  }
  d.click('',{prompt:'3'})
  assert.match(d.get('#ask').innerHTML,/tasting list/)
  d.click('saveAnswer')
  assert.match(d.detail(),/tasting list/)
})

test('Replay · every interval reconciles to a single frozen cutoff',()=>{
  const d=demo()
  for(const {id,series} of records){
    const run=span=>Array.from(d.run('seriesFor(topic("'+id+'"),"'+span+'")'))
    assert.deepEqual(run('6H'),series)
    assert.equal(run('1H').reduce((a,b)=>a+b),series[5])
    assert.deepEqual(run('24H').slice(-6),series)
    assert.equal(run('7D').at(-1),run('24H').reduce((a,b)=>a+b))
    assert.deepEqual(run('90D').slice(-30),run('30D'))
    assert.deepEqual(run('30D').slice(-7),run('7D'))
  }
  assert.equal(d.run('total(channels(48,0))'),48)
})
test('Replay · annotations respect the clock, timers stop and latest restores evidence',()=>{
  const d=demo(), frame=()=>d.get('#frame').innerHTML
  d.click('',{replay:'wrap'})
  d.events.change({target:{id:'compareHistory',value:'walk'}})
  d.click('play')
  assert.doesNotMatch(frame(),/Library bulletin/)
  d.events.tick()
  assert.equal(d.run('cursor'),1)
  d.click('play')
  assert.equal(d.events.tick,undefined)
  d.input({target:{id:'scrub',value:'4'}})
  assert.match(frame(),/Shop display/)
  assert.doesNotMatch(frame(),/Library bulletin/)
  d.click('latest')
  assert.match(frame(),/Library bulletin/)
  for(const range of ['1H','24H','7D','30D','90D'])d.click('',{span:range})
  assert.match(d.get('#lab').innerHTML,/previous spike/)
  d.events.change({target:{id:'replayTopic',value:'walk'}})
  assert.equal(d.run('vs'),'None')
  d.click('play')
  d.get('#scenario').value='Stale'; d.get('#scenario').onchange()
  assert.equal(d.events.tick,undefined)
  assert.equal(d.get('#lab').innerHTML,'')
})
test('Opportunity · bounded illustrative scores, confidence guard and all recommendations',()=>{
  const d=demo()
  const scores=JSON.parse(d.run('JSON.stringify(data.map(grade))'))
  assert.equal(scores[0].points,71)
  assert.equal(scores[0].action,'Try a small test')
  assert.equal(scores[6].metrics.Momentum,100)
  assert.ok(scores.every(s=>s.points>=0&&s.points<=100))
  d.run('profile.values[0]="Food"')
  assert.equal(d.run('grade(topic("coffee")).metrics.Relevance'),100)
  assert.equal(d.run('grade(topic("receipt")).metrics.Relevance'),0)
  assert.equal(d.run('grade(topic("notes")).action'),'Pass')
  assert.equal(d.run('grade(topic("coffee")).action'),'Investigate')
  d.run('profile.values[0]="Design"')
  assert.equal(d.run('grade(topic("notes")).action'),'Investigate')
})
test('For You · exclusions, escaped profile, Studio handoff and unchanged NOW',()=>{
  const d=demo(), original=d.list()
  d.click('',{score:'wrap'})
  d.click('customize')
  d.get('#brand').value='<img>'
  d.get('#exclude').value='books, culture'
  d.run('facets.forEach((f,i)=>$("#facet"+i).value=i?"Any":"Food")')
  d.events.submit({target:{id:'preferences'},preventDefault(){}})
  assert.equal(d.run('shortlist()[0].id'),'coffee')
  assert.doesNotMatch(d.get('#lab').innerHTML,/<img>|Blind dates/)
  d.click('',{pick:'coffee'})
  d.click('',{follow:'coffee'})
  d.click('',{plan:'coffee'})
  assert.match(d.detail(),/&lt;img&gt;/)
  d.go('Radar');assert.match(d.list(),/Espresso/)
  d.go('Billboard');assert.equal(d.list(),original)
  d.go('Personal');d.click('neutral');assert.equal(d.run('shortlist().length'),7)
})
test('Radar · strict topic, keyword, competitor and threshold intersections',()=>{
  const d=demo()
  const r={id:1,ids:['wrap'],keyword:'BOOKS',competitor:'Paper Kite',threshold:66,minimum:48}
  const hits=extra=>d.run('alertsFor('+JSON.stringify({...r,...extra})+',1).length')
  assert.equal(hits({}),1)
  for(const filter of [{threshold:67},{minimum:49},{competitor:'Daybreak'},{keyword:'coffee'},{ids:['walk']}])assert.equal(hits(filter),0)
  assert.ok(hits({ids:[],competitor:'Any',keyword:''})>0)
  assert.equal(hits({minimum:1,threshold:0,keyword:'no such topic'}),0)
})
test('Radar · review, undo, weekly history, deletion and reset',()=>{
  const d=demo()
  d.go('Radar')
  for(const [id,value] of Object.entries({ruleName:'<test>',keyword:'books',competitor:'Any',threshold:'50',minimum:'10'}))d.get('#'+id).value=value
  d.get('#include-wrap').checked=true
  const add=()=>d.events.submit({target:{id:'ruleForm'},preventDefault(){}})
  add()
  assert.match(d.get('#lab').innerHTML,/&lt;test&gt;/)
  const vote={feedback:'1/wrap/0',vote:'Noise'}
  d.click('',vote)
  assert.equal(d.run('feedback.size'),1)
  d.click('',vote);assert.equal(d.run('feedback.size'),0)
  d.click('',{...vote,vote:'Useful'})
  d.click('',{cadence:'Weekly'})
  assert.match(d.get('#lab').innerHTML,/Weekly digest/)
  d.click('',{remove:'1'})
  assert.equal(d.run('feedback.size+rules.length'),0)
  for(let i=0;i<8;i++)add()
  assert.equal(d.run('rules.length'),6)
  d.click('reset')
  assert.equal(d.run('rules.length'),0)
})

test('Publisher coverage and analytics reconcile to the sample',()=>{
  const d=demo()
  assert.equal(d.run('coverageGap(topic("wrap"),"Paper Kite").share'),80)
  assert.equal(d.run('coverageGap(topic("wrap"),"Daybreak").label'),'Uncovered')
  assert.equal(d.run('coverageGap(topic("wrap"),"Bright Miles").label'),'Light coverage')
  assert.equal(d.run('stats(topic("wrap"),"6H").volume'),137)
  assert.equal(d.run('stats(topic("wrap"),"6H").high'),48)
  assert.equal(d.run('stats(topic("wrap"),"6H").mean'),'22.8')
  assert.ok(d.run('data.every(t=>total(posts[data.indexOf(t)])>0)'))
  assert.equal(d.run('new Set(angles.map(a=>concept(topic("wrap"),a)[0])).size'),3)
})
test('Research · gap → idea → selected evidence → export → existing draft',()=>{
  const d=demo()
  const panel=()=>d.get('#lab').innerHTML
  const change=(id,value)=>d.events.change({target:{id,value}})
  d.go('Research')
  assert.match(panel(),/80%/)
  change('peer','Daybreak')
  d.click('',{gap:'wrap'})
  d.click('',{angle:'Counterpoint'})
  assert.match(panel(),/numbers behind/)
  d.click('',{desk:'Deep dive'})
  change('source','Note 2')
  change('intent','Check risk')
  const text=d.run('reportText(topic("wrap"))')
  assert.match(text,/Library bulletin/)
  assert.doesNotMatch(text,/Shop display/)
  assert.match(text,/Only one selected account/)
  change('intent','Find whitespace')
  assert.match(panel(),/Verify demand/)
  d.run('drafts.set("wrap","My original draft")')
  d.click('collect')
  d.go('Research');d.click('collect')
  assert.ok(d.run('drafts.get("wrap").startsWith("My original draft")'))
  assert.equal(d.run('drafts.get("wrap").split("FICTIONAL RESEARCH").length'),2)
  d.go('Research');change('study','notes')
  assert.equal(d.run('desk.source'),'All notes')
  d.click('',{desk:'Perspectives'})
  assert.match(panel(),/One source only/)
  d.click('',{desk:'Analytics'})
  change('window','30D')
  d.click('',{analytic:'wrap'})
  assert.match(panel(),/1440 minutes/)
  d.click('askResearch')
  assert.equal(d.run('subject'),'wrap')
})
test('Morning brief respects exclusions and watch priority without changing editorial picks',()=>{
  const d=demo()
  d.run('watch.add("notes");profile.exclude="books"')
  d.go('Briefing')
  assert.equal(d.run('picksToday()[0].id'),'notes')
  assert.ok(d.run('picksToday().every(x=>x.category!=="Books")'))
  assert.match(d.list(),/Blind dates/)
  d.click('',{study:'notes'})
  assert.equal(d.run('desk.tab'),'Deep dive')
  d.get('#scenario').value='Partial'
  d.get('#scenario').onchange()
  assert.equal(d.get('#lab').innerHTML,'')
  d.click('reset')
  assert.equal(d.run('desk.id'),'wrap')
})
test('Review · bounded escaped history and invalidation on revision',()=>{
  const d=demo()
  d.click('pitch')
  d.get('#role').value='Editor'
  d.get('#role').closest=()=>({})
  d.get('#note').value='<img onerror=bad>'
  for(let i=0;i<10;i++)d.click('',{review:'Approved'})
  assert.equal(d.run('reviews.get("wrap").log.length'),8)
  assert.doesNotMatch(d.detail(),/<img/)
  d.input({target:{id:'draft',value:'Revised'}})
  assert.equal(d.run('reviews.get("wrap").status'),'Draft')
  d.click('reset')
  assert.equal(d.run('reviews.size'),0)
})

function scanner(){
  const d=demo()
  return (rows=records,hour=9,limit=6)=>JSON.parse(d.run('JSON.stringify(scanRows('+JSON.stringify(rows.map(r=>({scan:'2026-06-12T09:00Z',...r})))+','+hour+','+limit+'))'))
}
test('engine · independent review survives rank changes and preserves inputs',()=>{
  const scan=scanner(), original=JSON.stringify(records)
  const results=scan()
  assert.deepEqual(results.map(x=>x.rank),[1,2,3,4,5,6,null])
  assert.deepEqual(results.filter(x=>x.reason==='Review').map(x=>x.id),['wrap','walk','receipt'])
  assert.deepEqual(scan([...records].reverse()),results)
  assert.deepEqual(scan(records,9,1).map(x=>x.reason),results.map(x=>x.reason))
  assert.equal(JSON.stringify(records),original)
})
test('engine · inclusive cutoff, exclusive expiry, no future observations',()=>{
  const scan=scanner()
  const a=scan(records,8).find(x=>x.id==='receipt')
  assert.equal(a.n,5)
  assert.equal(a.reason,'Limited support')
  assert.deepEqual(a.notes.map(n=>n[0]),['07:46'])
  const t={...records[0],sources:[['07:00','expired','a'],['09:00','Final','b'],['08:59',' final ','c']]}
  assert.deepEqual(scan([t])[0].notes,[t.sources[1]])
  assert.equal(scan([t])[0].reason,'Limited support')
  assert.equal(scan([t],4)[0].reason,'Unknown momentum')
})
test('engine · reject bad envelopes, malformed observations and collisions',()=>{
  const scan=scanner(),r=records[0]
  for(const bad of [{id:''},{scan:'other'},{series:[1]},{series:[1,2,3,4,5,-1]},{sources:[['09:01','a','b']]},{sources:[['08:21','a','']]}])
    assert.equal(scan([{...r,...bad}]),null)
  for(const args of [[[r,r]],[Array(101).fill(r)],[[r],10],[[r],9,21]])assert.equal(scan(...args),null)
  assert.deepEqual(scan([]),[])
})
test('engine · weak growth, missing baseline and first sightings never advance',()=>{
  const scan=scanner()
  for(const [a,b,reason] of [[5,9,'Below threshold'],[10,14,'Below threshold'],[10,15,'Review'],[0,15,'Unknown momentum'],[null,45,'Unknown momentum'],[25,null,'Unknown momentum']]){
    const [x]=scan([{...records[0],series:[1,2,3,4,a,b]}])
    assert.equal(x.reason,reason)
    if(b===null)assert.equal(x.rank,null)
  }
})
test('engine · panel state, selection and recovery respect edition readiness',()=>{
  const d=demo()
  d.go('Research');d.click('',{desk:'Engine'})
  const panel=()=>d.get('#lab').innerHTML
  assert.match(panel(),/0 rank differences/)
  d.events.change({target:{id:'study',value:'receipt'}})
  assert.match(panel(),/Cafe board/)
  d.events.change({target:{id:'hour',value:'8'}})
  assert.doesNotMatch(panel(),/Cafe board/)
  for(const mode of ['Quiet','Stale','Partial']){
    d.get('#scenario').value=mode;d.run('render()')
    assert.equal(panel(),'')
  }
  d.get('#scenario').value='Complete';d.go('Billboard')
  assert.equal(d.run('rows(page,"Complete","All categories","").map(t=>t.id).join()'),'wrap,walk,coffee,notes,garden,loops')
})

// Test-only envelope. Public responses alone do not establish generation identity.
const cutoff='2026-06-12T09:00Z'
function frozenBatch(size){
  const observations=Array.from({length:size},(_,i)=>({
    id:'item-'+i,generation:'demo-1',scan:cutoff,series:[1,2,3,4,5,60-i],
    sources:[['08:40','Example','Fictional note']]
  }))
  const zeros=keys=>Object.fromEntries(keys.map(key=>[key,0]))
  const schemas=JSON.parse(read('../docs/openapi.yaml')).components.schemas
  const data=observations.map(({id},i)=>({
    slug:id,rank:i+1,name:'Example '+i,category:'INTERNET',score:80-i,
    change:'NEW',status:'RISING',confidence_tier:'low',reason:'fixture',
    started:cutoff,vibe:'example',quality:zeros(schemas.TrendQuality.required),
    provenance:{publisher_count:1,platform_count:1,signal_count:1},
    chart:{movement:'new'},sources:null,
    perspective:{...zeros(schemas.Perspective.required),note:'unrated'}
  }))
  for(const trend of data)for(const key of schemas.Trend.required)assert.ok(key in trend,key)
  return JSON.stringify({generation:'demo-1',cutoff,complete:true,response:{data},observations})
}
function compareFrozen(bytes,scan){
  const b=JSON.parse(bytes)
  if(b.generation!=='demo-1'||b.cutoff!==cutoff||b.complete!==true||
     !Array.isArray(b.response?.data)||!Array.isArray(b.observations)||
     b.observations.some(x=>!x||x.generation!==b.generation||x.scan!==cutoff))return 'incomparable'
  const out=scan(b.observations,9,20)
  if(!out)return 'incomparable'
  const ranks=out.filter(x=>x.rank)
  const control=b.response.data
  return ranks.length===control.length&&ranks.every((x,i)=>
    x.id===control[i]?.slug&&x.rank===control[i].rank)?'rank match':'difference'
}
test('matched replay · full, short, empty and deliberate rank/order changes',()=>{
  const scan=scanner()
  for(const n of [20,3,0])assert.equal(compareFrozen(frozenBatch(n),scan),'rank match')
  const b=JSON.parse(frozenBatch(20))
  b.observations.reverse()
  assert.equal(compareFrozen(JSON.stringify(b),scan),'rank match')
  b.response.data[0].rank=2
  assert.equal(compareFrozen(JSON.stringify(b),scan),'difference')
  b.response.data[0].rank=1
  b.response.data.reverse()
  assert.equal(compareFrozen(JSON.stringify(b),scan),'difference')
})
test('matched replay · no credit for unknown, stale, incomplete or mixed packets',()=>{
  const scan=scanner(),b=JSON.parse(frozenBatch(3))
  for(const patch of [{generation:null},{cutoff:'2026-06-12T08:00Z'},{complete:false},{response:{data:null}},{observations:[{...b.observations[0],generation:'other'}]},{observations:[{...b.observations[0],scan:'other'}]}])
    assert.equal(compareFrozen(JSON.stringify({...b,...patch}),scan),'incomparable')
})
