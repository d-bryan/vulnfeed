# Owned SQLite storage: implementation plan, phase 3 (`cpe`)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task by task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Move `cpe` from go-cpe-dictionary's PostgreSQL table to owned SQLite generations, one per feed (`cpe/nvd`, `cpe/vuls`, `cpe/jvn`), with the API unchanged, then delete its PostgreSQL path, its linkname and its PostgreSQL-only tests.

**Architecture:**
- **`cpe` becomes an `ingest.FileSource`.** Each feed item is one SQLite generation holding the feed's rows as upstream's converter makes them: a STRICT rowid table `cpe(vendor, product, cpe_uri, cpe_fs, title, deprecated)` with indexes (vendor, product) and (title). `ingest.Run` publishes it only when the whole feed loads, so a failed load keeps the previous generation.
- **The load calls upstream's own steps.** go-cpe's fetchers, then `models.ConvertToModels` over chunks, as `RDBDriver.deleteAndInsertCpes` does. That loop is ported with go-cpe's Apache-2.0 notice and held to upstream by a hash test.
- **`serve` reads every enabled feed's file through one `store.Reader` each.** A request acquires one handle per enabled, published feed (a *view*). It reads every file it needs through that view and unions the rows with today's distinct and order rules (`order.go`, `search.go`). The list cache's stamp becomes the tuple of the view's generation names.
- **Removed:** the linknamed driver, `fetch_meta`, the `MAX(id)` stamp, the commit and short-insert checks against PostgreSQL, `table.go`'s GORM parse, and cpe's use of `internal/db`.

**Tech stack:** Go 1.27.4 with `CGO_ENABLED=0`. `github.com/glebarez/go-sqlite` v1.21.2 (driver `sqlite`, SQLite 3.41.2). sqlc v1.31.1 (`tools/sqlc`). go-cpe-dictionary v0.10.0 (tag commit `4c08b72efe18`): fetchers and models only, plus its `db` package in one test-only oracle. `github.com/hbollon/go-edlib` v1.7.0 (unchanged). Huma v2.

**Spec:** `docs/superpowers/specs/2026-12-04-owned-sqlite-storage-design.md`. Read:
- §3, the `cpe` row;
- §4 and §5, list caches in particular;
- §6, the `listCpeVendorProducts`, `listCpes` and `searchCpes` row;
- §9, the `cpe` line;
- the Phases table (phase 3), Verification, and Risks.

The phase 2 plan, `docs/superpowers/plans/2026-12-04-owned-sqlite-storage-phase-2.md`, and its code in `internal/source/oval` are the pattern. Where this plan and the code differ, the code in `internal/store`, `internal/ingest`, `internal/source/oval` and `internal/source/msrc` wins.

**Scope:** spec phase 3 only. Commits name the topic: `owned-sqlite-storage: <what>`. Never push, tag or open a pull request. `64b8220` (local `staging` after phase 2) is the commit phase 3 starts from.

## Global constraints

- **Driver:** only the blank import in `internal/store/driver.go`. Never import `modernc.org/sqlite` before phase 4. Use SQLite 3.41.2 features only: STRICT and indexes are fine; `->>`, JSONB and anything newer are not.
- **Builds:** `CGO_ENABLED=0`; `GOOS=darwin go build ./...` and `GOOS=windows go build ./...` compile.
- **Table:** `cpe` is STRICT and a rowid table. There is no natural key: one URI can carry several titles. Indexes are (vendor, product) and (title), as spec §3 says.
- **Item names:** `StoreItem(it) = it.Feed`, so the files are `<storage.dir>/cpe/nvd`, `cpe/vuls` and `cpe/jvn`. The status key stays (cpe, feed).
- **`meta`:**
  - `module` is `cpe`; `item` is the feed; `schema_version` is `storeSchemaVersion` (1);
  - `upstream_version` is go-cpe's version (`upstreamVersion()`);
  - `upstream_revision` is `""`, because go-cpe's fetchers expose no snapshot digest or commit;
  - `records` is the rows written.
- **API:** `make spec` leaves `api/` unchanged, and `make api-breaking` stays green. `ErrUnavailable`'s text `the CPE database is unavailable` stays byte for byte (O2). `api.go`'s struct tags and operation texts do not change; its comments may.
- **Order:** every CPE array is sorted in Go by a full key: pairs by `pairOrder`; entries by `entryOrder`; matches by score, then title, then entry key. So **no CPE array has unspecified order**. Parity compares every body byte for byte, and there is no multiset rule in this phase.
  - The one free choice is which `formattedString` a duplicate key keeps: the same (uri, deprecated), or the same (title, uri, deprecated) in a search. The new store fixes it: the first feed in feed order (nvd, vuls, jvn), then the smallest `cpe_fs` in byte order (Task 5).
- **Upstream code:** the ported loop keeps go-cpe's Apache-2.0 notice and is held by a hash test against the pinned source. A cpe `TestCopiedFilesCarryNotice` guards the notice (Task 4).
- **Memory:** keep `bound-ingest-memory` D1 to D3, and bound the NVD feed. The load converts in chunks and drops each chunk's fetched entries once written. The shared zstd encoder is not used: the rows are plain columns.
- **Upstream globals:** `ingest` still calls `SetUpstreamSettings`. go-cpe's `ConvertToModels` reads `threads`, and left unset it deadlocks. So every test that converts first calls `ingest.SetUpstreamSettings("")`, through `upstreamSettings(t)` (Task 1).
- **Before each commit:** `make lint test`. `make lint` runs with the `integration` tag, so every tagged file must compile at every commit. Before the last commit: `make check`, `make test-integration` and `make e2e`.
- **Test names:** a test name that exists in a tagged file must never be declared in an untagged file of the same package in the same commit. Port a test, then delete its original in the same task.

## Review focus

These are the inputs most likely to bite a user that no task's feature tests would otherwise exercise. Each is pinned by a test in the task named.

1. **An upgrade from phase 2.** The cpe data is in PostgreSQL and no file exists yet. All three CPE operations answer empty (pages and `matches: []`, as never-loaded today), and `/readyz` answers 200. `/v1/sources` shows each loaded feed `unavailable` with `the data now lives in storage.dir; run vulnfeed ingest cpe` (Task 5, `TestStatusEndpointCpeItems`).
2. **One enabled feed's generation is unreadable** (another schema version, or the file deleted by hand) while the others are fine.
   - All three operations answer 503 `the CPE database is unavailable`, and `/readyz` answers 503.
   - The Reader does not reopen the bad file on every request.
   - A *disabled* feed with a bad file changes nothing, since it is not read (Task 5, `TestStoreSchemaMismatch`, `TestStoreDisabledFeedNotRead`).
3. **A republish during a search.** The titles are ranked from generation 1 and the new generation is published before the CPEs of those titles are read. Every match then comes from generation 1. The next search ranks generation 2's titles, and the title cache is rebuilt once (Task 5, `TestSearchDuringRepublish`, `TestListsFollowGeneration`).
4. **A cursor walk across a republish.** A walk of `listCpes` with `limit=1` is paused, and a feed republishes with an entry inserted before the cursor. The next page continues after the cursor's key, as today, with no 422 and no repeat, because keys are content, not positions (Task 5, `TestCursorAcrossRepublish`).
5. **A feed value PostgreSQL would have refused.** A NUL byte or invalid UTF-8 in a vendor, product, URI, formatted string or title would break `keySep` (`order.go`) and `impossibleValue` (`api.go`). The item fails before publish, the earlier generation stays, and the status is `unavailable`, as today's failed insert (Task 4, `TestLoadFileRejectsUnstorableValue`).

## Owner decision pending (default taken unless the owner says otherwise)

- **A fetched entry with more than one CPE string.** go-cpe's `ConvertToModels` (models/models.go, v0.10.0) reads one result per `FetchedCPE`. The vuls fetcher can build an entry with several CPEs: `util.Unique` of one title's CPEs. For such an entry, upstream keeps an arbitrary subset of its rows. A worker that sends after the collector returns panics on the closed channel, which ends the process and bypasses skip-and-flag. Today the short-insert check then fails `vuls` with its earlier rows gone, if the process survives. No current real load hits this: the add-cpe-module measurements found nvd and vuls inserting exactly what they fetched.
  - **Default A:** call `ConvertToModels` on the fetched entries as upstream does. The count guard (Task 4) fails the item before publish, so the earlier generation stays. The crash risk is unchanged from today.
  - **B:** split each entry into one entry per CPE string before converting. Every fetched CPE is stored and the crash goes away, but a `vuls` load that fails today would succeed.

## Carried from phase 2 (controller)

These come from phase 2's final review. Each is owned by the task named.

- **Task 4: shared batch size.** Lift the two `insertBatch = 5000` seams (`internal/source/msrc/load.go`, `internal/source/oval/load.go`) into one `store.DefaultBatch` constant that cpe uses as well. Each module keeps its own test seam variable, initialised from the constant.
- **Task 5: shared read-error mapping.** oval's `Store.read` and msrc's `lookup` near-duplicate the error mapping:
  - not published → empty or not found;
  - the caller's context error → kept (499);
  - anything else → logged and wrapped in the module's `ErrUnavailable` (503).

  Lift that mapping into `internal/store` as one helper before cpe adds a third copy. msrc and oval switch to it with their tests unchanged.
- **Task 5: malformed path parameters.** Add rows for whitespace-only, very long and dot-heavy values to cpe's API tests, for every path or query parameter that reaches a copied upstream function. The assertion is a 4xx problem+json response and never a panic. In phase 2 a whitespace oval release reached goval's `strings.Fields(rel)[0]` and panicked the handler.
- **Task 7: readiness cost.** `/readyz` and `/v1/sources` open every configured item's file. Measure both with cpe's three feeds added, and record the result in `deploy/tests/README.md`.
- **Default A (above) is taken.** The spec's rule that no load which fails today starts succeeding, and no response changes, settles it. It is not an owner stop.

## Builder calls (spec "Left to the builder", or forced by the spec's own rules)

- **Batch and chunk sizes.** 5,000 rows per write transaction, through `store.Batcher` (`insertBatch`). `ConvertToModels` runs over chunks of 5,000 entries (`convertChunk`), not upstream's `batch-size` of 25.
  - Each `ConvertToModels` call leaks `threads` worker goroutines, because `util.GenWorkers` never closes its channel. At 25 entries per call, that is about 84,000 calls for NVD's roughly 2.1M entries, times `threads` parked goroutines. That may be much of today's 4.36 GiB `cpe` peak (UNVERIFIED; Task 7 measures it).
  - For single-CPE entries the converted rows are the same set at any chunk size.
- **Indexes** are named `cpe_vendor_product` and `cpe_title`, and are created with the table before the inserts. A builder may create them after the inserts if Task 7's measurement shows a gain; `TestSchemaIndexes` still holds.
- **Upstream storage limits are not reproduced** (phase 2 ruling A): a value longer than go-cpe's `varchar(255)` now loads. NUL and invalid UTF-8 are the exception (Review focus 5), because this module's own invariants depend on them.
- **The count guard** keeps today's rule: the converted rows must equal the fetched CPE strings for `nvd` and `vuls`, and be above zero for `jvn`. It now runs before publish, over the converter's output, instead of after the insert. This is how spec §4's "count checks" (kept) and §9's "short-insert checks" (removed) are both honoured.
- **`ApplyUpstreamSettings` becomes a no-op**, like msrc's. go-cpe's `config.Revision` is read only by `fetch_meta` (`db/rdb.go`); its fetchers send `User-Agent: curl/7.58.0` (`fetcher/util/util.go`).
- **Readers exist only for enabled feeds.** `Ready` checks only those, because a disabled feed is never read (BR-002).
- **The cpe module stops importing `internal/db`.** `db.ReadFailure` is a pass-through for file errors: they are either a context error or already wrapped in `ErrUnavailable`. The store maps its errors itself, as oval's `read` does, without that call.
- **Search keeps reading per title** (`ListTitleCpes`, up to `limit` queries per feed), since `sqlc.slice` cannot be prepared.

---

### Task 1: record the CPE parity goldens from today's path

Do this before any `cpe` code changes.

**Files:**
- Create:
  - `internal/source/cpe/parity_requests_test.go` (no build tag);
  - `internal/source/cpe/parity_record_integration_test.go` (tag `integration`);
  - `internal/source/cpe/testdata/parity/*.golden`.

**Interfaces:**
- Produces, all in `parity_requests_test.go`; Tasks 4 and 5 reuse them:
  - **`func upstreamSettings(t *testing.T)`** calls `ingest.SetUpstreamSettings("")`, so that `ConvertToModels` has `threads`.
  - **`var parityFeeds = map[string]models.FetchedCPEs{FeedNVD: …, FeedVuls: …, FeedJVN: …}`.** Every `FetchedCPE` holds exactly one CPE string, because of upstream's one-result rule. It must contain at least:
    - nvd: 120 `linux:linux_kernel` versions `6.0` to `6.119`, so `listCpes` walks 3 pages at the default 50;
    - nvd: `golang:go:1.4` deprecated, and `old_co:legacy:1.0` deprecated;
    - nvd: one FS in both `CPEs` and `Deprecated`, with different titles;
    - nvd: one entry with an empty title;
    - nvd: a title `Go 1.4`, shared with vuls;
    - vuls: `golang:go:1.3:rc1:…:amd64` and `golang:go:1.4` (current);
    - vuls: `vulsio:only_tool:1.0`;
    - vuls: one FS under two titles, as two entries;
    - vuls: an FS with an escaped product, `acme:multi\-tool:2.0`;
    - jvn: `cpe:/a:acme:multi-tool:1.0`;
    - jvn: one entry with a Japanese title, such as `日本語 製品`;
    - jvn: one URI also present in nvd.
  - **`type parityScenario struct{ Name string; Feeds config.CPESource; Loaded []string }`** and **`var parityScenarios`**:
    - `all`: every feed enabled and loaded;
    - `nvd-jvn`: vuls disabled but loaded;
    - `vuls-only`: every feed enabled, only vuls loaded;
    - `never`: every feed enabled, nothing loaded;
    - `none`: every feed disabled, all loaded.
  - **`func paritySeeds(t *testing.T) []string`:** request paths derived only from `ConvertToModels` over `parityFeeds`, which is unchanged by this phase. It calls `upstreamSettings(t)` first, and converts a copy, since Task 4's conversion zeroes what it reads:
    - `/v1/cpes/vendor-products` with no query, with `?limit=1` and with `?limit=2`. Each is walked;
    - `/v1/cpes/vendor-products?limit=0` and `?limit=51` (422), `?cursor=!!` (422), and `?cursor=AAAA`, recorded as it answers;
    - for every distinct (vendor, product) of the converted rows, `/v1/cpes/<v>/<p>` with no query and with `?limit=1`, both walked. Path-escape each value with `url.PathEscape`;
    - `/v1/cpes/linux/linux%25`, `/v1/cpes/linux/linux_kerne_`, `/v1/cpes/nosuch/pair`;
    - `/v1/cpes/a%00b/x` and `/v1/cpes/%FF/x`;
    - a 255-character vendor, and a 256-character one (422);
    - `/v1/cpes/linux/linux_kernel?cursor=!!`;
    - search: for every distinct non-empty title, `?title=<t>&limit=1`. Also `?title=go&limit=3`, `?title=Go%201.4&limit=2`, `?title=linux%20kernel` (default 50, cut inside a title group), `?title=%E6%97%A5%E6%9C%AC`, `?title=zzzzqqqq`, a 128-character title, and the 422s: no title, `title=` empty, 129 characters, `limit=0` and `limit=51`.
  - **Golden format:** one file per scenario, `testdata/parity/<name>.golden`, one line per response: `<path>\t<status>\t<body without its trailing newline>`, in request order.
    - A walk writes one line per page and follows `nextCursor`. The continuation line's path carries the `cursor`.
  - **`func cpeHandler(t *testing.T, r Reader) http.Handler`:** `api.New(...).Handler()` with `Register(r, logger)`, as oval's `ovalHandler` does.
  - **`func parityGet(t *testing.T, h http.Handler, path string) (status int, body []byte)`**, **`type parityLine struct{ Path string; Status int; Body []byte }`**, **`func readParityGolden(t *testing.T, name string) []parityLine`**, and **`func parityGoldenNames() []string`** (the scenario names, sorted).

- [ ] **Step 1: Write the recorder**

`TestRecordParity` (tag `integration`) runs only when `VULNFEED_RECORD_PARITY=1`. For each scenario, it:
1. starts a fresh database (`loadDB`);
2. loads each feed in `Loaded` through today's `Source.Load`, with `WithLoadSteps` steps that call `drv.InsertCpes(fetchTypes[feed], parityFeeds[feed])`;
3. serves `NewStore(pg.ServeDSN, scenario.Feeds, logger)` through `cpeHandler`;
4. walks every seed and writes the golden.

- [ ] **Step 2: Write `TestParityGoldens`** (unit)
- every scenario has a golden;
- each golden's non-continuation paths equal `paritySeeds` in order;
- every continuation line's cursor is the previous line's `nextCursor`;
- `never.golden` and `none.golden` hold only empty pages, `{"matches":[]}` and the 422s.

- [ ] **Step 3: Record**

Run `VULNFEED_RECORD_PARITY=1 go test -tags=integration ./internal/source/cpe/ -run '^TestRecordParity$' && go test ./internal/source/cpe/ -run '^TestParityGoldens$'`.

Expected: PASS, with 5 golden files. Check with `wc -l internal/source/cpe/testdata/parity/*.golden` and paste the counts into the commit message.

- [ ] **Step 4: Commit** `owned-sqlite-storage: record cpe parity goldens from the PostgreSQL path`

### Task 2: list-cache stamps from generations (`internal/cache`)

**Files:**
- Modify: `internal/cache/lists.go`
- Test: `internal/cache/lists_test.go`

**Interfaces:**
- Produces:
  - **`cache.Stamp` gains `Gen string`:** the generation names a file-backed list reads. `Equal` compares `At`, `Seq` and `Gen`, and the singleflight key includes `Gen`. `cve`'s `At`/`Seq` stamps are unchanged.
  - **`func (l *Lists) GetAt(ctx context.Context, at Stamp, key string, build func(context.Context) (any, int, error)) (any, error)`** is `Get` with the stamp supplied by the caller, already known to be loaded. `Get` becomes: call `Config.Stamp`, return nil when not migrated, else `GetAt`.
  - `Config.Stamp` may be nil for a cache used only through `GetAt`. `Get` on such a cache returns an error, not a panic.

- [ ] **Step 1: Write the failing tests**

```go
func TestListsGetAtUsesGivenStamp(t *testing.T)  // GetAt(Stamp{Gen:"a"}) twice: one build; GetAt(Stamp{Gen:"b"}): rebuild; a late GetAt(Stamp{Gen:"a"}) answers b's entry without a build (replaced rule)
func TestListsStampGen(t *testing.T)            // Stamp{At:t0, Gen:"x"} vs Stamp{At:t0, Gen:"y"}: not Equal; the same Gen with the same At: Equal
func TestListsGetWithoutStampFunc(t *testing.T) // NewLists(Config{Stamp: nil}).Get returns a non-nil error and builds nothing
```

- [ ] **Step 2: Run them to see them fail**

Run `go test ./internal/cache/ -run 'GetAt|StampGen|WithoutStampFunc'`. Expected: FAIL (`GetAt` is undefined).

- [ ] **Step 3: Implement `Gen`, `GetAt` and the nil-`Stamp` guard; update the package comment**

- [ ] **Step 4: Run the checks**

Run `go test -race ./internal/cache/ ./internal/source/cve/ ./internal/source/cpe/`. Expected: PASS, with the existing `TestLists*` unchanged.

- [ ] **Step 5: Commit** `owned-sqlite-storage: let the list cache take a generation stamp`

### Task 3: CPE SQLite schema and sqlc queries

**Files:**
- Create:
  - `internal/source/cpe/sqlc.yaml` (oval's, unchanged);
  - `internal/source/cpe/sql/schema.sql` and `internal/source/cpe/sql/query.sql`;
  - `internal/source/cpe/sqlitedb/` (generated);
  - `internal/source/cpe/sqlite.go`.
- Test: `internal/source/cpe/schema_test.go`

**Interfaces:**
- Produces:
  - **`sqlite.go`:** `const storeSchemaVersion = 1`; `//go:embed sql/schema.sql` as `schemaSQL`; and `func storeItem(feed string) string`, which returns `feed`.
  - **`schema.sql`:**

    ```sql
    CREATE TABLE cpe (
      vendor     TEXT NOT NULL,
      product    TEXT NOT NULL,
      cpe_uri    TEXT NOT NULL,
      cpe_fs     TEXT NOT NULL,
      title      TEXT NOT NULL,
      deprecated INTEGER NOT NULL CHECK (deprecated IN (0, 1))
    ) STRICT;
    CREATE INDEX cpe_vendor_product ON cpe (vendor, product);
    CREATE INDEX cpe_title ON cpe (title);
    ```

    - There is no `part` column and no `part` CHECK. Spec §2's `part IN ('a','o','h')` belongs to `cve`'s `cpe_row` in phase 4. Here, a row of part `ANY` is listed today, and dropping it would change a response.
  - **`query.sql`**, with `=` only, never `LIKE`, so `%` and `_` stay literal:
    - `InsertCpe :exec`, over the six columns;
    - `ListPairs :many`: `SELECT DISTINCT vendor, product FROM cpe`;
    - `ListEntries :many`: `SELECT DISTINCT cpe_uri, cpe_fs, deprecated FROM cpe WHERE vendor = ? AND product = ? ORDER BY cpe_uri, deprecated, cpe_fs`;
    - `ListTitles :many`: `SELECT DISTINCT title FROM cpe WHERE title <> ''`;
    - `ListTitleCpes :many`: `SELECT DISTINCT cpe_uri, cpe_fs, deprecated FROM cpe WHERE title = ? ORDER BY cpe_uri, deprecated, cpe_fs`.

- [ ] **Step 1: Write the failing tests**

```go
func TestSchemaIsStrict(t *testing.T)    // PRAGMA table_list: cpe strict = 1; sqlite_schema.sql for cpe does not contain "WITHOUT ROWID"
func TestSchemaChecks(t *testing.T)      // on a NewBuild running schemaSQL: deprecated = 2 fails (CHECK); a NULL title fails (NOT NULL); a valid row inserts
func TestSchemaIndexes(t *testing.T)     // PRAGMA index_list(cpe) holds cpe_vendor_product (vendor, product) and cpe_title (title), in that column order
func TestQueryPlans(t *testing.T)        // 3 feeds' worth: 2,000 rows over 200 pairs and 500 titles; ANALYZE; EXPLAIN QUERY PLAN:
                                         //   ListEntries and ListTitleCpes: a detail starting "SEARCH cpe USING INDEX"; no detail starting "SCAN cpe"
                                         //   ListPairs and ListTitles: "USING COVERING INDEX" and no "USE TEMP B-TREE FOR DISTINCT"
func TestSchemaVersionMatchesSchema(t *testing.T) // as oval's: a schema.sql change without a storeSchemaVersion bump fails (hash of schema.sql pinned beside the version)
```

- [ ] **Step 2: Run them to see them fail**

Run `go test ./internal/source/cpe/ -run 'Schema|QueryPlans'`. Expected: FAIL (`sqlitedb` is undefined).

- [ ] **Step 3: Write the SQL, run `make sqlc`, then `git add internal/source/cpe/sqlitedb`**

`sqlc-check` fails on untracked generated files (phase 2 F3).

- [ ] **Step 4: Run the checks**

Run `go test ./internal/source/cpe/ -run 'Schema|QueryPlans' && make sqlc-check`. Expected: PASS, and an empty diff.

If a plan check fails, fix the query or the index list, never the assertion. An index change needs the spec's own condition, plans checked on realistic data, and is recorded in Task 7's departures.

- [ ] **Step 5: Commit** `owned-sqlite-storage: cpe SQLite schema and sqlc queries`

### Task 4: `cpe` loads into a generation per feed (`FileSource`)

**Files:**
- Create:
  - `internal/source/cpe/convert.go`, which carries go-cpe's Apache-2.0 notice for v0.10.0 (tag commit `4c08b72efe18`);
  - `internal/source/cpe/notice_test.go`;
  - `internal/source/cpe/load_postgres.go`. Today's `loadWith`, `maxCpeID`, `checkCommitted`, `shortInsertError`, `withConn`, `LoadStep`, `dialect` and the old `fetchStep` move here, with `loadWith` renamed `loadPostgres(ctx, sourceDSN, feed string, step LoadStep) error`. Only the tagged tests and the Task 1 recorder call it, until Task 5 deletes it, as oval's `load_postgres.go` did.
  - `cmd/vulnfeed/cpe_test.go` (no tag);
  - `cmd/vulnfeed/serve_helpers_test.go` (no tag): `serveHandler` (today's `cpeHandler` in `cpe_serve_integration_test.go`), `getJSON` and `walk`, moved unchanged.
- Modify:
  - `internal/source/cpe/source.go`, `load.go` and `version.go`;
  - `internal/source/cpe/load_integration_test.go`, `rows_integration_test.go`, `stamp_integration_test.go`, `missing_table_integration_test.go` and `parity_record_integration_test.go`: they call `loadPostgres` instead of `Source.Load`. `loadDB` sets `cpeconfig.Revision = upstreamVersion()` directly;
  - `cmd/vulnfeed/msrc_serve_integration_test.go`: `cpeHandler` becomes `serveHandler`;
  - `cmd/vulnfeed/ingest_test.go`: `TestIngestCpeAccepted` becomes msrc's pattern. With storage.dir under a regular file, `ingest cpe` exits 1 naming `storage.dir`, and stderr does not contain `preparing database`.
- Delete:
  - `cmd/vulnfeed/cpe_integration_test.go`, once its cases are ported;
  - `cmd/vulnfeed/cpe_serve_integration_test.go`, since its serve cases read PostgreSQL while `ingest cpe` now writes files. Task 5 ports them onto files;
  - the `cpe` subtest of `cmd/vulnfeed/ingest_integration_test.go` and its `revisionProbe`, if nothing else uses it.
- Test: `internal/source/cpe/load_test.go` (unit, temp `storage.dir`), `internal/source/cpe/source_test.go`, `internal/source/cpe/version_test.go`, `cmd/vulnfeed/cpe_test.go`

**Interfaces:**
- Consumes: `ingest.FileSource` and `ingest.Run`; `store.Build`, `store.Current` and `store.NewBatcher`; Task 3's `sqlitedb`, `schemaSQL`, `storeItem` and `storeSchemaVersion`; Task 1's `parityFeeds` and `upstreamSettings`.
- Produces:
  - **`type FetchStep = func() (models.FetchedCPEs, error)`** and **`func WithFetchSteps(steps map[string]FetchStep) Option`**, which replace `WithLoadSteps`. `fetchers` keeps its three upstream functions: `nvd.FetchNVD`, `vuls.FetchVuls` and `jvn.FetchJVN`, verified at v0.10.0.
  - **`*cpe.Source` implements `ingest.FileSource`:** `StoreItem(it) = storeItem(it.Feed)`, `SchemaVersion() = storeSchemaVersion`. It no longer implements `DBSource`: `Schema` and `Load` are removed.
  - **`LoadFile(ctx, b, it) (store.Meta, error)`:**
    1. `ctx.Err()`.
    2. Fetch through the feed's step.
    3. `errNoCPEs` when no CPE string was fetched, before any write.
    4. Run `schemaSQL`.
    5. `writeFeed`.
    6. Return `store.Meta{UpstreamVersion: upstreamVersion(), Records: rows}`.
  - **`func writeFeed(ctx context.Context, db *sql.DB, feed string, cpes *models.FetchedCPEs) (rows int64, err error)`** (`load.go`):
    - `sqlitedb.Prepare`, then `store.NewBatcher(db, insertBatch, q.WithTx)`, with `insertBatch = 5000`.
    - It writes each converted row through `InsertCpe`. Before inserting, `checkStorable(row) error` fails the item on a NUL byte or invalid UTF-8 in vendor, product, `cpe_uri`, `cpe_fs` or title, naming the column and the feed (Review focus 5).
    - It checks `ctx` between chunks.
    - The **count guard**, after the last chunk: `nvd` and `vuls` need converted == fetched, and `jvn` needs converted > 0. Otherwise it returns `&shortConvertError{converted, fetched}`, with text `only part of the fetched CPEs converted: %d of %d CPEs`.
  - **`func convertChunks(ctx context.Context, cpes *models.FetchedCPEs, fetchType models.FetchType, yield func([]models.CategorizedCpe) error) (converted int, err error)`** (`convert.go`) restates `deleteAndInsertCpes`' insert loop:
    - `cpes.CPEs` with `deprecated=false`, then `cpes.Deprecated` with `true`, each in chunks of `convertChunk = 5000`, through `models.ConvertToModels(chunk, fetchType, deprecated)`.
    - After `yield` returns nil, the chunk's entries are set to `models.FetchedCPE{}`, so the fetched strings can be collected while the load goes on (bound-ingest-memory D3, applied to NVD).
    - The notice says what changed: the chunk size, the delete step (a new generation has no old rows), and `yield` in place of `tx.Create`.
    - Test seams, package-level: `var convert = models.ConvertToModels` and `var convertChunk = 5000`.
  - **`var convertHashes = map[string]string{…}`:** the sums of `models/models.go` `ConvertToModels` and `db/rdb.go` `RDBDriver.deleteAndInsertCpes`. Key them as `scanHTTPPaths` (`httppaths_test.go`) names declarations. That key format is UNVERIFIED here: take it and the sums from the first run's "got" output, after reading both functions at the tag: `gh api "repos/vulsio/go-cpe-dictionary/contents/db/rdb.go?ref=v0.10.0" --jq .content | base64 -d`.
  - **`ApplyUpstreamSettings()`** does nothing. `setUpstreamRevision` is deleted, and the `version.go` package comment drops `fetch_meta`.

- [ ] **Step 1: Write the failing tests** (`load_test.go`; each loads through `ingest.Run`, or `store.NewBuild` + `LoadFile` + `Publish`, over `t.TempDir()`, after `upstreamSettings(t)`)

```go
func publishFeed(t *testing.T, root, feed string, cpes models.FetchedCPEs) store.Meta // helper, used by Task 5: Run-free NewBuild+LoadFile(WithFetchSteps)+Publish with Module/Item/SchemaVersion set;
                                                                                     // its step returns slices.Clone of both lists on every call, because convertChunks zeroes the entries it read and a FetchedCPEs copy shares them (phase 2 F12)

func TestFileSourceIdentity(t *testing.T)          // StoreItem({Feed:"vuls"}) == "vuls"; SchemaVersion() == 1; NewSource(...) satisfies ingest.FileSource and not ingest.DBSource
func TestLoadFilePublishesFeed(t *testing.T)       // nvd: CURRENT in cpe/nvd; meta Module "cpe", Item "nvd", UpstreamVersion == upstreamVersion(), UpstreamRevision "", Records == rows in cpe
func TestLoadFileStoresConvertedRows(t *testing.T) // every parity feed: multiset of stored (vendor, product, cpe_uri, cpe_fs, title, deprecated) == ConvertToModels over parityFeeds[feed] (both lists)
func TestLoadFileFeedsAreSeparate(t *testing.T)    // ports TestLoadReplacesOnlyItsFeed: reloading vuls leaves nvd's CURRENT and rows untouched
func TestLoadFileFetchFailureKeepsCurrent(t *testing.T) // ports TestLoadFetchFailureKeepsRows: Run reports Failed 1; CURRENT unchanged; status/cpe.json lastError names the fetch
func TestLoadFileEmptyFetchFails(t *testing.T)     // ports TestFetchStepEmptyFails and TestLoadEmptyFetchKeepsRows: errNoCPEs; no temp file left; CURRENT unchanged
func TestLoadFileShortConvertFails(t *testing.T)   // convert seam dropping the last row of each chunk: vuls fails with shortConvertError, CURRENT unchanged; jvn with one of two rows kept publishes
func TestCheckStorable(t *testing.T)               // table: NUL in each of the five text columns, invalid UTF-8 in each, valid non-ASCII ("日本語"): error names the column for the first ten, nil for the last
func TestLoadFileRejectsUnstorableValue(t *testing.T) // Review focus 5: publish vuls; reload with a title "a\x00b" (titles pass through ConvertToModels unchanged): Run reports Failed 1, the earlier generation still CURRENT, status unavailable
func TestLoadFileCancelledBetweenChunks(t *testing.T) // ctx cancelled in yield of chunk 1 of 3 (convertChunk lowered by the seam): context.Canceled, CURRENT unchanged
func TestConvertChunksDropsFetched(t *testing.T)   // after convertChunks, every entry of both lists is the zero FetchedCPE; converted == fetched strings; deprecated set only from Deprecated
func TestConvertChunksOrder(t *testing.T)          // yield sees every CPEs chunk before any Deprecated chunk; chunk sizes 5000,5000,…,rest
func TestConvertMatchesUpstream(t *testing.T)      // hashes from scanHTTPPaths(upstreamSourceDir(t)) for the two convertHashes keys equal the pinned sums
func TestCopiedFilesCarryNotice(t *testing.T)      // copiedFromGoCPE = {"convert.go"}: each carries "Apache License" and go.mod's go-cpe version; no other *.go file in the package carries a go-cpe notice
func TestApplyUpstreamSettingsSetsNothing(t *testing.T) // cpeconfig.Revision = "x"; ApplyUpstreamSettings(); still "x" (replaces TestSetUpstreamRevision and source_test's TestApplyUpstreamSettings)
```

In `cmd/vulnfeed/cpe_test.go`:
- `withCpeSteps(t, steps map[string]cpe.FetchStep)` and `cpeFileStatus(t)` helpers;
- `TestIngestCpeFeedFailsExit3`, ported from `cpe_integration_test.go` onto a temp `storage.dir` with an unreachable ingest DSN. The vuls step fails: exit 3, nvd `ok`, vuls `unavailable`, nvd's `CURRENT` present, vuls's absent;
- `TestIngestCpeNeedsNoDatabase`: `ingest cpe --feed vuls` with fixture steps and an unreachable ingest DSN exits 0.

- [ ] **Step 2: Run them to see them fail**

Run `go test ./internal/source/cpe/ ./cmd/vulnfeed/ -run 'FileSource|LoadFile|CheckStorable|ConvertChunks|ConvertMatches|CopiedFiles|ApplyUpstream|IngestCpe'`. Expected: FAIL.

- [ ] **Step 3: Implement `convert.go`, `LoadFile` and `writeFeed`, move the PostgreSQL load to `load_postgres.go`, move the cmd helpers, delete the ported files**

- [ ] **Step 4: Run the checks**

Run `go test -race ./internal/source/cpe/ ./internal/ingest/ ./cmd/vulnfeed/ && make lint && make test-integration`.

Expected: PASS. The tagged cpe tests still pass through `loadPostgres`. `make lint` compiles every tagged file.

- [ ] **Step 5: Commit** `owned-sqlite-storage: load cpe into a published generation per feed`

### Task 5: `cpe` reads from files; parity; drop the PostgreSQL read path

This task also deletes everything that depends on the old `Store` or the PostgreSQL load (phase 2 F1). Its commit must pass `make lint` with the `integration` tag.

**Files:**
- Modify:
  - `internal/source/cpe/store.go`, rewritten over `store.Reader`;
  - `internal/source/cpe/lists.go`: `newLists(logger)` with no stamp; `listStamp`, `maxID` and `ListPairs`/`ListEntries` move onto views;
  - `internal/source/cpe/search.go`: `Search` runs on one view; `flatten` uses `slices.SortStableFunc`;
  - `internal/source/cpe/mount.go`;
  - `internal/source/cpe/api.go`: comments only (the search-gate comment drops `db.PoolConns`; the `impossibleValue` comment cites the load's `checkStorable`);
  - `internal/source/cpe/dto_test.go`: `TestFieldCoverage` reasons that cite `fetch_type`, if any;
  - `cmd/vulnfeed/modules.go`: `cpe.Mount(cfg.Storage.Dir, cfg.Sources.CPE, logger)`;
  - `cmd/vulnfeed/overload_integration_test.go`: drop the `cpe` row of `overloadedRequests` and the cpe mention in the comment.
- Create: `internal/source/cpe/reads.go` (the view's four reads), `internal/source/cpe/upstream_reads_test.go`, `internal/source/cpe/parity_test.go` (no tag)
- Delete:
  - from `internal/source/cpe/`: `driver.go`, `driver.s`, `driver_test.go`, `linkname_test.go`, `table.go`, `table_test.go`, `rows.go`, `load_postgres.go`, every `*_integration_test.go` (including `parity_record_integration_test.go`), and in `store_test.go` the tests `TestOpenRetries`, `TestOpenCauseHidesDSN`, `TestReadUnreachableIsUnavailable` and `TestReadPoolLazy`.
- Test: `internal/source/cpe/store_test.go`, `internal/source/cpe/lists_test.go`, `internal/source/cpe/search_test.go` (one new test), `cmd/vulnfeed/cpe_test.go`, `cmd/vulnfeed/modules_test.go`

**Interfaces:**
- Consumes:
  - Task 1's `parityScenarios`, goldens, `cpeHandler`, `parityGet` and `readParityGolden`;
  - Task 2's `Stamp.Gen` and `GetAt`;
  - Task 4's `publishFeed`;
  - `store.NewReader`, `Handle`, `SchemaError` and `ErrNotPublished`.
- Produces:
  - **`func NewStore(storageDir string, feeds config.CPESource, logger *slog.Logger) *Store`** holds one `*store.Reader[*sqlitedb.Queries]` per *enabled* feed, in feed order, opened lazily. `prepare` is `sqlitedb.Prepare`.
  - **`type view struct`**, one handle per enabled, published feed, in feed order.
    - **`func (s *Store) acquire(ctx context.Context) (*view, error)`:** `ErrNotPublished` skips that feed.
      - On any other error, it releases what it holds and returns `s.readFailure(ctx, what, err)`.
      - `readFailure` keeps a context error, wrapped so that `errors.Is(err, ctx.Err())` holds; the API answers 499.
      - Otherwise `readFailure` logs at ERROR, once per failure, `the cpe data cannot be read; CPE requests answer 503 until the next ingest cpe`, with `feed` and `error`, and returns `fmt.Errorf("%w: %w", ErrUnavailable, err)`.
    - **`func (v *view) stamp() cache.Stamp`** returns `Stamp{Gen: "nvd=<gen>;vuls=<gen>;jvn=<gen>"}` over the view's feeds. `v.empty()` is true when no enabled feed is published.
    - **`func (v *view) release()`.**
  - **`reads.go`**, each over every handle of the view, mapping query errors through `readFailure`:
    - `func (v *view) pairs(ctx) ([]pairRow, error)`;
    - `entries(ctx, vendor, product string) ([]cpeRow, error)`;
    - `titles(ctx) ([]string, error)`;
    - `titleCPEs(ctx, titles []string) ([]titleCpe, error)`.
    - Rows keep feed order, then SQL order, so `sortUnique` and `flatten` keep the first feed's smallest `cpe_fs` (Global constraints, Order).
  - **`ListPairs`, `ListEntries` and `Search`:**
    - With no enabled feed, nil, as today.
    - Otherwise each acquires a view and defers its release.
    - `v.empty()` gives nil, never loaded.
    - Otherwise `s.lists.GetAt(ctx, v.stamp(), key, build)`, where build reads through `v`. `Search` ranks and reads `titleCPEs` on the same view.
    - `s.betweenReads`, a test seam, runs between ranking and `titleCPEs`.
    - `listEntries`' empty-list rule (`errNoEntries`) is unchanged.
  - **`func (s *Store) Ready(ctx context.Context) error`:** the first non-nil `Check` over the enabled feeds' readers, in feed order.
  - **`func (s *Store) Close()`.**
  - **`func Mount(storageDir string, cfg config.CPESource, logger *slog.Logger) (api.Mount, error)`** returns `api.Mount{Module: Register(s, logger), Close: s.Close, Ready: s.Ready}` and a nil error.
  - The `Reader` interface (`api.go`) is unchanged. `statusEndpoint` needs no change, because cpe is now a `FileSource`.

- [ ] **Step 1: Write the failing tests**

```go
func TestParity(t *testing.T) {
	// for each parityScenarios entry: publishFeed every Loaded feed into a fresh t.TempDir(); NewStore(root, sc.Feeds);
	// for every line of testdata/parity/<sc.Name>.golden: GET through cpeHandler; status equal and body bytes.Equal
	// also: lines replayed == lines recorded, and > 0
}
func TestReadsMatchUpstream(t *testing.T)    // oracle (replaces the PostgreSQL one): upstreamSettings; cpedb.NewDB("sqlite3", <temp file>, false, cpedb.Option{}) then InsertCpes for each parity feed;
                                             // our Store over the same feeds, every feed enabled:
                                             //   ListPairs as vendor/product == set of GetVendorProducts (current+deprecated);
                                             //   for every pair, ListEntries (uri, deprecated) == GetCpesByVendorProduct(vendor, product) split by deprecated, called with the raw values:
                                             //     SQLite LIKE has no escape character and is ASCII case-insensitive, so the fixture keeps every value matching only itself (assert that first);
                                             //   for every title, GetSimilarCpesByTitle(title, 1, edlib.Jaro)[0] is that title, and its CPEs == the uris of Search(title, 50) restricted to that title
func TestReadsMaskDisabledFeeds(t *testing.T) // ports the PostgreSQL test: vuls disabled with a published vuls file: no vulsio pair, golang/go only nvd's deprecated 1.4, no vuls-only title; every feed disabled: all empty
func TestReadsWildcardsLiteral(t *testing.T)  // ports: linux/linux_kernel 120 entries; linux/linux%, linux/linux_kerne_, linux/% empty; acme/multi\-tool has the jvn and vuls CPEs
func TestEntriesDuplicateKeyIsFixed(t *testing.T) // nvd and vuls files with the same (uri, deprecated) and different fs: the nvd fs wins; within one file the smallest fs wins (rows inserted in reverse)
func TestStoreNeverLoaded(t *testing.T)       // empty storage dir: the three operations answer as never loaded; Ready == nil; nothing is created under the dir
func TestStoreSchemaMismatch(t *testing.T)    // Review focus 2: nvd published with schema 2, vuls fine: all three operations 503 "the CPE database is unavailable"; Ready returns *store.SchemaError;
                                              // across 10 requests the open is attempted once (store.testHook is package-private, so assert through the Reader's cached error: errors.Is on the same *SchemaError value each time)
func TestStoreDisabledFeedNotRead(t *testing.T) // jvn disabled with a schema-2 file: 200s; Ready == nil
func TestStoreMissingGeneration(t *testing.T) // vuls's CURRENT names a deleted file: 503; after a new publish: 200 with the new data
func TestListsFollowGeneration(t *testing.T)  // ListPairs built once for g1 (log line count); republish vuls with a new pair: the next ListPairs holds it, built once more; a third call builds nothing
func TestSearchDuringRepublish(t *testing.T)  // Review focus 3: betweenReads publishes vuls g2 retitling "Vuls Only Tool"'s CPE: that response's matches all come from g1; the next search ranks g2's titles
func TestCursorAcrossRepublish(t *testing.T)  // Review focus 4: walk /v1/cpes/linux/linux_kernel?limit=1 to page 3; republish nvd with version 6.0.0 (sorts before the cursor): the next page is the entry after the cursor key, not a 422, not a repeat
func TestStoreConcurrentReads(t *testing.T)   // 16 goroutines x the three operations for 2 s while vuls publishes 10 generations: no error; -race clean
func TestStoreWritesNothing(t *testing.T)     // after every operation on a published dir, the file list and mtimes under storage.dir are unchanged (TEST-004 for cpe)
```

In `lists_test.go`, `TestPairListsLRU` and `TestEmptyPairListNotCached` use `GetAt` with fixed `Stamp{Gen: …}` values. In `store_test.go`, `TestEnabledFetchTypes` becomes `TestEnabledFeeds`: readers exist for the enabled feeds only, in feed order.

`search_test.go` gains `TestFlattenDuplicateKeyIsFixed`: two `titleCpe` with the same (title, uri, deprecated), in either input order, give the first one.

In `cmd/vulnfeed/cpe_test.go`, port `cpe_serve_integration_test.go`'s cases onto a temp `storage.dir` and the unreachable `secretServeDSN`. Use `serveHandler`, `withCpeSteps` and `runCLI ingest cpe`:
- `TestServeCpeOperations`;
- `TestServeCpeDisabledFeedWithOldFile`;
- `TestServeCpeAllFeedsDisabled`;
- `TestServeCpeNeverLoaded`;
- `TestServeCpeFollowsLoad`;
- `TestServeCpeUnreadableGeneration`, which replaces `TestServeCpeDatabaseDown`: a schema-2 generation answers 503 with the fixed text, and `/readyz` answers 503.

In `cmd/vulnfeed/modules_test.go`, add `TestStatusEndpointCpeItems` (Review focus 1):
- With a db record for (cpe, vuls) and no files, the status is `unavailable` and `lastError` is the moved text.
- After a generation is published in `cpe/vuls`, the status is `ok`.
- `cpe/jvn`, disabled, stays `disabled`.

- [ ] **Step 2: Run them to see them fail**

Run `go test ./internal/source/cpe/ ./cmd/vulnfeed/ -run 'Parity$|ReadsMatch|ReadsMask|ReadsWildcards|Duplicate|Store|ListsFollow|SearchDuring|CursorAcross|ServeCpe|StatusEndpointCpe|PairLists|EmptyPairList|EnabledFeeds'`. Expected: FAIL.

- [ ] **Step 3: Implement the file-backed store, update `modules.go`, delete the PostgreSQL read path and its tests**

- [ ] **Step 4: Run the checks**

Run `go test -race ./internal/source/cpe/ ./cmd/vulnfeed/ && make lint && make spec && git diff --exit-code api/ && git diff --exit-code 64b8220 -- internal/source/cpe/api_test.go && git diff 64b8220 -- internal/source/cpe/api.go`.

Expected:
- PASS;
- `api/` unchanged;
- `api_test.go` unchanged: the search gate's tests (`TestSearchBusy`, `TestSearchSlotFrees`, `TestSearchWaitCancelled`, `TestSearchDeclaresSameErrors`) pass as they are, which is the phase's "search gate behaviour unchanged" criterion;
- the `api.go` diff is comment lines only. Read it.

Any golden that fails stops the task. Find the cause and never re-record. If the cause is not the duplicate-key choice (Global constraints, Order), stop for the owner (spec "Open questions").

- [ ] **Step 5: Confirm no PostgreSQL or upstream `db` code is left in cpe**

Run:

```sh
rg -n 'go:linkname|gorm\.io|jackc/pgx|internal/db"|cpedb\.' internal/source/cpe --glob '!upstream_reads_test.go'
go list -deps ./internal/source/cpe | rg 'go-cpe-dictionary/db$|jackc/pgx|gorm.io/driver/postgres|internal/db$'
```

Expected: both print nothing. The oracle test may import `cpedb`; `go list -deps` without `-test` ignores it.

- [ ] **Step 6: Commit** `owned-sqlite-storage: serve cpe from its generations`

### Task 6: shrink `internal/db` to `cve`

**Files:**
- Modify:
  - `internal/db/dsn.go`: `SourceSchemas = []string{"cve"}`, with comments;
  - `internal/db/dsn_test.go`: `"cpe"` becomes `"cve"`;
  - `internal/db/prepare_integration_test.go`: the schema lists, and line ~295;
  - `internal/db/lazy.go`: the ceiling comment becomes 1 × `DriverCalls` + 2 × `PoolConns` = 1 × 8 + 2 × 4 = 16 (cve's driver and pool, and serve's pool). Recompute from `NewLazyDriver`/`NewLazyPool` call sites first: `rg -n 'NewLazyDriver|NewLazyPool|PoolConfig\(' --type go internal cmd`;
  - `deploy/sql/roles.sql`: the comment, 16 under the unchanged `CONNECTION LIMIT 50`;
  - `internal/ingest/select_test.go`: the stub schemas `"cpe"` become `"cve"`;
  - `internal/ingest/source.go`: doc comments naming cpe as a DBSource, if any;
  - `go.mod` and `go.sum`, through `go mod tidy` only if it shows a diff. Nothing is added.
- Test: `internal/db/prepare_integration_test.go`

**Interfaces:** none new.

- [ ] **Step 1: Write the regression test**

`TestPrepareLeavesCpeSchemaAlone` (integration, `internal/db`):
- Create schema `cpe` with a table, then run `Prepare`: the table still exists.
- On a fresh database, `Prepare` leaves no `cpe` row in `pg_namespace`. This half fails before the fix (phase 2 F8).
- `SourceSchemas` equals `[]string{"cve"}`.

- [ ] **Step 2: Run it to see it fail**

Run `go test -tags=integration ./internal/db/ -run '^TestPrepareLeavesCpeSchemaAlone$'`. Expected: FAIL on the fresh-database half.

- [ ] **Step 3: Make the changes above**

- [ ] **Step 4: Run the checks**

```sh
go build ./... && go vet ./... && go test ./... && make sqlc-check && go mod tidy -diff
rg -n 'SourceSchemas|"cpe"' internal/db internal/ingest --type go
```

Expected: PASS. `rg` shows no `"cpe"` schema use, and `go mod tidy -diff` is empty or only removes requirements.

- [ ] **Step 5: Run** `make lint test test-integration`. Expected: PASS.

- [ ] **Step 6: Commit** `owned-sqlite-storage: drop cpe from the PostgreSQL schemas`

### Task 7: deployment, real-data comparison, docs, final verification

**Files:**
- Modify:
  - `deploy/e2e.sh`, `deploy/tests/full-ingest.sh` and `deploy/tests/README.md`;
  - `deploy/tests/compare.sh`, with a `cpe` mode;
  - `README.md` (storage sentences);
  - `CLAUDE.md`: line 5, the repo-map row for `internal/source/*`, the connection invariant (1 × 8 + 2 × 4 = 16, with `cpe` like `msrc` and `oval`), and the "Upstream drivers in `serve`" bullets, which now apply to `cve` only;
  - `.claude/rules/upstream-cpe.md`, rewritten;
  - `.claude/rules/core.md`: the `DBSource`/`FileSource` lists, `SourceSchemas`, the connection sum, `internal/cache` (`Stamp.Gen`, `GetAt`), and the `config.Revision` sentence (cve and oval only);
  - `.claude/rules/deploy.md`: e2e, `full-ingest.sh` and `compare.sh … cpe`;
  - the spec's "`docs/architecture/` updates" section.

**Interfaces:**
- **`deploy/e2e.sh`, CPE part:**
  - The vendor, product and title come from the vuls feed, not PostgreSQL. Download `https://raw.githubusercontent.com/vulsio/go-cpe-dictionary/master/annotation/vuls.json`, the URL `fetcher/vuls/vuls.go` fetches at v0.10.0.
  - With `jq`, take the first entry with a non-empty `title` whose first CPE's fields 4 and 5 (vendor, product) match `^[a-z0-9_]+$`. For such values the FS field equals the stored WFN value.
  - After `ingest cpe --feed vuls`, check through a created container that `/var/lib/vulnfeed/cpe/vuls/CURRENT` exists, as for oval.
  - The three API checks stay.
  - The examples' `ex_cpe` still comes from PostgreSQL, since cve is still there.
- **`deploy/tests/full-ingest.sh`:** the schema-size query drops `cpe`. It sizes `cpe` with `du` of the `vfdata` volume, per item, as for oval. The README gains a dated row for `SOURCES=cpe`: time, peak memory and disk, beside today's 6.5 min, 4.8 GiB and 0.9 GB.
- **`compare.sh <old-git-ref> cpe`:**
  - **Feeds:** both sides run `ingest cpe` with the default feeds (nvd and vuls; jvn off). go-cpe's feeds cannot be pinned: nvd fetches GHCR tags by name, and vuls fetches `master`. So the two ingests run back to back.
  - **Requests:**
    - each side walks `listCpeVendorProducts` (`limit=50`, the maximum) and stores each page;
    - from the old side's walk, the sampler (seed 5) picks `COMPARE_SAMPLE` (2,000) pairs, written once and replayed on both sides. Each pair's `listCpes` is walked at `limit=50`, and the concatenated pages are stored;
    - `COMPARE_SEARCH` (default 200) search queries `"<vendor> <product>"`, with WFN backslashes removed, taken from the first sampled pairs, at `limit=50`. Requests run one at a time, so the 2-slot gate never answers busy;
    - plus `/v1/cpes/nosuch/pair` and `/v1/cpes/vendor-products?cursor=!!`.
  - **Comparison:** status and body byte for byte, with no canonicalization, since no CPE array has unspecified order.
  - **Output:** the existing last line and the evidence kept on difference. The README tells the operator to check each difference against the feed before counting it.
  - The `msrc` and `oval` modes are unchanged.

- [ ] **Step 1: Update `e2e.sh` and `full-ingest.sh`; run** `make e2e`. Expected: every check passes, with the CPE checks against files.

- [ ] **Step 2: Add the `cpe` mode and run it against the pre-phase-3 ref**

Run `deploy/tests/compare.sh 64b8220 cpe`. The owner's `vulnfeed-local` stack must be down first.

Expected: `compare: 0 of N requests differ`, exit 0. Any difference:
1. is checked against the feed;
2. counts only if the feed did not change between the two ingests;
3. is recorded in the README's "Comparisons" row with its triage.

A counted difference stops for the owner.

- [ ] **Step 3: Measure the full cpe ingest**

Run `make full-ingest SOURCES=cpe`. Record time, peak memory and disk in `deploy/tests/README.md`.

If the peak exceeds the 8 GiB `GOMEMLIMIT` default, stop for the owner. If it is below today's 4.8 GiB, say so, and say whether the goroutine-leak reading (Builder calls) is borne out. That reading stays UNVERIFIED unless a heap or goroutine profile is taken.

- [ ] **Step 4: Update CLAUDE.md and the rules**

`upstream-cpe.md` describes:
- the item layout (`cpe/<feed>/`), the table and its indexes;
- what cpe relies on upstream: the three fetchers, `ConvertToModels`' one-result-per-entry rule and its need for `threads`, and the ported loop (`convert.go`, `TestConvertMatchesUpstream`, `TestCopiedFilesCarryNotice`);
- the oracle (`TestReadsMatchUpstream` on go-cpe's own SQLite driver, test-only), the parity goldens (`testdata/parity/`), `TestHTTPPathsMatchUpstream` and `TestFieldCoverage`;
- **CARRY TO PHASE 4:** the driver switch makes go-cpe's `db` package (glebarez) unlinkable beside modernc. Convert `TestReadsMatchUpstream` into recorded goldens before switching, as for oval's oracle.

Its "On a go-cpe bump" list drops `TestNewDBName`, `TestLinknameSignatures`, `TestCpeTableName`, `TestLoadDetectsUncommittedInsert` and `TestLoadDetectsShortInsert`, and adds `TestConvertMatchesUpstream`, `TestReadsMatchUpstream`, `TestLoadFileStoresConvertedRows` and `TestParity`.

- [ ] **Step 5: List the `docs/architecture/` updates**

Append "What phase 3 (`cpe`) built that these updates must record" to the spec's existing section, in the style of phases 1 and 2. Do not edit `docs/architecture/`. Cover:
- `04-DOMAIN-MODEL.md`'s CPE storage row;
- `06-ARCHITECTURE.md`:
  - "Database setup": `Prepare` creates `cve` and `meta` only;
  - "Serve's connection bounds": 16;
  - the CPE module's package detail: no linkname, no `fetch_meta`, no `MAX(id)` stamp, no commit check, the stamp is the generation tuple, `/readyz` checks the cpe items;
- `02-REQUIREMENTS.md` CON-002, `01-PROBLEM-STATEMENT.md` and `05-ARCHITECTURE-EVALUATION.md`;
- `08-IMPLEMENTATION-ROADMAP.md`: 28 becomes 16, and phase 3 as built;
- `09-VALIDATION-PLAN.md`: the CPE parity goldens, `compare.sh … cpe`, and TEST-021 retired for cpe;
- the archived `cpe-source` scenarios this phase supersedes:
  - "A missing CPE table after the first load is a read failure" (a 500): an unreadable generation now answers 503, per spec §5;
  - the commit-check and short-insert scenarios: a short conversion now keeps the earlier generation;
  - "Lists follow a committed insert of a failed load": impossible by construction;
- the departures recorded in this phase:
  - NUL and invalid-UTF-8 values fail the item;
  - no `part` column;
  - the count guard moved before publish;
  - convert chunks of 5,000;
  - `ApplyUpstreamSettings` is a no-op;
  - readers for enabled feeds only;
  - the duplicate-key `formattedString` rule.

- [ ] **Step 6: Run the full verification**

Run `make check && make test-integration && make e2e && git diff --exit-code 64b8220 -- api/`. Expected: every step PASSes, and `api/` is unchanged since phase 2.

- [ ] **Step 7: Commit** `owned-sqlite-storage: cpe deployment checks, real-data comparison and docs`

---

## After this plan

Stop for the owner, who reviews and starts phase 4 (`cve`, then PostgreSQL removed). Phase 4 inherits:
- `cache.Stamp.Gen` and `GetAt`, which `cve`'s lists can take over;
- the goval and go-cpe oracle tests to convert into goldens before the driver switch;
- the read-error mapping, now in three modules (`msrc` `lookup`, `oval` `read`, `cpe` `readFailure`). Lift it into `internal/store` or `internal/api` when `db.ReadFailure` goes;
- `compare.sh` with a `cve` mode.
