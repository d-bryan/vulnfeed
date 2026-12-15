import test from 'node:test';
import assert from 'node:assert/strict';
import { mkdtemp, rm } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { linkProblems, sourceLinks } from '../lib/master-links.mjs';
import { commitFiles, makeRepo } from './helpers.mjs';

const GH = 'https://github.com/d-bryan';
const SHA = '9a2f9e0f6f71325413ef6c9f9aaccf8d9ffa3993';

test('sourceLinks finds blob and tree links to this repository with their line, ref and path', () => {
  const text = [
    `[a](${GH}/vulnfeed/blob/master/server/README.md#top)`,
    `no link here`,
    `<Card href="${GH}/vulnfeed/tree/master/sdk/docs/" /> and [b](${GH}/vulnfeed/blob/${SHA}/web/package.json)`,
    `[root](${GH}/vulnfeed/tree/master) [issues](${GH}/vulnfeed/issues/3) [other](${GH}/vulnfeed-sdk/blob/master/x.md)`,
  ].join('\n');
  assert.deepEqual(sourceLinks(text), [
    { line: 1, kind: 'blob', ref: 'master', path: 'server/README.md' },
    { line: 3, kind: 'tree', ref: 'master', path: 'sdk/docs' },
    { line: 3, kind: 'blob', ref: SHA, path: 'web/package.json' },
    { line: 4, kind: 'tree', ref: 'master', path: '' },
  ]);
});

test('linkProblems passes an existing path, fails a missing one and reports a pinned link', async (t) => {
  const root = await mkdtemp(join(tmpdir(), 'vfdocs-links-'));
  t.after(() => rm(root, { recursive: true, force: true }));
  const repo = await makeRepo(root, 'mono', { 'server/README.md': 'x\n', 'sdk/docs/a.md': 'y\n' });
  const page = (text) => [{ rel: 'src/content/docs/p.md', text }];

  assert.deepEqual(await linkProblems(repo.dir, repo.sha, page(`[a](${GH}/vulnfeed/blob/master/server/README.md) [d](${GH}/vulnfeed/tree/master/sdk/docs/)`)), []);
  assert.deepEqual(await linkProblems(repo.dir, repo.sha, page(`[a](${GH}/vulnfeed/blob/master/server/GONE.md)`)), [
    `src/content/docs/p.md:1 links server/GONE.md, which does not exist at ${repo.sha.slice(0, 7)}`,
  ]);
  assert.deepEqual(await linkProblems(repo.dir, repo.sha, page(`x\n[a](${GH}/vulnfeed/blob/${SHA}/server/README.md)`)), [
    'src/content/docs/p.md:2 pins commit 9a2f9e0; link blob/master/server/README.md instead',
  ]);

  // A path that exists only after a later commit is checked at the commit it is given.
  const before = repo.sha;
  const later = await commitFiles(repo, { 'web/new.md': 'z\n' });
  const link = page(`[n](${GH}/vulnfeed/blob/master/web/new.md)`);
  assert.equal((await linkProblems(repo.dir, before, link)).length, 1);
  assert.deepEqual(await linkProblems(repo.dir, later, link), []);
});
