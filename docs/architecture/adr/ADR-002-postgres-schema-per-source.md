# ADR-002: PostgreSQL, one schema per source

- Status: Accepted (mechanism pending spike S1)
- Date: 2026-11-24
- Requirement IDs: CON-002, NFR-004, FR-013, NFR-003
- Supersedes: none

## Context

The upstream table names collide [explicit, from code]: all three dictionaries define `FetchMeta` (table `fetch_meta`), and go-cve and goval both define `Reference` (table `references`). The service is hosted locally by individuals [explicit].

## Decision drivers

- Leave upstream migrations untouched.
- Avoid table collisions.
- Keep the local setup to one command.

## Options considered

1. SQLite, one file per source (no container; writes block reads during a refresh).
2. PostgreSQL, one schema per source.
3. Make the database type configurable (largest test matrix).

## Decision and rationale

Option 2, chosen explicitly in review. Each source opens its own connection with `search_path=<schema>` in the DSN: `cve`, `cpe`, `oval`, `msrc`. Compose ships PostgreSQL. `serve` uses a read-only role; `ingest` uses a role that can migrate and write.

## Consequences

- Positive: no collisions; concurrent reads during ingest; one server to back up if wanted.
- Negative: users need Docker or a local Postgres; three upstream connection pools plus the service's own.
- New risks: if `search_path` doesn't isolate upstream `AutoMigrate`, tables collide.

## Validation and reversal trigger

- Spike S1 (TEST-001).
- If it fails, fall back to one database per source on the same server, and supersede this ADR.
