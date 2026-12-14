// Build src/data/db.json from the synced schema templates in src/data/schemas.json (`make erd`, after `make sync`).
// Both files are generated at build time and not committed.
import { readFileSync, writeFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { buildDb } from './lib/db.mjs';

const root = fileURLToPath(new URL('..', import.meta.url));
const bundlePath = `${root}src/data/schemas.json`;
const outPath = `${root}src/data/db.json`;

const text = JSON.stringify(buildDb(JSON.parse(readFileSync(bundlePath, 'utf8'))), null, 2) + '\n';
writeFileSync(outPath, text);
console.log('wrote src/data/db.json');
