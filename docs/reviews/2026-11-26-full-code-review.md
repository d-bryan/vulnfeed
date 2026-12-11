# Full code review, 2026-11-26

A full review of the code, the application structure and the design, done once phases 0 to 3 were complete. Kept as a reference: the hardening proposals cite its finding IDs (`CR-NNN`). They were written on a `hardening-proposals` branch, which was fast-forwarded into `master` and deleted; the changes they proposed are archived under `docs/archive/openspec/changes/archive/2026-11-2*`. This file is a dated snapshot. It is not part of the canonical design in `docs/architecture/`, and its findings are not edited as they are fixed: each change that fixes one records the fix in its own artifacts, and [Resolution](#resolution-as-of-2026-12-10) at the end gives the status of every high and medium finding.

## 1. Summary

**Verdict:** the application is in good shape for a pre-release codebase. The modular monolith matches `06-ARCHITECTURE.md`; no accepted ADR is contradicted; the invariants in `CLAUDE.md` hold and are enforced by tests or lint; and error bodies, logs and redaction keep credentials out. The findings cluster in five themes, and none needs a superseding ADR:

1. **Failure handling at the edges of a run.** An empty `sources.oval.*` configuration turns `ingest all` into a usage error. A panic, or a run-level error in one source, ends the whole run. An empty upstream fetch silently wipes a CVE or CPE feed.
2. **No resource bounds in `serve`.** Connection pools have no limit and opens have no timeout, the HTTP server sets one timeout, and expensive endpoints have no concurrency caps.
3. **No resource bounds in `ingest`.** Several upstream fetch paths have no timeout. The MSRC decoder has no per-record bound. go-cpe's GHCR fetch ignores the proxy.
4. **Read consistency in OVAL.** Reads that span several statements can see a root while it is being replaced.
5. **Test and tooling gaps.** The integration suite cannot finish under `-race`. Some e2e security checks can pass vacuously. A few spec scenarios have no test.

| Severity | Count |
| --- | --- |
| Critical | 0 |
| High | 2 |
| Medium | 20 |
| Low | 30 |
| Info | 5 |
| **Total** | **57** |

**Top five:**
- **CR-001:** `ingest all` exits 2 and loads nothing when OVAL has no configured release. This was reproduced.
- **CR-002:** an empty upstream fetch wipes a CVE or CPE feed and records it `ok`.
- **CR-003:** `serve`'s database access has no bounds: no pool limit, no connect timeout, an open held under a mutex, and no `statement_timeout`.
- **CR-004:** a panic in an ingest item or a serve worker goroutine ends the process.
- **CR-011:** `make test-integration` cannot finish, because one MSRC subtest is quadratic under `-race`.

## 2. Method

- **Commit reviewed:** `master` @ `d2caf74` (`sync-docs-add-oval-module: archive change`), about 10.7k non-test and 17.6k test lines of Go, plus `deploy/`, `Dockerfile`, CI, `Makefile`, `tools/` and `.claude/hooks/`.
- **Reviewers:** eight parallel read-only reviewers, each briefed with its scope, the design documents to read first and the `CLAUDE.md` invariants, and asked to report findings with evidence and a concrete failure scenario. They could run unit tests, `go vet`, the pinned golangci-lint and the LSP, and read upstream code at the pinned tags. R6 alone ran one integration test.

  | ID | Scope |
  | --- | --- |
  | R1 | Structure and design: `cmd/vulnfeed`, `internal/api`, `internal/archtest`, `.golangci.yml`, cross-module shape |
  | R2 | Core framework: `internal/ingest`, `internal/status`, `internal/db`, `internal/config` |
  | R3 | `internal/source/cve` |
  | R4 | `internal/source/cpe` |
  | R5 | `internal/source/oval`, `third_party/` |
  | R6 | `internal/source/msrc`, plus the root cause of the `oversized_file` timeout |
  | R7 | Security and deployment: `Dockerfile`, `deploy/`, CI, fetch paths, HTTP server, logging |
  | R8 | Tests and tooling: all tests, harnesses, `Makefile`, hooks, lint config, e2e; a scenario-to-test map |

- **Consolidation:** duplicates were merged (several themes were reported by up to five reviewers), and findings were re-rated on one scale:
  - critical: data loss or a breach in the default deployment;
  - high: wrong data served or ingest broken in a realistic case;
  - medium: an edge case, or a resource or robustness problem;
  - low: minor;
  - info: an observation.
- **Verification:** every high and medium finding was re-read in the cited code, and the upstream claims were checked at the pinned tags.
  - `CONFIRMED`: the defect is in the code; reproduced where noted.
  - `PLAUSIBLE`: the mechanism is traced, but the outcome was not run.
  - Low and info findings carry the reviewer's evidence and were spot-checked.
- **Out of scope here:** the dependency vulnerability scan (govulncheck), the secret scan of the git history and the pin audit. These stay with `review-security-pass`.

## 3. Baseline

Run on the reviewed commit, in the `hardening-proposals` worktree, during the review.

| Command | Result |
| --- | --- |
| `make check` (lint, unit tests, hooks-test, spec diff) | **pass**, exit 0, 24 s. golangci-lint 0 issues; hooks-test 81 passed, 0 failed; `api/` unchanged |
| `make test-integration` (`go test -race -tags integration ./...`) | **fail**, exit 2. Every package passes except `internal/source/msrc`: `panic: test timed out after 10m0s`, with `TestLoadFailureKeepsRows/oversized_file` running for 9m33s (CR-011) |

Other baseline checks the reviewers ran:
- `go vet`, with and without the integration tag: clean.
- `go mod tidy -diff` (root module): clean.
- `go mod verify`: verified.
- `golangci-lint` with `noctx`, `nilerr`, `usetesting`, `errchkjson`, `durationcheck`, `makezero` and `musttag` turned on: 13 hits, all in `_test.go` files.
- The spec regenerated into a temporary directory: byte-identical to `api/`.

The timeout left two PostgreSQL test containers running (`1c743a577e40`, `5e804b019282`), because the panic skips `t.Cleanup` and Ryuk is disabled. The project's bash guard refuses to remove containers outside the compose projects, so they were left for the owner: `podman rm -f 1c743a577e40 5e804b019282`.

## 4. Application structure and design

The binary follows the modular monolith of `06-ARCHITECTURE.md` and `07-DESIGN-PATTERNS.md` closely:
- **Composition:** `cmd/vulnfeed` is the only composition root. One `modules()` list feeds both `serve` and `spec`, so the served and the written contract come from one code path. Regenerating the spec gives byte-identical files.
- **API builder:** `internal/api` is small and focused on the framework. It sets `CreateHooks = nil`, validates operation identity at build time, recovers registration panics into errors that name the duplicate, finalises `additionalProperties` after all modules register, answers problem+json for unrouted 404/405, and provides the generic `Page[T]`, `Order[T]` and `Paginate`.
- **Adapters:** the adapter pattern holds. DTO files import no upstream package, and DTO names are unique.

**Layering** is `cmd -> {api, status, ingest, db, config, source/*} -> {api, ingest, db, config}`. Because every module imports `api` and `ingest`, the compiler already forbids those packages (and `status`) from importing a module. The direction that is not enforced is the reverse: upstream imports outside the modules. depguard bans `vulsio`/`gorm` only in three packages (CR-026).

**Invariants are enforced mechanically, not by review:**
- forbidigo bans the global viper outside `internal/ingest/upstream.go`;
- `ApplyUpstreamSettings` is called only by `ingest`;
- `serve` reaches upstream only through linknamed `newDB` + `OpenDB`;
- drift guards hash upstream's code by AST byte range, and equivalence tests hold our narrow SQL reads to upstream's own queries.

**The weakest structural area is per-module boilerplate (CR-022).** Each source repeats:
- the lazy store lifecycle (mutex, lazy driver, lazy pgxpool, `openCause`, `Close`);
- the 503/500 classification and the `r == nil` guard in every handler;
- the build-info version lookup;
- for `cve` and `cpe`, a near-identical stamp-scoped LRU/singleflight cache.

The owner chose copying over lifting in `add-cpe-module` D16 ("Better once a third user exists; OVAL is that user"), and `add-oval-module` copied again. Divergence has started: OVAL's `readError` passes `huma.StatusError` through while the others turn it into a 500, and CVE-ID ordering is implemented twice with different algorithms. Every cross-cutting robustness fix in this report (CR-003, CR-033) now costs four edits. A shared package outside `internal/source` that imports no upstream would remove most of this without touching the module-isolation invariant. The linkname drivers, feed masks, mappers and DTOs rightly stay per module.

**A fifth source touches:**
- `internal/config`;
- `db.SourceSchemas`;
- `modules.go` in three places;
- `serve.go`'s hand-written close cascade (CR-046);
- one depguard rule.

That is acceptable at this size, but the `serve` wiring should become a loop.

**Testability is good:**
- `open` func injection in the stores;
- `listen`/`newSources` package vars;
- the `ingesttest`/`msrctest` fakes and golden tests;
- `dbtest` running the real `deploy/initdb` + `roles.sql`.

The package-level vars rule out `t.Parallel` in `cmd`, and the suite uses none anywhere.

**The biggest structural risks for v0.1.0** are the run-edge failures (CR-001, CR-004, CR-005), unbounded `serve` database access (CR-003) and the duplicated store code that every fix to those must touch (CR-022).

## 5. Findings

### 5.1 Index

| ID | Sev | Category | Title | Verdict | Proposal |
| --- | --- | --- | --- | --- | --- |
| CR-001 | high | correctness | `ingest all`/`ingest oval` exit 2 when OVAL has no configured release | CONFIRMED (reproduced) | harden-ingest-runs |
| CR-002 | high | correctness | Empty upstream fetch wipes a CVE or CPE feed and records `ok` | CONFIRMED | guard-empty-loads |
| CR-003 | medium | robustness | `serve` database access unbounded: pools, connect timeout, open under mutex, no statement timeout | CONFIRMED | bound-serve-database-access |
| CR-004 | medium | correctness | A panic in an ingest item or serve worker goroutine ends the process | CONFIRMED | harden-ingest-runs, bound-serve-database-access |
| CR-005 | medium | correctness | A run-level error in one source aborts `ingest all` (exit 1, later sources skipped) | CONFIRMED | harden-ingest-runs |
| CR-006 | medium | correctness | Concurrent `ingest` processes race in `db.Prepare` | PLAUSIBLE | harden-ingest-runs |
| CR-007 | medium | security | `http.Server` sets only `ReadHeaderTimeout` | CONFIRMED | harden-serve-http |
| CR-008 | medium | robustness | Upstream fetch paths without timeouts hang `ingest` while holding the source lock | CONFIRMED | harden-ingest-fetch |
| CR-009 | medium | correctness | go-cpe's NVD GHCR fetch ignores `ingest.http_proxy` | CONFIRMED | harden-ingest-fetch |
| CR-010 | medium | security | MSRC: a 1 MB download can drive ingest to several GB (no per-record bound) | CONFIRMED (measured) | harden-ingest-fetch |
| CR-011 | medium | test-gap | `make test-integration` cannot finish: MSRC `oversized_file` is quadratic under `-race` | CONFIRMED (reproduced) | fix-integration-test-budget |
| CR-012 | medium | correctness | OVAL reads that span several statements can serve a half-replaced root or skip page items | CONFIRMED (mechanism) | fix-oval-read-consistency |
| CR-013 | medium | correctness | A Canonical phrase change would empty every Ubuntu package and still record `ok` | CONFIRMED | guard-empty-loads |
| CR-014 | medium | performance | Each Red Hat reload leaves orphan `components` rows | PLAUSIBLE | fix-oval-read-consistency |
| CR-015 | medium | correctness | CVE advisory lists put advisory IDs inside `cveIds` | CONFIRMED | fix-api-data-edge-cases |
| CR-016 | medium | correctness | `GET /v1/sources` answers 503 before the first ingest and logs nothing | CONFIRMED | fix-api-data-edge-cases |
| CR-017 | medium | security | `listCpes` path parameters unvalidated: NUL gives a 500, cache keys unbounded | CONFIRMED | harden-serve-http |
| CR-018 | medium | security | `searchCpes` has no concurrency cap and ignores cancellation | CONFIRMED | harden-serve-http |
| CR-019 | medium | test-gap | Four e2e security checks can pass vacuously | CONFIRMED | harden-e2e-checks |
| CR-020 | medium | test-gap | "A busy source does not stop the others" has no test | CONFIRMED | strengthen-test-suite |
| CR-021 | medium | test-gap | Per-source `stale_after` wiring is never asserted end to end | CONFIRMED | strengthen-test-suite |
| CR-022 | medium | maintainability | Store, error and cache code copied three or four times, and diverging | CONFIRMED (measured) | lift-shared-module-code |
| CR-023 | low | security | `/v1/sources` `lastError` can name the database host, database and user | PLAUSIBLE | harden-ingest-runs |
| CR-024 | low | security | No Host-header check: DNS rebinding gets around the loopback default | CONFIRMED (mechanism) | harden-serve-http |
| CR-025 | low | maintainability | forbidigo's global-viper pattern misses some mutating functions | CONFIRMED | lift-shared-module-code |
| CR-026 | low | design-conformance | Upstream-import ban covers only three packages; archtest has no upstream rule | CONFIRMED | lift-shared-module-code |
| CR-027 | low | correctness | The idle lock connection can be dropped, losing the source lock silently | PLAUSIBLE | harden-ingest-runs |
| CR-028 | low | test-gap | `dbtest.Start` leaks the container when startup fails | CONFIRMED | fix-integration-test-budget |
| CR-029 | low | test-gap | Linkname signature drift is not caught; comments and TEST-021 claim it is | CONFIRMED | strengthen-test-suite |
| CR-030 | low | correctness | Four go-cve `Insert*` leave an open transaction on a mid-stream error; the design claims a rollback | CONFIRMED | guard-empty-loads |
| CR-031 | low | correctness | CVE lists filter by prefix, cursors by the full pattern: a malformed ID can break a walk | PLAUSIBLE | fix-api-data-edge-cases |
| CR-032 | low | correctness | A single missing CVE table mid-read is treated as "never migrated", and the partial result cached | PLAUSIBLE | bound-serve-database-access |
| CR-033 | low | maintainability | Cancelled requests are logged at ERROR and answered 500; a deadline counts as unreachable | CONFIRMED | bound-serve-database-access |
| CR-034 | low | correctness | CPE cache stamp: stale after a partial success; an older stamp wipes a newer cache | PLAUSIBLE | fix-api-data-edge-cases |
| CR-035 | low | correctness | The CPE commit check ignores the row count, so silent drops pass as `ok` | PLAUSIBLE | guard-empty-loads |
| CR-036 | low | design-conformance | The MSRC unchanged-commit skip ignores our code version | CONFIRMED | fix-api-data-edge-cases |
| CR-037 | low | correctness | MSRC `kbIds` documented "ascending", but sorted as strings; self-supersedence possible | CONFIRMED | fix-api-data-edge-cases |
| CR-038 | low | security | Upstream GHCR untar allows path traversal; git hardening exists only in the image | CONFIRMED | harden-ingest-fetch |
| CR-039 | low | security | Containers run without `no-new-privileges`, `cap_drop` or a read-only rootfs | CONFIRMED | harden-deployment-config |
| CR-040 | low | security | Role passwords pass through psql argv and can reach the server log | CONFIRMED | harden-deployment-config |
| CR-041 | low | security | `deploy/e2e.sh` interpolates an upstream package name into `bash -c` | CONFIRMED | harden-e2e-checks |
| CR-042 | low | maintainability | CI jobs lack `timeout-minutes`; `make check` is not CI; no `go mod tidy`/`verify` check | CONFIRMED | harden-deployment-config, strengthen-test-suite |
| CR-043 | low | security | Amazon Linux plain-HTTP exposure is wider than `add-oval-module` D5 records | CONFIRMED | harden-ingest-fetch |
| CR-044 | low | test-gap | OVAL package-page cursors assume `definitionId` unique per root, unchecked | PLAUSIBLE | fix-oval-read-consistency |
| CR-045 | low | maintainability | Apache-2.0 attribution gaps in copied goval code and in the images | CONFIRMED | harden-deployment-config |
| CR-046 | low | structure | `newServeHandler`'s hand-written close cascade and one error message for every failure | CONFIRMED | lift-shared-module-code |
| CR-047 | low | correctness | Shutdown swallows a second signal; an overrun exits 1 | CONFIRMED | harden-serve-http |
| CR-048 | low | design-conformance | `getCvesBatch` can answer 400 and 413, which the contract does not declare | PLAUSIBLE | harden-serve-http |
| CR-049 | low | test-gap | Loose or vacuous assertions in several tests | CONFIRMED | strengthen-test-suite |
| CR-050 | low | test-gap | `docs-sync-after-archive.sh` has no tests; `bash-guard.sh` misses pods and networks | CONFIRMED | strengthen-test-suite |
| CR-051 | low | test-gap | OVAL failure-path status and readiness/reconnect recovery are untested | CONFIRMED | strengthen-test-suite |
| CR-052 | low | test-gap | Local-deployment scenarios "Entry point" and "Default file" have no test | CONFIRMED | harden-e2e-checks |
| CR-053 | info | security | The MSRC HTTP client follows any redirect, including https to http | CONFIRMED | harden-ingest-fetch |
| CR-054 | info | design-conformance | A failed load of a library-versioned source overwrites `upstream_version` | CONFIRMED | harden-ingest-runs |
| CR-055 | info | performance | The CPE 512 MB cache budget is measured once and enforced nowhere; no `GOMEMLIMIT` | CONFIRMED | harden-deployment-config |
| CR-056 | info | test-gap | Drift-guard blind spots: unexported embedded types; OVAL golden fixture completeness | CONFIRMED | strengthen-test-suite |
| CR-057 | info | security | Default DSNs fall back to `sslmode=prefer` | CONFIRMED | harden-deployment-config |

### 5.2 High

#### CR-001: `ingest all`/`ingest oval` exit 2 when OVAL has no configured release
- **Location:** `internal/ingest/source.go:155-157`; `cmd/vulnfeed/ingest.go:93-101`; `internal/source/oval/source.go:76-85`
- **Evidence:** `Select` returns `selectionErrorf("no item of source %s matches the selection")` whenever `matched` is empty, even when no selection flag was given. OVAL's `Items()` leaves out unlisted releases (BR-003), so with every `sources.oval.*` list empty it returns no items. `plan` turns the error into `usage(err)` before any database work. Reproduced (R1) with a config that empties all nine lists:
  ```
  $ vulnfeed --config c.yaml ingest all
  Error: no item of source oval matches the selection
  exit=2
  ```
- **Failure scenario:** OVAL has no `enabled` switch, so emptying its lists is the only way to turn it off. After that, every `ingest all` (cron, compose) is a usage error, and `cve`, `cpe` and `msrc` never load. The `ingest-runs` scenario "Nothing enabled" expects an INFO line and exit 0.
- **Recommendation:** in `Select`, return `nil, nil` when `sel.Empty()` and the source has no items; keep the error only when a flag was given. Add a `plan(..., "all", Selection{})` test with an OVAL config that has no releases.
- **Verdict:** CONFIRMED (reproduced). Reported by R1 and R2.

#### CR-002: Empty upstream fetch wipes a CVE or CPE feed and records `ok`
- **Location:**
  - `internal/source/cpe/load.go:50-66`, `:122`, and `load_integration_test.go:218`;
  - `internal/source/cve/load.go:28-75`, `:122-134`.
- **Evidence:**
  - **CPE:** the commit check fails only on `old > 0 || (total == 0 && fetched > 0)`. With `fetched == 0`, upstream's `InsertCpes` deletes every row of the fetch type, inserts nothing and commits. The integration test asserts this as intended ("An empty feed: upstream deletes the rows and inserts none").
  - **CVE:** each upstream `Insert*` deletes the feed's tables and inserts whatever the fetcher yields. For example, `vulncheck.FetchConvert` yields nothing when no `*.json` file matches, and returns no error.
  - **Upstream:** go-cpe's `FetchNVD` walks `*.json` only, and `FetchVuls` accepts `[]` or `null`.
  - **Precedent:** the OVAL module chose the opposite rule for exactly this case: `add-oval-module` D6, "Empty loads fail".
- **Failure scenario:** a GHCR artifact changes its layout or extension, or `vuls.json` becomes `[]`. The next ingest deletes all 2.1M NVD CPE rows, or every row of a CVE feed, and records the feed `ok`. `serve` answers empty results, and `/v1/sources` looks healthy. This runs against ADR-006's driver ("Data must never be lost to a vendor outage") and BR-004, although the `cpe-source` spec text ("replace … with the feed's current content") allows it.
- **Recommendation:**
  - **CPE:** fail with "no CPEs fetched" when the count is 0, before `InsertCpes`.
  - **CVE iterator and slice feeds** (vulncheck, euvd, cisco, paloalto, fortinet): count what the iterator yields, and fail at the end when the count is 0, so upstream never commits.
  - **CVE feeds that fetch inside `Insert*`** (nvd, mitre, jvn): count the parent rows after the step, and fail the item when the count is 0 and it was not before. The data is gone in that case, but the status is truthful.
  - Record the rule as an owner decision, with D6 as the precedent.
- **Verdict:** CONFIRMED. Reported by R3 and R4.

### 5.3 Medium

#### CR-003: `serve` database access unbounded
- **Location:** `internal/source/cve/store.go:75-89,144,168-177`; `internal/source/cve/cpe.go:78-80`; `internal/source/cpe/store.go:58-95`; `internal/source/cpe/lists.go:133-146`; `internal/source/oval/store.go:118-149`; `internal/db/dsn.go:30-52`; `internal/db/pgerr.go:31-50`; `deploy/sql/roles.sql`
- **Evidence:**
  - Upstream `OpenDB` at all three pinned tags calls `gorm.Open` with no pool settings, so `database/sql` has no open-connection limit and keeps 2 idle connections. A repo-wide grep finds no `SetMaxOpenConns`, `connect_timeout`, `statement_timeout` or `MaxConns`.
  - **Pools:** `serve` holds 3 such gorm pools plus 5 pgxpools.
  - **Fan-out:** CVE batch and by-CPE reads run 8 at a time per request. The CPE cache stamp is read through the gorm pool on every request.
  - **Locking:** `driver()` holds the store mutex across `OpenDB`, which pings without a context, and `readPool()` takes the same mutex.
  - **Classification:** SQLSTATE 53300 (too many clients) is not in `IsUnreachable`, so it becomes a 500.
- **Failure scenario:**
  - (a) About 13 concurrent `getCvesBatch` or `listCvesByCpe` requests need more than 100 connections. Clients get 500s, and a concurrent `ingest` cannot connect, so its feeds are flagged `unavailable`.
  - (b) With PostgreSQL unroutable (packets dropped, not refused), the first request blocks for the OS connect timeout (about 75 to 130 s) under the mutex. Every other request of that module queues behind it, and cancellation is ignored.
- **Recommendation:** none of this needs upstream internals.
  - In `db.SourceDSN` and the serve pool, add a default `connect_timeout` (for example 5 s).
  - Open the driver through singleflight, outside the mutex, and have waiters select on `ctx.Done()`.
  - Put a per-store semaphore around upstream driver calls; this bounds gorm's connections.
  - Map class 53 to 503.
  - In `deploy/sql/roles.sql`, add `ALTER ROLE <serve> CONNECTION LIMIT n` and `SET statement_timeout`, so `serve` can never starve `ingest` or an admin.
- **Verdict:** CONFIRMED for the mechanism; the exhaustion figures are arithmetic, not measured. This questions the risk `add-cve-module` accepted ("Unbounded gorm pool … revisit if … real use shows pressure"), which was written for one source; there are now three gorm pools. Reported by R1, R3, R4, R5 and R7.

#### CR-004: A panic in an ingest item or serve worker goroutine ends the process
- **Location:** `internal/ingest/run.go:102`; `internal/source/cve/store.go:169-176`; `internal/source/cve/cpe.go:79-101`
- **Evidence:**
  - The only `recover` in the repository is `internal/api/operations.go:30`.
  - `ingest.Run` calls `src.Load` without one.
  - `errgroup` (x/sync v0.25.0) does not recover panics, and net/http recovers only on the handler goroutine.
  - The designs acknowledge reachable panics:
    - `add-cpe-module` design: "can panic a worker";
    - `add-oval-module` design: goval's Ubuntu converter "indexes a nil match and panics, which would end the whole `ingest` run". The port fixes that one case only.
- **Failure scenario:**
  - **ingest:** a malformed vendor feed trips a runtime panic in a converter. `ingest all` dies, the item is never flagged `unavailable` (against ADR-006 skip-and-flag), later sources are skipped, and Go's panic exit status 2 reads as a usage error.
  - **serve:** one row that makes a mapper panic inside a batch goroutine takes `serve` down for every client, and again on every retry.
- **Recommendation:**
  - Recover around each `Source.Load` and record the panic as that item's error, with a stack trace in the log.
  - Recover inside each `g.Go` body and return an error, so only that request gets a 500.
  - Document that panics in goroutines that upstream starts itself remain fatal.
- **Verdict:** CONFIRMED (the paths); whether a given panic is reachable is not verified. Reported by R1, R2, R5 and R7.

#### CR-005: A run-level error in one source aborts `ingest all`
- **Location:** `cmd/vulnfeed/ingest.go:63-69`; `internal/ingest/run.go:61-76,108-122`
- **Evidence:** the `all` loop ends with `if err != nil { return err }` after each `ingest.Run`. `Run` returns an error mid-loop when it cannot connect, take the lock or write a status. The `ingest-runs` spec says: "A source that fails or is busy SHALL not stop the sources after it."
- **Failure scenario:** `ingest all` loads all eight CVE feeds (tens of minutes). Then the `cpe` lock connection gets `53300 too many clients` (CR-003), or PostgreSQL restarts. The process exits 1, never tries `oval` or `msrc`, and the exit code no longer shows that `cve` succeeded. Inside `Run`, a failed `RecordSuccess` after a committed load also skips the remaining items.
- **Recommendation:** in the `all` loop, log the error with its source, count it as a failed unit, continue, and map the outcome through `ingestOutcome` (exit 3 when something loaded). Inside `Run`, count a status-write failure as a failed item while the connection is still usable.
- **Verdict:** CONFIRMED. Reported by R2; R1 noted it but judged it acceptable.

#### CR-006: Concurrent `ingest` processes race in `db.Prepare`
- **Location:** `internal/db/prepare.go:47-70`; `cmd/vulnfeed/ingest.go:53`
- **Evidence:** every `ingest` runs `Prepare` before taking its per-source lock. In one transaction, with nothing serializing it, `Prepare` runs `ALTER DEFAULT PRIVILEGES`, `CREATE SCHEMA IF NOT EXISTS`, `GRANT USAGE` and `GRANT SELECT ON ALL TABLES` over all five schemas. The spec and design support concurrent runs of different sources. `TestLockDifferentSources` calls `ingest.Run` directly, so it never runs two `Prepare` calls at once.
- **Failure scenario:** two timers start `ingest cve` and `ingest oval` in the same second. The second `Prepare` fails with `tuple concurrently updated` (steady state, GRANT rewriting the same catalog row) or `duplicate key … pg_namespace_nspname_index` (fresh database). That run exits 1 having loaded nothing.
- **Recommendation:** start `Prepare`'s transaction with `SELECT pg_advisory_xact_lock(<reserved key>)`. Add an integration test that runs two `Prepare` calls concurrently in a loop.
- **Verdict:** PLAUSIBLE: the code path is confirmed, but the PostgreSQL error was not reproduced. Reported by R2.

#### CR-007: `http.Server` sets only `ReadHeaderTimeout`
- **Location:** `cmd/vulnfeed/serve.go:31,162`
- **Evidence:** `srv := &http.Server{Handler: h, ReadHeaderTimeout: readHeaderTimeout}`. There is no `IdleTimeout`, `ReadTimeout` or `WriteTimeout`, and `MaxHeaderBytes` defaults to 1 MiB. The reason `WriteTimeout` was left unset (`add-cursor-pagination` design: a slow first request, the 114 s CPE build) went away with `speed-up-cpe-matching` (0.42 s).
- **Failure scenario:** a local client, or the LAN when bound to `0.0.0.0` on purpose, holds thousands of idle keep-alive connections or reads very slowly. Goroutines, buffers and file descriptors are exhausted.
- **Recommendation:** set `IdleTimeout` (for example 120 s), `MaxHeaderBytes` (for example 64 KiB) and a generous `WriteTimeout` (for example 60 s). Huma already caps the one request body.
- **Verdict:** CONFIRMED. Reported by R7.

#### CR-008: Upstream fetch paths without timeouts hang `ingest` while holding the source lock
- **Location:**
  - `internal/source/oval/fetch.go:13-16` (acknowledged in `add-oval-module` D3);
  - goval v0.15.3 `fetcher/util/fetcher.go:145-175`;
  - go-cve v0.16.2 `fetcher/fetcher.go:110-140`;
  - go-cpe v0.10.0 `fetcher/nvd/nvd.go:201-207`;
  - go-cve `fetcher/jvn/jvn.go:292`.
- **Evidence:**
  - **goval:** `&http.Client{}` has no `Timeout`. Its "Timeout Fetching" timer starts after `wg.Wait()` (line 145 vs 148), so it never fires.
  - **GHCR:** go-cpe's GHCR fetch uses `context.TODO()` with oras' default client, which has no timeout.
  - **Records:** D3 records the goval half as a known limit; the GHCR half is not recorded anywhere.
- **Failure scenario:** a server or proxy stops sending mid-body. `ingest` blocks forever holding the per-source advisory lock, and every later run (cron) logs "already being ingested" and returns Busy until someone kills the process.
- **Recommendation:** at `ingest` startup (in `SetUpstreamSettings`, which fits the "globals set once at ingest" invariant), replace `http.DefaultTransport` with one whose `DialContext` wraps each connection in an idle read deadline (for example 2 minutes) and which sets `ResponseHeaderTimeout`. goval without a proxy, oras, and go-cve's proxy path all inherit it. The proxy branches that build a bare `&http.Transport{}` (goval, go-cve JVN) also need a per-item watchdog.
- **Verdict:** CONFIRMED (upstream read at the pinned tags). Reported by R7; R5 noted the accepted goval half.

#### CR-009: go-cpe's NVD GHCR fetch ignores `ingest.http_proxy`
- **Location:** go-cpe v0.10.0 `fetcher/nvd/nvd.go:200-210`; `internal/ingest/upstream.go`; `deploy/compose.yaml` (`VULNFEED_INGEST_HTTP_PROXY`); `docs/architecture/06-ARCHITECTURE.md` (the `http-proxy` row: "all three fetchers")
- **Evidence:** `remote.NewRepository("ghcr.io/vulsio/vuls-data-db:"+tag)` and `oras.Fetch`, with no proxy branch; `grep -i proxy` on the file finds nothing. go-cve's `FetchFromGHCR`, go-cpe's `util.go` and goval's `FetchFeedFiles` do read `http-proxy`.
- **Failure scenario:** on a network whose only egress is the proxy, `ingest cpe` fails the default-enabled `nvd` feed while `vuls` and `jvn` work. Where direct egress exists, that fetch quietly goes around the proxy.
- **Recommendation:** when `ingest.http_proxy` is set, `ingest` also exports `HTTPS_PROXY`/`HTTP_PROXY` before the first HTTP call (`ProxyFromEnvironment` caches the environment). Correct the `06-ARCHITECTURE.md` row through the change's `sync-docs` follow-up.
- **Verdict:** CONFIRMED. Reported by R7.

#### CR-010: MSRC: a 1 MB download can drive ingest to several GB
- **Location:** `internal/source/msrc/decode.go:42-55`; `internal/source/msrc/fetch.go:31-33,158`; `internal/source/msrc/load.go:151`
- **Evidence:**
  - Go 1.27's `encoding/json` runs on `jsontext`, which keeps everything from the last token onward in its buffer: the whitespace before the next token, or a whole value. R6's probe outside the repo measured:
    - 256 MiB of whitespace (265 KB gzipped): 1,027 MiB allocated, 682 MB peak RSS;
    - one 256 MiB string: 1,283 MiB allocated, 950 MB peak RSS;
    - at the real 1 GiB cap: about 4 GB RSS.
  - `add-msrc-module` D3 claims "Memory: bounded by one record plus a COPY batch", but only the 1 GiB file cap bounds a record.
- **Failure scenario:** the file at `sources.msrc.ref` (data follows `main`; the spec treats it as untrusted) carries one huge record or a long whitespace run. Ingest allocates GBs and can be OOM-killed, starving PostgreSQL on a small host. The normal peak is 31 MB.
- **Recommendation:** add a per-record byte budget (for example 16 MiB; today's largest record is about 68 KB). A counting reader under the decoder fails `records.Next` when `bytesRead - dec.InputOffset()` exceeds it. Keep the 1 GiB file cap.
- **Verdict:** CONFIRMED (measured). Reported by R6.

#### CR-011: `make test-integration` cannot finish
- **Location:** `internal/source/msrc/load_integration_test.go:285-288,314-334`; `Makefile` (`test-integration`); `.github/workflows/ci.yml` (job `integration`)
- **Evidence:** `TestLoadFailureKeepsRows/oversized_file` feeds `[` plus 1 GiB of whitespace.
  - **Without `-race`:** it passes in 1.88 s.
  - **With `-race`** (both the Makefile and CI pass it): it times out (`panic: test timed out after 5m0s`, RSS about 4 GB).
  - **Root cause (R6):** `jsontext`'s `consumeWhitespace` keeps the whole whitespace run in its buffer. `gzip.Reader` yields at most 32 KiB per read, so about 32K fetches each self-copy a buffer that averages 512 MiB. The compiler elides a self-copy normally, but under `-race` it calls `runtime.slicecopy`, which instruments the full range. That comes to about 16 TiB of shadow-memory updates.
  - **Records:** `09-VALIDATION-PLAN.md` records about 1,274 s for this subtest and calls it "a test-budget defect for its own change". No change is in flight.
- **Failure scenario:** every `make test-integration`, and the CI `integration` job from the first push, fails. The timeout panic skips `t.Cleanup`, so with Ryuk disabled every PostgreSQL container alive at that moment is left behind.
- **Recommendation:** make the decompressed cap injectable (a field defaulting to the constant) and run this subtest with about 1 MiB; `fetch_test.go`'s `TestDownloadLimits` already covers the 1 GiB value. Add `-timeout 30m` to both commands as a backstop.
- **Verdict:** CONFIRMED (reproduced by R6; see §3). Reported by R6 and R8.

#### CR-012: OVAL reads that span several statements can serve a half-replaced root or skip page items
- **Location:** `internal/source/oval/pages.go:60-68,138-159,174`; `internal/source/oval/store.go:210-212`; `internal/source/oval/lists.go:172-186`; `docs/architecture/02-REQUIREMENTS.md:65`
- **Evidence:**
  - `InsertOval` replaces a root in one transaction, but no reader runs in one snapshot. `PackagePage` runs `matchingDefinitions` on the pool, then a GORM `Find` plus seven `Preload` statements, each its own statement under READ COMMITTED. goval's `GetByCveID` and `GetAdvisories` do the same.
  - The code admits part of this: `// a definition replaced between the reads is left out`.
  - `02-REQUIREMENTS.md:65` claims "Readers see a root either old or new".
- **Failure scenario:** a daily `ingest oval` commits `redhat/9` while a scanner pages `openssl`.
  - **Commit between `Find` and `Preload("AffectedPacks"/"Advisory")`:** the old definitions come back with `affectedPackages: []` and `cves: []`, which a client can read as "not affected".
  - **Commit between `matchingDefinitions` and `loadDefinitions`:** the page drops every item but still returns `nextCursor`, so the walk silently skips up to `limit` definitions.
- **Recommendation:**
  - Run the page's ID query and GORM load in one read-only REPEATABLE READ transaction.
  - For goval-driver reads, compare `GetLastModified` before and after and retry once, or move `ByCve` to our own snapshot read held to upstream by a test.
  - Add a read-during-reload integration test, like msrc's `TestLoadReadsDuringLoad`.
  - Correct `02-REQUIREMENTS.md` through `sync-docs`.
- **Verdict:** CONFIRMED (mechanism; the window is milliseconds per commit). Reported by R5.

#### CR-013: A Canonical phrase change would empty every Ubuntu package and still record `ok`
- **Location:** `internal/source/oval/ubuntu.go:223-225`; `internal/source/oval/load.go:71-73,94-103`
- **Evidence:** an unknown phrase logs `Failed to detect patch status.` and yields no package. The D6 empty-load check counts definitions, not packages. This is exactly the O8 failure mode, where 0 of 947,580 jammy criteria matched and the load reported success. The only guard named in `add-oval-module` D15 Risks is a manual count during TEST-019.
- **Failure scenario:** Canonical changes its phrasing again. 22.04 and 24.04 (947,539 and 562,279 package rows) are replaced by definitions with no packages, and `/v1/sources` shows `ok`. `listOvalByPackage` answers empty pages, and the log gets about a million warnings per release.
- **Recommendation:** extend D6 with a package floor per family: fail before any write when a release holds definitions but zero affected packages. Alternatively, set a threshold on the share of unrecognised phrases, counted in the ported converter. Summarise the per-criterion warning.
- **Verdict:** CONFIRMED. Questions the scope of D6 and D15. Reported by R5.

#### CR-014: Each Red Hat reload leaves orphan `components` rows
- **Location:** `internal/source/oval/load.go:78-82`; goval v0.15.3 `db/rdb.go:444-466`; gorm v1.25.7 `callbacks/delete.go` (`DeleteBeforeAssociations`) and `schema/utils.go:123-132`
- **Evidence:** `InsertOval` deletes old advisories with `Select(clause.Associations).Unscoped().Delete(chunk)`. For the nested `Resolution` delete, GORM builds the `Components` condition from an empty model: `GetIdentityFieldValuesMap` skips zero keys, the condition is `IN ()`, and `withoutConditions` skips the delete. Only `models/redhat` fills `Component.ResolutionID`. The reload test checks definitions only.
- **Failure scenario:** every `ingest oval` of `redhat/8` and `redhat/9` leaves the previous load's components behind, so `oval.components` grows with each daily load. No read is affected.
- **Recommendation:** confirm with an integration test (load `redhat/9` twice, count components whose resolution is gone). If confirmed, delete the orphans in `load` after `InsertOval`, as the ingest role. That writes goval's tables beyond its API, which is an owner decision to record under ADR-001's bounded couplings.
- **Verdict:** PLAUSIBLE: traced through pinned GORM and goval, not run. Reported by R5.

#### CR-015: CVE advisory lists put advisory IDs inside `cveIds`
- **Location:** `internal/source/cve/advisories.go:34-39`
- **Evidence:** `advisoryList` copies upstream's map without filtering. go-cve's Cisco fetcher stores the advisory ID as `CveID` when an advisory has no CVE, and Palo Alto stores `PAN-SA-…`. `speed-up-cpe-matching` counted 267 of 7,132 Cisco rows and 111 of 601 Palo Alto rows like this, and its D7 left the advisory lists untouched. No test covers a CVE-less advisory.
- **Failure scenario:** `GET /v1/cves/advisories/cisco` returns `{"advisoryId":"cisco-sa-foo","cveIds":["cisco-sa-foo"]}`, against the documented "The CVEs the advisory covers". An SDK client that calls `getCve` with one of these IDs gets a 422.
- **Recommendation:** keep only IDs that match the CVE pattern (the rule the ID and CPE lists already use). Decide in the spec whether an advisory left with no CVE is dropped or listed with an empty `cveIds`.
- **Verdict:** CONFIRMED. Reported by R3.

#### CR-016: `GET /v1/sources` answers 503 before the first ingest and logs nothing
- **Location:** `internal/status/endpoint.go:66-71`; `internal/status/store.go:73-78`; `internal/db/prepare.go:14-16`
- **Evidence:** only `ingest` creates `meta.source_status`. `List` passes 42P01 through, and the handler maps every error to `503 "the database cannot be read"`. It has no logger, so the cause is dropped. Every source module treats 42P01 as "never loaded"; `status` does not.
- **Failure scenario:** after a fresh `podman compose up` (ingest sits behind a profile), `/v1/sources` answers 503 while `/readyz` answers 200 and the data endpoints answer empty. The spec's state for every item here is `never-loaded`. A missing grant (42501) also gives a 503 with nothing logged.
- **Recommendation:** treat `db.IsUndefinedTable` as zero records, so every item is `never-loaded` or `disabled`. Give the endpoint a logger and log other errors.
- **Verdict:** CONFIRMED. Reported by R1.

#### CR-017: `listCpes` path parameters unvalidated
- **Location:** `internal/source/cpe/api.go:35-36`; `internal/source/cpe/lists.go:26,178-187`; `internal/source/cpe/rows.go:60`
- **Evidence:** `vendor` and `product` have no `maxLength` and no pattern. `/v1/cpes/a%00b/c` reaches SQL as `"a\x00b"`, and PostgreSQL rejects NUL and invalid UTF-8 (22021), which is not classified as unreachable, so the answer is a 500 plus an ERROR log. An unknown pair caches a non-nil empty list in the LRU, which is bounded by entry count (128), not by bytes. The columns are `varchar(255)`.
- **Failure scenario:** any client can produce 500s and ERROR lines at will. 128 distinct pairs of about 1 MB each pin about 128 MB of keys, which pushes past the 512 MB budget (O6).
- **Recommendation:** `maxLength:"255"` on both parameters; reject NUL and invalid UTF-8 with a 422 (or answer an empty page without a query); do not cache empty pair lists. Adding `maxLength` changes the OpenAPI output.
- **Verdict:** CONFIRMED (the code path; the PostgreSQL error code is standard but was not run). Reported by R4.

#### CR-018: `searchCpes` has no concurrency cap and ignores cancellation
- **Location:** `internal/source/cpe/search.go:37,70-96`
- **Evidence:** each request ranks all 2.09M titles: 0.77 to 0.84 s of wall time on 8 cores at 128 characters (`add-cpe-module` `measurements.md`), about 6 CPU-seconds. There is no semaphore, and the loop never checks `ctx.Err()`. go-edlib allocates per comparison.
- **Failure scenario:** two concurrent maximal searches per second saturate an 8-core host. Every endpoint slows, `/readyz` included, and a disconnected client's scan runs to the end.
- **Recommendation:** a small search semaphore acquired with `ctx` (answer 503 or 429 when full) and `ctx.Err()` checks per chunk. Optionally, a local Jaro that reuses buffers, held equal to go-edlib by a test.
- **Verdict:** CONFIRMED. Reported by R4.

#### CR-019: Four e2e security checks can pass vacuously
- **Location:** `deploy/e2e.sh:89-93,124-133,286-288`
- **Evidence:**
  - `bash -c "! $ENGINE run --rm --entrypoint git localhost/vulnfeed:local --version >/dev/null 2>&1"` passes if the run fails for any reason; the shell check does the same.
  - The "serve holds no ingest credentials" check inspects `$serve_id` with no check that it is non-empty.
  - `pg_port=$(compose port … || true)` passes whenever `compose port` errors.
  - `! curl -s --max-time 3 …` passes on a timeout, and SKIPs when no address is found.
- **Failure scenario:** a renamed compose service, or a podman-compose without `port`, keeps the NFR-005/ADR-008 checks green while serve's environment or the published ports regress.
- **Recommendation:**
  - Assert `serve_id` is non-empty, and that the serve DSN variable is present.
  - Fail when `compose port` errors.
  - Require curl exit 7 (connection refused).
  - Pair each negative image check with a positive run of the same image (`--entrypoint /vulnfeed version`).
- **Verdict:** CONFIRMED. Reported by R8.

#### CR-020: "A busy source does not stop the others" has no test
- **Location:** `cmd/vulnfeed/ingest_integration_test.go:100-115`
- **Evidence:** the comment names the scenario, but the body injects `s.Fail("a", errors.New("feed missing"))` and holds no lock. The order of sources is not asserted either.
- **Failure scenario:** a regression that treats a busy source as fatal in `ingest all` passes every test. TEST-016 is marked passed on single-source runs only.
- **Recommendation:** hold the source's advisory lock from a second connection (as `lock_integration_test.go` does), run `ingest all`, and assert exit 3, that the other source loaded, and the order.
- **Verdict:** CONFIRMED. Reported by R8.

#### CR-021: Per-source `stale_after` wiring is never asserted end to end
- **Location:** `cmd/vulnfeed/modules.go:79`; `cmd/vulnfeed/modules_test.go`; `internal/status/derive_test.go`
- **Evidence:** config parsing, each `Source.StaleAfter()` and `Derive` are unit-tested separately, but nothing asserts `StaleAfter: src.StaleAfter()` in `newSources`. `TestDerive` has no case where a source threshold shorter than the global one makes an item stale.
- **Failure scenario:** a wiring regression makes `sources.<x>.stale_after` silently ignored, and `/v1/sources` reports `ok` past the operator's threshold. This affects eight `service-config` scenarios.
- **Recommendation:** assert each status item's `StaleAfter` in `modules_test.go`, and add a `Derive` case: a 48 h source threshold, a 7-day global and a 3-day-old load gives `stale`.
- **Verdict:** CONFIRMED. Reported by R8.

#### CR-022: Store, error and cache code copied three or four times, and diverging
- **Location:** `internal/source/{cve,cpe,oval,msrc}/{version.go,store.go,api.go}`; `internal/source/cve/lists.go` vs `cpe/lists.go`; `internal/source/cve/order.go` vs `oval/order.go`
- **Evidence (measured by R1):**
  - `versionFrom` and `upstreamVersion`: 4 copies.
  - `driver`, `openReadOnly`, `openCause`: 3 copies; `readPool`: 4; `readFailure`: 3; `Close`: 4. That is about 70 to 90 lines per module.
  - `unavailable` and `readError`: 4 copies, plus the `r == nil` guard in 13 handlers.
  - The lists caches of `cve` and `cpe` differ in 28 renamed lines.
  - CVE-ID ordering has two algorithms (regex plus digit-string compare vs `strconv.Atoi`), and the CVE pattern literal appears in at least 5 places.
  - Divergence: OVAL's `readError` passes `huma.StatusError` through; the others answer 500.
  - `add-cpe-module` D16 itself says "Better once a third user exists; OVAL is that user."
- **Failure scenario:** each fix in CR-003 and CR-033, and each new source, needs four hand edits. A missed copy makes the modules answer the same failure with different statuses.
- **Recommendation:** lift the shared pieces into packages outside `internal/source`, since archtest treats every directory under it as a module. Those packages must import no `vulsio`/`gorm` package and no module, and are listed in `archtest.SharedPackages` and depguard's shared rule:
  - `internal/buildinfo.ModuleVersion`;
  - `api.Unavailable`/`api.ReadError`;
  - a generic stamp-scoped cache;
  - `internal/cveid` (pattern and compare);
  - a generic lazy opener.

  Linkname drivers, masks, mappers and DTOs stay per module.
- **Verdict:** CONFIRMED (measured). This questions `add-cpe-module` D16 and `add-oval-module`'s "copied, not lifted"; that is an owner decision. Reported by R1.

### 5.4 Low

#### CR-023: `/v1/sources` `lastError` can name the database host, database and user
- **Location:** `internal/ingest/redact.go:59-66`, `run.go:105`; `internal/status/endpoint.go:103`.
- **Evidence:** go-cve's `OpenDB` error carries `dbpath: <dsn>`. The redactor removes only the userinfo and `password=`, leaving `postgres://REDACTED@db.internal:5432/vulnfeed?search_path=cve`, or `host=… user=…` in keyword form. The endpoint returns `lastError` verbatim, while its own 503 path hides hosts and roles on purpose.
- **Recommendation:** redact the whole `dbpath:` value and every form of the ingest DSN, or decide explicitly that host names are acceptable in `lastError`.
- **Verdict:** PLAUSIBLE. R2. Combined with CR-024, this is readable from a browser page.

#### CR-024: No Host-header check: DNS rebinding gets around the loopback default
- **Location:** `internal/api/api.go:37-59`; `cmd/vulnfeed/serve.go:162`.
- **Evidence:** nothing validates `r.Host`. ADR-008's mitigation is the bind address alone.
- **Failure scenario:** a page the operator opens rebinds its hostname to 127.0.0.1 and reads `/v1/*`, including `lastError` (CR-023), or drives CR-018.
- **Recommendation:** when `server.listen` is loopback, accept only `localhost`, `127.0.0.1` and `[::1]` Host values, and answer 421 or 403 otherwise. Making it configurable would add a config key, which is an owner decision.
- **Verdict:** CONFIRMED (mechanism). This is a gap in ADR-008's mitigation, not a contradiction of it. R7.

#### CR-025: forbidigo's global-viper pattern misses some mutating functions
- **Location:** `.golangci.yml:104`.
- **Evidence:** at viper v1.21.0 these are not matched: `MustBindEnv`, `AddRemoteProvider`, `AddSecureRemoteProvider`, `ReadRemoteConfig`, `WatchRemoteConfig`, `DebugTo`.
- **Recommendation:** forbid `^viper\.\w+$` and allow `viper.New`.
- **Verdict:** CONFIRMED. R2.

#### CR-026: Upstream-import ban covers only three packages; archtest has no upstream rule
- **Location:** `.golangci.yml:79-99`; `internal/archtest/archtest.go:27,96-108`.
- **Evidence:** depguard bans `vulsio`/`gorm` only in `internal/{api,ingest,status}`, so `cmd/vulnfeed`, `internal/db` and `internal/config` could import upstream models (ADR-003). archtest's shared-package rule repeats what the compiler's cycle check already guarantees, and the shared set is a hand-kept list.
- **Recommendation:** an archtest rule that only `internal/source/<x>/…` may import `vulsio`/`gorm`, with the shared set derived rather than listed.
- **Verdict:** CONFIRMED. R1.

#### CR-027: The idle lock connection can be dropped, losing the source lock silently
- **Location:** `internal/ingest/run.go:65-81`.
- **Evidence:** the connection holding the session advisory lock is idle while an item loads (minutes).
- **Failure scenario:** `idle_session_timeout` or a middlebox ends the session, so a second run of the same source starts concurrently.
- **Recommendation:** set `idle_session_timeout=0` in the lock connection's `RuntimeParams`, and optionally check the lock before each item.
- **Verdict:** PLAUSIBLE. R2.

#### CR-028: `dbtest.Start` leaks the container when startup fails
- **Location:** `internal/db/dbtest/dbtest.go:55-81`.
- **Evidence:** `t.Cleanup(… Terminate …)` is registered after `t.Fatalf`, but `tcpostgres.Run` (v0.45.0) returns a container together with a wait-strategy error. Ryuk is disabled, and the context has no deadline.
- **Recommendation:** call `testcontainers.CleanupContainer(t, ctr)` before checking `err`, and run `Run` under a timeout.
- **Verdict:** CONFIRMED. R2, R8.

#### CR-029: Linkname signature drift is not caught; comments and TEST-021 claim it is
- **Location:** `internal/source/cve/driver.go:17-19`, `driver_test.go:10-14`; the TEST-021 row of `09-VALIDATION-PLAN.md`.
- **Evidence:** `//go:linkname` binds by symbol name only, so only a rename fails the link. `TestNewDBName` checks only `Name()`, and `TestMatchRowLinkname` ORs the three return values together.
- **Failure scenario:** after an upstream bump that adds a parameter to `newDB`, the link still succeeds and runs with undefined behaviour.
- **Recommendation:** hash or compare the signatures of `newDB`, `filterCveDetailByCpeURI`, `match` and `isSamePartVendorProduct` (and `cpe`/`oval` `newDB`) from the pinned module source, as `TestReleaseRulesMatchUpstream` does. Fix the comments; TEST-021 is reworded via `sync-docs`.
- **Verdict:** CONFIRMED. R3.

#### CR-030: Four go-cve `Insert*` leave an open transaction on a mid-stream error
- **Location:** `internal/source/cve/load.go:17-20,39-52`; `add-cve-module` design.md:90.
- **Evidence:** at v0.16.2, `InsertEuvd`, `InsertCisco`, `InsertPaloalto` and `InsertFortinet` return on an iterator error without `tx.Rollback()`. The design says "every `Insert*` rolls back on error". The connection stays idle in transaction, with the feed's rows deleted but uncommitted, until `ingest` exits; the data survives only because the process ends.
- **Recommendation:** correct the comment and the design, add this to the go-cve bump checklist in `CLAUDE.md`, and keep it in mind for the CR-002 wrapper.
- **Verdict:** CONFIRMED. R3.

#### CR-031: CVE lists filter by prefix, cursors by the full pattern
- **Location:** `internal/source/cve/ids.go:138`, `cpe_rows.go:185`, `order.go:13,51-55`.
- **Evidence:** lists keep `HasPrefix(id, "CVE-")`, but `cveOrder.Valid` requires `^CVE-\d{4}-\d{4,}$`.
- **Failure scenario:** a page that ends on a malformed ID gets a `nextCursor` that answers 422, and the walk stops.
- **Recommendation:** filter with the full pattern.
- **Verdict:** PLAUSIBLE (real data not checked). R3.

#### CR-032: A single missing CVE table mid-read is treated as "never migrated"
- **Location:** `internal/source/cve/ids.go:127-131`, `cpe_rows.go:152-154`.
- **Evidence:** the first 42P01 returns empty, after earlier tables may already have streamed rows, and the result is cached.
- **Failure scenario:** after an upstream bump, `serve` is deployed before `ingest` migrates, and `listCveIds` answers an empty 200 until the next load.
- **Recommendation:** decide "never migrated" once, from the stamp; inside a build, a 42P01 is an error and is not cached.
- **Verdict:** PLAUSIBLE. R3.

#### CR-033: Cancelled requests are logged at ERROR and answered 500
- **Location:** `internal/source/*/api.go` (`readError`); `internal/source/cve/store.go:113-116`; `internal/db/pgerr.go:47-49`.
- **Evidence:**
  - `ctx.Err()` reaches `readError` and is logged as "reading … failed" at ERROR.
  - `context.DeadlineExceeded` implements `net.Error`, so `IsUnreachable` counts a deadline as "cannot be reached".
- **Recommendation:** return early on `context.Canceled` (log at DEBUG), and check `DeadlineExceeded` before the `net.Error` branch.
- **Verdict:** CONFIRMED. R1, R3.

#### CR-034: CPE cache stamp issues
- **Location:** `internal/source/cpe/load.go:200-209`, `lists.go:98-119,133-146`.
- **Evidence:**
  - The stamp advances only after the commit check and `UpsertFetchMeta` succeed, so a committed insert followed by a failed check leaves the caches on the old data.
  - `lookup` resets on any stamp that is not equal, including an older one, which discards a newer build.
- **Recommendation:** include `max(id)` in the stamp, and only ever move the built stamp forward.
- **Verdict:** PLAUSIBLE. R4.

#### CR-035: The CPE commit check ignores the row count
- **Location:** `internal/source/cpe/load.go:55-66,108-125`.
- **Evidence:** `fetched` is compared only with zero. Upstream's `ConvertToModels` can drop rows silently, for example on vuls titles that repeat.
- **Recommendation:** fail when `total < fetched` for `nvd` and `vuls`, and report "inserted X of Y". Fix the error text for the case where every row is dropped.
- **Verdict:** PLAUSIBLE. This questions the `add-cpe-module` Risks entry "vuls titles repeated". R4.

#### CR-036: The MSRC unchanged-commit skip ignores our code version
- **Location:** `internal/source/msrc/load.go:49-56`, `migrate.go:31-35`.
- **Evidence:** `load_meta` holds only `commit_sha`, and records are stored as our decoded struct.
- **Failure scenario:** after a windows-vuln-feed bump that adds a field, the next ingest skips, and the field stays empty until upstream commits new data. When `ref` is pinned to a SHA, that never happens.
- **Recommendation:** also store the code pin and schema version, and skip only when everything matches.
- **Verdict:** CONFIRMED. This questions `add-msrc-module` O8's skip rule, an owner decision. R6.

#### CR-037: MSRC `kbIds` documented "ascending", but sorted as strings
- **Location:** `internal/source/msrc/dto.go:74`, `load.go:176`; `api/openapi.yaml` (`kbIds`).
- **Evidence:** upstream calls `slices.Sort` on `[]string`, so `"5034441"` sorts before `"890830"`. Upstream's DFS also lists the start KB as superseding itself in a cycle.
- **Recommendation:** sort numerically in the mapper (or reword the description to "upstream's order"), and drop the KB itself from its own list. The wording change touches the OpenAPI description only, which is non-breaking.
- **Verdict:** CONFIRMED. R6.

#### CR-038: Upstream GHCR untar allows path traversal; git hardening exists only in the image
- **Location:** go-cve v0.16.2 `fetcher/fetcher.go:186`; go-cpe v0.10.0 `fetcher/nvd/nvd.go:252`; `cmd/vulnfeed/main.go`; `Dockerfile:38-46`.
- **Evidence:**
  - Both do `filepath.Join(dir, hdr.Name)`, and Go's `tarinsecurepath` defaults to 1. There is no `//go:debug` in the repo.
  - The D15 `GIT_CONFIG_*` mitigations are Dockerfile `ENV` lines only, so the host-binary route (NFR-004) runs without them.
- **Recommendation:**
  - Add `//go:debug tarinsecurepath=0` (and `zipinsecurepath=0`) to `main.go`, after confirming that the real GHCR artifacts use only local names.
  - Set the same git variables with `os.Setenv` in `ingest` before any fetch.
- **Verdict:** CONFIRMED. This sits within the accepted D15 threat model. R7.

#### CR-039: Containers run without `no-new-privileges`, `cap_drop` or a read-only rootfs
- **Location:** `deploy/compose.yaml`; `Dockerfile`.
- **Recommendation:**
  - `security_opt: ["no-new-privileges:true"]` and `cap_drop: [ALL]` on both services;
  - `read_only: true` on `vulnfeed`;
  - optionally a `mem_limit` on ingest.
- **Verdict:** CONFIRMED. R7.

#### CR-040: Role passwords pass through psql argv and can reach the server log
- **Location:** `deploy/initdb/10-roles.sh:15-16`; `deploy/sql/roles.sql`; `deploy/README.md`.
- **Evidence:** `-v ingest_password="$VULNFEED_INGEST_PASSWORD"` puts the password in argv. On the README's route for running against an existing PostgreSQL, a re-run fails at `CREATE ROLE`, and `log_min_error_statement = error` logs the statement with its password.
- **Recommendation:** read the passwords with `\getenv` in `roles.sql`, and guard each role with a `pg_roles` / `\gexec` existence check.
- **Verdict:** CONFIRMED. R7.

#### CR-041: `deploy/e2e.sh` interpolates an upstream package name into `bash -c`
- **Location:** `deploy/e2e.sh:224-230`.
- **Evidence:** `bash -c "[ -n '$oval_pkg' ] && …"`. `oval_pkg` comes from Alpine secdb data unfiltered, while every other value is regex-filtered or passed as `"$1"`.
- **Recommendation:** pass it as an argument.
- **Verdict:** CONFIRMED (low likelihood). R7.

#### CR-042: CI jobs lack `timeout-minutes`; `make check` is not CI; no `go mod tidy`/`verify` check
- **Location:** `.github/workflows/ci.yml`; `Makefile`; `CLAUDE.md`.
- **Evidence:**
  - No job sets `timeout-minutes`, so a stalled fetch in e2e can hold a runner for 6 hours.
  - `make check` (lint, test, hooks-test, spec) lacks CI's integration, e2e and `openspec validate` jobs, although `CLAUDE.md` says "same as CI".
  - Neither side runs `go mod tidy -diff` or `go mod verify`.
- **Recommendation:**
  - Set `timeout-minutes` per job.
  - Add `openspec validate` and `go mod tidy -diff` to `check`, and `tidy`/`verify` to the CI lint job.
  - Reword `CLAUDE.md`.
- **Verdict:** CONFIRMED. R7, R8.

#### CR-043: Amazon Linux plain-HTTP exposure is wider than D5 records
- **Location:** `internal/source/oval/fetch.go:47-50`; goval `fetcher/amazon/amazon.go`.
- **Evidence:**
  - Config accepts `amazon: ["1"]`, whose mirror list, mirrors, repomd and updateinfo are all plain HTTP.
  - AL2's `extras-catalog.json` is read with `io.Copy` and no cap.
  - `add-oval-module` D5 records only the AL2 extras-topic steering.
- **Recommendation:** reject amazon `1` at configuration load, or record it as a further exception. Add the AL2 memory denial-of-service to the D5 record and to `review-security-pass`.
- **Verdict:** CONFIRMED. R5.

#### CR-044: OVAL package-page cursors assume `definitionId` unique per root
- **Location:** `internal/source/oval/pages.go:36-40,123`; `internal/api/page.go:74-80`.
- **Evidence:** the cursor key is `definitionId` alone, and that uniqueness was only measured (D16). goval's SUSE path dedupes by it, which shows upstream does not treat it as a key.
- **Failure scenario:** a duplicate on a page boundary is skipped, and `listOvalByCve` disagrees with the package pages.
- **Recommendation:** check uniqueness per root at load, or add a tie-breaker to the key; add a fixture with a duplicate.
- **Verdict:** PLAUSIBLE. R5.

#### CR-045: Apache-2.0 attribution gaps
- **Location:** `internal/source/oval/pages.go:215-253`; `internal/source/oval/glue_*.go`; `third_party/goval-dictionary/README.md`; `Dockerfile`.
- **Evidence:**
  - `pages.go` copies goval's `major` and `filterByRedHatMajor` verbatim with no header, and is not listed in `third_party/`.
  - The `glue_*.go` files have no per-file notice (Apache §4(b)).
  - Neither image ships licence text (§4(a)).
  - goval has no NOTICE file.
- **Recommendation:** add headers and the README entry, and copy `third_party/` into both images. This overlaps phase 4's "bundled LICENSE and NOTICE" item.
- **Verdict:** CONFIRMED. R5.

#### CR-046: `newServeHandler`'s hand-written close cascade and one error message for every failure
- **Location:** `cmd/vulnfeed/serve.go:82-132`.
- **Evidence:** each `NewStore` failure closes the stores built so far by hand, and every `SourceDSN` error is reported as "not a valid PostgreSQL connection string".
- **Recommendation:** collect closers and close them in reverse; wrap the real error with the module name. Longer term, wire the modules in a loop.
- **Verdict:** CONFIRMED. R1.

#### CR-047: Shutdown swallows a second signal; an overrun exits 1
- **Location:** `cmd/vulnfeed/serve.go:64-66,158-182`.
- **Evidence:** `stop()` is deferred until `RunE` returns, so a second SIGINT during the 10 s `Shutdown` is ignored. On an overrun, `serve` returns `shutdown: context deadline exceeded` and exits 1, but `service-cli` says `serve` exits 0 after SIGTERM.
- **Recommendation:** call `stop()` once the first signal arrives. Whether an overrun is an error (exit 1) or a WARN with exit 0 is an owner decision against the spec wording.
- **Verdict:** CONFIRMED. R1.

#### CR-048: `getCvesBatch` can answer 400 and 413, which the contract does not declare
- **Location:** `internal/source/cve/api.go:84-93`; `api/openapi.yaml`.
- **Evidence:** Huma answers malformed JSON with 400 and an oversize body with 413, but the operation declares only 200, 422, 500 and 503.
- **Recommendation:** add both statuses to `Errors` and regenerate `api/`. This is additive.
- **Verdict:** PLAUSIBLE. R1.

#### CR-049: Loose or vacuous assertions in several tests
- **Location and evidence:**
  - `internal/db/prepare_integration_test.go:79,130-133`:
    - `TestServeCannotWrite` passes on any error; the SQLSTATE is not checked.
    - `TestPrepareIdempotent` compares only a map's size.
  - `internal/status/derive_test.go:47` checks a fixture the test built itself, so it cannot fail.
  - `internal/source/cve/list_integration_test.go:247` checks a count, not which record was kept.
  - `internal/api/api_test.go:79-81` checks only the 404 status, not problem+json.
  - The singleflight tests in `internal/source/{cve,cpe}/lists_test.go` sleep 50 ms, so they may never overlap.
- **Recommendation:** assert SQLSTATE 42501/25006 and `to_regclass IS NULL`; compare ACLs before and after; remove the dead check; assert IDs; use `assertProblem`; wait on an "entered" counter instead of sleeping.
- **Verdict:** CONFIRMED. R8.

#### CR-050: Hook test gaps
- **Location:** `.claude/hooks/test/run.sh`; `.claude/hooks/docs-sync-after-archive.sh`; `.claude/hooks/bash-guard.sh:43-47`.
- **Evidence:**
  - `run.sh` has no section 4: the docs-sync hook, which creates branches and worktrees, has no table tests.
  - bash-guard's pattern misses `podman pod stop|rm` and `podman network rm`.
- **Recommendation:**
  - Add scratch-repository cases for the docs-sync hook: an archive commit, a `sync-docs-*` archive skipped, a branch that already exists, and a command that is not a commit.
  - Extend the bash-guard pattern, with cases.
- **Verdict:** CONFIRMED. R8.

#### CR-051: OVAL failure-path status and readiness/reconnect recovery are untested
- **Location:** `internal/source/oval/load_integration_test.go`; `cmd/vulnfeed/readiness_integration_test.go`.
- **Evidence:**
  - The OVAL failure scenarios check rows, not the `unavailable` status or exit 1.
  - `/readyz` is never tested going from 503 back to 200.
  - `cve` and `cpe` reconnect after an outage is untested, while `msrc` and `oval` have TCP-forwarder tests for it.
- **Recommendation:** reuse the TCP-forwarder pattern; add a CLI-level test for an OVAL release the feed does not hold.
- **Verdict:** CONFIRMED. R8.

#### CR-052: Local-deployment scenarios "Entry point" and "Default file" have no test
- **Location:** `deploy/e2e.sh`.
- **Evidence:** compose overrides `command`, so the image's entry point is never exercised. e2e always sets `VULNFEED_CONFIG_FILE`, so the default file path is only checked statically. These are in addition to the four gaps `harden-e2e-checks` already lists.
- **Recommendation:** add both to `harden-e2e-checks`.
- **Verdict:** CONFIRMED. R8.

### 5.5 Info

- **CR-053:** the MSRC HTTP client follows any redirect, including https to http (`internal/source/msrc/fetch.go:64-74`). No credentials are sent. Refuse targets that are not https or are outside GitHub's hosts. R6.
- **CR-054:** a failed load of a library-versioned source records the current binary's version as `upstream_version` (`internal/ingest/run.go:88-91`). After an upstream bump whose first load fails, `/v1/sources` names a version that did not load the served data. Keeping the stored version on every failure is an owner decision about the spec wording. R2.
- **CR-055:** the CPE 512 MB cache budget (`add-cpe-module` O6) was measured once. Nothing enforces it: the LRU is bounded by entry count, and there is no `GOMEMLIMIT` in the image or compose. Set `GOMEMLIMIT`, and measure an LRU holding the 128 largest pairs. R4.
- **CR-056:** two drift-guard blind spots:
  - CVE `leafPaths` skips embedded structs of unexported types (latent; upstream embeds exported types only);
  - `TestOvalGolden`'s `dtoFixtures` has no `opensuse-leap` entry and no completeness check.

  R8.
- **CR-057:** the default DSNs fall back to `sslmode=prefer` (`internal/config/config.go:193-194`). TLS is OOS-006, so the fix is a README note recommending `verify-full` for remote hosts. R7.

## 6. Strengths to keep

- **Invariants enforced by tools:**
  - forbidigo confines the upstream viper globals to `internal/ingest/upstream.go`;
  - `serve` reaches upstream only through linknamed `newDB` + `OpenDB`, and the read-only role enforces it again at the database;
  - every operation's identity and the uniqueness of DTO names are checked when the API is built.
- **Drift guards that would fail:**
  - AST byte-range hashes of upstream code (the Fedora and Ubuntu ports, goval's release rules), read from the module cache;
  - field-coverage tests in both directions;
  - equivalence tests that hold our narrow SQL reads to upstream's own queries, with goval on SQLite as the oracle for the Debian rule.
- **Error hygiene:**
  - `openCause` strips the DSN that upstream repeats;
  - every `readError` logs the cause and answers a fixed message;
  - `/readyz` hides the ping error;
  - config errors never echo a DSN or proxy value;
  - ingest redaction works by structure and by value, including the encoded forms of passwords.
- **Ingest framework:**
  - the session advisory lock sits on a dedicated connection, released with `WithoutCancel`, and its SIGKILL release is tested;
  - statuses are outcome-only and derived when read, with an injected clock;
  - upserts are single statements.
- **Pagination:** a generic strict-after cursor that survives re-ingests; collation-independent ordering; cursors never reach SQL.
- **Ports:** every goval glue port matches upstream exactly apart from the documented changes (eight distros diffed). The D6 empty-load check turns upstream's silent skips into recorded failures.
- **MSRC fetch as a model path:**
  - its own client with a timeout;
  - compressed and decompressed caps that fail rather than truncate;
  - a strict 40-hex SHA check;
  - a validated and escaped ref;
  - downloads before the transaction, and a one-transaction DELETE plus COPY replace tested for eight failure kinds.
- **Deployment defaults:**
  - loopback bind and loopback publish;
  - required password variables;
  - PostgreSQL not published;
  - a distroless nonroot serve image without shell or git;
  - digest-pinned bases and version-pinned apt packages;
  - CI with `contents: read`, `persist-credentials: false`, no `pull_request_target` and SHA-pinned actions.
- **Tests:** no `t.Parallel` with shared globals, which are saved and restored; `dbtest` uses the real `initdb` and `roles.sql`; network-dependent behaviour is stubbed; hooks are bash 3.2 safe, with 81 table tests passing.

## 7. Rejected findings

None. Two reviewer observations were not raised as findings:
- `ingest` installs no signal handler. SIGTERM ends it at once, which is safe given the transactions and the session lock (R1).
- net/http's own errors are logged at INFO through `slog.SetDefault`, and there is no `X-Content-Type-Options: nosniff` header (R7).

These accepted risks were re-checked and not re-reported:
- the GHCR git filter driver (`add-cve-module` D15): its mitigations exist and are checked in e2e;
- Amazon Linux 2's plain-HTTP extras catalog (`add-oval-module` D5): the host is fixed, but see CR-043;
- goval's fetch timeouts (`add-oval-module` D3), now part of CR-008;
- SUSE partial releases;
- the `IsGoCPEDictModelV1` public-schema hazard (A-001).

## 8. Finding-to-proposal map

Every proposal below was written on the `hardening-proposals` branch (since fast-forwarded into `master` and deleted), in phase 4, ahead of the final pre-push step (`harden-e2e-checks`, then `review-security-pass`).

| Proposal | Findings | Owner decisions raised |
| --- | --- | --- |
| `fix-integration-test-budget` | CR-011, CR-028 | none |
| `harden-ingest-runs` | CR-001, CR-004 (ingest), CR-005, CR-006, CR-023, CR-027, CR-054 | host names in `lastError` (CR-023); version recorded on failure (CR-054) |
| `guard-empty-loads` | CR-002, CR-013, CR-030, CR-035 | empty loads fail for `cve`/`cpe` (D6 precedent); Ubuntu package floor (CR-013) |
| `bound-serve-database-access` | CR-003, CR-004 (serve), CR-032, CR-033 | role connection limit and `statement_timeout` values; revisits the `add-cve-module` pool risk |
| `harden-serve-http` | CR-007, CR-017, CR-018, CR-024, CR-047, CR-048 | OpenAPI additions (`maxLength`, 400/413); Host allow-list config; shutdown overrun exit code |
| `fix-oval-read-consistency` | CR-012, CR-014, CR-044 | deleting orphan rows in goval's tables (ADR-001 coupling) |
| `fix-api-data-edge-cases` | CR-015, CR-016, CR-031, CR-034, CR-036, CR-037 | CVE-less advisories dropped or listed (CR-015); MSRC skip rule (O8, CR-036) |
| `harden-ingest-fetch` | CR-008, CR-009, CR-010, CR-038, CR-043, CR-053 | timeout values; amazon `1` rejected or excepted (CR-043) |
| `harden-deployment-config` | CR-039, CR-040, CR-042 (CI), CR-045, CR-055, CR-057 | none expected |
| `lift-shared-module-code` | CR-022, CR-025, CR-026, CR-046 | reverses `add-cpe-module` D16 (copy over lift) |
| `strengthen-test-suite` | CR-020, CR-021, CR-029, CR-042 (`make check`), CR-049, CR-050, CR-051, CR-056 | none |
| `harden-e2e-checks` (extended) | CR-019, CR-041, CR-052 | none new |
| `review-security-pass` (updated) | cites this report for its code-review step | whether a second `/code-review` pass is still wanted |

Doc updates these findings imply (each goes through its change's `sync-docs-<name>` follow-up, never here):
- `06-ARCHITECTURE.md`: the `http-proxy` row (CR-009);
- `02-REQUIREMENTS.md:65`: "Readers see a root either old or new" (CR-012);
- `09-VALIDATION-PLAN.md`: the TEST-021 wording (CR-029);
- `add-cve-module` design.md:90: the rollback claim (CR-030), recorded in the archive and the `CLAUDE.md` bump checklist.

## Resolution (as of 2026-12-10)

The status of every high and medium finding at `master` `88dcb05`, checked against the code and the history. The findings above are unchanged. Statuses:

- **fixed**: the commit that fixed it, and a test or line at `88dcb05` that shows the fix in place;
- **obsolete**: fixed first, then the PostgreSQL code it was about was removed when storage moved to SQLite files (`owned-sqlite-storage`, `docs/superpowers/specs/2026-12-04-owned-sqlite-storage-design.md`); the line that replaced it is given;
- **open**: the defect is still there, with a GitHub issue labelled `code-review`.

The 22 findings: 17 fixed, 4 obsolete, 1 open. No finding is "won't fix": no document records such a decision. Every test named below passes at `88dcb05` (`go test -count=1 -run`).

| ID | Severity | Status | Evidence |
| --- | --- | --- | --- |
| CR-001 | high | fixed (`harden-ingest-runs`) | `f1c53dc`; `internal/ingest/source.go:157-163`; `TestSelectNoItems` (`internal/ingest/select_test.go:108`), `TestIngestOvalNoReleaseIsNothing` (`cmd/vulnfeed/ingest_test.go:599`) |
| CR-002 | high | fixed (`guard-empty-loads`), kept through the SQLite move | `8e206f3`, `3f18587` (cpe), `f2bb6e5`, `aadaadf` (cve); again in `79e1eee` (cpe) and `7320585` (cve); `TestLoadFileEmptyFetchFails` (`internal/source/cpe/load_test.go:428`, `internal/source/cve/load_test.go:922`), `TestLoadFileEmptyLoadFails` (`internal/source/cve/load_test.go:941`) |
| CR-003 | medium | obsolete | fixed in `802998a`, `28a5cbd`, `eab4aa9`, `7a8d793`, `394076b`; PostgreSQL removed in `c4abe1b`, `ab8406a`, `9ffca13`. Now each generation's read pool holds at most `readConns = 4` (`internal/store/reader.go:16`, `:324`), and a CVE batch at most `batchConcurrency` reads (`internal/source/cve/store.go:198`, `:261`). There is no per-query timeout on the SQLite reads |
| CR-004 | medium | fixed | ingest `0a75654`, serve `fb4da63`; `internal/ingest/run.go:179-185`, `TestRunRecoversPanic` (`internal/ingest/run_test.go:342`), `TestIngestPanicExit3` (`cmd/vulnfeed/ingest_test.go:620`), `TestBatchRecoversWorkerPanic` (`internal/source/cve/recover_test.go:50`). See the note below on `cpe` search |
| CR-005 | medium | fixed | `7d151c5`, `2653ca6`; `cmd/vulnfeed/ingest.go:69-77`; `TestIngestAllSourceStopsOthersRun` (`cmd/vulnfeed/ingest_test.go:655`), `TestRunStatusWriteFailsContinues` (`internal/ingest/run_test.go:379`) |
| CR-006 | medium | obsolete | fixed in `6724aea`; `internal/db` removed in `ab8406a`. Now each source takes its own file lock in `storage.dir` (`internal/store/lock_unix.go:22`), `TestTryLockOtherSourceIndependent` (`internal/store/lock_test.go:35`) |
| CR-007 | medium | fixed | `2725882`; `cmd/vulnfeed/serve.go:61-69`; `TestServeLimits` (`cmd/vulnfeed/serve_test.go:242`) |
| CR-008 | medium | fixed | `92128b8`, `c877603`; `internal/ingest/upstream.go:56-66`, `:155-183`; `TestStallMidBodyFails` (`internal/ingest/transport_test.go:111`), `TestStalledFetchFailsItem` (`internal/source/oval/load_test.go:1094`) |
| CR-009 | medium | fixed | `ac53153`, `373950c`; `internal/ingest/upstream.go:160-183`; `TestNVDFetchUsesProxy` (`internal/source/cpe/proxy_test.go:67`) |
| CR-010 | medium | fixed | `be815c3`, `bfbc98a`; `recordBudget` (`internal/source/msrc/decode.go:20`); `TestDecodeRecordBudget` (`internal/source/msrc/decode_test.go:155`) |
| CR-011 | medium | fixed | `f5d14de`, `38b8dae`, `d75aa9f`; `internal/source/msrc/source.go:67`; `TestLoadFileFailureKeepsCurrent` (`internal/source/msrc/load_test.go:387`); `-timeout 15m` (`Makefile:46`) |
| CR-012 | medium | fixed, kept through the SQLite move | `7fcb925`, `de49483`, `5a1dbec`; generations in `5a0ffa4`; `TestPackagePageDuringRepublish` (`internal/source/oval/store_test.go:383`), `TestCveLookupDuringRepublish` (`:391`) |
| CR-013 | medium | fixed | `23ce03c`, `6eb94d9`; carried into SQLite in `63433c2`; `TestLoadFileNoPackagesFails` (`internal/source/oval/load_test.go:648`), `TestUbuntuConvertUnknownPhrase` (`internal/source/oval/ubuntu_test.go:121`) |
| CR-014 | medium | obsolete | confirmed by test in `425c36e`, fixed in `8137f75`; oval's PostgreSQL path removed in `7e3ae55`. Now oval's own schema has no `components` table (`internal/source/oval/sql/schema.sql`), and old generations are collected (`internal/store/build.go:109`, `:176`) |
| CR-015 | medium | fixed | `ad79a3e`; `TestAdvisoryListKeepsCveIDsOnly` (`internal/source/cve/advisories_test.go:46`), `TestListCveAdvisoriesSkipsCveLess` (`:68`) |
| CR-016 | medium | fixed, kept through the SQLite move | `440041b`, `2291d1e`; status files in `f9b0cfa`, `3f838c3`; `internal/status/endpoint.go:83-85`; `TestListSourcesFreshDeployment` (`internal/status/endpoint_test.go:275`), `TestFilesListMissingDir` (`internal/status/files_test.go:174`) |
| CR-017 | medium | fixed | `01d8a1a`, `881455e`, `9d88405`; `internal/source/cpe/api.go:42-43`, `:67`; `TestListCpesImpossibleValues` (`internal/source/cpe/api_test.go:193`) |
| CR-018 | medium | fixed | `f1f410f`, `248fd74`; `searchSlots` (`internal/source/cpe/api.go:78`); `TestSearchBusy` (`internal/source/cpe/api_test.go:381`), `TestRankTitlesCancelled` (`internal/source/cpe/search_test.go:188`) |
| CR-019 | medium | **open**: issue "CR-019: three e2e security checks can pass vacuously" | three of the four checks remain: `deploy/e2e.sh:119-122` (`! $ENGINE run ...` passes when the run fails for any reason), `:199-205` (`! curl` passes on a timeout), `:579-581` (`serve_id` never checked non-empty). The fourth went with PostgreSQL (`9ffca13`). Its planned change, `harden-e2e-checks`, was withdrawn in `38af918` (`docs/architecture/08-IMPLEMENTATION-ROADMAP.md:229`) |
| CR-020 | medium | fixed | `4383580`; `TestIngestAllBusySourceExit3` (`cmd/vulnfeed/ingest_test.go:471`) |
| CR-021 | medium | fixed | `cdc9363`, `a70095f`; `TestSourcesStaleAfterPerSource` (`cmd/vulnfeed/modules_test.go:356`), `TestDerive` (`internal/status/derive_test.go:10`) |
| CR-022 | medium | fixed (`lift-shared-module-code`) | `4406fba`, `e7389b1`, `c55b168`, `5cc6dec`, `b5a2bd5` (its `internal/db` opener became `store.NewReader`, `internal/store/reader.go:121`); `TestModuleVersion` (`internal/buildinfo/buildinfo_test.go:11`), `TestReadError` (`internal/api/readerror_test.go:39`), `TestListsReuseThenDropOnNewStamp` (`internal/cache/lists_test.go:66`) |

Notes:

- **CR-004, not in the review's scope:** `cpe`'s title search ranks in worker goroutines (`internal/source/cpe/search.go:133`, added in `41f96a9` before the review) that do not recover a panic, so a panic there would end `serve`. The comment at `internal/source/cve/recover.go:12` ("Only this module starts goroutines in serve") is wrong. Tracked as the issue "cpe title search workers do not recover a panic (CR-004 follow-up)".
- The issues are opened by the owner (`gh issue create`, label `code-review`); each row names its issue's title until it can be linked by number.
- The low and info findings (CR-023 to CR-057) were not re-checked here. Several of them are about PostgreSQL code that no longer exists.
