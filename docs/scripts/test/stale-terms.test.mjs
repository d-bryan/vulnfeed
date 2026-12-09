// Guards the move from the PostgreSQL design to the SQLite one: no page may carry a PostgreSQL-era
// term. There is no allowlist; a page that needs one has not been rewritten.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readdir, readFile, stat } from 'node:fs/promises';
import { dirname, join, relative, sep } from 'node:path';
import { fileURLToPath } from 'node:url';

const ROOT = join(dirname(fileURLToPath(import.meta.url)), '..', '..');
const DOCS = join(ROOT, 'src', 'content', 'docs');
const TARGETS = ['index.mdx', 'system', 'getting-started', 'server', 'sdk', 'reference'];
const STALE =
  /postgres|pg_dump|psql|pgdata|initdb|search_path|fetch_meta|vulnfeed_(ingest|serve)\b|POSTGRES_PASSWORD|_PASSWORD\b|connection limit|read-only role|database\.(ingest|serve)|_dsn\b|VULNFEED_DATABASE/i;
// Generated data the site renders (config reference, API and SDK tables, OpenAPI files). Read only:
// a hit here means the sync inputs are stale, not that the file should be edited.
const DATA_FILES = ['src/data/config.yaml', 'src/data/api.json', 'src/data/sdk.json'];

async function exists(path) {
  try {
    return await stat(path);
  } catch {
    return null;
  }
}

async function walk(dir) {
  const out = [];
  for (const entry of await readdir(dir, { withFileTypes: true })) {
    const path = join(dir, entry.name);
    if (entry.isDirectory()) out.push(...(await walk(path)));
    else if (/\.mdx?$/.test(entry.name)) out.push(path);
  }
  return out;
}

async function pages() {
  const files = [];
  for (const target of TARGETS) {
    const path = join(DOCS, target);
    const info = await exists(path);
    if (!info) continue;
    files.push(...(info.isDirectory() ? await walk(path) : [path]));
  }
  return files;
}

async function hits() {
  const found = new Map();
  for (const file of await pages()) {
    const rel = relative(DOCS, file).split(sep).join('/');
    const lines = (await readFile(file, 'utf8')).split('\n');
    lines.forEach((text, i) => {
      const m = STALE.exec(text);
      if (m) found.set(rel, [...(found.get(rel) ?? []), `${rel}:${i + 1}: ${m[0]}`]);
    });
  }
  for (const file of await dataFiles()) {
    const rel = relative(ROOT, file).split(sep).join('/');
    const lines = (await readFile(file, 'utf8')).split('\n');
    lines.forEach((text, i) => {
      const m = STALE.exec(text);
      if (m) found.set(rel, [...(found.get(rel) ?? []), `${rel}:${i + 1}: ${m[0]}`]);
    });
  }
  return found;
}

async function dataFiles() {
  const files = [];
  for (const rel of DATA_FILES) {
    const path = join(ROOT, rel);
    if (await exists(path)) files.push(path);
  }
  const openapi = join(ROOT, 'public', 'openapi');
  if (await exists(openapi)) {
    for (const entry of await readdir(openapi, { withFileTypes: true })) {
      if (entry.isFile()) files.push(join(openapi, entry.name));
    }
  }
  return files;
}

test('the generated data files exist, so the scan is not vacuous', async () => {
  const files = await dataFiles();
  assert.ok(files.length >= 4, `expected config, api, sdk and openapi files, found ${files.length}`);
});

test('no page or generated data file carries a PostgreSQL-era term', async () => {
  assert.ok((await pages()).length > 0, 'no pages found: the check would pass vacuously');
  const problems = [];
  for (const list of (await hits()).values()) problems.push(...list);
  assert.deepEqual(problems, [], `stale terms:\n${problems.join('\n')}`);
});
