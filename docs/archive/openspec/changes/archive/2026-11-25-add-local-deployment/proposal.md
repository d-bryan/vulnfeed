# Proposal

## Why

The phase 0 gate in `docs/architecture/08-IMPLEMENTATION-ROADMAP.md` still needs "compose with Postgres". `add-service-foundation` delivered the binary, the API and CI without a database. Spikes S1 and S4 proved the database design: one schema per source through `search_path`, a read-only `serve` role and a migrating `ingest` role, with grants that need no per-schema admin step. This change turns those results into code and a one-command local deployment, so every module change starts with a working database.

## What Changes

- Add `deploy/compose.yaml` and a `Dockerfile` (NFR-004):
  - PostgreSQL 18.7 pinned by digest (S1 decision D3).
  - The `vulnfeed` image pinned by digest at every stage.
  - Compose publishes the API on a configurable host address that defaults to `127.0.0.1` (ADR-008).
  - Inside the container, compose sets `server.listen` to `0.0.0.0:8080`.
  - PostgreSQL is not published to the host.
- Add a first-run init script that creates the `vulnfeed_ingest` and `vulnfeed_serve` roles (the admin step of the S4 recipe), and document the same SQL for users with their own PostgreSQL.
- Add database settings to `internal/config`: one connection string for each role, and the name of the `serve` role that `ingest` grants read access to.
- Add `internal/db`:
  - connections through pgx, and the per-source DSN with `search_path=<schema>` (ADR-002);
  - the idempotent bootstrap that `ingest` runs before loading any source: default privileges for the `serve` role, `CREATE SCHEMA IF NOT EXISTS` for `cve`, `cpe`, `oval`, `msrc` and the status schema, and grants on existing objects (S1 consequence 1, S4 new fact 1).
- `serve` opens its read-only connection at startup without requiring the database to be up, and adds `GET /readyz` (`ready`, tag `meta`). It returns 200 when the database answers and 503 problem+json when it does not. This is the database half of FR-013; the schema-version half stays in phase 4.
- Integration tests against PostgreSQL through testcontainers (Podman locally, Docker in CI): bootstrap idempotence, schema isolation, the read-only role refusing writes, and readiness.
- An end-to-end script for TEST-018 that brings compose up and checks that the API answers on loopback and is refused on the host's network address. It runs locally and in a CI job.
- Close the three test gaps from the `add-service-foundation` verification report:
  - the address `serve` actually binds by default;
  - a real SIGTERM to the built binary;
  - `--config` with a missing file, through the CLI.

## Capabilities

### New Capabilities

- `database-setup`: how `vulnfeed` connects to PostgreSQL and prepares it: the two roles, one schema per source selected by `search_path`, the idempotent bootstrap with its grants, and `serve`'s read-only connection.
- `local-deployment`: the container image and the compose deployment: what is published and where, how secrets are supplied, and the first-run role setup.

### Modified Capabilities

- `service-config`: adds the database settings (ingest and serve connection strings, serve role name), with their defaults, environment names and validation.
- `service-health`: adds the readiness endpoint `/readyz` for database reachability.

## Impact

- **Design IDs implemented or touched:** NFR-004 (compose), NFR-005 (read-only role, loopback publish), CON-002 (PostgreSQL 18, schemas), ADR-002 (schema per source, roles, status schema), ADR-008 (configurable publish address), FR-013 (readiness: database half), TEST-001 and TEST-004 role recipe (implemented), TEST-018 (end to end), TEST-017 (partly: compose comes up and serves; no ingest yet).
- **Roadmap:** phase 0. It completes the gate item "compose with Postgres". The other open gate item is the first CI run on `master`.
- **OpenAPI output:** yes, additive. `GET /readyz` (`ready`, tag `meta`) with a new `ReadyStatus` schema. Nothing breaks. `info.version` stays `0.1.0` until the v0.1.0 tag (`add-service-foundation` design D6).
- **Code:** new `internal/db/`, `deploy/` (compose, init script, `.env.example`), `Dockerfile`, `.dockerignore`. Changes to `internal/config`, `internal/api` (readiness registration), `cmd/vulnfeed` (serve connection, ingest bootstrap hook), `Makefile`, `.github/workflows/ci.yml` (integration and end-to-end jobs), and the regenerated `api/`.
- **Dependencies:** `github.com/jackc/pgx/v5`, and `github.com/testcontainers/testcontainers-go` with its postgres module (tests only). No vulsio module is imported yet (design D1).

### Out of scope

- Setting the upstream globals (viper keys, `config.Revision`) and importing the vulsio modules: `add-ingest-framework` and the source modules (design D1).
- The status table itself, advisory locks, skip-and-flag and `/v1/sources`: `add-ingest-framework`.
- The `/readyz` schema-version check against each upstream's `LatestSchemaVersion`: phase 4.
- TLS to PostgreSQL, connection poolers, and hosted or multi-user deployment (OOS-006).
- Authentication (OOS-002).
