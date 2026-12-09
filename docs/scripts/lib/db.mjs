// Build src/data/db.json, what the Database pages draw, from the synced schema templates. Strict on
// purpose: a template whose header disagrees with vulnfeed's manifest fails `make erd-check` instead
// of drawing a page that no longer matches the data files.
import { isDeepStrictEqual } from 'node:util';
import { parseSchemaSql } from './sqlite-schema.mjs';

const SOURCE = 'src/data/schemas.json';

const sorted = (list) => [...list].sort();

/** The `meta { ... }` block of a template's Mermaid source, as its own diagram. */
function metaMermaid(name, mmd) {
  const block = /^[ \t]*meta \{\n[\s\S]*?^[ \t]*\}\n/m.exec(mmd.endsWith('\n') ? mmd : `${mmd}\n`);
  if (!block) throw new Error(`${name}: the .mmd has no meta entity`);
  return `erDiagram\n${block[0]}`;
}

/**
 * `bundle` is src/data/schemas.json: `{ items: [{ item, sha256, template }], templates: { name: { sql, mmd } } }`.
 * Returns one schema per source (the template name's first word) plus `meta`, the table every
 * template shares.
 */
export function buildDb(bundle) {
  const { items, templates } = bundle;
  for (const row of items) {
    if (!(row.template in templates)) throw new Error(`manifest item ${row.item} names template ${row.template}, which is missing`);
  }

  const schemas = {};
  let meta = null;
  for (const name of sorted(Object.keys(templates))) {
    const { sql, mmd } = templates[name];
    const source = name.split('_')[0];
    if (schemas[source]) throw new Error(`templates ${schemas[source].template} and ${name} both map to source ${source}`);

    const parsed = parseSchemaSql(sql);
    const rows = items.filter((r) => r.template === name);
    const bad = rows.filter((r) => r.sha256 !== parsed.sha256);
    if (parsed.sha256 === null || bad.length > 0) {
      throw new Error(`${name}: header Schema SHA256 ${parsed.sha256} differs from the manifest for ${bad.map((r) => r.item).join(', ') || 'its items'}`);
    }
    const listed = sorted(rows.map((r) => r.item));
    if (!isDeepStrictEqual(sorted(parsed.items), listed)) {
      throw new Error(`${name}: header items [${sorted(parsed.items).join(', ')}] differ from the manifest's [${listed.join(', ')}]`);
    }

    const metaTable = parsed.tables.meta;
    if (!metaTable) throw new Error(`${name}: no meta table`);
    if (meta === null) meta = { mermaid: metaMermaid(name, mmd), tables: { meta: metaTable } };
    else if (!isDeepStrictEqual(metaTable, meta.tables.meta)) throw new Error(`${name}: its meta table differs from the other templates'`);

    schemas[source] = {
      template: name,
      sha256: parsed.sha256,
      items: listed,
      mermaid: mmd,
      tables: parsed.tables,
      foreignKeys: parsed.foreignKeys,
      indexes: parsed.indexes,
    };
  }
  if (meta === null) throw new Error('no schema templates');
  schemas.meta = meta;
  return { source: SOURCE, schemas };
}
