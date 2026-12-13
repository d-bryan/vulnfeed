const HEADER = ['source', 'sha256', 'template'];
const SHA256 = /^[0-9a-f]{64}$/;

/**
 * Parse vulnfeed's `schemas/manifest.tsv` (`source`, `sha256`, `template` per row) into items sorted by `item`.
 * The header row is skipped wherever it sits, because the publisher sorts it last.
 */
export function parseSchemaManifest(tsv) {
  const rows = [];
  const seen = new Set();
  tsv.split('\n').forEach((raw, index) => {
    const line = raw.replace(/\r$/, '');
    if (line.trim() === '') return;
    const fields = line.split('\t');
    if (fields.length === HEADER.length && fields.every((f, i) => f === HEADER[i])) return;
    if (fields.length !== 3 || fields.some((f) => f === '')) {
      throw new Error(`schemas manifest line ${index + 1}: expected 3 tab-separated fields, got ${JSON.stringify(line)}`);
    }
    const [item, sha256, template] = fields;
    if (!SHA256.test(sha256)) throw new Error(`schemas manifest: ${item} has a sha256 that is not 64 lowercase hex`);
    if (seen.has(item)) throw new Error(`schemas manifest: ${item} is listed twice`);
    seen.add(item);
    rows.push({ item, sha256, template });
  });
  return rows.sort((a, b) => (a.item < b.item ? -1 : a.item > b.item ? 1 : 0));
}
