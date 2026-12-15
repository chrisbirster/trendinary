import assert from 'node:assert/strict'
import test from 'node:test'
import {execFileSync} from 'node:child_process'
import {mkdtempSync,rmSync,writeFileSync} from 'node:fs'
import {join} from 'node:path'
import {tmpdir} from 'node:os'
import {candidate,reference,inventory,verifyPair} from './edition-routes.mjs'

const names=['TestOpenAPIRouteInventory','TestOpenAPIContractResponses',
  'TestOpenAPIContractErrorResponses','TestOpenAPIContractAuthentication',
  'TestOpenAPIContractEmptyChart','TestOpenAPIContractQueryLimits','TestEditionRouteProjection']

function check(cwd,args=[]){
  const log=execFileSync('go',['test','-json','-count=1',...args,
    '-run','^('+names.join('|')+')$','./internal/httpapi'],{
    cwd,encoding:'utf8',timeout:150000,maxBuffer:4*1024*1024,
    env:{...process.env,GOPROXY:'off',GOSUMDB:'off',GOTOOLCHAIN:'local',GOFLAGS:'-mod=readonly'}
  })
  return summarize(log,inventory(cwd))
}

function summarize(log,operations){
  const events=log.trim().split('\n').map(line=>JSON.parse(line))
  assert.ok(events.every(e=>e.Action!=='skip' && e.Action!=='fail'),'Failed or skipped Go check')
  assert.deepEqual(events.filter(e=>e.Test&&e.Action==='pass').map(e=>e.Test).sort(),[...names].sort())
  const rows=events.filter(e=>e.Test==='TestEditionRouteProjection').flatMap(e=>{
    const match=e.Output?.match(/EDITION_ROUTE ([A-Z]+ \/api\/v1\/\S+) (\d{3}) ([a-f0-9]{64}) ([a-f0-9]{64})\s*$/)
    return match?[match.slice(1)]:[]
  })
  assert.deepEqual(rows.map(r=>r[0]),operations,'Missing, duplicate or reordered route trace')
  return rows
}

test('route inventory · UI order and all public operations match the pinned contracts',()=>{
  inventory(candidate)
})

test('route comparison · missing, duplicate and skipped checks fail closed',()=>{
  const operations=inventory(candidate)
  const passed=names.map(Test=>({Test,Action:'pass'}))
  const rows=operations.map(key=>({Test:'TestEditionRouteProjection',Action:'output',
    Output:'EDITION_ROUTE '+key+' 200 '+'1'.repeat(64)+' '+'2'.repeat(64)}))
  const verify=events=>summarize(events.map(e=>JSON.stringify(e)).join('\n'),operations)
  assert.equal(verify([...passed,...rows]).length,33)
  assert.throws(()=>verify([...passed,...rows.slice(1)]))
  assert.throws(()=>verify([...passed,...rows,rows[0]]))
  assert.throws(()=>verify([...passed,...rows,{Action:'skip'}]))
  assert.throws(()=>verify([...passed.slice(1),...rows]))
})

test('route runtime · both Go handlers match on 31 paths, 33 operations and six existing contract suites',{
  skip:process.env.RUN_SCANNER_FIXTURE!=='1' && 'requires the pinned reference and cached Go modules'
},t=>{
  verifyPair()
  const dir=mkdtempSync(join(tmpdir(),'edition-routes-'))
  t.after(()=>rmSync(dir,{recursive:true,force:true}))
  // Add only our extra test to the reference compiler's view. No checkout
  // changes and no replacement of a production file or an inherited test.
  const overlay=join(dir,'overlay.json')
  const file='internal/httpapi/edition_routes_test.go'
  writeFileSync(overlay,JSON.stringify({Replace:{[join(reference,file)]:join(candidate,file)}}))
  const baseline=check(reference,['-overlay='+overlay])
  const actual=check(candidate)
  assert.deepEqual(actual,baseline)
  t.diagnostic('Matched '+actual.length+' verb/path traces. Both runs passed all '+names.length+' named tests.')
})
