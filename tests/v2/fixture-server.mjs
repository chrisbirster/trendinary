import { createServer } from 'node:http'
import { writeFileSync, mkdtempSync, readFileSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { execFileSync } from 'node:child_process'
import { stage } from '../../v2/preview.mjs'

// A separate, immutable reference. Never regenerate it from the candidate.
const baseline='34bd6ba6761f781334e147bdb2d6da3b31ac6c7b'
const tmp=mkdtempSync(join(tmpdir(),'trendinary-test-'))
let candidate,reference
try {
  stage(join(tmp,'site'))
  candidate=readFileSync(join(tmp,'site/index.html'))
  for(const file of ['index.html','preview.mjs']){
    const bytes=execFileSync('git',['show',baseline+':v2/'+file])
    writeFileSync(join(tmp,file),bytes)
  }
  execFileSync(process.execPath,[join(tmp,'preview.mjs'),'stage',join(tmp,'golden')])
  reference=readFileSync(join(tmp,'golden/index.html'))
} finally { rmSync(tmp,{recursive:true,force:true}) }
createServer((req,res)=>{
  if(req.method!=='GET'||!['/','/baseline'].includes(req.url))return res.writeHead(404).end()
  res.writeHead(200,{'Content-Type':'text/html; charset=utf-8','Cache-Control':'no-store'})
  res.end(req.url==='/'?candidate:reference)
}).listen(4188,'127.0.0.1')
