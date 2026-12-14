import { createServer } from 'node:http'
import { readFileSync } from 'node:fs'

import {featurePage} from './features.mjs'
const review=featurePage()
const page = readFileSync(new URL('index.html', import.meta.url))
createServer((req, res) => {
  if (req.method !== 'GET' || !['/', '/index.html','/feature'].includes(req.url)) {
    return res.writeHead(404).end()
  }
  res.writeHead(200, {'Content-Type':'text/html; charset=utf-8','Cache-Control':'no-store'})
  res.end(req.url==='/feature'?review:page)
}).listen(4173, '127.0.0.1', () => console.log('Fictional edition at http://127.0.0.1:4173'))
