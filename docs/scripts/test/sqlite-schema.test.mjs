import test from 'node:test';
import assert from 'node:assert/strict';
import { readdirSync, readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { parseSchemaSql } from '../lib/sqlite-schema.mjs';

const fixtures = fileURLToPath(new URL('./fixtures/schemas/', import.meta.url));
const SHA = 'a'.repeat(32) + '0123456789abcdef'.repeat(2);

test('parses the header', () => {
  const sql = `-- Schema SHA256: ${SHA}
-- Matching sources (2):
--   oval/debian-12
--   oval/alpine-3.24

CREATE TABLE t(a TEXT NOT NULL) STRICT;
`;
  const parsed = parseSchemaSql(sql);
  assert.equal(parsed.sha256, SHA);
  assert.deepEqual(parsed.items, ['oval/debian-12', 'oval/alpine-3.24']);
});

test('a file without the header has no sha256 and no items', () => {
  const parsed = parseSchemaSql('CREATE TABLE t(a TEXT) STRICT;');
  assert.equal(parsed.sha256, null);
  assert.deepEqual(parsed.items, []);
});

test('column with CHECK containing commas and parentheses stays one column', () => {
  const { tables } = parseSchemaSql(`CREATE TABLE record(
  cve_id TEXT PRIMARY KEY CHECK(cve_id GLOB 'CVE-[0-9][0-9][0-9][0-9]-*' AND substr(cve_id, 10) NOT GLOB '*[^0-9]*')
) STRICT, WITHOUT ROWID;`);
  assert.deepEqual(tables.record.columns, [{ name: 'cve_id', type: 'TEXT', nullable: false, default: null }]);
  assert.deepEqual(tables.record.primaryKey, ['cve_id']);
});

test('a dash pair inside a string is not a comment', () => {
  const { tables } = parseSchemaSql(`CREATE TABLE t(
  x TEXT CHECK(x != '--'),
  y TEXT NOT NULL
) STRICT;`);
  assert.deepEqual(tables.t.columns.map((c) => c.name), ['x', 'y']);
  assert.equal(tables.t.columns[1].nullable, false);
});

test('a semicolon inside a string does not end the statement', () => {
  const { tables } = parseSchemaSql(`CREATE TABLE t(x TEXT CHECK(x != ';'), y TEXT) STRICT;`);
  assert.deepEqual(tables.t.columns.map((c) => c.name), ['x', 'y']);
});

test('trailing line comment after a column is ignored', () => {
  const { tables } = parseSchemaSql(`CREATE TABLE meta(
  loaded_at TEXT NOT NULL, -- RFC 3339, UTC
  records INTEGER NOT NULL
) STRICT;`);
  assert.deepEqual(tables.meta.columns.map((c) => c.name), ['loaded_at', 'records']);
  assert.equal(tables.meta.columns[0].nullable, false);
});

test('table options', () => {
  const both = parseSchemaSql('CREATE TABLE a(x TEXT PRIMARY KEY) STRICT, WITHOUT ROWID;').tables.a;
  assert.equal(both.strict, true);
  assert.equal(both.withoutRowid, true);
  const strictOnly = parseSchemaSql('CREATE TABLE a(x TEXT) STRICT;').tables.a;
  assert.equal(strictOnly.strict, true);
  assert.equal(strictOnly.withoutRowid, false);
});

test('composite primary key', () => {
  const { tables } = parseSchemaSql(`CREATE TABLE cpe_row(
  part TEXT NOT NULL,
  vendor TEXT,
  product TEXT,
  cve_id TEXT,
  seq INTEGER,
  env BLOB,
  PRIMARY KEY(part, vendor, product, cve_id, seq)
) STRICT, WITHOUT ROWID;`);
  const key = ['part', 'vendor', 'product', 'cve_id', 'seq'];
  assert.deepEqual(tables.cpe_row.primaryKey, key);
  for (const c of tables.cpe_row.columns) assert.equal(c.nullable, !key.includes(c.name), c.name);
});

test('inline REFERENCES', () => {
  const { foreignKeys } = parseSchemaSql(`CREATE TABLE cpe_row(
  cve_id TEXT NOT NULL REFERENCES record(cve_id),
  seq INTEGER NOT NULL
) STRICT;`);
  assert.deepEqual(foreignKeys, [{ from: 'cpe_row', columns: ['cve_id'], to: 'record', toColumns: ['cve_id'] }]);
});

test('composite FOREIGN KEY', () => {
  const { foreignKeys } = parseSchemaSql(`CREATE TABLE package(
  os_version TEXT NOT NULL,
  def_id TEXT NOT NULL,
  FOREIGN KEY(os_version, def_id) REFERENCES definition(os_version, def_id)
) STRICT;`);
  assert.deepEqual(foreignKeys, [
    {
      from: 'package',
      columns: ['os_version', 'def_id'],
      to: 'definition',
      toColumns: ['os_version', 'def_id'],
    },
  ]);
});

test('DEFAULT', () => {
  const { tables } = parseSchemaSql('CREATE TABLE t(n INTEGER NOT NULL DEFAULT 0, m INTEGER) STRICT;');
  assert.equal(tables.t.columns[0].default, '0');
  assert.equal(tables.t.columns[1].default, null);
});

test('a keyword inside a string is not read as a constraint', () => {
  const { tables, foreignKeys } = parseSchemaSql(
    `CREATE TABLE t(x TEXT CHECK(x != 'NOT NULL DEFAULT 5 REFERENCES a(b)')) STRICT;`,
  );
  assert.deepEqual(tables.t.columns[0], { name: 'x', type: 'TEXT', nullable: true, default: null });
  assert.deepEqual(foreignKeys, []);
});

test('nullable', () => {
  const { tables } = parseSchemaSql(`CREATE TABLE t(
  a TEXT,
  b TEXT NOT NULL,
  c TEXT,
  PRIMARY KEY(c)
) STRICT;`);
  assert.deepEqual(
    tables.t.columns.map((c) => c.nullable),
    [true, false, false],
  );
});

test('CREATE INDEX and CREATE UNIQUE INDEX', () => {
  const { indexes } = parseSchemaSql(`CREATE TABLE cpe(id TEXT, title TEXT) STRICT;
CREATE INDEX cpe_title ON cpe(title);
CREATE UNIQUE INDEX cpe_pair ON cpe(id, title);`);
  assert.deepEqual(indexes, [
    { name: 'cpe_title', table: 'cpe', columns: ['title'] },
    { name: 'cpe_pair', table: 'cpe', columns: ['id', 'title'] },
  ]);
});

test('unknown statement throws', () => {
  assert.throws(() => parseSchemaSql('CREATE VIEW v AS SELECT 1;'), /CREATE VIEW/);
});

test('a table-level CHECK or UNIQUE is accepted and ignored', () => {
  const { tables, foreignKeys } = parseSchemaSql(`CREATE TABLE t(
  a TEXT NOT NULL,
  b TEXT,
  CHECK(a != b),
  UNIQUE(a, b)
) STRICT;`);
  assert.deepEqual(tables.t.columns.map((c) => c.name), ['a', 'b']);
  assert.deepEqual(tables.t.primaryKey, []);
  assert.deepEqual(foreignKeys, []);
});

test('a named table constraint throws instead of being dropped', () => {
  assert.throws(
    () => parseSchemaSql('CREATE TABLE t(a TEXT, CONSTRAINT pk PRIMARY KEY(a)) STRICT;'),
    /CONSTRAINT/,
  );
});

test('a PRIMARY KEY or FOREIGN KEY constraint the parser cannot read throws', () => {
  assert.throws(() => parseSchemaSql('CREATE TABLE t(a TEXT, PRIMARY KEY a) STRICT;'), /PRIMARY KEY/);
  assert.throws(() => parseSchemaSql('CREATE TABLE t(a TEXT, FOREIGN KEY(a) REFERENCES r) STRICT;'), /FOREIGN KEY/);
});

test('a column keyword inside a CHECK body does not change the column', () => {
  const { tables, foreignKeys } = parseSchemaSql(`CREATE TABLE t(
  a TEXT CHECK(a IS NOT NULL),
  b TEXT CHECK(b != 'x' AND length(b) > 0 AND b NOT IN (SELECT 1 DEFAULT 2)),
  c TEXT CHECK(c IS NOT NULL AND c != 'PRIMARY KEY' AND c NOT LIKE 'REFERENCES z(y)') NOT NULL,
  d TEXT CHECK(d = 'PRIMARY KEY')
) STRICT;`);
  assert.deepEqual(tables.t.columns.map((c) => c.nullable), [true, true, false, true]);
  assert.deepEqual(tables.t.columns.map((c) => c.default), [null, null, null, null]);
  assert.deepEqual(tables.t.primaryKey, []);
  assert.deepEqual(foreignKeys, []);
});

test('a CHECK body with nested parentheses is blanked whole', () => {
  const { tables } = parseSchemaSql(
    'CREATE TABLE t(a TEXT CHECK((a IS NOT NULL) OR (length(a) > (1 + 1))), b TEXT) STRICT;',
  );
  assert.equal(tables.t.columns[0].nullable, true);
  assert.equal(tables.t.columns[0].type, 'TEXT');
});

test('unbalanced parentheses throw', () => {
  assert.throws(() => parseSchemaSql('CREATE TABLE t(a TEXT CHECK(a != 1) STRICT;'), /unbalanced/);
});

test('REFERENCES without a column list throws', () => {
  assert.throws(() => parseSchemaSql('CREATE TABLE t(a TEXT REFERENCES r) STRICT;'), /REFERENCES without a column list/);
});

test('real templates parse', () => {
  const counts = { cve: 4, cpe: 2, oval: 5, msrc: 3 };
  const files = readdirSync(fixtures).filter((f) => f.endsWith('.sql'));
  assert.equal(files.length, 4);
  for (const file of files) {
    const parsed = parseSchemaSql(readFileSync(`${fixtures}${file}`, 'utf8'));
    const module = file.split('_')[0];
    assert.equal(Object.keys(parsed.tables).length, counts[module], file);
    assert.match(parsed.sha256, /^[0-9a-f]{64}$/, file);
    assert.ok(parsed.items.length > 0, file);
  }
});
