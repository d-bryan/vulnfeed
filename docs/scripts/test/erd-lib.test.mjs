import test from 'node:test';
import assert from 'node:assert/strict';
import db from '../../src/data/db.json' with { type: 'json' };
import { CVE_GROUPS, erDiagram, groupOf, shortType, tablesFor } from '../../src/lib/erd.mjs';

test('tablesFor splits the cve schema into the expected groups, covering all 94 tables', () => {
  const counts = Object.fromEntries(CVE_GROUPS.map((g) => [g, tablesFor(db, 'cve', g).length]));
  assert.deepEqual(counts, { mitre_metric: 9, mitre_product: 8, mitre_problem_type: 3, mitre: 23, paloalto: 12, nvd: 10, vulncheck: 9, jvn: 6, fortinet: 5, cisco: 5, euvd: 3, fetch_meta: 1 });
  assert.equal(Object.values(counts).reduce((a, b) => a + b, 0), 94);
});

test('tablesFor is sorted and returns every table when no group is given', () => {
  const all = tablesFor(db, 'cve');
  assert.equal(all.length, 94);
  assert.deepEqual(all, [...all].sort());
});

test('groupOf returns the first matching prefix', () => {
  assert.equal(groupOf('nvd_cve'), 'nvd');
  assert.equal(groupOf('mitre_cve'), 'mitre');
  assert.equal(groupOf('other'), undefined);
});

test('shortType maps Postgres types to single words', () => {
  assert.equal(shortType('character varying(255)'), 'varchar');
  assert.equal(shortType('timestamp with time zone'), 'timestamptz');
  assert.equal(shortType('timestamp without time zone'), 'timestamp');
  assert.equal(shortType('double precision'), 'double');
  assert.equal(shortType('text[]'), 'text');
  assert.equal(shortType('bigint'), 'bigint');
});

test('erDiagram for oval draws the dashed definition relation and has no parenthesis', () => {
  const src = erDiagram(db, 'oval');
  assert.ok(src.startsWith('erDiagram\n'));
  assert.ok(src.includes('definitions ||..o{ advisories : "definition_id"'));
  assert.ok(!src.includes('('));
});

test('every attribute line of every diagram is valid Mermaid', () => {
  const attr = /^    \w+ \w+( PK| FK)?$/;
  for (const schema of Object.keys(db.schemas)) {
    const groups = schema === 'cve' ? [undefined, ...CVE_GROUPS] : [undefined];
    for (const group of groups) {
      const lines = erDiagram(db, schema, group).split('\n');
      const attrs = lines.filter((l) => l.startsWith('    '));
      assert.ok(attrs.length > 0, `${schema} ${group}`);
      for (const line of attrs) assert.match(line, attr, `${schema} ${group}`);
    }
  }
});

test('every line of every diagram is one of the known Mermaid shapes', () => {
  const shapes = [
    /^erDiagram$/,
    /^  direction (TB|BT|RL|LR)$/,
    /^  \w+ \{$/,
    /^    \w+ \w+( PK| FK)?$/,
    /^  \}$/,
    /^  \w+ \|\|\.\.o\{ \w+ : "\w+"$/,
  ];
  for (const schema of Object.keys(db.schemas)) {
    const groups = schema === 'cve' ? [undefined, ...CVE_GROUPS] : [undefined];
    for (const group of groups) {
      const lines = erDiagram(db, schema, group).trimEnd().split('\n');
      for (const line of lines) assert.ok(shapes.some((re) => re.test(line)), `${schema} ${group}: ${JSON.stringify(line)}`);
    }
  }
});

test('erDiagram draws relations only when both ends are selected, and is deterministic', () => {
  const nvd = erDiagram(db, 'cve', 'nvd');
  const rels = nvd.split('\n').filter((l) => l.includes('||..o{'));
  const names = new Set(tablesFor(db, 'cve', 'nvd'));
  for (const r of rels) {
    const [to, , from] = r.trim().split(' ');
    assert.ok(names.has(to) && names.has(from), r);
  }
  assert.equal(erDiagram(db, 'cve', 'nvd'), nvd);
});

test('a group that is not a cve group throws, so a typo cannot render an empty diagram', () => {
  assert.throws(() => tablesFor(db, 'cve', 'nvdd'), /unknown group nvdd/);
  assert.throws(() => erDiagram(db, 'cve', 'nvdd'), /unknown group nvdd/);
});

test('any group on a schema other than cve throws', () => {
  assert.throws(() => tablesFor(db, 'oval', 'nvd'), /unknown group nvd/);
  assert.throws(() => erDiagram(db, 'meta', 'mitre'), /unknown group mitre/);
});

test('an empty selection throws', () => {
  const noMatch = { schemas: { cve: { tables: { zzz_other: { columns: [], primaryKey: [] } }, relations: [] } } };
  assert.throws(() => tablesFor(noMatch, 'cve', 'nvd'), /no tables/);
  assert.throws(() => erDiagram({ schemas: { cve: { tables: {}, relations: [] } } }, 'cve'), /no tables/);
});

test('a diagram sets its layout direction on the line after erDiagram', () => {
  const lines = erDiagram(db, 'oval').split('\n');
  assert.equal(lines[0], 'erDiagram');
  assert.match(lines[1], /^  direction (TB|BT|RL|LR)$/);
});

test('the cve schema lays out right to left and the others left to right', () => {
  assert.equal(erDiagram(db, 'cve', 'nvd').split('\n')[1], '  direction RL');
  assert.equal(erDiagram(db, 'oval').split('\n')[1], '  direction LR');
});

test('a composite primary key shows every key column', () => {
  const src = erDiagram(db, 'meta');
  assert.match(src, /\w+ source PK/);
  assert.match(src, /\w+ feed PK/);
  assert.match(src, /\w+ release PK/);
});
