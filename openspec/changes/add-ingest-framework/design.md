# Design

## Context

See `proposal.md` for why. The behaviour is in `specs/ingest-runs`, `specs/source-status`, and the deltas to `specs/service-cli`, `specs/service-config` and `specs/database-setup`.

What exists on `master` (`63b0022`):
- **Ingest command:** `cmd/vulnfeed/ingest.go` validates `<source>` against an empty `knownSources`, loads config and runs `internal/db.Prepare`.
- **Exit codes:** `cmd/vulnfeed/errors.go` maps errors to 0, 1 and 2.
- **Logging:** `cmd/vulnfeed/log.go` builds the JSON slog logger on standard error.
- **Wiring:** `cmd/vulnfeed/modules.go` passes `api.Module` values (`func(huma.API)`) into `internal/api.New`.
- **Database:** `internal/db` has `SourceDSN`, `Describe`, `Schemas()` (with `meta`) and `Prepare`. `Prepare` already sets default privileges, so every table the ingest role creates in `meta` is readable by the serve role with no extra grant.
- **Lint:** forbidigo bans package-level viper calls everywhere. `.golangci.yml` says the one file that sets the upstream globals gets an exclusion when it is written.

Roles:
- **`ingest`** (migrating role `vulnfeed_ingest`): prepares the database, takes the per-source lock, and writes `meta.source_status`.
- **`serve`** (read-only role `vulnfeed_serve`): reads `meta.source_status` for `GET /v1/sources`. Nothing in this change runs `serve` as a writer.

Upstream functions: no vulsio module is imported. The facts below were read at the pinned tags (go-cve v0.16.2, go-cpe v0.10.0, goval v0.15.3) and shape the framework the modules will plug into.

| Fact | Where, at the pinned tag | Used by |
| --- | --- | --- |
| A go-cve feed command is `NewDB` -> `GetFetchMeta` -> `OutDated()` check -> `UpsertFetchMeta` -> `Insert<Feed>` -> `UpsertFetchMeta`. The driver downloads inside `Insert<Feed>` | `commands/fetchnvd.go:30-65` | D12 (a module's `Load` is this sequence) |
| Every go-cve `Insert<Feed>` runs begin -> delete -> insert -> commit in one transaction | `db/rdb.go` `InsertJvn` 754, `InsertEuvd` 885, `InsertNvd` 956, `InsertVulncheck` 1060, `InsertFortinet` 1154, `InsertMitre` 1227, `InsertPaloalto` 1397, `InsertCisco` 1492 | D13 (status is written after that commit) |
| No `os.Exit`, `log.Fatal` or `panic` in any upstream library package (only in `commands/` and `main.go`) | grep of all three repositories | D12 (a failure always returns an error) |
| All three log through `github.com/inconshreveable/log15`. Its root logger writes logfmt to **stdout** by default (`root.go:13,27`), or terminal format when stdout is a TTY | log15 `v3.0.0-testing.5` `root.go`; library imports: go-cpe 8, goval 23, go-cve only `log/log.go` | D6 |
| Child loggers wrap the parent's `swapHandler` (`logger.go:126-130`), so a root handler set at startup reaches loggers created earlier | log15 `logger.go`, `handler_go14.go` | D6 |
| Upstream progress bars (`pb`) write to **stderr** unless the viper key `log-json` is true | go-cve `db/rdb.go:828,887,1024`; go-cpe `db/rdb.go:322,341`; goval `db/rdb.go:438,476` | D7 amendment |
| gorm's logger is silent unless `OpenDB`'s `debugSQL` is true, then writes plain text to stderr | `OpenDB` in go-cve `db/rdb.go:71-90`, go-cpe `db/rdb.go:63-80`, goval `db/rdb.go:67-84` | D14 |
| With `http-proxy` empty, go-cve's fetcher uses a plain `http.Client` and so Go's default transport, which honours `HTTPS_PROXY` | go-cve `fetcher/fetcher.go:61-66` | D7 |
| `GetFetchMeta` returns `SchemaVersion: models.LatestSchemaVersion` (3) when no row exists; `FetchMeta.OutDated()` compares against it | go-cve `db/rdb.go:315`, `models/models.go:10,21` | Caveat A |

Versions, checked on 2026-11-25:

| Item | Pin | Source |
| --- | --- | --- |
| log15 | `github.com/inconshreveable/log15` `v3.0.0-testing.5+incompatible` (tag commit `169bc6bb`). No `go.mod` at the tag, so `go get` resolved its dependencies at their latest tags (applied 2026-11-25): `go-stack/stack` v1.8.1, `mattn/go-colorable` v0.1.16, `mattn/go-isatty` v0.0.24. Each is at or above what the upstreams require (go-cve v0.16.2: v1.8.0, v0.1.14, v0.0.22), so MVS keeps them when the upstreams are imported. (Corrected during apply: the plan had said the upstreams' versions would be used.) | `go.mod` of go-cve v0.16.2, go-cpe v0.10.0 and goval v0.15.3 (all three require this version); GitHub tag ref. `Root()`, `Logger.SetHandler`, `Handler.Log(*Record) error`, `FuncHandler`, `Record{Time, Lvl, Msg, Ctx}`, `LvlCrit`..`LvlDebug` read at the tag |
| Viper keys and defaults | `batch-size`, `log-json`, `http-proxy`, `threads`, `wait`, `full`, `without-jvncert`, `no-details` | `spikes/s4/RESULT.md` key table; defaults re-read in each upstream's `commands/` at the pinned tags (go-cve `fetch.go:17`, `fetchnvd.go:26`, `fetchjvn.go:26`; go-cpe `fetch.go:20,23`, `fetchjvn.go:27`; goval `fetch.go:18,21`; `root.go` `log-json`, `http-proxy` in all three) |
| Advisory locks | `pg_try_advisory_lock(int, int)`, `pg_advisory_unlock(int, int)`; session-level locks end with the session | PostgreSQL 18 documentation, "Advisory Lock Functions" and "Advisory Locks" |
| Lock key hash | `hash/crc32.ChecksumIEEE` | Go standard library |

## Goals / Non-Goals

**Goals:**
- A source module plugs into ingest by describing its items and loading one item. It writes no orchestration, locking, status or exit-code code.
- Every guarantee is proven with a fake source on real PostgreSQL (testcontainers), so `add-cve-module` only adds its own loads.
- No path writes to the database except `ingest`; `serve`'s view of freshness is computed.

**Non-Goals:**
- Retries. A failed item waits for the next run you start (ADR-006).
- Per-item timeouts. The upstream fetchers set their own HTTP timeouts (go-cve `fetcher/fetcher.go:62`, 180 s).
- Cancelling a run cleanly on SIGINT. The process ends, PostgreSQL rolls back the open upstream transaction and drops the lock with the session, and the interrupted item's status is not written (D13).

## Decisions

The owner accepted D1 to D9 on 2026-11-25, with D5's value set to 7 days, and then accepted the D7 amendment, the D6 reading and D10 to D16 as recommended (2026-11-25).

| # | Decision | State |
| --- | --- | --- |
| D1 | Scope: framework, status, lock, `/v1/sources`, fake source | Accepted |
| D2 | Q-002: partial success 3; no success 1 | Accepted |
| D3 | Busy source: exit at once, 1 | Accepted |
| D4 | Status stores outcomes; states derived on read; idempotent DDL in `Prepare` | Accepted |
| D5 | Q-001: global `stale_after` 7 days plus a per-source override | Accepted |
| D6 | Upstream logs routed into our logger in every subcommand | Accepted |
| D7 | Viper keys: upstream defaults, `batch-size` 25, optional proxy | Accepted, with the amendment `log-json` true |
| D8 | `ingest all` | Accepted |
| D9 | Framework owns `--feed`, `--family`, `--release` | Accepted |
| D10 | `/v1/sources` body shape | Accepted |
| D11 | `stale_after` format | Accepted |
| D12 | The source interface | Accepted |
| D13 | When status is written | Accepted |
| D14 | `debugSQL` always false | Accepted |
| D15 | Capability split: a fifth spec file, `ingest-runs` | Accepted |
| D16 | Specs cite the owner's answers to Q-001 and Q-002 | Accepted |

### D1. Scope

As accepted: framework, status table, lock and `/v1/sources` here, proven with a fake source that exists only in tests. `knownSources` stays empty in the binary, so `ingest cve` is still a usage error (spec `service-cli`, scenario "No source modules yet").

### D2. Exit codes (answers Q-002)

| Run result | Code |
| --- | --- |
| Every selected item succeeded, or nothing was selected | 0 |
| Some items succeeded, some failed or were busy | 3 |
| Items were selected and none succeeded (all failed, or the source was busy) | 1 |
| Bad argument, flag or configuration | 2 |

`ingest all` counts across sources: a busy source counts as one failed unit. Implementation: `internal/ingest.Run` returns a `Result` (succeeded, failed, busy counts). `cmd/vulnfeed` maps it to a `partialError`, so `exitCode` gains `exitPartial = 3`. Options that were considered: 3 (chosen), 75 (`EX_TEMPFAIL`), 4.

### D3. One run per source

The lock is a PostgreSQL session-level advisory lock, which the requirements already name ("blocked by a Postgres advisory lock per source", `02-REQUIREMENTS.md`). The details:
- **Connection:** taken by the ingest role on a dedicated `pgx.Conn`, held for the source's whole run.
- **Call:** `pg_try_advisory_lock(k1, k2)`, which never waits.
  - `k1` is a fixed namespace constant: `0x76666564`, ASCII `vfed`.
  - `k2` is `int32(crc32.ChecksumIEEE(source))`.
  - A unit test asserts that the keys of all known sources differ.
- **Release:** `pg_advisory_unlock` and a connection close at the end of the run. If the process dies, PostgreSQL ends the session and the lock with it, which is the "killed with SIGKILL" scenario.
- **Busy:** the run logs `source is already being ingested` (with `source`) and returns busy. Accepted: exit at once rather than wait.

### D4. Status storage

`internal/db.Prepare` gains one idempotent statement in its existing transaction:

```sql
CREATE TABLE IF NOT EXISTS meta.source_status (
  source           text        NOT NULL,
  feed             text        NOT NULL DEFAULT '',
  release          text        NOT NULL DEFAULT '',
  last_attempt_at  timestamptz NOT NULL,
  last_success_at  timestamptz,
  last_error       text,
  upstream_version text        NOT NULL DEFAULT '',
  PRIMARY KEY (source, feed, release)
);
```

- **Keys:** `''` stands for "not applicable", because primary-key columns can't be null. The DTO omits empty `feed` and `release`.
- **Rows:**
  - a success upserts the attempt time, the success time, `last_error = NULL` and the version;
  - a failure upserts the attempt time and the error, and leaves `last_success_at` alone;
  - nothing ever deletes a row.
- **Derivation** (`internal/status.Derive(item, row, threshold, now)`), first match wins:
  1. `disabled` when config turns the item off;
  2. `never-loaded` when there's no row;
  3. `unavailable` when `last_error` is not null;
  4. `stale` when `now - last_success_at > threshold`;
  5. `ok`.
  `now` is a parameter, so tests use a fixed clock. The forbidden transitions in `04-DOMAIN-MODEL.md` can't happen, because nothing stores a state.
- **Shape changes:** a later change that alters this table ships in a release and uses the same idempotent-DDL approach, or adopts a migration tool if more tables appear. No migration tool for one table.

### D5. Stale threshold (answers Q-001 and the NFR-008 default)

- **Global setting:** `stale_after`, a top-level key as `06-ARCHITECTURE.md` already shows it. Default `168h`, environment variable `VULNFEED_STALE_AFTER`.
- **Per-source override:** a source supplies its own threshold through D12's `StaleAfter()`. Each module adds the config key in its own section (planned `sources.<source>.stale_after`) when it arrives.
- **Deferred:** detecting "the upstream timestamp stopped moving", the lifecycle's second `stale` trigger.

### D6. Upstream logs

`run()` installs a log15 handler before any subcommand runs:
- **Mapping:** each `Record` becomes one call on our slog logger, with time, level and message, plus the `Ctx` pairs as attributes.
- **Levels:** `LvlCrit` and `LvlError` go to ERROR, `LvlWarn` to WARN, `LvlInfo` to INFO, and `LvlDebug` to DEBUG, which is dropped at our INFO threshold.
- **Keys and attributes:** the key `err` is renamed `error`, so the spec's error key holds for upstream lines too. Every line carries `logger: "upstream"`.
- **Scope:** every subcommand, because go-cpe and goval log from library code that `serve` reaches.

Recorded interpretation, accepted by the owner: the CLAUDE.md rule "upstream package globals are set once, at ingest startup, never in serve" covers settings that change upstream behaviour (viper keys, `config.Revision`). log15's root handler only redirects output, so `serve` and `spec` may set it. If you read the rule otherwise, the alternative is to route only in `ingest` and accept logfmt lines on stdout from `serve`.

### D7. Upstream viper keys, with an amendment

One file, `internal/ingest/upstream.go`, is the only place allowed to call package-level viper; `.golangci.yml` gets a path exclusion for forbidigo. It sets every key once, at the start of the `ingest` command, before preparation:

| Key | Value | Upstream default |
| --- | --- | --- |
| `batch-size` | 25 | go-cve 5, go-cpe 100, goval 25 (S4 D2) |
| `threads` | `runtime.NumCPU()` | same (go-cpe); unset deadlocks go-cpe (S4) |
| `wait` | 0 | same |
| `full` | false | same |
| `without-jvncert` | false | same |
| `no-details` | false | same |
| `http-proxy` | `ingest.http_proxy` | `""` |
| **`log-json`** | **true** | **false** |

**Amendment (accepted):** the accepted D7 said upstream defaults apart from `batch-size`. With `log-json` false, upstream draws progress bars on stderr (Context table), which breaks the JSON-lines requirement in `service-cli`. `log-json` true sends them to `io.Discard`, and that is its only library use. The alternative is to keep false and accept the bars as a documented exception.

The same file exports `UpstreamSettings() map[string]any`. `ingest` logs it once at start (with the proxy's userinfo removed), and the tests use it to prove that `serve` and `spec` set nothing.

### D8. `ingest all`

`all` is reserved; no source may be named `all` (a unit test checks this). The run prepares once, sets the globals once, then runs each known source in `modules.go` order under its own lock. With no known sources it prepares, logs `nothing to ingest`, and exits 0.

### D9. Selection flags

`ingest` registers `--feed`, `--family` and `--release`. The framework filters the source's items and validates the selection, with no help from the module:
- **Flag not used:** a flag none of the source's items uses (for example `--family` on a feed-based source) is a usage error.
- **No match:** a value matching no item is a usage error that lists the valid values.
- **Disabled only:** a selection that matches only disabled items is a usage error naming the config switch (see D12).
- **With `all`:** any of these flags is a usage error.

### D10. `/v1/sources` body shape (accepted)

| Option | For | Against |
| --- | --- | --- |
| **a. Object `SourceList { items: SourceStatus[] }`** | Room for additive page-level fields later (`additionalProperties: true`, NFR-001). Same `items` name the paged types use | One more schema |
| b. Bare `SourceStatus[]` | Simplest | A top-level array can never gain a field without breaking SDKs |

**Recommended: a.** It is unpaged (`06-ARCHITECTURE.md` API table says "Paged: no"); `items` is nullable per the arrays rule.

`SourceStatus` fields, from `04-DOMAIN-MODEL.md`:
- `source` (string);
- `feed` and `release` (strings, omitted when empty);
- `enabled` (bool);
- `status` (enum `disabled`, `never-loaded`, `ok`, `stale`, `unavailable`);
- `lastSuccessAt` and `lastAttemptAt` (date-time, omitted when unknown);
- `lastError` and `upstreamVersion` (strings, omitted when empty).

Where the code sits:
- `internal/status.Register(reader, items, now)` returns a `func(huma.API)`, so `internal/api` imports nothing new.
- `cmd/vulnfeed/modules.go` appends it, using the serve pool as reader in `serve` and a nil reader in `spec`.
- A read error, or a nil reader, gives 503 problem+json with a fixed message, the same pattern as `/readyz`.

### D11. `stale_after` format (accepted)

| Option | For | Against |
| --- | --- | --- |
| **a. Go duration only (`168h`, `72h30m`)** | Viper's duration decoding as-is; one parser; matches every other Go tool | `7d` is rejected; the error message suggests `168h` |
| b. Also accept a `d` suffix | Friendlier | A custom parser and decode hook for one key |

**Recommended: a.**

### D12. The source interface (accepted)

In `internal/ingest`:

```go
type Item struct {
    Feed, Family, Release string // the ones that apply
    Enabled               bool   // from the module's own config section
    Switch                string // config key that enables it, for error messages
}

type Source interface {
    Name() string                       // "cve"; never "all"
    Schema() string                     // search_path schema, one of db.SourceSchemas
    Items() []Item                      // fixed order
    StaleAfter() time.Duration          // 0 = use the global stale_after
    UpstreamVersion() string            // pinned module version, from build info
    Load(ctx context.Context, sourceDSN string, it Item) error
}
```

- **Construction:** modules build their `Source` from `config.Config` in `cmd/vulnfeed`, which stays the only wiring point.
- **Loading:** `Load` receives the per-source DSN (`db.SourceDSN(ingestDSN, Schema())`). For go-cve it will run the `commands/fetch<feed>.go` sequence from the Context table.
- **Errors:** a returned error is the item's failure. The framework redacts the database password and the proxy's userinfo from the error before logging and storing it.
- **Boundaries:** `internal/ingest` and `internal/status` never import `internal/source/*`. New depguard rules and the `internal/archtest` check enforce this.

Alternative: a function table (`map[string]func(...)`), which gives less structure for the same wiring. Not recommended.

### D13. When status is written (accepted)

Status is written after `Load` returns, in its own statement on the ingest pool. The upstream's `Insert<Feed>` has committed by then (Context table), so a crash between the two leaves new data with the previous status. The next run corrects it. The alternative, one transaction spanning both, isn't possible: the upstream opens and commits its own transaction.

### D14. `debugSQL` always false (accepted)

Modules pass `debugSQL=false` to every `OpenDB`, with no config key to change it. When true, gorm prints plain text to stderr (Context table), which breaks the JSON-lines requirement. If SQL tracing is ever needed, it can become a deliberate change with a gorm logger bridge.

### D15. A fifth spec file (accepted)

When asking to capture, I listed four spec files. The specs now add `ingest-runs` as its own capability, because run behaviour (items, skip and flag, lock, upstream settings, "only ingest writes") goes beyond `service-cli`'s purpose (subcommands, exit codes, invocation errors). `service-cli` keeps only the invocation surface. The alternative is to fold `ingest-runs` into `service-cli` as added requirements.

### D16. Specs cite your answers to open questions (accepted)

The spec rules say a Q- or a TBD is never resolved inside a spec. You answered Q-002 (D2) and Q-001 / the NFR-008 default (D5) in this design. The `service-cli` and `service-config` deltas state the values and cite "answered in `add-ingest-framework` design D2/D5". The alternative is to leave the values out of the specs, which makes the exit-code and default scenarios untestable.

### Test approach

- **Unit tests:**
  - state derivation, table-driven over every state with a fixed clock;
  - selection validation;
  - the log15 bridge (levels, `err` renamed to `error`, nothing on stdout);
  - exit-code mapping;
  - config validation for `stale_after` and `ingest.http_proxy`;
  - lock-key uniqueness;
  - `UpstreamSettings()` after `ingest` start, and unset after `serve` and `spec`.
- **Integration tests** (`integration` tag, `internal/db/dbtest`, PostgreSQL 18.7 on Podman):
  - `Prepare` creates `meta.source_status`, keeps rows when run again, and the serve role can select from it;
  - the status store records success and failure;
  - the lock: a busy second run; a helper process killed with SIGKILL, after which the next run proceeds (the test binary re-executes itself as the helper); and two sources at once;
  - a fake source with a failing item, giving exit 3 and the old rows kept;
  - `GET /v1/sources` over the serve pool, and 503 with an unreachable DSN;
  - "only ingest writes": snapshot every vulnfeed table, call `/v1/sources` past the threshold, and compare.
- **Fake source:** in `internal/ingest/ingesttest`. Its `Load` writes into its own test table, so "old rows kept" is observable. `cmd/vulnfeed` tests inject it through a package-level `sources` seam, the same pattern as the existing `listen` seam.

## Risks / Trade-offs

- [A connection pooler in transaction mode would break session-level locks] → Poolers are out of scope (OOS-006). The design names the dependency so a future pooler change revisits D3.
- [A crash between an upstream commit and the status write leaves the status one run behind] → The next run corrects it (D13). The data itself is never wrong.
- [log15's root handler is process-global, so tests that swap it can interfere] → Install it once in `run()`; tests that inspect it don't run in parallel.
- [`crc32` lock keys could collide] → There are four fixed source names; a unit test asserts distinct keys.
- [D6's reading of the "upstream globals" invariant] → It's up for your review. If rejected, route in `ingest` only.
- **Caveat A (owner-confirmed 2026-11-25):**
  - The first `ingest` after a release that bumps an upstream runs that upstream's own migration through `NewDB`. `serve` never migrates.
  - `/readyz` reports 503 for a schema-version mismatch once phase 4 adds that check.
  - If upstream flags its schema incompatible (S1: "SchemaVersion is incompatible, delete Database and fetch again"), the fix is to drop that source's schema and re-ingest, and release notes must say so. Modules check `GetFetchMeta().OutDated()` and fail the item with that message rather than continue.

## Migration Plan

Additive. The next `ingest` (any source, or `all`) creates `meta.source_status` through `Prepare`. Rollback is a revert; a leftover empty or populated `meta.source_status` is harmless to older binaries, which never read it.

## Doc updates this change implies (for the owner; `docs/` is not edited)

- **`06-ARCHITECTURE.md`:**
  - components: `cmd/vulnfeed` exit codes 0/1/2/3; `internal/ingest` and `internal/status` as built;
  - Configuration: `stale_after: 168h`, `ingest.http_proxy`, the `database.*` keys;
  - observability: upstream log routing.
- **`10-OPEN-QUESTIONS.md`:** Q-001 and Q-002 answered (D5, D2).
- **`02-REQUIREMENTS.md`:**
  - the NFR-008 default is 7 days;
  - the race-cases note: all eight go-cve feeds use one transaction each (Context table), not NVD only;
  - FR-010: `ingest all` and the busy exit.
- **`09-VALIDATION-PLAN.md`:** TEST-016 implemented; TEST-011 framework half.
- **`08-IMPLEMENTATION-ROADMAP.md`:** skip-and-flag (ADR-006) moved from phase 2 to phase 1.
- **`CLAUDE.md` and `openspec/config.yaml`:**
  - the viper key list with values (`log-json` true);
  - the log15 bridge;
  - `debugSQL` false;
  - the file allowed to set the globals.

## Open Questions

- **Q-001:** answered in D5 (global 7 days, per-source override).
- **Q-002:** answered in D2 (3 partial, 1 none).
- **Q-003 and Q-004:** not touched.
- **New, deferrable:**
  - Should `stale` also fire when an upstream's file timestamp stops moving? The lifecycle in `04-DOMAIN-MODEL.md` lists that trigger; this change implements age only. goval already warns when a fetched OVAL "has not been updated for 3 days", so per-source signals exist.
  - The per-source override key name (`sources.<source>.stale_after`) is fixed when the first module adds its config section.
