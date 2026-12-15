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
export function featurePage(){
  const rows=register(read('backlog.jsonl'))
  const payload={CHECKS:reviews,REGISTER:rows,PLAN:deliveryPlan(rows)}
  return read('feature.html').replace(/\/\*(CHECKS|REGISTER|PLAN)\*\//g,
    (_,name)=>JSON.stringify(payload[name]).replaceAll('<','\\u003c'))
}
