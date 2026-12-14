// Every monorepo ADR in docs/decisions/ is a built page (MR-DOC-040), and the Monorepo sidebar group
// lists them. `make build` first.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readdir, readFile } from 'node:fs/promises';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { plainTitle, slugForDecision } from '../../src/lib/decisions.mjs';

const ROOT = join(dirname(fileURLToPath(import.meta.url)), '..', '..');
const BASE = JSON.parse(await readFile(join(ROOT, 'scripts', 'sync-manifest.json'), 'utf8')).base;
const sources = (await readdir(join(ROOT, 'decisions'))).filter((n) => n.endsWith('.md'));

test('each source file is a built page with one h1, its title from the file', async () => {
  assert.ok(sources.length >= 6, `only ${sources.length} files in decisions/`);
  for (const name of sources) {
    const slug = slugForDecision(name);
    const html = await readFile(join(ROOT, 'dist', 'decisions', slug === 'index' ? '' : slug, 'index.html'), 'utf8');
    assert.equal(html.match(/<h1[\s>]/g)?.length, 1, `${name}: one h1`);
    const heading = plainTitle((await readFile(join(ROOT, 'decisions', name), 'utf8')).match(/^#\s+(.+?)\s*$/m)[1]);
    assert.ok(html.includes(heading.replace(/&/g, '&amp;')), `${name}: title ${heading} on the page`);
    assert.ok(!html.match(/<title>[^<]*`/), `${name}: no backtick in the page title`);
  }
});

test('the sidebar has a Monorepo group with the layout page and every decision page', async () => {
  const html = await readFile(join(ROOT, 'dist', 'monorepo', 'layout', 'index.html'), 'utf8');
  assert.ok(html.includes('>Monorepo<'), 'Monorepo group label');
  for (const href of [
    `${BASE}/monorepo/layout/`,
    ...sources.map((n) => `${BASE}/decisions/${slugForDecision(n) === 'index' ? '' : `${slugForDecision(n)}/`}`),
  ]) {
    assert.ok(html.includes(`href="${href}"`), `sidebar link ${href}`);
  }
});

test('the propagation page keeps its dependency graph as a diagram', async () => {
  const html = await readFile(join(ROOT, 'dist', 'decisions', 'adr-m005-propagation-matrix', 'index.html'), 'utf8');
  assert.match(html, /<pre class="mermaid"/);
});
