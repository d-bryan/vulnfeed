// The Database pages name items and count tables by hand. This ties them to src/data/db.json, which
// `make erd` builds from the schema templates and manifest, so a page cannot drift from the files.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

const root = fileURLToPath(new URL('../..', import.meta.url));
const read = (rel) => readFileSync(`${root}${rel}`, 'utf8');
const { schemas } = JSON.parse(read('src/data/db.json'));
const page = (name) => read(`src/content/docs/server/database/${name}.mdx`);

// `meta` is shared by every file and has no items of its own.
const withItems = Object.entries(schemas).filter(([, s]) => Array.isArray(s.items));

test('db.json has the schemas the pages are checked against', () => {
  assert.deepEqual(withItems.map(([name]) => name).sort(), ['cpe', 'cve', 'msrc', 'oval']);
  for (const [name, s] of withItems) assert.ok(s.items.length > 0, name);
});

for (const [name, s] of withItems) {
  test(`${name} page names exactly the items in db.json`, () => {
    const named = new Set([...page(name).matchAll(/`((?:cve|cpe|oval|msrc)\/[^`\s]+)`/g)].map((m) => m[1]));
    assert.deepEqual([...named].sort(), [...s.items].sort());
  });
}

test('overview table counts match db.json', () => {
  const text = page('index');
  const total = withItems.reduce((n, [, s]) => n + s.items.length, 0);
  for (const [name, s] of withItems) {
    const row = new RegExp(`^\\| \\[\`${name}\`\\]\\([^)]*\\) \\| (\\d+) \\| ([^|]*)\\|`, 'm').exec(text);
    assert.ok(row, `no overview row for ${name}`);
    assert.equal(Number(row[1]), Object.keys(s.tables).length, `${name} table count`);
    // A single-item row may say what the item is instead of giving a number.
    const items = /^\d+/.exec(row[2].trim());
    assert.equal(items ? Number(items[0]) : 1, s.items.length, `${name} item count`);
    if (!items) assert.equal(s.items.length, 1, `${name} row gives no count but has ${s.items.length} items`);
  }
  const stated = [
    ...text.matchAll(/\b(\d+) items\b/g),
    ...text.matchAll(/\bthe (\d+) come down\b/g),
  ].map((m) => Number(m[1]));
  assert.ok(stated.length >= 3, 'expected the total to appear in the intro, a heading and the table lead-in');
  for (const n of stated) assert.equal(n, total, 'total item count');
});
