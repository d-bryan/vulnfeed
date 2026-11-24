# ADR-001: Embed upstream as libraries in one binary

- Status: Accepted
- Date: 2026-11-24
- Requirement IDs: CON-003, FR-010, FR-012, NFR-004, CON-001, CON-007
- Supersedes: none

## Context

There are four upstream projects [explicit, from code]:
- go-cve-dictionary, go-cpe-dictionary and goval-dictionary are Apache-2.0 and pre-1.0, and each exposes a public `db.DB` interface.
- windows-vuln-feed (MIT) publishes only two gzipped JSON files.

Part of goval's fetch logic lives in unexported cobra commands (`commands/fetch-*.go`); for example, Oracle's filter by release. The upstream packages also read global viper keys (`batch-size`, `log-json`, `debug-sql`).

## Decision drivers

- Keep upstream's API out of our contract (NFR-001).
- Run with one command locally (NFR-004).
- Use the same upstream version to write and to read.

## Options considered

1. A modular monolith embedding the upstream fetchers and `db` packages (the simplest feasible baseline).
2. Upstream CLIs build the databases; our API only reads them.
3. Proxy the three upstream echo servers.
4. One microservice per source.

## Decision and rationale

Option 1. One binary with `serve`, `ingest` and `spec`. It was chosen explicitly in review. It is the only option that passes CON-003 and keeps writer and reader on one pinned version. See `05-ARCHITECTURE-EVALUATION.md`.

## Consequences

- Positive: one deployable; versions can't drift; upstream fixes in `fetcher/` and `db/` arrive with version bumps.
- Negative: goval's command glue has to be ported per distro; the global viper keys are set only in `ingest`; `serve` must skip `MigrateDB()`.
- New risks: the copied glue drifts from upstream fixes in `commands/`.

## Validation and reversal trigger

- Golden tests for each ported glue path against sample feed files (TEST-009).
- On each bump PR, diff upstream `commands/fetch-*.go`.
- Revisit if the copied glue grows larger than the rest of the service, or if upstream makes the glue unusable as a library.
