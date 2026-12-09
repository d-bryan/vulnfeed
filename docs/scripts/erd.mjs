// Build src/data/db.json from the synced schema templates in src/data/schemas.json.
// `--check` exits 1 when the committed db.json differs from a fresh build.
import { readFileSync, writeFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { buildDb } from './lib/db.mjs';

const root = fileURLToPath(new URL('..', import.meta.url));
const bundlePath = `${root}src/data/schemas.json`;
const outPath = `${root}src/data/db.json`;

const text = JSON.stringify(buildDb(JSON.parse(readFileSync(bundlePath, 'utf8'))), null, 2) + '\n';

if (process.argv.includes('--check')) {
  let current = null;
  try {
    current = readFileSync(outPath, 'utf8');
  } catch {
    // missing counts as out of date
  }
  if (current !== text) {
    console.error('src/data/db.json is out of date; run make erd');
    process.exit(1);
  }
} else {
  writeFileSync(outPath, text);
  console.log('wrote src/data/db.json');
}
