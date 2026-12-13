import test from 'node:test';
import assert from 'node:assert/strict';
import { execFile } from 'node:child_process';
import { promisify } from 'node:util';
import { mkdtemp, mkdir, readFile, readdir, rm, writeFile, access } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { sync, checkSync } from '../sync-docs.mjs';
import { makeRepo } from './helpers.mjs';

const run = promisify(execFile);
const IDENTITY = ['-c', 'user.name=vulnfeed-docs-test', '-c', 'user.email=test@example.invalid'];

const manifest = {
  ref: 'origin/master',
  base: '/vulnfeed-docs',
  prefix: 'reference',
  outDir: 'unused',
  sources: [
    { repo: 'alpha', dir: 'docs/adr', match: '\\.md$', dest: 'alpha/adr' },
    { repo: 'alpha', dir: 'docs/diagrams', match: '\\.mmd$', dest: 'alpha/diagrams' },
    { repo: 'beta', dir: 'docs/specs', match: '-design\\.md$', dest: 'beta' },
    { repo: 'gamma', dir: 'docs/adr', match: '\\.md$', dest: 'gamma/adr' },
    { repo: 'delta', dir: 'docs/adr', match: '\\.md$', dest: 'delta/adr' },
  ],
};

const dataManifest = {
  ...manifest,
  data: {
    provenance: { out: 'src/data/provenance.json', repos: ['epsilon'] },
    copies: [{ repo: 'alpha', path: 'conf/app.yaml', out: 'src/data/app.yaml' }],
  },
};
const APP_YAML = 'name: app\nlevel: debug\n';

const MINI_SPEC = await readFile(fileURLToPath(new URL('./fixtures/openapi-mini.yaml', import.meta.url)), 'utf8');
const MINI_SPEC_NO_LIST = await readFile(fileURLToPath(new URL('./fixtures/openapi-mini-no-list.yaml', import.meta.url)), 'utf8');
const apiConfig = (sdkRepo) => ({ repo: 'alpha', spec: 'api/openapi.yaml', sdkRepo, sdkSpec: 'spec/openapi-3.0.yaml', out: 'src/data/api.json' });

async function setup() {
  const root = await mkdtemp(join(tmpdir(), 'sync-test-'));
  const vfRoot = join(root, 'vf');
  const outDir = join(root, 'site', 'src', 'content', 'docs', 'reference');
  const adr = (n, status) => `# ADR ${n}\n\n- Status: ${status}\n\nBody ${n}.\n`;
  const repos = {
    alpha: await makeRepo(vfRoot, 'alpha', {
      'docs/adr/0001-first.md': adr(1, 'Accepted'),
      'docs/adr/README.md': '# Index\n\nSee [first](0001-first.md).\n',
      'docs/diagrams/flow.mmd': 'graph TD\n  A-->B\n',
      'docs/adr/notes.txt': 'ignored',
      'conf/app.yaml': APP_YAML,
      'api/openapi.yaml': MINI_SPEC,
    }),
    beta: await makeRepo(vfRoot, 'beta', {
      'spec/openapi-3.0.yaml': MINI_SPEC_NO_LIST,
      'docs/specs/2026-01-01-thing-design.md': '# Thing design\n\nText.\n',
      'docs/specs/2026-01-01-thing-plan.md': '# Plan\n',
    }),
    gamma: await makeRepo(vfRoot, 'gamma', { 'docs/adr/0001-g.md': adr(1, 'Accepted'), 'spec/openapi-3.0.yaml': MINI_SPEC }),
    delta: await makeRepo(vfRoot, 'delta', { 'docs/adr/0001-d.md': adr(1, 'Accepted') }),
    epsilon: await makeRepo(vfRoot, 'epsilon', { 'README.md': '# No source reads this\n' }),
  };
  return { root, vfRoot, outDir, repos };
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

/** Commit a change in a fixture repo and move its origin/master forward, as a fetch would. */
async function advance(repo, mutate) {
  const git = (...args) => run('git', ['-C', repo.dir, ...args]);
  await mutate();
  await git('add', '-A');
  await git(...IDENTITY, 'commit', '--quiet', '--no-gpg-sign', '-m', 'change');
  await git('update-ref', 'refs/remotes/origin/master', 'HEAD');
}

test('sync writes the expected pages with matching slugs', async (t) => {
  const { root, vfRoot, outDir, repos } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  const { files, shas } = await sync({ vfRoot, manifest, outDir, fetch: false });

  assert.deepEqual(await listAll(outDir), [
    'alpha/adr/0001-first.md',
    'alpha/adr/index.md',
    'alpha/diagrams/flow.md',
    'beta/2026-01-01-thing-design.md',
    'delta/adr/0001-d.md',
    'gamma/adr/0001-g.md',
  ]);
  assert.equal(files.length, 6);
  assert.deepEqual(shas, {
    alpha: repos.alpha.sha,
    beta: repos.beta.sha,
    gamma: repos.gamma.sha,
    delta: repos.delta.sha,
  });
  for (const f of files) {
    const text = await readFile(join(outDir, f.destPath), 'utf8');
    assert.match(text, new RegExp(`^slug: ${f.slug}$`, 'm'), f.destPath);
  }
  const flow = files.find((f) => f.destPath === 'alpha/diagrams/flow.md');
  assert.equal(flow.kind, 'mmd');
  assert.match(await readFile(join(outDir, 'alpha/adr/index.md'), 'utf8'), /\]\(\/vulnfeed-docs\/reference\/alpha\/adr\/0001-first\/\)/);
});

test('sync rejects a missing checkout and leaves outDir untouched', async (t) => {
  const { root, vfRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await rm(join(vfRoot, 'gamma'), { recursive: true });
  await mkdir(outDir, { recursive: true });
  await writeFile(join(outDir, 'keep.md'), 'keep');
  await assert.rejects(sync({ vfRoot, manifest, outDir, fetch: false }), /checkout not found/);
  assert.equal(await readFile(join(outDir, 'keep.md'), 'utf8'), 'keep');
});

test('sync rejects a missing ref and leaves outDir untouched', async (t) => {
  const { root, vfRoot, outDir, repos } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await run('git', ['-C', repos.beta.dir, 'update-ref', '-d', 'refs/remotes/origin/master']);
  await mkdir(outDir, { recursive: true });
  await writeFile(join(outDir, 'keep.md'), 'keep');
  await assert.rejects(sync({ vfRoot, manifest, outDir, fetch: false }), /ref origin\/master not found/);
  assert.equal(await readFile(join(outDir, 'keep.md'), 'utf8'), 'keep');
});

test('sync refuses an outDir that is not the reference content directory', async (t) => {
  const { root, vfRoot } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  const bad = join(root, 'precious');
  await mkdir(bad, { recursive: true });
  await writeFile(join(bad, 'keep.md'), 'keep');
  await assert.rejects(sync({ vfRoot, manifest, outDir: bad, fetch: false }), /outDir/);
  await assert.rejects(checkSync({ vfRoot, manifest, outDir: bad, fetch: false }), /outDir/);
  assert.equal(await readFile(join(bad, 'keep.md'), 'utf8'), 'keep');
});

test('a failure while building leaves outDir untouched', async (t) => {
  const { root, vfRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await mkdir(outDir, { recursive: true });
  await writeFile(join(outDir, 'keep.md'), 'keep');
  const broken = { ...manifest, sources: [...manifest.sources, { repo: 'alpha', dir: 'docs/adr', match: '(', dest: 'x' }] };
  await assert.rejects(sync({ vfRoot, manifest: broken, outDir, fetch: false }));
  assert.equal(await readFile(join(outDir, 'keep.md'), 'utf8'), 'keep');
});

test('checkSync detects an upstream deletion and sync removes the page', async (t) => {
  const { root, vfRoot, outDir, repos } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await sync({ vfRoot, manifest, outDir, fetch: false });
  assert.deepEqual(await checkSync({ vfRoot, manifest, outDir, fetch: false }), { ok: true, diff: [] });

  await advance(repos.gamma, () => rm(join(repos.gamma.dir, 'docs/adr/0001-g.md')));
  await advance(repos.gamma, () => writeFile(join(repos.gamma.dir, 'docs/adr/0002-new.md'), '# New\n'));
  const res = await checkSync({ vfRoot, manifest, outDir, fetch: false });
  assert.equal(res.ok, false);
  assert.ok(res.diff.some((d) => d.includes('gamma/adr/0001-g.md')));
  assert.ok(res.diff.some((d) => d.includes('gamma/adr/0002-new.md')));
  assert.ok(await exists(join(outDir, 'gamma/adr/0001-g.md')), 'checkSync must not write');

  await sync({ vfRoot, manifest, outDir, fetch: false });
  assert.equal(await exists(join(outDir, 'gamma/adr/0001-g.md')), false);
  assert.equal((await checkSync({ vfRoot, manifest, outDir, fetch: false })).ok, true);
});

test('checkSync reports changed content', async (t) => {
  const { root, vfRoot, outDir, repos } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await sync({ vfRoot, manifest, outDir, fetch: false });
  await advance(repos.delta, () => writeFile(join(repos.delta.dir, 'docs/adr/0001-d.md'), '# D\n\n- Status: Accepted\n\nEdited.\n'));
  const res = await checkSync({ vfRoot, manifest, outDir, fetch: false });
  assert.equal(res.ok, false);
  assert.ok(res.diff.some((d) => d.includes('delta/adr/0001-d.md')));
});

test('checkSync ignores uncommitted working-tree edits', async (t) => {
  const { root, vfRoot, outDir, repos } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await sync({ vfRoot, manifest, outDir, fetch: false });
  await writeFile(join(repos.alpha.dir, 'docs/adr/0001-first.md'), '# Edited, not committed\n');
  assert.deepEqual(await checkSync({ vfRoot, manifest, outDir, fetch: false }), { ok: true, diff: [] });
});

test('sync writes provenance for every repo it read or was told to pin', async (t) => {
  const { root, vfRoot, outDir, repos } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await sync({ vfRoot, manifest: dataManifest, outDir, fetch: false });
  const text = await readFile(join(root, 'site', 'src', 'data', 'provenance.json'), 'utf8');
  const expected = {
    alpha: repos.alpha.sha,
    beta: repos.beta.sha,
    delta: repos.delta.sha,
    epsilon: repos.epsilon.sha,
    gamma: repos.gamma.sha,
  };
  assert.deepEqual(JSON.parse(text), expected);
  assert.deepEqual(Object.keys(JSON.parse(text)), ['alpha', 'beta', 'delta', 'epsilon', 'gamma']);
  assert.equal(text, JSON.stringify(expected, null, 2) + '\n');
});

test('sync copies data files verbatim under the site root', async (t) => {
  const { root, vfRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await sync({ vfRoot, manifest: dataManifest, outDir, fetch: false });
  assert.equal(await readFile(join(root, 'site', 'src', 'data', 'app.yaml'), 'utf8'), APP_YAML);
});

test('checkSync reports a stale data file', async (t) => {
  const { root, vfRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await sync({ vfRoot, manifest: dataManifest, outDir, fetch: false });
  assert.deepEqual(await checkSync({ vfRoot, manifest: dataManifest, outDir, fetch: false }), { ok: true, diff: [] });
  await writeFile(join(root, 'site', 'src', 'data', 'app.yaml'), 'edited\n');
  const res = await checkSync({ vfRoot, manifest: dataManifest, outDir, fetch: false });
  assert.equal(res.ok, false);
  assert.ok(res.diff.includes('changed: src/data/app.yaml'), res.diff.join('\n'));
  await rm(join(root, 'site', 'src', 'data', 'app.yaml'));
  const missing = await checkSync({ vfRoot, manifest: dataManifest, outDir, fetch: false });
  assert.ok(missing.diff.includes('added: src/data/app.yaml'), missing.diff.join('\n'));
});

test('refuses a data output outside src/data or public/openapi', async (t) => {
  const { root, vfRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  for (const out of ['../escape.txt', 'src/content/x.md']) {
    const bad = { ...dataManifest, data: { ...dataManifest.data, copies: [{ repo: 'alpha', path: 'conf/app.yaml', out }] } };
    await assert.rejects(sync({ vfRoot, manifest: bad, outDir, fetch: false }), /must start with src\/data\/ or public\/openapi\//);
    await assert.rejects(checkSync({ vfRoot, manifest: bad, outDir, fetch: false }), /must start with src\/data\/ or public\/openapi\//);
  }
});

test('refuses two data outputs with the same path', async (t) => {
  const { root, vfRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  const copy = { repo: 'alpha', path: 'conf/app.yaml', out: 'src/data/app.yaml' };
  const twoCopies = { ...dataManifest, data: { ...dataManifest.data, copies: [copy, { ...copy, path: 'api/openapi.yaml' }] } };
  const overProvenance = { ...dataManifest, data: { ...dataManifest.data, copies: [{ ...copy, out: 'src/data/provenance.json' }] } };
  const overApi = { ...dataManifest, data: { ...dataManifest.data, api: apiConfig('gamma'), copies: [{ ...copy, out: 'src/data/api.json' }] } };
  for (const [bad, out] of [[twoCopies, 'src/data/app.yaml'], [overProvenance, 'src/data/provenance.json'], [overApi, 'src/data/api.json']]) {
    const message = new RegExp(`duplicate data output ${out.replace(/\./g, '\\.')}`);
    await assert.rejects(sync({ vfRoot, manifest: bad, outDir, fetch: false }), message);
    await assert.rejects(checkSync({ vfRoot, manifest: bad, outDir, fetch: false }), message);
  }
});

test('sync writes api.json when the server and SDK operations agree', async (t) => {
  const { root, vfRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  const apiManifest = { ...manifest, data: { api: apiConfig('gamma') } };
  const { dataFiles } = await sync({ vfRoot, manifest: apiManifest, outDir, fetch: false });
  assert.deepEqual(dataFiles, ['src/data/api.json']);
  const text = await readFile(join(root, 'site', 'src', 'data', 'api.json'), 'utf8');
  assert.ok(text.endsWith('}\n'));
  assert.deepEqual(Object.keys(JSON.parse(text).operations), ['getThing', 'listThings', 'makeThing']);
  assert.deepEqual(await checkSync({ vfRoot, manifest: apiManifest, outDir, fetch: false }), { ok: true, diff: [] });
});

test('sync stops before writing when operations differ', async (t) => {
  const { root, vfRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await mkdir(outDir, { recursive: true });
  await writeFile(join(outDir, 'keep.md'), 'keep');
  const bad = { ...manifest, data: { api: apiConfig('beta') } };
  const message = /operations differ between alpha and beta: server only: listThings; sdk only: \(none\)\. Release the SDK, then re-sync\./;
  await assert.rejects(sync({ vfRoot, manifest: bad, outDir, fetch: false }), message);
  await assert.rejects(checkSync({ vfRoot, manifest: bad, outDir, fetch: false }), message);
  assert.equal(await readFile(join(outDir, 'keep.md'), 'utf8'), 'keep');
  assert.equal(await exists(join(root, 'site', 'src', 'data', 'api.json')), false);
});

const sha = (c) => c.repeat(64);
const TEMPLATE_FILES = {
  'schemas/templates/t_aaaaaaaa.sql': 'CREATE TABLE a (id INTEGER);\n',
  'schemas/templates/t_aaaaaaaa.mmd': 'erDiagram\n  a { int id }\n',
  'schemas/templates/t_bbbbbbbb.sql': 'CREATE TABLE b (id INTEGER);\n',
  'schemas/templates/t_bbbbbbbb.mmd': 'erDiagram\n  b { int id }\n',
};
const schemasManifest = {
  ...manifest,
  data: { schemas: { repo: 'zeta', manifest: 'schemas/manifest.tsv', templates: 'schemas/templates', out: 'src/data/schemas.json' } },
};
// The publisher sorts the header row last.
const schemaTsv = (...rows) => [...rows, 'source\tsha256\ttemplate'].join('\n') + '\n';
const SCHEMA_ROWS = [`cve/b\t${sha('a')}\tt_aaaaaaaa`, `cve/a\t${sha('a')}\tt_aaaaaaaa`, `cpe/x\t${sha('b')}\tt_bbbbbbbb`];

test('sync bundles the schema templates the manifest names', async (t) => {
  const { root, vfRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await makeRepo(vfRoot, 'zeta', { 'schemas/manifest.tsv': schemaTsv(...SCHEMA_ROWS), ...TEMPLATE_FILES, 'schemas/templates/t_unused.sql': 'x' });
  const { dataFiles } = await sync({ vfRoot, manifest: schemasManifest, outDir, fetch: false });
  assert.deepEqual(dataFiles, ['src/data/schemas.json']);
  const bundle = JSON.parse(await readFile(join(root, 'site', 'src', 'data', 'schemas.json'), 'utf8'));
  assert.equal(bundle.repo, 'zeta');
  assert.equal(bundle.items.length, 3);
  assert.deepEqual(bundle.items.map((i) => i.item), ['cpe/x', 'cve/a', 'cve/b']);
  assert.deepEqual(Object.keys(bundle.templates), ['t_aaaaaaaa', 't_bbbbbbbb']);
  for (const name of ['t_aaaaaaaa', 't_bbbbbbbb']) {
    assert.deepEqual(bundle.templates[name], { sql: TEMPLATE_FILES[`schemas/templates/${name}.sql`], mmd: TEMPLATE_FILES[`schemas/templates/${name}.mmd`] });
  }
  assert.deepEqual(await checkSync({ vfRoot, manifest: schemasManifest, outDir, fetch: false }), { ok: true, diff: [] });
});

test('sync rejects a schema row whose template is missing and writes nothing', async (t) => {
  const { root, vfRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  await makeRepo(vfRoot, 'zeta', { 'schemas/manifest.tsv': schemaTsv(...SCHEMA_ROWS, `cve/z\t${sha('c')}\tt_missing`), ...TEMPLATE_FILES });
  const message = /schemas: cve\/z names template t_missing, but schemas\/templates\/t_missing\.sql is missing at [0-9a-f]{40}/;
  await assert.rejects(sync({ vfRoot, manifest: schemasManifest, outDir, fetch: false }), message);
  assert.equal(await exists(join(root, 'site', 'src', 'data', 'schemas.json')), false);
  assert.equal(await exists(outDir), false);
});

test('checkSync reports schemas.json changed when a row names a renamed template', async (t) => {
  const { root, vfRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  const { dir } = await makeRepo(vfRoot, 'zeta', { 'schemas/manifest.tsv': schemaTsv(...SCHEMA_ROWS), ...TEMPLATE_FILES });
  await sync({ vfRoot, manifest: schemasManifest, outDir, fetch: false });
  const git = (...args) => run('git', ['-C', dir, ...args]);
  for (const ext of ['sql', 'mmd']) await git('mv', `schemas/templates/t_bbbbbbbb.${ext}`, `schemas/templates/t_cccccccc.${ext}`);
  await writeFile(join(dir, 'schemas', 'manifest.tsv'), schemaTsv(...SCHEMA_ROWS.slice(0, 2), `cpe/x\t${sha('b')}\tt_cccccccc`));
  await git('add', '-A');
  await git(...IDENTITY, 'commit', '--quiet', '--no-gpg-sign', '-m', 'rename template');
  await git('update-ref', 'refs/remotes/origin/master', 'HEAD');
  const res = await checkSync({ vfRoot, manifest: schemasManifest, outDir, fetch: false });
  assert.equal(res.ok, false);
  assert.ok(res.diff.includes('changed: src/data/schemas.json'), res.diff.join('\n'));
});

test('sync writes each repo\'s latest release tag merged into the synced commit', async (t) => {
  const { root, vfRoot, outDir, repos } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  const g = (dir, ...args) => run('git', ['-C', dir, ...args]);
  await g(repos.alpha.dir, 'tag', 'v0.9.0');
  await g(repos.alpha.dir, 'tag', 'v0.10.0');
  await g(repos.alpha.dir, 'tag', 'v1.0.0-rc.1');
  // A release tagged on a commit that origin/master does not contain yet is not listed.
  await g(repos.beta.dir, ...IDENTITY, 'commit', '--quiet', '--no-gpg-sign', '--allow-empty', '-m', 'unmerged');
  await g(repos.beta.dir, 'tag', 'v2.0.0');
  const releases = { out: 'src/data/releases.json', repos: ['alpha', 'beta'] };
  const relManifest = { ...manifest, data: { releases } };
  const { dataFiles } = await sync({ vfRoot, manifest: relManifest, outDir, fetch: false });
  assert.deepEqual(dataFiles, ['src/data/releases.json']);
  const text = await readFile(join(root, 'site', 'src', 'data', 'releases.json'), 'utf8');
  assert.equal(text, JSON.stringify({ alpha: 'v0.10.0', beta: null }, null, 2) + '\n');
  assert.deepEqual(await checkSync({ vfRoot, manifest: relManifest, outDir, fetch: false }), { ok: true, diff: [] });
});

const SDK_REPO_FILES = {
  'sdks/typescript-fetch/package.json': JSON.stringify({ name: '@x/fetch', version: '1.0.0' }),
  'sdks/typescript-angular/package.json': JSON.stringify({ name: '@x/angular', version: '1.0.0' }),
  'sdks/go/go.mod': 'module example.com/x/go\n',
  'sdks/java/pom.xml': '<project><groupId>g</groupId><artifactId>a</artifactId><version>1.0.0</version></project>',
  'sdks/java/src/main/java/g/a/ApiClient.java': 'class ApiClient {}\n',
  'sdks/python/pyproject.toml': '[project]\nname = "x"\nversion = "1.0.0"\n',
  'config/sdk-common.yaml': 'excludeOperations: []\n',
  'spec/derived/openapi-3.0.yaml': 'openapi: 3.0.3\ninfo:\n  title: x\n  version: 0.4.0\npaths: {}\n',
};
const sdkManifest = { ...manifest, data: { sdk: { repo: 'zeta', out: 'src/data/sdk.json' } } };

test('sync writes sdk.json with the API version of the spec the SDK pinned', async (t) => {
  const { root, vfRoot, outDir } = await setup();
  t.after(() => rm(root, { recursive: true, force: true }));
  const zeta = await makeRepo(vfRoot, 'zeta', SDK_REPO_FILES);
  const { dataFiles } = await sync({ vfRoot, manifest: sdkManifest, outDir, fetch: false });
  assert.deepEqual(dataFiles, ['src/data/sdk.json']);
  const target = join(root, 'site', 'src', 'data', 'sdk.json');
  const data = JSON.parse(await readFile(target, 'utf8'));
  assert.equal(data.apiVersion, '0.4.0');
  assert.deepEqual(data.sdks.map((s) => s.version), ['1.0.0', '1.0.0', null, '1.0.0', '1.0.0']);
  assert.deepEqual(await checkSync({ vfRoot, manifest: sdkManifest, outDir, fetch: false }), { ok: true, diff: [] });

  // A re-pin that moves the SDK's spec makes the committed sdk.json stale.
  await advance(zeta, () =>
    writeFile(join(zeta.dir, 'spec/derived/openapi-3.0.yaml'), SDK_REPO_FILES['spec/derived/openapi-3.0.yaml'].replace('0.4.0', '0.5.0')),
  );
  const res = await checkSync({ vfRoot, manifest: sdkManifest, outDir, fetch: false });
  assert.ok(res.diff.includes('changed: src/data/sdk.json'), res.diff.join('\n'));
});
