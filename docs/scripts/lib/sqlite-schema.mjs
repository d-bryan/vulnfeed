// Parse the SQLite schema templates the server publishes (CREATE TABLE and
// CREATE INDEX only) into the shape the ERD pages read. Strict on purpose: a
// statement it does not know throws instead of being dropped.

const HEADER_SHA = /^--\s*Schema SHA256:\s*([0-9a-f]{64})\s*$/;
const HEADER_SOURCES = /^--\s*Matching sources\b/;
const HEADER_ITEM = /^--\s+(\S+)\s*$/;
const TABLE_CONSTRAINT = /^(PRIMARY\s+KEY|FOREIGN\s+KEY|CHECK|UNIQUE|CONSTRAINT)\b/i;
const IGNORED_CONSTRAINT = /^(CHECK|UNIQUE)\b/i;
const COLUMN_KEYWORD = /^(PRIMARY|NOT|NULL|DEFAULT|CHECK|REFERENCES|UNIQUE|CONSTRAINT|COLLATE|GENERATED|AS)$/i;

/** Blank out string literals, keeping length, so keyword regexes cannot match inside them. */
const mask = (text) => text.replace(/'(?:[^']|'')*'/g, (m) => `'${'_'.repeat(m.length - 2)}'`);

/**
 * Blank the parenthesised body of every `CHECK(...)`, keeping length. Run on masked text: a keyword in
 * a CHECK expression (`x IS NOT NULL`) is not a column constraint, so it must not reach the keyword tests.
 */
function blankChecks(masked) {
  let out = masked;
  const re = /\bCHECK\s*\(/gi;
  let m;
  while ((m = re.exec(out))) {
    const open = m.index + m[0].length - 1;
    const close = closingParen(out, open);
    out = out.slice(0, open + 1) + ' '.repeat(close - open - 1) + out.slice(close);
    re.lastIndex = close;
  }
  return out;
}

const identList = (text) => text.split(',').map((s) => s.trim().split(/\s+/)[0]);

/**
 * Split on `sep` at parenthesis depth 0, outside single-quoted strings, dropping `--` comments.
 * Strings are tracked so a `--` or `;` inside one is data; `''` toggles the state twice.
 */
function splitTop(text, sep) {
  const parts = [];
  let cur = '';
  let depth = 0;
  let inString = false;
  for (let i = 0; i < text.length; i++) {
    const ch = text[i];
    if (inString) {
      cur += ch;
      if (ch === "'") inString = false;
    } else if (ch === "'") {
      inString = true;
      cur += ch;
    } else if (ch === '-' && text[i + 1] === '-') {
      while (i < text.length && text[i] !== '\n') i++;
      cur += '\n';
    } else {
      if (ch === '(') depth++;
      else if (ch === ')') depth--;
      if (ch === sep && depth === 0) {
        parts.push(cur);
        cur = '';
      } else {
        cur += ch;
      }
    }
  }
  parts.push(cur);
  return parts.map((p) => p.trim()).filter(Boolean);
}

/** Index of the `)` that closes the `(` at `open`, skipping string literals. */
function closingParen(text, open) {
  const m = mask(text);
  let depth = 0;
  for (let i = open; i < m.length; i++) {
    if (m[i] === '(') depth++;
    else if (m[i] === ')' && --depth === 0) return i;
  }
  throw new Error(`unbalanced parentheses in: ${text.slice(0, 60)}`);
}

/** Header comments before the first statement: the schema hash and the matching sources. */
function parseHeader(sql) {
  let sha256 = null;
  const items = [];
  let inSources = false;
  for (const line of sql.split('\n')) {
    const t = line.trim();
    if (t === '') continue;
    if (!t.startsWith('--')) break;
    const sha = HEADER_SHA.exec(t);
    if (sha) sha256 = sha[1];
    else if (HEADER_SOURCES.test(t)) inSources = true;
    else if (inSources && HEADER_ITEM.test(t)) items.push(HEADER_ITEM.exec(t)[1]);
  }
  return { sha256, items };
}

function parseColumn(part, table) {
  const m = blankChecks(mask(part));
  const [, name, rest] = /^(\S+)\s*(.*)$/s.exec(part);
  const word = rest.split(/\s+/)[0];
  const type = COLUMN_KEYWORD.test(word) ? '' : word;
  const def = /\bDEFAULT\s+(\([^)]*\)|'(?:[^']|'')*'|[^\s,]+)/i.exec(m);
  const ref = /\bREFERENCES\s+(\w+)\s*\(([^)]*)\)/i.exec(m);
  if (/\bREFERENCES\b/i.test(m) && !ref) throw new Error(`REFERENCES without a column list in ${table}.${name}`);
  return {
    column: {
      name,
      type,
      nullable: !/\bNOT\s+NULL\b/i.test(m),
      // Slice the original: the masked copy has underscores where a quoted default's text was.
      default: def ? part.slice(def.index + def[0].length - def[1].length, def.index + def[0].length) : null,
    },
    primaryKey: /\bPRIMARY\s+KEY\b/i.test(m),
    foreignKey: ref ? { from: table, columns: [name], to: ref[1], toColumns: identList(ref[2]) } : null,
  };
}

function parseTable(stmt) {
  const head = /^CREATE\s+TABLE\s+(?:IF\s+NOT\s+EXISTS\s+)?(\w+)\s*\(/i.exec(stmt);
  if (!head) throw new Error(`cannot read CREATE TABLE: ${stmt.slice(0, 60)}`);
  const name = head[1];
  const open = head[0].length - 1;
  const close = closingParen(stmt, open);
  const options = stmt.slice(close + 1).split(',').map((o) => o.trim().toUpperCase().replace(/\s+/g, ' '));

  const columns = [];
  const foreignKeys = [];
  const primaryKey = [];
  for (const part of splitTop(stmt.slice(open + 1, close), ',')) {
    const m = mask(part);
    if (TABLE_CONSTRAINT.test(part)) {
      if (IGNORED_CONSTRAINT.test(part)) continue;
      const pk = /^PRIMARY\s+KEY\s*\(([^)]*)\)/i.exec(m);
      const fk = /^FOREIGN\s+KEY\s*\(([^)]*)\)\s*REFERENCES\s+(\w+)\s*\(([^)]*)\)/i.exec(m);
      // A constraint that is neither read nor knowingly ignored (CONSTRAINT name ..., a malformed key)
      // would silently drop a key from the diagram, so it fails the build instead.
      if (!pk && !fk) throw new Error(`unsupported table constraint in ${name}: ${part.slice(0, 60)}`);
      if (pk) primaryKey.push(...identList(pk[1]));
      else foreignKeys.push({ from: name, columns: identList(fk[1]), to: fk[2], toColumns: identList(fk[3]) });
      continue;
    }
    const parsed = parseColumn(part, name);
    columns.push(parsed.column);
    if (parsed.primaryKey) primaryKey.push(parsed.column.name);
    if (parsed.foreignKey) foreignKeys.push(parsed.foreignKey);
  }
  for (const c of columns) if (primaryKey.includes(c.name)) c.nullable = false;

  return {
    name,
    foreignKeys,
    table: { columns, primaryKey, strict: options.includes('STRICT'), withoutRowid: options.includes('WITHOUT ROWID') },
  };
}

function parseIndex(stmt) {
  const m = /^CREATE\s+(?:UNIQUE\s+)?INDEX\s+(?:IF\s+NOT\s+EXISTS\s+)?(\w+)\s+ON\s+(\w+)\s*\(([^)]*)\)/i.exec(stmt);
  if (!m) throw new Error(`cannot read CREATE INDEX: ${stmt.slice(0, 60)}`);
  return { name: m[1], table: m[2], columns: identList(m[3]) };
}

/** Parse a schema template into its header, tables, foreign keys and indexes. */
export function parseSchemaSql(sql) {
  const { sha256, items } = parseHeader(sql);
  const tables = {};
  const foreignKeys = [];
  const indexes = [];
  for (const stmt of splitTop(sql, ';')) {
    if (/^CREATE\s+TABLE\b/i.test(stmt)) {
      const parsed = parseTable(stmt);
      tables[parsed.name] = parsed.table;
      foreignKeys.push(...parsed.foreignKeys);
    } else if (/^CREATE\s+(UNIQUE\s+)?INDEX\b/i.test(stmt)) {
      indexes.push(parseIndex(stmt));
    } else {
      throw new Error(`unsupported statement: ${stmt.split('\n')[0].slice(0, 60)}`);
    }
  }
  return { sha256, items, tables, foreignKeys, indexes };
}
