import test from 'node:test';
import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { summarize } from './selection-diagnostic.mjs';

const stage = (stage, attrs = {}) => [
  { msg: 'scanner stage started', stage, ...(['signal-persistence', 'publish-chart'].includes(stage) ? attrs : {}) },
  { msg: 'scanner stage finished', stage, ...(['signal-persistence', 'publish-chart'].includes(stage) ? {} : attrs) },
];
const done = { msg: 'scanner pipeline returned', context_error: null };
const start = (clusters, eligible_candidates, shortlist) => [
  ...stage('clustering', { clusters }),
  ...stage('candidate-selection', { eligible_candidates, shortlist }),
];
const attempt = (name, success = true) => stage(name, { success });
const score = (ok = true) => [...attempt('identity-resolution'), ...attempt('scoring', ok)];
const snapshot = (ok = true) => attempt('snapshot-persistence', ok);
const publish = trends => [...stage('chart-persistence'), ...stage('publish-chart', { trends }), done];

test('eligibility and shortlist losses receive no scores', () => {
  const rows = [...start(9, 6, 3), ...score(), ...score(), ...score(),
    ...stage('signal-persistence', { candidates: 3 }), ...snapshot(), ...snapshot(), ...publish(2)];
  const a = summarize(rows, 2);
  assert.deepEqual(a, summarize(rows, 2));
  assert.deepEqual(a.counts, { discovered: 9, eligible: 6, shortlisted: 3, scored: 3, finalized: 2, published: 2 });
  assert.deepEqual(a.excluded, { eligibility: 3, shortlist: 3, publishLimit: 1 });
});

test('failures, nonfatal warnings and reserve backfill remain distinct', () => {
  const a = summarize([...start(5, 5, 5), ...attempt('calibration', false),
    ...attempt('identity-resolution', false), ...score(false), ...score(), ...score(),
    ...attempt('identity-resolution'), ...attempt('rolling-evidence', false), ...attempt('scoring'),
    ...stage('signal-persistence', { candidates: 3 }), ...snapshot(false),
    ...attempt('membership-persistence', false), ...attempt('trend-decoration', false),
    ...snapshot(), ...snapshot(), ...publish(2)], 2);
  assert.deepEqual(a.failed, { identity: 1, scoring: 1, snapshot: 1 });
  assert.deepEqual(a.degraded, { calibration: 1, evidence: 1, membership: 1, decoration: 1 });
  assert.equal(a.counts.scored, 3);
  assert.equal(a.counts.published, 2);
  assert.equal(a.excluded.publishLimit, 0);
});

test('empty shortlist has no publication', () => {
  const a = summarize([...start(3, 0, 0), done], 20);
  assert.equal(a.excluded.eligibility, 3);
  assert.equal(a.counts.published, 0);
});

test('reject incomplete, cancelled, inconsistent and mixed scans', () => {
  const one = [...start(1, 1, 1), ...score(), ...stage('signal-persistence', { candidates: 1 })];
  for (const rows of [
    [...one, done], [...one, ...snapshot(), ...publish(0)], [...one, ...publish(0)],
    [...one, ...snapshot(), stage('chart-persistence')[0], done],
    [...start(0, 0, 0), { ...done, context_error: 'cancelled' }],
    [...start(0, 0, 0), done, ...start(0, 0, 0), done],
    [...start(1, 2, 0), done], [...start(1, 1, 1), ...score(), ...snapshot(), ...publish(1)].slice(0, -1),
  ]) assert.throws(() => summarize(rows, 2));
});

test('all snapshot failures leave no ranked exclusions', () => {
  const result = summarize([...start(2, 2, 2), ...score(), ...score(),
    ...stage('signal-persistence', { candidates: 2 }), ...snapshot(false), ...snapshot(false), ...publish(0)], 2);
  assert.equal(result.failed.snapshot, 2);
  assert.equal(result.counts.finalized, 0);
  assert.equal(result.excluded.publishLimit, 0);
});

test('batch failures cannot masquerade as ranking loss', () => {
  const rows = [...start(3, 3, 3), ...score(), ...score(), ...score()];
  const batch = stage('signal-persistence', { candidates: 3 });
  assert.throws(() => summarize([...rows, batch[0], done], 2));
  assert.throws(() => summarize([...rows, ...batch, ...snapshot(), ...snapshot(),
    stage('chart-persistence')[0], done], 2));
  assert.throws(() => summarize([...rows, ...batch, ...snapshot(), ...snapshot(),
    ...snapshot(false), ...publish(2)], 2));
});

test('offline scanner parity and real stage contract', { skip: process.env.RUN_SCANNER_FIXTURE !== '1' }, () => {
  const run = spawnSync('go', ['test', '-count=1', '-v', '-run', '^TestSelectionDiagnosticParity$', './internal/scanner'], {
    encoding: 'utf8', timeout: 120000, maxBuffer: 1024 * 1024,
    env: { ...process.env, GOPROXY: 'off', GOTOOLCHAIN: 'local', GOFLAGS: '-mod=readonly' },
  });
  assert.equal(run.status, 0, run.error?.message || run.stderr || run.stdout);
  const records = run.stdout.split('\n').filter(line => line.startsWith('fixture-stage ')).map(line => JSON.parse(line.slice(14)));
  const a = summarize(records, 20);
  assert.deepEqual(a.counts, { discovered: 30, eligible: 30, shortlisted: 25, scored: 25, finalized: 20, published: 20 });
  assert.deepEqual(a.excluded, { eligibility: 0, shortlist: 5, publishLimit: 5 });
  assert(Object.values({ ...a.failed, ...a.degraded }).every(n => n === 0));
});
