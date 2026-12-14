// Authored pages link GitHub sources pinned to the commit recorded in src/data/provenance.json.
// `make sync` moves every link to the new commit; this fails on a link that still pins another one,
// or points at a repository the sync does not read.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readdir, readFile, stat } from 'node:fs/promises';
import { dirname, join, relative, sep } from 'node:path';
import { fileURLToPath } from 'node:url';
import { pinMismatches } from '../lib/provenance-pins.mjs';

const ROOT = join(dirname(fileURLToPath(import.meta.url)), '..', '..');
const DOCS = join(ROOT, 'src', 'content', 'docs');
const AUTHORED = ['index.mdx', 'system', 'monorepo', 'getting-started', 'server', 'sdk'];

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

const COMMIT = '9a2f9e0f6f71325413ef6c9f9aaccf8d9ffa3993';
const OLD = '1111111111111111111111111111111111111111';

test('flags a pinned link whose SHA is not the synced one, and only that link', () => {
  const text = [
    'Current: [lock](https://github.com/d-bryan/vulnfeed/blob/' + COMMIT + '/sdk/spec/spec.lock).',
    'Stale: [readme](https://github.com/d-bryan/vulnfeed/tree/' + OLD + '/sdk/docs).',
    'Unpinned: [repo](https://github.com/d-bryan/vulnfeed) is not a pin.',
    'Other repository: [x](https://github.com/d-bryan/vulnfeed-sdk/blob/' + COMMIT + '/a.md).',
    'Short SHA: [x](https://github.com/d-bryan/vulnfeed/blob/' + COMMIT.slice(0, 12) + '/web/README.md).',
  ].join('\n');
  assert.deepEqual(pinMismatches(text, 'page.md', COMMIT), [
    { file: 'page.md', line: 2, repo: 'vulnfeed', expected: COMMIT, actual: OLD },
    { file: 'page.md', line: 4, repo: 'vulnfeed-sdk', expected: '(not synced)', actual: COMMIT },
  ]);
});

test('authored pages pin the commit recorded in provenance.json', async () => {
  const { commit } = JSON.parse(await readFile(join(ROOT, 'src', 'data', 'provenance.json'), 'utf8'));
  assert.match(commit, /^[0-9a-f]{40}$/, 'no commit in src/data/provenance.json');

  const problems = [];
  for (const path of await files(AUTHORED)) {
    problems.push(...pinMismatches(await readFile(path, 'utf8'), rel(path), commit));
  }
  assert.deepEqual(
    problems.map(({ file, line, repo, expected, actual }) => `${file}:${line} ${repo} expected ${expected} actual ${actual}`),
    [],
    'authored pages pin another commit; run make sync, then recheck the copy beside any link whose source changed',
  );
});
