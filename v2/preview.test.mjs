import test from 'node:test'
import assert from 'node:assert/strict'
import { mkdtempSync, readdirSync, readFileSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { stage, provision } from './preview.mjs'

test('preview is an allowlist with visible demo and crawler controls',()=>{
  const dir=mkdtempSync(join(tmpdir(),'preview-'))
  try {
    const out=join(dir,'public')
    stage(out)
    assert.deepEqual(readdirSync(out).sort(),['_headers','compare.html','feature.html','features.html','index.html','robots.txt'])
    assert.deepEqual(readFileSync(join(out,'features.html')),readFileSync(join(out,'feature.html')))
    assert.match(readFileSync(join(out,'index.html'),'utf8'),/V2 Preview · Fictional data only/)
    assert.match(readFileSync(join(out,'_headers'),'utf8'),/X-Robots-Tag: noindex/)
    assert.throws(()=>stage(out))
  } finally { rmSync(dir,{recursive:true}) }
})

const account='0'.repeat(32)
const host='v2.trendinary.com'
const project='trendinary-v2-1351878858'
const site={name:project,production_branch:'v2',subdomain:project+'.pages.dev'}
function fake(initial,records=[],domains=[]) {
  const writes=[]
  async function request(path,body) {
    if(body) {
      writes.push(body)
      if(path.endsWith('/projects')) return site
      return body
    }
    if(path.startsWith('/zones?')) return [{id:'zone',name:'trendinary.com',status:'active'}]
    if(path==='/zones/zone/dns_records?name='+host) return records
    if(path.endsWith('/domains')) return domains
    assert.ok(path.endsWith('/'+project))
    return initial
  }
  return {request,writes}
}
test('only the preview is created, domain bound before DNS',async()=>{
  const a=fake(null)
  await provision('prepare',account,a.request)
  assert.deepEqual(a.writes,[{name:project,production_branch:'v2'}])
  const b=fake(site)
  await provision('bind',account,b.request)
  assert.deepEqual(b.writes.map(x=>x.name),[host,host])
  assert.equal(b.writes[1].content,site.subdomain)
  const c=fake(site,[b.writes[1]],[{name:host}])
  await provision('bind',account,c.request)
  assert.deepEqual(c.writes,[])
})
test('stop on conflicting DNS, another branch or an unrelated domain',async()=>{
  for(const a of [fake(site,[{type:'A'}]),fake({...site,production_branch:'main'}),fake({...site,domains:['trendinary.com']})]){
    await assert.rejects(provision('prepare',account,a.request))
    assert.deepEqual(a.writes,[])
  }
})
