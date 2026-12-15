import {test} from 'node:test'
import assert from 'node:assert/strict'
import {scenarios} from '../../v2/edition-fixtures.mjs'
import {interviews,scorecard} from './buyer-rehearsal.mjs'

const make=(n,fn)=>Array.from({length:n},(_,i)=>fn(i))
const leads=()=>make(15,i=>({brands:4,problem:'verification',prompted:i>9,
  decisions:i<5?make(3,j=>j===0&&i<3?'redacted-permitted':'reconstructed'):[]}))
test('interviews · the five leads are included once and prompted agreement is excluded',()=>{
  const sample=leads()
  const r=interviews(sample)
  assert.deepEqual([r.qualified,r.observed,r.reconstructed,r.permittedExamples,r.mentions.verification],[5,15,15,3,10])
  assert.ok(r.firstFiveComplete&&r.interviewsComplete)
  sample[9].problem=null
  sample[2]=null
  const short=interviews(sample)
  assert.deepEqual([short.reconstructed,short.permittedExamples,short.unknownProblem],[12,2,1])
  assert.ok(!short.firstFiveComplete&&!short.interviewsComplete)
})
test('interviews · no free text, contact fields, unqualified leads or replacement decisions',()=>{
  for(const edit of [{brands:11},{name:'Fiction'},{problem:'notes'},{decisions:['raw','raw','raw']}]){
    const rows=leads()
    Object.assign(rows[1],edit)
    assert.throws(()=>interviews(rows))
  }
  const rows=leads()
  rows[14].decisions=rows[2].decisions
  assert.throws(()=>interviews(rows))
  delete rows[14]
  assert.throws(()=>interviews(rows))
})

const edition=scenarios().Current
const outcome=(id=0)=>({digest:edition.digest,topic:edition.cards[id].id,source:edition.cards[id].sourceID,
  afterHours:48,reason:'timing',helped:true})
const trial=()=>[
  make(6,i=>({payment:i<2?'service':'declined',days:make(10,()=>i>=4?null:
    {minutes:10,action:'pitch',evidence:'artifact'})})),
  make(6,i=>make(10,()=>i>=4?null:outcome()))
]
test('weekly outcomes · count once per family per team and week, retain inactive teams',()=>{
  const [teams,outcomes]=trial()
  outcomes[0][1]=outcome(1)
  const before=JSON.stringify([teams,outcomes])
  const r=scorecard(teams,outcomes)
  assert.deepEqual(r.weeks.map(w=>[w.enrolled,w.active,w.helped,w.families,w.missingDay]),
    [[6,4,4,5,10],[6,4,4,4,10]])
  assert.equal(JSON.stringify([teams,outcomes]),before)
  assert.equal(r.service,true)
  assert.equal(r.software,false)
})
test('weekly outcomes · helpful watches and justified passes cannot satisfy repeat pitching',()=>{
  const [teams,outcomes]=trial()
  for(const day of teams[0].days)day.action='pass'
  for(const day of teams[1].days)day.action='watch'
  const r=scorecard(teams,outcomes)
  assert.equal(r.weeks[0].helped,4)
  assert.equal(r.trial.repeated,2)
  assert.equal(r.service,false)
})
test('weekly outcomes · unconfirmed help, unknowns and no decision remain distinct',()=>{
  const [teams,outcomes]=trial()
  for(const t of teams)t.payment='unknown'
  outcomes[0][0]=null
  outcomes[0][1].helped=null
  outcomes[0][2].helped=false
  outcomes[0][3].reason=null
  teams[0].days[4].action='none'
  outcomes[0][4]=null
  const r=scorecard(teams,outcomes)
  const w=r.weeks[0]
  assert.deepEqual([w.unknown,w.notHelpful,w.unsubstantiated,w.noDecision,w.helped],[2,1,1,1,3])
  assert.equal(r.software,null)
  assert.equal(r.service,null)
})
test('weekly outcomes · reject wrong time, mixed chart, wrong citation and orphan evidence',()=>{
  for(const change of [{afterHours:47},{afterHours:49},{digest:'mixed'},{source:'coffee-0'},{text:'raw'},{reason:'free'}]){
    const [teams,outcomes]=trial()
    Object.assign(outcomes[0][1],change)
    assert.throws(()=>scorecard(teams,outcomes))
  }
  const [teams,outcomes]=trial()
  outcomes[5][0]=outcome()
  assert.throws(()=>scorecard(teams,outcomes))
})
