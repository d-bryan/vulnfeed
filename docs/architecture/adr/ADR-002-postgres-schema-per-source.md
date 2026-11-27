# ADR-002: PostgreSQL, one schema per source

- Status: Accepted; mechanism validated by spike S1 (2026-11-24)
- Date: 2026-11-24
- Requirement IDs: CON-002, NFR-004, FR-013, NFR-003
- Supersedes: none

## Context

The upstream table names collide [explicit, from code]: all three dictionaries define `FetchMeta` (table `fetch_meta`). The service is hosted locally by individuals [explicit].

Correction from spike S1: this context originally also said that go-cve and goval both create a `references` table. At go-cve v0.16.2, `models.Reference` is only an embedded struct, so only goval creates `references`. At the pinned versions, `fetch_meta` is the only collision, and it alone forces this decision.

## Decision drivers

- Leave upstream migrations untouched.
- Avoid table collisions.
- Keep the local setup to one command.

## Options considered

1. SQLite, one file per source (no container; writes block reads during a refresh).
2. PostgreSQL, one schema per source.
3. Make the database type configurable (largest test matrix).

## Decision and rationale

Option 2, chosen explicitly in review. Each source opens its own connection with `search_path=<schema>` in the DSN: `cve`, `cpe`, `oval`, `msrc`. The service's own status table lives in a dedicated schema too (`meta`, never `public`; spike S1 decision D1, named in `add-local-deployment`). Compose ships PostgreSQL 18, pinned at 18.7 by digest (S1 decision D3). `serve` uses a read-only role; `ingest` uses a role that can migrate and write. The role recipe is in `06-ARCHITECTURE.md`.

## Consequences

- Positive: no collisions; concurrent reads during ingest; one server to back up if wanted.
- Negative: users need Docker or a local Postgres; three upstream connection pools plus the service's own.
- *Note, 2026-11-27 (`bound-serve-database-access` D4, D5, D8):* those pools are now bounded. At most 8 upstream driver calls run at once per store, which caps each gorm pool at 8, and every `serve` pgx pool is capped at 4, so `serve` holds at most 44 connections, under the serve role's `CONNECTION LIMIT 50` (`06-ARCHITECTURE.md`, "Serve's connection bounds"). The decision is unchanged.
- `ingest` must run `CREATE SCHEMA IF NOT EXISTS <schema>` with its own role before `NewDB`, for every upstream schema and the status schema. Without the schema, every upstream migration fails with SQLSTATE 3F000; the failure is safe, but `ingest` can't proceed.
- Nothing may live in `public` before `cve` and `cpe` have migrated. Their V1 probes count any `public` table as a v1 database, and `NewDB` then refuses with a misleading "SchemaVersion is incompatible" error. The dedicated status schema keeps `public` empty by construction.
- Retired risk: "`search_path` might not isolate upstream `AutoMigrate`". Spike S1 showed it does.

## Validation and reversal trigger

- Spike S1 (TEST-001): **passed 2026-11-24** (`spikes/s1/RESULT.md`). Each schema matched its upstream's solo baseline, also with concurrent migrations; no shared `fetch_meta`. The reversal trigger did not fire.
- Had it failed, the fallback was one database per source on the same server, superseding this ADR.
