// Offline publisher model. Accept only a bounded, closed fictional schema, never
// response metadata supplied by the file viewer. All times are UTC milliseconds.
import {createHash} from 'node:crypto'
import {readChart} from './snapshot.mjs'

const minute = 60_000
export const policy = Object.freeze({
  maxRows:20, maxBytes:128 * 1024, fresh:15 * minute, display:60 * minute,
  // Explicit test budgets. These say nothing about real source polling.
  ages:Object.freeze({'note-index':10 * minute, 'hourly-counts':15 * minute})
})

const exact = (x,keys) => x !== null && typeof x === 'object' && !Array.isArray(x)
  && Object.keys(x).length === keys.length && keys.every(k=>Object.hasOwn(x,k))
const text = (v,limit=320) => typeof v==='string' && v.trim() && v.length<=limit
const key = v => text(v,64) && /^[a-z0-9-]+$/.test(v)
const clock = t => Number.isSafeInteger(t) && t>0 && t<=8.64e15
const sha = bytes => createHash('sha256').update(bytes).digest('hex')
const freeze = obj => {
  if(obj && typeof obj==='object') {
    for(const v of Object.values(obj)) freeze(v)
    Object.freeze(obj)
  }
  return obj
}
const slots = ['slot','writer','attempt']
const header = ['schema','rules','generation','cutoff','published','complete','zeroEligible','coverage','rows',...slots]
const columns = ['slug','name','category','rank','score','change','status','confidence_tier','reason','started']
const lifecycle = ['EMERGING','RISING','BREAKING','PEAKING','COOLING','RESURFACING']

export function editionID({slot,attempt}) {
  return 'edition-'+slot+'-'+attempt
}

function check(p, lease, now) {
  if(!exact(p,header) || p.schema!=='edition-fixture-1' || p.rules!=='billboard-fixture-1' ||
    !key(p.generation) || p.generation!==editionID(lease) || slots.some(k=>p[k]!==lease[k])) return 'identity'
  if(!clock(now) || !clock(p.cutoff) || !clock(p.published) || p.slot!==p.cutoff ||
    p.cutoff>p.published || p.published>now || now-p.cutoff>policy.fresh) return 'clock'
  if(p.complete!==true || !exact(p.coverage,Object.keys(policy.ages))) return 'partial'
  for(const [name,limit] of Object.entries(policy.ages)) {
    const s=p.coverage[name]
    if(!exact(s,['generation','complete','polled','through']) || s.complete!==true ||
      s.generation!==p.generation || !clock(s.polled) || !clock(s.through) ||
      s.through>s.polled || s.through>p.cutoff || s.polled>p.published) return 'coverage'
    if(now-s.through>limit || now-s.polled>limit) return 'source-age'
  }
  if(!Array.isArray(p.rows) || p.rows.length>policy.maxRows ||
     p.zeroEligible!==(p.rows.length===0)) return 'roster'
  // Both mock series describe complete windows ending exactly at the cutoff.
  // A recent poll cannot fill an absent interval.
  if(Object.values(p.coverage).some(s=>s.through!==p.cutoff))return 'coverage'
  const ids=new Set(), notes=new Set()
  for(const row of p.rows) {
    if(!exact(row,['id','generation','chart','evidence','limit','counts']) ||
      row.generation!==p.generation || !key(row.id) || ids.has(row.id) || !text(row.limit)) return 'row'
    ids.add(row.id)
    const c=row.chart
    if(!exact(c,columns) || !key(c.slug) || !lifecycle.includes(c.status) ||
      !['name','reason','category','change','confidence_tier','started'].every(k=>text(c[k])) ||
      !Array.isArray(row.counts) || row.counts.length!==2 ||
      row.counts.some(n=>n!==null && (!Number.isSafeInteger(n) || n<0 || n>1e9))) return 'chart'
    if(!Array.isArray(row.evidence) || !row.evidence.length || row.evidence.length>8) return 'evidence'
    const origins=new Set()
    let supported=false
    for(const e of row.evidence) {
      if(!exact(e,['id','topic','generation','title','observed','summary','origin']) ||
        !key(e.id) || notes.has(e.id) || !key(e.origin) || !text(e.title,100) || !text(e.summary) ||
        e.topic!==row.id || e.generation!==p.generation || !clock(e.observed) ||
        e.observed>p.coverage['note-index'].through) return 'evidence'
      if(!origins.has(e.origin) && e.summary===c.reason)supported=true
      notes.add(e.id)
      origins.add(e.origin)
    }
    const started=Date.parse(c.started)
    if(!supported || !clock(started) || started>p.cutoff ||
      new Date(started).toISOString()!==c.started) return 'claim'
  }
  if(!readChart(controlBytes(p)).chart) return 'chart'
  return null
}

export function controlBytes(packet) {
  return JSON.stringify({data:packet.rows.map(row=>row.chart)})
}

// This reader maps back to the public projection explicitly. It has no access
// to mutable source records, the user's decisions or a newer edition.
export function readEdition(packet) {
  const cards=packet.rows.map(({id,chart,evidence,limit,counts})=>{
    const {name,category,rank,score,slug,reason,status,started,confidence_tier,change}=chart
    const [before,after]=counts
    const movement=before && after!=null ? Math.round((after-before)*100/before) : null
    const roots=new Set()
    const notes=evidence.filter(note=>{
      if(roots.has(note.origin)) return false
      roots.add(note.origin)
      return true
    })
    return {id,name,category,rank,score,slug,reason,status,started,confidence_tier,change,
      before,after,movement,notes,limit,sourceID:notes.find(n=>n.summary===reason).id}
  })
  const data=cards.map(card=>Object.fromEntries(columns.map(k=>[k,card[k]])))
  return {cards,bytes:JSON.stringify({data})}
}

// A retained byte string models a single committed store record. Both the
// record and its digest live only in this process. This is not authentication.
export function publisher() {
  let latest, committed, cache, lastAttempt=null
  function begin(slot,writer,attempt) {
    if(!clock(slot) || !key(writer) || !key(attempt) || attempt.length>36 || (latest && slot<latest.slot) ||
      (committed && slot<=committed.slot)) return null
    latest=Object.freeze({slot,writer,attempt})
    return latest
  }
  function finish(lease,bytes,now,fault=null) {
    if(!latest || lease!==latest) return 'fenced'
    const record=result=>{
      lastAttempt=Object.freeze({lease,result})
      // Committed slots remain fenced independently. Invalid packets (even
      // from a far-future slot) cannot reserve the timeline indefinitely.
      latest=null
      return result
    }
    if(['cancelled','no-shortlist','snapshot-error','before-commit'].includes(fault)) return record(fault)
    if(fault!==null && fault!=='after-commit') return record('invalid')
    if(typeof bytes!=='string' || bytes.length>policy.maxBytes ||
      Buffer.byteLength(bytes)>policy.maxBytes) return record('size')
    let p
    try { p=JSON.parse(bytes) } catch { return record('json') }
    const reason=check(p,lease,now)
    if(reason) return record(reason)
    if(committed && (p.generation===committed.generation || p.published<committed.published)) return record('identity')
    const digest=sha(bytes)
    committed=Object.freeze({bytes,digest,slot:p.slot,generation:p.generation,published:p.published})
    cache=fault==='after-commit' ? null : freeze({packet:p,digest})
    return record('published')
  }
  function read(now) {
    const none={state:'unavailable',edition:null,canAlert:false}
    if(!committed || !clock(now) || now<committed.published || now-committed.slot>policy.display) return none
    if(!cache) {
      if(sha(committed.bytes)!==committed.digest) return none
      cache=freeze({packet:JSON.parse(committed.bytes),digest:committed.digest})
    }
    const p=cache.packet
    const gaps=Object.keys(policy.ages).filter(k=>now-p.coverage[k].through>policy.ages[k])
    const state=now-p.cutoff>policy.fresh ? 'stale'
      : lastAttempt?.result!=='published' || gaps.length ? 'degraded'
      : p.zeroEligible ? 'quiet' : 'current'
    return {state,edition:cache,gaps,canAlert:state==='current'}
  }
  function restart() {
    // Neither a cached projection nor an outstanding lease survives restart.
    // An interrupted attempt cannot qualify the last publication for alerts.
    if(latest)lastAttempt=Object.freeze({lease:latest,result:'interrupted'})
    latest=null
    cache=null
  }
  return {begin,finish,read,attempt:()=>lastAttempt,restart}
}
