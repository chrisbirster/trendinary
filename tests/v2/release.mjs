import { readFileSync } from 'node:fs'
import { execFileSync } from 'node:child_process'
import { pathToFileURL } from 'node:url'
import { join } from 'node:path'
import { setTimeout as pause } from 'node:timers/promises'

const project='trendinary-v2-1351878858'
const host='v2.trendinary.com'
export async function release({current,publish,smoke,rollback,sha}) {
  const old=await current()
  if(!old.id || !old.healthy) throw Error('No healthy rollback point')
  await smoke(old.url)
  try {
    await publish()
    const next=await current()
    if(next.id===old.id || next.sha!==sha || !next.healthy) throw Error('Unconfirmed preview revision')
    await smoke('https://'+host+'/',true)
  } catch(error) {
    const active=await current()
    if(active.id!==old.id && active.sha===sha) {
      await rollback(old.id)
      if((await current()).id!==old.id) throw Error('Rollback unconfirmed')
      await smoke('https://'+host+'/')
      console.log('Previous preview restored')
    }
    throw error
  }
}
if(process.argv[1] && import.meta.url===pathToFileURL(process.argv[1]).href){
  const {GITHUB_SHA:sha,GITHUB_REF:ref,CLOUDFLARE_ACCOUNT_ID:account,CLOUDFLARE_API_TOKEN:token}=process.env
  if(ref!=='refs/heads/v2'||!token||!/^\w{32}$/.test(account)||!/^\w{40}$/.test(sha))throw Error('Invalid preview configuration')
  const cwd=process.argv[2]
  const expected=readFileSync(join(cwd,'site/index.html'),'utf8')
  const api=async(path='')=>{
    const res=await fetch('https://api.cloudflare.com/client/v4/accounts/'+account+'/pages/projects/'+project+path,{
      method:path?'POST':'GET',headers:{Authorization:'Bearer '+token},redirect:'error',signal:AbortSignal.timeout(15000)})
    if(!res.ok)throw Error('Pages request failed '+res.status)
    return (await res.json()).result
  }
  await release({sha,
    async current(){
      const site=await api()
      if(site.name!==project||site.production_branch!=='main'||site.source?.type||
        !site.domains.includes(host)||site.domains.some(d=>![host,project+'.pages.dev'].includes(d)))throw Error('Unexpected preview configuration')
      const d=site.canonical_deployment
      if(!/^[a-f0-9-]{36}$/.test(d.id)||new URL(d.url).hostname.split('.').slice(1).join('.')!==project+'.pages.dev')throw Error('Unexpected deployment')
      return {id:d.id,sha:d.deployment_trigger?.metadata?.commit_hash,url:d.url,healthy:d.latest_stage.status==='success'}
    },
    publish:()=>execFileSync(join(cwd,'cli/node_modules/.bin/wrangler'),['pages','deploy','site','--project-name',project,'--branch','main','--commit-hash',sha],{cwd,stdio:'inherit',timeout:120000}),
    rollback:id=>api('/deployments/'+id+'/rollback'),
    async smoke(url,exact){
      for(let i=0;i<10;i++){
        const res=await fetch(url,{redirect:'error',signal:AbortSignal.timeout(7000)}).catch(()=>null)
        if(res?.ok && /noindex/i.test(res.headers.get('x-robots-tag'))){
          const body=await res.text()
          if(body.includes('V2 Preview · Fictional data only') && (!exact||body===expected))return
        }
        await pause(4000)
      }
      throw Error('Preview HTTPS check failed')
    }
  })
}
