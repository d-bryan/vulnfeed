import test from 'node:test';
import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const ROOT = join(dirname(fileURLToPath(import.meta.url)), '..', '..');

test('the sync manifest base matches the base in astro.config.mjs', async () => {
  const config = await readFile(join(ROOT, 'astro.config.mjs'), 'utf8');
  const manifest = JSON.parse(await readFile(join(ROOT, 'scripts', 'sync-manifest.json'), 'utf8'));
  const match = config.match(/^\s*base:\s*(['"])(.*?)\1/m);
  assert.ok(match, 'astro.config.mjs has no base');
  assert.equal(match[2], manifest.base);
});
