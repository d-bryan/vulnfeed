import test from 'node:test';
import assert from 'node:assert/strict';
import { mkdir, mkdtemp, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { linkProblems, sourceLinks } from '../lib/master-links.mjs';
import { makeRepo } from './helpers.mjs';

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

  assert.deepEqual(await linkProblems(repo.dir, page(`[a](${GH}/vulnfeed/blob/master/server/README.md) [d](${GH}/vulnfeed/tree/master/sdk/docs/)`)), []);
  assert.deepEqual(await linkProblems(repo.dir, page(`[a](${GH}/vulnfeed/blob/master/server/GONE.md)`)), [
    'src/content/docs/p.md:1 links server/GONE.md, which does not exist in the checkout',
  ]);
  assert.deepEqual(await linkProblems(repo.dir, page(`x\n[a](${GH}/vulnfeed/blob/${SHA}/server/README.md)`)), [
    'src/content/docs/p.md:2 pins commit 9a2f9e0; link blob/master/server/README.md instead',
  ]);

  // The checkout is what counts, not the last commit: a file added on disk and not yet committed is there, and one
  // deleted on disk and not yet committed is gone.
  const link = page(`[n](${GH}/vulnfeed/blob/master/web/new.md) [r](${GH}/vulnfeed/blob/master/server/README.md)`);
  assert.deepEqual(await linkProblems(repo.dir, link), ['src/content/docs/p.md:1 links web/new.md, which does not exist in the checkout']);
  await mkdir(join(repo.dir, 'web'), { recursive: true });
  await writeFile(join(repo.dir, 'web/new.md'), 'z\n');
  await rm(join(repo.dir, 'server/README.md'));
  assert.deepEqual(await linkProblems(repo.dir, link), ['src/content/docs/p.md:1 links server/README.md, which does not exist in the checkout']);
});
