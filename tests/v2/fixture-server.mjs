import { createServer } from 'node:http'
import { writeFileSync, mkdtempSync, readFileSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { execFileSync } from 'node:child_process'
import { stage } from '../../v2/preview.mjs'

// A separate, immutable reference. Never regenerate it from the candidate.
const baseline='5533d9a950ed22d9bb0ee0cd212ec02e09cfb8e9'
const tmp=mkdtempSync(join(tmpdir(),'trendinary-test-'))
let candidate,reference,review,compare
try {
  stage(join(tmp,'site'))
  compare=readFileSync(join(tmp,"site/compare.html"))
  review=readFileSync(join(tmp,"site/features.html"))
  candidate=readFileSync(join(tmp,'site/index.html'))
  for(const file of ['index.html','preview.mjs']){
    const bytes=execFileSync('git',['show',baseline+':v2/'+file])
    writeFileSync(join(tmp,file),bytes)
  }
  execFileSync(process.execPath,[join(tmp,'preview.mjs'),'stage',join(tmp,'golden')])
  reference=readFileSync(join(tmp,'golden/index.html'))
} finally { rmSync(tmp,{recursive:true,force:true}) }
createServer((req,res)=>{
  if(req.method==='GET'&&req.url==='/feature')return res.writeHead(301,{Location:'/features'}).end()
  if(req.method!=='GET'||!['/','/baseline','/features','/compare'].includes(req.url))return res.writeHead(404).end()
  res.writeHead(200,{'Content-Type':'text/html; charset=utf-8','Cache-Control':'no-store'})
  res.end(req.url==='/compare'?compare:req.url==='/features'?review:req.url==='/'?candidate:reference)
}).listen(4188,'127.0.0.1')
