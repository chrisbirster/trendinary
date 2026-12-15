// Run after building both trees with the same pinned package lock. All assets
// and API responses are fulfilled in memory. Never start the production server.
import {chromium} from '@playwright/test'
import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
import {join} from 'node:path'
import {candidate,reference,ui,verifyPair} from './edition-routes.mjs'

const origin='http://127.0.0.1:4171'
const trend={
  slug:'pocket-kites',rank:1,name:'Pocket kites',category:'CRAFT',score:58,
  status:'EMERGING',change:'NEW',started:'9M AGO',vibe:'Creative',
  reason:'A fictional toy shop put a folding guide at the checkout.',
  sources:[{name:'Folding guide',domain:'example.invalid',url:'https://example.invalid/kite'}],
  quality:{attention:0.5,velocity:0.5,source_breadth:0.2,community_breadth:0.2,
    novelty:0.4,confidence:0.2,peep_score:0.1},timeline:[]
}

function api(path,denied){
  if(path==='/api/v1/trends/pocket-kites')return [200,{data:trend}]
  if(path==='/api/v1/trends/missing')return [404,{error:'Missing example'}]
  if(path==='/api/v1/following/radar')return [503,{error:'Fixture radar unavailable'}]
  if(path.startsWith('/api/v1/admin/')){
    if(denied||path.includes('/quality/')||path.endsWith('/sources/analytics')){
      return [403,{error:'Fixture access denied'}]
    }
    if(path==='/api/v1/admin/issues/fictional'){
      return [200,{data:{id:'fictional',title:'Fictional issue',status:'draft',intro:'',items:[]}}]
    }
    if(/^\/api\/v1\/admin\/(inbox|issues|issues\/suggestions|trash|notes|queue|sources)$/.test(path)){
      return [200,{data:[]}]
    }
  }
  if(path==='/api/v1/health/streams')return [200,{data:{sources:[]}}]
  if(/^\/api\/v1\/(trends|peep|fomo|trends\/(pocket-kites|missing)\/history)$/.test(path)){
    return [200,{data:[]}]
  }
  return null
}

function concrete(pattern){
  if(pattern==='*404')return '/no-such-preview-page'
  return pattern.replace(':slug','pocket-kites').replace(':id','fictional')
}

async function observe(browser,dir,pattern,title,denied=false){
  const root=join(dir,'internal/web/dist')
  const path=concrete(pattern)
  const context=await browser.newContext({serviceWorkers:'block',timezoneId:'UTC',locale:'en-US'})
  const problems=[],apiCalls=[]
  try{
    await context.routeWebSocket('**/*',async socket=>{
      problems.push('unexpected websocket')
      await socket.close()
    })
    await context.route('**/*',async route=>{
      const req=route.request(),url=new URL(req.url()),key=url.pathname
      if(url.origin===origin){
        if(req.method()==='GET'&&req.isNavigationRequest()&&key===path){
          return route.fulfill({contentType:'text/html',body:readFileSync(join(root,'index.html'))})
        }
        if(req.method()==='GET'&&/^\/assets\/[\w.-]+\.(js|css)$/.test(key)){
          const contentType=key.endsWith('.js')?'application/javascript':'text/css'
          return route.fulfill({contentType,body:readFileSync(join(root,key))})
        }
        const response=api(key,denied)
        const method=key==='/api/v1/following/radar'?'POST':'GET'
        if(response&&req.method()===method){
          apiCalls.push(method+' '+key+url.search)
          return route.fulfill({status:response[0],json:response[1]})
        }
      }
      problems.push('unexpected '+req.method()+' '+key)
      return route.abort()
    })
    const page=await context.newPage()
    page.on('pageerror',error=>problems.push(error.message))
    page.setDefaultTimeout(7000)
    const states=[]
    for(const reload of [false,true]){
      apiCalls.length=0
      const response=reload?await page.reload():await page.goto(origin+path)
      assert.equal(response.status(),200)
      await page.waitForLoadState('networkidle')
      assert.equal(page.url(),origin+path)
      assert.deepEqual(problems,[],path)
      const heading=page.getByRole('heading',{level:1})
      const main=page.locator('#root').getByRole('main').first()
      const text=(await main.innerText()).replace(/\s+/g,' ').trim()
      if(title){
        assert.equal((await heading.innerText()).replace(/\s+/g,' ').trim(),title,path)
      }else assert.match(text,/TREND LOOKUP FAILED/)
      if(denied)assert.match(text,/Fixture access denied/)
      if(path==='/')assert.match(text,/No trends are currently charted/)
      if(path==='/fomo')assert.match(text,/Nothing strong enough/)
      if(path==='/peep')assert.match(text,/Quiet is valid output/)
      if(path==='/following')assert.match(text,/UNAVAILABLE/)
      if(path==='/trend/pocket-kites'){
        assert.equal(await page.getByRole('link',{name:'Folding guide'}).getAttribute('href'),trend.sources[0].url)
      }
      const links=await main.locator('a').evaluateAll(nodes=>nodes.map(n=>[n.textContent.trim(),n.getAttribute('href')]))
      states.push({text,links,requests:apiCalls.slice().sort()})
    }
    assert.deepEqual(states[0],states[1],path+' reload drift')
    return states[0]
  }finally{
    await context.close()
  }
}

verifyPair()
const browser=await chromium.launch({headless:true})
try{
  const checks=[...ui,['/trend/missing',null],['/admin/inbox','What deserves your attention?',true]]
  for(const args of checks){
    const [before,after]=await Promise.all([reference,candidate].map(dir=>observe(browser,dir,...args)))
    assert.deepEqual(after,before,'Legacy UI drift at '+args[0])
    console.log('Matched direct entry and reload',args[0],args[2]?'access denied':'')
  }
  console.log('Matched all 16 Solid UI entries plus missing trend and denied inbox, with fixture APIs.')
}finally{
  await browser.close()
}
