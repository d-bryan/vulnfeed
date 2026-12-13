// Authored pages link GitHub sources pinned to the commit recorded in src/data/provenance.json.
// After `make sync` moves a repo to a new commit, this fails on every authored link that still
// pins the old one, so the authored copy gets rechecked against the new source.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readdir, readFile, stat } from 'node:fs/promises';
import { dirname, join, relative, sep } from 'node:path';
import { fileURLToPath } from 'node:url';
import { pinMismatches } from '../lib/provenance-pins.mjs';

const ROOT = join(dirname(fileURLToPath(import.meta.url)), '..', '..');
const DOCS = join(ROOT, 'src', 'content', 'docs');
const AUTHORED = ['index.mdx', 'system', 'getting-started', 'server', 'sdk'];

async function walk(dir) {
  const out = [];
  for (const entry of await readdir(dir, { withFileTypes: true })) {
    const path = join(dir, entry.name);
    if (entry.isDirectory()) out.push(...(await walk(path)));
    else if (/\.mdx?$/.test(entry.name)) out.push(path);
  }
  return out;
}

async function files(targets) {
  const out = [];
  for (const target of targets) {
    const path = join(DOCS, target);
    const info = await stat(path).catch(() => null);
    if (!info) continue;
    out.push(...(info.isDirectory() ? await walk(path) : [path]));
  }
  return out;
}

const rel = (path) => relative(ROOT, path).split(sep).join('/');

const SDK = '9a2f9e0f6f71325413ef6c9f9aaccf8d9ffa3993';
const OLD = '1111111111111111111111111111111111111111';

test('flags a pinned link whose SHA is not the synced one, and only that link', () => {
  const text = [
    'Current: [lock](https://github.com/d-bryan/vulnfeed-sdk/blob/' + SDK + '/spec/spec.lock).',
    'Stale: [readme](https://github.com/d-bryan/vulnfeed-sdk/tree/' + OLD + '/docs).',
    'Unpinned: [repo](https://github.com/d-bryan/vulnfeed-sdk) is not a pin.',
    'Unsynced: [x](https://github.com/d-bryan/vulnfeed-other/blob/' + OLD + '/a.md).',
  ].join('\n');
  assert.deepEqual(pinMismatches(text, 'page.md', { 'vulnfeed-sdk': SDK }), [
    { file: 'page.md', line: 2, repo: 'vulnfeed-sdk', expected: SDK, actual: OLD },
    { file: 'page.md', line: 4, repo: 'vulnfeed-other', expected: '(not synced)', actual: OLD },
  ]);
});

test('authored pages pin the SHAs recorded in provenance.json', async () => {
  const shas = JSON.parse(await readFile(join(ROOT, 'src', 'data', 'provenance.json'), 'utf8'));
  assert.ok(Object.keys(shas).length > 0, 'no SHAs in src/data/provenance.json');

  const problems = [];
  for (const path of await files(AUTHORED)) {
    problems.push(...pinMismatches(await readFile(path, 'utf8'), rel(path), shas));
  }
  assert.deepEqual(
    problems.map(({ file, line, repo, expected, actual }) => `${file}:${line} ${repo} expected ${expected} actual ${actual}`),
    [],
    'authored pages pin an old SHA; recheck their copy against the synced source and update the links',
  );
});
