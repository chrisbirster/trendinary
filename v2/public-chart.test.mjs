import test from 'node:test'
import assert from 'node:assert/strict'
import {singleRead} from './public-chart.mjs'
import {inspectChart} from './snapshot.mjs'
test('transport · one anonymous GET even under concurrent calls',async()=>{
  let count=0
  const read=singleRead(async(url,opts)=>{
    count++
    assert.equal(url,'https://trendinary.com/api/v1/trends')
    assert.equal(opts.method,'GET')
    assert.equal(opts.cache,'no-store')
    assert.equal(opts.credentials,'omit')
    assert.equal(opts.referrerPolicy,'no-referrer')
    assert.equal(opts.redirect,'error')
    return Response.json({data:[]})
  })
  const a=read()
  await assert.rejects(read(),/Already requested/)
  assert.equal(inspectChart((await a).bytes).result,'incomparable')
  assert.equal(count,1)
})
test('transport · failures, wrong media, partial and oversize responses cannot retry',async()=>{
  for(const response of [new Response('html'),Response.json({}, {status:206}),
    Response.json({}, {status:503}),Response.json({}, {headers:{'content-length':'2097153'}}),
    Response.json({data:'x'.repeat(2097153)}),null]){
    const read=singleRead(async()=>{if(!response)throw Error('offline');return response})
    await assert.rejects(read())
    await assert.rejects(read(),/Already requested/)
  }
})
