// Every site-internal href and src in the built HTML (`make build` first) resolves to a built file.
// starlight-links-validator checks Markdown links only; this also covers links passed as component
// props (Hero actions, ProjectCard and ArticleRow hrefs) and asset URLs.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readdir, readFile, stat } from 'node:fs/promises';
import { dirname, join, relative, sep } from 'node:path';
import { fileURLToPath } from 'node:url';

const ROOT = join(dirname(fileURLToPath(import.meta.url)), '..', '..');
const DIST = join(ROOT, 'dist');
const BASE = JSON.parse(await readFile(join(ROOT, 'scripts', 'sync-manifest.json'), 'utf8')).base;

async function walk(dir) {
  const out = [];
  for (const entry of await readdir(dir, { withFileTypes: true })) {
    const path = join(dir, entry.name);
    if (entry.isDirectory()) out.push(...(await walk(path)));
    else out.push(path);
  }
  return out;
}

async function isFile(path) {
  try {
    return (await stat(path)).isFile();
  } catch {
    return false;
  }
}

/** The built file a site-internal URL path serves: `…/` → `…/index.html`, otherwise the path itself. */
function target(url) {
  const path = decodeURIComponent(url.replace(/[?#].*$/, '')).slice(BASE.length);
  return join(DIST, path.endsWith('/') || path === '' ? join(path, 'index.html') : path);
}

const pages = (await walk(DIST)).filter((f) => f.endsWith('.html'));
const PREFIX = `${BASE}/`;

/** Every href and src on every page, as [page (dist-relative), url]. */
const refs = [];
for (const page of pages) {
  const html = await readFile(page, 'utf8');
  const from = relative(DIST, page).split(sep).join('/');
  for (const [, url] of html.matchAll(/\s(?:href|src)="([^"]*)"/g)) refs.push([from, url]);
}

test('root-relative hrefs and srcs carry the base', () => {
  // `/x` without the base 404s on the project Pages site; `//host` is protocol-relative, not ours.
  const unbased = refs
    .filter(([, url]) => url.startsWith('/') && !url.startsWith('//') && !url.startsWith(PREFIX))
    .map(([page, url]) => `${page} → ${url}`);
  assert.deepEqual(unbased, [], `root-relative URLs without ${PREFIX}:\n${unbased.join('\n')}`);
});

test('every internal href and src resolves to a built file', async () => {
  // Floors are low while the reference sections are gone; Task 14 raises them.
  assert.ok(pages.length >= 15, `only ${pages.length} pages`);
  const urls = new Map(); // url → pages that use it
  for (const [from, url] of refs) {
    if (url.startsWith(PREFIX)) urls.set(url, [...(urls.get(url) ?? []), from]);
  }
  assert.ok(urls.size >= 15, `only ${urls.size} internal URLs found`);
  const broken = [];
  for (const [url, from] of urls) {
    if (!(await isFile(target(url)))) for (const page of from) broken.push(`${page} → ${url}`);
  }
  assert.deepEqual(broken, [], `broken internal links:\n${broken.join('\n')}`);
});

test('every internal fragment lands on an id', async () => {
  const ids = new Map(); // built file → ids on it
  async function idsOf(file) {
    if (!ids.has(file)) {
      const html = await readFile(file, 'utf8');
      const found = [...html.matchAll(/\sid=(?:"([^"]*)"|([^\s"'=<>`]+))/g)].map((m) => m[1] ?? m[2]);
      ids.set(file, new Set(found));
    }
    return ids.get(file);
  }
  const broken = [];
  let checked = 0;
  for (const [from, url] of refs) {
    const hash = url.indexOf('#');
    if (hash === -1 || hash === url.length - 1) continue;
    if (!url.startsWith('#') && !url.startsWith(PREFIX)) continue;
    checked++;
    const frag = decodeURIComponent(url.slice(hash + 1));
    const file = url.startsWith('#') ? join(DIST, from) : target(url);
    if (!(await isFile(file)) || !(await idsOf(file)).has(frag)) broken.push(`${from} → ${url}`);
  }
  assert.ok(checked > 0, 'no internal fragments found');
  assert.deepEqual(broken, [], `fragments without a matching id:\n${broken.join('\n')}`);
});
