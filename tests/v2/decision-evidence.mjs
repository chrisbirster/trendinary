// Rehearsal calculations only. No participant/contact fields, persistence,
// telemetry, accounts or payment calls. No result updates feature acceptance.
const valid=condition=>{if(!condition)throw Error('Invalid rehearsal record')}
const exact=(r,fields)=>r && typeof r==='object' && !Array.isArray(r) &&
  Object.keys(r).length===fields.length && fields.every(f=>Object.hasOwn(r,f))

// Keep all five planned places in the denominator. An explicit null is an
// unobserved place. Someone who needed a hint cannot count as unaided.
export function firstMinute(slots) {
  valid(Array.isArray(slots) && slots.length===5)
  let observed=0,success=0,limitNamed=0
  for(const trial of slots) {
    if(trial===null)continue
    valid(exact(trial,['elapsedMs','explained','source','hint','limit','firstIssue']))
    valid(['explained','source','hint','limit'].every(k=>typeof trial[k]==='boolean'))
    valid(Number.isSafeInteger(trial.elapsedMs) && trial.elapsedMs>0)
    valid(['none','timing','navigation','claim','source','limit','other'].includes(trial.firstIssue))
    observed++
    if(trial.limit)limitNamed++
    if(!trial.hint && trial.elapsedMs<=60000 && trial.source && trial.explained)success++
  }
  return {planned:5,observed,success,limitNamed,threshold:observed===5?success>=4:null}
}

// Ten working days in two weeks. Balance starting order across six teams.
// The same pilot slot cannot stand in for two different days.
export function assignedMode(team,day) {
  valid(Number.isInteger(team)&&team>=0&&team<6&&Number.isInteger(day)&&day>=0&&day<10)
  return (team+day)%2===0?'assisted':'usual'
}
const median=values=>{
  if(!values.length)return null
  const sorted=[...values].sort((a,b)=>a-b)
  return (sorted[Math.floor((sorted.length-1)/2)]+sorted[Math.floor(sorted.length/2)])/2
}

export function trialReport(teams) {
  valid(Array.isArray(teams)&&teams.length===6)
  const offers={software:0,service:0}
  let repeated=0,missingDays=0,unverifiedPayment=0
  const minutesSaved=[]
  for(let i=0;i<teams.length;i++){
    const team=teams[i]
    valid(exact(team,['days','payment']) && Array.isArray(team.days) && team.days.length===10)
    valid(['software','service','declined','refunded','unknown'].includes(team.payment))
    const times={usual:[],assisted:[]}
    let verified=0
    for(let j=0;j<team.days.length;j++){
      const d=team.days[j]
      if(d===null){missingDays++;continue}
      const mode=assignedMode(i,j)
      valid(exact(d,['minutes','action','evidence']))
      valid(Number.isFinite(d.minutes)&&d.minutes>0&&d.minutes<=1440)
      valid(['pitch','watch','pass','none'].includes(d.action))
      valid(['confirmation','artifact','unknown'].includes(d.evidence))
      times[mode].push(d.minutes)
      if(mode==='assisted'&&d.action==='pitch'&&d.evidence!=='unknown')verified++
    }
    if(verified>=2)repeated++
    minutesSaved.push(times.usual.length&&times.assisted.length?median(times.usual)-median(times.assisted):null)
    if(team.payment==='unknown')unverifiedPayment++
    if(Object.hasOwn(offers,team.payment))offers[team.payment]++
  }
  return {planned:6,repeated,missingDays,minutesSaved,offers,unverifiedPayment,
    repeatThreshold:repeated>=4,
    softwareThreshold:offers.software>=2?true:unverifiedPayment?null:false,
    serviceThreshold:offers.service>=2?true:unverifiedPayment?null:false}
}
