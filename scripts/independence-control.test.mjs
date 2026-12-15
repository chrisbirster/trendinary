import test from 'node:test'
import assert from 'node:assert/strict'
import {execFileSync} from 'node:child_process'
import {fixtureIndependence} from './independence.mjs'

const cutoff=Date.parse('2026-06-12T12:00:00Z')
const shapes=new Map([
  ['mirrors',             {size:101,kept:101,go:1,reviewed:1}],
  ['one-domain',          {size:4,kept:3,go:1,reviewed:1}],
  ['responses',           {size:3,kept:3,go:3,reviewed:3}],
  ['matching-originals',  {size:2,kept:2,go:1,reviewed:2}]
])

// Labels are scripted separately. They are never inferred from a matching
// string or a Go verdict. Every row uses the same ordinal as its Go signal.
function observation(shape,i,keep,fingerprint){
  const id='sample-'+i
  const review=i===1||shape==='matching-originals'?'original':
    shape==='responses'?(i===2?'adaptation':'response'):'syndication'
  return {
    observation:{
      source:'fixture-feed',content:id,event:id,revision:1,
      publisher:shape==='one-domain'?'sample-1':id,actor:id,
      root:review==='original'?id:'sample-1',
      url:'https://example.invalid/story?id='+i,publishedAt:cutoff-3000+i,
      observedAt:cutoff-200,ingestedAt:cutoff-1,activity:null
    },
    review,noise:keep?'keep':'suppress',fingerprint
  }
}

test('Go noise and provenance control · compare the retained signals to scripted lineage',{
  skip:process.env.RUN_SCANNER_FIXTURE!=='1' && 'requires isolated Go fixture runner'
},()=>{
  const name='TestEditionIndependenceControl'
  const output=execFileSync('go',['test','-json','-count=1','-run','^'+name+'$','./internal/scanner'],{
    cwd:new URL('../',import.meta.url),encoding:'utf8',timeout:120000,maxBuffer:1024*1024,
    env:{...process.env,GOPROXY:'off',GOSUMDB:'off',GOTOOLCHAIN:'local',GOFLAGS:'-mod=readonly'}
  })
  const log=output.trim().split('\n').map(line=>JSON.parse(line)).filter(entry=>entry.Test===name)
  assert.equal(log.at(-1)?.Action,'pass')
  const inputs=new Map([...shapes.keys()].map(k=>[k,[]]))
  for(const event of log){
    const line=event.Output?.match(/EDITION_CONTROL (\[.*\])\s*$/)
    if(!line)continue
    const [shape,i,keep,digest,control]=JSON.parse(line[1])
    const rows=inputs.get(shape)
    assert.ok(rows)
    assert.equal(i,rows.length+1)
    assert.equal(typeof keep,'boolean')
    assert.match(digest,/^[a-f0-9]{64}$/)
    assert.equal(control,shapes.get(shape).go)
    rows.push(observation(shape,i,keep,digest))
  }
  for(const [shape,{size,kept,go,reviewed}] of shapes){
    const rows=inputs.get(shape)
    assert.equal(rows.length,size)
    const result=fixtureIndependence(rows,cutoff)
    assert.equal(result.evidence.length,size)
    assert.equal(result.control.keep,kept)
    assert.equal(result.control.suppress,size-kept)
    assert.equal(result.control.observedFingerprints,go)
    assert.equal(result.confirmed.examples,reviewed)
    assert.equal(result.independentActors,reviewed)
    assert.equal(result.confirmed.originals,shape==='matching-originals'?2:1)
    assert.equal(result.unresolved,0)
    assert.deepEqual(fixtureIndependence(rows.toReversed(),cutoff),result)
  }
})
