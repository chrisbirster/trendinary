// Offline exercises only. Only the invented six-row edition is admissible.
// Fixed slots replace names, calendar dates, contact fields and artifact links.
import {scenarios} from '../../v2/edition-fixtures.mjs'
import {trialReport} from './decision-evidence.mjs'

const requireFixture=ok=>{if(!ok)throw Error('Invalid buyer rehearsal')}
function shape(value,fields){
  requireFixture(value && Object.getPrototypeOf(value)===Object.prototype &&
    Reflect.ownKeys(value).length===fields.length && fields.every(f=>Object.hasOwn(value,f)))
}
function slots(value,n){
  requireFixture(Array.isArray(value)&&value.length===n&&Object.keys(value).length===n)
  for(let i=0;i<n;i++)requireFixture(Object.hasOwn(value,i))
}

// The first five positions are reserved for qualified leads. Later interviews
// cannot silently replace a missing lead or supply its missing decisions.
export function interviews(slots15){
  slots(slots15,15)
  const mentions={discovery:0,verification:0,approval:0,other:0}
  let observed=0,qualified=0,reconstructed=0,permittedExamples=0,unknownProblem=0
  for(const [i,row] of slots15.entries()){
    if(row===null)continue
    shape(row,['brands','decisions','problem','prompted'])
    requireFixture(Number.isInteger(row.brands)&&row.brands>=3&&row.brands<=10)
    requireFixture(typeof row.prompted==='boolean'&&
      (row.problem===null||row.problem==='none'||(typeof row.problem==='string'&&Object.hasOwn(mentions,row.problem))))
    observed++
    if(row.problem===null)unknownProblem++
    else if(row.problem!=='none'&&!row.prompted)mentions[row.problem]++
    slots(row.decisions,i<5?3:0)
    if(i>=5)continue
    qualified++
    for(const decision of row.decisions){
      requireFixture([null,'reconstructed','redacted-permitted'].includes(decision))
      if(decision!==null)reconstructed++
      if(decision==='redacted-permitted')permittedExamples++
    }
  }
  return {planned:15,observed,qualified,reconstructed,permittedExamples,mentions,unknownProblem,
    firstFiveComplete:qualified===5&&reconstructed===15&&permittedExamples>=3,
    interviewsComplete:observed===15}
}

// Each day is a fresh rehearsal of the same invented chart. One topic ID is
// one family here. Never infer real family membership or 48h outcomes.
export function scorecard(teams,followups){
  slots(teams,6)
  slots(followups,6)
  const trial=trialReport(teams)
  const chart=scenarios().Current
  const weeks=[0,1].map(()=>({enrolled:6,active:0,helped:0,families:0,
    unknown:0,notHelpful:0,missingDay:0,noDecision:0,unsubstantiated:0}))
  for(const [i,team] of teams.entries()){
    slots(followups[i],10)
    for(const [week,summary] of weeks.entries()){
      const families=new Set()
      let active=false
      for(let day=week*5;day<week*5+5;day++){
        const outcome=followups[i][day],decision=team.days[day]
        if(!decision||decision.action==='none'){
          requireFixture(outcome===null)
          if(decision)summary.noDecision++
          else summary.missingDay++
          continue
        }
        active=true
        if(outcome===null){summary.unknown++;continue}
        shape(outcome,['digest','topic','source','reason','afterHours','helped'])
        const topic=chart.cards.find(c=>c.id===outcome.topic)
        requireFixture(outcome.digest===chart.digest&&topic&&topic.sourceID===outcome.source)
        requireFixture([true,false,null].includes(outcome.helped))
        requireFixture(outcome.afterHours===48)
        requireFixture([null,'audience','timing','evidence','rights'].includes(outcome.reason))
        if(outcome.helped===null)summary.unknown++
        else if(!outcome.helped)summary.notHelpful++
        else if(!outcome.reason||decision.evidence==='unknown')summary.unsubstantiated++
        else families.add(topic.id)
      }
      if(active)summary.active++
      if(families.size)summary.helped++
      summary.families+=families.size
    }
  }
  // A service purchase cannot justify developing software. These are only
  // fixture thresholds. The sample never authorizes outreach or collection.
  const gate=paid=>trial.repeatThreshold?paid:false
  return {weeks,trial,software:gate(trial.softwareThreshold),service:gate(trial.serviceThreshold)}
}
