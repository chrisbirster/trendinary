import {readFileSync} from 'node:fs'
import {inline,scenarios} from './edition-fixtures.mjs'
const read=name=>readFileSync(new URL(name,import.meta.url),'utf8')
export function comparisonPage(){
  const sealed=Object.fromEntries(Object.entries(scenarios()).map(([label,view])=>[label,{
    now:view.now,state:view.state,message:view.message,digest:view.digest,
    control:view.comparison.control,candidate:view.comparison.candidate
  }]))
  return read('compare.html')
    .replace('/*SNAPSHOT*/',()=>read('snapshot.mjs').replaceAll('export function ','function '))
    .replace('/*SEALED*/',()=>inline(sealed))
}
