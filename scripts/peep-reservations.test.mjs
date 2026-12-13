// Process-restart exercise only. No reusable destination, payload or live counter.
import test from 'node:test';
import assert from 'node:assert/strict';
import { execFile } from 'node:child_process';
import { promisify } from 'node:util';
import { mkdtemp, readdir, rm } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';

const exec = promisify(execFile);
const worker = `
  const { mkdirSync } = require('node:fs');
  function reserve() {
    for (let i = 0; i < 10; i++) {
      try {
        mkdirSync('slot-' + i, { mode: 0o700 });
        return i;
      } catch (err) {
        if (err.code !== 'EEXIST') throw err;
      }
    }
    return null;
  }
  const slot = reserve();
  if (process.argv[1] === 'interrupt') process.exit(17);
  console.log(JSON.stringify(slot));
`;

test('temporary local reservations survive concurrent workers, failed consumer and restart', async t => {
  const dir = await mkdtemp(join(tmpdir(), 'fictional-peep-'));
  t.after(() => rm(dir, { recursive: true, force: true }));
  async function claim(mode = 'normal') {
    const { stdout } = await exec(process.execPath, ['-e', worker, mode], { cwd: dir, timeout: 10000 });
    return JSON.parse(stdout);
  }
  await assert.rejects(claim('interrupt'), { code: 17 });
  const attempts = await Promise.all(Array.from({ length: 14 }, () => claim()));
  const won = attempts.filter(i => i !== null);
  assert.equal(won.length, 9);
  assert.equal(new Set(won).size, 9);
  assert(!won.includes(0));
  assert.equal(await claim(), null);
  assert.equal((await readdir(dir)).length, 10);
});

test('unexpected reservation error stops before a later slot can be used', async () => {
  const dir = await mkdtemp(join(tmpdir(), 'fictional-peep-'));
  try {
    const failing = worker.replace("mkdirSync('slot-'", "mkdirSync('missing/slot-'");
    await assert.rejects(exec(process.execPath, ['-e', failing], { cwd: dir, timeout: 10000 }), /ENOENT/);
    assert.deepEqual(await readdir(dir), []);
  } finally {
    await rm(dir, { recursive: true, force: true });
  }
});
