import test from 'node:test'
import assert from 'node:assert/strict'
import {createHash} from 'node:crypto'
import vm from 'node:vm'
import {fullChart} from './full-chart.mjs'
import {practiceBriefs} from './briefs.mjs'
import {publisher,policy,readEdition,controlBytes} from './edition.mjs'
import {cutoff,fixture,submit,replayOutage,pairedView,scenarios,billboardPage,inline,original} from './edition-fixtures.mjs'
import {comparisonPage} from './compare.mjs'

function chart(size) {
  const p=fixture()
  const seed=p.rows[0]
  p.rows=Array.from({length:size},(_,i)=>{
    const row=structuredClone(seed)
    const id='test-'+i
    row.id=id
    row.chart={...row.chart,name:'Fictional topic '+i,rank:i+1,slug:id,score:85}
    row.evidence=row.evidence.map((note,j)=>({...note,id:id+'-'+j,origin:id+'-'+j,topic:id}))
    return row
  })
  p.zeroEligible=size===0
  return p
}

test('edition · preserve all ten fields, positions, ties, IDs and citations at 20, 3 and verified zero',()=>{
  for(const size of [20,3,0]){
    const p=chart(size),before=JSON.stringify(p),store=publisher()
    assert.equal(submit(store,p),'published')
    const view=store.read(p.published)
    assert.equal(view.state,size?'current':'quiet')
    assert.equal(view.canAlert,!!size)
    const pair=pairedView(view,p.published)
    assert.equal(pair.result,'published fields match')
    assert.equal(pair.before,size)
    assert.deepEqual(JSON.parse(pair.control.bytes).data,p.rows.map(row=>row.chart))
    assert.deepEqual(JSON.parse(pair.candidate.bytes),JSON.parse(pair.control.bytes))
    const {cards}=readEdition(view.edition.packet)
    assert.deepEqual(cards.map(c=>c.id),p.rows.map(r=>r.id))
    for(const [i,c] of cards.entries()){
      assert.equal(Object.keys(p.rows[i].chart).length,10)
      assert.deepEqual(c.notes,p.rows[i].evidence)
      assert.ok(c.notes.some(n=>n.summary===c.reason))
    }
    assert.equal(view.edition.digest,createHash('sha256').update(before).digest('hex'))
    assert.equal(JSON.stringify(p),before)
    assert.throws(()=>view.edition.packet.rows.push({}),TypeError)
    p.rows=[]
    assert.equal(view.edition.packet.rows.length,size)
  }
})

test('edition · frozen default order, immutable cache after failover',()=>{
  const p=fixture(),store=publisher(),serialized=controlBytes(p)
  assert.deepEqual(p.rows.map(x=>x.id),['wrap','walk','coffee','notes','garden','loops'])
  assert.equal(createHash('sha256').update(serialized).digest('hex'),'4488da64af876e343cf6a2fa2da0d44e2e33f6214bab09f5be2b40da7fd9e3ee')
  assert.equal(submit(store,p,p.published,'after-commit'),'published')
  const first=store.read(p.published)
  store.restart()
  assert.deepEqual(first,store.read(p.published))
  assert.equal(store.begin(p.slot,'b','retry'),null)
  assert.equal(store.begin(p.slot-1,'b','earlier'),null)
  assert.deepEqual(scenarios(),scenarios())
})

test('edition · A publishes, B succeeds without clusters, C uses old coverage, D cancels',()=>{
  const store=publisher(),first=fixture(cutoff-3600000)
  assert.equal(submit(store,first),'published')
  const accepted=store.read(first.published).edition
  const b=first.slot+120000
  assert.equal(store.finish(store.begin(b,'fixture','b'),null,b,'no-shortlist'),'no-shortlist')
  assert.equal(store.read(b).state,'degraded')
  assert.equal(store.read(b).canAlert,false)
  assert.deepEqual(store.read(b).edition,accepted)
  const c=fixture()
  for(const s of Object.values(c.coverage)) s.polled=s.through=first.slot
  assert.equal(submit(store,c),'source-age')
  assert.equal(store.read(c.slot).state,'stale')
  assert.deepEqual(store.read(c.slot).edition,accepted)
  const d=c.slot+120000
  assert.equal(store.finish(store.begin(d,'fixture','d'),null,d,'cancelled'),'cancelled')
  assert.equal(store.read(d).state,'unavailable')
  assert.equal(store.attempt().result,'cancelled')
  assert.equal(store.read(d).edition,null)
})

test('edition · failed attempts never promote a chart or publish quiet',()=>{
  for(const fault of ['no-shortlist','snapshot-error','before-commit','cancelled']){
    const p=fixture(),store=publisher()
    assert.equal(submit(store,p,p.published,fault),fault)
    assert.deepEqual(store.read(p.published),{state:'unavailable',edition:null,canAlert:false})
    assert.equal(submit(store,p),'published')
    const t=p.slot+30000,lease=store.begin(t,'new','next')
    assert.equal(store.finish(lease,null,t,fault),fault)
    const view=store.read(t)
    assert.equal(view.edition.packet.cutoff,p.cutoff)
    assert.equal(view.edition.packet.published,p.published)
    assert.equal(view.state,'degraded')
    assert.equal(view.canAlert,false)
    assert.equal(pairedView(view,t).result,'incomparable')
  }
})

test('edition · same-slot interleaving fences the older lease, including late errors',()=>{
  const store=publisher(),a=fixture(),b={...a,writer:'writer-b'}
  const leaseA=store.begin(a.slot,a.writer,a.attempt)
  const leaseB=store.begin(b.slot,b.writer,b.attempt)
  assert.equal(store.finish(leaseA,JSON.stringify(a),a.published),'fenced')
  assert.equal(store.finish(leaseB,JSON.stringify(b),b.published),'published')
  for(const token of [leaseB,leaseA,{...leaseB},null]){
    assert.equal(store.finish(token,null,b.published,'cancelled'),'fenced')
  }
  assert.equal(store.read(b.published).state,'current')
  assert.equal(store.read(b.published).edition.packet.writer,b.writer)
})

test('edition · stale, display cutoff and source expiry have independent clocks',()=>{
  const s=publisher(),p=fixture()
  submit(s,p)
  assert.equal(s.read(p.published-1).state,'unavailable')
  assert.equal(s.read(p.cutoff+policy.ages['note-index']).state,'current')
  const expired=s.read(p.cutoff+policy.ages['note-index']+1)
  assert.equal(expired.state,'degraded')
  assert.deepEqual(expired.gaps,['note-index'])
  assert.equal(s.read(p.cutoff+policy.fresh+1).state,'stale')
  assert.equal(s.read(p.cutoff+policy.display).state,'stale')
  assert.equal(s.read(p.cutoff+policy.display+1).state,'unavailable')
})

test('edition · reject malformed, partial, over-budget and mixed evidence without overwriting',()=>{
  const mutations=[
    p=>{p.generation='foreign'},p=>{delete p.schema},p=>{p.rules='another'},
    p=>{p.complete=false},p=>{p.cutoff++},p=>{p.published++},
    p=>{delete p.coverage['note-index']},p=>{p.coverage['note-index'].generation='other'},
    p=>{p.coverage['note-index'].through=0},p=>{p.coverage['hourly-counts'].through--},p=>{p.coverage['hourly-counts'].complete=false},
    p=>{p.coverage['hourly-counts'].polled+=5000},
    p=>{p.rows.pop();p.zeroEligible=true},p=>{p.rows=[]},p=>{p.rows=chart(21).rows},
    p=>{p.rows[0].generation='wrong'},p=>{p.rows[0].chart.rank=3},p=>{p.rows[0].chart.score=-1},
    p=>{p.rows[0].id=p.rows[1].id},p=>{p.rows[0].chart.slug=p.rows[1].chart.slug},
    p=>{p.rows[0].evidence=[]},p=>{p.rows[0].evidence[0].topic='other'},
    p=>{p.rows[0].evidence[0].generation='mixed'},p=>{p.rows[0].evidence[0].observed=p.cutoff+1},
    p=>{p.rows[0].evidence[0].id=p.rows[1].evidence[0].id},
    p=>{p.rows[0].chart.reason='The library caused sales to double.'},
    p=>{p.rows[0].chart.started='tomorrow'},p=>{p.rows[0].counts=[null,-1]},
    p=>{p.rows[0].chart.status='UNKNOWN'},p=>{p.rows[0].secret='no'},
    p=>{p.rows=[]; p.zeroEligible=true; p.coverage['note-index'].through--}
  ]
  for(const edit of mutations){
    const p=fixture(),store=publisher()
    const prior=fixture(cutoff-3600000)
    submit(store,prior)
    const before=store.read(prior.published).edition
    const lease=store.begin(p.slot,p.writer,p.attempt),now=p.published
    edit(p)
    assert.notEqual(store.finish(lease,JSON.stringify(p),now),'published',String(edit))
    assert.deepEqual(store.read(cutoff).edition,before)
  }
  for(const bytes of [null,'{','[]','null','{}','é'.repeat(policy.maxBytes/2+1)]){
    const s=publisher()
    assert.notEqual(s.finish(s.begin(cutoff,'a','b'),bytes,cutoff),'published')
    assert.equal(s.read(cutoff).state,'unavailable')
  }
})

test('reader · keep gaps unknown and suppress a mirror without losing the original',()=>{
  for(const counts of [[0,5],[null,10],[6,null],[8,0]]){
    const p=fixture(),store=publisher(),row=p.rows[0]
    row.counts=counts
    row.evidence.push({...row.evidence[0],id:'mirror',title:'Syndicated copy'})
    assert.equal(submit(store,p),'published')
    const card=readEdition(store.read(p.published).edition.packet).cards[0]
    assert.equal(card.notes.length,2)
    assert.equal(card.movement,counts[1]===0?-100:null)
  }
})

test('reader · same cutoff across visible statements, limits, citations and comparison payloads',()=>{
  const states=scenarios()
  assert.deepEqual(Object.values(states).map(s=>s.state),['current','current','current','current','quiet','degraded','degraded','stale','unavailable',...Array(6).fill('degraded')])
  assert.equal(states.Current.cards[0].movement,66)
  assert.equal(states.Earlier.cards[0].movement,45)
  assert.match(JSON.stringify(states.Current.cards[0]),/Library bulletin/)
  assert.doesNotMatch(JSON.stringify(states.Earlier),/Library bulletin|Two branches|08:34|checkout rates/)
  const three=states['Three examples'].cards
  assert.deepEqual(three.map(t=>t.category),['Recurring format','Announcement','Weak signal'])
  assert.equal(three[2].movement,null)
  assert.equal(states.Quiet.cards.length,0)
  assert.notEqual(states.Quiet.generation,states.Current.generation)
  for(const name of ['Partial','Stale','No candidates']){
    assert.equal(states[name].digest,states.Current.digest)
    assert.equal(states[name].comparison.result,'incomparable')
  }
  assert.deepEqual(states.Unavailable.cards,[])
  assert.equal(states.Unavailable.digest,null)
})

test('staging · reader and comparison use the same immutable fixture, no external integrations',()=>{
  const html=billboardPage(),compare=comparisonPage()
  assert.ok(html.startsWith(original.split('</html>')[0]))
  const script=html.split('<script>').at(-1).split('</script>')[0]
  new vm.Script(script)
  assert.ok(html.includes(scenarios().Current.digest))
  assert.ok(compare.includes(scenarios().Current.digest))
  assert.doesNotMatch(script,/\b(fetch|XMLHttpRequest|localStorage|sessionStorage|sendBeacon|WebSocket)\b/)
  assert.doesNotMatch(inline(['</script>']),/</)
})

// Exercise generated reader handlers in Node even when a browser is absent.
// The DOM double makes no claim about layout, focus or accessibility.
function reader() {
  const elements=new Map()
  let focused
  function element(tag) {
    return {
      tag,children:[],dataset:{},attrs:{},value:'',isConnected:true,
      focus(){focused=this},select(){focused=this},scrollIntoView(){},
      append(child){
        this.children.push(child)
        if(child.tag==='option' && this.children.length===1)this.value=child.textContent
      },
      addEventListener(){},setAttribute(k,v){this.attrs[k]=v},
      replaceChildren(){this.children=[]}
    }
  }
  const get=id=>{
    if(!elements.has(id))elements.set(id,element('container'))
    return elements.get(id)
  }
  const document={createElement:element,getElementById:get,querySelector:get}
  const location={hash:'#reader',origin:'https://preview.invalid',pathname:'/',search:'?omit'}
  const code=billboardPage().split('<script>').at(-1).split('</script>')[0]
  const history={replaceState(_state,_title,path){location.hash=path}}
  const events={}
  const window={scrollY:101,scrollTo(_x,y){this.scrollY=y},addEventListener(k,fn){events[k]=fn}}
  vm.runInNewContext(code,{location,document,history,window},{timeout:1000})
  return {get,location,focus:()=>focused,window,
    browse(hash){location.hash=hash;events.hashchange()},
    select(label){get('rehearsal').value=label;get('rehearsal').onchange()}}
}
test('reader · generated handlers isolate decisions and preserve the exact dated fallback',()=>{
  const {get,select}=reader()
  const first=()=>get('edition-cards').children[0].children[1]
  const decision=()=>first().children.find(c=>c.className==='choices')?.children[0]
  assert.equal(get('reader').hidden,false)
  assert.equal(get('brief').hidden,false)
  assert.equal(get('brief-brand').children.length,6)
  assert.match(JSON.stringify(get('directions')),/Weekend readers/)
  get('brief-brand').value='Walking club'
  get('brief-brand').onchange()
  assert.match(JSON.stringify(get('directions')),/New walkers/)
  assert.equal(get('main.wrap').hidden,true)
  assert.equal(get('edition-cards').children.length,6)
  assert.equal(get('first-moves').children.length,3)
  const fingerprint=get('fingerprint').textContent
  decision().onclick()
  assert.match(first().children.at(-1).textContent,/Pitch .*Library bulletin/)
  select('Earlier')
  assert.equal(get('brief').hidden,true)
  assert.equal(get('directions').children.length,0)
  assert.doesNotMatch(JSON.stringify(first()),/Library bulletin|Two branches/)
  assert.equal(decision().attrs['aria-pressed'],'false')
  select('Current')
  assert.equal(decision().attrs['aria-pressed'],'true')
  assert.equal(get('fingerprint').textContent,fingerprint)
  decision().onclick()
  assert.equal(decision().attrs['aria-pressed'],'false')
  select('Three examples')
  assert.match(JSON.stringify(get('first-moves')),/Unknown/)
  for(const name of ['No candidates','Partial','Stale']){
    select(name)
    assert.equal(decision(),undefined)
    assert.equal(get('fingerprint').textContent,fingerprint)
    assert.equal(get('edition-state').dataset.warning,'true')
  }
  select('Quiet')
  assert.equal(get('edition-cards').children.length,0)
  assert.match(get('edition-state').textContent,/Verified quiet/)
  select('Unavailable')
  assert.equal(get('edition-cards').children.length,0)
  assert.match(get('edition-state').textContent,/Unavailable/)
})

test('reader · 30 repeatable publication and restore cycles preserve positions and bounds',()=>{
  // This tests the in-memory contract only. It is not a constrained Go soak test.
  const hashes=new Map()
  for(let i=0;i<30;i++){
    const n=[0,3,20][i%3],store=publisher(),p=chart(n)
    const fault=i%2?'after-commit':null
    assert.equal(submit(store,p,p.published,fault),'published')
    const a=store.read(p.published)
    if(hashes.has(n))assert.equal(a.edition.digest,hashes.get(n))
    hashes.set(n,a.edition.digest)
    store.restart()
    assert.deepEqual(store.read(p.published),a)
    assert.equal(pairedView(a,p.published).after,n)
    assert.equal(store.read(p.cutoff+policy.display+1).canAlert,false)
  }
  assert.equal(new Set(hashes.values()).size,3)
})

test('briefs · six fictional audiences, three cited choices each, no public rank or cutoff change',()=>{
  const {Current,Partial}=scenarios()
  const data=JSON.parse(original.match(/id="edition">([\s\S]*?)<\/script>/)[1])
  const before=structuredClone(Current),briefs=practiceBriefs(Current,data)
  assert.equal(new Set(briefs.map(b=>b.brand)).size,6)
  for(const b of briefs){
    assert.equal(b.deadline-Current.cutoff,3600000)
    assert.equal(b.revisit-Current.cutoff,48*3600000)
    assert.deepEqual(b.options.map(o=>o.decision),['Pitch','Watch','Pass'])
    assert.equal(new Set(b.options.map(o=>o.id)).size,3)
    for(const o of b.options){
      const card=Current.cards.find(c=>c.id===o.id)
      assert.ok(card.notes.some(note=>note.id===o.source && note.observed<=Current.cutoff))
      assert.ok(o.suggestion && o.trigger && card.limit)
    }
  }
  assert.deepEqual(practiceBriefs(Partial,data),[])
  assert.deepEqual(Current,before)
  Current.cards[0].notes=[]
  assert.throws(()=>practiceBriefs(Current,data),/Uncited/)
})

test('edition · a rejected future slot cannot block recovery or revive a previous writer',()=>{
  const store=publisher(),p=fixture()
  const bad=store.begin(p.slot+3600000,'stalled','future')
  assert.equal(store.finish(bad,JSON.stringify(p),p.published),'identity')
  assert.equal(submit(store,p),'published')
  assert.equal(store.finish(bad,null,p.published,'cancelled'),'fenced')
  assert.equal(store.read(p.published).state,'current')
})

test('reader · a reordered note array cannot move a saved decision to a different citation',()=>{
  const p=fixture(),store=publisher()
  p.rows[0].evidence.reverse()
  assert.equal(submit(store,p),'published')
  const first=readEdition(store.read(p.published).edition.packet).cards[0]
  assert.notEqual(first.notes.at(-1).id,first.sourceID)
  assert.equal(first.notes.find(n=>n.id===first.sourceID).title,'Library bulletin')
})

test('edition · restart invalidates even a matching pre-restart lease, preserving only the prior commit',()=>{
  for(const prior of [false,true]){
    const store=publisher(),a=fixture(cutoff-3600000),b=fixture()
    if(prior)assert.equal(submit(store,a),'published')
    const previous=store.read(a.published).edition
    const begin=()=>store.begin(b.slot,b.writer,b.attempt)
    const old=begin()
    store.restart()
    assert.equal(store.attempt().result,'interrupted')
    const pending=store.read(a.published+120000)
    assert.deepEqual(pending.edition,previous)
    assert.equal(pending.state,prior?'degraded':'unavailable')
    assert.equal(pending.canAlert,false)
    const bytes=JSON.stringify(b)
    assert.equal(store.finish(old,bytes,b.published),'fenced')
    const fresh=begin()
    assert.equal(store.finish(old,bytes,b.published),'fenced')
    assert.equal(store.finish(fresh,bytes,b.published),'published')
    assert.equal(store.finish(fresh,bytes,b.published),'fenced')
    assert.equal(store.read(b.published).edition.packet.cutoff,b.cutoff)
  }
})

test('coverage · six distinct gaps keep the last complete generation until a full recovery',()=>{
  const views=scenarios()
  const labels=['Scheduled pause','Timeout','Rate limit','Invalid response','Empty response','Stale response']
  assert.throws(()=>replayOutage('Unrecognized'),RangeError)
  for(const label of labels){
    const {now,metrics:m,fallback,recovered}=replayOutage(label)
    const view=views[label]
    assert.equal(view.digest,views.Earlier.digest)
    assert.equal(view.comparison.result,'incomparable')
    assert.equal(fallback.canAlert,false)
    assert.equal(fallback.state,'degraded')
    assert.equal(m.through,views.Earlier.cutoff)
    assert.equal(now-m.through,120000)
    assert.equal(m.lastAttempt,label==='Scheduled pause'?m.lastComplete:now)
    assert.ok(m.newest<=m.through)
    assert.equal(m.accepted,label==='Empty response'?0:null)
    assert.equal(m.rejected,label==='Invalid response'?1:label==='Empty response'?0:null)
    assert.equal(recovered.state,'current')
    assert.equal(recovered.edition.digest,views.Current.digest)
    assert.notEqual(recovered.edition.digest,view.digest)
    assert.ok(recovered.edition.packet.coverage[m.source].through>now)
  }
})

test('reader · impaired windows never show a percentage or treat missing volume as zero',()=>{
  const {get,select}=reader()
  for(const [label,v] of Object.entries(scenarios())){
    if(!['degraded','stale'].includes(v.state))continue
    select(label)
    assert.equal(get('gap').hidden,!v.metrics)
    assert.doesNotMatch(JSON.stringify(get('first-moves')),/%/)
    for(const item of get('edition-cards').children){
      assert.equal(item.children[1].children[2].textContent,'Last published position · Change unknown')
    }
    if(v.metrics)assert.match(get('gap-counts').textContent,/Audience activity is unknown/)
  }
  select('Current')
  assert.equal(get('gap-clocks').textContent,'')
  assert.equal(get('gap-counts').textContent,'')
})

test('full chart · every reason points to its own observation, with no inferred growth or seed mutation',()=>{
  const seed=fixture(),copy=structuredClone(seed)
  const p=fullChart(seed),store=publisher()
  assert.deepEqual(seed,copy)
  assert.notEqual(p.generation,seed.generation)
  assert.equal(submit(store,p),'published')
  const view=store.read(p.published)
  const {cards,bytes}=readEdition(view.edition.packet)
  assert.deepEqual(JSON.parse(bytes),JSON.parse(controlBytes(p)))
  assert.equal(cards.length,20)
  assert.equal(new Set(cards.map(t=>t.name)).size,20)
  assert.equal(cards.flatMap(t=>t.notes).length,26)
  assert.deepEqual(cards.filter(t=>t.movement===null).map(t=>t.rank),[7,11,16,20])
  for(const [i,t] of cards.entries()){
    assert.equal(t.rank,i+1)
    const n=t.notes.find(n=>n.id===t.sourceID)
    assert.equal(n.summary,t.reason)
    assert.equal(n.topic,t.id)
    assert.equal(n.generation,p.generation)
    assert.ok(n.observed<=p.cutoff)
    assert.ok(t.limit)
  }
  p.rows[0].evidence.pop()
  assert.equal(submit(publisher(),p),'claim')
  assert.equal(submit(publisher(),fullChart(seed)),'published')
})

test('full chart · search preserves source links and rank, shorter replay drops the prior query',()=>{
  const {get,select,location}=reader()
  select('Twenty topics')
  assert.equal(location.hash,'#reader/top-20')
  const rows=get('edition-cards').children
  assert.equal(rows.length,20)
  const digest=scenarios()['Twenty topics'].digest
  for(const row of rows){
    const body=row.children[1],title=body.children[1].children[0],source=body.children[3].children[0]
    assert.equal(title.href,'#reader/top-20/'+row.dataset.topic+'/'+digest)
    assert.equal(source.href,title.href)
    assert.match(source.textContent,/^\[[12]\] Source$/)
  }
  const query=get('reader-query')
  query.value='  POCKET KITES '
  query.oninput()
  assert.deepEqual(rows.filter(r=>!r.hidden).map(r=>r.dataset.topic),['pocket-kites'])
  assert.equal(rows.at(-1).children[0].textContent,'#20')
  query.value='no matching name'
  query.oninput()
  assert.match(get('matches').textContent,/No matching topics/)
  select('Three examples')
  assert.equal(location.hash,'#reader/three-examples')
  assert.equal(query.value,'')
  assert.equal(get('edition-cards').children.length,3)
  select('Partial')
  assert.equal(get('edition-cards').children[0].children[1].children[1].children.length,0)
})

test('full chart · all 20 detail pages focus the cited record and share only their pinned public route',async()=>{
  const {get,focus,window,browse,select}=reader()
  const all=n=>[n,...n.children.flatMap(all)]
  const detail=get('topic-view')
  select('Twenty topics')
  const views=scenarios(),full=views['Twenty topics']
  for(const [i,card] of get('edition-cards').children.entries()){
    const t=full.cards[i]
    const target=all(card).find(n=>n.className==='citation')
    target.onclick({})
    browse(target.href)
    assert.equal(detail.hidden,false)
    assert.equal(focus().textContent,t.name)
    const controls=all(detail)
    controls.find(n=>n.className==='link').onclick()
    assert.equal(focus().dataset.source,t.sourceID)
    assert.equal(focus().children[1].textContent,t.reason)
    await controls.find(n=>n.textContent==='Copy link').onclick()
    assert.equal(focus().value,'https://preview.invalid/'+target.href)
    for(let visit=0;visit<2;visit++){
      if(visit)browse(target.href)
      browse('#reader/top-20')
      assert.equal(focus(),target)
      assert.equal(window.scrollY,101)
    }
  }
  for(const wrong of ['#reader/top-20/pocket-kites/'+views.Current.digest,'#reader/partial/wrap/'+views.Current.digest,
    '#reader/not-a-replay','#reader/top-20/missing/'+full.digest]){
    browse(wrong)
    assert.ok(all(detail).some(n=>n.textContent==='Topic unavailable'))
    assert.ok(!all(detail).some(n=>n.className==='proof'||n.tag==='button'))
  }
})
