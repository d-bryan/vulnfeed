import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { buildDb } from '../lib/db.mjs';

const root = fileURLToPath(new URL('../..', import.meta.url));
const A = 'a'.repeat(64);
const B = 'b'.repeat(64);

const META_SQL = `CREATE TABLE meta(
  singleton INTEGER PRIMARY KEY CHECK(singleton = 1),
  item TEXT NOT NULL
) STRICT;`;
const META_MMD = `    meta {
        INTEGER singleton PK
        TEXT item "NOT NULL"
    }`;

function template(sha, items, body, mmdBody, meta = META_SQL) {
  const header = [`-- Schema SHA256: ${sha}`, `-- Matching sources (${items.length}):`, ...items.map((i) => `--   ${i}`)].join('\n');
  return { sql: `${header}\n\n${body}\n${meta}\n`, mmd: `erDiagram\n${mmdBody}\n${META_MMD}\n` };
}

function bundle() {
  return {
    repo: 'vulnfeed',
    items: [
      { item: 'cpe/nvd', sha256: A, template: 'cpe_shared_aaaaaaaa' },
      { item: 'cpe/vuls', sha256: A, template: 'cpe_shared_aaaaaaaa' },
      { item: 'msrc/msrc', sha256: B, template: 'msrc_msrc_bbbbbbbb' },
    ],
    templates: {
      cpe_shared_aaaaaaaa: template(A, ['cpe/nvd', 'cpe/vuls'], 'CREATE TABLE cpe(\n  vendor TEXT NOT NULL\n) STRICT;', '    cpe {\n        TEXT vendor "NOT NULL"\n    }'),
      msrc_msrc_bbbbbbbb: template(B, ['msrc/msrc'], 'CREATE TABLE vulnerability(\n  cve_id TEXT PRIMARY KEY\n) STRICT, WITHOUT ROWID;', '    vulnerability {\n        TEXT cve_id PK\n    }'),
    },
  };
}

test('builds one schema per source with its items', () => {
  const b = bundle();
  const db = buildDb(b);
  assert.equal(db.source, 'src/data/schemas.json');
  assert.deepEqual(Object.keys(db.schemas).sort(), ['cpe', 'meta', 'msrc']);
  assert.equal(db.schemas.cpe.template, 'cpe_shared_aaaaaaaa');
  assert.equal(db.schemas.cpe.sha256, A);
  assert.deepEqual(db.schemas.cpe.items, ['cpe/nvd', 'cpe/vuls']);
  assert.deepEqual(db.schemas.msrc.items, ['msrc/msrc']);
  assert.equal(db.schemas.cpe.mermaid, b.templates.cpe_shared_aaaaaaaa.mmd);
  assert.deepEqual(Object.keys(db.schemas.cpe.tables).sort(), ['cpe', 'meta']);
  assert.deepEqual(db.schemas.cpe.foreignKeys, []);
  assert.deepEqual(db.schemas.cpe.indexes, []);
  assert.deepEqual(Object.keys(db.schemas.meta.tables), ['meta']);
});

test('throws when a header hash disagrees with the manifest', () => {
  const b = bundle();
  b.templates.cpe_shared_aaaaaaaa.sql = b.templates.cpe_shared_aaaaaaaa.sql.replace(A, B);
  assert.throws(() => buildDb(b), /cpe_shared_aaaaaaaa.*SHA256/);
});

test("throws when a header's items disagree with the manifest", () => {
  const b = bundle();
  b.templates.cpe_shared_aaaaaaaa.sql = b.templates.cpe_shared_aaaaaaaa.sql.replace('--   cpe/vuls\n', '');
  assert.throws(() => buildDb(b), /cpe_shared_aaaaaaaa.*items/);
});

test('throws when a manifest row names a missing template', () => {
  const b = bundle();
  b.items.push({ item: 'cve/nvd', sha256: A, template: 'cve_shared_cccccccc' });
  assert.throws(() => buildDb(b), /cve\/nvd.*cve_shared_cccccccc/);
});

test('throws when two templates map to one source', () => {
  const b = bundle();
  b.templates.cpe_other_bbbbbbbb = template(B, ['cpe/other'], 'CREATE TABLE cpe(\n  vendor TEXT NOT NULL\n) STRICT;', '');
  b.items.push({ item: 'cpe/other', sha256: B, template: 'cpe_other_bbbbbbbb' });
  assert.throws(() => buildDb(b), /cpe_other_bbbbbbbb and cpe_shared_aaaaaaaa both map to source cpe/);
});

test('throws when meta differs between templates', () => {
  const b = bundle();
  const other = META_SQL.replace('item TEXT NOT NULL', 'item TEXT');
  b.templates.msrc_msrc_bbbbbbbb = template(B, ['msrc/msrc'], 'CREATE TABLE vulnerability(\n  cve_id TEXT PRIMARY KEY\n) STRICT;', '', other);
  assert.throws(() => buildDb(b), /msrc_msrc_bbbbbbbb.*meta/);
});

test('meta.mermaid holds only the meta entity', () => {
  const { mermaid } = buildDb(bundle()).schemas.meta;
  assert.ok(mermaid.startsWith('erDiagram\n'));
  assert.ok(mermaid.includes('meta {'));
  const entities = mermaid.match(/^\s*\w+ \{$/gm).map((l) => l.trim());
  assert.deepEqual(entities, ['meta {']);
  assert.ok(!mermaid.includes('cpe') && !mermaid.includes('vulnerability'));
});

test('the generated db.json matches a fresh build of schemas.json', () => {
  const bundled = JSON.parse(readFileSync(`${root}src/data/schemas.json`, 'utf8'));
  const generated = JSON.parse(readFileSync(`${root}src/data/db.json`, 'utf8'));
  assert.deepEqual(generated, buildDb(bundled));
});
