import { createServer } from 'node:http'

import {featurePage} from './features.mjs'
import {billboardPage} from './edition-fixtures.mjs'
import {comparisonPage} from './compare.mjs'
const compare=comparisonPage()
const review=featurePage()
const page = billboardPage()
createServer((req, res) => {
  if(req.method==='GET'&&req.url==='/feature')return res.writeHead(301,{Location:'/features'}).end()
  if (req.method !== 'GET' || !['/', '/index.html','/features','/compare'].includes(req.url)) {
    return res.writeHead(404).end()
  }
  res.writeHead(200, {'Content-Type':'text/html; charset=utf-8','Cache-Control':'no-store'})
  res.end(req.url==='/compare'?compare:req.url==='/features'?review:page)
}).listen(4173, '127.0.0.1', () => console.log('Fictional edition at http://127.0.0.1:4173'))
