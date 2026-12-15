// Shared inventory for the isolated release-reference and the development tree.
import assert from 'node:assert/strict'
import {execFileSync} from 'node:child_process'
import {createHash} from 'node:crypto'
import {readFileSync} from 'node:fs'
import {join} from 'node:path'
import {fileURLToPath} from 'node:url'

export const candidate=fileURLToPath(new URL('../',import.meta.url))
export const reference=join(candidate,'release-reference')
export const pin='8bb6f84086fee157b1a067deb5f767a5886d653b'
export const ui=[
  ['/',"Know what's happening. Know why."],
  ['/peep','Watch the slope.'],
  ['/fomo',"Seven things. Then you're done."],
  ['/following','Tell me when something changes.'],
  ['/trend/:slug','Pocket kites'],
  ['/admin','What deserves your attention?'],
  ['/admin/inbox','What deserves your attention?'],
  ['/admin/queue','Queue'],
  ['/admin/notes','Notes'],
  ['/admin/issues','Newsletter issues'],
  ['/admin/issues/new','Build an issue'],
  ['/admin/issues/:id','Fictional issue'],
  ['/admin/sources','Sources'],
  ['/admin/quality','Teach the detector what “good” means.'],
  ['/admin/trash','Rejected'],
  ['*404','This trend died.']
]

export function inventory(dir){
  const read=(file,digest)=>{
    const bytes=readFileSync(join(dir,file))
    assert.equal(createHash('sha256').update(bytes).digest('hex'),digest,'Review reference change in '+file)
    return bytes.toString('utf8')
  }
  const router=read('src/router.tsx','ac83497a1beec65d774d4fa1a1117d6780f51c1fcee549d4720230a2970e1710')
  const paths=JSON.parse(read('docs/openapi.yaml','74c964faab83450842cfc9121d034a89dad3f124e4879a51ab3230f171db2573')).paths
  const operations=Object.entries(paths).flatMap(([template,definition])=>
    Object.keys(definition).filter(k=>k!=='parameters').map(k=>k.toUpperCase()+' '+template)).sort()
  assert.deepEqual(Array.from(router.matchAll(/path: "([^"]+)"/g),m=>m[1]),ui.map(([p])=>p))
  assert.equal(Object.keys(paths).length,31)
  assert.equal(operations.length,33)
  return operations
}

export function verifyPair(){
  const head=cwd=>execFileSync('git',['rev-parse','HEAD'],{cwd,encoding:'utf8'}).trim()
  assert.equal(head(reference),pin)
  assert.notEqual(head(candidate),pin)
  assert.deepEqual(inventory(candidate),inventory(reference))
  for(const file of ['go.mod','go.sum','package-lock.json','internal/httpapi/openapi_contract_test.go']){
    assert.ok(readFileSync(join(candidate,file)).equals(readFileSync(join(reference,file))),'Unreviewed change in '+file)
  }
  console.log('Release reference',pin,'candidate',head(candidate))
}
