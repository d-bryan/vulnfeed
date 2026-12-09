# SQLite content update Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Bring every page of the vulnfeed-docs site in line with vulnfeed's SQLite design, with no mention of PostgreSQL left, and generate the Database section from the owner's published schema templates.

**Architecture:** A new `schemas` data generator (one JSON bundle rather than a copied folder, so a renamed template cannot linger; the spec leaves the location to the builder) in the sync bundles `vulnfeed/schemas/` (manifest plus templates) into `src/data/schemas.json`. A SQLite DDL parser turns that bundle into `src/data/db.json` (`make erd`), and the Erd component draws the owner's `.mmd` and the column tables from it. The client and charts reference specs and two PostgreSQL-era server diagrams leave the sync. Authored pages are rewritten page group by page group, while a guard test that starts with a shrinking allowlist and ends with none keeps PostgreSQL terms out.

**Tech Stack:** Node 24 ESM scripts with `node:test`, Astro Starlight, astro-mermaid. No new dependencies.

**Spec:** `docs/superpowers/specs/2026-12-09-sqlite-content-update-design.md`. Read it first: its "What changed upstream" section holds every fact the page tasks need, and this plan does not repeat them.

## Global Constraints

- Sibling repos are read-only; read them only through the sync (`git show` at `origin/master`). Never write to them, not even from the shell.
- Generated output (`src/content/docs/reference/`, `src/data/`, `public/openapi/`) changes only through `make sync` or `make erd`, never by hand.
- No new dependencies. Exact pins stay as they are.
- Copy: draft with the `dylan-blog-voice` skill; first person, sentence case, no em or en dashes, no `%` in prose, no emoji, date ranges as "2023 to 2026". `make test` enforces the characters.
- No PostgreSQL on the site and no "we moved from" framing (spec, goal 1). No full ADR or spec copied in; a few sentences plus a GitHub link at the pinned commit is the limit.
- Links to sibling repos use `https://github.com/d-bryan/<repo>/blob/<sha>/<path>` with the SHA from `src/data/provenance.json` (the provenance-pins test checks this).
- Layout and styling do not change. The only structural removals are the "Client design" and "Charts design" sidebar groups and the CVE diagram grouping.
- Conventional commits (`feat:`, `feat(sync):`, `fix:`, `docs:`, `test:`, `chore:`), ending with the session's attribution lines. Never push.
- Commands run as `mise exec -- make <target>` if the tools are not on PATH.

## Review Focus

1. **A manifest row whose template file is missing on `origin/master`.** The sync must fail and name the item and the missing path, rather than writing a bundle without it. Test in Task 2.
2. **The manifest header row anywhere in the file** (it sorts to the bottom today). It must be skipped wherever it is, and must not become an item called `source`. Test in Task 2.
3. **A template whose `-- Schema SHA256:` header disagrees with its manifest rows, or whose `meta` table differs from another template's.** `make erd` must fail with the template name. Tests in Task 4.
4. **A CHECK clause containing commas, parentheses, quotes or `--`-like text inside a string** (the GLOB patterns). The parser must not split a column there or treat it as a comment. Test in Task 1.
5. **A renamed template (new hash) after a schema change upstream.** No stale template may survive in `schemas.json` or `db.json`, and `make sync-check` must report the change. Test in Task 2 (bundle rebuilt from the manifest only).

---

### Task 1: SQLite DDL parser

**Files:**
- Create: `scripts/lib/sqlite-schema.mjs`
- Test: `scripts/test/sqlite-schema.test.mjs`

**Interfaces:**
- Produces: `parseSchemaSql(sql: string) -> { sha256: string | null, items: string[], tables: Record<string, Table>, foreignKeys: ForeignKey[], indexes: Index[] }`, where
  - `Table = { columns: Column[], primaryKey: string[], strict: boolean, withoutRowid: boolean }`
  - `Column = { name: string, type: string, nullable: boolean, default: string | null }`
  - `ForeignKey = { from: string, columns: string[], to: string, toColumns: string[] }`
  - `Index = { name: string, table: string, columns: string[] }`

- [ ] **Step 1: Write the failing tests** in `scripts/test/sqlite-schema.test.mjs`, on inline SQL strings (not the synced files):
  - `parses the header`: `-- Schema SHA256: <64 hex>`, then `-- Matching sources (2):`, then `--   oval/debian-12` and `--   oval/alpine-3.24` give `sha256` equal to that hex and `items` `['oval/debian-12', 'oval/alpine-3.24']`, in file order. A file without the header gives `sha256: null` and `items: []`.
  - `column with CHECK containing commas and parentheses stays one column`: `cve_id TEXT PRIMARY KEY CHECK(cve_id GLOB 'CVE-[0-9][0-9][0-9][0-9]-*' AND substr(cve_id, 10) NOT GLOB '*[^0-9]*')` gives one column `{ name: 'cve_id', type: 'TEXT', nullable: false, default: null }` and `primaryKey: ['cve_id']`.
  - `a dash pair inside a string is not a comment`: a `CHECK(x != '--')` column parses, and the next column is still there.
  - `trailing line comment after a column is ignored`: `loaded_at TEXT NOT NULL, -- RFC 3339, UTC` gives column `loaded_at`, not nullable.
  - `table options`: `) STRICT, WITHOUT ROWID;` gives `strict: true, withoutRowid: true`; `) STRICT;` gives `withoutRowid: false`.
  - `composite primary key`: a `PRIMARY KEY(part, vendor, product, cve_id, seq)` table constraint gives that `primaryKey` array, and each of those columns has `nullable: false`.
  - `inline REFERENCES`: `cve_id TEXT NOT NULL REFERENCES record(cve_id)` in table `cpe_row` gives `{ from: 'cpe_row', columns: ['cve_id'], to: 'record', toColumns: ['cve_id'] }`.
  - `composite FOREIGN KEY`: `FOREIGN KEY(os_version, def_id) REFERENCES definition(os_version, def_id)` gives `columns` and `toColumns` `['os_version', 'def_id']`.
  - `DEFAULT`: `n INTEGER NOT NULL DEFAULT 0` gives `default: '0'`; a column without DEFAULT gives `null`.
  - `nullable`: a column without NOT NULL that is not in the primary key gives `nullable: true`.
  - `CREATE INDEX`: `CREATE INDEX cpe_title ON cpe(title);` gives `indexes: [{ name: 'cpe_title', table: 'cpe', columns: ['title'] }]`.
  - `unknown statement throws`: `CREATE VIEW v AS SELECT 1;` throws an Error whose message includes `CREATE VIEW`.
  - `real templates parse`: for each `scripts/test/fixtures/schemas/*.sql` (copy the four templates from `vulnfeed/schemas/templates/` at `origin/master` with `git -C ../vulnfeed show origin/master:<path>` when creating the fixtures), `parseSchemaSql` does not throw, and the table counts are cve 4 (`record`, `cpe_row`, `advisory`, `meta`), cpe 2, oval 5, msrc 3.
- [ ] **Step 2: Run** `node --test scripts/test/sqlite-schema.test.mjs`. Expected: FAIL, module not found.
- [ ] **Step 3: Implement `parseSchemaSql` in `scripts/lib/sqlite-schema.mjs`.** Scan characters, tracking single-quoted strings and parenthesis depth: a `--` outside a string starts a comment to the end of the line, and a `;` at depth 0 outside a string ends a statement. Read the header from the comment lines before the first statement. Split a CREATE TABLE body on commas at depth 1. A part starting with `PRIMARY KEY`, `FOREIGN KEY`, `CHECK`, `UNIQUE` or `CONSTRAINT` is a table constraint; anything else is a column (name, then type as the next word). Accept only `CREATE TABLE`, `CREATE INDEX` and `CREATE UNIQUE INDEX`. A column is not nullable when it has `NOT NULL` or is in the primary key.
- [ ] **Step 4: Run** `node --test scripts/test/sqlite-schema.test.mjs`. Expected: PASS.
- [ ] **Step 5: Commit**: `feat(erd): parse SQLite schema templates`.

### Task 2: Sync the schema templates

**Files:**
- Create: `scripts/lib/schemas.mjs`
- Modify: `scripts/sync-docs.mjs` (`dataGenerators`, new `renderSchemas`)
- Modify: `scripts/sync-manifest.json` (`data.schemas` only; the source changes come in Task 3)
- Test: `scripts/test/schemas.test.mjs`, `scripts/test/sync.test.mjs`

**Interfaces:**
- Produces:
  - `parseSchemaManifest(tsv: string) -> Array<{ item: string, sha256: string, template: string }>` in `scripts/lib/schemas.mjs`, sorted by `item`.
  - `src/data/schemas.json`: `{ "repo": "vulnfeed", "items": [{ "item", "sha256", "template" }], "templates": { "<template>": { "sql": "<text>", "mmd": "<text>" } } }`, with templates keyed in sorted order and holding only the templates the items name.
  - Manifest entry: `"schemas": { "repo": "vulnfeed", "manifest": "schemas/manifest.tsv", "templates": "schemas/templates", "out": "src/data/schemas.json" }`.
- Consumes: `readAt(ctx, repo, path)` in `sync-docs.mjs`.

- [ ] **Step 1: Write the failing tests** in `scripts/test/schemas.test.mjs`:
  - `skips the header row wherever it is`: a TSV with the `source\tsha256\ttemplate` row last gives no item named `source`.
  - `sorts by item`.
  - `rejects a row without three tab-separated fields`: the error names the line number.
  - `rejects a sha256 that is not 64 lowercase hex`: the error names the item.
  - `rejects an item listed twice`: the error names the item.
  - `ignores blank lines and a missing final newline`.
- [ ] **Step 2: Add to `scripts/test/sync.test.mjs`** a fixture repo with `schemas/manifest.tsv` (two items sharing template `t_aaaaaaaa`, one item on `t_bbbbbbbb`, header last) and the four template files, plus a manifest with `data.schemas`. Assert that `sync` writes `src/data/schemas.json` with three items, two templates and the exact file texts. Add a second case where a row names `t_missing`: `sync` rejects with a message containing `t_missing` and writes nothing. Add a third: `checkSync` reports `changed: src/data/schemas.json` after the fixture repo commits a manifest row whose template was renamed.
- [ ] **Step 3: Run** `node --test scripts/test/schemas.test.mjs scripts/test/sync.test.mjs`. Expected: the new tests FAIL.
- [ ] **Step 4: Implement** `parseSchemaManifest`, then `renderSchemas(ctx, cfg)` in `sync-docs.mjs`. It reads the manifest, reads `<templates>/<name>.sql` and `.mmd` for each distinct template, and wraps a read failure as `schemas: <item> names template <name>, but <path> is missing at <sha>`. Register it in `dataGenerators` like `sdk`, then add the `data.schemas` entry to `scripts/sync-manifest.json`.
- [ ] **Step 5: Run** `node --test scripts/test/schemas.test.mjs scripts/test/sync.test.mjs`. Expected: PASS.
- [ ] **Step 6: Commit**: `feat(sync): bundle vulnfeed's schema templates into src/data/schemas.json`.

### Task 3: Sync scope, pins and removed-spec citations

**Files:**
- Modify: `scripts/sync-manifest.json`, `astro.config.mjs`
- Modify (link-only and the minimum wording): `src/content/docs/index.mdx`, `src/content/docs/system/{client,charts,overview,contract,server}.md`, and every authored page with a pinned GitHub link
- Generated: `src/content/docs/reference/**`, `src/data/*`, `public/openapi/*`
- Create: `scripts/test/stale-terms.test.mjs`

**Interfaces:**
- Produces: `PENDING` in `scripts/test/stale-terms.test.mjs`, a `Set` of authored page paths relative to `src/content/docs`, still allowed to match `STALE = /postgres|pg_dump|psql|pgdata|initdb|search_path|fetch_meta|vulnfeed_(ingest|serve)\b|POSTGRES_PASSWORD|_PASSWORD\b|connection limit|read-only role/i`. Tasks 4 to 8 remove entries. Task 9 deletes the set.

- [ ] **Step 1: Write `scripts/test/stale-terms.test.mjs`.**
  - It walks the same targets as `copy-rules.test.mjs` plus `reference/`. For every file that matches `STALE` and is not in `PENDING`, it reports `file:line: term`.
  - A second test asserts that no `PENDING` entry is clean, so a finished page must be removed from the set.
  - Seed `PENDING` with every authored page that matches today.
  - Run `node --test scripts/test/stale-terms.test.mjs`. Expected: FAIL on the reference pages only (`reference/client/*`, `reference/charts/*`, `reference/server/diagrams/container.md`).
- [ ] **Step 2: Edit `scripts/sync-manifest.json`.**
  - Delete the `vulnfeed-client` and `vulnfeed-charts` entries under `sources`.
  - Change the vulnfeed diagrams `match` to `^(roadmap|source-status)\\.mmd$`.
  - Keep `data.provenance.repos` as is.
- [ ] **Step 3: In `astro.config.mjs`, delete the "Client design" and "Charts design" sidebar groups.**
- [ ] **Step 4: Run** `mise exec -- make sync`. Expected: `reference/client/`, `reference/charts/`, `container.md` and `ingest-flow.md` are gone, and provenance names the current `origin/master` of all four repos.
- [ ] **Step 5: Re-pin every authored GitHub link to the new SHAs.** For each repo, replace its old SHA from the previous `provenance.json` with the new one, across `src/content/docs` outside `reference/` and in `examples/` if any match. A path that no longer exists at the new SHA must not survive. Find each one with `git -C ../<repo> cat-file -e <sha>:<path>`, then fix it with the smallest change: the file's new path, the README, or removing the link. Do the same for any anchor that a changed README no longer has.
- [ ] **Step 6: Retarget the 19 citations** listed in the spec, section 4 (citations of the removed specs).
  - Each `/vulnfeed-docs/reference/client/…` or `/reference/charts/…` link becomes the repo's README at the pinned SHA, with a heading anchor where the README has a matching section.
  - Reword or drop a claim the README does not support. Never link a 2026-12-01 spec.
  - The "Further reading" lists in `system/client.md` and `system/charts.md` become the README link, plus at most one link to the repo's 2026-12-09 design spec at the pinned SHA.
  - In `system/server.md`, remove the line linking the container and ingest-flow diagrams.
  - In `system/overview.md`, drop the sentence saying the specs are synced into the Reference section.
  - Home `index.mdx`: the client "Key decisions" card links the client README's vendored SDK section. The charts card is replaced by "serve reads its data from an image", with a one-sentence summary from the charts README's "Data: the data image" section and a link to it.
- [ ] **Step 7: Run** `mise exec -- make test sync-check build`, then `mise exec -- make test-site`. Expected: PASS. Starlight's link validator and `links.test.mjs` find no link into `reference/client` or `reference/charts`, and the stale-terms test passes with `PENDING` still holding the authored pages.
- [ ] **Step 8: Commit**: `feat(sync): drop the PostgreSQL-era reference pages and re-pin to current master`.

### Task 4: Database section from the templates

**Files:**
- Modify: `scripts/erd.mjs` (input `src/data/schemas.json`, output `src/data/db.json`)
- Modify: `src/lib/erd.mjs`, `src/components/vulnfeed/Erd.astro`
- Modify: `src/content/docs/server/database/{index,cve,cpe,oval,msrc,meta}.mdx`
- Delete: `scripts/lib/pgdump.mjs`, `scripts/test/pgdump.test.mjs`, `data/vulnfeed-db-schema.sql`, `data/README.md`
- Modify: `scripts/test/erd-lib.test.mjs`, `README.md`, `CLAUDE.md`
- Create: `scripts/test/erd-build.test.mjs`

**Interfaces:**
- Consumes: `parseSchemaSql` (Task 1) and `src/data/schemas.json` (Task 2). Task 3's sync already wrote `schemas.json`.
- Produces:
  - `buildDb(bundle) -> Db` in `scripts/lib/db.mjs` (create), where `Db = { source: 'src/data/schemas.json', schemas: { cve|cpe|oval|msrc: { template, sha256, items: string[], mermaid: string, tables, foreignKeys, indexes }, meta: { mermaid, tables: { meta: Table } } } }`. The source key is the template name's first underscore-separated word. `mermaid` is the template's `.mmd` text unchanged. `meta.mermaid` is `erDiagram` plus the `meta { ... }` block cut from any template's `.mmd`.
  - `buildDb` throws, naming the template, when a template's parsed `sha256` differs from its manifest rows, when its parsed `items` differ from the manifest's items for it, when two templates map to one source, or when the `meta` tables differ between templates.
  - `src/lib/erd.mjs` exports `db` and `tablesFor(data, schema)` (sorted names; throws on an unknown schema). `CVE_GROUPS`, `groupOf`, `shortType`, `directionOf` and `erDiagram` are removed.
  - `<Erd schema="cve|cpe|oval|msrc|meta" />` renders `db.schemas[schema].mermaid` in the existing `<pre class="mermaid">`, then the existing `<details>` column tables. There is no `group` prop.

- [ ] **Step 1: Write the failing tests** in `scripts/test/erd-build.test.mjs`, using a small in-memory bundle:
  - `builds one schema per source with its items`.
  - `throws when a header hash disagrees with the manifest`: the message names the template.
  - `throws when a header's items disagree with the manifest`.
  - `throws when meta differs between templates`.
  - `meta.mermaid holds only the meta entity`: starts with `erDiagram`, contains `meta {`, and contains no other entity.
  - `the committed db.json matches a fresh build`: a parse of `src/data/schemas.json` deep-equals `src/data/db.json`.

  Rewrite `scripts/test/erd-lib.test.mjs` for the new `tablesFor`: cve gives `['advisory', 'cpe_row', 'meta', 'record']`, and an unknown schema throws.
- [ ] **Step 2: Run** `node --test scripts/test/erd-build.test.mjs scripts/test/erd-lib.test.mjs`. Expected: FAIL.
- [ ] **Step 3: Implement** `buildDb`, point `scripts/erd.mjs` at it (keep `--check`), simplify `src/lib/erd.mjs` and `Erd.astro`, and delete the PostgreSQL parser and its test. Then run `mise exec -- make erd`.
- [ ] **Step 4: Remove the six Database pages from `PENDING` (Task 3), then rewrite them** from the spec, section 2 (Database). Every `<Erd>` loses its `group` prop; `cve.mdx` keeps one `<Erd schema="cve" />`. Each source page names its tables and what they hold, and lists the items that share the file layout from `db.schemas.<s>.items`. Write the item names into the prose; don't render the list. The overview's table counts come from `db.json`: cve 4, cpe 2, oval 5 and msrc 3, each counting the shared `meta`. Say that once, rather than calling it 14 distinct tables. The overview links `schemas/` at the pinned vulnfeed commit. The meta page covers the `meta` row and `status/<source>.json`. Keep each page's frontmatter `sidebar.order`, and rewrite its `title` and `description`.
- [ ] **Step 5: Update** `README.md` (the `data/` bullet and the checklist line about `data/vulnfeed-db-schema.sql`) and `CLAUDE.md` (the `make erd` line, plus the `data/` mention in "What this repo is"). Both now say `make erd` builds `db.json` from the synced `src/data/schemas.json`.
- [ ] **Step 6: Run** `mise exec -- make test erd-check build`. Expected: PASS.
- [ ] **Step 7: Commit**: `feat(erd): Database pages from vulnfeed's SQLite schema templates`. Include `src/data/db.json`.

### Task 5: Home, System overview and System server

**Files:** `src/content/docs/index.mdx`, `src/content/docs/system/overview.md`, `src/content/docs/system/server.md`, `scripts/test/stale-terms.test.mjs`

- [ ] **Step 1: Remove these three pages from `PENDING`.** Run `node --test scripts/test/stale-terms.test.mjs`. Expected: FAIL, listing their lines.
- [ ] **Step 2: Rewrite the PostgreSQL content**, using the spec's section 3 entries for Home and System / overview, server, and its upstream facts.
  - Mermaid: `ingest --> files[("SQLite files<br/>storage.dir")] --> serve`.
  - The stack chips swap `PostgreSQL 18` for `SQLite`.
  - Status pills: `Server v0.1.2 released`, and `Five SDKs at 0.1.0 (API 0.1.1)` or the voice-checked equivalent.
  - The ADR-002 card becomes "SQLite files the server owns", linking `docs/superpowers/specs/2026-12-04-owned-sqlite-storage-design.md` at the pinned vulnfeed SHA. The summary is one sentence about atomic per-item files that serve reads with no database server.
  - The server decision section's heading becomes "One SQLite file per item", with why and cost as the spec lists. The pool and connection-limit paragraph goes.
- [ ] **Step 3: Run** `mise exec -- make test build`. Expected: PASS.
- [ ] **Step 4: Commit**: `docs: home and system pages describe the SQLite storage`.

### Task 6: System charts, client, contract and sdk

**Files:** `src/content/docs/system/{charts,client,contract,sdk}.md`, `scripts/test/stale-terms.test.mjs`

- [ ] **Step 1: Remove these four pages from `PENDING`.** Run the stale-terms test. Expected: FAIL.
- [ ] **Step 2: Rewrite per the spec's section 3 and upstream facts.**
  - **Charts:** the three decisions become the data-image decisions: an image volume, a new tag per data release with staleness at 18 days, and a rollout with `maxUnavailable: 0` and `progressDeadlineSeconds` 1800. Keep the two-charts-with-Tilt decision, minus the role-file copies and `sync-check`. The diagram is `serve --> data[("data image<br/>read-only")]`.
  - **Client:** the compose paragraph and diagram. The load paragraph becomes `make -C ../vulnfeed export`, with the six scoped loads as the minimum.
  - **Contract:** chain item 5 becomes the 0.1.2 images referenced by tag until published. The pin is v0.1.1 for the SDK and client.
  - **SDK:** integration tests on SQLite snapshots, linking SDK `docs/adr/0022-sqlite-data-directory-snapshots.md` at the pinned SHA. Requirements are in `docs/requirements/`.
- [ ] **Step 3: Run** `mise exec -- make test build`. Expected: PASS.
- [ ] **Step 4: Commit**: `docs: system pages for the data image, export and snapshots`.

### Task 7: Getting started

**Files:** `src/content/docs/getting-started/{server,client,full-stack}.md`, `scripts/test/stale-terms.test.mjs`

- [ ] **Step 1: Remove these three pages from `PENDING`.** Run the stale-terms test. Expected: FAIL.
- [ ] **Step 2: Rewrite each page against its repo README at the pinned SHA**, keeping the numbered-step layout and the sanity-check lines.
  - **Server:** the steps are build and start, load the two small items, query, stop. Drop the passwords section and its troubleshooting item. Add one paragraph on `make export` and `VULNFEED_DATA`. The full CVE ingest takes about 8 minutes.
  - **Client:** the steps are export (or the six scoped loads), set `VULNFEED_DATA` to an absolute path, then `podman compose up --build -d`. Keep the warning against loading through the stack's own `ingest` service. Linux needs a host `bin/vulnfeed ingest`.
  - **Full stack:**
    - prerequisites: the two `localhost/vulnfeed*:0.1.2` images built in the vulnfeed checkout with the two `podman build` commands from the charts README (not `make image`), about 25 GB free on the Podman machine and about 12 GB in the host temp directory;
    - no load step;
    - the `vulnfeed-images` Tilt step and its first-load time of about two minutes;
    - Kubernetes 1.36 image volumes.
  - Every command block is copied from the README at the pinned SHA, not paraphrased.
- [ ] **Step 3: Run** `mise exec -- make test build`. Expected: PASS.
- [ ] **Step 4: Commit**: `docs: getting started without a database`.

### Task 8: Server config, feeds and the meta route

**Files:** `src/content/docs/server/{config,feeds}.mdx`, `src/content/docs/server/routes/meta.mdx`, `scripts/test/stale-terms.test.mjs`

- [ ] **Step 1: Remove these pages, and any other authored page left in `PENDING`, from the set.** Run the stale-terms test. Expected: FAIL.
- [ ] **Step 2: Rewrite.**
  - **Config:** compose sets `storage.dir` and the listen address. `deploy/.env` holds only optional settings, with no passwords or connection strings. Mention `VULNFEED_DATA` once. The generated config table updates through the sync.
  - **Feeds:** `ingest` is the only writer, and `serve` opens the files read-only. Say JVN is off by default where JVN is listed.
  - **Meta route:** `ready` follows the new `/readyz` description in `api.json`.
- [ ] **Step 3: Run** `mise exec -- make test build`. Expected: PASS.
- [ ] **Step 4: Commit**: `docs: server pages for storage.dir and the new readiness rule`.

### Task 9: Lock the guard and verify

**Files:** `scripts/test/stale-terms.test.mjs`

- [ ] **Step 1: Delete `PENDING` and the second test**, so the guard has no allowlist. Run `node --test scripts/test/stale-terms.test.mjs`. Expected: PASS.
- [ ] **Step 2: Run the full gate**: `mise exec -- make sync-check erd-check test build test-site lint`. Expected: every target passes. Record the output for the hand-off.
- [ ] **Step 3: Run the broader sweep** from the spec: `rg -n -i 'postgres|pg_|password|schema-per|search_path|fetch_meta|role' src/content/docs README.md CLAUDE.md`. Expected: no hits about PostgreSQL. Review each remaining `role` or `password` hit by hand. ARIA `role=` and unrelated uses are fine.
- [ ] **Step 4: Preview the Database pages and the home page** with `mise exec -- make preview`. Check that each Mermaid diagram renders, both in the light and the dark theme.
- [ ] **Step 5: Commit**: `test: no PostgreSQL terms anywhere on the site`.
