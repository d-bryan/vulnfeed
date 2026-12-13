import test from 'node:test';
import assert from 'node:assert/strict';
import { mkdtemp, mkdir, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { pinPaths, pinProblems, pinTargets, readAuthored, repinText } from '../lib/repin.mjs';
import { makeRepo } from './helpers.mjs';

const OLD = '1111111111111111111111111111111111111111';
const NEW = '2222222222222222222222222222222222222222';
const GH = 'https://github.com/d-bryan';

test('repinText moves a link to this repository to the new commit and keeps the path and anchor', () => {
  const text = `[a](${GH}/vulnfeed/blob/${OLD}/server/deploy/README.md#export) and [b](${GH}/vulnfeed/tree/${OLD}/sdk/sdks/go).`;
  assert.equal(
    repinText(text, NEW),
    `[a](${GH}/vulnfeed/blob/${NEW}/server/deploy/README.md#export) and [b](${GH}/vulnfeed/tree/${NEW}/sdk/sdks/go).`,
  );
});

test('repinText is idempotent and leaves everything that is not a pinned link alone', () => {
  const text = [
    `[a](${GH}/vulnfeed/blob/${OLD}/web/README.md)`,
    `[repo](${GH}/vulnfeed) and [releases](${GH}/vulnfeed/releases/tag/v0.1.3)`,
    `[branch](${GH}/vulnfeed/blob/master/README.md)`,
    `[other](https://github.com/someone/else/blob/${OLD}/a.md)`,
    `clone ${GH}/vulnfeed.git`,
  ].join('\n');
  const once = repinText(text, NEW);
  assert.equal(once.split('\n')[0], `[a](${GH}/vulnfeed/blob/${NEW}/web/README.md)`);
  assert.equal(once.split('\n').slice(1).join('\n'), text.split('\n').slice(1).join('\n'));
  assert.equal(repinText(once, NEW), once);
});

test('repinText leaves a link to an old repository alone unless it is asked to convert', () => {
  const text = `[a](${GH}/vulnfeed-sdk/blob/${OLD}/sdks/go/x.go)`;
  assert.equal(repinText(text, NEW), text);
});

test('repinText with legacy puts the component directory in front of the path of each old repository', () => {
  const links = {
    vulnfeed: ['deploy/README.md', 'server/deploy/README.md'],
    'vulnfeed-sdk': ['sdks/go/x.go', 'sdk/sdks/go/x.go'],
    'vulnfeed-client': ['README.md#quick-start', 'web/README.md#quick-start'],
    'vulnfeed-charts': ['charts/vulnfeed/values.yaml', 'deploy/charts/vulnfeed/values.yaml'],
  };
  for (const [repo, [from, to]] of Object.entries(links)) {
    assert.equal(
      repinText(`[x](${GH}/${repo}/blob/${OLD}/${from})`, NEW, { legacy: true }),
      `[x](${GH}/vulnfeed/blob/${NEW}/${to})`,
      repo,
    );
  }
  assert.equal(
    repinText(`[x](${GH}/vulnfeed-charts/tree/${OLD}/charts/vulnfeed/)`, NEW, { legacy: true }),
    `[x](${GH}/vulnfeed/tree/${NEW}/deploy/charts/vulnfeed/)`,
  );
  assert.equal(repinText(`[x](${GH}/vulnfeed-sdk/tree/${OLD})`, NEW, { legacy: true }), `[x](${GH}/vulnfeed/tree/${NEW}/sdk)`);
  const unrelated = `[x](${GH}/vulnfeed-docs/blob/${OLD}/a.md) [y](https://github.com/someone/vulnfeed-sdk/blob/${OLD}/a.md)`;
  assert.equal(repinText(unrelated, NEW, { legacy: true }), unrelated);
});

test('pinTargets lists the root-relative path of each link to this repository, with its line', () => {
  const text = [
    `[a](${GH}/vulnfeed/blob/${OLD}/server/README.md#top) [b](${GH}/vulnfeed/tree/${OLD}/deploy/charts/)`,
    'no link here',
    `[c](${GH}/vulnfeed/tree/${OLD}) [d](${GH}/vulnfeed-sdk/blob/${OLD}/sdks/go/x.go)`,
  ].join('\n');
  assert.deepEqual(pinTargets(text), [
    { line: 1, path: 'server/README.md' },
    { line: 1, path: 'deploy/charts' },
    { line: 3, path: '' },
  ]);
  assert.deepEqual(pinPaths([{ text }, { text: `[a](${GH}/vulnfeed/blob/${OLD}/server/README.md)` }]), ['deploy/charts', 'server/README.md']);
});

async function authoredFixture(t) {
  const site = await mkdtemp(join(tmpdir(), 'repin-'));
  t.after(() => rm(site, { recursive: true, force: true }));
  const docs = join(site, 'src', 'content', 'docs');
  await mkdir(join(docs, 'system'), { recursive: true });
  await mkdir(join(docs, 'reference'), { recursive: true });
  await writeFile(join(docs, 'index.mdx'), 'home\n');
  await writeFile(join(docs, 'system', 'a.md'), 'a\n');
  await writeFile(join(docs, 'system', 'notes.txt'), 'not a page\n');
  await writeFile(join(docs, 'reference', 'generated.md'), 'not authored\n');
  return site;
}

test('readAuthored reads the md and mdx pages under the listed entries, relative to the site root', async (t) => {
  const site = await authoredFixture(t);
  const pages = await readAuthored(site, { content: 'src/content/docs', authored: ['index.mdx', 'system', 'missing'] });
  assert.deepEqual(pages.map((p) => p.rel), ['src/content/docs/index.mdx', 'src/content/docs/system/a.md']);
  assert.deepEqual(pages.map((p) => p.text), ['home\n', 'a\n']);
  assert.deepEqual(await readAuthored(site, undefined), []);
});

test('pinProblems names a link whose path is missing at the commit and a link to an old repository', async (t) => {
  const root = await mkdtemp(join(tmpdir(), 'repin-git-'));
  t.after(() => rm(root, { recursive: true, force: true }));
  const mono = await makeRepo(root, 'mono', { 'server/README.md': 'x\n', 'sdk/sdks/go/x.go': 'package x\n' });
  const pages = [
    {
      rel: 'src/content/docs/a.md',
      text: [
        `[ok](${GH}/vulnfeed/blob/${mono.sha}/server/README.md#top)`,
        `[dir](${GH}/vulnfeed/tree/${mono.sha}/sdk/sdks/)`,
        `[gone](${GH}/vulnfeed/blob/${mono.sha}/sdk/flattened/go/x.go)`,
        `[old](${GH}/vulnfeed-sdk/blob/${OLD}/sdks/go/x.go)`,
      ].join('\n'),
    },
  ];
  assert.deepEqual(await pinProblems(mono.dir, mono.sha, pages), [
    'src/content/docs/a.md:4 still links vulnfeed-sdk; run node scripts/repin-links.mjs --legacy',
    `src/content/docs/a.md:3 links sdk/flattened/go/x.go, which does not exist at ${mono.sha.slice(0, 7)}`,
  ]);
  assert.deepEqual(await pinProblems(mono.dir, mono.sha, pages.slice(0, 0)), []);
});
