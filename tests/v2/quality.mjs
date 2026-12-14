import instrumentation from 'istanbul-lib-instrument'
import coverage from 'istanbul-lib-coverage'
import {readFileSync} from 'node:fs'
import assert from 'node:assert/strict'
import ts from 'typescript'
import {Linter} from 'eslint'

export const shared={}
const file='v2/index.inline.js'
export function instrument(program){
  const lint=new Linter().verify(program,{languageOptions:{sourceType:'script'},rules:{
    'no-unreachable':'error','no-dupe-keys':'error','no-redeclare':'error','no-eval':'error','no-implied-eval':'error','no-unsafe-finally':'error'
  }})
  assert.deepEqual(lint,[])
  const html=readFileSync(new URL('../../v2/index.html',import.meta.url),'utf8')
  assert.ok(Buffer.byteLength(html)<65536,'Standalone edition exceeds 64 KiB')
  const data=html.match(/id="edition">([\s\S]*?)<\/script>/)[1]
  const types='type Topic={id:string,topic:string,rank:number|null,category:string,series:number[],why:string,sources:[string,string,string][],limit:string,idea:string,what:string,who:string,check:string,measure:string};const data:Topic[]='+data
  const host=ts.createCompilerHost({})
  const original=host.getSourceFile.bind(host)
  host.getSourceFile=(name,...args)=>name==='edition.ts'?ts.createSourceFile(name,types,ts.ScriptTarget.Latest):original(name,...args)
  const errors=ts.getPreEmitDiagnostics(ts.createProgram(['edition.ts'],{noEmit:true,strict:true,skipLibCheck:true},host))
  assert.deepEqual(errors.map(e=>e.messageText),[])
  return instrumentation.createInstrumenter({esModules:false}).instrumentSync(program,file)
}
export function verify(){
  const target=coverage.createCoverageMap(shared).fileCoverageFor(file)
  const pct=target.toSummary().lines.pct
  const missing=target.getUncoveredLines()
  console.log('Inline application line coverage',pct,'uncovered',missing)
  assert.ok(pct>=90,'Require 90% of executable inline application lines')
  for(const name of ['change','pace','answer','grade','matchesRule','alertsFor','coverageGap']){
    const fn=Object.values(target.fnMap).find(x=>x.name===name)
    assert.ok(fn)
    const counts=Object.entries(target.branchMap).filter(([,b])=>b.loc.start.line>=fn.loc.start.line&&b.loc.end.line<=fn.loc.end.line).flatMap(([id])=>target.b[id])
    console.log(name,'branch outcomes',counts.filter(Boolean).length,'/',counts.length)
    assert.ok(counts.length && counts.every(Boolean),name+' requires 100% branch coverage')
  }
}
