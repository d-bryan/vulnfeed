import test from 'node:test';
import assert from 'node:assert/strict';
import { parseSchemaManifest } from '../lib/schemas.mjs';

const A = 'a'.repeat(64);
const B = 'b'.repeat(64);

test('skips the header row wherever it is', () => {
  const last = `cve/nvd\t${A}\tt_aaaaaaaa\nsource\tsha256\ttemplate\n`;
  assert.deepEqual(parseSchemaManifest(last), [{ item: 'cve/nvd', sha256: A, template: 't_aaaaaaaa' }]);
  const first = `source\tsha256\ttemplate\ncve/nvd\t${A}\tt_aaaaaaaa\n`;
  assert.deepEqual(parseSchemaManifest(first).map((r) => r.item), ['cve/nvd']);
});

test('sorts by item', () => {
  const tsv = `cve/b\t${B}\tt_b\ncpe/a\t${A}\tt_a\ncve/a\t${A}\tt_a\n`;
  assert.deepEqual(parseSchemaManifest(tsv).map((r) => r.item), ['cpe/a', 'cve/a', 'cve/b']);
});

test('rejects a row without three tab-separated fields', () => {
  assert.throws(() => parseSchemaManifest(`cve/a\t${A}\tt_a\ncve/b ${B} t_b\n`), /line 2/);
  assert.throws(() => parseSchemaManifest(`cve/a\t${A}\tt_a\textra\n`), /line 1/);
  assert.throws(() => parseSchemaManifest(`cve/a\t${A}\t\n`), /line 1/);
});

test('rejects a sha256 that is not 64 lowercase hex', () => {
  for (const bad of ['abc', 'A'.repeat(64), 'g'.repeat(64), 'a'.repeat(65)]) {
    assert.throws(() => parseSchemaManifest(`cve/a\t${bad}\tt_a\n`), /cve\/a.*sha256/);
  }
});

test('rejects an item listed twice', () => {
  assert.throws(() => parseSchemaManifest(`cve/a\t${A}\tt_a\ncve/a\t${B}\tt_b\n`), /cve\/a.*twice/);
});

test('ignores blank lines and a missing final newline', () => {
  const tsv = `\ncve/b\t${B}\tt_b\n\n\ncve/a\t${A}\tt_a`;
  assert.deepEqual(parseSchemaManifest(tsv).map((r) => r.item), ['cve/a', 'cve/b']);
});
