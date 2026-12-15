import test from 'node:test'
import assert from 'node:assert/strict'
import {mkdtempSync,readFileSync,rmSync} from 'node:fs'
import {join} from 'node:path'
import {tmpdir} from 'node:os'
import {stage} from '../../v2/preview.mjs'
import {scenarios} from '../../v2/edition-fixtures.mjs'

test('staged review, reader and comparison are distinct artifacts with working entry points',t=>{
  const tmp=mkdtempSync(join(tmpdir(),'edition-'))
  t.after(()=>rmSync(tmp,{recursive:true,force:true}))
  stage(join(tmp,'out'))
  const read=name=>readFileSync(join(tmp,'out',name),'utf8')
  const review=read('features.html'),home=read('index.html'),compare=read('compare.html')
  assert.equal(read('_redirects'),'/feature /features 301\n')
  assert.match(review,/<h1>Feature acceptance<\/h1>/)
  assert.match(review,/href="\/#reader"/)
  assert.match(review,/First scope · A–D/)
  assert.doesNotMatch(review,/id="edition-cards"/)
  assert.match(home,/id="edition-cards"/)
  assert.doesNotMatch(home,/Feature acceptance/)
  assert.match(compare,/<h1>Compare charts<\/h1>/)
  for(const page of [home,review,compare]){
    assert.match(page,/noindex/)
    assert.match(page,/default-src 'none'/)
    assert.doesNotMatch(page,/\/\*(EDITION_STATES|PRACTICE|SEALED|PLAN|REGISTER|CHECKS|SNAPSHOT)\*\//)
  }
  for(const {digest} of Object.values(scenarios()).filter(s=>s.digest)){
    assert.ok(home.includes(digest))
    assert.ok(compare.includes(digest))
  }
})
