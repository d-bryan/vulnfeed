# Proposal

## Why

`serve` places no bound on how it uses PostgreSQL ([full code review](../../../docs/reviews/2026-11-26-full-code-review.md), CR-003):
- It holds three upstream gorm pools with no open-connection limit, plus five pgxpools.
- A CVE batch or by-CPE page fans out eight reads at a time.
- No DSN sets `connect_timeout`, and no role has a `statement_timeout`.
- Each store opens upstream's driver while holding its mutex, without a context.

About 13 concurrent batch requests can exhaust PostgreSQL's 100 connections. Clients then get 500s, and a concurrent `ingest` cannot connect, so its feeds are flagged `unavailable`. A black-holed database host stalls every request of a module for minutes. `add-cve-module` accepted the pool risk for one source; there are now three gorm pools. A panic in a batch worker goroutine also takes `serve` down for every client (CR-004).

## What Changes

- **CR-003:**
  - A default `connect_timeout` on the per-source and serve DSNs when the operator sets none.
  - Upstream drivers are opened through singleflight outside the store mutex, and callers wait with their request context.
  - A per-store bound on concurrent upstream driver calls, which also caps gorm's connections.
  - PostgreSQL class 53 errors (such as "too many clients") are answered 503, like "unreachable", not 500.
  - The compose role setup gives the serve role a connection limit and a `statement_timeout`, so `serve` can never starve `ingest` or an administrator.
- **CR-004 (serve half):** each errgroup worker recovers a panic and returns it as an error, so only that request fails (500).
- **CR-032:** "never migrated" is decided once, from the cache stamp, in the `cve` and `cpe` modules. A missing table found during a list build is an error (500) and is never cached as an empty list. The `cpe` half (`internal/source/cpe/rows.go`) was added by the owner on 2026-11-26.
- **CR-033:** a cancelled request is not logged as a database failure, and a context deadline is not classified as "unreachable".

The CVE, CPE and OVAL stores share this pattern, and MSRC its pool part. `lift-shared-module-code` runs first (owner decision, 2026-11-26), so each fix here is made once, in the shared lazy opener and `ReadError`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `cve-source`, `cpe-source`, `oval-source`, `msrc-source`: an overloaded database answers 503, not 500; a cancelled request is not an error; "never migrated" is decided once per stamp (cve, cpe).
- `service-config`: a default connect timeout for every serve and per-source DSN that sets none.
- `local-deployment`: the serve role is created with a connection limit and a statement timeout.

## Impact

- **Design IDs:** NFR-005, NFR-006, NFR-007, FR-013, ADR-001 (the read-only driver path is unchanged), ADR-008; the `add-cve-module` Risks entry "Unbounded gorm pool" (revisited); TEST-004, TEST-017.
- **Roadmap:** phase 4 ("Hardening and v0.1.0"), ahead of the final pre-push step. Its `docs/architecture/` updates (06 "Configuration" and "Local deployment") go through `sync-docs-bound-serve-database-access`.
- **OpenAPI output:** none expected. The 503 is already declared on every database-backed operation.
- **Code:** `internal/db/{dsn.go,pgerr.go}`; `internal/source/{cve,cpe,oval,msrc}/store.go` and the CVE fan-out (`store.go`, `cpe.go`, `ids.go`, `cpe_rows.go`); `internal/db/lazy.go`, `internal/api/readerror.go`; the CPE narrow reads (`internal/source/cpe/rows.go`); `cmd/vulnfeed/serve.go` (the serve pool); `deploy/sql/roles.sql`, `deploy/README.md`; tests.
- **Out of scope:**
  - HTTP-level limits (timeouts, request caps): `harden-serve-http`.
  - Upstream pool settings: the project does not seek upstream changes.
  - TLS to PostgreSQL (OOS-006).
- **Owner decisions (raised here, settled in design):**
  - The values: the default connect timeout (recommended 5 s), the per-store concurrency bound (recommended 16), the serve role's connection limit (recommended 40) and its statement timeout (recommended 60 s; the slowest measured legitimate query is under 1 s).
  - Whether any of these become configuration keys, or stay fixed defaults that an operator overrides through the DSN.
- **Planning:** specs, design and tasks are written when this change starts.
