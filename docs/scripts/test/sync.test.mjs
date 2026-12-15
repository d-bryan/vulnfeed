import test from 'node:test';
import assert from 'node:assert/strict';
import { execFile } from 'node:child_process';
import { promisify } from 'node:util';
import { mkdtemp, mkdir, readFile, readdir, rm, writeFile, access } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { sync } from '../sync-docs.mjs';
import { commitFiles, makeRepo, tagCommit } from './helpers.mjs';

const run = promisify(execFile);

// One fake monorepo with a directory per component, as the real repository has `server/`, `sdk/`, `web/` and `deploy/`.
const components = { alpha: 'alpha', beta: 'beta', gamma: 'gamma', delta: 'delta', epsilon: 'epsilon', zeta: 'zeta', charts: 'deploy' };

const manifest = {
  base: '/vulnfeed',
  prefix: 'reference',
  outDir: 'unused',
  components,
  sources: [
    { component: 'alpha', dir: 'docs/adr', match: '\\.md$', dest: 'alpha/adr' },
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
  const { files, head } = await sync({ repoRoot, manifest, outDir });

  assert.deepEqual(await listAll(outDir), [
    'alpha/adr/0001-first.md',
    'alpha/adr/index.md',
    'beta/2026-01-01-thing-design.md',
    'delta/adr/0001-d.md',
    'gamma/adr/0001-g.md',
  ]);
  assert.equal(files.length, 5);
  assert.equal(head, repo.sha);
  for (const f of files) {
    const text = await read(join(outDir, f.destPath));
    assert.match(text, new RegExp(`^slug: ${f.slug}$`, 'm'), f.destPath);
  }
  const adr1 = files.find((f) => f.destPath === 'alpha/adr/0001-first.md');
  assert.equal(adr1.repoPath, 'alpha/docs/adr/0001-first.md', 'the path is relative to the repository root');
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
  await assert.rejects(sync({ repoRoot, manifest, outDir }), /component directory gamma\/ not found in the checkout/);
  assert.equal(await read(join(outDir, 'keep.md')), 'keep');
});

test('sync rejects a component the manifest does not map', async (t) => {
  const { root, repoRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  const bad = { ...manifest, sources: [...manifest.sources, { component: 'nowhere', dir: 'docs', match: '.', dest: 'x' }] };
  await assert.rejects(sync({ repoRoot, manifest: bad, outDir }), /unknown component "nowhere"/);
});

test('sync refuses an outDir that is not the reference content directory', async (t) => {
  const { root, repoRoot } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  const bad = join(root, 'precious');
  await mkdir(bad, { recursive: true });
  await writeFile(join(bad, 'keep.md'), 'keep');
  await assert.rejects(sync({ repoRoot, manifest, outDir: bad }), /outDir/);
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

test('sync removes the page of a deleted source, adds a new one and regenerates a changed one', async (t) => {
  const { root, repoRoot, outDir, repo } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await sync({ repoRoot, manifest, outDir });
  assert.ok(await exists(join(outDir, 'gamma/adr/0001-g.md')));

  await commitFiles(repo, { 'gamma/docs/adr/0001-g.md': null });
  await commitFiles(repo, { 'gamma/docs/adr/0002-new.md': '# New\n' });
  await commitFiles(repo, { 'delta/docs/adr/0001-d.md': '# D\n\n- Status: Accepted\n\nEdited.\n' });
  await sync({ repoRoot, manifest, outDir });
  assert.equal(await exists(join(outDir, 'gamma/adr/0001-g.md')), false);
  assert.ok(await exists(join(outDir, 'gamma/adr/0002-new.md')));
  assert.match(await read(join(outDir, 'delta/adr/0001-d.md')), /Edited\./);
});

test('sync copies an uncommitted edit, an untracked file and the removal of a tracked one, and skips an ignored file', async (t) => {
  const { root, repoRoot, outDir, repo } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await commitFiles(repo, { '.gitignore': '*.ignored.md\n', 'alpha/docs/adr/0003-x.ignored.md': '# Ignored\n', 'delta/docs/adr/0002-d.md': '# D2\n' });
  await writeFile(join(repoRoot, 'alpha/docs/adr/0001-first.md'), '# Edited, not committed\n');
  await writeFile(join(repoRoot, 'alpha/docs/adr/0002-new.md'), '# New, not tracked\n');
  await rm(join(repoRoot, 'delta/docs/adr/0001-d.md'));
  await rm(join(repoRoot, 'gamma/docs/adr/0001-g.md'));
  const { head } = await sync({ repoRoot, manifest, outDir });
  assert.equal(head, repo.sha, 'provenance stays the SHA of HEAD');
  assert.match(await read(join(outDir, 'alpha/adr/0001-first.md')), /^title: "Edited, not committed"$/m);
  assert.match(await read(join(outDir, 'alpha/adr/0002-new.md')), /^title: "New, not tracked"$/m);
  assert.deepEqual(await listAll(outDir), ['alpha/adr/0001-first.md', 'alpha/adr/0002-new.md', 'alpha/adr/index.md', 'beta/2026-01-01-thing-design.md', 'delta/adr/0002-d.md']);
});

test('sync copies an uncommitted edit of server/deploy/config.yaml', async (t) => {
  const { root, repoRoot, outDir, repo } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await commitFiles(repo, { 'alpha/deploy/config.yaml': 'name: app\n' });
  const copy = { ...dataManifest, data: { ...dataManifest.data, copies: [{ component: 'alpha', path: 'deploy/config.yaml', out: 'src/data/config.yaml' }] } };
  await sync({ repoRoot, manifest: copy, outDir });
  assert.equal(await read(dataFile(root, 'config.yaml')), 'name: app\n');
  await writeFile(join(repoRoot, 'alpha/deploy/config.yaml'), 'name: app\n# an edit that is not committed\n');
  const { head } = await sync({ repoRoot, manifest: copy, outDir });
  assert.equal(await read(dataFile(root, 'config.yaml')), 'name: app\n# an edit that is not committed\n');
  assert.deepEqual(JSON.parse(await read(dataFile(root, 'provenance.json'))), { commit: head });
});

test('sync reads a path with spaces and non-ASCII characters', async (t) => {
  const { root, repoRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await writeFile(join(repoRoot, 'alpha/docs/adr/0009-caf\u00e9 au lait.md'), '# Caf\u00e9\n');
  await sync({ repoRoot, manifest, outDir });
  assert.match(await read(join(outDir, 'alpha/adr/0009-caf\u00e9 au lait.md')), /^title: "Caf\u00e9"$/m);
});

test('provenance names the commit the sync read, whatever changed since the last one', async (t) => {
  const { root, repoRoot, outDir, repo } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  const first = repo.sha;
  assert.equal((await sync({ repoRoot, manifest: dataManifest, outDir })).head, first);
  assert.deepEqual(JSON.parse(await read(dataFile(root, 'provenance.json'))), { commit: first });

  // A commit to a file the sync does not read still moves it: provenance is HEAD, not the last synced source change.
  await commitFiles(repo, { 'epsilon/README.md': '# Changed, but nothing reads it\n' });
  assert.equal((await sync({ repoRoot, manifest: dataManifest, outDir })).head, repo.sha);
  assert.deepEqual(JSON.parse(await read(dataFile(root, 'provenance.json'))), { commit: repo.sha });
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

test('sync overwrites an edited data file and recreates a missing one', async (t) => {
  const { root, repoRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await sync({ repoRoot, manifest: dataManifest, outDir });
  await writeFile(dataFile(root, 'app.yaml'), 'edited\n');
  await sync({ repoRoot, manifest: dataManifest, outDir });
  assert.equal(await read(dataFile(root, 'app.yaml')), APP_YAML);
  await rm(dataFile(root, 'app.yaml'));
  await sync({ repoRoot, manifest: dataManifest, outDir });
  assert.equal(await read(dataFile(root, 'app.yaml')), APP_YAML);
});

test('refuses a data output outside src/data or public/openapi', async (t) => {
  const { root, repoRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  for (const out of ['../escape.txt', 'src/content/x.md']) {
    const bad = { ...dataManifest, data: { ...dataManifest.data, copies: [{ component: 'alpha', path: 'conf/app.yaml', out }] } };
    await assert.rejects(sync({ repoRoot, manifest: bad, outDir }), /must start with src\/data\/ or public\/openapi\//);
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
});

test('sync stops before writing when operations differ', async (t) => {
  const { root, repoRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await mkdir(outDir, { recursive: true });
  await writeFile(join(outDir, 'keep.md'), 'keep');
  const bad = { ...manifest, data: { api: apiConfig('beta') } };
  const message = /operations differ between alpha and beta: server only: listThings; sdk only: \(none\)\. Release the SDK, then re-sync\./;
  await assert.rejects(sync({ repoRoot, manifest: bad, outDir }), message);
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
});

test('sync rejects a schema row whose template is missing and writes nothing', async (t) => {
  const { root, repoRoot, outDir, repo } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await commitFiles(repo, { 'zeta/schemas/manifest.tsv': schemaTsv(...SCHEMA_ROWS, `cve/z\t${sha('c')}\tt_missing`), ...TEMPLATE_FILES });
  const message = /schemas: cve\/z names template t_missing, but zeta\/schemas\/templates\/t_missing\.sql is missing from the checkout/;
  await assert.rejects(sync({ repoRoot, manifest: schemasManifest, outDir }), message);
  assert.equal(await exists(dataFile(root, 'schemas.json')), false);
  assert.equal(await exists(outDir), false);
});

test('sync follows a template that the manifest renamed', async (t) => {
  const { root, repoRoot, outDir, repo } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await commitFiles(repo, { 'zeta/schemas/manifest.tsv': schemaTsv(...SCHEMA_ROWS), ...TEMPLATE_FILES });
  await sync({ repoRoot, manifest: schemasManifest, outDir });
  await run('git', ['-C', repoRoot, 'mv', 'zeta/schemas/templates/t_bbbbbbbb.sql', 'zeta/schemas/templates/t_cccccccc.sql']);
  await run('git', ['-C', repoRoot, 'mv', 'zeta/schemas/templates/t_bbbbbbbb.mmd', 'zeta/schemas/templates/t_cccccccc.mmd']);
  await commitFiles(repo, { 'zeta/schemas/manifest.tsv': schemaTsv(...SCHEMA_ROWS.slice(0, 2), `cpe/x\t${sha('b')}\tt_cccccccc`) }, 'rename template');
  await sync({ repoRoot, manifest: schemasManifest, outDir });
  assert.deepEqual(Object.keys(JSON.parse(await read(dataFile(root, 'schemas.json'))).templates), ['t_aaaaaaaa', 't_cccccccc']);
});

// Tags of the imported history: the server's are unprefixed, the others carry their component name.
const releasesManifest = (extra = {}) => ({
  ...manifest,
  data: { releases: { out: 'src/data/releases.json', components: ['alpha', 'beta', 'charts'], legacyUnprefixed: ['alpha'], ...extra } },
});

test("sync writes each component's latest release tag merged into HEAD", async (t) => {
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

test('a release tag made after a sync shows up in the next one', async (t) => {
  const { root, repoRoot, outDir, repo } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  const releases = releasesManifest();
  await sync({ repoRoot, manifest: releases, outDir });
  assert.deepEqual(JSON.parse(await read(dataFile(root, 'releases.json'))).beta, null);
  await tagCommit(repo, 'beta/v0.2.0');
  await sync({ repoRoot, manifest: releases, outDir });
  assert.deepEqual(JSON.parse(await read(dataFile(root, 'releases.json'))).beta, 'v0.2.0');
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

  // A re-pin that moves the SDK's spec shows in the next sync.
  await commitFiles(repo, { 'zeta/spec/derived/openapi-3.0.yaml': SDK_FILES['zeta/spec/derived/openapi-3.0.yaml'].replace('0.4.0', '0.5.0') });
  await sync({ repoRoot, manifest: sdkManifest, outDir });
  assert.equal(JSON.parse(await read(dataFile(root, 'sdk.json'))).apiVersion, '0.5.0');
});

// GitHub links in the authored pages (DEV-56): they name master, and the paths they name must exist in the checkout.
const GH = 'https://github.com/d-bryan';
const OLD = '1111111111111111111111111111111111111111';
const linksManifest = { ...dataManifest, linkCheck: { content: 'src/content/docs' } };

async function writePages(root, pages) {
  const docs = join(root, 'site', 'src', 'content', 'docs');
  for (const [rel, text] of Object.entries(pages)) {
    await mkdir(join(docs, rel, '..'), { recursive: true });
    await writeFile(join(docs, rel), text);
  }
  return docs;
}

test('sync leaves the authored pages alone and accepts master links to files and directories that exist', async (t) => {
  const { root, repoRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  const pages = {
    'index.mdx': `[readme](${GH}/vulnfeed/blob/master/epsilon/README.md#top)\n`,
    'system/a.md': `A [dir](${GH}/vulnfeed/tree/master/alpha/docs/adr/) and [root](${GH}/vulnfeed) and [other](https://example.com/x).\n`,
  };
  const docs = await writePages(root, pages);
  await sync({ repoRoot, manifest: linksManifest, outDir });
  for (const [rel, text] of Object.entries(pages)) assert.equal(await read(join(docs, rel)), text, rel);
});

test('sync stops, writing nothing, when a master link names a path that does not exist', async (t) => {
  const { root, repoRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await writePages(root, { 'system/a.md': `ok\n[x](${GH}/vulnfeed/blob/master/epsilon/gone.md)\n` });
  const message = /GitHub links in the authored pages do not resolve in the checkout:\n {2}src\/content\/docs\/system\/a\.md:2 links epsilon\/gone\.md, which does not exist in the checkout/;
  await assert.rejects(sync({ repoRoot, manifest: linksManifest, outDir }), message);
  assert.equal(await exists(outDir), false);
  assert.equal(await exists(dataFile(root, 'provenance.json')), false);
});

test('sync reports a link pinned to a commit and a link to another branch', async (t) => {
  const { root, repoRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await writePages(root, {
    'a.md': `[pinned](${GH}/vulnfeed/blob/${OLD}/epsilon/README.md)\n[short](${GH}/vulnfeed/tree/${OLD.slice(0, 9)}/alpha/)\n[main](${GH}/vulnfeed/blob/main/epsilon/README.md)\n`,
  });
  const err = await sync({ repoRoot, manifest: linksManifest, outDir }).then(() => null, (e) => e);
  assert.ok(err, 'sync must fail');
  assert.match(err.message, /a\.md:1 pins commit 1111111; link blob\/master\/epsilon\/README\.md instead/);
  assert.match(err.message, /a\.md:2 pins commit 1111111; link tree\/master\/alpha instead/);
  assert.match(err.message, /a\.md:3 links ref main; link blob\/master\/epsilon\/README\.md instead/);
});

test('the link check skips the generated reference pages', async (t) => {
  const { root, repoRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  // A reference page of the previous sync still links its source at a commit; the sync replaces it, so it is not checked.
  await writePages(root, { 'reference/old.md': `[x](${GH}/vulnfeed/blob/${OLD}/gone.md)\n`, 'ok.md': 'no links\n' });
  await sync({ repoRoot, manifest: linksManifest, outDir });
  assert.equal(await exists(join(outDir, 'old.md')), false);
});

test('a manifest with a link check and no pages is refused', async (t) => {
  const { root, repoRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await assert.rejects(sync({ repoRoot, manifest: linksManifest, outDir }), /no pages found under src\/content\/docs/);
});
