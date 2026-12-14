import { test as base, expect } from '@playwright/test'
import { createRequire } from 'node:module'
import { mkdirSync, writeFileSync } from 'node:fs'
import { dirname } from 'node:path'

const axe = createRequire(import.meta.url).resolve('axe-core/axe.min.js')
const test=base.extend({
  sandbox:[async({context},use)=>{
    const errors=[]
    context.on('page',page=>page.on('pageerror',e=>errors.push(e.message)))
    await context.route('**/*',route=>{
      const r=route.request()
      if(r.method()==='GET' && /^http:\/\/127\.0\.0\.1:4188\/(baseline|favicon\.ico)?$/.test(r.url())) return route.continue()
      errors.push(r.method()+' '+r.url())
      return route.abort()
    })
    await use()
    expect(errors).toEqual([])
  },{auto:true}]
})
const by=(p,id)=>p.locator('#'+id)
const pick=(p,id)=>p.locator('[data-id="'+id+'"]')
const view=(p,name)=>p.locator('[data-page="'+name+'"]').click()
const ids=p=>p.locator('[data-id]').evaluateAll(items=>items.map(el=>el.dataset.id))
const openStory=p=>by(p,'story').click()
async function fits(p){
  expect(await p.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBe(true)
  expect(await p.locator('button:visible,summary:visible,article:visible').evaluateAll(els=>els.filter(e=>e.scrollWidth>e.clientWidth+1).map(e=>e.textContent.slice(0,30)))).toEqual([])
}
test.beforeEach(async({page})=>{
  await page.goto('/')
  await expect(page.getByText('V2 Preview · Fictional data only')).toBeVisible()
})

test('Billboard → Rising → Briefing preserves order, overlap and empty results',async({page:p})=>{
  const order=['wrap','walk','coffee','notes','garden','loops']
  expect(await ids(p)).toEqual(order)
  await by(p,'query').fill('synth')
  await expect(p.locator('article')).toContainText('NOW #6')
  await by(p,'category').selectOption({label:'Books'})
  await expect(p.locator('article')).toBeHidden()
  await view(p,'Rising')
  expect(await ids(p)).toEqual(['receipt','walk'])
  await expect(p.locator('article')).toContainText('Outside NOW')
  await pick(p,'walk').click()
  await expect(p.locator('article')).toContainText('NOW #2')
  await view(p,'Briefing')
  expect(await ids(p)).toEqual(['wrap','walk','notes'])
  await view(p,'Billboard')
  expect(await ids(p)).toEqual(order)
})
test('keyboard access, source disclosure, range and focus return',async({page:p})=>{
  await p.keyboard.press('Tab')
  await expect(p.locator('[data-page="Billboard"]')).toBeFocused()
  await p.keyboard.press('Tab')
  await p.keyboard.press('Enter')
  await expect(p.locator('[data-page="Rising"]')).toBeFocused()
  await p.locator('summary').first().press('Enter')
  await expect(p.locator('details p').first()).toBeVisible()
  await by(p,'story').press('Enter')
  await expect(p.locator('article')).toBeFocused()
  await expect(p.locator('article')).toContainText('Future peak unknown')
  await p.locator('[data-hours="3"]').press('Space')
  await expect(p.locator('[data-hours="3"]')).toBeFocused()
  await expect(p.locator('.plot')).not.toContainText('04h')
  await by(p,'back').press('Enter')
  await expect(by(p,'story')).toBeFocused()
})
test('Radar and Studio isolate drafts, preserve edits, remove and reset',async({page:p})=>{
  await by(p,'watch').click()
  await view(p,'Radar')
  expect(await ids(p)).toEqual(['wrap'])
  await openStory(p)
  await by(p,'pitch').click()
  await expect(by(p,'draft')).toHaveValue(/Library bulletin/)
  const text='</textarea><b>Literal draft</b>'
  await by(p,'draft').fill(text)
  await p.locator('[data-choice="Monitor"]').click()
  await expect(pick(p,'wrap')).toContainText('Monitor')
  await expect(p.getByText('Literal draft',{exact:true})).toHaveCount(0)
  await view(p,'Briefing')
  await pick(p,'walk').click()
  await by(p,'pitch').click()
  await expect(by(p,'draft')).not.toHaveValue(text)
  await pick(p,'wrap').click()
  await expect(by(p,'draft')).toHaveValue(text)
  await view(p,'Radar')
  await by(p,'watch').click()
  expect(await ids(p)).toEqual([])
  await by(p,'reset').click()
  await view(p,'Studio')
  expect(await ids(p)).toEqual([])
  await view(p,'Billboard')
  await by(p,'watch').click()
  await p.reload()
  await view(p,'Radar')
  expect(await ids(p)).toEqual([])
})
test('every story fits and incomplete editions suppress selected content',async({page:p})=>{
  for(const id of [...await ids(p),'receipt']){
    if(id==='receipt')await view(p,'Rising')
    await pick(p,id).click()
    await fits(p)
    await openStory(p)
    await fits(p)
    await expect(p.locator('article')).toContainText('starting point are unknown')
    await by(p,'back').click()
    await expect(pick(p,id)).toHaveAttribute('aria-pressed','true')
  }
  await openStory(p)
  for(const label of ['Partial','Stale','Quiet']){
    await by(p,'scenario').selectOption({label})
    await expect(p.getByRole('status')).toBeVisible()
    await expect(p.locator('article')).toBeHidden()
    expect(await ids(p)).toEqual([])
  }
  await by(p,'scenario').selectOption({label:'Complete'})
  expect(await ids(p)).toEqual(['receipt','walk'])
})

const states=[
  ['billboard',async()=>{}],
  ['rising',p=>view(p,'Rising')],
  ['briefing',p=>view(p,'Briefing')],
  ['radar',async p=>{await by(p,'watch').click();await view(p,'Radar')}],
  ['report',openStory],
  ['studio',p=>by(p,'pitch').click()],
  ['ask',async p=>{await view(p,'Ask');await p.locator('[data-prompt="0"]').click()}],
  ['stale',p=>by(p,'scenario').selectOption({label:'Stale'})]
]
test('WCAG A and AA automated rules on every surface',async({page:p})=>{
  await p.addScriptTag({path:axe})
  for(const [state,enter] of states){
    await enter(p)
    const issues=await p.evaluate(async()=>{
      const result=await window.axe.run(document,{runOnly:{type:'tag',values:['wcag2a','wcag2aa','wcag21a','wcag21aa','wcag22aa']}})
      return result.violations.map(v=>[v.id,v.nodes.map(n=>n.target.join(' '))])
    })
    expect.soft(issues,state).toEqual([])
  }
})
test('visual regression against frozen published edition',async({page:p,context},info)=>{
  const ref=await context.newPage()
  await ref.goto('/baseline')
  for(const [state,enter] of states){
    async function capture(page){
      await enter(page)
      await page.mouse.move(0,0)
      await page.evaluate(()=>window.scrollTo(0,0))
      return page.screenshot({fullPage:true,animations:'disabled',caret:'hide'})
    }
    const file=state+'.png'
    const path=info.snapshotPath(file)
    mkdirSync(dirname(path),{recursive:true})
    writeFileSync(path,await capture(ref))
    expect.soft(await capture(p)).toMatchSnapshot(file,{threshold:0,maxDiffPixels:0})
  }
  await ref.close()
})

test('Ask · compare, cite, change perspective, restore history and safely append',async({page:p})=>{
  await view(p,'Rising')
  await by(p,'askTopic').click()
  await expect(by(p,'subject')).toHaveValue('receipt')
  await by(p,'question').fill('Compare Receipt poetry vs Blind dates with books')
  await by(p,'question').press('Enter')
  await expect(by(p,'response')).toContainText('5 → 11')
  await expect(by(p,'response')).toContainText('29 → 48')
  await p.locator('#response summary').first().click()
  await expect(p.locator('#response details p').first()).toBeVisible()
  await fits(p)
  await by(p,'audience').selectOption({label:'Wine shop'})
  await p.locator('[data-prompt="3"]').click()
  await expect(by(p,'response')).toContainText('adult audience')
  await p.locator('[data-history="1"]').click()
  await by(p,'saveAnswer').click()
  await expect(by(p,'draft')).toHaveValue(/Zine digest/)
  await by(p,'draft').fill('Keep this edit')
  await view(p,'Ask')
  await by(p,'saveAnswer').click()
  await expect(by(p,'draft')).toHaveValue(/^Keep this edit\n\nCompare/)
  await view(p,'Ask')
  await by(p,'question').fill('<b>Unknown & unsafe</b>')
  await p.getByRole('button',{name:'Ask →',exact:true}).click()
  await expect(by(p,'response')).toContainText('cannot answer')
  await expect(p.locator('#response h2 b')).toHaveCount(0)
  await by(p,'scenario').selectOption({label:'Stale'})
  await expect(by(p,'ask')).toBeHidden()
  await by(p,'scenario').selectOption({label:'Complete'})
  await by(p,'clearAsk').click()
  await expect(p.locator('[data-history]')).toHaveCount(0)
})
