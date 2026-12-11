// Checks the built site (`make build` first) against the Obsidian design system rules.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readdir, readFile } from 'node:fs/promises';
import { dirname, join, relative, sep } from 'node:path';
import { fileURLToPath } from 'node:url';

const ROOT = join(dirname(fileURLToPath(import.meta.url)), '..', '..');
const DIST = join(ROOT, 'dist');

async function walk(dir) {
  const out = [];
  for (const entry of await readdir(dir, { withFileTypes: true })) {
    const path = join(dir, entry.name);
    if (entry.isDirectory()) out.push(...(await walk(path)));
    else out.push(path);
  }
  return out;
}

const files = await walk(DIST);
const rel = (path) => relative(DIST, path).split(sep).join('/');
const read = async (paths) =>
  Object.fromEntries(await Promise.all(paths.map(async (p) => [rel(p), await readFile(p, 'utf8')])));
const html = await read(files.filter((f) => f.endsWith('.html')));
const css = await read(files.filter((f) => f.endsWith('.css')));
const HOME = 'index.html';

/** Markup only: inline <style> and <script> bodies removed, so class names in CSS or JS don't count. */
const markup = (text) =>
  text.replace(/<style\b[\s\S]*?<\/style>/g, '').replace(/<script\b[\s\S]*?<\/script>/g, '');
const count = (text, needle) => text.split(needle).length - 1;

/** The href of every `<link rel="preload">` on a page. */
function preloads(text) {
  return [...text.matchAll(/<link\b[^>]*>/g)]
    .map(([tag]) => tag)
    .filter((tag) => /\brel="?preload"?/.test(tag))
    .map((tag) => tag.match(/\bhref="([^"]+)"/)?.[1] ?? '');
}

test('the build has pages and stylesheets to check', () => {
  assert.ok(Object.keys(html).length >= 35, `only ${Object.keys(html).length} pages`);
  assert.ok(HOME in html, 'no dist/index.html');
  assert.ok(Object.keys(css).length > 0, 'no CSS in dist');
});

test('no third-party font or CDN hosts in HTML or CSS', () => {
  const hosts = ['fonts.googleapis.com', 'fonts.gstatic.com', 'use.typekit.net', 'cdn.jsdelivr.net'];
  for (const [path, text] of Object.entries({ ...html, ...css })) {
    for (const host of hosts) assert.ok(!text.includes(host), `${path} references ${host}`);
  }
});

test('the four self-hosted woff2 fonts are emitted', () => {
  const fonts = files.filter((f) => f.endsWith('.woff2')).map((f) => rel(f).split('/').pop());
  assert.equal(fonts.length, 4, `woff2 files: ${fonts.join(', ')}`);
  for (const family of ['Fraunces', 'SpaceGrotesk', 'Inter', 'GeistMono']) {
    assert.ok(fonts.some((name) => name.startsWith(family)), `no ${family} woff2 in ${fonts.join(', ')}`);
  }
});

test('every page preloads Inter; only the home page preloads Fraunces', () => {
  for (const [path, text] of Object.entries(html)) {
    const hrefs = preloads(text);
    assert.ok(
      hrefs.some((href) => /\/Inter[^/]*\.woff2$/.test(href)),
      `${path} does not preload the Inter woff2`,
    );
    const fraunces = hrefs.some((href) => /\/Fraunces[^/]*\.woff2$/.test(href));
    assert.equal(fraunces, path === HOME, `${path} ${fraunces ? 'preloads' : 'does not preload'} Fraunces`);
  }
});

test('Fraunces display classes: once on the home page, nowhere else', () => {
  for (const [path, text] of Object.entries(html)) {
    const body = markup(text);
    if (path === HOME) {
      assert.equal(count(body, 'ob-display-xxl'), 1, `${path} ob-display-xxl count`);
    } else {
      assert.equal(count(body, 'ob-display-xxl'), 0, `${path} uses ob-display-xxl`);
    }
    assert.equal(count(body, 'ob-display-xl'), 0, `${path} uses ob-display-xl`);
  }
});

test('the Obsidian theme switch replaces Starlight’s select on every page', () => {
  for (const [path, text] of Object.entries(html)) {
    assert.ok(!text.includes('<starlight-theme-select'), `${path} still renders <starlight-theme-select>`);
    const start = text.indexOf('role="radiogroup"');
    assert.ok(start !== -1, `${path} has no role="radiogroup"`);
    const group = text.slice(start, text.indexOf('</fieldset>', start));
    assert.equal(count(group, 'type="radio"'), 3, `${path} radio count`);
    const labels = [...group.matchAll(/<label\b[\s\S]*?<\/label>/g)].map(([label]) =>
      label.replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim(),
    );
    assert.deepEqual(labels, ['System', 'Light', 'Dark'], `${path} radio labels`);
  }
});

test('vulnfeed components use tokens only', async () => {
  const dir = join(ROOT, 'src', 'components', 'vulnfeed');
  const names = (await readdir(dir)).filter((f) => f.endsWith('.astro'));
  assert.ok(names.length >= 3, `only ${names.length} vulnfeed components`);
  for (const name of names) {
    const source = await readFile(join(dir, name), 'utf8');
    for (const [, style] of source.matchAll(/<style\b[^>]*>([\s\S]*?)<\/style>/g)) {
      assert.doesNotMatch(style, /#[0-9a-fA-F]{3,8}\b|rgba?\(|hsla?\(/, `${name} has a colour literal in <style>`);
    }
  }
});

test('no card on the home page is labelled a bare "Read"', () => {
  // WCAG 2.4.4: the label names the destination (ProjectCard's readLabel), never just "Read".
  const labels = [...markup(html[HOME]).matchAll(/<span class="ob-card-read"[^>]*>([^<]*)<\/span>/g)].map((m) => m[1].trim());
  assert.ok(labels.length > 0, 'no card labels on the home page');
  for (const label of labels) assert.notEqual(label, 'Read', 'a card on the home page is labelled "Read"');
  assert.doesNotMatch(markup(html[HOME]), />\s*Read\s*</, 'the home page shows a bare "Read"');
});
