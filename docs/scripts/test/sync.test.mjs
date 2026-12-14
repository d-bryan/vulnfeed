import test from 'node:test';
import assert from 'node:assert/strict';
import { execFile } from 'node:child_process';
import { promisify } from 'node:util';
import { mkdtemp, mkdir, readFile, readdir, rm, writeFile, access } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { sync, checkSync } from '../sync-docs.mjs';
import { commitFiles, makeRepo, tagCommit } from './helpers.mjs';
import { parseSyncPaths } from '../lib/sync-paths.mjs';

const run = promisify(execFile);

// One fake monorepo with a directory per component, as the real repository has `server/`, `sdk/`, `web/` and `deploy/`.
const components = { alpha: 'alpha', beta: 'beta', gamma: 'gamma', delta: 'delta', epsilon: 'epsilon', zeta: 'zeta', charts: 'deploy' };

const manifest = {
  ref: 'HEAD',
  base: '/vulnfeed',
  prefix: 'reference',
  outDir: 'unused',
  components,
  sources: [
    { component: 'alpha', dir: 'docs/adr', match: '\\.md$', dest: 'alpha/adr' },
    { component: 'alpha', dir: 'docs/diagrams', match: '\\.mmd$', dest: 'alpha/diagrams' },
    { component: 'beta', dir: 'docs/specs', match: '-design\\.md$', dest: 'beta' },
    { component: 'gamma', dir: 'docs/adr', match: '\\.md$', dest: 'gamma/adr' },
    { component: 'delta', dir: 'docs/adr', match: '\\.md$', dest: 'delta/adr' },
  ],
};

const dataManifest = {
  ...manifest,
  data: {
    provenance: { out: 'src/data/provenance.json' },
    copies: [{ component: 'alpha', path: 'conf/app.yaml', out: 'src/data/app.yaml' }],
  },
};
const APP_YAML = 'name: app\nlevel: debug\n';

const MINI_SPEC = await readFile(fileURLToPath(new URL('./fixtures/openapi-mini.yaml', import.meta.url)), 'utf8');
const MINI_SPEC_NO_LIST = await readFile(fileURLToPath(new URL('./fixtures/openapi-mini-no-list.yaml', import.meta.url)), 'utf8');
const apiConfig = (sdkComponent) => ({ component: 'alpha', spec: 'api/openapi.yaml', sdkComponent, sdkSpec: 'spec/openapi-3.0.yaml', out: 'src/data/api.json' });

async function setup() {
  const root = await mkdtemp(join(tmpdir(), 'sync-test-'));
  const outDir = join(root, 'site', 'src', 'content', 'docs', 'reference');
  const adr = (n, status) => `# ADR ${n}\n\n- Status: ${status}\n\nBody ${n}.\n`;
  const repo = await makeRepo(root, 'mono', {
    'alpha/docs/adr/0001-first.md': adr(1, 'Accepted'),
    'alpha/docs/adr/README.md': '# Index\n\nSee [first](0001-first.md).\n',
    'alpha/docs/diagrams/flow.mmd': 'graph TD\n  A-->B\n',
    'alpha/docs/adr/notes.txt': 'ignored',
    'alpha/conf/app.yaml': APP_YAML,
    'alpha/api/openapi.yaml': MINI_SPEC,
    'beta/spec/openapi-3.0.yaml': MINI_SPEC_NO_LIST,
    'beta/docs/specs/2026-01-01-thing-design.md': '# Thing design\n\nText.\n',
    'beta/docs/specs/2026-01-01-thing-plan.md': '# Plan\n',
    'gamma/docs/adr/0001-g.md': adr(1, 'Accepted'),
    'gamma/spec/openapi-3.0.yaml': MINI_SPEC,
    'delta/docs/adr/0001-d.md': adr(1, 'Accepted'),
    'epsilon/README.md': '# No source reads this\n',
  });
  return { root, repoRoot: repo.dir, outDir, repo };
}

async function listAll(dir, base = dir) {
  const out = [];
  for (const e of await readdir(dir, { withFileTypes: true })) {
    const p = join(dir, e.name);
    if (e.isDirectory()) out.push(...(await listAll(p, base)));
    else out.push(p.slice(base.length + 1));
  }
  return out.sort();
}

const exists = (p) => access(p).then(() => true, () => false);
const dataFile = (root, name) => join(root, 'site', 'src', 'data', name);
const read = (path) => readFile(path, 'utf8');

test('sync writes the expected pages with matching slugs', async (t) => {
  const { root, repoRoot, outDir, repo } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  const { files, head, commit } = await sync({ repoRoot, manifest, outDir });

  assert.deepEqual(await listAll(outDir), [
    'alpha/adr/0001-first.md',
    'alpha/adr/index.md',
    'alpha/diagrams/flow.md',
    'beta/2026-01-01-thing-design.md',
    'delta/adr/0001-d.md',
    'gamma/adr/0001-g.md',
  ]);
  assert.equal(files.length, 6);
  assert.equal(head, repo.sha);
  assert.equal(commit, repo.sha);
  for (const f of files) {
    const text = await read(join(outDir, f.destPath));
    assert.match(text, new RegExp(`^slug: ${f.slug}$`, 'm'), f.destPath);
  }
  const flow = files.find((f) => f.destPath === 'alpha/diagrams/flow.md');
  assert.equal(flow.kind, 'mmd');
  assert.equal(flow.repoPath, 'alpha/docs/diagrams/flow.mmd', 'the path is relative to the repository root');
  assert.match(await read(join(outDir, 'alpha/adr/index.md')), /\]\(\/vulnfeed\/reference\/alpha\/adr\/0001-first\/\)/);
  const first = await read(join(outDir, 'alpha/adr/0001-first.md'));
  assert.ok(first.includes(`from d-bryan/vulnfeed@${repo.sha}:alpha/docs/adr/0001-first.md.`), first);
  assert.ok(first.includes(`https://github.com/d-bryan/vulnfeed/blob/${repo.sha}/alpha/docs/adr/0001-first.md`), first);
});

test('sync reads each source from its own component directory, so the same name in two components stays apart', async (t) => {
  const { root, repoRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await commitFiles({ dir: repoRoot }, { 'gamma/docs/adr/0001-g.md': '# Gamma only\n', 'delta/docs/adr/0001-d.md': '# Delta only\n' });
  await sync({ repoRoot, manifest, outDir });
  assert.match(await read(join(outDir, 'gamma/adr/0001-g.md')), /^title: "Gamma only"$/m);
  assert.match(await read(join(outDir, 'delta/adr/0001-d.md')), /^title: "Delta only"$/m);
});

test('sync rejects a component whose directory is missing and leaves outDir untouched', async (t) => {
  const { root, repoRoot, outDir, repo } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await commitFiles(repo, { 'gamma/docs/adr/0001-g.md': null, 'gamma/spec/openapi-3.0.yaml': null });
  await mkdir(outDir, { recursive: true });
  await writeFile(join(outDir, 'keep.md'), 'keep');
  await assert.rejects(sync({ repoRoot, manifest, outDir }), /component directory gamma\/ not found at [0-9a-f]{40}/);
  assert.equal(await read(join(outDir, 'keep.md')), 'keep');
});

test('sync rejects a component the manifest does not map', async (t) => {
  const { root, repoRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  const bad = { ...manifest, sources: [...manifest.sources, { component: 'nowhere', dir: 'docs', match: '.', dest: 'x' }] };
  await assert.rejects(sync({ repoRoot, manifest: bad, outDir }), /unknown component "nowhere"/);
});

test('sync rejects a missing ref and leaves outDir untouched', async (t) => {
  const { root, repoRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await mkdir(outDir, { recursive: true });
  await writeFile(join(outDir, 'keep.md'), 'keep');
  await assert.rejects(sync({ repoRoot, manifest: { ...manifest, ref: 'no-such-ref' }, outDir }), /ref no-such-ref not found/);
  assert.equal(await read(join(outDir, 'keep.md')), 'keep');
});

test('sync reads the ref it is given, not the checked-out commit', async (t) => {
  const { root, repoRoot, outDir, repo } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  const first = repo.sha;
  await commitFiles(repo, { 'delta/docs/adr/0001-d.md': '# Delta, edited\n' });
  const { head, commit } = await sync({ repoRoot, manifest: { ...manifest, ref: first }, outDir });
  assert.equal(head, first);
  assert.equal(commit, first);
  assert.match(await read(join(outDir, 'delta/adr/0001-d.md')), /^title: "ADR 1"$/m);
});

test('sync refuses an outDir that is not the reference content directory', async (t) => {
  const { root, repoRoot } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  const bad = join(root, 'precious');
  await mkdir(bad, { recursive: true });
  await writeFile(join(bad, 'keep.md'), 'keep');
  await assert.rejects(sync({ repoRoot, manifest, outDir: bad }), /outDir/);
  await assert.rejects(checkSync({ repoRoot, manifest, outDir: bad }), /outDir/);
  assert.equal(await read(join(bad, 'keep.md')), 'keep');
});

test('a failure while building leaves outDir untouched', async (t) => {
  const { root, repoRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await mkdir(outDir, { recursive: true });
  await writeFile(join(outDir, 'keep.md'), 'keep');
  const broken = { ...manifest, sources: [...manifest.sources, { component: 'alpha', dir: 'docs/adr', match: '(', dest: 'x' }] };
  await assert.rejects(sync({ repoRoot, manifest: broken, outDir }));
  assert.equal(await read(join(outDir, 'keep.md')), 'keep');
});

test('checkSync detects an upstream deletion and sync removes the page', async (t) => {
  const { root, repoRoot, outDir, repo } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await sync({ repoRoot, manifest, outDir });
  assert.deepEqual(await checkSync({ repoRoot, manifest, outDir }), { ok: true, diff: [] });

  await commitFiles(repo, { 'gamma/docs/adr/0001-g.md': null });
  await commitFiles(repo, { 'gamma/docs/adr/0002-new.md': '# New\n' });
  const res = await checkSync({ repoRoot, manifest, outDir });
  assert.equal(res.ok, false);
  assert.ok(res.diff.some((d) => d.includes('gamma/adr/0001-g.md')));
  assert.ok(res.diff.some((d) => d.includes('gamma/adr/0002-new.md')));
  assert.ok(await exists(join(outDir, 'gamma/adr/0001-g.md')), 'checkSync must not write');

  await sync({ repoRoot, manifest, outDir });
  assert.equal(await exists(join(outDir, 'gamma/adr/0001-g.md')), false);
  assert.equal((await checkSync({ repoRoot, manifest, outDir })).ok, true);
});

test('checkSync reports changed content', async (t) => {
  const { root, repoRoot, outDir, repo } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await sync({ repoRoot, manifest, outDir });
  await commitFiles(repo, { 'delta/docs/adr/0001-d.md': '# D\n\n- Status: Accepted\n\nEdited.\n' });
  const res = await checkSync({ repoRoot, manifest, outDir });
  assert.equal(res.ok, false);
  assert.ok(res.diff.some((d) => d.includes('delta/adr/0001-d.md')));
});

test('checkSync ignores uncommitted working-tree edits', async (t) => {
  const { root, repoRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await sync({ repoRoot, manifest, outDir });
  await writeFile(join(repoRoot, 'alpha/docs/adr/0001-first.md'), '# Edited, not committed\n');
  assert.deepEqual(await checkSync({ repoRoot, manifest, outDir }), { ok: true, diff: [] });
});

test('sync records the commit that last changed what it reads, so an unrelated commit leaves the check green', async (t) => {
  const { root, repoRoot, outDir, repo } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  const first = repo.sha;
  const { commit } = await sync({ repoRoot, manifest: dataManifest, outDir });
  assert.equal(commit, first);
  assert.deepEqual(JSON.parse(await read(dataFile(root, 'provenance.json'))), { commit: first });

  // A commit in a component directory, to a file the sync does not read, and one outside every component.
  await commitFiles(repo, { 'epsilon/README.md': '# Changed, but nothing reads it\n' });
  await commitFiles(repo, { 'docs/notes.md': 'the docs directory itself\n' });
  assert.notEqual(repo.sha, first);
  assert.deepEqual(await checkSync({ repoRoot, manifest: dataManifest, outDir }), { ok: true, diff: [] });
  const again = await sync({ repoRoot, manifest: dataManifest, outDir });
  assert.equal(again.head, repo.sha);
  assert.equal(again.commit, first);

  // A change to a file it reads moves the recorded commit, and the check says so until the next sync.
  const edited = await commitFiles(repo, { 'alpha/conf/app.yaml': 'name: app\nlevel: info\n' });
  const stale = await checkSync({ repoRoot, manifest: dataManifest, outDir });
  assert.equal(stale.ok, false);
  assert.ok(stale.diff.includes('changed: src/data/provenance.json'), stale.diff.join('\n'));
  assert.ok(stale.diff.includes('changed: src/data/app.yaml'), stale.diff.join('\n'));
  await sync({ repoRoot, manifest: dataManifest, outDir });
  assert.deepEqual(JSON.parse(await read(dataFile(root, 'provenance.json'))), { commit: edited });
  assert.deepEqual(await checkSync({ repoRoot, manifest: dataManifest, outDir }), { ok: true, diff: [] });
});

test('a new file in a directory the sync lists moves the recorded commit', async (t) => {
  const { root, repoRoot, outDir, repo } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await sync({ repoRoot, manifest: dataManifest, outDir });
  const added = await commitFiles(repo, { 'alpha/docs/adr/0002-second.md': '# Second\n' });
  const { commit } = await sync({ repoRoot, manifest: dataManifest, outDir });
  assert.equal(commit, added);
});

test('sync writes provenance as the one commit it read', async (t) => {
  const { root, repoRoot, outDir, repo } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await sync({ repoRoot, manifest: dataManifest, outDir });
  const text = await read(dataFile(root, 'provenance.json'));
  assert.equal(text, JSON.stringify({ commit: repo.sha }, null, 2) + '\n');
});

test('sync copies data files verbatim under the site root', async (t) => {
  const { root, repoRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await sync({ repoRoot, manifest: dataManifest, outDir });
  assert.equal(await read(dataFile(root, 'app.yaml')), APP_YAML);
});

test('checkSync reports a stale data file', async (t) => {
  const { root, repoRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await sync({ repoRoot, manifest: dataManifest, outDir });
  assert.deepEqual(await checkSync({ repoRoot, manifest: dataManifest, outDir }), { ok: true, diff: [] });
  await writeFile(dataFile(root, 'app.yaml'), 'edited\n');
  const res = await checkSync({ repoRoot, manifest: dataManifest, outDir });
  assert.equal(res.ok, false);
  assert.ok(res.diff.includes('changed: src/data/app.yaml'), res.diff.join('\n'));
  await rm(dataFile(root, 'app.yaml'));
  const missing = await checkSync({ repoRoot, manifest: dataManifest, outDir });
  assert.ok(missing.diff.includes('added: src/data/app.yaml'), missing.diff.join('\n'));
});

test('refuses a data output outside src/data or public/openapi', async (t) => {
  const { root, repoRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  for (const out of ['../escape.txt', 'src/content/x.md']) {
    const bad = { ...dataManifest, data: { ...dataManifest.data, copies: [{ component: 'alpha', path: 'conf/app.yaml', out }] } };
    await assert.rejects(sync({ repoRoot, manifest: bad, outDir }), /must start with src\/data\/ or public\/openapi\//);
    await assert.rejects(checkSync({ repoRoot, manifest: bad, outDir }), /must start with src\/data\/ or public\/openapi\//);
  }
});

test('refuses two data outputs with the same path', async (t) => {
  const { root, repoRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  const copy = { component: 'alpha', path: 'conf/app.yaml', out: 'src/data/app.yaml' };
  const twoCopies = { ...dataManifest, data: { ...dataManifest.data, copies: [copy, { ...copy, path: 'api/openapi.yaml' }] } };
  const overProvenance = { ...dataManifest, data: { ...dataManifest.data, copies: [{ ...copy, out: 'src/data/provenance.json' }] } };
  const overApi = { ...dataManifest, data: { ...dataManifest.data, api: apiConfig('gamma'), copies: [{ ...copy, out: 'src/data/api.json' }] } };
  for (const [bad, out] of [[twoCopies, 'src/data/app.yaml'], [overProvenance, 'src/data/provenance.json'], [overApi, 'src/data/api.json']]) {
    const message = new RegExp(`duplicate data output ${out.replace(/\./g, '\\.')}`);
    await assert.rejects(sync({ repoRoot, manifest: bad, outDir }), message);
    await assert.rejects(checkSync({ repoRoot, manifest: bad, outDir }), message);
  }
});

test('sync writes api.json when the server and SDK operations agree', async (t) => {
  const { root, repoRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  const apiManifest = { ...manifest, data: { api: apiConfig('gamma') } };
  const { dataFiles } = await sync({ repoRoot, manifest: apiManifest, outDir });
  assert.deepEqual(dataFiles, ['src/data/api.json']);
  const text = await read(dataFile(root, 'api.json'));
  assert.ok(text.endsWith('}\n'));
  assert.deepEqual(Object.keys(JSON.parse(text).operations), ['getThing', 'listThings', 'makeThing']);
  assert.deepEqual(await checkSync({ repoRoot, manifest: apiManifest, outDir }), { ok: true, diff: [] });
});

test('sync stops before writing when operations differ', async (t) => {
  const { root, repoRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await mkdir(outDir, { recursive: true });
  await writeFile(join(outDir, 'keep.md'), 'keep');
  const bad = { ...manifest, data: { api: apiConfig('beta') } };
  const message = /operations differ between alpha and beta: server only: listThings; sdk only: \(none\)\. Release the SDK, then re-sync\./;
  await assert.rejects(sync({ repoRoot, manifest: bad, outDir }), message);
  await assert.rejects(checkSync({ repoRoot, manifest: bad, outDir }), message);
  assert.equal(await read(join(outDir, 'keep.md')), 'keep');
  assert.equal(await exists(dataFile(root, 'api.json')), false);
});

const sha = (c) => c.repeat(64);
const TEMPLATE_FILES = {
  'zeta/schemas/templates/t_aaaaaaaa.sql': 'CREATE TABLE a (id INTEGER);\n',
  'zeta/schemas/templates/t_aaaaaaaa.mmd': 'erDiagram\n  a { int id }\n',
  'zeta/schemas/templates/t_bbbbbbbb.sql': 'CREATE TABLE b (id INTEGER);\n',
  'zeta/schemas/templates/t_bbbbbbbb.mmd': 'erDiagram\n  b { int id }\n',
};
const schemasManifest = {
  ...manifest,
  data: { schemas: { component: 'zeta', manifest: 'schemas/manifest.tsv', templates: 'schemas/templates', out: 'src/data/schemas.json' } },
};
// The publisher sorts the header row last.
const schemaTsv = (...rows) => [...rows, 'source\tsha256\ttemplate'].join('\n') + '\n';
const SCHEMA_ROWS = [`cve/b\t${sha('a')}\tt_aaaaaaaa`, `cve/a\t${sha('a')}\tt_aaaaaaaa`, `cpe/x\t${sha('b')}\tt_bbbbbbbb`];

test('sync bundles the schema templates the manifest names', async (t) => {
  const { root, repoRoot, outDir, repo } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await commitFiles(repo, { 'zeta/schemas/manifest.tsv': schemaTsv(...SCHEMA_ROWS), ...TEMPLATE_FILES, 'zeta/schemas/templates/t_unused.sql': 'x' });
  const { dataFiles } = await sync({ repoRoot, manifest: schemasManifest, outDir });
  assert.deepEqual(dataFiles, ['src/data/schemas.json']);
  const bundle = JSON.parse(await read(dataFile(root, 'schemas.json')));
  assert.equal(bundle.repo, 'vulnfeed', 'the bundle names the GitHub repository, as it did before the monorepo');
  assert.equal(bundle.items.length, 3);
  assert.deepEqual(bundle.items.map((i) => i.item), ['cpe/x', 'cve/a', 'cve/b']);
  assert.deepEqual(Object.keys(bundle.templates), ['t_aaaaaaaa', 't_bbbbbbbb']);
  for (const name of ['t_aaaaaaaa', 't_bbbbbbbb']) {
    assert.deepEqual(bundle.templates[name], { sql: TEMPLATE_FILES[`zeta/schemas/templates/${name}.sql`], mmd: TEMPLATE_FILES[`zeta/schemas/templates/${name}.mmd`] });
  }
  assert.deepEqual(await checkSync({ repoRoot, manifest: schemasManifest, outDir }), { ok: true, diff: [] });
});

test('sync rejects a schema row whose template is missing and writes nothing', async (t) => {
  const { root, repoRoot, outDir, repo } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await commitFiles(repo, { 'zeta/schemas/manifest.tsv': schemaTsv(...SCHEMA_ROWS, `cve/z\t${sha('c')}\tt_missing`), ...TEMPLATE_FILES });
  const message = /schemas: cve\/z names template t_missing, but zeta\/schemas\/templates\/t_missing\.sql is missing at [0-9a-f]{40}/;
  await assert.rejects(sync({ repoRoot, manifest: schemasManifest, outDir }), message);
  assert.equal(await exists(dataFile(root, 'schemas.json')), false);
  assert.equal(await exists(outDir), false);
});

test('checkSync reports schemas.json changed when a row names a renamed template', async (t) => {
  const { root, repoRoot, outDir, repo } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await commitFiles(repo, { 'zeta/schemas/manifest.tsv': schemaTsv(...SCHEMA_ROWS), ...TEMPLATE_FILES });
  await sync({ repoRoot, manifest: schemasManifest, outDir });
  await run('git', ['-C', repoRoot, 'mv', 'zeta/schemas/templates/t_bbbbbbbb.sql', 'zeta/schemas/templates/t_cccccccc.sql']);
  await run('git', ['-C', repoRoot, 'mv', 'zeta/schemas/templates/t_bbbbbbbb.mmd', 'zeta/schemas/templates/t_cccccccc.mmd']);
  await commitFiles(repo, { 'zeta/schemas/manifest.tsv': schemaTsv(...SCHEMA_ROWS.slice(0, 2), `cpe/x\t${sha('b')}\tt_cccccccc`) }, 'rename template');
  const res = await checkSync({ repoRoot, manifest: schemasManifest, outDir });
  assert.equal(res.ok, false);
  assert.ok(res.diff.includes('changed: src/data/schemas.json'), res.diff.join('\n'));
});

// Tags of the imported history: the server's are unprefixed, the others carry their component name.
const releasesManifest = (extra = {}) => ({
  ...manifest,
  data: { releases: { out: 'src/data/releases.json', components: ['alpha', 'beta', 'charts'], legacyUnprefixed: ['alpha'], ...extra } },
});

test("sync writes each component's latest release tag merged into the synced ref", async (t) => {
  const { root, repoRoot, outDir, repo } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  for (const tag of ['v0.1.3', 'alpha/v0.9.0', 'alpha/v0.10.0', 'alpha/v1.0.0-rc.1', 'beta/v0.1.0', 'charts/v0.3.0', 'charts/v0.2.0']) await tagCommit(repo, tag);
  // A release tagged on a commit that HEAD does not contain is not listed.
  await run('git', ['-C', repoRoot, 'checkout', '--quiet', '-b', 'side']);
  await commitFiles(repo, { 'epsilon/side.txt': 'side\n' }, 'unmerged');
  await tagCommit(repo, 'beta/v2.0.0');
  await run('git', ['-C', repoRoot, 'checkout', '--quiet', '-']);
  const releases = releasesManifest();
  const { dataFiles } = await sync({ repoRoot, manifest: releases, outDir });
  assert.deepEqual(dataFiles, ['src/data/releases.json']);
  const text = await read(dataFile(root, 'releases.json'));
  assert.equal(text, JSON.stringify({ alpha: 'v0.10.0', beta: 'v0.1.0', charts: 'v0.3.0' }, null, 2) + '\n');
  assert.deepEqual(await checkSync({ repoRoot, manifest: releases, outDir }), { ok: true, diff: [] });
});

test('releases: a legacy tag is reported only for a component listed as legacy, never for another', async (t) => {
  const { root, repoRoot, outDir, repo } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  for (const tag of ['v0.1.3', 'beta/v0.1.0']) await tagCommit(repo, tag);
  await sync({ repoRoot, manifest: releasesManifest(), outDir });
  assert.deepEqual(JSON.parse(await read(dataFile(root, 'releases.json'))), { alpha: 'v0.1.3', beta: 'v0.1.0', charts: null });
  await sync({ repoRoot, manifest: releasesManifest({ legacyUnprefixed: [] }), outDir });
  assert.deepEqual(JSON.parse(await read(dataFile(root, 'releases.json'))), { alpha: null, beta: 'v0.1.0', charts: null });
});

test('a new release tag turns the check red until the next sync', async (t) => {
  const { root, repoRoot, outDir, repo } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  const releases = releasesManifest();
  await sync({ repoRoot, manifest: releases, outDir });
  await tagCommit(repo, 'beta/v0.2.0');
  const res = await checkSync({ repoRoot, manifest: releases, outDir });
  assert.deepEqual(res.diff, ['changed: src/data/releases.json']);
});

test('releases: a component the manifest does not map is refused', async (t) => {
  const { root, repoRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await assert.rejects(sync({ repoRoot, manifest: releasesManifest({ components: ['alpha', 'nowhere'] }), outDir }), /releases: unknown component nowhere/);
});

const SDK_FILES = {
  'zeta/typescript-fetch/package.json': JSON.stringify({ name: '@x/fetch', version: '1.0.0' }),
  'zeta/typescript-angular/package.json': JSON.stringify({ name: '@x/angular', version: '1.0.0' }),
  'zeta/go/go.mod': 'module example.com/x/go\n',
  'zeta/java/pom.xml': '<project><groupId>g</groupId><artifactId>a</artifactId><version>1.0.0</version></project>',
  'zeta/java/src/main/java/g/a/ApiClient.java': 'class ApiClient {}\n',
  'zeta/python/pyproject.toml': '[project]\nname = "x"\nversion = "1.0.0"\n',
  'zeta/codegen/config/sdk-common.yaml': 'excludeOperations: []\n',
  'zeta/spec/derived/openapi-3.0.yaml': 'openapi: 3.0.3\ninfo:\n  title: x\n  version: 0.4.0\npaths: {}\n',
};
const sdkManifest = { ...manifest, data: { sdk: { component: 'zeta', out: 'src/data/sdk.json' } } };

test('sync writes sdk.json with the API version of the spec the SDK pinned', async (t) => {
  const { root, repoRoot, outDir, repo } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await commitFiles(repo, SDK_FILES);
  const { dataFiles } = await sync({ repoRoot, manifest: sdkManifest, outDir });
  assert.deepEqual(dataFiles, ['src/data/sdk.json']);
  const data = JSON.parse(await read(dataFile(root, 'sdk.json')));
  assert.equal(data.apiVersion, '0.4.0');
  assert.deepEqual(data.sdks.map((s) => s.version), ['1.0.0', '1.0.0', null, '1.0.0', '1.0.0']);
  assert.deepEqual(await checkSync({ repoRoot, manifest: sdkManifest, outDir }), { ok: true, diff: [] });

  // A re-pin that moves the SDK's spec makes the committed sdk.json stale.
  await commitFiles(repo, { 'zeta/spec/derived/openapi-3.0.yaml': SDK_FILES['zeta/spec/derived/openapi-3.0.yaml'].replace('0.4.0', '0.5.0') });
  const res = await checkSync({ repoRoot, manifest: sdkManifest, outDir });
  assert.ok(res.diff.includes('changed: src/data/sdk.json'), res.diff.join('\n'));
});

// Pinned links in the authored pages: `make sync` moves them to the synced commit.
const GH = 'https://github.com/d-bryan';
const OLD = '1111111111111111111111111111111111111111';
const pinsManifest = {
  ...dataManifest,
  pins: { content: 'src/content/docs', authored: ['index.mdx', 'system'] },
};

async function writePages(root, pages) {
  const docs = join(root, 'site', 'src', 'content', 'docs');
  for (const [rel, text] of Object.entries(pages)) {
    await mkdir(join(docs, rel, '..'), { recursive: true });
    await writeFile(join(docs, rel), text);
  }
  return docs;
}

test('sync moves the pinned links in the authored pages to the synced commit and leaves other pages alone', async (t) => {
  const { root, repoRoot, outDir, repo } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  const docs = await writePages(root, {
    'index.mdx': `[readme](${GH}/vulnfeed/blob/${OLD}/epsilon/README.md#top)\n`,
    'system/a.md': `A [dir](${GH}/vulnfeed/tree/${OLD}/alpha/docs/adr/) and [none](${GH}/vulnfeed) and [other](https://example.com/x).\n`,
    'system/b.md': 'no links\n',
    'elsewhere/c.md': `[unlisted](${GH}/vulnfeed/blob/${OLD}/epsilon/README.md)\n`,
  });
  const { commit, pinned } = await sync({ repoRoot, manifest: pinsManifest, outDir });
  assert.equal(commit, repo.sha);
  assert.deepEqual(pinned, ['src/content/docs/index.mdx', 'src/content/docs/system/a.md']);
  assert.equal(await read(join(docs, 'index.mdx')), `[readme](${GH}/vulnfeed/blob/${repo.sha}/epsilon/README.md#top)\n`);
  assert.equal(
    await read(join(docs, 'system/a.md')),
    `A [dir](${GH}/vulnfeed/tree/${repo.sha}/alpha/docs/adr/) and [none](${GH}/vulnfeed) and [other](https://example.com/x).\n`,
  );
  assert.equal(await read(join(docs, 'elsewhere/c.md')), `[unlisted](${GH}/vulnfeed/blob/${OLD}/epsilon/README.md)\n`);
  assert.deepEqual(await checkSync({ repoRoot, manifest: pinsManifest, outDir }), { ok: true, diff: [] });
});

test('checkSync reports an authored page that pins another commit, and never writes it', async (t) => {
  const { root, repoRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  const docs = await writePages(root, { 'system/a.md': `[x](${GH}/vulnfeed/blob/${OLD}/epsilon/README.md)\n` });
  const res = await checkSync({ repoRoot, manifest: pinsManifest, outDir });
  assert.equal(res.ok, false);
  assert.ok(res.diff.includes('changed: src/content/docs/system/a.md'), res.diff.join('\n'));
  assert.equal(await read(join(docs, 'system/a.md')), `[x](${GH}/vulnfeed/blob/${OLD}/epsilon/README.md)\n`);
});

test('the recorded commit includes the files the pinned links point at', async (t) => {
  const { root, repoRoot, outDir, repo } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  const first = repo.sha;
  await writePages(root, { 'system/a.md': `[x](${GH}/vulnfeed/blob/${OLD}/epsilon/README.md)\n` });
  assert.equal((await sync({ repoRoot, manifest: pinsManifest, outDir })).commit, first);

  // `epsilon/README.md` is read by nothing but the link. Changing it moves the commit, so the link shows the new text.
  const edited = await commitFiles(repo, { 'epsilon/README.md': '# Edited\n' });
  assert.equal((await checkSync({ repoRoot, manifest: pinsManifest, outDir })).ok, false);
  assert.equal((await sync({ repoRoot, manifest: pinsManifest, outDir })).commit, edited);
  assert.deepEqual(await checkSync({ repoRoot, manifest: pinsManifest, outDir }), { ok: true, diff: [] });

  // A file nothing links stays out of it.
  await commitFiles(repo, { 'epsilon/other.txt': 'unlinked\n' });
  assert.deepEqual(await checkSync({ repoRoot, manifest: pinsManifest, outDir }), { ok: true, diff: [] });
});

test('sync stops, writing nothing, when a pinned link points at a path that does not exist', async (t) => {
  const { root, repoRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  const docs = await writePages(root, { 'system/a.md': `[x](${GH}/vulnfeed/blob/${OLD}/epsilon/gone.md)\n` });
  const message = /pinned links do not resolve at [0-9a-f]{40}:\n {2}src\/content\/docs\/system\/a\.md:1 links epsilon\/gone\.md, which does not exist at [0-9a-f]{7}/;
  await assert.rejects(sync({ repoRoot, manifest: pinsManifest, outDir }), message);
  await assert.rejects(checkSync({ repoRoot, manifest: pinsManifest, outDir }), message);
  assert.equal(await exists(outDir), false);
  assert.equal(await read(join(docs, 'system/a.md')), `[x](${GH}/vulnfeed/blob/${OLD}/epsilon/gone.md)\n`);
});

test('sync stops when an authored page still links an old repository', async (t) => {
  const { root, repoRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await writePages(root, { 'system/a.md': `[x](${GH}/vulnfeed-sdk/blob/${OLD}/sdks/go/x.go)\n` });
  await assert.rejects(sync({ repoRoot, manifest: pinsManifest, outDir }), /src\/content\/docs\/system\/a\.md:1 still links vulnfeed-sdk/);
});

// `sync-paths.txt` (DEV-45): what CI needs to know to run the docs job for a change outside docs/.
const pathsManifest = { ...pinsManifest, ...dataManifest, syncPaths: { out: 'sync-paths.txt', exclude: ['docs'] } };

test('sync writes sync-paths.txt: the files read, the listed directories and the pinned-link targets', async (t) => {
  const { root, repoRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await writePages(root, {
    'system/a.md': `[x](${GH}/vulnfeed/blob/${OLD}/epsilon/README.md) [d](${GH}/vulnfeed/tree/${OLD}/gamma/docs/)\n`,
  });
  await sync({ repoRoot, manifest: pathsManifest, outDir });
  const text = await read(join(root, 'site', 'sync-paths.txt'));
  assert.match(text, /^# Generated by `make sync`/);
  assert.deepEqual(parseSyncPaths(text), [
    'alpha/conf/app.yaml',
    'alpha/docs/adr/',
    'alpha/docs/diagrams/',
    'beta/docs/specs/',
    'delta/docs/adr/',
    'epsilon/README.md',
    'gamma/docs/',
  ]);
});

test('checkSync reports a stale sync-paths.txt, and a path no source reads is not in it', async (t) => {
  const { root, repoRoot, outDir, repo } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await sync({ repoRoot, manifest: pathsManifest, outDir });
  assert.deepEqual(await checkSync({ repoRoot, manifest: pathsManifest, outDir }), { ok: true, diff: [] });

  // A new source directory adds a line.
  const grown = { ...pathsManifest, sources: [...pathsManifest.sources, { component: 'epsilon', dir: 'notes', match: '\\.md$', dest: 'epsilon' }] };
  await commitFiles(repo, { 'epsilon/notes/n.md': '# Note\n' });
  const stale = await checkSync({ repoRoot, manifest: grown, outDir });
  assert.ok(stale.diff.includes('changed: sync-paths.txt'), stale.diff.join('\n'));
  await sync({ repoRoot, manifest: grown, outDir });
  assert.ok(parseSyncPaths(await read(join(root, 'site', 'sync-paths.txt'))).includes('epsilon/notes/'));
  assert.deepEqual(await checkSync({ repoRoot, manifest: grown, outDir }), { ok: true, diff: [] });

  // Hand-editing the file turns the check red too.
  await writeFile(join(root, 'site', 'sync-paths.txt'), '# edited\n');
  assert.ok((await checkSync({ repoRoot, manifest: grown, outDir })).diff.includes('changed: sync-paths.txt'));
});

test('a manifest without syncPaths writes no file', async (t) => {
  const { root, repoRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await sync({ repoRoot, manifest: pinsManifest, outDir });
  assert.equal(await exists(join(root, 'site', 'sync-paths.txt')), false);
});
