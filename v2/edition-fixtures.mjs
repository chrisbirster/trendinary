// One fictional source of truth for the Billboard, reader and comparison views.
// No polling, live adapter, local file intake or production publication path.
import {practiceBriefs} from './briefs.mjs'
import {fullChart} from './full-chart.mjs'
import {explain,reviewExamples} from './claims.mjs'
import {readFileSync} from 'node:fs'
import {editionID,publisher,controlBytes,readEdition,policy} from './edition.mjs'
import {compareCharts} from './snapshot.mjs'

const read=file=>readFileSync(new URL(file,import.meta.url),'utf8')
export const original=read('index.html')
const topics=JSON.parse(original.match(/id="edition">([\s\S]*?)<\/script>/)[1])
const hour=3600000
export const cutoff=Date.UTC(2026,5,12,9)
const observed=time=>Date.parse('2026-06-12T'+time+':00Z')

// Counts are the existing hourly series. Scores and lifecycle names only
// exercise compatibility fields. Never infer an actual scanner score from them.
export function fixture(at=cutoff) {
  if(at!==cutoff && at!==cutoff-hour) throw RangeError('No such fixture hour')
  const attempt=at===cutoff?'scan-09':'scan-08'
  const generation=editionID({slot:at,attempt})
  const rows=[]
  for(const t of topics) {
    if(t.rank===null) continue
    const evidence=t.sources.filter(([time])=>observed(time)<=at)
      .map(([time,title,summary],i)=>({
        id:t.id+'-'+i,origin:t.id+'-'+i,topic:t.id,generation,observed:observed(time),title,summary
      }))
    if(!evidence.length) continue
    const rank=rows.length+1
    const end=t.series.length-(cutoff-at)/hour
    rows.push({
      id:t.id,generation,counts:t.series.slice(end-2,end),evidence,
      limit:at===cutoff?t.limit:'Wider adoption is unknown at this cutoff.',
      chart:{slug:t.id,name:t.topic,category:t.category,rank,score:90-rank,
        change:'NEW',status:'RISING',confidence_tier:'EMERGING',
        reason:evidence.at(-1).summary,started:new Date(evidence[0].observed).toISOString()}
    })
  }
  const coverage=Object.fromEntries(Object.keys(policy.ages).map(k=>
    [k,{complete:true,generation,polled:at,through:at}]))
  return {slot:at,attempt,writer:'fixture',schema:'edition-fixture-1',
    rules:'billboard-fixture-1',generation,cutoff:at,published:at+1000,complete:true,
    zeroEligible:false,rows,coverage}
}

// A separate comprehension exercise, never merged with the six-row control.
function practiceEdition() {
  const p=fixture()
  p.attempt='three-examples'
  p.generation=editionID(p)
  for(const s of Object.values(p.coverage))s.generation=p.generation
  p.rows=p.rows.slice(0,3)
  const [format,event,weak]=p.rows
  for(const row of p.rows){
    row.generation=p.generation
    for(const e of row.evidence)e.generation=p.generation
  }
  format.chart.category='Recurring format'
  function example(row,id,name,category,time,title,summary,counts,limit){
    row.id=id
    row.chart={...row.chart,slug:id,name,category,reason:summary,started:new Date(observed(time)).toISOString()}
    row.evidence=[{id:id+'-note',origin:id,topic:id,generation:p.generation,
      observed:observed(time),title,summary}]
    row.counts=counts
    row.limit=limit
  }
  example(event,'festival','Festival adds a late show','Announcement','08:25','Festival programme',
    'Organizers added a second Friday reading to the festival schedule.',[8,12],
    'The update confirms a new time. It gives no reason for the change or ticket totals.')
  example(weak,'bus-maps','Hand-painted bus maps','Weak signal','08:52','Sketch club notice',
    'A sketch club invited members to illustrate a local bus route.',[null,4],
    'There is one invitation and no prior count. Participation and momentum are unknown.')
  return p
}

export function submit(store,p,now=p.published,fault=null) {
  const lease=store.begin(p.slot,p.writer,p.attempt)
  return store.finish(lease,JSON.stringify(p),now,fault)
}

export function pairedView(view,now) {
  if(!['current','quiet'].includes(view.state))return {result:'incomparable',reason:view.state}
  const p=view.edition.packet
  const side=bytes=>({bytes,generation:p.generation,cutoff:p.cutoff,complete:p.complete})
  const control=side(controlBytes(p)),candidate=side(readEdition(p).bytes)
  return {...compareCharts(control,candidate,{now,maxAgeMs:policy.fresh}),control,candidate}
}

// All events below are a scripted replay. Preserve the last complete input
// separately from the later attempt, even when a request returned no records.
const outages={
  'Scheduled pause':['note-index','The source was paused. No request was due.'],
  'Timeout':['hourly-counts','The request timed out.'],
  'Rate limit':['note-index','The source asked us to wait.'],
  'Invalid response':['hourly-counts','The response failed validation.'],
  'Empty response':['note-index','The response contained no records or coverage marker.'],
  'Stale response':['hourly-counts','The response repeated the previous window.']
}
export function replayOutage(label) {
  if(!Object.hasOwn(outages,label))throw RangeError('Unknown coverage example')
  const [source,reason]=outages[label]
  const store=publisher(),a=fixture(cutoff-hour),b=fixture()
  if(submit(store,a)!=='published')throw Error('Missing prior edition')
  const now=a.slot+120000
  const before=a.coverage[source]
  const metrics={
    source,lastAttempt:label==='Scheduled pause'?before.polled:now,
    lastComplete:before.polled,through:before.through,
    newest:source==='note-index'?Math.max(...a.rows.flatMap(r=>r.evidence.map(e=>e.observed))):before.through,
    // Count only the records inspected in this failed attempt. In particular
    // unknown volumes, an empty response and zero qualifying topics differ.
    accepted:label==='Empty response'?0:null,
    rejected:label==='Invalid response'?1:label==='Empty response'?0:null
  }
  const failed={...b,attempt:'gap',slot:now,cutoff:now,published:now,complete:false,
    rows:[],zeroEligible:false,coverage:{}}
  failed.generation=editionID(failed)
  if(submit(store,failed)!=='partial')throw Error('Missing window treated as complete')
  const fallback=store.read(now)
  store.restart()
  if(submit(store,b)!=='published')throw Error('Failed to recover')
  const recovered=store.read(b.published)
  return {now,reason,metrics,fallback,recovered}
}

export function scenarios() {
  const cases={}
  function add(label,view,now,message,metrics=null) {
    const p=view.edition?.packet
    const comparison=pairedView(view,now)
    if(p && ['current','quiet'].includes(view.state) && comparison.result!=='published fields match')
      throw Error('Projection mismatch in '+label)
    cases[label]={now,state:view.state,message,cutoff:p?.cutoff??null,published:p?.published??null,
      generation:p?.generation??null,digest:view.edition?.digest??null,comparison,
      metrics,cards:p?readEdition(p).cards:[]}
  }
  const current=publisher()
  const p=fixture()
  if(submit(current,p)!=='published')throw Error('No reference edition')
  add('Current',current.read(p.published),p.published,'The last two complete hours end at 08:00 and 09:00 UTC.')
  const earlier=publisher(),prev=fixture(cutoff-hour)
  if(submit(earlier,prev)!=='published')throw Error('Invalid earlier edition')
  add('Earlier',earlier.read(prev.published),prev.published,'Only examples available by 08:00 UTC appear here.')
  const practice=publisher()
  if(submit(practice,practiceEdition())!=='published') throw Error('Invalid practice examples')
  add('Three examples',practice.read(p.published),p.published,'Compare a recurring format, an announcement and a weak signal.')
  const full=publisher()
  if(submit(full,fullChart(p))!=='published')throw Error('Invalid full chart')
  add('Twenty topics',full.read(p.published),p.published,'Open a topic to check its sources. The count compares two hours ending at 09:00 UTC.')
  const quiet=publisher()
  const empty={...fixture(),rows:[],zeroEligible:true,attempt:'verified-quiet'}
  empty.generation=editionID(empty)
  for(const source of Object.values(empty.coverage))source.generation=empty.generation
  if(submit(quiet,empty)!=='published') throw Error('Invalid quiet example')
  add('Quiet',quiet.read(p.published),p.published,'All required inputs arrived. No topics qualified in this fictional edition.')
  const next=cutoff+120000
  if(current.finish(current.begin(next,'fixture','empty'),null,next,'no-shortlist')!=='no-shortlist')
    throw Error('Expected no new publication')
  add('No candidates',current.read(next),next,'A later attempt returned no candidates. The last published chart keeps its original time.')
  const later=next+120000
  const missing={...p,attempt:'partial',slot:later,cutoff:later,published:later,complete:false}
  missing.generation=editionID(missing)
  if(submit(current,missing)!=='partial')throw Error('Expected incomplete coverage')
  add('Partial',current.read(later),later,'One source window is incomplete. Showing the previous edition for reference only.')
  add('Stale',current.read(cutoff+policy.fresh+1),cutoff+policy.fresh+1,'This chart is too old for a decision. Newer coverage is incomplete.')
  add('Unavailable',current.read(cutoff+policy.display+1),cutoff+policy.display+1,'No edition is safe to display. Try another fictional scenario.')
  for(const label of Object.keys(outages)){
    const {now,reason,metrics,fallback,recovered}=replayOutage(label)
    const name=metrics.source==='note-index'?'Source notes':'Hourly counts'
    add(label,fallback,now,name+' · '+reason+' Movement is unknown.',metrics)
    if(recovered.edition.digest!==cases.Current.digest)throw Error('Recovery changed the reference')
  }
  return cases
}

export function inline(value) {
  return JSON.stringify(value).replaceAll('<','\\u003c')
}

export function billboardPage() {
  const states=scenarios()
  // Both views consume the committed order. Handpicked, unranked Rising
  // examples remain available only to the original concept experience.
  const ids=states.Current.cards.map(x=>x.id)
  const ranked=topics.filter(t=>t.rank!=null)
  if(ids.length!==ranked.length || ranked.some((t,i)=>t.id!==ids[i] || t.rank!==i+1))
    throw Error('Fictional register and published rows disagree')
  const checked=Object.fromEntries(Object.entries(states).map(([name,{comparison,...view}])=>{
    if(view.state==='current')view.cards=view.cards.map(card=>{
      const {notes,actions,answers,windows,status}=explain(view,card)
      if(!actions||notes.length!==card.notes.length)throw Error('Unverified fixture. Hold the edition.')
      return {...card,answers,windows,support:status}
    })
    return [name,view]
  }))
  const reader=read('reader.html')
    .replace('/*PRACTICE*/',()=>inline(practiceBriefs(states.Current,topics)))
    .replace('/*EDITION_STATES*/',()=>inline(checked))
    .replace('/*REVIEW_SAMPLES*/',()=>inline(reviewExamples(cutoff)))
  return original.replace('</html>',()=>reader+'\n</html>')
}
