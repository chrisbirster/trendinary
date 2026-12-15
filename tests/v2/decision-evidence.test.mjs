import test from 'node:test'
import assert from 'node:assert/strict'
import {firstMinute,trialReport,assignedMode} from './decision-evidence.mjs'

const good={elapsedMs:60000,source:true,explained:true,hint:false,limit:false,firstIssue:'none'}
test('study · first-minute threshold is inclusive, unaided and independent of the limitation question',()=>{
  const slots=Array.from({length:5},()=>({...good}))
  slots[0].hint=true
  assert.deepEqual(firstMinute(slots),{planned:5,observed:5,success:4,limitNamed:0,threshold:true})
  for(const changes of [{source:false},{explained:false},{elapsedMs:60001}]){
    slots[1]={...good,...changes,limit:true}
    assert.equal(firstMinute(slots).threshold,false)
  }
  slots[0]=null
  assert.equal(firstMinute(slots).threshold,null)
  assert.throws(()=>firstMinute(slots.slice(1)))
  slots[0]={...good,identity:'disallowed'}
  assert.throws(()=>firstMinute(slots))
})
test('study · six fictional schedules counterbalance assistance each day',()=>{
  const plan=Array.from({length:6},(_,i)=>Array.from({length:10},(_,j)=>assignedMode(i,j)))
  for(const row of plan)assert.equal(row.filter(x=>x==='usual').length,5)
  for(let d=0;d<10;d++)assert.equal(plan.filter(row=>row[d]==='assisted').length,3)
  assert.throws(()=>assignedMode(6,0))
})
const sample=()=>Array.from({length:6},(_,team)=>({
  payment:'unknown',
  days:Array.from({length:10},(_,day)=>({
    action:day<4 && team<4?'pitch':'pass',evidence:'confirmation',
    minutes:assignedMode(team,day)==='usual'?25:15
  }))
}))
test('study · only confirmed assisted pitches on distinct days satisfy repeated use',()=>{
  const teams=sample()
  const result=trialReport(teams)
  assert.equal(result.repeated,4)
  assert.equal(result.softwareThreshold,null)
  assert.deepEqual(result.minutesSaved,[10,10,10,10,10,10])
  teams[0].days[0].evidence='unknown'
  teams[1].days.fill(null)
  const incomplete=trialReport(teams)
  assert.equal(incomplete.repeated,2)
  assert.equal(incomplete.minutesSaved[1],null)
  assert.equal(incomplete.missingDays,10)
  assert.equal(incomplete.repeatThreshold,false)
})
test('study · analyst purchases cannot qualify the software offer',()=>{
  const teams=sample()
  for(const [i,payment] of ['service','service','software','refunded','declined','declined'].entries())
    teams[i].payment=payment
  assert.equal(trialReport(teams).serviceThreshold,true)
  assert.equal(trialReport(teams).softwareThreshold,false)
  teams[4].payment='verbal'
  assert.throws(()=>trialReport(teams))
})
