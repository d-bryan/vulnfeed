// Parse a schema-only pg_dump (plain format) into the shape the ERD pages read.
// The parser is strict on purpose: a table it cannot read, a primary key for an
// unknown table or a table left without a key throws instead of being dropped.

const SOURCE = 'data/vulnfeed-db-schema.sql';
const INTEGER_TYPES = new Set(['bigint', 'integer', 'smallint']);
const IDENT = String.raw`("(?:[^"]|"")+"|[a-z_][a-z0-9_$]*)`;
const TABLE_START = new RegExp(String.raw`^CREATE TABLE ${IDENT}\.${IDENT} \($`);
const PK_ALTER = new RegExp(String.raw`^ALTER TABLE ONLY ${IDENT}\.${IDENT}$`);
const PK_ADD = /^\s+ADD CONSTRAINT \S+ PRIMARY KEY \((.+)\);$/;
const SET_DEFAULT = new RegExp(String.raw`^ALTER TABLE ONLY ${IDENT}\.${IDENT} ALTER COLUMN ${IDENT} SET DEFAULT (.+);$`);
const ANY_ADD = /^\s+ADD CONSTRAINT /;
const COLUMN = new RegExp(String.raw`^\s+${IDENT} (.+?),?$`);
const CHECK_CONSTRAINT = /^\s+CONSTRAINT \S+ CHECK \(/; // a row rule, not a column; msrc.load_meta has one
const TABLE_CONSTRAINT = /^\s+(CONSTRAINT|PRIMARY KEY|UNIQUE|FOREIGN KEY|CHECK|LIKE)\b/i;

const unquote = (id) => (id.startsWith('"') ? id.slice(1, -1).replaceAll('""', '"') : id);
const idList = (text) => text.split(',').map((s) => unquote(s.trim()));

const IRREGULAR = { person: 'people', man: 'men', child: 'children', sex: 'sexes', move: 'moves', mouse: 'mice', ox: 'oxen' };

/** English plural, as GORM's jinzhu inflection gives it for the table names we care about. */
export function pluralize(word) {
  if (Object.hasOwn(IRREGULAR, word)) return IRREGULAR[word];
  if (/(s|x|z|ch|sh)$/.test(word)) return `${word}es`;
  if (/[^aeiou]y$/.test(word)) return `${word.slice(0, -1)}ies`;
  return `${word}s`;
}

function parseColumn(line, where) {
  const m = COLUMN.exec(line);
  if (!m || TABLE_CONSTRAINT.test(line)) throw new Error(`${where}: cannot parse column line: ${line.trim()}`);
  let rest = m[2];
  let nullable = true;
  if (rest.endsWith(' NOT NULL')) {
    nullable = false;
    rest = rest.slice(0, -' NOT NULL'.length);
  }
  let def = null;
  const at = rest.indexOf(' DEFAULT ');
  if (at !== -1) {
    def = rest.slice(at + ' DEFAULT '.length);
    rest = rest.slice(0, at);
  }
  return { name: unquote(m[1]), type: rest, nullable, default: def };
}

function infer(tables) {
  const names = new Set(Object.keys(tables));
  const relations = [];
  for (const [from, table] of Object.entries(tables)) {
    for (const col of table.columns) {
      if (!col.name.endsWith('_id') || !INTEGER_TYPES.has(col.type)) continue;
      const to = pluralize(col.name.slice(0, -'_id'.length));
      if (names.has(to)) relations.push({ from, column: col.name, to, inferred: true });
    }
  }
  return relations.sort((a, b) => (a.from < b.from ? -1 : a.from > b.from ? 1 : a.column < b.column ? -1 : a.column > b.column ? 1 : 0));
}

export function parseDump(sql) {
  const lines = sql.split('\n');
  let postgres = null;
  const schemas = {};
  const schema = (name) => (schemas[name] ??= { owner: null, usage: [], tables: {}, relations: [] });

  for (let i = 0; i < lines.length; i++) {
    const line = lines[i];
    let m;
    if ((m = /^-- Dumped from database version (\S+)/.exec(line))) {
      postgres = m[1];
    } else if ((m = /^ALTER SCHEMA (\S+) OWNER TO (\S+);$/.exec(line))) {
      schema(m[1]).owner = m[2];
    } else if ((m = /^GRANT USAGE ON SCHEMA (\S+) TO (\S+);$/.exec(line))) {
      schema(m[1]).usage.push(m[2]);
    } else if ((m = TABLE_START.exec(line))) {
      const s = unquote(m[1]);
      const t = unquote(m[2]);
      const where = `${s}.${t}`;
      const columns = [];
      i++;
      for (; i < lines.length && lines[i] !== ');'; i++) {
        if (!CHECK_CONSTRAINT.test(lines[i])) columns.push(parseColumn(lines[i], where));
      }
      if (i >= lines.length) throw new Error(`${where}: unterminated CREATE TABLE`);
      if (!columns.length) throw new Error(`${where}: no columns`);
      if (schema(s).tables[t]) throw new Error(`${where}: defined twice`);
      schema(s).tables[t] = { columns, primaryKey: [] };
    } else if (/^CREATE\b.*\bTABLE\b/.test(line)) {
      throw new Error(`unrecognised CREATE TABLE: ${line}`);
    } else if ((m = SET_DEFAULT.exec(line))) {
      const where = `${unquote(m[1])}.${unquote(m[2])}`;
      const table = schemas[unquote(m[1])]?.tables[unquote(m[2])];
      if (!table) throw new Error(`${where}: default for a table the dump has not defined`);
      const col = table.columns.find((c) => c.name === unquote(m[3]));
      if (!col) throw new Error(`${where}: default for unknown column ${unquote(m[3])}`);
      col.default = m[4];
    } else if ((m = PK_ALTER.exec(line))) {
      const where = `${unquote(m[1])}.${unquote(m[2])}`;
      const next = lines[i + 1] ?? '';
      const pk = PK_ADD.exec(next);
      if (!pk) {
        if (ANY_ADD.test(next)) throw new Error(`${where}: unsupported constraint: ${next.trim()}`);
        continue; // other ALTER TABLE ONLY statements (none in the real dump) carry no structure we model
      }
      const table = schemas[unquote(m[1])]?.tables[unquote(m[2])];
      if (!table) throw new Error(`${where}: primary key for a table the dump has not defined`);
      table.primaryKey = idList(pk[1]);
      i++;
    }
  }

  if (!postgres) throw new Error('no "-- Dumped from database version" line');

  const out = {};
  for (const name of Object.keys(schemas).sort()) {
    const s = schemas[name];
    if (!s.owner) throw new Error(`${name}: no ALTER SCHEMA ... OWNER TO`);
    const tables = {};
    for (const t of Object.keys(s.tables).sort()) {
      if (!s.tables[t].primaryKey.length) throw new Error(`${name}.${t}: no primary key`);
      tables[t] = s.tables[t];
    }
    out[name] = { owner: s.owner, usage: s.usage, tables, relations: infer(tables) };
  }
  return { source: SOURCE, postgres, schemas: out };
}
