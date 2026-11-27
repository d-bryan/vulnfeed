# Design

## Context

See `proposal.md` (Why; review CR-003, CR-004 serve half, CR-032, CR-033). File:line references are to `master` `d215b2c`, after `lift-shared-module-code`; the review's references predate that lift.

**Handles and pools `serve` holds today**
- Three upstream drivers (`cve`, `cpe`, `oval`), each a `db.LazyDriver` (`internal/db/lazy.go:24-62`). `Get()` opens the driver while holding the handle's mutex (`lazy.go:47-61`); upstream's `OpenDB` calls `gorm.Open(postgres.Open(dbPath), …)` (go-cve `db/rdb.go:122`, go-cpe `:114`, goval `:118` at the pinned tags), which pings with no context. Every other caller of that store queues on the mutex, and cancellation is ignored.
- Upstream sets no pool limit, so each driver's `database/sql` pool has no open-connection limit and keeps 2 idle (`database/sql` `defaultMaxIdleConns = 2`).
- Five pgx pools: one `db.LazyPool` per store (`lazy.go:81-108`) and the serve pool for `/readyz` and `/v1/sources` (`cmd/vulnfeed/serve.go:79-104`). pgxpool's default `MaxConns` is the greater of 4 and `runtime.NumCPU()` (pgx v5.13.0 `pgxpool/pool.go:395-400`). OVAL's GORM for its package pages rides its pool (`internal/source/oval/pages.go`, `gormDB`, `stdlib.OpenDBFromPool`). `LazyPool` already has its own mutex, and `pgxpool.New` does not connect, so the review's "readPool takes the same mutex" no longer holds after the lift.
- **Fan-out:** `cve` `Batch` (`internal/source/cve/store.go:135-146`) and `eachMatch` (`cpe.go:78-102`) run 8 upstream `Get`s at a time per request (`batchConcurrency`, `store.go:110`).
- **Connect timeout:** no DSN sets one. `db.SourceDSN` (`internal/db/dsn.go:33-56`) adds only `search_path`. pgxpool falls back to 2 minutes for its own connects (`pool.go:291-293`); upstream's `database/sql` pool has no fallback, so a black-holed host waits for the OS connect timeout.
- **Role:** `deploy/sql/roles.sql:23-25` gives `vulnfeed_serve` `default_transaction_read_only` only. No connection limit, no `statement_timeout`.

**Classification today**
- `db.IsUnreachable` (`internal/db/pgerr.go:31-50`) counts a `pgconn.ConnectError`, SQLSTATE class 08 and 57P01 to 57P03, any `net.Error`, `io.ErrUnexpectedEOF` and `driver.ErrBadConn`. `context.DeadlineExceeded` implements `net.Error` (Go `context/context.go:176-178`), so a deadline counts as unreachable (CR-033).
- `db.ReadFailure` (`lazy.go:135-144`) turns unreachable into the module's sentinel and wraps anything else. `api.ReadError` (`internal/api/readerror.go:27-38`) answers the sentinel 503 and logs anything else at ERROR as a 500, a cancelled request included.
- A refused connection already comes back as a `ConnectError`: pgconn wraps a startup `ErrorResponse` in a `perDialConnectError` (`pgconn/pgconn.go:587-589`) inside a `ConnectError` (`:171`). So a connect-time 53300 ("too many clients", or PostgreSQL's "too many connections for role", `miscinit.c:876-879` at `REL_18_1`) is already a 503, though logged as "cannot be reached". Class 53 that arrives mid-statement (53100 disk full on temporary files, 53200 out of memory, 53400) is a plain `*PgError`, and becomes a 500.
- pgx's default context handling sets a deadline on the socket instead of sending a cancel request (`pgconn/config.go:499-501`, `DeadlineContextWatcherHandler`), and turns the resulting timeout into `context.Canceled` or an `errTimeout` wrapping `context.DeadlineExceeded` (`pgconn/errors.go:164-178`). So SQLSTATE 57014 on a serve connection comes from `statement_timeout` (`postgres.c:3443-3445` at `REL_18_1`) or an administrator's `pg_cancel_backend`, never from a client leaving.

**Never migrated (CR-032)**
- `cache.Lists.Get` (`internal/cache/lists.go:65-90`) reads the stamp first and builds nothing while `migrated` is false. Inside a build, `enabledIDs` (`internal/source/cve/ids.go:109-113`) and `eachCpeRow` (`cpe_rows.go:153-155`) still treat a 42P01 as "never migrated" and return what they have, which is then cached. The `cpe` module's narrow reads do the same in their shared `query` helper (`internal/source/cpe/rows.go:117-121`); its four callers, `pairs`, `entries`, `titles` and `titleCPEs`, run only inside a list build or after one returned (`cpe/lists.go:61-62,83-84`, `cpe/search.go:25-26,45`).

**Panics (CR-004)**
- `errgroup` at x/sync v0.25.0 deliberately does not recover (`errgroup/errgroup.go:81-91`). Only the `cve` module uses it (`store.go:135`, `cpe.go:78`).

## Goals / Non-Goals

**Goals:**
- A fixed ceiling on the connections `serve` can hold, below the serve role's own limit, so overload queues inside `serve` instead of failing, and the role limit is a backstop that keeps `ingest` and administrators able to connect.
- No request waits on another request's open, and no wait outlives its client.
- Every failure mode named in the specs maps to one status, in one place (`internal/db`, `internal/api`).

**Non-Goals:**
- Upstream pool settings (`SetMaxOpenConns` on upstream's unexported `conn`): not reachable without upstream changes, which the project does not seek.
- A context for upstream reads. Upstream's read methods take none (`Get(cveID string)`, `GetFetchMeta()`), so an upstream call that has started runs to its end; only waiting for a slot or an open is cancellable.
- HTTP limits and request deadlines (`harden-serve-http`). The ingest base DSN used by `db.Prepare` and the lock connection (`internal/ingest/run.go:65`) is not a per-source or serve DSN and keeps today's behaviour.
- `getCve` and `getCvesBatch` keep reading a 42P01 as "never loaded", 404 or omitted (`store.go:89-93`): they read no stamp, nothing is cached, and the spec "CVE endpoints before the first load" requires it.

## Decisions

### Owner decisions

Raised here and decided by the owner on 2026-11-26, all as recommended:

- **O1. The values, and whether `serve` caps its own pgx pools.** Decided: A (connect timeout 5 s; 8 driver calls per store; serve pgx pools capped at 4; `CONNECTION LIMIT 50`; `statement_timeout` 60 s; ceiling 44).
  - **A (recommended):** connect timeout 5 s; per-store driver bound 8; every serve pgx pool capped at 4; serve role `CONNECTION LIMIT 50`; `statement_timeout` 60 s. `serve`'s ceiling is 3 × 8 + 5 × 4 = 44, under its role limit, so overload waits inside `serve`. 8 equals `batchConcurrency` (`store.go:110`), so one batch still runs at full width (0.22 s for 50 IDs at 8, TEST-019). With PostgreSQL's default `max_connections` of 100, 50 stay for `ingest` and administrators. Capping the pgx pools is one step beyond the proposal's text ("a per-store bound on concurrent upstream driver calls"), but it is what makes the ceiling fixed: today's pgx default grows with the CPU count.
  - **B (the proposal's figures):** bound 16, limit 40, pgx pools left at their default. The ceiling is 3 × 16 + 5 × max(4, NumCPU), at least 68, so under load the role limit bites before the semaphores, and the excess answers 503 (53300) instead of waiting. `ingest` is still protected.
  - **C:** bound 16, pgx pools capped at 4, limit 70. Ceiling 68; 30 left for `ingest` and administrators.
  - In every option the statement timeout is 60 s: the slowest measured serve read is the CVE ID list build, about 2 s for eight `SELECT DISTINCT`s; CPE builds take 0.42 to 0.89 s and the worst OVAL page 0.157 s (TEST-019).
- **O2. Configuration keys or fixed defaults.** Decided: A, no new keys.
  - **A (recommended):** no new keys. The bound and the pool caps are constants beside `batchConcurrency`, which is also a constant. `connect_timeout` can be set in the DSN or by `PGCONNECT_TIMEOUT`; the connection limit and `statement_timeout` are role settings an operator changes with `ALTER ROLE` (or `statement_timeout=` in the DSN, which pgx forwards as a startup parameter, `pgconn/config.go:569-574`). `service-config` gains only the connect-timeout default.
  - **B:** keys for the bound and the pool cap (for example `database.serve_driver_reads`, `database.serve_pool_size`; names UNVERIFIED, new). The DSN cannot carry them: upstream's `gorm.Open` parses the DSN with `pgx.ParseConfig` (gorm.io/driver/postgres v1.5.7 `postgres.go:94`), which forwards every key it does not know, `pool_max_conns` included (`pgconn/config.go:536-575`), to the server as a startup parameter, and PostgreSQL rejects it. Adds two `service-config` requirements and validation, and `06` "Configuration" lines.
  - **C:** keys for all four values, which duplicates the DSN and role mechanisms for the timeouts.
- **O3. What a statement timeout answers.** Decided: 503, logged at WARN.
  - **503 (recommended):** with the module's sentinel body, logged at WARN as "overloaded". A read that takes under 2 s only reaches 60 s under contention, the same condition as class 53, and a client may retry.
  - **500:** treats it as a defect, logged at ERROR. It hides overload behind "reading … data failed".
- **O4. What a cancelled request answers.** Decided: 499 problem+json, logged at DEBUG.
  - **499 (recommended):** problem+json "the request was cancelled", logged at DEBUG. No client reads it, so only proxies and logs see it. It is a runtime status only; the OpenAPI output is unchanged, because no declared response changes. `net/http` accepts any three-digit status, and Huma's `NewError` takes any status (`huma/v2@v2.41.0/error.go:243`).
  - **500 logged at DEBUG:** keeps the status set, but counts as a server error in any proxy metric.
  - **503:** reads as "database unavailable", which it is not.

- **Scope addition (owner, 2026-11-26):** the `cpe` half of CR-032 is folded in (D7; spec `cpe-source`, "A missing CPE table after the first load is a read failure"; `proposal.md` updated).
- **Kept from the owner's answer:** the two `ALTER ROLE` statements stay separate and idempotent, because `harden-deployment-config` puts an existence check around `CREATE ROLE` (D8).

Settled by the docs, an ADR or a convention, so not raised: where the code lives (D1), the singleflight open (D3), the 42P01 rule (D7, the proposal's text) and the role statements' form (D8).

**Spec placement (not a scope change):** the connect-timeout default is specified in `service-config`, next to "Database connection settings", because it applies to every DSN `serve` uses and to `ingest`'s per-source DSNs. The behaviour is the proposal's own ("a default `connect_timeout` on the per-source and serve DSNs"), and `proposal.md`'s capability list now names `service-config`.

### D1. One fix, in the shared packages

Every change except the panic recovery is made once, in `internal/db` (`dsn.go`, `lazy.go`, `pgerr.go`) and `internal/api` (`readerror.go`), as the proposal says (owner decision 2026-11-26, `lift-shared-module-code`). The modules change only their call sites. `golang.org/x/sync` (`semaphore`, `singleflight`) is already a dependency, and `internal/cache` already imports it from a shared package, so depguard's `shared` rule allows it.

### D2. Connect timeout default

`db.SourceDSN` and a new `db.ServeDSN` (or one helper both call; name UNVERIFIED until apply) add `connect_timeout=5` when `pgxpool.ParseConfig` reports `ConnConfig.ConnectTimeout == 0`. That field reflects the DSN and `PGCONNECT_TIMEOUT` both (`pgconn/config.go:521-527`, `:750`), so an operator's value, from either place, is kept. A URL gets a query parameter, as `search_path` does (`dsn.go:45-53`); a keyword string gets ` connect_timeout=5` appended. `serve.go:79` parses the result instead of the raw `serve_dsn`.
- pgconn applies `ConnectTimeout` to the whole connection process, DNS, TCP and startup (`pgconn/pgconn.go:261-266`), so a host that accepts TCP and never answers is a fair test of a black-holed one.
- **Explicit `connect_timeout=0`** (libpq's "wait forever") cannot be told from an unset value through the parsed config, and gets 5 s too. Waiting forever is the hazard this removes; an operator who wants longer sets a larger number. *Alternative:* detect the key in the string. Rejected: it means parsing keyword strings ourselves.
- `ingest`'s per-source DSNs come from `SourceDSN` too, so they get the same default. A 5 s connect is far above a healthy local connect, and harmless there.

### D3. Open outside the lock, through singleflight

`LazyDriver.Get(ctx)` returns the driver at once when open. Otherwise it joins one open through `singleflight.Group.DoChan` and selects on the result and `ctx.Done()`. A caller that leaves gets `ctx.Err()`, and the open finishes in its own goroutine. A successful open is stored under the mutex, which is now held only for that assignment, the fast-path read and `Close`.
- Upstream `OpenDB` runs inside the open function under `recover`: `DoChan` re-panics a panicking function on a new goroutine so that it cannot be recovered (`singleflight/singleflight.go:163-170`), which would end `serve`.
- `Close` marks the handle closed. An open that completes after `Close` closes what it opened and returns the sentinel.
- The failed-open log line stays once per attempt (only the open goroutine logs).
- *Alternatives:* keep the mutex and add a context through `TryLock` polling (busy waiting); `sync.Once` (no retry after a failure, against `add-cve-module` D4).

### D4. A per-store bound on upstream driver calls

`LazyDriver` gains a `semaphore.Weighted` of size 8 (O1) and `Do(ctx, fn func(D) error) error`: `Get(ctx)`, `Acquire(ctx, 1)`, `fn(drv)`, `Release`. Every store read through the driver goes through `Do`: `cve` `get`/`Batch` (one `Do` per ID inside each worker), `eachMatch`, `listStamp` (`cve/lists.go:34`, `cpe/lists.go:38`), `ListAdvisories` (`advisories.go:67`), and `oval` `query` (`oval/store.go:123`). `Get(ctx)` stays for tests that call upstream directly.
- **Why this bounds gorm's connections:** the upstream `db` packages start no goroutines at the pinned tags (grep for `go func`, `errgroup` and `WaitGroup` over `db/*.go` finds none), and serve's reads open no transaction, so one call holds at most one connection at a time. Open connections ≤ 8 per driver.
- **No nesting:** the slot covers only the upstream call. Masking, mapping and CPE filtering run after `Release`, and no `fn` calls `Do`. So a request never holds one slot while waiting for another, and the bound cannot deadlock.
- List builds run with `context.WithoutCancel` (`cache/lists.go:81`), so a build waits for its slot without cancellation. That is intended: other requests share its result.
- *Alternatives:* `SetMaxOpenConns` on upstream's pool (unexported `conn`; the `add-cve-module` Risks entry rejected reaching for it); one semaphore shared by all modules (one more object threaded through `Mount`, and one busy source starves the others).

### D5. Cap serve's own pgx pools at 4 (O1 A)

`LazyPool.Get` builds its pool from `pgxpool.ParseConfig` with `MaxConns = 4`, and `newServeHandler` does the same for the serve pool. pgxpool's `Acquire` already honours the request context. The operator cannot set `pool_max_conns` in `serve_dsn` instead: the same string reaches upstream's `gorm.Open`, which would forward it to the server (O2 B).

### D6. Classification order

`internal/db`:
- `IsUnreachable` returns false for `context.Canceled` and `context.DeadlineExceeded` before its `net.Error` branch (CR-033).
- New `IsOverloaded`: a `*PgError` anywhere in the chain with class 53, or 57014 (O3). `errors.As` finds a `*PgError` inside a `ConnectError`, so a connect-time 53300 is "overloaded", not "unreachable".
- `ReadFailure`, in order: a context error passes unchanged and unlogged; the sentinel passes; overloaded logs WARN ("the cve database is overloaded; CVE requests answer 503") and returns the sentinel; unreachable logs ERROR as today and returns the sentinel; anything else is wrapped as today.

`internal/api.ReadError`, in order: a `huma.StatusError` passes; when the request's own context has ended and `err` is that context's error, log at DEBUG and answer 499 (O4); the sentinel is a 503; anything else is logged at ERROR and answered 500, so a `DeadlineExceeded` that is not the request's own (none exists today) is a logged 500, never a 503. The check uses the handler's context, not an errgroup's derived one, so a worker cancelled because a sibling failed is not mistaken for a client leaving (`g.Wait` returns the first, real error).

### D7. "Never migrated" is decided by the stamp (CR-032)

Inside a list build, a 42P01 is a read failure: `enabledIDs` and `eachCpeRow` return `fmt.Errorf("read the %s: %w", …)` instead of `nil` (a 500 through `ReadError`). Builds run only after the stamp said `migrated` (`cache/lists.go:66-72`), and a failed build is not kept (`:82-84`), so the next request reads again. `eachMatch` (`cpe.go:86-88`) gets the same rule, since it only runs on IDs from a migrated list. `ListAdvisories` already fails on any error (`advisories.go:71-74`). In `cpe`, `query` (`rows.go:117-121`) gets the same rule: its callers run only after the stamp said `migrated` (Context), and a failed build is not kept, so `listCpeVendorProducts`, `listCpes` and `searchCpes` answer 500 and read again next time. Never-loaded responses are unchanged in both modules, because each stamp still reads a missing `fetch_meta` as `migrated == false` (`cve/lists.go:40-41`, `cpe/lists.go:44-45`).

### D8. Role settings in `roles.sql`

After the `CREATE ROLE vulnfeed_serve` block, two statements of their own:

```sql
ALTER ROLE vulnfeed_serve CONNECTION LIMIT 50;
ALTER ROLE vulnfeed_serve SET statement_timeout = '60s';
```

Both are idempotent, so they stay correct when `harden-deployment-config` (CR-040) guards the `CREATE ROLE`s with existence checks and makes the script re-runnable. `CONNECTION LIMIT` counts only normal connections (PostgreSQL `CREATE ROLE` docs), and `ALTER ROLE … SET` sets a session default (PostgreSQL `ALTER ROLE` docs; both checked through Context7). `deploy/README.md` gains the two statements for users with their own PostgreSQL and for existing volumes, where the init script never runs again.

### D9. Panic recovery in the CVE workers (CR-004, serve half)

A small helper in the `cve` module wraps each `g.Go` body: it recovers, logs the panic value and `debug.Stack()` at ERROR, and returns `fmt.Errorf("a CVE read panicked: %v", r)`, which `ReadError` answers with a 500. It lives in `cve` because no other module starts goroutines in `serve`. Panics on the handler goroutine are already recovered by `net/http`; panics inside `cache.Lists` builds re-panic on the caller's goroutine (`singleflight.Do`), which is the handler's, so `net/http` recovers those as well.

### D10. How the scenarios are proven

- **Unit (`internal/db`):** a fake driver whose open blocks (a cancelled waiter returns promptly; one open for many callers; `Close` during an open); a counter of concurrent `fn` calls under 50 callers (never above 8); classification tables for class 53, 57014, a `ConnectError` wrapping 53300, `context.Canceled`, `context.DeadlineExceeded` and an `errTimeout`; `SourceDSN` and the serve helper with and without `connect_timeout` and `PGCONNECT_TIMEOUT`.
- **Unit (`internal/api`):** `ReadError` with a cancelled context logs nothing at ERROR and answers 499.
- **Unit (`cve`):** a fake driver that panics on one ID makes `Batch` return an error, and the process lives.
- **Integration (`cve`, `cpe`), CR-032:** after a load, the test drops a table as the superuser (one CVE feed's table; `categorized_cpes`), checks that `listCveIds` or `listCpeVendorProducts` answers 500, restores the table, and checks 200 with the rows. The narrow reads go through pgx, so there is no fake pool to inject at unit level.
- **Integration (testcontainers):** `TestRolesScript` asserts `rolconnlimit` and `statement_timeout`; a serve role held at its limit refuses the 51st connection with 53300 while the ingest role connects; a `listCpeVendorProducts` request with the role at its limit answers 503; concurrent batches, counted through `pg_stat_activity` (`usename = 'vulnfeed_serve'`) while only that source's requests run, stay within the ceiling (`search_path` is not visible there, so each source is measured alone); a TCP listener that accepts and never answers makes `getCve` answer 503 within about 5 s.

### ADR and invariant check

- **ADR-001, S4 D1:** unchanged. `LazyDriver` still only calls the module's own `open`, the linknamed `newDB` plus `OpenDB`; `serve` never calls `NewDB` or `MigrateDB`.
- **ADR-002:** one schema per source, unchanged. Its stated cost, "three upstream connection pools plus the service's own", is now bounded.
- **ADR-006:** a concurrent `ingest` can no longer be starved by `serve`, so fewer feeds are flagged `unavailable` for a reason that has nothing to do with the vendor.
- **ADR-004, ADR-005, ADR-008:** unchanged. The OpenAPI output does not change: every database-backed operation already declares 503, and 499 is never declared (O4). `make check`'s spec diff proves it.
- **Module boundaries:** the modules import only the shared packages they already import. **DB role:** every change is on the read-only serve side, except that `ingest`'s per-source DSNs inherit the connect-timeout default (D2).

### Sources

- pgx v5.13.0: `pgxpool/pool.go:19,291-293,375-400`; `pgconn/config.go:499-501,521-527,536-575,750,1251-1253`; `pgconn/pgconn.go:171,261-266,587-589`; `pgconn/errors.go:164-178` (module cache).
- gorm.io/driver/postgres v1.5.7 `postgres.go:94,105`; upstream `db/rdb.go` at go-cve v0.16.2, go-cpe v0.10.0, goval v0.15.3 (module cache).
- golang.org/x/sync v0.25.0: `errgroup/errgroup.go:81-91`, `semaphore/semaphore.go:22,41,131`, `singleflight/singleflight.go:121,163-170`.
- Huma v2.41.0 `error.go:243`.
- PostgreSQL `REL_18_1`: `src/backend/utils/errcodes.txt` (class 53: 53000, 53100, 53200, 53300, 53400; 57014), `miscinit.c:876-879`, `postgres.c:3443-3445` (`gh api`); `ALTER ROLE` and `CREATE ROLE` docs (Context7, `/websites/postgresql`).
- Measurements: `09-VALIDATION-PLAN.md` TEST-019.

## Risks / Trade-offs

- **[An upstream read already running cannot be cancelled]** → It keeps its slot until it ends. A black-holed host after a successful open stalls those calls until TCP gives up (Go's default keep-alive; the total time is UNVERIFIED), not until `statement_timeout`, which is server-side. Waiters still leave with their clients, and at most 8 calls per source are stuck.
- **[Sustained overload queues requests]** → They wait for a slot while their clients wait. `harden-serve-http`'s server timeouts limit the connections, not the handler context. The queue is bounded by open HTTP connections.
- **[Slow list builds hold pool connections]** → A cold CVE ID build (about 2 s) holds one of 4 pool connections; builds are single-flighted per key.
- **[Two `serve` processes share one role limit]** → During a restart that overlaps, the second may get 53300 (503) until the first exits. Documented in `deploy/README.md`.
- **[Tests run under the new role settings]** → `dbtest` applies `roles.sql` (`internal/db/dbtest/dbtest.go:79`). No test opens 50 serve connections today; the limit test sets its own lower limit where it needs one.
- **[Existing volumes keep the old role]** → The init script runs once. `deploy/README.md` gives the two `ALTER ROLE` statements.
- **[Files shared with changes planned in parallel]:**
  - `harden-serve-http`: `cmd/vulnfeed/serve.go` (its server timeouts and second signal; here the serve pool's DSN and cap), `internal/source/cpe/lists.go` (its pair-list rules; here `listStamp` through `Do`).
  - `harden-deployment-config`: `deploy/sql/roles.sql`, `deploy/README.md` (its `\getenv` and existence guards). D8 keeps the two statements separate, so either order merges.
  - `harden-ingest-runs`: none of its files. `SourceDSN`'s new parameter appears in `ingest`'s per-source DSNs; its `lastError` redaction (CR-023) is unaffected, since the parameter carries no secret.
  - Whichever lands second rebases.
- **[A future upstream read path that bypasses `Do`]** → `CLAUDE.md`'s design invariants gain "every upstream driver call in `serve` goes through `LazyDriver.Do`" (a task of this change; `CLAUDE.md` is not under `docs/`), and the bound tests fail if a store read skips it.

## Migration Plan

- Existing compose volumes and own-PostgreSQL installs: run the two `ALTER ROLE` statements once as a superuser (`deploy/README.md`).
- Rollback: revert the commits, then `ALTER ROLE vulnfeed_serve CONNECTION LIMIT -1; ALTER ROLE vulnfeed_serve RESET statement_timeout;`.

## Apply notes

Choices and adjustments made during apply, none of them an owner decision (each commit message has the detail):

- **Names (D2, D5):** the serve DSN helper is `db.ServeDSN`, and `SourceDSN` shares its parameter code. The bounds are exported constants beside the type: `db.DriverCalls` (8) and `db.PoolConns` (4). `db.PoolConfig(dsn)` caps a pgx pool, and both `LazyPool` and `newServePool` (`cmd/vulnfeed/serve.go`) use it. The serve pool is now created before the modules mount, because pgxpool connects lazily, and it is closed if a mount fails.
- **Close during an open (D3):** `Close` advances a generation instead of setting a closed flag. An open that finishes under an older generation closes what it opened and returns the sentinel, and the next `Get` opens again. This keeps `TestLazyDriverClose`'s existing reopen behaviour alongside D3. A panicking open is logged with the panic's type and stack, not its value, because the value may repeat the DSN.
- **Do checks its context first (D4):** a worker that errgroup has already cancelled starts no open, so `Batch` and `CpeDetails` no longer open the driver up front.
- **Overloaded opens (D6):** with the role at its limit, the first cve, cpe or oval request fails while opening the driver, not on a read. `LazyDriver`'s open now logs an overloaded error (`IsOverloaded`) at WARN as "the … database is overloaded", the rule D6 sets for reads, instead of "cannot open". The 503 is unchanged.
- **cpe never-loaded tests (D7):** `TestServeEmptySchemaCreatesNothing` and `TestReadsNeverLoaded` called the narrow reads directly on a never-loaded schema, which D7 makes a read failure. They now go through the stamp-gated `ListPairs`, `ListEntries` and `Search`. The spec scenario "CPE operations before the first load" is at the operation level and holds.
- **Tests (D10):**
  - The per-source connection bounds are measured at store level in each module (`*ConnectionsBounded`, with `dbtest.SampleServeConnections`). Peaks were cve 8, cpe 8 to 9 and oval 8 (each against 12), and msrc 4 (against 4). The oval test uses the loaded debian/12 fixture.
  - The statement-timeout tests lower the role's timeout to 300 ms and lock the source's tables, because a fixture read alone can finish under the task's 1 ms.
  - The missing-table tests hide a table with `ALTER TABLE … RENAME` and rename it back.
- **Doc updates, in addition to the list below:** 06's store paragraph should also say that an overloaded open is logged as overloaded.
- **Verify findings left for later:**
  - "Client disconnects" is tested at unit level only, and cpe's "Statement timeout" scenario has no integration test of its own. Both fit `strengthen-test-suite`.
  - `cache.Lists.Get` waits for a shared build with `singleflight.Do`, so a waiting request outlives its client until the build ends (at most `statement_timeout`). This would need a future change.

## Open Questions

- No Q ID is touched (Q-001 to Q-010 checked).
- No new question. The `cpe` CR-032 question raised during planning is answered: folded in (owner, 2026-11-26).

Doc updates this change implies, for `sync-docs-bound-serve-database-access`:
- `06-ARCHITECTURE.md` "Configuration": under `database:`, a DSN without `connect_timeout` gets 5 s, for `serve` and every per-source DSN; and, with O2 A, that the bounds are fixed.
- `06` "Database setup", the roles recipe: the two `ALTER ROLE` statements.
- `06` "Database setup", the store paragraph (today "Upstream's gorm pool has no connection limit"): the per-store bound, the pool caps and the ceiling; class 53 and statement timeouts as 503; cancellation; the open outside the lock; panic recovery in the CVE workers. This closes `add-cve-module`'s Risks entry "Unbounded gorm pool".
- `06` "Local deployment (compose)": the role settings, and the manual step for existing volumes.
- `ADR-002` Consequences, "three upstream connection pools plus the service's own": note the bound (an amendment note; the Status line is unchanged).
- `09-VALIDATION-PLAN.md`: TEST-004's row (the role now has a limit and a timeout) and TEST-017's, if `harden-e2e-checks` adds a check of the role settings.
