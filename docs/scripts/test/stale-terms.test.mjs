// Guards the move from the PostgreSQL design to the SQLite one: no page may carry a PostgreSQL-era
// term unless it is listed in PENDING, the pages a later task still has to rewrite. A rewritten
// page must leave the set, so the second test fails on any entry that is already clean.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readdir, readFile, stat } from 'node:fs/promises';
import { dirname, join, relative, sep } from 'node:path';
import { fileURLToPath } from 'node:url';

const ROOT = join(dirname(fileURLToPath(import.meta.url)), '..', '..');
const DOCS = join(ROOT, 'src', 'content', 'docs');
const TARGETS = ['index.mdx', 'system', 'getting-started', 'server', 'sdk', 'reference'];
const STALE =
  /postgres|pg_dump|psql|pgdata|initdb|search_path|fetch_meta|vulnfeed_(ingest|serve)\b|POSTGRES_PASSWORD|_PASSWORD\b|connection limit|read-only role/i;

// Authored pages, relative to src/content/docs, still allowed to match STALE. Tasks 4 to 8 remove
// entries as they rewrite the pages; the last task deletes the set.
const PENDING = new Set([
  'getting-started/client.md',
  'getting-started/server.md',
  'index.mdx',
  'server/config.mdx',
  'server/database/cpe.mdx',
  'server/database/cve.mdx',
  'server/database/index.mdx',
  'server/database/oval.mdx',
  'server/feeds.mdx',
  'system/charts.md',
  'system/client.md',
  'system/contract.md',
  'system/overview.md',
  'system/server.md',
]);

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
  return found;
}

test('no page outside PENDING carries a PostgreSQL-era term', async () => {
  assert.ok((await pages()).length > 0, 'no pages found: the check would pass vacuously');
  const problems = [];
  for (const [rel, list] of await hits()) if (!PENDING.has(rel)) problems.push(...list);
  assert.deepEqual(problems, [], `stale terms:\n${problems.join('\n')}`);
});

test('every PENDING entry still matches, so a finished page leaves the set', async () => {
  const found = await hits();
  const clean = [...PENDING].filter((rel) => !found.has(rel));
  assert.deepEqual(clean, [], `remove from PENDING, already clean:\n${clean.join('\n')}`);
});
