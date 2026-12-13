import test from 'node:test';
import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { configKeys } from '../lib/config-keys.mjs';

const ROOT = join(dirname(fileURLToPath(import.meta.url)), '..', '..');

test('reads leaf keys from a commented-out file', () => {
  const yaml = [
    '#server:',
    '#  # a comment',
    '#  allowed_hosts: []',
    '#sources:',
    '#  oval:',
    '#    suse:',
    '#      opensuse-leap: ["16.0"]',
  ].join('\n');
  assert.deepEqual(configKeys(yaml), ['server.allowed_hosts', 'sources.oval.suse.opensuse-leap']);
});

test('skips prose comments and blank lines, ignores a note after a value, and pops nesting by indent', () => {
  const yaml = [
    '# a header comment',
    '#',
    '# - a list item in prose: not a key',
    '#a:',
    '#  b: 1    # note: with a colon',
    '',
    '#  c:',
    '#    d: 2',
    '#  e: 3',
    '#f: 4',
  ].join('\n');
  assert.deepEqual(configKeys(yaml), ['a.b', 'a.c.d', 'a.e', 'f']);
});

test('the real config has 28 leaf keys', async () => {
  const keys = configKeys(await readFile(join(ROOT, 'src', 'data', 'config.yaml'), 'utf8'));
  assert.equal(keys.length, 28);
  assert.ok(keys.includes('storage.dir'));
  assert.ok(keys.includes('sources.msrc.ref'));
  assert.ok(keys.includes('sources.oval.suse.suse-enterprise-server'));
});

test('every config key is explained', async () => {
  const keys = configKeys(await readFile(join(ROOT, 'src', 'data', 'config.yaml'), 'utf8'));
  const page = await readFile(join(ROOT, 'src', 'content', 'docs', 'server', 'config.mdx'), 'utf8');
  for (const key of keys) assert.ok(page.includes(`\`${key}\``), key);
});
