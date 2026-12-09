// The Database pages' data: src/data/db.json, built by `make erd` from vulnfeed's schema templates.
// Each schema carries the owner's Mermaid source as is; Erd.astro adds the column tables under it.
import db from '../data/db.json' with { type: 'json' };

export { db };

/** The sorted table names of a schema. Throws on an unknown schema, so a typo fails the build. */
export function tablesFor(data, schema) {
  const tables = data.schemas[schema]?.tables;
  if (!tables) throw new Error(`unknown schema ${schema}`);
  return Object.keys(tables).sort();
}
