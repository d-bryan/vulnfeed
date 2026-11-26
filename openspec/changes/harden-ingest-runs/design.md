# Design

## Context

See `proposal.md` (Why) and the findings it cites in `docs/reviews/2026-11-26-full-code-review.md`. The code involved, at master `d215b2c`:

- **Selection** (`internal/ingest/source.go:124-171`): `Select` returns `selectionErrorf("no item of source %s matches the selection")` whenever `matched` is empty (`:155-157`), even with no flag given. `oval`'s `Items()` lists only configured releases (`internal/source/oval/source.go:76-85`), so an `oval` with every release list empty has no item. `plan` turns the error into `usage(err)` for `all` and for a single source (`cmd/vulnfeed/ingest.go:99-107`, `:116-119`) before any database work (CR-001).
- **The item loop** (`internal/ingest/run.go:55-127`):
  - `src.Load` runs with no `recover` (`:102`; CR-004). The repository's only `recover` is in `internal/api/operations.go:30`.
  - A failed `RecordFailure` or `RecordSuccess` returns from `Run` (`:108-110`, `:120-122`), and so does a connect or lock error (`:65-76`).
  - The lock connection is a plain `pgx.Connect(ctx, o.IngestDSN)` (`:65`), idle while an item loads (CR-027).
  - `failVersion` is the binary's library version for a source without `LoadedVersioner`, and `""` (keep the stored one) for one with it (`:84-91`; CR-054).
- **`ingest` command** (`cmd/vulnfeed/ingest.go:61-70`): the target loop returns on the first `Run` error (CR-005). `ingestOutcome` (`cmd/vulnfeed/errors.go:48-58`) maps a `Result` to exit 0, 3 or 1.
- **Preparation** (`internal/db/prepare.go:40-75`): one transaction of `ALTER DEFAULT PRIVILEGES`, `CREATE SCHEMA IF NOT EXISTS`, `GRANT …` and `CREATE TABLE IF NOT EXISTS`, with nothing serializing two processes (CR-006).
- **Redaction** (`internal/ingest/redact.go:31-67`): removes URL userinfo, keyword `password=` and the known secret values. The same redacted text is logged and recorded (`run.go:105-108`), and `/v1/sources` serves `lastError` verbatim (`internal/status/endpoint.go:103`; CR-023).
- **Status store** (`internal/status/store.go:51-69`): `RecordFailure` keeps the stored `upstream_version` only when it is passed `""`.

The error texts a failed load can carry, read at the pinned versions:

- **Upstream `OpenDB`:** `"Failed to open DB. dbtype: %s, dbpath: %s, err: %w"`, with the source DSN as `dbpath`. It is in go-cve-dictionary v0.16.2 `db/rdb.go:109-124`, go-cpe-dictionary v0.10.0 `db/rdb.go:101-116` and goval-dictionary v0.15.3 `db/rdb.go:105-120`.
- **pgx v5.13.0 `pgconn`:** `ConnectError.Error()` begins ``failed to connect to `user=%s database=%s`:`` (`pgconn/errors.go:67-75`), and `perDialConnectError` adds `"%s (%s): %s"`, the address and the original host name (`:87-89`). Below those are Go's `net` errors (`dial tcp <addr>: …`, `lookup <host> …`).

## Goals / Non-Goals

**Goals:**
- Each finding in the proposal fixed inside `internal/ingest`, `internal/db`, `internal/status` and `cmd/vulnfeed`, with no source module touched and no OpenAPI change.
- Every new behaviour proved by a test that fails first: unit tests where no database is needed, and integration tests (testcontainers) otherwise.

**Non-Goals:**
- Recovering panics in goroutines that upstream starts itself. Examples: go-cve-dictionary v0.16.2's `fetcher/{nvd,mitre,jvn,cisco}` and `util/util.go`, go-cpe-dictionary v0.10.0's `fetcher/jvn`, `models/models.go` and `util/util.go`, and goval-dictionary v0.15.3's `fetcher/util/fetcher.go`. Go cannot recover a panic from another goroutine. Such a panic still ends the process with exit 2, and the godoc of `Run` and the design doc updates say so (D3). Fatal runtime errors (`concurrent map writes`, stack exhaustion, out of memory) cannot be recovered either.
- Checking the lock before each item, and TCP keepalives against middleboxes that drop idle connections. CR-027 lists the first as optional, and the proposal takes only `idle_session_timeout`. D5 covers what happens when the session is lost anyway.
- The serve half of CR-004 (`bound-serve-database-access`), empty-load detection (`guard-empty-loads`), fetch timeouts (`harden-ingest-fetch`) and signal handling in `ingest` (out of scope in the proposal).
- Races between one process's `Prepare` and another process's running load, such as a `GRANT SELECT ON ALL TABLES` against an upstream `AutoMigrate`. See Risks.

## Decisions

### D1. CR-001: a source with no item has nothing to ingest

`Select` checks `len(src.Items()) == 0` first:
- With `sel.Empty()`, it returns `nil, nil`. `Run` already logs `nothing to ingest` with the source and returns an empty `Result` for no items (`run.go:56-60`), so both `ingest oval` and `ingest all` go on, and the source adds nothing to the exit code.
- With a flag, it returns `selectionErrorf("source %s has no configured item", name)`. Today the message would be "source oval does not use --family" (`source.go:146-148`), which is wrong for a source that does use it but has nothing configured. The exit code stays 2.

`plan` keeps calling `Select` for every source before any database work, so a bad flag is still found first.

*Alternatives:* skip sources with no items in `plan`. That would put the rule in `cmd/vulnfeed`, and `Select`'s spec scenarios are in `internal/ingest`. Rejected.

*Tests:* `TestSelectNoItems` (`select_test.go`: no flag gives `nil, nil`, a flag gives a `*SelectionError` naming "no configured item"); `TestIngestAllOvalWithoutReleases` (`cmd/vulnfeed/ingest_test.go`, `plan(..., "all", Selection{})` with an OVAL config whose nine lists are empty, as the review recommends); `TestIngestOvalNoReleaseIsNothing` (integration: exit 0 and the INFO line).

### D2. CR-005: a stopped source counts and the loop goes on

- **`Result`** gains `Stopped int`: sources whose run ended with a run-level error. `Add` sums it.
- **`Run`** sets `Stopped: 1` in the `Result` it returns with every non-nil error, so the result describes itself. A busy source is still `Busy`, not stopped.
- **The `ingest` loop** (`cmd/vulnfeed/ingest.go:63-69`) no longer returns. On an error it logs ERROR `source run stopped; continuing with the next source` with `source` and `error`, and goes on.
- **`ingestOutcome`** counts `Failed + Busy + Stopped` as bad. `partialError` and the "nothing loaded" message both name the stopped count. The rule itself does not change: 0 when nothing is bad, 3 when something loaded, otherwise 1.
- **A single source** goes through the same loop, so a run that loaded items and then lost its connection exits 3 instead of 1. That follows the `service-cli` "Exit codes" requirement as written ("3 when some selected items succeeded and others failed"); today's 1 contradicts it. It is not an owner decision.

`Prepare` failing is still a plain error (exit 1) before any source runs (database-setup, "Database unreachable").

*Alternatives:* count a stopped source as one `Failed` item. That is simpler, but the message would say "N failed" for items that were never attempted. Rejected for clarity; the exit code is the same either way.

*Tests:* `TestExitCodes` (`errors_test.go`) gains `Stopped` rows; `TestIngestAllSourceStopsOthersRun` (integration, see D5 for how the stop is caused) checks the ERROR line, that the second source loads, and exit 3; `TestIngestStoppedSourceExit1` checks exit 1 when nothing loaded.

### D3. CR-004: a panic in `Load` is the item's failure

`Run` calls `Load` through a small helper, `loadItem(ctx, src, dsn, it) error`. Its deferred `recover` turns a panic into `*panicError{value any, stack []byte}`, taking the stack with `runtime/debug.Stack()` inside the deferred function, so it holds the panicking frames.
- **`Error()`** is `load panicked: <value>`. That text goes through redaction and is recorded like any other failure.
- **`Run`** finds the stack with `errors.As` and adds it to the ERROR line as `stack`. The stack goes through the log redactor too (D6), because a panic value or frame can quote a DSN.
- **The panic itself:** the module's own defers (`drv.CloseDB()` in `internal/source/{cve,cpe,oval}/load.go`) run as usual while the panic unwinds.

The godoc of `Source.Load` and of `Run` states the limit: only panics on the goroutine that calls `Load`.

*Alternatives:*
- Recover in each module: that is four copies, and it misses the next module. Rejected.
- Re-panic after recording: that is today's crash, plus one status row. Rejected, because ADR-006 says to skip and continue.

*Tests:* the fake gains `Panic(label string, v any)`. `TestRunRecoversPanic` (integration) checks that `b` is recorded with `load panicked`, that `a` and `c` succeed, that `b`'s rows are kept, and that the log line has `stack`. `TestIngestPanicExit3` (CLI) checks exit 3, not 2.

### D4. CR-005 inside `Run`: an unrecorded outcome fails only the item while the run still holds the source

After a failed `RecordSuccess` or `RecordFailure`:
- **The run still holds the source** (`!conn.IsClosed() && ctx.Err() == nil`): the item counts as `Failed`, an ERROR line names the item and the write error, and the loop continues. A loaded item whose success could not be written keeps its old status row, which the next run corrects (`add-ingest-framework` D13 already accepts this).
- **The connection is closed, or the context ended:** the item counts as `Failed`, and `Run` returns `fmt.Errorf("source %s: run stopped after %s: %w", …)` with `Stopped: 1`. A closed connection means the session, and with it the advisory lock, is gone (D5), so loading further items could overlap a second run.

`pgx.Conn.IsClosed()` (pgx v5.13.0 `conn.go:440`) reports `pgconn`'s closed state. `pgconn` closes the connection itself after a network or protocol error (`asyncClose`, `pgconn/pgconn.go:832`). A server-side SQL error, such as a constraint violation, leaves it open.

*Test:* `TestRunUnrecordedOutcomeContinues` (integration). The fake gains `AfterLoad(label, func(ctx, sourceDSN) error)`, a hook that runs after a successful load. For `b`, it adds `CHECK (feed <> 'b')` to `meta.source_status` as the ingest role, which owns the table. `RecordSuccess(b)` fails, the connection stays open, `c` loads and is recorded, and the result is `{Succeeded: 2, Failed: 1}`.

### D5. CR-027: the lock connection disables `idle_session_timeout`; a lost session stops the source

`Run` builds the lock connection with `pgx.ParseConfig(o.IngestDSN)`, sets `cfg.RuntimeParams["idle_session_timeout"] = "0"`, and connects with `pgx.ConnectConfig`. pgx v5.13.0 sends `RuntimeParams` as session defaults in the startup message (`pgconn/config.go:54`); `ConnectConfig` is at `conn.go:156`. The setting exists in PostgreSQL 18, with 0 meaning disabled: `postgresql.conf.sample` at `REL_18_STABLE`, `#idle_session_timeout = 0 # in milliseconds, 0 is disabled`. CON-002 pins PostgreSQL 18.7. Any role may set it for its own session: it is `PGC_USERSET` (`src/backend/utils/misc/guc_tables.c:2792` at `REL_18_STABLE`).

Only the lock connection gets it: the source DSN that upstream uses runs queries the whole time an item loads.

A session lost anyway, for example to a middlebox or an admin's `pg_terminate_backend`, is found at the next status write, and D4 then stops the source.

*Tests:*
- `TestLockSurvivesIdleSessionTimeout` (integration): `ALTER ROLE <ingest> SET idle_session_timeout = '1s'`, run as the container's superuser; a held item sleeps 2 s; a second `Run` is `Busy`; the first records its outcome.
- `TestRunStopsWhenSessionLost` (integration): for `a`, the `AfterLoad` hook calls `pg_terminate_backend` on the backend that holds the advisory lock of `LockKeys("fake")`, found through `pg_locks`. The ingest role may terminate its own role's backends. `b` is not loaded, `Run` returns an error, and the result is `Stopped: 1`.

The same hook also drives D2's CLI test, with source `s` stopped and `t` loaded.

### D6. CR-023: two redactors, and the recorded one also removes the database location (O1)

This implements the owner's decision O1 (a), 2026-11-26; see Owner decisions. `newRedactor` becomes `newRedactors(ingestDSN, httpProxy) (forLog, forRecord func(string) string)`:
- **`forLog`** is today's function, unchanged: secrets only. Logs keep the host, as `database-setup` "Passwords never appear in logs or errors" expects ("contains the host, port, database and role").
- **`forRecord`** is `forLog`, then location removal:
  - **by structure:**
    - upstream's `dbpath: <value>` up to `, err: `;
    - the whole authority and path of every `postgres://` or `postgresql://` URL. The query, such as `?search_path=cve`, is kept;
    - keyword-form `host=`, `hostaddr=`, `port=`, `dbname=` and `user=` values;
    - pgconn's ``failed to connect to `user=… database=…` `` block;
    - pgconn's `<addr> (<host>): ` prefix;
    - `dial <net> <addr>:`;
    - `lookup <host>[ on <addr>]`;
  - **by value:** every configured host (`pgconn.Config.Host` and each `Fallbacks[i].Host`, `pgconn/config.go:58`, `:217-221`), the user and the database from `pgconn.ParseConfig(ingestDSN)`, matched case-insensitively at word boundaries.
- **The proxy's host** is not the database's location and stays, as `TestRunRedactsSecrets` asserts today. It is useful for diagnosing a fetch.

`Run` logs `forLog(err)` and records `forRecord(err)`.

*Tests:*
- `TestRedactForRecord` (unit) builds real errors with no database: `pgx.Connect` to `127.0.0.1:1` (refused) and to `db.invalid` (lookup fails), each wrapped in upstream's exact `OpenDB` format string. It asserts that no host, port, user or database remains in the recorded text, while the log text still has the host.
- `TestRunRecordsNoLocation` (integration) checks the stored `last_error` and `GET /v1/sources` through the existing endpoint test helper.

*Trade-off within the option:* by-value matching of a host that is a common word, such as compose's service name `postgres`, also replaces that word elsewhere in `lastError` (for example `dbtype: postgres`). The log line keeps the full text, so nothing is lost for the operator.

### D7. CR-006: `Prepare` takes a transaction-scoped advisory lock first

The first statement in `Prepare`'s transaction is `SELECT pg_advisory_xact_lock($1, $2)`. It waits for the lock, and the lock is released when the transaction ends; the PostgreSQL 18 docs, "Advisory Lock Functions", cover both. The keys:
- `k1` is the `vfed` namespace of `add-ingest-framework` D3, which moves to `internal/db` as `db.AdvisoryLockNamespace`, because `db` cannot import `ingest`. `ingest.LockKeys` uses it.
- `k2` is a reserved `0`, exposed as `db.PrepareLockKeys()`.

`ingest.CheckSources` rejects a source whose `LockKeys` equal the prepare keys, so a collision fails at startup rather than serializing a source with preparation. `TestLockKeysDistinct` asserts that no known source collides. Waiting, not trying, is right here: preparation is short and must succeed for every process.

*Alternatives:* the single-`bigint` key form. Per PostgreSQL's docs its key space does not overlap the two-key form, so it is collision-free without the check. Rejected to keep every vulnfeed lock in the one namespace D3 defined, which makes `pg_locks` easy to read.

*Test:* `TestPrepareConcurrent` (`prepare_integration_test.go`): 8 goroutines run `Prepare` at once, first on a fresh database, then 20 rounds on a prepared one with a status row present. Every call succeeds and the row is kept.

### D8. CR-054: a failure keeps the stored version for every source (O2)

This implements the owner's decision O2 (a), 2026-11-26; see Owner decisions.
- **`status.RecordFailure`** loses its `version` parameter. On insert it writes `upstream_version = ''`, and on conflict it never touches `upstream_version`.
- **`Run`** drops `failVersion` (`run.go:84-91`).
- **`LoadedVersioner`** keeps its job, the version recorded on success. Its godoc no longer claims a failure difference.
- **The OpenAPI description** of `upstreamVersion` ("Upstream version of the data served … Absent when unknown", `internal/status/endpoint.go:23`) already reads this way, so `api/` does not change.

*Tests:*
- `TestRecordFailureKeepsVersion` (`store_integration_test.go`) is rewritten for the new signature, and gains a library-versioned key.
- `TestRunWithoutLoadedVersioner` becomes `TestRunFailureKeepsLibraryVersion`. The fake gains `SetUpstreamVersion`: it succeeds with `fake-v1`, then fails with `fake-v2`, and the record must still say `fake-v1`.
- A first-ever failure records `''`.

### Module ownership, roles and upstream calls

- Everything here is in shared packages (`internal/ingest`, `internal/db`, `internal/status`) and `cmd/vulnfeed`. No source module changes, and no new upstream function is called. The upstream calls stay inside the modules' `Load`, unchanged: `NewDB`, `Insert*`, `InsertCpes` and `InsertOval`.
- All database work in this change runs as the ingest role: the lock connection, the status writes and `Prepare`. `serve` is untouched, and still reads `lastError` as the read-only role.
- No ADR conflict:
  - ADR-006 is strengthened (D2 to D4);
  - ADR-002's preparation stays in the ingest role (D7);
  - ADR-008's no-auth posture is the reason for D6;
  - ADR-007 and BR-003 keep the release lists as OVAL's switch (D1);
  - ADR-001, ADR-003, ADR-004 and ADR-005 are not touched.

## Risks / Trade-offs

- **[A panic inside go-cpe's insert commits partial rows.]** `deleteAndInsertCpes`' deferred function commits whenever its named `err` is nil, which it still is during a panic (go-cpe-dictionary v0.10.0 `db/rdb.go:296-304`). It does so whether or not we recover. D3 makes the status truthful (`unavailable`) but cannot keep BR-004's "rows unchanged" in that case. → Recorded here and in the doc updates. The inputs are already converted models, so a panic in that loop is unlikely. No fix is in scope (no upstream change).
- **[A panic inside goval's `InsertOval` leaves its transaction open.]** It has no deferred rollback (goval-dictionary v0.15.3 `db/rdb.go:421-…`). The connection stays idle in that transaction, holding its row locks, until the process exits. Its rows are rolled back then and are never half-committed. A later `oval` item touching the same rows could wait. This is PLAUSIBLE, not reproduced: later items replace other roots' rows. → Accepted. An `idle_in_transaction_session_timeout` on the source DSN would bound it; that is not in this proposal.
- **[A redaction pattern misses an unknown error shape.]** → Structure and value together (D6), and tests built from real pgx errors in upstream's real format. The by-value pass catches the configured host, user and database in any shape.
- **[A middlebox drop still loses the lock mid-item.]** → Found at the next status write, which stops the source (D4, D5). The overlap window is the rest of that one item.
- **[Prepare and a running load can still race on catalog rows.]** For example, `GRANT SELECT ON ALL TABLES IN SCHEMA` against another process's `AutoMigrate`. This is not reproduced, and the proposal's "never fail on catalog races" holds for Prepare against Prepare only. → Noted as a residual. Each run's `Prepare` is retried by the next scheduled run.
- **[Shared files with sibling changes.]**
  - `strengthen-test-suite` (CR-020) adds a busy-source `ingest all` test in `cmd/vulnfeed/ingest_integration_test.go`, which D2's tests also touch;
  - `harden-ingest-fetch` edits `internal/ingest/upstream.go`, a file next to these but not edited here;
  - `bound-serve-database-access` edits `internal/db/{dsn.go,pgerr.go}`; this change edits `prepare.go` and adds the lock constants;
  - `guard-empty-loads` edits module `load.go` files only.

  → Whichever lands second rebases. No requirement overlaps.

## Migration Plan

No data migration. `meta.source_status` keeps its shape. Existing rows whose `upstream_version` was overwritten by an earlier failure stay as they are until the item's next success. Rollback is a binary downgrade.

## Doc updates for `sync-docs-harden-ingest-runs`

Never edited here.
- **`06-ARCHITECTURE.md`:**
  - Subcommand table, `ingest` row: preparation is serialized with a transaction advisory lock; the lock connection sets `idle_session_timeout=0`; a source with no item has nothing to ingest; a stopped source does not stop `all`.
  - Component table, `internal/ingest` row: panic in `Load` = item failure (with the upstream-goroutine limit); a failure keeps the stored version for every source (D8, O2); `lastError` redaction of the database location (D6, O1).
- **`04-DOMAIN-MODEL.md`:** `SourceStatus`: `upstreamVersion` is kept on any failure (O2); `lastError` names no database host, port, database or role (O1).
- **`02-REQUIREMENTS.md`:** FR-010 notes: a source with no configured item; a stopped source counts against the exit code (3 or 1).
- **`09-VALIDATION-PLAN.md`:**
  - TEST-011: the panic case and the unrecorded-outcome case, plus the go-cpe partial-commit caveat;
  - TEST-016: the idle-session case and concurrent preparation.
- **`08-IMPLEMENTATION-ROADMAP.md`:** phase 4 progress note.
- **ADR-006:** no change to its decision. Optionally a consequence line: panics on upstream's own goroutines stay fatal.
- **`CLAUDE.md`** (not `docs/`, but for the archive summary): no invariant changes.

## Owner decisions

The proposal raised two decisions. Neither is settled by `docs/architecture/`, an accepted ADR or a convention. The owner decided both on 2026-11-26:

- **O1 (CR-023), decided 2026-11-26: (a).** Redact the database location from `lastError` only; logs keep it.
  - **Why it needed the owner:**
    - `ingest-runs` "Recorded errors carry no secrets" covers passwords and proxy credentials only;
    - `database-setup` wants the host in logs;
    - the 503 path of `/v1/sources` hides hosts and roles on purpose (`source-status` "Status needs the database").

    No rule speaks to `lastError`.
  - **Options:**
    - (a) redact from `lastError` only (D6);
    - (b) redact from `lastError` and the logs, which loses the host for operators and conflicts in spirit with `database-setup`'s log scenario;
    - (c) accept: state in `source-status` that `lastError` may name the host, database and role, and change no code.
- **O2 (CR-054), decided 2026-11-26: (a).** Keep the stored `upstream_version` on every failure.
  - **Why it needed the owner:** the code contradicts itself. `run.go:84-91` deliberately records the binary's version on failure, while the API's own description says "Upstream version of the data served" (`internal/status/endpoint.go:23`). `04-DOMAIN-MODEL.md` says "kept when a load fails" only for `msrc`.
  - **Options:**
    - (a) keep the stored version for every source (D8), with no API change;
    - (b) keep today's behaviour and reword `source-status` to say that a failed load of a library-versioned source records the attempting version;
    - (c) record the attempting version in a new field, which is an additive OpenAPI change outside this proposal. Rejected.

## Open Questions

- **Q-002** (exit codes) is touched and stays answered: D2 applies its rule to stopped sources without changing a value.
- No new questions.
