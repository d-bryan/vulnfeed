import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { parseDump, pluralize } from '../lib/pgdump.mjs';

const root = fileURLToPath(new URL('../..', import.meta.url));
const dumpPath = `${root}data/vulnfeed-db-schema.sql`;

const FIXTURE = `--
-- Dumped from database version 18.7 (Debian 18.7-1.pgdg13+5)
--

CREATE SCHEMA oval;
ALTER SCHEMA oval OWNER TO vulnfeed_ingest;
GRANT USAGE ON SCHEMA oval TO vulnfeed_serve;
ALTER DEFAULT PRIVILEGES FOR ROLE vulnfeed_ingest IN SCHEMA oval GRANT USAGE ON SCHEMAS TO vulnfeed_other;

CREATE SCHEMA meta;
ALTER SCHEMA meta OWNER TO vulnfeed_ingest;
GRANT USAGE ON SCHEMA meta TO vulnfeed_serve;

CREATE TABLE meta.source_status (
    source text NOT NULL,
    feed text DEFAULT ''::text,
    release text NOT NULL,
    checked_at timestamp with time zone
);

ALTER TABLE ONLY meta.source_status
    ADD CONSTRAINT source_status_pkey PRIMARY KEY (source, feed, release);

CREATE TABLE oval.advisories (
    id bigint NOT NULL,
    title text
);

CREATE TABLE oval.definitions (
    id bigint NOT NULL
);

CREATE TABLE oval."references" (
    id bigint NOT NULL,
    "user" character varying(255),
    "timestamp" timestamp with time zone
);

CREATE TABLE oval.advisory_cves (
    id bigint NOT NULL,
    advisory_id bigint,
    cve_id character varying(255)
);

ALTER TABLE ONLY oval.advisories
    ADD CONSTRAINT advisories_pkey PRIMARY KEY (id);

ALTER TABLE ONLY oval.definitions
    ADD CONSTRAINT definitions_pkey PRIMARY KEY (id);

ALTER TABLE ONLY oval."references"
    ADD CONSTRAINT references_pkey PRIMARY KEY (id);

ALTER TABLE ONLY oval.advisory_cves
    ADD CONSTRAINT advisory_cves_pkey PRIMARY KEY (id);
`;

test('parses columns, nullability and defaults', () => {
  const db = parseDump(FIXTURE);
  const t = db.schemas.meta.tables.source_status;
  assert.deepEqual(t.columns[1], { name: 'feed', type: 'text', nullable: true, default: "''::text" });
  assert.deepEqual(t.columns[0], { name: 'source', type: 'text', nullable: false, default: null });
  assert.equal(db.schemas.oval.tables.advisories.columns[0].nullable, false);
  assert.equal(db.source, 'data/vulnfeed-db-schema.sql');
  assert.equal(db.postgres, '18.7');
});

test('unquotes identifiers', () => {
  const t = parseDump(FIXTURE).schemas.oval.tables.references;
  assert.ok(t);
  assert.deepEqual(t.columns[1], { name: 'user', type: 'character varying(255)', nullable: true, default: null });
  assert.equal(t.columns[2].name, 'timestamp');
  assert.equal(t.columns[2].type, 'timestamp with time zone');
  assert.deepEqual(t.primaryKey, ['id']);
});

test('reads single and composite primary keys', () => {
  const db = parseDump(FIXTURE);
  assert.deepEqual(db.schemas.oval.tables.advisories.primaryKey, ['id']);
  assert.deepEqual(db.schemas.meta.tables.source_status.primaryKey, ['source', 'feed', 'release']);
});

test('infers relations by English plural, integers only', () => {
  const { relations } = parseDump(FIXTURE).schemas.oval;
  assert.deepEqual(relations, [
    { from: 'advisory_cves', column: 'advisory_id', to: 'advisories', inferred: true },
  ]);
});

test('pluralize', () => {
  assert.equal(pluralize('advisory'), 'advisories');
  assert.equal(pluralize('nvd'), 'nvds');
  assert.equal(pluralize('match'), 'matches');
  assert.equal(pluralize('key'), 'keys');
  assert.equal(pluralize('package'), 'packages');
  assert.equal(pluralize('bugzilla'), 'bugzillas');
  assert.equal(pluralize('box'), 'boxes');
  assert.equal(pluralize('bus'), 'buses');
  assert.equal(pluralize('dish'), 'dishes');
});

test('reads owner and usage', () => {
  const { oval } = parseDump(FIXTURE).schemas;
  assert.equal(oval.owner, 'vulnfeed_ingest');
  assert.deepEqual(oval.usage, ['vulnfeed_serve']);
});

test('skips an inline CHECK constraint but not other table constraints', () => {
  const load = `
CREATE TABLE meta.load_meta (
    singleton boolean DEFAULT true NOT NULL,
    commit_sha text NOT NULL,
    schema_version integer DEFAULT 0 NOT NULL,
    CONSTRAINT load_meta_singleton_check CHECK (singleton)
);

ALTER TABLE ONLY meta.load_meta
    ADD CONSTRAINT load_meta_pkey PRIMARY KEY (singleton);
`;
  const t = parseDump(FIXTURE + load).schemas.meta.tables.load_meta;
  assert.deepEqual(t.columns.map((c) => c.name), ['singleton', 'commit_sha', 'schema_version']);
  assert.deepEqual(t.columns[0], { name: 'singleton', type: 'boolean', nullable: false, default: 'true' });
  const unique = load.replace('CONSTRAINT load_meta_singleton_check CHECK (singleton)', 'CONSTRAINT load_meta_sha_key UNIQUE (commit_sha)');
  assert.throws(() => parseDump(FIXTURE + unique), /meta\.load_meta.*cannot parse column line/);
});

test('fails loudly on an unrecognised CREATE TABLE variant', () => {
  const sql = FIXTURE + '\nCREATE UNLOGGED TABLE oval.x (\n    id bigint\n);\n';
  assert.throws(() => parseDump(sql), /unrecognised CREATE TABLE: CREATE UNLOGGED TABLE oval\.x/);
});

test('reads serial defaults from separate ALTER COLUMN statements', () => {
  const alter = (t, c) => `\nALTER TABLE ONLY ${t} ALTER COLUMN ${c} SET DEFAULT nextval('oval.advisories_id_seq'::regclass);\n`;
  const db = parseDump(FIXTURE + alter('oval.advisories', 'id'));
  assert.equal(db.schemas.oval.tables.advisories.columns[0].default, "nextval('oval.advisories_id_seq'::regclass)");
  assert.throws(() => parseDump(FIXTURE + alter('oval.ghosts', 'id')), /oval\.ghosts/);
  assert.throws(() => parseDump(FIXTURE + alter('oval.advisories', 'nope')), /unknown column nope/);
});

test('fails loudly on a table without a primary key', () => {
  const sql = FIXTURE + '\nCREATE TABLE oval.orphans (\n    id bigint\n);\n';
  assert.throws(() => parseDump(sql), /oval\.orphans.*primary key/i);
});

test('fails loudly on a primary key for an unknown table', () => {
  const sql = FIXTURE + '\nALTER TABLE ONLY oval.ghosts\n    ADD CONSTRAINT ghosts_pkey PRIMARY KEY (id);\n';
  assert.throws(() => parseDump(sql), /oval\.ghosts/);
});

test('the real dump', () => {
  const db = parseDump(readFileSync(dumpPath, 'utf8'));
  const counts = Object.fromEntries(Object.entries(db.schemas).map(([s, v]) => [s, Object.keys(v.tables).length]));
  assert.deepEqual(counts, { cpe: 2, cve: 94, meta: 1, msrc: 4, oval: 12 });
  assert.ok(db.schemas.oval.tables.references);
  assert.deepEqual(db.schemas.meta.tables.source_status.primaryKey, ['source', 'feed', 'release']);
  const relations = Object.values(db.schemas).reduce((n, s) => n + s.relations.length, 0);
  assert.equal(relations, 95);
  for (const s of Object.values(db.schemas)) {
    assert.equal(s.owner, 'vulnfeed_ingest');
    assert.deepEqual(s.usage, ['vulnfeed_serve']);
  }
  assert.equal(db.postgres, '18.7');
  assert.match(db.schemas.oval.tables.advisories.columns.find((c) => c.name === 'id').default, /^nextval\('oval\.advisories_id_seq'::regclass\)$/);
  assert.ok(db.schemas.oval.relations.some((r) => r.from === 'references' && r.column === 'definition_id' && r.to === 'definitions'));
  assert.ok(db.schemas.oval.relations.some((r) => r.from === 'advisories' && r.column === 'definition_id' && r.to === 'definitions'));
});

test('db.json is fresh', () => {
  const committed = JSON.parse(readFileSync(`${root}src/data/db.json`, 'utf8'));
  assert.deepEqual(committed, parseDump(readFileSync(dumpPath, 'utf8')));
});
