# Design

## Context

See `proposal.md` (Why; review CR-022, CR-025, CR-026, CR-046). This is the code at `master` `a572df8`. File:line references are from an inventory of every copy; the CVE-pattern search was re-run with grep.

**Version lookup**
- `internal/source/{cve,cpe,oval,msrc}/version.go` each hold a byte-identical `upstreamVersion()` and `versionFrom(info *debug.BuildInfo, ok bool) string` that use only `runtime/debug`.
- Each file also holds `unknownVersion`, and its own `upstreamModule` const.
- `setUpstreamRevision()` (`cve`, `cpe`, `oval`) imports the upstream `config` package, so it stays in its module.
- The `version_test.go` files call `versionFrom` directly.

**Store lifecycle**
- `cve`, `cpe` and `oval` have the same shape: one `mu` guards a lazy driver (`drv`, opened by an injectable `open func(dsn) (Xdb.DB, error)`) and a lazy `*pgxpool.Pool`.
- The shared methods:
  - `driver()`, at `cve/store.go:75`, `cpe:74` and `oval:118`, which opens, and pings, while holding `mu`;
  - `readPool(ctx)`, at `cve/ids.go:87`, `cpe/store.go:92`, `oval/store.go:136` and `msrc/store.go:52`;
  - `openCause(err)`, `readFailure(ctx, what, err)` and `Close()`.
- **Differences:**
  - The copies differ only in the module's label in their texts.
  - `oval` has a third lazy handle (`sqlDB`/`gorm`, `pages.go:183-215`), closed between the driver and the pool.
  - `msrc` has a pool and no driver.
- **More copies of the 503 classification:** `cve` `classify` (`cpe.go:108`), inline checks at `cve/store.go:123-129` and `cve/lists.go:139-141`, and `msrc/store.go:83-88`.
- `openReadOnly` uses the linknamed `newDB` and upstream types, so it stays in its module (ADR-001, S4 D1).

**Error helpers**
- `unavailable()` and `readError(ctx, logger, err)` exist 4 times (`*/api.go`), and the `if r == nil { return nil, unavailable() }` guard 13 times.
- `oval`'s `readError` (`oval/api.go:162-175`) passes a `huma.StatusError` through, because its store calls `api.Paginate` (whose 422 is a `StatusError`). It also maps `NotConfiguredError` to 404. The other three would turn a `StatusError` into a 500, but none receives one today: their handlers call `api.Paginate` themselves.

**List caches**
- `cve/lists.go` and `cpe/lists.go` are the same type (`stampFunc`, `lists{…}`, `newLists`, `get`/`lookup`/`keep`). They differ in:
  - the LRU key prefix (`cpe:` and `pair:`);
  - the LRU size constant (both 128);
  - the build-log label;
  - names.

  Neither names an upstream type; `listStamp` (`GetFetchMeta`) stays in each module.
- `oval/lists.go`'s `advisoryCache` is a different design: per-key stamps, typed values, byte accounting with `bytes()`/`len()` read by tests and TEST-019.

**CVE IDs**
- `cve/order.go` has the regexp `^CVE-(\d{4})-(\d{4,})$` and `compareCveIDs`. It compares the year as text, and the number by trimmed length, then text. IDs that don't match sort last.
- `oval/order.go` has `compareCveID`/`cveParts`, using `strconv.Atoi`. That accepts any digit count and a sign, and treats an int64 overflow as not matching.
- The pattern also appears as a literal in four Huma struct tags: `cve/api.go:35,44`, `oval/api.go:47`, `msrc/api.go:28`. Struct tags must be constant literals.

**Serve wiring**
- `cmd/vulnfeed/serve.go:83-139` builds the four stores in order, and closes the earlier ones by hand on each failure.
- Every failure returns `usage("database.serve_dsn: not a valid PostgreSQL connection string")`, dropping the real `SourceDSN` error (its texts never echo the DSN: `internal/db/dsn.go:33-56`) and the module name.
- `closeAll` closes in forward order.
- Each module exports `NewStore(serveDSN, cfg config.XSource, logger) (*Store, error)` and `Register(r Reader, logger) api.Module`.
- `spec` registers with nil readers.
- Readiness comes only from serve's shared pool.

**Enforcement**
- `internal/archtest`:
  - `SharedPackages` is a hand-kept list (`internal/api`, `internal/ingest`, `internal/status`).
  - It has no rule on upstream imports.
- **depguard:**
  - bans `vulsio` only for `internal/api`, `internal/ingest` and `internal/status`;
  - bans `gorm.io` only for `internal/api`.
- **Upstream imports outside `internal/source`:** today only in `cmd/vulnfeed/*_integration_test.go` and `upstream_settings_test.go`, which assert against upstream tables. No non-test file has one.
- **forbidigo** (`.golangci.yml:104`):
  - It lists the banned package-level `viper` functions, so the ones CR-025 names slip through.
  - The code uses `viper.New` (`internal/config/config.go:229`) and `viper.Set`/`viper.Get` in the excluded `internal/ingest/upstream.go`.

## Goals / Non-Goals

**Goals:**
- One copy of each piece that names no upstream type.
- Behaviour unchanged at the API, except the one owner decision below (O1) and the CVE order of malformed IDs in OVAL (O2).
- `serve` wired from one list, closed in reverse, reporting the real error with the module name.
- Upstream imports confined to `internal/source/<x>` by both archtest and depguard. Every package-level `viper` call banned outside `upstream.go`.
- Every later robustness fix (`bound-serve-database-access`: connect timeouts, open outside the lock, class 53 → 503, cancellation) lands in one place.

**Non-Goals:**
- Changing those robustness behaviours here. The lifted code keeps today's semantics, with one exception: the driver and the pool get separate locks (D3).
- Lifting `openReadOnly`, linkname drivers, feed masks, mappers, DTOs, `listStamp` or `setUpstreamRevision`. All of these must name their upstream (ADR-001, ADR-003).
- Lifting OVAL's `advisoryCache` (D4).
- The CVE-list prefix filter (CR-031, `fix-api-data-edge-cases`).

## Decisions

### Owner decisions

Already decided (2026-11-26, recorded in `proposal.md`):
- reverse `add-cpe-module` D16 for the pieces listed;
- run this change before `bound-serve-database-access`;
- the serve-side module interface is in scope.

Raised here and decided by the owner on 2026-11-26, both as recommended:

- **O1. A `huma.StatusError` passes through the shared `ReadError` for every module.** Decided: yes.
  - Today only `oval` does this.
  - In `cve`, `cpe` and `msrc` no `StatusError` reaches `readError` now, so nothing visible changes. A future store-level `Paginate` would answer its intended 422 instead of a 500.
  - Alternative: keep pass-through as an OVAL-only option, which leaves two rules for one helper.
- **O2. OVAL sorts CVE IDs with the shared comparator** (`cve`'s rule: a 4-digit year, a number of 4 or more digits compared by length then text, and IDs that don't match last). Decided: yes.
  - Every well-formed ID keeps its order.
  - Only malformed IDs move, and none is known in the data. For example, `CVE-24-1` or a number past int64 would sort with the IDs that don't match, as `cve` already does.
  - Alternative: keep OVAL's `strconv.Atoi` comparator. Then only the pattern is lifted, and two definitions of "numeric order" remain.

### D1. Where shared code lives

archtest treats every directory under `internal/source` as a module, so shared code goes beside it. Each new package imports no `github.com/vulsio/…`, no `gorm.io/…` and no module (enforced by D7).

| Package | Holds | Replaces |
|---|---|---|
| `internal/buildinfo` | `ModuleVersion(path string) string` (`"unknown"` without build info, a replacement's version preferred) | `upstreamVersion`, `versionFrom` and `unknownVersion` × 4. Each module keeps `upstreamModule` and calls `buildinfo.ModuleVersion(upstreamModule)` |
| `internal/api` (existing) | `Unavailable(unavailable error) error` (503 with the sentinel's text); `ReadError(ctx, logger, err, unavailable error, label string) error`; `Mount` (D6) | `unavailable`/`readError` × 4 |
| `internal/db` (existing) | `LazyDriver[D]`, `LazyPool`, `ReadFailure`, `OpenCause` (D3) | the store lifecycle × 3 or 4, `classify`, and the inline classification copies |
| `internal/cache` | `Lists`: the stamp-scoped cache of `cve` and `cpe` (D4) | `cve/lists.go`, `cpe/lists.go` (types only) |
| `internal/cveid` | `Pattern` (const), `Valid`, `Compare`, `Sort` (D5) | `cve/order.go` `cveIDParts`/`compareCveIDs`/`sortCveIDs`; `oval/order.go` `compareCveID`/`cveParts` (O2) |

Alternative considered: one `internal/sourcekit` package holding everything. Rejected: it would mix HTTP, database and pure helpers, and depend on all of them.

### D2. `api.ReadError` keeps today's order and texts

```go
func ReadError(ctx context.Context, logger *slog.Logger, err, unavailable error, label string) error
```

- A `huma.StatusError` is returned as is (O1).
- `errors.Is(err, unavailable)` gives `Unavailable(unavailable)`: 503 with the module's sentinel text, as today.
- Anything else is logged at ERROR with today's message and answered `500 "reading <label> data failed"`.

OVAL keeps a thin `readError` that maps `NotConfiguredError` to 404 first, then calls `api.ReadError`. The `if r == nil { return nil, api.Unavailable(ErrUnavailable) }` guards stay in the handlers, after the validation that runs first today, so spec mode keeps its 422 and 404 answers. Each module keeps its own `ErrUnavailable`, so the 503 texts are unchanged.

### D3. `internal/db`: lazy handles and the classification

```go
type LazyDriver[D interface{ CloseDB() error }] struct { /* dsn, open, label, unavailable, logger; mu; drv */ }
func NewLazyDriver[D …](dsn string, open func(string) (D, error), label string, unavailable error, logger *slog.Logger) *LazyDriver[D]
func (l *LazyDriver[D]) Get() (D, error) // today's driver(): open under its lock, log the OpenCause, return unavailable; retry next call
func (l *LazyDriver[D]) Close()

type LazyPool struct { /* dsn, label; mu; pool */ }
func (p *LazyPool) Get(ctx context.Context) (*pgxpool.Pool, error) // today's readPool
func (p *LazyPool) Close()

func ReadFailure(ctx context.Context, logger *slog.Logger, err, unavailable error, label, what string) error
func OpenCause(err error) string
```

- `go-cve`'s, `go-cpe`'s and goval's `db.DB` all have `CloseDB() error`, so `D` is each module's upstream interface type. The constraint names no upstream type.
- Each module keeps `openReadOnly` and passes it as `open`. The tests keep injecting a fake opener through the module's `newStore`.
- **Separate locks for the driver and the pool.** Today one `mu` makes a pool request wait behind a slow driver open; with two locks it no longer does. This is the only internal behaviour change. No response changes.
- OVAL keeps its `sqlDB`/`gorm` handles under its own small mutex. Its `Close` runs driver, gorm, then pool, as today.
- `msrc` uses `LazyPool` only.
- `ReadFailure` replaces `readFailure`, `cve` `classify` (including its "already unavailable" skip) and the inline copies. Their log texts unify on `readFailure`'s: "the <label> database cannot be reached; <LABEL> requests answer 503". Some wrapped 500 error texts change; those are logged, never sent.

Alternative: one generic store type holding both handles plus an extra-handle hook. Rejected: `msrc` has no driver, and OVAL's third handle would need a callback into the shared type.

As built:
- The `label` parameter is the schema `name`, such as `"cve"`. The messages derive both "the cve database" and "CVE requests" from it, keeping today's texts exactly.
- `LazyPool` also has `Opened() bool`. It keeps two existing test assertions that a store opened nothing: a disabled `msrc` store, and OVAL's `NewStore`.

### D4. `internal/cache.Lists` for `cve` and `cpe`; OVAL's cache stays

```go
cache.NewLists(cache.Config{Logger, Stamp, LRUPrefix, LRUMax, Label}) *cache.Lists
```

Same behaviour as today:
- a global stamp, and an entry built under an older stamp is never kept;
- singleflight keyed by key and stamp;
- builds detached from the request (`context.WithoutCancel`);
- an unmigrated schema gives `nil, nil`;
- an LRU for keys with `LRUPrefix`, and fixed entries for all other keys.

`cve` passes `cpe:`/128/"CVE"; `cpe` passes `pair:`/128/"CPE". The key helpers (`cpeKey`, `pairKey` and the rest) stay in the modules.

OVAL's `advisoryCache` keeps its own design: per-key stamps, typed values, byte accounting read by tests and TEST-019. Folding it in would need a second mode in the shared type for one user.

### D5. `internal/cveid`

- `const Pattern = "^CVE-\\d{4}-\\d{4,}$"`.
- `Valid(id string) bool`.
- `Compare(a, b string) int`, `cve`'s rule.
- `Sort(ids []string)`.

`cve` builds `cveOrder` from `cveid.Compare` and `cveid.Valid`. OVAL uses `cveid.Compare` (O2). The four struct tags must stay literals, so a test in each module (`TestCveIDTagMatchesPattern`) reads them through `reflect` and compares them with `cveid.Pattern`. A future edit of the pattern then fails in every module that forgot it.

### D6. The serve-side module interface: `api.Mount` and a loop in `cmd/vulnfeed`

```go
// internal/api
type Mount struct {
    Module Module // the operations, as Register returns them
    Close  func() // releases the module's database handles
}
```

- Each module gains `func Mount(serveDSN string, cfg config.XSource, logger *slog.Logger) (api.Mount, error)`, which builds the store and returns `{Register(store, logger), store.Close}`.
- `Register` stays for `spec`, which passes a nil reader.
- `cmd/vulnfeed/modules.go` holds one ordered table, `sourceModules`, of `{name, mount func(config.Config, *slog.Logger) (api.Mount, error), spec func(*slog.Logger) api.Module}` for `cve`, `cpe`, `oval` and `msrc`.
  - As built, each entry also carries the module's `spec` registration (`Register(nil, logger)`), so `serve` and `spec` build from the same table (FR-012).
- `newServeHandler` loops over it:
  - It mounts each module, collecting the closers.
  - On a failure it closes what it built, in reverse, and returns `usage(fmt.Errorf("database.serve_dsn (%s): %w", name, err))`. The real `SourceDSN` text, which never holds the DSN, replaces today's fixed message.
  - `closeAll` closes the modules in reverse, then the pool.
- `moduleDeps` keeps `Ready`, `Sources` and `Logger`. As built, its four reader fields (`CVE`, `CPE`, `OVAL`, `MSRC`) became one `Mounted []api.Module`: `serve` fills it, and when it is nil (`spec`), `modules` takes each entry's `spec` registration. Only zero-value `moduleDeps{}` was used outside `serve`.

**Readiness:** no module has its own today; `serve`'s shared pool is the `Pinger`. So `Mount` has no readiness field. The proposal's "where it has any" is none, and adding one now would be unused. The phase 4 `/readyz` schema-version check will add it if it needs one.

Alternative: an interface `type ServeModule interface { Register(huma.API); Close() }` that each store implements. Rejected: it would tie a store to Huma registration, and `spec` still needs registration without a store.

### D7. Enforcement

**archtest** gains a rule: a non-test file outside `internal/source/<x>/` must not import `github.com/vulsio/` or `gorm.io/`.
- `cmd/vulnfeed`'s integration tests keep their upstream imports, since tests are skipped as today.
- The shared set is derived instead of hand-kept: every package directory under `internal/` except `internal/source/**` and `internal/archtest/testdata/**`.
- A new violation fixture under `testdata/violation/` shows the rule firing.

**depguard:**
- One rule replaces `api` and `shared`. Files: every non-test file under `internal/` except `internal/source/`. It denies `internal/source/`, `github.com/vulsio/` and `gorm.io/`.
- A second rule covers `cmd/**` non-test files and denies `github.com/vulsio/` and `gorm.io/`.
- The per-module `source-*` rules stay.
- The glob and negation syntax is verified (task 8.2) against depguard v2.2.1, which golangci-lint v2.15.0 pins (`tools/go.mod`). Its `settings.go` `compile` negates a pattern with a leading `!` and expands `$test`. Deliberate `gorm.io` imports in an `internal/cache` file and a `cmd/vulnfeed` file failed lint, and the same import in a `cmd/vulnfeed` test file passed.

**forbidigo:**
- The pattern becomes `^viper\.\w+$` with `pkg: ^github\.com/spf13/viper$`, plus an exclusion for the text `viper.New`, the one package-level call `internal/config` needs. The existing `upstream.go` exclusion stays.
- The issue text is verified (task 8.3) at golangci-lint v2.15.0: ``use of `viper.New` forbidden because "<msg>"``. The ban's own message also names `viper.New()`, so the exclusion is anchored on the start of the text: ``^use of `viper\.New` forbidden``. The repository lints clean, and a deliberate `viper.MustBindEnv` failed lint, so the fallback was not needed.
- Fallback if the text match proves brittle: list the missing names (`MustBindEnv`, `AddRemoteProvider`, `AddSecureRemoteProvider`, `ReadRemoteConfig`, `WatchRemoteConfig`, `DebugTo`) in the existing pattern.

### ADR and invariant check

- **ADR-001:** `serve` still opens drivers only through each module's linknamed `newDB` + `OpenDB`; `LazyDriver` only calls the `open` function the module passes. Linkname stays inside its module.
- **ADR-003:** upstream types stay in their module. The shared packages are generic over `CloseDB()` and import no upstream package, and D7 enforces that.
- **The module-boundary invariant:** modules still never import each other; they import the shared packages, as they import `internal/api` today.
- **DB roles:** unchanged. `serve` reads through the read-only role.
- **OpenAPI:** none expected. `make check`'s spec diff proves it; the four pattern tags are unchanged.

### Sources

- The inventory above (file:line at `a572df8`).
- `internal/db/dsn.go:33-56` (`SourceDSN`'s errors).
- `.golangci.yml:34-113`.
- The archtest code.
- depguard v2.2.1 `settings.go` (`compile`, `fileMatch`), verified in task 8.2. The forbidigo issue text was observed from golangci-lint v2.15.0 in task 8.3.

## Risks / Trade-offs

- **[Churn across every module, ahead of other in-flight changes that touch the same files.]** → This change runs before them by the owner's order. Each lift is its own task and commit, and `make check` plus `make test-integration` pass after each.
- **[Tests reach unexported names that move]:**
  - `versionFrom` → `internal/buildinfo` tests;
  - `newLists`/`get` → `internal/cache` tests, plus each module's key-helper tests;
  - `driver()` and `readPool()` → through `LazyDriver`/`LazyPool`;
  - `compareCveIDs` → `internal/cveid`.

  → Move each test with its code, and keep the module-level tests that assert module behaviour.
- **[Two locks instead of one changes the timing of a pool request during a slow driver open.]** → Responses are unchanged, and `bound-serve-database-access` builds on exactly this.
- **[Unified log texts.]** → Operators grepping old texts see one wording per event, and the module name is in the `source` attribute as before.

## Migration Plan

None: an internal refactor. Rollback is reverting the change's commits.

## Open Questions

None. O1 and O2 are decided, and no Q ID is touched.

Doc updates this change implies, for `sync-docs-lift-shared-module-code`:
- `06-ARCHITECTURE.md` "Components" table: rows for `internal/buildinfo`, `internal/cache` and `internal/cveid`; the `internal/db` row gains `LazyDriver`, `LazyPool`, `ReadFailure` and `OpenCause`; the `internal/api` row gains `ReadError`, `Unavailable` and `Mount`.
- `06`'s wiring paragraph: the mount list and its reverse close.
- `07-DESIGN-PATTERNS.md`: where shared code lives.
- The `add-cpe-module` D16 reversal recorded in `06`.

`CLAUDE.md` is not under `docs/`, so this change updates it itself (task 9.1), as `add-cpe-module` did: the repo map gains the new packages and the enforcement line.
