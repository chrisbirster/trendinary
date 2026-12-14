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
export function featurePage(){
  const rows=register(read('backlog.jsonl'))
  return read('feature.html').replace('/*CHECKS*/',()=>JSON.stringify(reviews).replaceAll('<','\\u003c')).replace('/*REGISTER*/',()=>JSON.stringify(rows).replaceAll('<','\\u003c'))
}
