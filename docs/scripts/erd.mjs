// Parse data/vulnfeed-db-schema.sql into src/data/db.json.
// `--check` exits 1 when the committed db.json differs from a fresh parse.
import { readFileSync, writeFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { parseDump } from './lib/pgdump.mjs';

const root = fileURLToPath(new URL('..', import.meta.url));
const dumpPath = `${root}data/vulnfeed-db-schema.sql`;
const outPath = `${root}src/data/db.json`;

const text = JSON.stringify(parseDump(readFileSync(dumpPath, 'utf8')), null, 2) + '\n';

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
