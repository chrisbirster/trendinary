import {test} from 'node:test'
import assert from 'node:assert/strict'
import {release} from './release.mjs'
for(const state of ['success','unhealthy','failed smoke','concurrent update','publish error','rollback failed']){
  test('isolated preview · '+state,async()=>{
    const old={id:'previous',healthy:state!=='unhealthy'}
    let current=old, writes=[]
    const run=release({sha:'tested',current:()=>current,
      publish(){
        writes.push('publish')
        if(state==='publish error')throw Error('publish')
        current={id:'new',sha:'tested',healthy:true}
      },
      smoke(url,exact){
        if(!exact)return
        assert.equal(url,'https://v2.trendinary.com/')
        if(state==='concurrent update')current={id:'other',sha:'other'}
        if(state!=='success')throw Error('smoke')
      },
      rollback(id){writes.push(id);if(state!=='rollback failed')current=old}
    })
    if(state==='success')await run
    else await assert.rejects(run)
    assert.deepEqual(writes,state==='unhealthy'?[]:['failed smoke','rollback failed'].includes(state)?['publish','previous']:['publish'])
  })
}
