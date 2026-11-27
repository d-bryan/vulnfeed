# Design

## Context

`bound-serve-database-access` is archived at `openspec/changes/archive/2026-11-27-bound-serve-database-access/`. Its design ends with the doc-update list, followed by "Apply notes". What it built, from its commits (`git log --oneline --grep '^bound-serve-database-access:'`, tasks 1.1 to 10.1, archived in `149d387`):

| Finding | What the code does now (at `149d387`) |
|---|---|
| CR-003, connect | `db.SourceDSN` and `db.ServeDSN` (`internal/db/dsn.go:40,59`) add `connect_timeout=5` when the parsed config has none. That covers the string and `PGCONNECT_TIMEOUT`; an explicit 0 gets 5 too. `newServePool` (`cmd/vulnfeed/serve.go:72`) parses `ServeDSN`'s result (D2) |
| CR-003, open | `LazyDriver.Get(ctx)` (`internal/db/lazy.go:101`) joins one open per generation through `singleflight.DoChan` outside the mutex, and a waiter leaves with `ctx.Err()`. `Close` bumps the generation, so a late open closes what it opened. A panicking open is recovered and logged by type and stack (D3, apply notes) |
| CR-003, bound | `LazyDriver.Do` (`lazy.go:77`) runs at most `DriverCalls` = 8 upstream calls per store (`lazy.go:58`). Every store read goes through it: cve `get`/`Batch`, `eachMatch`, `listStamp` and `ListAdvisories`; cpe `listStamp`; oval `query`. `PoolConfig` caps every serve pgx pool at `PoolConns` = 4 (`lazy.go:216,219`), the four `LazyPool`s and the serve pool. The ceiling is 3 × 8 + 5 × 4 = 44 (D4, D5) |
| CR-003, classify | `IsOverloaded` (`internal/db/pgerr.go:38`) matches class 53 or 57014 anywhere in the chain. `ReadFailure` (`lazy.go:281`) checks, in order: context error (passed through, unlogged), sentinel, overloaded (WARN, then the sentinel), unreachable (ERROR, then the sentinel), other (wrapped). An overloaded driver open is logged at WARN as overloaded too (apply notes) (D6) |
| CR-033 | `IsUnreachable` (`pgerr.go:55`) returns false for `context.Canceled` and `DeadlineExceeded`. `api.ReadError` (`internal/api/readerror.go:39`) answers 499 "the request was cancelled" at DEBUG when the handler's context has ended and the error is that context's (D6, O4) |
| CR-003, role | `deploy/sql/roles.sql:34-35`: `CONNECTION LIMIT 50`, `statement_timeout = '60s'` (D8); `deploy/README.md` documents applying and undoing them |
| CR-004, serve half | `Store.recovered` (`internal/source/cve/recover.go:15`) wraps each errgroup worker in `Batch` and `eachMatch`: ERROR with `stack`, returned as an error, answered 500 (D9) |
| CR-032 | `enabledIDs` (`cve/ids.go:90`), `eachCpeRow` (`cve/cpe_rows.go:119`), `eachMatch` (`cve/cpe.go:75`) and cpe `query` (`cpe/rows.go:104`) treat 42P01 as a read failure. Never loaded is decided by the stamp alone (D7) |

- **Measured and reproduced:**
  - peak serve connections under concurrent load (`*ConnectionsBounded`): cve 8, cpe 8 to 9, oval 8 (each against 12), msrc 4 (against 4);
  - a stalled connect now answers 503 in 5.0 s, and a second request whose client left after 1 s returns at once (9.8 s before the fix);
  - CR-032 was reproduced for both modules before the fix, including cpe caching its empty pair list;
  - CR-004: the test process died on a worker panic before the fix.
- **Apply deviations** (recorded in the archived design's "Apply notes"):
  - the generation counter;
  - the overloaded-open log line;
  - the cpe never-loaded tests moved to operation level;
  - store-level bound tests;
  - a 300 ms timeout plus a table lock in the statement-timeout tests.
- **Checks run:** lint, `make check`, `make test-integration`, `make e2e` (all checks passed, 2026-11-27) and strict validation. `api/` is unchanged.
- **`CLAUDE.md`:** the design invariant was added by task 9.1. The repo map was not touched.

**The docs as they stand at `149d387`:**
- **`06-ARCHITECTURE.md`:**
  - **Components table:** the `internal/api` row (line 23) says the sentinel is a 503 and "anything else a logged 500". The `internal/db` row (line 27) lists `IsUndefinedTable`/`IsUnreachable`, the lazy handles and `ReadFailure` ("the 503 classification"). The `internal/source/cve` row (line 31) names only mapper errors.
  - **Error lists:** CVE (lines 89-90, 97), CPE (112-113), MSRC (122-123) and OVAL (134-135) know only "cannot be reached" (503) and any other read error (500).
  - **`database:` block** (lines 192-195): no word on `connect_timeout`.
  - **Roles recipe** (lines 258-264): five statements, without the limit or the timeout.
  - **Store paragraph** (line 332): "Upstream's gorm pool has no connection limit".
  - **"Local deployment"** (line 359): e2e "38 checks … passed on 2026-11-26 at `1fc6c36`".
  - **Security and Observability bullets** (lines 374-382).
- **ADR-002 Consequences** (line 33): "three upstream connection pools plus the service's own".
- **`02-REQUIREMENTS.md`, race cases** (lines 62-66): ingest against ingest, and ingest against serve data; nothing on `serve` load.
- **`04-DOMAIN-MODEL.md`, `serve` request row** (line 75): 404, and 503 from `/readyz`.
- **`09-VALIDATION-PLAN.md`:** the header paragraph (line 3) ends with `harden-ingest-runs`; the TEST-004 row is at line 10.
- **`08-IMPLEMENTATION-ROADMAP.md`:** its last note is `harden-ingest-runs`. The `lift-shared-module-code` note's "Next: `bound-serve-database-access`" still stands.
- **`CLAUDE.md` repo map:**
  - `internal/db/` (line 31) names `IsUndefinedTable`/`IsUnreachable`, `LazyDriver[D]`, `LazyPool`, `ReadFailure` and `OpenCause`;
  - `internal/api/` (line 22) names `ReadError`/`Unavailable`;
  - `internal/source/cve/` (line 25) has no `recover.go`.

## Goals / Non-Goals

**Goals:**
- Every doc statement about serve's connections, timeouts, the serve role, read-failure classification, cancellation, CVE worker panics and the never-loaded rule matches the code at `149d387`.

**Non-Goals:**
- Restating the requirements. The synced specs (`cve-source`, `cpe-source`, `oval-source`, `msrc-source`, `service-config`, `local-deployment`) hold them, and the docs point there.
- Re-deciding O1 to O4, or making the bounds configuration (O2 keeps them fixed).
- Documenting the verify findings left for later, or the sibling hardening changes.

## Decisions

### Owner decisions

None. Every item follows from what was built and from the owner's decisions O1 to O4, which the archived change records. The ADR-002 note follows the convention of earlier `sync-docs-*` changes: an implementation note on an ADR without a Status change (`sync-docs-lift-shared-module-code` D2, `sync-docs-harden-ingest-runs` D5).

### D1. `06`, Components table: three rows edited in place

- **`internal/db`:**
  - the error checks become `IsUndefinedTable`, `IsUnreachable` (a context error never counts) and `IsOverloaded` (class 53, 57014);
  - `ServeDSN`/`SourceDSN` add `connect_timeout=5` when neither the DSN nor `PGCONNECT_TIMEOUT` sets one;
  - `LazyDriver[D]` opens through singleflight outside its lock, and `Do` runs at most `DriverCalls` (8) upstream calls at once;
  - `PoolConfig` caps every serve pgx pool at `PoolConns` (4);
  - `ReadFailure`'s order (`bound-serve-database-access` D2 to D6).

  The failure-handling cell adds: "an overloaded database (or open) is the module's 503, logged at WARN".
- **`internal/api`:** `ReadError` answers a request whose client left with 499, logged at DEBUG (O4).
- **`internal/source/cve`:** the failure-handling cell adds: "a panic in a batch or by-CPE worker is recovered, logged with its `stack` and answered 500" (D9).

### D2. `06`, the four sources' error lists

Each "Every … operation" or "Both operations" list, and `getCve`'s, gains two lines next to the existing 503 and 500:
- "503 also while PostgreSQL refuses work for lack of resources (SQLSTATE class 53) or cancels a statement at the serve role's `statement_timeout` (57014), logged at WARN as overloaded";
- "a request whose client went away answers 499, logged at DEBUG only, a runtime status no operation declares (O4)".

The CVE list bullet (line 97) and the CPE "before the first load" line gain: "never loaded is decided by the cache stamp; once a feed has loaded, a missing table is a 500, never cached".

MSRC and OVAL keep their 42P01 rule: neither module changed it.

### D3. `06`, `database:` block

Add a comment line under the two DSNs:

```yaml
  # a DSN without connect_timeout (and no PGCONNECT_TIMEOUT) gets 5 s; serve's connection bounds are fixed in code
```

### D4. `06`, "Database setup"

- **Roles recipe:** append `ALTER ROLE vulnfeed_serve CONNECTION LIMIT 50;` and `ALTER ROLE vulnfeed_serve SET statement_timeout = '60s';`. Then one sentence: `serve` holds at most 44 connections, so the limit is a backstop that keeps PostgreSQL's other connections for `ingest` and administrators. A volume or role created before these statements needs them once (`deploy/README.md`) (D8).
- **The bullets under it:** "Two layers stop `serve` from writing" stays.
- **Store paragraph:** replace "Upstream's gorm pool has no connection limit; …" with:
  - the open through singleflight outside the lock;
  - `Do`'s bound of 8 per store, which caps gorm's connections, since the upstream `db` packages start no goroutines and serve's reads open no transaction;
  - the pgx caps of 4, and the ceiling of 44 under the role limit of 50;
  - the classification order, including overloaded opens;
  - cancellation;
  - the CVE worker panic recovery.

  Keep "a batch reads with at most 8 concurrent `Get`s" (`batchConcurrency`). This closes `add-cve-module`'s Risks entry "Unbounded gorm pool".

### D5. `06`, "Local deployment" and the closing bullets

- **"Local deployment":** one sentence after the services table. The first-run script also sets the serve role's limits, and `deploy/README.md` gives the statements for older volumes. The e2e line becomes "passed on 2026-11-27 at `5be0e54`"; the check count is unchanged, since `e2e.sh` did not change.
- **Security:** "the serve role's `CONNECTION LIMIT 50` keeps PostgreSQL's remaining connections for `ingest` and administrators, and its `statement_timeout` ends a runaway read (NFR-005)".
- **Observability:**
  - "an overloaded database is a WARN line, `the <source> database is overloaded`;
  - a cancelled request is a DEBUG line;
  - a recovered CVE worker panic is an ERROR line with `stack`".

### D6. ADR-002, `02` and `04`

- **ADR-002 Consequences:** after the Negative bullet, add an implementation note dated 2026-11-27 (`bound-serve-database-access` D4, D5, D8). The pools are bounded: 8 driver calls per upstream store, 4 per pgx pool, 44 in all, under the serve role's limit of 50. The decision and the Status are unchanged.
- **`02` race cases:** a new bullet, "**Concurrent serve load:**". Requests beyond `serve`'s bounds wait inside `serve` until a slot frees or their client leaves. The role limit stops `serve` from taking the connections `ingest` needs (`bound-serve-database-access`). No status column changes.
- **`04`, `serve` request row:** "404 problem+json for unknown or unconfigured items; 503 when the source's database cannot be reached or is overloaded, and from `/readyz` when the DB does not answer (…); 499 when the client went away".

### D7. `09` and `08`

- **`09` header:** after the `harden-ingest-runs` sentence, add one sentence. `bound-serve-database-access` (2026-11-27; review CR-003, CR-004 serve half, CR-032, CR-033) extended TEST-004 with the serve role's limits. CR-032 was reproduced before the fix. Lint, `make check`, `make test-integration`, `make e2e` and strict validation passed.
- **TEST-004 status:** append "2026-11-27: the serve role also has `CONNECTION LIMIT 50` and `statement_timeout` 60 s (`internal/db` `TestRolesScript`)". The method and pass criteria stay.
- **TEST-017:** no change.
- **`08`:** "Update 2026-11-27, `bound-serve-database-access`":
  - the serve-side database findings are fixed (CR-003, CR-004 serve half, CR-032, CR-033), with O1 to O4 as decided;
  - CR-032 was reproduced before the fix;
  - no OpenAPI change;
  - no gate moves.

  It names no "next": the remaining review changes run in the owner's order.

### D8. `CLAUDE.md`: the three repo-map rows

- **`internal/db/`:**
  - "the shared PostgreSQL error checks `IsUndefinedTable`/`IsUnreachable`" becomes "… `IsUndefinedTable`/`IsUnreachable`/`IsOverloaded`";
  - "`LazyDriver[D]` and `LazyPool`" becomes "`LazyDriver[D]` (opened through singleflight, every read through `Do`, at most `DriverCalls`) and `LazyPool` (capped by `PoolConfig` at `PoolConns`)";
  - add `ServeDSN` (the default `connect_timeout`) and `dbtest.SampleServeConnections`.
- **`internal/api/`:** "the shared read-error mapping `ReadError`/`Unavailable`" adds "(499 for a request whose client left)".
- **`internal/source/cve/`:** add "worker panic recovery (`recover.go`)".

The design-invariants bullet from task 9.1 stays as written.

### Items checked that need no change

- **`03`:** no scenario covers load or overload.
- **`05`, `07`, `10`:** nothing they state changed, and no Q is touched.
- **FR-013:** its text holds. The capped, timed-out serve pool is recorded in the `internal/db` row.
- **NFR-007:** the measure holds.
- **The diagrams:** none shows serve's read path.
- **`openspec/config.yaml`:** no pool or timeout rule in its context.
- **The OpenAPI contract:** unchanged.
- **The review report:** dated.
- **The frozen package snapshot and `machine-readable/`:** never edited.

### ADR check

- ADR-002 gains a note only.
- ADR-001 (read-only driver path) and the S4 D1 linkname are unchanged: `LazyDriver` still opens only through each module's own `newDB` plus `OpenDB`.
- ADR-005 is unchanged: the list cache is untouched apart from what a build may now fail on.
- ADR-006 is unchanged: `ingest` can no longer be starved by `serve`, which only helps.
- ADR-008 is unchanged.

No decision or Status changes.

### Sources

- The archived change's design (D1 to D10, O1 to O4, Risks, Apply notes) and tasks.
- Its commits and the archive commit `149d387`.
- The code at `149d387`:
  - `internal/db/{dsn.go,pgerr.go,lazy.go}` and `internal/db/dbtest/sample.go`;
  - `internal/api/readerror.go`;
  - `internal/source/cve/{recover.go,store.go,cpe.go,ids.go,cpe_rows.go}` and `internal/source/cpe/rows.go`;
  - `cmd/vulnfeed/serve.go`;
  - `deploy/sql/roles.sql` and `deploy/README.md`.
- PostgreSQL `CONNECTION LIMIT` and `ALTER ROLE … SET` semantics, as the archived design cites them (Context7, PostgreSQL docs).

## Risks / Trade-offs

- **[The numbers 8, 4, 44 and 50 appear in several places.]** → `06` gives them once, in the store paragraph. The other places point there, and `CLAUDE.md` names the constants, so a change to one is found by searching for them.
- **[Siblings edit the same text.]** `harden-deployment-config` edits the roles recipe and `deploy/README.md`, `harden-serve-http` the `internal/api` row, and `strengthen-test-suite` the TEST rows. → Each sync appends to the rows rather than rewriting them, and the later one rebases.

## Migration Plan

None: documentation only.

## Open Questions

None. No Q ID is touched, and no new question arises.
