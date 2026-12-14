import {test,expect} from '@playwright/test'
import {createRequire} from 'node:module'
const axe=createRequire(import.meta.url).resolve('axe-core/axe.min.js')
const file=obj=>({name:'input.json',mimeType:'application/json',buffer:Buffer.from(JSON.stringify(obj))})
const row={slug:'example',name:'<img src=x> test',score:55,rank:1,category:'Culture',change:'+2',confidence_tier:'Medium',reason:'Example',status:'RISING',started:'08:00'}
test.beforeEach(async({page:p})=>{
  await p.goto('/compare')
  await expect(p.locator('#verdict')).toHaveText('2 differing positions')
})
test('Compare · changed fields, short, incomplete, stale and mixed charts',async({page:p})=>{
  for(const [name,result] of [['Same fields','Published fields match'],['Score change','1 differing position'],['Short chart','1 differing position'],['Mixed scans','Incomparable'],['Stale','Incomparable'],['Incomplete','Incomparable']]){
    await p.locator('#scenario').selectOption({label:name})
    await expect(p.locator('#verdict')).toHaveText(result)
    if(result==='Incomparable')await expect(p.locator('.delta')).toHaveCount(0)
  }
  await p.locator('summary:visible').first().click()
  expect(await p.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBe(true)
  await p.addScriptTag({path:axe})
  expect(await p.evaluate(async()=>(await window.axe.run(document,{runOnly:{type:'tag',values:['wcag2a','wcag2aa','wcag21aa']}})).violations.map(v=>v.id))).toEqual([])
})
test('Compare · plain responses never become matched by accident, files stay local',async({page:p})=>{
  const requests=[]
  p.on('request',r=>requests.push(r.url()))
  await p.locator('#local').click()
  const packet={data:[row]}
  for(const key of ['control','candidate'])await p.locator('#'+key).setInputFiles(file(packet))
  await expect(p.locator('#verdict')).toHaveText('Incomparable')
  await expect(p.locator('#list')).toContainText(row.name)
  await expect(p.locator('img')).toHaveCount(0)
  const envelope={generation:'same',complete:true,cutoff:Date.now()-1000,response:packet}
  for(const key of ['control','candidate'])await p.locator('#'+key).setInputFiles(file(envelope))
  await expect(p.locator('#verdict')).toHaveText('Published fields match')
  await p.locator('#candidate').setInputFiles(file({data:[row,row]}))
  await expect(p.locator('#verdict')).toHaveText('Invalid snapshot')
  await expect(p.locator('#list')).toBeEmpty()
  await p.locator('#mock').click()
  await expect(p.locator('#control')).toHaveValue('')
  await expect(p.locator('#list')).not.toContainText(row.name)
  expect(requests).toEqual([])
})
