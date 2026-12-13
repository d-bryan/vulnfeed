import test from 'node:test';
import assert from 'node:assert/strict';
import { execFile } from 'node:child_process';
import { mkdtemp, realpath, rm } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { promisify } from 'node:util';
import { findVfRoot } from '../lib/vf-root.mjs';

const execFileP = promisify(execFile);

test('findVfRoot prefers VF_ROOT', async () => {
  assert.equal(await findVfRoot({ env: { VF_ROOT: '/x/vf' }, cwd: '/' }), '/x/vf');
});

test('findVfRoot falls back to two levels above the git common dir', async (t) => {
  const T = await mkdtemp(join(tmpdir(), 'vfroot-'));
  t.after(() => rm(T, { recursive: true, force: true }));
  await execFileP('git', ['init', '-q', join(T, 'vf', 'vulnfeed-docs')]);
  assert.equal(await findVfRoot({ env: {}, cwd: join(T, 'vf', 'vulnfeed-docs') }), await realpath(join(T, 'vf')));
});
