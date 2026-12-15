import {readFileSync} from 'node:fs'
import {createHash} from 'node:crypto'

import {reviews} from './reviews.mjs'
const read=name=>readFileSync(new URL(name,import.meta.url),'utf8')
export function register(source){
  const rows=source.trim().split('\n').map(line=>JSON.parse(line))
  const ids=new Set(rows.map(x=>x.id))
  if(ids.size!==rows.length||!rows.length)throw Error('Duplicate or missing feature')
  return rows.map(({id,epic,feature,period,acceptance,needs,tasks})=>{
    if(!/^\d{2}\.\d$/.test(id)||!acceptance?.trim()||!needs.every(x=>ids.has(x))||
      !Object.keys(tasks).length||!Object.keys(tasks).every(k=>k.startsWith(id+'.')))throw Error('Invalid feature '+id)
    const item={id,epic,feature,period,acceptance,needs,tasks}
    return {...item,version:createHash('sha256').update(JSON.stringify(item)).digest('hex')}
  })
}

// Private workbook ordering only. It is intentionally outside the versioned register.
const plan=[
  ['A','First proof','01.1 02.1 05.1 16.1 17.1'],
  ['B','Buyer trial','18.1 02.2 01.2 10.1 01.3 01.4'],
  ['C','Trust the edition','03.1 03.2 04.1 16.2 02.3 16.3'],
  ['D','Free decision','05.2 06.1 04.2 05.3 08.1'],
  ['E','Safe public release','18.3 16.4 16.5'],
  ['F','Return and share','03.3 11.1 05.4 07.1 15.1 14.1 15.2'],
  ['G','Recurring decisions','11.2 13.1 18.4 10.2 11.3 11.4 15.3 10.4 11.5 10.3 10.5'],
  ['H','Cultural coverage','09.1 17.2 02.4 03.4 09.2 04.4 06.2 06.4 02.5'],
  ['I','Early discovery','18.2 04.3 17.3 04.5'],
  ['J','Paid operations','01.5 14.2 14.3 14.4 14.5 18.5'],
  ['K','Team distribution','13.2 13.3 13.4 13.5 15.4 15.5'],
  ['L','Topic history','03.5 06.3 06.5 07.2 07.3 07.4 05.5'],
  ['M','Format intelligence','09.3 09.4 09.5 07.5'],
  ['N','Competitive visibility','12.1 12.2 12.3 12.4 12.5'],
  ['O','Research automation','08.2 17.4 08.3 17.5 08.4 08.5'],
]
export function deliveryPlan(rows){
  const available=new Map(rows.map(row=>[row.id,row]))
  const seen=new Set()
  const groups=plan.map(([code,name,order])=>{
    const ids=order.split(' ')
    for(const id of ids){
      const row=available.get(id)
      if(!row||seen.has(id)||!row.needs.every(dep=>seen.has(dep)))throw Error('Invalid delivery order at '+id)
      seen.add(id)
    }
    return {code,name,ids}
  })
  if(seen.size!==rows.length)throw Error('Incomplete delivery plan')
  return groups
}
// Review evidence is independent of acceptance, edit history and the signed-off criteria.
// [what a reviewer can inspect now, what still needs verification]
export const evidence={
  '01.1':['The interview script asks each lead to reconstruct three recent decisions.','Obtain consent, observe five leads and obtain permission for three redacted examples.'],
  '02.1':['The source ledger covers 72 registrations or templates and identifies gaps in cultural examples.','Review active coverage and source limits. Registrations alone do not show availability.'],
  '05.1':['The three-topic reader and timed study script are ready to rehearse.','Four of five first-time creators must explain a change and find its source unaided in 60 seconds.'],
  '16.1':['Offline checks compared 33 API operations and 16 browser entries, plus two error cases, against pinned v1 source.','Confirm release artifact identity, compatible rollback and deployed routing in an authorized environment.'],
  '17.1':['The December 13 register lists 40 reported absences and five unknown chart outcomes. The observable denominator is unknown.','Reconcile individual records against same-window evidence. Recall remains undefined.'],
  '18.1':['The offline ledger lists proposed owners and destinations. Unreviewed uses are blocked in the fixture.','Approve actual processing boundaries, access and deletion for each data class before collection.'],
  '02.2':['The fixture checks permission separately for each destination, including expiration.','Verify terms, attribution and removal obligations for each new use. No real source has been cleared here.'],
  '01.2':['A 15-slot rehearsal counts the first five leads once and excludes prompted agreement.','Complete 15 consented interviews and count independent mentions of the same problem.'],
  '10.1':['Six fictional brand scenarios pair evidence with a decision and a reason to wait.','Time preparation, check citations and have an independent reader defend each brief.'],
  '01.3':['A two-week trial protocol defines baseline and assisted days. No trial is running.','Secure six teams, consent, approvers and evaluation dates before starting.'],
  '01.4':['A fictional 48-hour review counts one helpful decision per team and topic each week. Pitch use and purchases are separate.','Measure real repeat use on separate days and confirmed purchases. Practice labels do not qualify.'],
  '03.1':['Thirty fictional observations replay with stable keys and distinct clocks.','Verify missing times and identity against permitted source records before mapping them into a scanner.'],
  '03.2':['One hundred copies retain their citations but count as one original. The Go comparison exposes a same-text ambiguity.','Review ambiguous independent examples. Report an unknown actor count when evidence is incomplete.'],
  '04.1':['The pinned Go probes and both Node bridges ran without skips. Paired charts matched.','Repeat the frozen comparison on each candidate revision before evaluating any ranking change.'],
  '16.2':['Temporary SQLite tests cover failed scans, writer crashes and restarts.','Rehearse the actual application and database restart path in isolation, including a cold read.'],
  '02.3':['Six fictional interruptions preserve the last chart and identify the missing window.','Set required sources, coverage thresholds and allowed age per source before relying on recovery.'],
  '16.3':['Thirty synthetic Go scans ran under one CPU and 256 MiB with four injected fault scenarios.','Measure representative loads, remote database cost and sustained memory use before sizing a release.'],
  '05.2':['The free reader shows exact three-row and twenty-row charts with movement and source notes.','Check comprehension and verify that the real published rows supply the required evidence.'],
  '06.1':['Twenty fictional topics link claims to their notes. Six practice cases cover disputes, reuse and missing support.','Review the evidence behind each claim. Verify permitted originals and usability with readers.'],
  '04.2':['Thirty scanner examples produced 35 rows with reproducible reasons. A stale batch exposed an unsupported change in the control.','Resolve the stale comparison before rollout. Only the proposed explanation suppresses it.'],
  '05.3':['The reader separates current, impaired, expired and quiet examples. An attempted refresh cannot redate the chart.','Validate source-level clocks, freshness limits and last successful publication with representative inputs.'],
  '08.1':['Each fictional answer links to a time or count, or states what remains unknown. Disputed records stay separate.','Independently review claim support, including causal language and missing evidence.'],
  '18.3':['Twelve offline correction, suppression and appeal cases exercise the chart, detail, brief and pending alerts.','Assign reviewers and confirm actual removal and invalidation across all destinations.'],
  '16.4':['The simulated shared cache bypasses private requests and keeps the original publication time.','Verify real cache boundaries, purge behavior and a timed rollback with compatible artifacts.'],
  '16.5':['Two temporary writers compete for one slot. A cold restore checks all 20 original rows.','Agree recovery targets and verify an authorized backup and restore with the actual service.']
}

export function featurePage(){
  const rows=register(read('backlog.jsonl'))
  const plan=deliveryPlan(rows)
  const scope=plan.slice(0,5).flatMap(group=>group.ids)
  if(scope.length!==Object.keys(evidence).length||scope.some(id=>
    evidence[id]?.length!==2||!evidence[id].every(value=>typeof value==='string'&&value.trim())||
    !reviews.some(review=>review.ids.includes(id))))throw Error('Incomplete first release evidence')
  const payload={CHECKS:reviews,REGISTER:rows,PLAN:plan,EVIDENCE:evidence}
  return read('feature.html').replace(/\/\*(CHECKS|REGISTER|PLAN|EVIDENCE)\*\//g,
    (_,name)=>JSON.stringify(payload[name]).replaceAll('<','\\u003c'))
}
