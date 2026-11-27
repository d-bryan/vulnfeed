# Proposal

## Why

`bound-serve-database-access` was archived on 2026-11-27 (commit `149d387`). It put fixed bounds on how `serve` uses PostgreSQL, and changed how a read failure is classified:
- every serve and per-source DSN without `connect_timeout` gets 5 s;
- an upstream driver opens outside its store's lock, through singleflight, and a waiter leaves with its client;
- at most 8 upstream driver calls run at once per store, and every serve pgx pool is capped at 4, so `serve` holds at most 44 connections;
- the serve role gets `CONNECTION LIMIT 50` and `statement_timeout` 60 s, so `serve` can never starve `ingest`;
- overload (SQLSTATE class 53, and 57014) answers 503 like an unreachable database, and is logged at WARN;
- a cancelled request answers 499 and is logged at DEBUG; a context deadline is never "unreachable";
- a panic in a CVE batch or by-CPE worker fails only its request;
- in `cve` and `cpe`, a table missing after the first load is a 500 and is never cached as an empty list.

`docs/architecture/` still describes the earlier behaviour. For example, 06 says "Upstream's gorm pool has no connection limit", the roles recipe has no limit or timeout, and each source's error list knows only "cannot be reached" (503) and "any other read error" (500). ADR-002 lists the unbounded pools as a cost. This follow-up brings the documentation in line with what was built.

## What Changes

Documentation and `CLAUDE.md` only. Each item names its design ID. The evidence:
- the archived change `openspec/changes/archive/2026-11-27-bound-serve-database-access/`: its design (D1 to D10, O1 to O4, Risks, the doc-update list and the "Apply notes") and its `tasks.md`;
- its commits (`git log --oneline --grep '^bound-serve-database-access:'`, tasks 1.1 to 10.1), the apply-notes commit and the archive commit.

- **`06-ARCHITECTURE.md`:**
  - **Components table:**
    - **`internal/db` row** (NFR-005, NFR-007):
      - `ServeDSN`/`SourceDSN` add the default `connect_timeout`;
      - `IsOverloaded`;
      - `LazyDriver.Do` with `DriverCalls`, and `Get(ctx)` through singleflight;
      - `PoolConfig` with `PoolConns`;
      - `ReadFailure`'s order: context error, sentinel, overloaded, unreachable, other.
    - **`internal/api` row:** `ReadError` answers a cancelled request 499.
    - **`internal/source/cve` row:** worker panics are recovered into a 500.
  - **"Trust boundaries, APIs…":** each source's error list (CVE, CPE, MSRC and OVAL operations) gains two answers. Overload is a 503 naming no host, role or password. A client that left gets 499, a runtime status that no operation declares. The CVE and CPE lists gain the missing-table rule: after the first load it is a 500, not cached.
  - **"Configuration", `database:` block:** a DSN without `connect_timeout` gets 5 s, from the string or `PGCONNECT_TIMEOUT`. The bounds are fixed in code, not configuration (O2).
  - **"Database setup":**
    - the roles recipe gains the two `ALTER ROLE` statements (D8);
    - the store paragraph replaces "Upstream's gorm pool has no connection limit" with the per-store bound, the pool caps and the ceiling of 44. It also covers the open outside the lock, class 53 and 57014 as 503 (an overloaded open included, per the apply notes), cancellation, panic recovery and the stamp rule. This closes `add-cve-module`'s Risks entry "Unbounded gorm pool".
  - **"Local deployment (compose)":** the serve role's limits, and the manual step for volumes made before them (`deploy/README.md`). The e2e run passed again on 2026-11-27; the check count is unchanged.
  - **"Consistency, recovery, security and observability":**
    - **Security:** the role limit keeps connections for `ingest` and administrators;
    - **Observability:** the WARN "overloaded" line, the DEBUG line for a cancelled request, and the ERROR line with a `stack` for a recovered CVE worker panic.
- **ADR-002 Consequences:** an implementation note on "three upstream connection pools plus the service's own": they are now bounded. The decision and the Status are unchanged.
- **`02-REQUIREMENTS.md`:**
  - **"Exceptions, data ownership and race cases":** a new bullet. Concurrent `serve` load waits inside `serve` under its ceiling, and the role limit keeps `ingest` able to connect.
  - **NFR-007 measure:** no change. The new log lines carry the same fields.
- **`04-DOMAIN-MODEL.md`, `serve request` row:** the 503 also covers an overloaded database, and a cancelled request ends with 499.
- **`09-VALIDATION-PLAN.md`:**
  - **Header paragraph:** one sentence on `bound-serve-database-access` and its checks: lint, `make check`, `make test-integration`, `make e2e` and strict validation.
  - **TEST-004 status:** the serve role now also has a connection limit and a statement timeout (`TestRolesScript`).
  - **TEST-017 status:** no change. `deploy/e2e.sh` does not check the role settings yet; that belongs to `harden-e2e-checks`.
- **`08-IMPLEMENTATION-ROADMAP.md`:** a dated note.
  - `bound-serve-database-access` is done (review CR-003, CR-004 serve half, CR-032, CR-033).
  - CR-032 was reproduced for both modules by its tests before the fix.
  - No OpenAPI change; no gate moves.
- **`CLAUDE.md`, repo map:**
  - **`internal/db/`:** `IsOverloaded`, `ServeDSN`, `Do`/`DriverCalls`, `PoolConfig`/`PoolConns`, and `dbtest.SampleServeConnections`.
  - **`internal/api/`:** the 499.
  - **`internal/source/cve/`:** `recover.go`.

  The design invariant was already added by task 9.1.
- **No change needed:**
  - **`03-QUALITY-ATTRIBUTES.md`:** no scenario covers load or database overload.
  - **`05`, `07`, `10`:** nothing they state changed, and no Q is touched.
  - **FR-013:** `/readyz` still pings through the serve pool. The pool is now capped and connects with the default timeout, so a black-holed database fails readiness within about 5 s. That is behaviour under FR-013's existing text; the 06 `internal/db` row covers it.
  - **The diagrams:** none shows `serve`'s read path or its pools.
  - **`openspec/config.yaml`:** its context states no pool, timeout or role-limit rule.
  - **The OpenAPI contract:** unchanged; 499 is never declared (O4).
  - **The review report:** dated, never updated.
  - **The frozen package snapshot and `machine-readable/`:** never edited.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None: documentation only. `.openspec.yaml` sets `skip_specs: true`. The archive already synced the six delta specs into `openspec/specs/`.

## Impact

- **Design IDs:** NFR-005, NFR-006, NFR-007, FR-013 (no change), BR-002, ADR-001 (unchanged), ADR-002 (implementation note), TEST-004, TEST-017 (no change); the phase 4 roadmap entry. No FR, NFR, BR, CON, A or Q status moves.
- **Roadmap:** phase 4 ("Hardening and v0.1.0"). It documents a finished change and moves no gate.
- **OpenAPI output:** none.
- **Files:**
  - `docs/architecture/02-REQUIREMENTS.md`, `04-DOMAIN-MODEL.md`, `06-ARCHITECTURE.md`, `08-IMPLEMENTATION-ROADMAP.md` and `09-VALIDATION-PLAN.md`;
  - `adr/ADR-002-postgres-schema-per-source.md`;
  - `CLAUDE.md`.

  Nothing in the frozen package snapshot or `machine-readable/`.
- **Out of scope:**
  - any code;
  - the verify findings the archived design leaves for later: client-disconnect and cpe statement-timeout tests (`strengthen-test-suite`), and list waiters that outlive their client;
  - the sibling hardening changes: `harden-serve-http` (HTTP limits), `harden-deployment-config` (re-runnable `roles.sql`) and `harden-e2e-checks` (a role-settings check).
