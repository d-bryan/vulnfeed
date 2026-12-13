import test from 'node:test';
import assert from 'node:assert/strict';
import { execFile } from 'node:child_process';
import { mkdir, mkdtemp, realpath, rm } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { promisify } from 'node:util';
import { findRepoRoot } from '../lib/repo-root.mjs';

const execFileP = promisify(execFile);

test('findRepoRoot prefers REPO_ROOT', async () => {
  assert.equal(await findRepoRoot({ env: { REPO_ROOT: '/x/mono' }, cwd: '/' }), '/x/mono');
});

test('findRepoRoot falls back to the top level of the working tree, from any directory in it', async (t) => {
  const T = await realpath(await mkdtemp(join(tmpdir(), 'repo-root-')));
  t.after(() => rm(T, { recursive: true, force: true }));
  await execFileP('git', ['init', '-q', join(T, 'mono')]);
  await mkdir(join(T, 'mono', 'docs', 'scripts'), { recursive: true });
  assert.equal(await findRepoRoot({ env: {}, cwd: join(T, 'mono', 'docs', 'scripts') }), join(T, 'mono'));
});

test('findRepoRoot says so when the directory is not in a repository', async (t) => {
  const T = await realpath(await mkdtemp(join(tmpdir(), 'repo-root-')));
  t.after(() => rm(T, { recursive: true, force: true }));
  await assert.rejects(findRepoRoot({ env: {}, cwd: T }), /not inside a git repository/);
});
