import test from 'node:test';
import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { offlineSample } from './peep-capture.mjs';

test('synthetic Go publication projects to a separate blinded list', {
  skip: process.env.RUN_SCANNER_FIXTURE !== '1',
}, () => {
  const run = spawnSync('go', ['test', '-count=1', '-v', '-run', '^TestCaptureProbe', './internal/scanner'], {
    encoding: 'utf8', timeout: 120000, maxBuffer: 1024 * 1024,
    env: { ...process.env, GOPROXY: 'off', GOTOOLCHAIN: 'local', GOFLAGS: '-mod=readonly' },
  });
  assert.equal(run.status, 0, run.error?.message || run.stderr || 'Go fixture failed');
  const prefix = 'synthetic-capture ';
  const lines = run.stdout.split('\n').filter(line => line.startsWith(prefix));
  assert.equal(lines.length, 1);
  const batch = JSON.parse(lines[0].slice(prefix.length));
  const roster = Array.from({ length: 25 }, (_, i) => 'tr_' + (i + 1).toString(16).padStart(16, '0'));
  assert.deepEqual(batch.rows.map(row => row.id).sort(), roster);
  // Fixture roster membership is independent. The Go test checks scanner ordering.
  const cutoff = Date.UTC(2026, 8, 12, 20, 1) / 1000;
  const pin = { generation: 'fiction-01', cutoff, asOf: cutoff, roster: batch.rows.map(r => r.id) };
  const { privatePacket, blind } = offlineSample(Buffer.alloc(32, 4))(batch, pin);
  assert.equal(privatePacket.entries.filter(r => r.outcome === 'reserve').length, 5);
  assert.equal(blind.length, 25);
  for (const item of blind) {
    assert.match(item.id, /^[0-9a-f]{32}$/);
    assert.deepEqual(item, { id: item.id, topic: 'A paper craft challenge',
      evidence: 'Public activity across platforms' });
  }
});
