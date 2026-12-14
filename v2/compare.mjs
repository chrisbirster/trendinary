import {readFileSync} from 'node:fs'
const read=name=>readFileSync(new URL(name,import.meta.url),'utf8')
export function comparisonPage(){
  return read('compare.html').replace('/*SNAPSHOT*/',()=>read('snapshot.mjs').replaceAll('export function ','function '))
}
