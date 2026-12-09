import test from 'node:test';
import assert from 'node:assert/strict';
import db from '../../src/data/db.json' with { type: 'json' };
import { tablesFor } from '../../src/lib/erd.mjs';

test('tablesFor gives the sorted tables of a schema, the shared meta included', () => {
  assert.deepEqual(tablesFor(db, 'cve'), ['advisory', 'cpe_row', 'meta', 'record']);
  assert.deepEqual(tablesFor(db, 'meta'), ['meta']);
});

test('tablesFor throws on an unknown schema, so a typo fails the build', () => {
  assert.throws(() => tablesFor(db, 'cvee'), /unknown schema cvee/);
});

test('every Erd schema has a diagram that starts with erDiagram', () => {
  for (const schema of ['cve', 'cpe', 'oval', 'msrc', 'meta']) {
    assert.ok(db.schemas[schema].mermaid.startsWith('erDiagram\n'), schema);
  }
});
