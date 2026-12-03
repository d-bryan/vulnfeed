import test, { before, after } from 'node:test';
import assert from 'node:assert/strict';
import { mkdtemp, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { hasCommit, resolveCommit, listFiles, listTree, readFile } from '../lib/git.mjs';
import { makeRepo } from './helpers.mjs';

let root;
let repo;

before(async () => {
  root = await mkdtemp(join(tmpdir(), 'vfdocs-git-'));
  repo = await makeRepo(root, 'fixture', {
    'docs/adr/b.md': 'bravo\n',
    'docs/adr/a.md': 'alpha\n',
    'docs/adr/nested/c.md': 'charlie\n',
    'docs/other.md': 'other\n',
  });
});

after(() => rm(root, { recursive: true, force: true }));

test('resolveCommit returns the full SHA of origin/master', async () => {
  const sha = await resolveCommit(repo.dir, 'origin/master');
  assert.match(sha, /^[0-9a-f]{40}$/);
  assert.equal(sha, repo.sha);
});

test('resolveCommit rejects a missing ref', async () => {
  await assert.rejects(resolveCommit(repo.dir, 'origin/nope'), /ref origin\/nope not found/);
});

test('hasCommit is true for a commit in the repo and false for one that is not', async () => {
  assert.equal(await hasCommit(repo.dir, repo.sha), true);
  assert.equal(await hasCommit(repo.dir, '0'.repeat(40)), false);
});

test('listFiles returns only direct child blobs, sorted', async () => {
  assert.deepEqual(await listFiles(repo.dir, repo.sha, 'docs/adr'), ['docs/adr/a.md', 'docs/adr/b.md']);
});

test('listTree lists nested blobs', async () => {
  assert.deepEqual(await listTree(repo.dir, repo.sha, 'docs/adr'), ['docs/adr/a.md', 'docs/adr/b.md', 'docs/adr/nested/c.md']);
});

test('readFile returns committed content, not the working tree', async () => {
  await writeFile(join(repo.dir, 'docs/adr/a.md'), 'overwritten in the working tree\n');
  assert.equal(await readFile(repo.dir, repo.sha, 'docs/adr/a.md'), 'alpha\n');
});
