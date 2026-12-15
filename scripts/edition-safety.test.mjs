import test from 'node:test'
import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
import {createHash} from 'node:crypto'
import {stripTypeScriptTypes} from 'node:module'
import vm from 'node:vm'
import {sharedKey, safetyDrill, rollbackDrill} from './edition-safety.mjs'

const read = path => readFileSync(new URL('../' + path, import.meta.url), 'utf8')
const chart = '/api/v1/trends', detail = chart + '/paper-kites'
const get = (path, headers = {}) => ({method:'GET', path, headers})
const response = {status:200, headers:{'content-type':'application/json', 'cache-control':'public, max-age=15'}}
const tenants = ['indigo','amber']

function publish(d) {
  for (const path of [chart, detail]) assert.equal(d.startFill(get(path))(response), true)
}
function verify(d, version) {
  if (version) {
    const row = d.detail()
    assert.equal(row.evidenceVersion, version)
    assert.equal(d.chart()[0], row)
    assert.equal(d.read(get(chart)).body[0], row)
    assert.equal(d.read(get(detail)).body, row)
    for (const tenant of tenants) {
      assert.equal(d.brief(tenant).topic, row)
      assert.equal(d.alert(tenant).topic, row)
      assert.equal(d.canDeliver(tenant, d.alert(tenant)), true)
    }
  } else {
    assert.equal(d.detail(), null)
    assert.equal(d.chart(), null)
    for (const path of [chart, detail]) {
      assert.equal(d.read(get(path), true), null)
      assert.equal(d.startFill(get(path))(response), false)
    }
    for (const tenant of tenants) {
      assert.equal(d.brief(tenant), null)
      assert.equal(d.alert(tenant), null)
    }
  }
}

const cases = [
  ['timing','correct'], ['attribution','correct'], ['merged-topics','correct'], ['disputed-claim','correct'],
  ['uncertain-identity','remove'], ['sensitive-rumor','remove'], ['minor','remove'],
  ['permission-withdrawn','remove'], ['source-withdrawn','remove'], ['duplicate','remove'],
  ['disputed-claim','remove','uphold'], ['uncertain-identity','remove','restore']
]
for (const [reason, action, appeal] of cases) {
  test('correction · '+reason+' · '+action+(appeal?' · '+appeal:''), () => {
    const d = safetyDrill()
    publish(d)
    verify(d, 1)
    const original = d.detail()
    const delayed = [chart,detail].map(path => d.startFill(get(path)))
    const queued = tenants.map(t => d.alert(t))
    const ticket = d.report(reason)
    assert.equal(d.queue(), ticket)
    const urgent = ['minor','uncertain-identity','sensitive-rumor'].includes(reason)
    assert.equal(ticket.owner, urgent ? 'safety editor' : 'duty editor')
    assert.equal(ticket.dueBy - original.published, (urgent ? 15 : 240) * 60_000)
    verify(d, null)
    assert.throws(() => d.review({...ticket}, ticket.owner, action))
    assert.throws(() => d.review(ticket, 'unassigned', action))
    assert.throws(() => d.review(ticket, ticket.owner, 'restore'))
    d.review(ticket, ticket.owner, action)
    assert.equal(d.queue(), null)
    assert.throws(() => d.review(ticket, ticket.owner, action))
    const expected = [{reason,action}]
    if (appeal) {
      verify(d, null)
      const second = d.report('appeal')
      assert.equal(second.owner,'appeals editor')
      verify(d, null)
      d.review(second, second.owner, appeal)
      expected.push({reason:'appeal',action:appeal})
    }
    const version = appeal === 'restore' || action === 'correct' ? 2 : null
    for (const path of [chart,detail]) assert.equal(d.read(get(path), true), null)
    if (version) {
      publish(d)
      assert.notEqual(d.detail().note, original.note)
      assert.ok(d.detail().revision > original.revision)
      assert.equal(d.detail().published, original.published)
    }
    for (const finish of delayed) assert.equal(finish(response), false)
    for (const [i, tenant] of tenants.entries()) assert.equal(d.canDeliver(tenant, queued[i]), false)
    verify(d, version)
    assert.deepEqual(d.audit(), expected)
  })
}

test('reports · closed categories, single assignment, exact approvals and expired sends', () => {
  const d = safetyDrill()
  for (const bad of ['appeal','unknown',null,{},['minor'],{reason:'minor',reporter:'fictional'}]) {
    assert.throws(() => d.report(bad))
  }
  assert.deepEqual(d.audit(),[])
  const t = d.report('minor')
  assert.throws(() => d.report('timing'))
  assert.throws(() => d.review(t, t.owner, 'correct'))
  d.review(t, t.owner, 'remove')
  d.advance(60_000)
  const appeal = d.report('appeal')
  d.review(appeal, appeal.owner, 'restore')
  assert.equal(d.alert('amber'), null)
  assert.equal(d.startFill(get(chart))(response), false)
})

test('cache · only two anonymous GET keys, closed response and no cross-tenant receipts', () => {
  const d = safetyDrill()
  publish(d)
  assert.equal(d.canDeliver('amber', d.alert('indigo')), false)
  assert.equal(d.canDeliver('amber', {...d.alert('amber')}), false)
  assert.equal(d.brief('unknown'), null)
  for (const tenant of tenants) {
    assert.equal(d.brief(tenant).tenant, tenant)
    assert.equal(d.alert(tenant).tenant, tenant)
    assert.ok(!JSON.stringify(d.read(get(chart))).includes(tenant))
  }
  for (const bad of [
    ...['authorization','Cookie','x-tenant','x-api-key','Origin','cache-control'].map(k => get(chart, {[k]:'fixture'})),
    {...get(chart),tenant:'indigo'}, get(chart+'?view=personal'), get(chart+'/'), get('/admin'),
    get(detail+'/history'), get('/api/v1/integrations/notes'), get('/assets/private'), get('/unknown'),
    {...get(chart),method:'HEAD'}, {...get(chart),method:'POST'}, get(chart, new Headers()), null
  ]) {
    assert.equal(d.read(bad,true), null)
    assert.equal(d.startFill(bad)(response), false)
  }
  for (const bad of [
    {...response,status:302}, {...response,status:500}, {...response,body:d.brief('amber')},
    ...[{'set-cookie':'mock'}, {Vary:'Cookie'}, {'cache-control':'private'}, {'cache-control':'no-store'},
      {'cache-control':'public, max-age=3600'}].map(h => ({...response,headers:{...response.headers,...h}}))
  ]) {
    publish(d)
    const outstanding = d.startFill(get(chart))
    const responseHandler = d.startFill(get(chart))
    assert.equal(responseHandler(bad), false)
    assert.equal(responseHandler(response), false)
    assert.equal(outstanding(response), false)
    assert.equal(d.read(get(chart),true), null)
  }
  const request = get(chart), finish = d.startFill(request)
  request.headers.cookie = 'fictional'
  assert.equal(finish(response), false)
})

test('timeout · deadlines are absolute, including late cache fills, stale fallback and expiry', () => {
  const d = safetyDrill(), expected = structuredClone(d.chart())
  const receipt = d.alert('amber')
  d.advance(14_999)
  publish(d)
  assert.equal(d.read(get(chart)).state, 'current')
  d.advance(1)
  assert.equal(d.read(get(chart)), null)
  assert.deepEqual(d.read(get(chart),true), {state:'stale',body:expected})
  assert.equal(d.canDeliver('amber',receipt),false)
  assert.equal(d.startFill(get(chart))(response),false)
  d.advance(30_000)
  assert.equal(d.read(get(chart),true), null)
  assert.equal(d.read(get(detail),true), null)
  assert.throws(() => d.advance(-1))
})

test('rollback · require compatible reads, probe both artifacts, measure the simulated deadline', () => {
  for (const elapsedMs of [1000,900000,900001]) {
    const d = safetyDrill(), r = rollbackDrill(d)
    const initial = r.current(), frozen = structuredClone(d.chart())
    assert.throws(() => r.promote('additive',1000))
    r.checkPrevious()
    assert.throws(() => r.promote('breaking',1000))
    assert.deepEqual(r.current(),initial)
    r.promote('additive',1000)
    assert.deepEqual(r.current(),{worker:'edge-2',fly:'go-2',schema:2})
    assert.throws(() => r.restore(999))
    d.advance(elapsedMs)
    assert.deepEqual(r.restore(1000+elapsedMs),{elapsedMs,withinTarget:elapsedMs<=900000})
    assert.deepEqual(r.current(),{...initial,schema:2})
    assert.deepEqual(d.chart(),frozen)
  }
})

test('rollback · a correction or removal cannot be undone by reverting code', () => {
  for (const action of ['remove','correct']) {
    const d = safetyDrill(), r = rollbackDrill(d)
    r.checkPrevious()
    r.promote('additive',1000)
    const t = d.report('disputed-claim')
    d.review(t,t.owner,action)
    assert.throws(() => r.restore(5000))
    assert.equal(d.detail()?.evidenceVersion, action === 'remove' ? undefined : 2)
  }
})

test('route inventory · match the 31 API paths, 16 UI entries and all registered admin and integration methods', () => {
  const spec = JSON.parse(read('docs/openapi.yaml')).paths
  const methods = Object.entries(spec).flatMap(([path,ops]) =>
    Object.keys(ops).filter(k=>k!=='parameters').map(k=>k.toUpperCase()+' '+path))
  const routes = file => [...read('internal/httpapi/'+file+'.go').matchAll(/HandleFunc\("([^"]+)"/g)].map(m=>m[1])
  const server = routes('server'), admin = routes('admin')
  assert.equal(Object.keys(spec).length,31)
  assert.deepEqual(server.toSorted(),methods.toSorted())
  assert.equal(admin.length,26)
  assert.ok(admin.every(item => item.includes(' /api/v1/admin/')))
  const extra = read('internal/httpapi/integration.go')
  assert.match(extra,/r.URL.Path != "\/api\/v1\/integrations\/notes"/)
  assert.match(extra,/r.Method != http.MethodGet/)
  const ui = [...read('src/router.tsx').matchAll(/path: "([^"]+)"/g)].map(m=>m[1])
  assert.equal(ui.length,16)
  for (const path of ui) assert.equal(sharedKey(get(path)),null)
  for (const entry of [...server,...admin,'GET /api/v1/integrations/notes']) {
    const [method, template] = entry.split(' ')
    const path = template.replace('{slug}','paper-kites')
    assert.equal(sharedKey({...get(path),method}), path===chart?'chart':path===detail?'detail':null)
    assert.equal(sharedKey(get(path,{Cookie:'fixture'})),null)
  }
})

test('pinned edge · replay actual Worker with synthetic upstream, no request reaches a network', async () => {
  const file = read('infra/edge.ts')
  const blob = createHash('sha1').update('blob '+Buffer.byteLength(file)+'\0').update(file).digest('hex')
  assert.equal(blob,'4da42145b9db07883fa6440a2d15a69071b6efb7')
  const code = stripTypeScriptTypes(file).replace('export default','const worker = ')+'\nworker'
  const worker = vm.runInNewContext(code,{URL,Request,Headers,Response,
    fetch:async request => {
      const path = new URL(request.url).pathname
      return new Response('fixture',{headers:path.startsWith('/api/v1/following/')?{'cache-control':'no-store'}:{}})
    }
  },{timeout:1000})
  for (const [path, expected] of [[chart,null],['/api/v1/following/state','no-store'],
    ['/assets/fixture-a1b2c3.js','public, max-age=31536000, immutable']]) {
    const response = await worker.fetch(new Request('https://preview.invalid'+path))
    assert.equal(response.headers.get('cache-control'),expected)
  }
})
