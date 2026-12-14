// Staging and provisioning for the isolated Pages preview only.
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { pathToFileURL } from 'node:url'

const host = 'v2.trendinary.com'
const project = 'trendinary-v2-1351878858'
const target = project + '.pages.dev'
const marker = 'Trendinary v2 fictional preview'

import {comparisonPage} from './compare.mjs'
import {featurePage} from './features.mjs'

export function stage(dir) {
  const html = readFileSync(new URL('index.html', import.meta.url), 'utf8')
  if (!html.includes('Fictional data') || !html.includes('default-src \'none\'') ||
      !html.includes('<title>') || !html.includes('<header>')) throw Error('Missing preview safeguards')
  mkdirSync(dir)
  writeFileSync(join(dir,'compare.html'),comparisonPage())
  writeFileSync(join(dir,'features.html'),featurePage())
  writeFileSync(join(dir,'_redirects'),'/feature /features 301\n')
  writeFileSync(join(dir,'index.html'),html
    .replace('<title>', '<meta name="robots" content="noindex,nofollow,noarchive">\n<title>V2 Preview · ')
    .replace('<header>', '<header><div style="background:#131d32;color:white;text-align:center;padding:4px;font-size:13px">V2 Preview · Fictional data only</div>'))
  writeFileSync(join(dir,'_headers'), '/*\n  X-Robots-Tag: noindex, nofollow, noarchive\n  Referrer-Policy: no-referrer\n  X-Content-Type-Options: nosniff\n  X-Frame-Options: DENY\n')
  writeFileSync(join(dir,'robots.txt'), 'User-agent: *\nDisallow: /\n')
}

async function api(path, body, optional=false) {
  const res=await fetch('https://api.cloudflare.com/client/v4'+path,{
    method:body?'POST':'GET',redirect:'error',signal:AbortSignal.timeout(15000),
    headers:{Authorization:'Bearer '+process.env.CLOUDFLARE_API_TOKEN,'Content-Type':'application/json'},
    body:body?JSON.stringify(body):undefined
  })
  const data=await res.json()
  if (optional && res.status===404 && data.errors?.some(e=>e.code===8000007)) return null
  if (!res.ok || !data.success) throw Error('Cloudflare HTTP '+res.status+' codes '+data.errors?.map(e=>e.code))
  return data.result
}

export async function provision(mode, account, request=api) {
  if (!['prepare','bind'].includes(mode) || !/^[0-9a-f]{32}$/i.test(account)) throw Error('Invalid preview configuration')
  const base='/accounts/'+account+'/pages/projects'
  const path=base+'/'+project
  const zones=await request('/zones?name=trendinary.com&account.id='+account)
  if(zones.length!==1 || zones[0].name!=='trendinary.com' || zones[0].status!=='active') throw Error('Expected one active Trendinary zone')
  const records='/zones/'+zones[0].id+'/dns_records'
  const check=async()=>{
    const found=await request(records+'?name='+host)
    if (found.length && !(found.length===1 && found[0].name===host && found[0].type==='CNAME' && found[0].content===target)) throw Error('Existing v2 DNS record conflicts. No overwrite.')
    return found.length
  }
  const existing=await check()
  let site=await request(path,undefined,true)
  if (!site) {
    if (existing || mode!=='prepare') throw Error('Missing preview project')
    site=await request(base,{name:project,production_branch:'v2'})
  }
  if(site.name!==project || site.subdomain!==target || site.production_branch!=='v2' || site.source?.type ||
    site.domains?.some(d=>d!==target && d!==host)) throw Error('Unexpected Pages project configuration')
  if (mode==='prepare') return
  const domains=await request(path+'/domains')
  if (!domains.some(d=>d.name===host)) await request(path+'/domains',{name:host})
  if (!(await check())) await request(records,{type:'CNAME',name:host,content:target,proxied:true,ttl:1,comment:marker})
}

if (process.argv[1] && import.meta.url===pathToFileURL(process.argv[1]).href) {
  const [, ,mode,dir]=process.argv
  if (mode==='stage') stage(dir)
  else {
    if (!process.env.CLOUDFLARE_API_TOKEN || !process.env.CLOUDFLARE_ACCOUNT_ID) throw Error('Cloudflare credentials unavailable to preview workflow')
    await provision(mode,process.env.CLOUDFLARE_ACCOUNT_ID)
  }
}
