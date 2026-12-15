import test from 'node:test';
import assert from 'node:assert/strict';
import { execFile } from 'node:child_process';
import { promisify } from 'node:util';
import { copyFile, mkdir, mkdtemp, rm } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';

const run = promisify(execFile);
const MAKEFILE = fileURLToPath(new URL('../../Makefile', import.meta.url));
const INSTALL = 'pnpm install --frozen-lockfile --filter vulnfeed-docs...';

/** An empty directory holding only a copy of the Makefile, so no node_modules and no scripts exist in it. */
async function emptySite(t) {
  const dir = await mkdtemp(join(tmpdir(), 'vfdocs-make-'));
  t.after(() => rm(dir, { recursive: true, force: true }));
  await copyFile(MAKEFILE, join(dir, 'Makefile'));
  return dir;
}

/** `make <target>` in `dir`: the exit code, stdout and stderr, never a rejection. */
const make = (dir, target) =>
  run('make', ['-C', dir, target], { encoding: 'utf8' }).then(
    ({ stdout, stderr }) => ({ code: 0, stdout, stderr }),
    (err) => ({ code: err.code, stdout: err.stdout, stderr: err.stderr }),
  );

test('make sync without node_modules/yaml exits non-zero and prints the pnpm install command', async (t) => {
  const dir = await emptySite(t);
  const { code, stderr } = await make(dir, 'sync');
  assert.notEqual(code, 0);
  assert.ok(stderr.includes(INSTALL), stderr);
  assert.doesNotMatch(stderr, /ERR_MODULE_NOT_FOUND/);
});

test('every target that reaches sync stops at the same dependency check', async (t) => {
  const dir = await emptySite(t);
  for (const target of ['erd', 'test', 'build', 'dev', 'test-site']) {
    const { code, stderr } = await make(dir, target);
    assert.notEqual(code, 0, target);
    assert.ok(stderr.includes(INSTALL), `${target}: ${stderr}`);
    assert.doesNotMatch(stderr, /ERR_MODULE_NOT_FOUND/, target);
  }
});

test('with node_modules/yaml in place the check passes and make goes on to run the sync script', async (t) => {
  const dir = await emptySite(t);
  await mkdir(join(dir, 'node_modules', 'yaml'), { recursive: true });
  const { code, stderr } = await make(dir, 'sync');
  assert.notEqual(code, 0, 'scripts/sync-docs.mjs does not exist in the empty directory');
  assert.ok(!stderr.includes(INSTALL), stderr);
  assert.match(stderr, /sync-docs\.mjs/);
});
