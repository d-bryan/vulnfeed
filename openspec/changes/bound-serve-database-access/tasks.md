# Tasks

Every task is one commit, and each message starts with `bound-serve-database-access:`. Within each task:
- write the test first and see it fail, then change the code;
- run lint before committing (`go tool -modfile=tools/go.mod golangci-lint run`).

Every task keeps `make check` green, including its spec diff, which proves the OpenAPI output is unchanged (design, ADR check). Integration tests run on Podman through testcontainers, with the `CLAUDE.md` socket and Ryuk settings. Values are the owner's (design O1 to O4): connect timeout 5 s, 8 driver calls per store, pgx pools capped at 4, `CONNECTION LIMIT 50`, `statement_timeout` 60 s, 503 for 57014, 499 for a cancelled request.

## 1. Baseline

- [x] 1.1 On branch `bound-serve-database-access` (off `master`, carrying the planning commits), record the baseline. Verify: `make check` and `make test-integration` pass; record the per-package times in the commit message for comparison in 10.1.

## 2. Error classification (design D6; specs: each source's "answer 503 while the database is overloaded" and "A cancelled … request is not a read failure")

- [x] 2.1 `internal/db/pgerr.go`: context errors are never "unreachable" (CR-033).
  - **Test first:** `TestIsUnreachable` gains `context.Canceled`, `context.DeadlineExceeded`, and both wrapped with `%w`, each false; the existing cases stay true.
  - **Code:** return false for both context errors before the `net.Error` branch.
  - **Verify:** `go test ./internal/db/ -run TestIsUnreachable` passes.
- [x] 2.2 `internal/db/pgerr.go`: add `IsOverloaded` (class 53 and 57014, O3).
  - **Test first:** `TestIsOverloaded` covers a bare `*pgconn.PgError` for 53000, 53100, 53200, 53300, 53400 and 57014 (true); a `pgconn.ConnectError` wrapping a 53300 `*PgError` (true); 08006, 57P01 and 42P01 (false); nil (false).
  - **Code:** `IsOverloaded(err error) bool` with `errors.As` on `*pgconn.PgError`.
  - **Verify:** `go test ./internal/db/ -run 'TestIsOverloaded|TestIsUnreachable'` passes.
- [ ] 2.3 `db.ReadFailure` (`internal/db/lazy.go`) applies the order in design D6.
  - **Test first:** `TestReadFailure` gains rows: a context error comes back unchanged and logs nothing; a 53300 inside a `ConnectError` gives the sentinel and one WARN line saying "overloaded", not "cannot be reached"; a 57014 gives the sentinel and a WARN line; an unreachable error keeps its ERROR line; any other error stays wrapped.
  - **Code:** context error → as is; sentinel → as is; overloaded → WARN plus sentinel; unreachable → ERROR plus sentinel; else wrap.
  - **Verify:** `go test ./internal/db/` passes.
- [ ] 2.4 `api.ReadError` (`internal/api/readerror.go`) answers a cancelled request 499 (O4).
  - **Test first:** `TestReadError` gains rows: with a cancelled request context and `context.Canceled` (and an error wrapping it), the result is a `huma.StatusError` with status 499, and the captured logger holds no ERROR line, only one DEBUG line; with a live context and `context.DeadlineExceeded`, the result is a 500 and one ERROR line; the existing rows (StatusError passes, sentinel 503, other 500) are unchanged.
  - **Code:** after the `StatusError` case, when `ctx.Err() != nil` and `errors.Is(err, ctx.Err())`, log at DEBUG and return `huma.NewError(499, "the request was cancelled")`.
  - **Verify:** `go test ./internal/api/` passes; `make check`'s spec diff is empty.

## 3. Connect timeout default (design D2; spec `service-config`, "Connection attempts time out by default")

- [ ] 3.1 `internal/db/dsn.go`: `SourceDSN` adds `connect_timeout=5` when none is set, and a helper does the same for the serve DSN.
  - **Test first:** `TestSourceDSN` gains rows for a URL and a keyword string without `connect_timeout` (the result parses with `ConnectTimeout == 5s`), with `connect_timeout=15` (kept at 15 s), with `PGCONNECT_TIMEOUT=15` set through `t.Setenv` (kept, no parameter added), and with an explicit `connect_timeout=0` (gets 5 s; design D2). Existing rows that compare exact strings are updated. A new test covers the serve helper the same way, and `Describe` still names no password.
  - **Code:** the shared helper (name chosen at apply; design D2), used by `SourceDSN` and by `newServeHandler` (`cmd/vulnfeed/serve.go:79`) before `pgxpool.ParseConfig`.
  - **Verify:** `go test ./internal/db/ ./cmd/vulnfeed/` passes.
- [ ] 3.2 Integration: a host that never answers gives 503 within about 5 s.
  - **Test first, `cmd/vulnfeed` (integration tag):** start a TCP listener that accepts and never writes. Point `database.serve_dsn` at it, build the serve handler, and call `GET /v1/cves/CVE-2024-3400`. Assert 503 problem+json naming no host, role or password, in under 8 s. A second request, made at the same time with a context cancelled after 1 s, returns within about 1 s (spec scenario "Other requests do not queue behind a stalled connect"; it passes only after 4.1).
  - **Verify:** `go test -tags integration ./cmd/vulnfeed/ -run <name>` passes once 4.1 is in. Commit the test with 4.1 if it cannot pass alone.

## 4. Lazy driver: open outside the lock, bounded calls (design D3, D4)

- [ ] 4.1 `LazyDriver.Get(ctx)` opens through singleflight, outside the mutex.
  - **Test first, `internal/db/lazy_test.go`:**
    - with an open that blocks on a channel, 20 concurrent `Get` calls trigger exactly one open;
    - a caller whose context is cancelled while the open blocks returns `context.Canceled` promptly, and the open still completes and is kept;
    - `Close` during a blocked open makes the late open close its driver (the fake records `CloseDB`) and return the sentinel;
    - an open that panics returns the sentinel, and the test process survives;
    - the failed-open log appears once per attempt.

    `TestLazyDriverOpensOnce`, `TestLazyDriverOpenFailureRetries` and `TestLazyDriverClose` move to `Get(ctx)`.
  - **Code:** `Get(ctx)` with `singleflight.Group.DoChan`, `select` on `ctx.Done()`, `recover` inside the open function, and a closed flag. Update every caller (`cve` `store.go`, `cpe.go`, `lists.go`, `advisories.go`; `cpe` `lists.go`; `oval` `store.go`) and the tests that call `s.drv.Get()` to pass a context.
  - **Verify:** `go test -race ./internal/db/ ./internal/source/...` passes; `go test -tags integration ./internal/source/cve/ ./internal/source/cpe/ ./internal/source/oval/` passes.
- [ ] 4.2 `LazyDriver.Do(ctx, fn)` bounds concurrent upstream calls at 8.
  - **Test first:**
    - 50 goroutines call `Do`, with `fn` recording the maximum in flight and blocking briefly: the maximum is never above 8;
    - a caller whose context is cancelled while all 8 slots are busy returns `context.Canceled` without running `fn`;
    - `Do` on an unopenable driver returns the sentinel and runs no `fn`.
  - **Code:** a `semaphore.Weighted(8)` in `LazyDriver` (constant beside the type, O2 A); `Do` = `Get(ctx)`, `Acquire(ctx, 1)`, `fn`, `Release`.
  - **Verify:** `go test -race ./internal/db/` passes.
- [ ] 4.3 Route every store read through `Do`.
  - **Code:**
    - `cve`: `get` and `Batch`, with one `Do` per ID inside each worker and masking and mapping after it; `eachMatch`; `listStamp`; `ListAdvisories`;
    - `cpe`: `listStamp`;
    - `oval`: `query`.

    No `fn` calls `Do` (design D4).
  - **Test:** each module's existing unit and integration tests pass unchanged, including TEST-004's `TestServeReadsReadOnly`, `TestCpeRowsMatchPerCVEPath`, `TestStoreUnavailable` and `TestStoreRecoversAfterOutage`. A `cve` unit test with a counting fake driver posts a 50-ID batch from 5 goroutines at once and sees at most 8 concurrent `Get` calls.
  - **Verify:** `grep -rn '\.drv\.Get(' internal/source --include='*.go' | grep -v _test.go` finds nothing; `make check` passes; `go test -tags integration ./internal/source/...` passes.

## 5. Serve's own pgx pools capped at 4 (design D5)

- [ ] 5.1 Cap `LazyPool` and the serve pool at 4 connections.
  - **Test first:** `TestLazyPool` asserts `pool.Config().MaxConns == 4`; a `cmd/vulnfeed` unit test asserts the same for the serve pool built by `newServeHandler`.
  - **Code:** `pgxpool.ParseConfig` plus `MaxConns = 4` in `LazyPool.Get` and in `newServeHandler`.
  - **Verify:** `go test ./internal/db/ ./cmd/vulnfeed/` passes.
- [ ] 5.2 Integration: each source stays within its connection budget (specs: each source's "reads hold a bounded number of connections").
  - **Test (integration tag), one per module, each running only that source's requests against a loaded schema:**
    - `cve`: 20 concurrent 50-ID batches;
    - `cpe`: 40 concurrent `listCpeVendorProducts`;
    - `oval`: 40 concurrent `listOvalByCve` on the loaded Alpine fixture release (the spec scenario names `debian/13`; any loaded release shows the bound);
    - `msrc`: 40 concurrent `getMsrcVulnerability`.

    A sampler polls `SELECT count(*) FROM pg_stat_activity WHERE usename = 'vulnfeed_serve'` as the superuser. Assert every response is 200 and the peak is at most 12 (`cve`, `cpe`, `oval`) or 4 (`msrc`).
  - **Verify:** `go test -tags integration ./internal/source/... -run <names>` passes.

## 6. Panic recovery in the CVE workers (design D9; spec `cve-source`, "A CVE read that panics fails only its request")

- [ ] 6.1 Recover inside each `g.Go` body in `cve`.
  - **Test first:** with a fake driver that panics on one ID, `Batch` and `CpeDetails` return an error naming the panic, the test process survives, and the captured log holds one ERROR line with a stack. Through the API with that fake store, `getCvesBatch` answers 500 problem+json whose body does not contain the panic value, and a following `getCve` answers normally.
  - **Code:** a small helper in `internal/source/cve` used by `store.go` and `cpe.go`.
  - **Verify:** `go test -race ./internal/source/cve/` passes.

## 7. "Never migrated" is decided by the stamp (design D7; specs `cve-source` and `cpe-source`, "A missing … table after the first load is a read failure")

- [ ] 7.1 `cve`: a 42P01 inside a list build is an error.
  - **Test first (integration tag):**
    - after loading a fixture feed, drop one enabled feed's table as the superuser: `listCveIds` answers 500 problem+json;
    - recreate the table with its rows (inside a transaction that the test rolls back on the drop, or by reloading the fixture), and the same call answers 200 with the IDs, which shows the failure was not cached;
    - on a never-loaded schema, `listCveIds` and `listCvesByCpe` still answer 200 with no items (the existing never-loaded tests keep passing).
  - **Code:** `enabledIDs` (`ids.go:109-113`), `eachCpeRow` (`cpe_rows.go:153-155`) and `eachMatch` (`cpe.go:86-88`) return a read failure for 42P01; update their doc comments.
  - **Verify:** `go test -tags integration ./internal/source/cve/` passes.
- [ ] 7.2 `cpe`: a 42P01 inside a list build is an error (owner scope addition).
  - **Test first (integration tag):**
    - after loading the `vuls` fixture, drop `categorized_cpes`: `listCpeVendorProducts`, `listCpes` and `searchCpes` answer 500 problem+json;
    - restore it, and `listCpeVendorProducts` answers 200 with the pairs;
    - on a never-loaded schema, the three operations still answer 200 empty (`TestServeEmptySchemaCreatesNothing` and the never-loaded tests keep passing).
  - **Code:** `query` (`internal/source/cpe/rows.go:117-121`) returns a read failure for 42P01; update its comment.
  - **Verify:** `go test -tags integration ./internal/source/cpe/` passes.

## 8. Serve role limits (design D8; spec `local-deployment`, "First run creates the roles")

- [ ] 8.1 `deploy/sql/roles.sql`: two separate, idempotent statements after the `vulnfeed_serve` block: `ALTER ROLE vulnfeed_serve CONNECTION LIMIT 50;` and `ALTER ROLE vulnfeed_serve SET statement_timeout = '60s';`.
  - **Test first:** `TestRolesScript` (`internal/db/roles_integration_test.go`) asserts that `pg_roles.rolconnlimit` is 50 for `vulnfeed_serve` and -1 for `vulnfeed_ingest`, and that `SELECT setting FROM pg_settings WHERE name = 'statement_timeout'`, in a serve session, is `60000`.
  - **Verify:** `go test -tags integration ./internal/db/ -run TestRolesScript` passes.
- [ ] 8.2 Integration: the limit protects `ingest`, and overload is a 503.
  - **Test (integration tag):**
    - holding 50 serve connections, an ingest-role connection succeeds, and a 51st serve connection fails with SQLSTATE 53300 (spec scenario "Ingest connects while serve is at its limit");
    - with every serve slot held, one request per source that needs a new connection answers 503 problem+json naming no host, role or password, and the log line says "overloaded": `getCvesBatch`, `listCpeVendorProducts`, `listOvalByCve`, `getMsrcVulnerability`;
    - with the serve role's `statement_timeout` lowered for the test (`ALTER ROLE … SET statement_timeout = '1ms'`, restored after), a CVE list build and an OVAL read answer 503.
  - **Verify:** `go test -tags integration ./cmd/vulnfeed/ -run <names>` passes.
- [ ] 8.3 `deploy/README.md`: the two statements for users with their own PostgreSQL, for existing volumes (the init script runs once), and how to undo them; note that two overlapping `serve` processes share the limit. Verify by running the documented statements against a `dbtest` container in 8.1's test, or by hand once against `podman compose` project `vulnfeed-local`, and record which in the commit message.

## 9. Project guidance

- [ ] 9.1 `CLAUDE.md` "Design invariants" gains: every upstream driver call in `serve` goes through `LazyDriver.Do` (8 per store), `serve`'s pgx pools are capped at 4, and `serve`'s ceiling of 44 stays under the role limit of 50 in `deploy/sql/roles.sql`. `CLAUDE.md` is not under `docs/`. Verify: `make hooks-test` passes and no file under `docs/` changed (`git diff --stat master -- docs/` is empty).

## 10. Final checks

- [ ] 10.1 Each verified by the command exiting 0:
  - `make check`;
  - `make test-integration`, with per-package times compared with 1.1;
  - `make e2e`, because `roles.sql` and the serve wiring changed;
  - `go tool -modfile=tools/go.mod golangci-lint run`;
  - `openspec validate bound-serve-database-access --strict`.

  Also confirm that `go run ./cmd/vulnfeed spec` leaves `api/` with no diff.

## Workflow follow-up

- `/openspec-verify-change bound-serve-database-access`, then archive once the owner has reviewed it.
- The archive hook scaffolds `sync-docs-bound-serve-database-access` for the `06`, `ADR-002` and `09` updates the design lists.
