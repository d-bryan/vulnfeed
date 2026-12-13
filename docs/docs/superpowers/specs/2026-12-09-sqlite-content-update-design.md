# SQLite content update: design

- Date: 2026-12-09. Status: draft, for the owner's approval.
- Scope: content only. Layout, styling, components' look and the sidebar's shape stay as they are, except where a section exists only to hold removed material.

## Intent

`vulnfeed` replaced PostgreSQL with SQLite files it owns, and the three downstream repos followed. The site still describes the PostgreSQL system. Bring every authored page, the generated data behind it and the repo's own docs in line with the current design, so a hiring manager or engineer reading the site sees the system as it is today.

## Goals

1. No page on the site mentions PostgreSQL, its roles, passwords, schemas, `pg_dump`, connection pools or upgrade paths from it. The site describes the current design only, with no "we moved from" framing.
2. Every fact on the site matches the four repos at their current `origin/master`, and the provenance pins move to those commits.
3. The Database section is generated from the schema dumps the owner published in `vulnfeed/schemas/`, so its tables and diagrams match the real files.

## Non-goals

- Visual or layout changes, new components, new sections.
- Editing the four sibling repos. Their historical documents (ADR-002, `container.mmd`, `ingest-flow.mmd`, the archived specs) stay as the owner keeps them; the owner will remove them later.
- Explaining the migration or comparing PostgreSQL with SQLite.

## Anti-goals

The work fails, even if the site builds, if:
- a full ADR or design spec is copied into the site (summaries of a few sentences, plus a link to the file on GitHub at the pinned commit, are the limit);
- any synced or authored page still shows PostgreSQL;
- a generated file (`src/content/docs/reference/`, `src/data/`, `public/openapi/`) is edited by hand.

## What changed upstream (the facts the pages need)

**vulnfeed** (`origin/master` `bb5683e`; tags `v0.1.1`, the API contract, and `v0.1.2`, which adds the data image and leaves the API at `info.version` 0.1.1):
- Each item (a CVE or CPE feed, an OVAL release, MSRC) is one SQLite file under `storage.dir` (default `./data`, `/var/lib/vulnfeed` in compose). A `CURRENT` file names the live generation; a load writes a new generation and swaps it whole, so a reader never sees half a load. A failed item keeps its previous data and is flagged.
- vulnfeed defines the tables itself (sqlc reads `internal/source/<source>/sql/`). The vulsio dictionaries still fetch and parse; their database packages are no longer used. Tables are `STRICT`, with `CHECK` constraints and real foreign keys.
- Status is one JSON file per source under `<storage.dir>/status/`. Every data file carries a one-row `meta` table (module, item, schema version, code version, upstream version and revision, generation, load time, record count).
- `serve` opens the files read-only and immutable and needs no database server. `ingest` is the only writer, with a per-source file lock.
- Compose needs no passwords and no `.env`. `VULNFEED_DATA` optionally binds a host directory in place of the `vfdata` volume. `make export` ingests into a host directory (`data/`). A full CVE ingest takes about 8 minutes (476 s, measured 2026-12-05).
- Settings: `storage.dir` is new; the `database.*` settings are gone. `/readyz` is 200 when `storage.dir` is readable and every enabled item's data is in a schema this build reads.
- `vulnfeed/schemas/`: four schema templates (`.sql` and `.mmd`) and `manifest.tsv`, mapping 28 items to the template whose schema SHA-256 they share. JVN items are absent because JVN is off by default.

**vulnfeed-charts** (chart 0.2.0, app 0.1.2): no PostgreSQL, ingest Jobs, CronJob, claim or passwords. `serve` reads a data image (`localhost/vulnfeed-data:0.1.2`) mounted read-only as a Kubernetes image volume (Kubernetes 1.36 or later, a runtime that supports image volumes). New data is a new image tag; `stale_after` is 18 days against a 14-day publishing cadence. Images are referenced by tag until published. Tilt loads both images into kind with `scripts/load-images.sh`; `--from-source` builds serve from the checkout. Needs about 25 GB free on the Podman machine and about 12 GB in the host temp directory while loading.

**vulnfeed-client**: runs against vulnfeed v0.1.1 or later. Setup is `make -C ../vulnfeed export` (or the six scoped `SYNC=` loads), then `VULNFEED_DATA` set to that directory as an absolute path, then `podman compose up --build -d`. No database container; the stack has no data volume of its own. Verified with Podman on macOS; Linux needs a host `bin/vulnfeed ingest`. The vendored SDK is still `d-bryan-vulnfeed-sdk-fetch-0.1.0.tgz`, generated from v0.1.1.

**vulnfeed-sdk** (tag `v0.1.1`): pinned to vulnfeed `v0.1.1`; the five SDKs are version 0.1.0 against API 0.1.1. Integration tests run serve on read-only SQLite snapshots (`test/fixtures/data/full/` and `partial/`), built by the pinned ingest image or copied from an export (ADR-0022). Requirements moved from OpenSpec to `docs/requirements/`.

## Approaches

**Database pages**
- **A. Sync the owner's `schemas/` and parse SQLite DDL (chosen by the owner).** The sync copies `schemas/manifest.tsv` and `schemas/templates/*` from vulnfeed's `origin/master` into this repo, pinned like the OpenAPI files. A new SQLite DDL parser builds `db.json`. Generated, provenance-pinned, no hand copy.
- B. Hand-take a SQLite schema dump into `data/`, as today's PostgreSQL dump was. Rejected: a hand copy falls behind the server.
- C. Sync the server's `internal/source/*/sql/schema.sql` directly. Rejected once the owner published `schemas/`, which also carries the `meta` table, the item mapping and the hashes.

**Reference specs**: the owner chose to remove the synced design specs and not sync the new ones. Three are synced today: the client and charts designs (PostgreSQL-era) and the client's `2026-12-01-ci-staging-flow-design.md` (no PostgreSQL). All three go, so no half-empty "Client design" group is left. New decisions are summarised on the System pages and linked on GitHub.

**Citations of the removed specs** (19 internal links: `system/client.md` 9, `system/charts.md` 5, `system/overview.md` 2, `system/contract.md` 1, `index.mdx` 2). Options were: retarget to the repos' READMEs; link the old specs on GitHub (they show PostgreSQL and 404 once the owner removes them); link the new 2026-12-09 specs (they cover only the migration); drop the links. **The owner chose the READMEs.**

**Synced server diagrams**: `container.mmd` and `ingest-flow.mmd` still show PostgreSQL in vulnfeed. The owner keeps them there as history. My call: the sync stops copying those two, so the site shows only `roadmap` and `source-status` until vulnfeed redraws them. Adding them back is one manifest line.

## Design

### 1. Sync and generated data

- `scripts/sync-manifest.json`:
  - drop the `vulnfeed-client` and `vulnfeed-charts` `sources` entries, and delete `src/content/docs/reference/client/` and `reference/charts/` through the sync (not by hand);
  - restrict the vulnfeed diagrams source to `roadmap.mmd` and `source-status.mmd`;
  - add copies for `schemas/manifest.tsv` and the four template pairs into a generated location (builder's choice, for example `src/data/schemas/`), listed in the manifest like the other copies.
- `astro.config.mjs`: remove the "Client design" and "Charts design" sidebar groups. "Server diagrams" stays.
- Run `make sync`; provenance moves to each repo's current `origin/master`. The operation check (server vs SDK) must still pass; the API is unchanged.

### 2. Database section

- Replace `scripts/lib/pgdump.mjs` with a SQLite DDL parser that reads the synced templates and produces `db.json`: per source, its tables with columns (name, type, nullable, default), primary key, foreign keys, and the items that share the template (from `manifest.tsv`). Remove the PostgreSQL fields (`postgres`, `owner`, `usage`).
- `make erd-check` also fails when a template's `-- Schema SHA256:` header and the manifest disagree, or when an item in the manifest names a missing template.
- Diagrams: render the owner's `.mmd` file for each source as is, in the same `<pre class="mermaid">` well. The `<details>` column tables under it stay, built from `db.json`. Remove the CVE grouping (`CVE_GROUPS`, the `group` prop): the cve schema is three tables and gets one diagram.
- `data/vulnfeed-db-schema.sql` and `data/README.md` go; `data/` is removed if empty. Update the README and CLAUDE.md lines that describe them.
- Pages, same five, same order:
  - **Overview**: one SQLite file per item under `storage.dir`, published whole by generation; 28 items share 4 schemas (a table of source, tables, items); STRICT tables, CHECK constraints, real foreign keys; ingest is the only writer, serve opens read-only and immutable. Drop the roles, grants, connection limit, dashed-lines section and the `pg_dump` provenance; say instead where the templates come from (`vulnfeed/schemas/`, linked at the pinned commit).
  - **cve, cpe, oval, msrc**: what each table holds, which items share the file layout, one diagram.
  - **meta**: the `meta` row every file carries and the `status/<source>.json` files behind `GET /v1/sources`. The page keeps its slug.

### 3. Authored pages

Every page below loses its PostgreSQL content and gains the current facts above. Wording follows the site's copy rules (dylan-blog-voice; first person; no dashes or `%` in prose).

- **Home (`index.mdx`)**: hero subtitle, both flow diagrams and the data-path line say SQLite files under `storage.dir`; status pills name the server release and SDK version as they are now; the stack chips drop PostgreSQL 18 for SQLite; the ADR-002 decision card is replaced by a card for "SQLite files the server owns", linking `docs/superpowers/specs/2026-12-04-owned-sqlite-storage-design.md` at the pinned commit (vulnfeed has no SQLite ADR yet; when one lands, link it instead).
- **System / overview, server**: diagram and prose; the server's "one schema per source" decision becomes "one SQLite file per item", with its why (atomic per-item publish, no server or roles for serve, the schema is vulnfeed's own) and its cost (each item a file; new data needs an ingest or a new data image). Absolute figures from the spike may be quoted; no PostgreSQL comparison.
- **System / charts**: the three PostgreSQL-era decisions (no-wait load, refresh CronJob, growable claim) are replaced by the data-image decisions: data as an image volume, new data as a new tag with staleness at 18 days, rollout with `maxUnavailable: 0` and a long progress deadline. Drop the role-file copies and `sync-check`.
- **System / client**: diagram and the compose paragraph (no database, `VULNFEED_DATA`, read-only export).
- **System / contract**: the pin chain is v0.1.1 for the contract (SDK and client), with the server images at 0.1.2 adding the data image and no API change; chart images are pinned by tag, not digest, until published.
- **System / sdk**: integration tests on SQLite snapshots (ADR-0022, linked); requirements in `docs/requirements/`.
- **Getting started / server**: drop the passwords step; build and start, load, query, stop. Mention `make export` and `VULNFEED_DATA` briefly. Troubleshooting drops the password item.
- **Getting started / client**: the export flow and `VULNFEED_DATA` replace the passwords and in-stack ingest.
- **Getting started / full stack**: prerequisites (the two local 0.1.2 images, disk space), no load step, the image-loading step.
- **Server / config**: `storage.dir` and `VULNFEED_DATA`; compose sets `storage.dir` and the listen address; no passwords or connection strings in `deploy/.env`. The config table is generated from the synced `config.yaml`, so it updates through the sync.
- **Server / feeds**: "writes to the database" and "read-only role" become the file wording; JVN off by default stays accurate.
- **Server / routes / meta**: the `ready` description follows the new `/readyz` text.
- Any other page the copy-rules or a final `rg -i 'postgres|pg_|role|password|schema-per|fetch_meta|search_path'` sweep turns up.

### 4. Citations of the removed specs

- Each link to `reference/client/…` or `reference/charts/…` is retargeted to that repo's `README.md` on GitHub at the pinned commit (`https://github.com/d-bryan/<repo>/blob/<sha>/README.md`, with a heading anchor where the README has a matching section). The provenance-pins test keeps the SHAs current.
- When a claim is not in the README (for example a rejected alternative that only the old spec recorded), my call: reword the claim to what the README supports, or drop the sentence. Never link the old 2026-12-01 specs.
- Where a page summarises a SQLite-era decision that the README does not explain (the data image, the export flow), it may link the new 2026-12-09 spec on GitHub as a single link, never copied in.
- `system/overview.md` drops its sentence saying the specs "are synced into the Reference section".
- Home "Key decisions": the client card ("The client vendors the SDK as a tarball") stays, linked to the client README's section on the vendored SDK. The charts card ("kind and Tilt locally, CI that never needs a cluster") becomes the data-image decision ("serve reads its data from an image"), linked to the charts README's "Data: the data image" section. This is my call: the data image is the charts repo's defining decision now.
- `make test-site` (internal link check) must pass with no link into `reference/client/` or `reference/charts/`.

### 5. Repo docs

`README.md`, `CLAUDE.md` and `data/README.md` (removed) describe the new Database inputs. No other repo-doc changes.

## Constraints

- Sibling repos are read-only; everything comes from `origin/master` through `git show`.
- Exact dependency pins; no new dependencies are expected (the parser is plain JS).
- Behaviour changes ship with tests: the SQLite parser (tables, composite keys, foreign keys, CHECK clauses with commas and parentheses, comments, `WITHOUT ROWID`, an unparseable statement), the manifest hash check, and the sync manifest changes. `pgdump.test.mjs` goes with the parser it tests.
- Before finishing: `make sync-check`, `make erd-check`, `make test`, `make build`, `make test-site`, `make lint`, and the Postgres sweep returns nothing.

## Calls made without the owner (check these)

- The sync stops copying `container.mmd` and `ingest-flow.mmd` (PostgreSQL in vulnfeed); one manifest line restores each once redrawn.
- The home ADR-002 card links the `owned-sqlite-storage` design spec until vulnfeed has a SQLite ADR.
- The charts home card becomes the data-image decision.
- The meta page draws the `meta` table from any template (it is the same in all four) and says every file carries it.
- The Default column of the column tables stays, showing "none"; the templates define no defaults.
- The template files are hash-named, and the sync does not prune old data outputs. So the schemas copy step must clear its destination folder before copying, and `make sync-check` must flag a leftover file, so a renamed template never lingers.

## Left to the builder

- Where the synced schema files live under `src/data/` and the exact `db.json` shape, as long as the Erd component's column tables keep their look.
- Page wording, within the copy rules and the facts above.
- Whether the full-stack and client pages list the six scoped loads or point at `make export` alone (the client README lists both).
