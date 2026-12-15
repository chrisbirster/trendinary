// Build-time only. Sources and editorial dispositions are authored fixtures.
// No free-form answer, causal inference, remote retrieval or scoring.
import {createHash} from 'node:crypto'

const hour=3_600_000
const key=v=>typeof v==='string'&&/^[a-z0-9-]{1,64}$/.test(v)
const bounded=(s,max)=>typeof s==='string'&&s.length<=max&&s.trim().length>0
const clock=t=>Number.isSafeInteger(t)&&t>0&&t<=8.64e15
const allowed=new Set(['record','disputes','withdrawn','copy'])
const reasons={
  missing:'The supporting record is missing. The claim is unknown.',
  stale:'The supporting record falls outside this review window.',
  withdrawn:'The cited record was withdrawn. Its contents are withheld.',
  conflict:'The records disagree. The disputed detail is unknown.',
  unsupported:'The proposed explanation has no matching source.',
  impaired:'This edition cannot support a current answer.'
}
function unknown(status,notes=[]){
  return {status,reason:reasons[status],sourceID:null,notes,actions:false}
}

// Only the text of the exact, referenced record can become an observation.
// A copy can never substitute for a missing or withdrawn original. A dispute
// is an explicit editorial annotation on this single question.
export function resolveClaim({id,sourceID,generation,cutoff,state,statement,records}){
  if(!key(id)||!key(sourceID)||!key(generation)||!clock(cutoff)||
    !Array.isArray(records)||records.length>8)throw Error('Invalid claim envelope')
  if(state!=='current')return unknown('impaired')
  const seen=new Set(),roots=new Set(),notes=[]
  let selected,conflict=false
  for(const n of records){
    if(!n||!key(n.id)||!key(n.origin)||seen.has(n.id)||!allowed.has(n.kind)||
      n.topic!==id||n.generation!==generation||!clock(n.observed)||n.observed>cutoff)
      throw Error('Invalid claim evidence')
    seen.add(n.id)
    if(n.id===sourceID)selected=n
    if(n.kind==='withdrawn'||n.kind==='copy'||n.observed<=cutoff-2*hour)continue
    if(roots.has(n.origin)||!bounded(n.summary,320)||!bounded(n.title,100))throw Error('Ambiguous record')
    roots.add(n.origin)
    if(n.kind==='disputes')conflict=true
    notes.push({id:n.id,origin:n.origin,title:n.title,observed:n.observed,summary:n.summary})
  }
  if(!selected||selected.kind==='copy')return unknown('missing')
  if(selected.kind==='withdrawn')return unknown('withdrawn')
  if(selected.observed<=cutoff-2*hour)return unknown('stale')
  if(selected.kind!=='record'||statement!==selected.summary)return unknown('unsupported')
  if(conflict)return unknown('conflict',notes)
  return {status:notes.length===1?'single':'supported',reason:selected.summary,sourceID,notes,actions:true}
}

export function explain(view,card){
  const evidence=resolveClaim({id:card.id,sourceID:card.sourceID,generation:view.generation,
    cutoff:view.cutoff,state:view.state,statement:card.reason,
    records:card.notes.map(note=>({...note,kind:'record'}))})
  if(!evidence.actions)return evidence
  const counts=[card.before,card.after]
  if(counts.some(x=>x!==null&&(!Number.isSafeInteger(x)||x<0||x>1e9)))throw Error('Invalid count')
  const [before,after]=counts
  const movement=before&&after!==null?Math.round((after-before)*100/before):null
  if(movement!==card.movement)throw Error('Movement disagrees with input')
  const windows=counts.map((count,i)=>({from:view.cutoff-(2-i)*hour,through:view.cutoff-(1-i)*hour,count}))
  const source=evidence.notes.find(n=>n.id===evidence.sourceID)
  const references=evidence.notes.map(n=>n.id)
  return {...evidence,windows,movement,answers:[
    {question:'When was it observed?',text:'The cited note was recorded at '+new Date(source.observed).toISOString().slice(11,16)+
      ' UTC. The starting time of the trend is unknown.',refs:[source.id]},
    {question:'Who took part?',text:'The number of independent participants is unknown. The notes identify sources only.',refs:references},
    {question:'Why now?',text:evidence.status==='single'?
      'There is only one source note. A wider trend or a cause cannot be confirmed.':
      'The notes show activity in the same window. They do not establish what caused it.',refs:references}
  ]}
}

// A separate exercise. Its adverse evidence never becomes a ranked chart
// or passes through chart comparison, briefs or the original demo.
export function reviewExamples(cutoff){
  const generation='fictional-check-'+cutoff
  const samples=[
    ['ferry','Harbor reading room','Ferry bulletin','The reading room opens on Saturday.',
      'conflict','Port calendar','The opening has moved to Sunday.'],
    ['murals','Mural walk','Removed schedule','WITHDRAWN_FIXTURE_TEXT','withdrawn'],
    ['lights','Evening light trail','Missing notice','MISSING_FIXTURE_TEXT','missing'],
    ['swap','Garden tool exchange','Garden bulletin','A tool exchange is scheduled in the courtyard.','copy'],
    ['film','Courtyard cinema','Expired programme','STALE_FIXTURE_TEXT','stale'],
    ['tickets','Theatre ticket lottery','Box office note','The theatre opened a second ticket lottery.','unsupported']
  ]
  const cards=samples.map(([id,name,title,summary,kind,otherTitle,otherSummary])=>{
    const sourceID=id+'-a'
    const first={topic:id,generation,id:sourceID,origin:sourceID,observed:cutoff-15*60000,
      title,summary,kind:kind==='withdrawn'?'withdrawn':'record'}
    if(kind==='stale')first.observed=cutoff-2*hour
    const records=kind==='missing'?[]:[first]
    if(kind==='conflict')records.push({...first,kind:'disputes',id:id+'-b',origin:id+'-b',
      title:otherTitle,summary:otherSummary,observed:cutoff-5*60000})
    if(kind==='copy')records.push({...first,kind:'copy',id:id+'-b'})
    const statement=kind==='unsupported'?'The lottery caused a surge in sales.':summary
    const safe=resolveClaim({id,sourceID,generation,cutoff,state:'current',statement,records})
    return {id,name,...safe,actions:false}
  })
  const digest=createHash('sha256').update(JSON.stringify({generation,cards})).digest('hex')
  return {generation,digest,cutoff,cards}
}
