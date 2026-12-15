import assert from 'node:assert/strict'
import test from 'node:test'
import { fork, spawnSync } from 'node:child_process'
import { once } from 'node:events'
import { mkdtempSync, rmSync, copyFileSync, constants } from 'node:fs'
import { join, basename } from 'node:path'
import { tmpdir } from 'node:os'
import { DatabaseSync, backup } from 'node:sqlite'
import { bounds, sample, reserve, finish, read, claimNotice } from './edition-recovery.mjs'

const start = Date.UTC(2026, 5, 12, 9)
const next = start + 120_000
const prefix = 'trendinary-fixture-'
const filename = 'rehearsal.sqlite'
const open = path => new DatabaseSync(path, {timeout: 3000})

function setup(t) {
  const dir = mkdtempSync(join(tmpdir(), prefix))
  const db = open(join(dir, filename))
  t.after(() => {
    if (db.isOpen) db.close()
    rmSync(dir, {recursive:true, force:true})
  })
  // Only this newly created, disposable test database has these tables.
  db.exec(`
    PRAGMA synchronous=FULL;
    CREATE TABLE demo_control(
      id INTEGER PRIMARY KEY CHECK(id=1), token INTEGER NOT NULL, owner TEXT,
      slot INTEGER NOT NULL, attempted INTEGER NOT NULL,
      phase TEXT NOT NULL CHECK(phase IN ('empty','pending','failed','published'))
    ) STRICT;
    INSERT INTO demo_control VALUES(1,0,NULL,0,0,'empty');
    CREATE TABLE demo_snapshot(
      id INTEGER PRIMARY KEY CHECK(id=1), slot INTEGER NOT NULL, token INTEGER NOT NULL,
      published INTEGER NOT NULL, bytes TEXT NOT NULL CHECK(length(CAST(bytes AS BLOB)) <= ${bounds.bytes}),
      digest TEXT NOT NULL, notice INTEGER NOT NULL CHECK(notice IN (0,1))
    ) STRICT;
    CREATE TABLE demo_chart(
      rank INTEGER PRIMARY KEY CHECK(rank BETWEEN 1 AND 20),
      body TEXT NOT NULL CHECK(length(CAST(body AS BLOB)) <= 2048)
    ) STRICT;
  `)
  return {db, dir}
}

function publish(db, owner, slot, count, checkpoint) {
  const lease = reserve(db, owner, slot, slot)
  if (!lease) return 'busy'
  const bytes = sample(lease, count, slot + 1000)
  return finish(db, lease, bytes, slot + 1000, checkpoint)
}

// Fresh processes only access the relative filename in the private test
// directory. A killed writer never runs cleanup or a manual rollback.
function child(mode) {
  assert.ok(basename(process.cwd()).startsWith(prefix))
  const db = open(filename)
  if (mode === 'race') {
    process.once('message', owner => {
      const result = publish(db, owner, start, 20)
      db.close()
      process.send(result, () => process.disconnect())
    })
    process.send('ready')
    return
  }
  if (mode === 'read') {
    process.stdout.write(JSON.stringify(read(db, Number(process.argv[3]))))
    db.close()
    return
  }
  assert.ok(['rows-written','before-commit','after-commit'].includes(mode))
  publish(db, 'b', next, 3, point => {
    if (point === mode) process.kill(process.pid, 'SIGKILL')
  })
  throw Error('crash checkpoint not reached')
}

function run(dir, mode, now = 0) {
  const result = spawnSync(process.execPath, [import.meta.filename, mode, String(now)], {
    cwd:dir, env:{}, timeout:10_000, encoding:'utf8'
  })
  if (result.error) throw result.error
  if (mode !== 'read') {
    assert.equal(result.signal, 'SIGKILL', result.stderr)
    return
  }
  assert.equal(result.status, 0, result.stderr)
  return JSON.parse(result.stdout)
}

if (process.argv[2]) {
  child(process.argv[2])
} else {
  for (const n of [20,3,0]) {
    test('recovery · a new reader sees the identical committed ' + n + '-row edition', t => {
      const {db,dir} = setup(t)
      assert.equal(publish(db, 'a', start, n), 'published')
      const view = read(db, start + 1000)
      assert.equal(view.state, n ? 'current' : 'quiet')
      assert.equal(view.canAlert, n > 0)
      assert.equal(view.snapshot.rows.length, n)
      assert.equal(JSON.stringify(view.snapshot), sample({slot:start,token:1}, n, start + 1000))
      db.close()
      assert.deepEqual(run(dir, 'read', start + 2000), view)
      assert.deepEqual(run(dir, 'read', start + 3000), view)
    })
  }

  test('recovery · no shortlist and bad packets never refresh or erase the prior chart', t => {
    const {db,dir} = setup(t)
    const cold = start - 120_000
    assert.equal(finish(db, reserve(db, 'a', cold, cold), null, cold), 'rejected')
    assert.equal(run(dir, 'read', cold).state, 'unavailable')
    assert.equal(publish(db, 'a', start, 20), 'published')
    const prior = read(db, start+1000)
    const edits = [
      () => null, () => '{', () => 'é'.repeat(bounds.bytes/2+1),
      p => { p.complete = false }, p => { p.zeroEligible = true },
      p => { p.rows = [] }, p => { p.coverage.pop() },
      p => { p.coverage[0].through = start }, p => { p.rows[0].generation = 'other' },
      p => { p.cutoff++ }, p => { p.published++ }, p => { p.schema = 'unknown' },
      p => { p.rows.push(p.rows[0]) }
    ]
    for (const edit of edits) {
      const lease = reserve(db, 'b', next, next)
      const p = JSON.parse(sample(lease, 20, next+1))
      const replacement = edit(p)
      assert.equal(finish(db, lease, replacement === undefined ? JSON.stringify(p) : replacement, next+1), 'rejected')
      const current = read(db, next+1)
      assert.equal(current.attempted, next)
      assert.equal(current.state, 'degraded')
      assert.equal(current.canAlert, false)
      assert.equal(current.digest, prior.digest)
      assert.deepEqual(current.snapshot, prior.snapshot)
    }
    assert.deepEqual(run(dir, 'read', next+1), read(db, next+1))
    assert.equal(publish(db, 'a', next, 3), 'published')
    assert.equal(read(db, next+1000).state, 'current')
  })

  for (const point of ['rows-written','before-commit','after-commit']) {
    test('recovery · terminate a real child at ' + point + ' and reopen in another process', t => {
      const {db,dir} = setup(t)
      assert.equal(publish(db, 'a', start, 20), 'published')
      db.close()
      run(dir, point)
      const view = run(dir, 'read', next+1000)
      const committed = point === 'after-commit'
      assert.equal(view.state, committed ? 'current' : 'degraded')
      assert.equal(view.canAlert, committed)
      assert.equal(view.attempted, next)
      const expected = committed ? sample({slot:next,token:2}, 3, next+1000)
        : sample({slot:start,token:1}, 20, start+1000)
      assert.equal(JSON.stringify(view.snapshot), expected)
      const replica = open(join(dir,filename))
      try {
        const at = next + bounds.lease
        assert.equal(reserve(replica,'a',next,at-1), null)
        const retry = reserve(replica,'a',next,at)
        if (committed) assert.equal(retry,null)
        else {
          assert.equal(retry.token,3)
          assert.equal(finish(replica,retry,sample(retry,3,at+1),at+1),'published')
          assert.equal(reserve(replica,'b',next,at+2),null)
        }
        assert.equal(read(replica,at+2).snapshot.rows.length,3)
      } finally { replica.close() }
    })
  }

  test('recovery · two ready publisher processes contend for one slot', async t => {
    const {db,dir} = setup(t)
    const workers = ['a','b'].map(() => {
      const proc = fork(import.meta.filename, ['race'], {
        cwd:dir, env:{}, execArgv:[], timeout:10_000
      })
      t.after(() => { if (proc.exitCode === null) proc.kill() })
      return {proc, ready:once(proc,'message',{signal:AbortSignal.timeout(8000)}), exit:once(proc,'exit')}
    })
    for (const [message] of await Promise.all(workers.map(w=>w.ready))) assert.equal(message,'ready')
    const answers = workers.map(({proc}, i) => {
      const answer = once(proc,'message',{signal:AbortSignal.timeout(8000)})
      proc.send(i === 0 ? 'a' : 'b')
      return answer
    })
    assert.deepEqual((await Promise.all(answers)).map(([message])=>message).sort(), ['busy','published'])
    for (const w of workers) assert.deepEqual(await w.exit, [0,null])
    assert.equal(reserve(db, 'a', start, start+2000), null)
    assert.equal(db.prepare('SELECT token FROM demo_control').get().token, 1)
    assert.deepEqual(run(dir,'read',start+2000), read(db,start+2000))
  })

  test('recovery · expired, superseded and retried writers cannot move the pointer', t => {
    const {db} = setup(t)
    assert.equal(reserve(db,'a',next,start), null)
    const old = reserve(db,'a',start,start)
    const at = start + bounds.lease
    assert.equal(reserve(db,'b',start,at-1), null)
    assert.equal(finish(db,old,sample(old,20,at),at), 'fenced')
    const lease = reserve(db,'b',start,at)
    assert.ok(lease.token > old.token)
    assert.equal(finish(db,old,sample(old,20,at+1),at+1), 'fenced')
    assert.equal(finish(db,lease,sample(lease,3,at+1),at+1), 'published')
    assert.equal(finish(db,lease,sample(lease,20,at+2),at+2), 'fenced')
    assert.equal(finish(db,old,null,at+2), 'fenced')
    assert.equal(reserve(db,'a',start,at+3), null)
    assert.equal(read(db,at+3).snapshot.rows.length, 3)
  })

  test('recovery · source expiry and chart expiry suppress notices', t => {
    const {db,dir} = setup(t)
    publish(db,'a',start,20)
    const g = read(db,start+1000).snapshot.generation
    assert.equal(read(db,start).state,'unavailable')
    assert.equal(read(db,start+bounds.notes).state,'current')
    for (const [age,state] of [[bounds.notes+1,'degraded'],[bounds.fresh+1,'stale'],[bounds.display+1,'unavailable']]) {
      const view = run(dir,'read',start+age)
      assert.equal(view.state,state)
      assert.equal(view.canAlert,false)
      assert.equal(claimNotice(db,g,start+age),false)
    }
  })

  test('recovery · duplicate and wrong-generation notices stay suppressed after restart', t => {
    const {db,dir} = setup(t)
    publish(db,'a',start,20)
    const g = read(db,start+1000).snapshot.generation
    assert.equal(claimNotice(db,'unknown',start+1000),false)
    assert.equal(claimNotice(db,g,start+1000),true)
    assert.equal(claimNotice(db,g,start+1000),false)
    db.close()
    assert.equal(run(dir,'read',start+1000).canAlert,false)
    const replica = open(join(dir,filename))
    try {
      assert.equal(claimNotice(replica,g,start+2000),false)
      assert.equal(publish(replica,'b',next,0),'published')
      assert.equal(claimNotice(replica,g,next+1000),false)
      assert.equal(claimNotice(replica,read(replica,next+1000).snapshot.generation,next+1000),false)
    } finally { replica.close() }
  })

  test('recovery · database lock fails closed and unlock restores the same bytes', t => {
    const {db,dir} = setup(t)
    publish(db,'a',start,20)
    const expected = read(db,start+1000)
    const other = new DatabaseSync(join(dir,filename),{timeout:20})
    try {
      db.exec('BEGIN EXCLUSIVE')
      assert.deepEqual(read(other,start+2000),{state:'unavailable',snapshot:null,canAlert:false})
      db.exec('ROLLBACK')
      assert.deepEqual(read(other,start+2000),expected)
    } finally { other.close() }
  })

  test('recovery · broken checksums, mixed rows or missing data suppress the entire chart', t => {
    const {db,dir} = setup(t)
    for (const [i, mutation] of [
      "UPDATE demo_snapshot SET digest='wrong'",
      "UPDATE demo_chart SET body='{}' WHERE rank=1",
      "DELETE FROM demo_chart WHERE rank=2",
      "UPDATE demo_snapshot SET slot=slot+1"
    ].entries()) {
      const at = start+i*120_000
      assert.equal(publish(db, 'a', at, 3), 'published')
      db.exec(mutation)
      assert.deepEqual(run(dir,'read',at+1000), {state:'unavailable',snapshot:null,canAlert:false})
    }
  })

  test('recovery · restore a clean offline copy and time a rollback to known bytes', async t => {
    const {db,dir} = setup(t)
    publish(db,'a',start,20)
    assert.equal(claimNotice(db,read(db,start+1000).snapshot.generation,start+1000),true)
    const previous = read(db,start+1000)
    const archive = join(dir,'baseline.sqlite')
    await backup(db, archive)
    publish(db,'b',next,3)
    assert.equal(read(db,next+1000).snapshot.rows.length,3)
    const destination = mkdtempSync(join(dir,prefix))
    const begin = performance.now()
    copyFileSync(archive,join(destination,filename),constants.COPYFILE_EXCL)
    const restored = run(destination,'read',next+1000)
    assert.deepEqual(restored, previous)
    assert.equal(read(db,next+1000).snapshot.rows.length,3)
    const ms = performance.now()-begin
    t.diagnostic('Restore and cold read in '+ms.toFixed(1)+' ms. Missing baseline rows 0/20. One later edition excluded.')
    assert.ok(ms < 15*60_000)
  })
}
