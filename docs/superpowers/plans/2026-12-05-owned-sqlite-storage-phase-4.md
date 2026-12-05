# Owned SQLite storage: implementation plan, phase 4 (`cve`, then PostgreSQL removed)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task by task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Move `cve` from go-cve-dictionary's PostgreSQL tables to owned SQLite generations, one per feed (`cve/<feed>` for the eight feeds), with the API unchanged. Then remove PostgreSQL from the whole product (config, `serve`, `ingest`, status, compose, e2e, `internal/db`, roles) and switch the SQLite driver to `modernc.org/sqlite`, so that `go list -deps ./cmd/vulnfeed` holds no upstream `db` package, no pgx and no glebarez.

**Architecture:**
- **`cve` becomes an `ingest.FileSource`.** Each feed item is one SQLite generation with three tables: `record` (one row per CVE, the feed's array of upstream models for that CVE, zstd JSON; NVD also keeps the published API item as `source`), `cpe_row` (every CPE row of the six CPE-bearing feeds, keyed for the by-CPE lookup) and `advisory` (euvd, fortinet, paloalto, cisco).
- **The load calls upstream's own fetch and convert steps.** The NVD and MITRE year loops and JVN's merge loop, which today live only inside upstream's `Insert*`, are ported with go-cve's Apache-2.0 notice and held to upstream by hash tests. A record writer groups records by CVE, merging across chunks and years, in bounded batches.
- **`serve` reads through one `store.Reader` per enabled feed.** A request acquires one handle per enabled, published feed (a *view*) and does every read through it. The list cache's stamp is the view's generation tuple (`cache.Stamp.Gen`, `GetAt`). `listCvesByCpe` takes its ID page and its details from one view.
- **CPE matching is ported** (`match`, `isSamePartVendorProduct`, `filterCveDetailByCpeURI` and their helpers), replacing the linknames. Its results are first recorded from the linknamed upstream functions as a golden, then held by that golden and by hash tests.
- **Then PostgreSQL goes:** `internal/db`, `dbtest`, the serve pool, `Prepare`, `DBSource`, the `meta.source_status` fallback, the `database.*` settings (refused at load), the compose `postgres` service, `initdb/` and `deploy/sql/`. The goval and go-cpe read oracles become recorded goldens, and the driver switches to `modernc.org/sqlite`.

**Tech stack:** Go 1.27.4 with `CGO_ENABLED=0`. Until Task 11: `github.com/glebarez/go-sqlite` v1.21.2 (driver `sqlite`, SQLite 3.41.2). From Task 11: `modernc.org/sqlite`, version verified and pinned in Task 11 (at plan time v1.64.0, bundling SQLite 3.54.1). sqlc v1.31.1 (`tools/sqlc`). go-cve-dictionary v0.16.2: fetchers and models only once Task 6 lands. Huma v2.

**Spec:** `docs/superpowers/specs/2026-12-04-owned-sqlite-storage-design.md`. Read:
- §2 and §3, the `cve` row, "Source records" and "CPE rows for the CVE module";
- §4 and §5, list caches and `/readyz` in particular;
- §6, every `cve` row of the table, "Copied upstream logic" and "Known divergence kept on purpose";
- §7 (configuration, compose, driver), §8, §9;
- O5, the Phases table (phase 4), Verification, Risks;
- every "What phase N built", "departs" and "notes" section at the end.

The phase 3 plan (`docs/superpowers/plans/2026-12-05-owned-sqlite-storage-phase-3.md`) and its code in `internal/source/cpe` are the pattern: `publishFeed`, `parityFeed`, the view, `readFailure` over `store.ReadOutcome`, `GetAt`'s returned stamp. Where this plan and the code differ, the code in `internal/store`, `internal/ingest`, `internal/cache` and `internal/source/{cpe,oval,msrc}` wins.

**Scope:** spec phase 4 only. Commits name the topic: `owned-sqlite-storage: <what>`. Never push, tag or open a pull request. `dc6c406` (local `staging` after phase 3) is the commit phase 4 starts from.

## Global constraints

- **Driver until Task 11:** only the blank import in `internal/store/driver.go`; never import `modernc.org/sqlite` before Task 11. SQLite 3.41.2 features only: STRICT, `WITHOUT ROWID`, `ON CONFLICT … DO UPDATE` and row values are fine; `->>`, JSONB and anything newer are not.
- **Builds:** `CGO_ENABLED=0`; `GOOS=darwin go build ./...` and `GOOS=windows go build ./...` compile.
- **Item names:** `StoreItem(it) = it.Feed`, so the files are `<storage.dir>/cve/<feed>` for `nvd`, `vulncheck`, `euvd`, `cisco`, `paloalto`, `mitre`, `fortinet` and `jvn`. The status key stays (cve, feed).
- **`meta`:**
  - `module` is `cve`; `item` is the feed; `schema_version` is `storeSchemaVersion` (1);
  - `upstream_version` is go-cve's version (`upstreamVersion()`);
  - `upstream_revision` is `""`: `fetcher.FetchFromGHCR` returns only a directory, and the MITRE and Fortinet archives expose no commit (verified at v0.16.2, `fetcher/fetcher.go`);
  - `records` is the `record` rows written.
- **CVE form:** a record is keyed by a CVE ID that passes `cveid.Valid`. A record whose key does not is skipped and counted, never stored. The `record.cve_id` CHECK uses oval's GLOB form (`internal/source/oval/sql/schema.sql`). EUVD records are keyed by each alias that passes `cveid.Valid`.
- **API:**
  - Until Task 7, `make spec` leaves `api/` unchanged. From Task 7 the only allowed `api/` difference from `dc6c406` is O5: the `/readyz` description and `info.version` `0.1.0` → `0.1.1` (a patch bump: below 1.0.0 oasdiff treats a minor bump as major). `make api-breaking` stays green.
  - `ErrUnavailable`'s text `the CVE database is unavailable` stays byte for byte, as phases 1 to 3 kept theirs. So does `/readyz`'s 503 detail `database is unreachable` (O5 allows the description only).
  - Struct tags and operation texts in `api.go` and `list_api.go` do not change.
- **Order:**
  - Every list the API pages keeps today's order: CVE IDs by `cveid.Sort`, advisories by advisory ID in byte order with each `cveIds` sorted by `cveid.Sort`, batch answers in first-request order.
  - Unspecified order today (spec §6): each feed's array for one CVE (GORM `Find` with no `ORDER BY`), and every preloaded child array inside a record. The new store fixes the feed arrays by a natural key (Task 5's `recordOrder`) and keeps each record's child arrays in the converter's order. Parity compares the unspecified ones as multisets (Task 1's `parityEqual`).
- **Upstream code:** every ported function keeps go-cve's Apache-2.0 notice and is held by a hash test against the pinned source, keyed as `scanHTTPPaths` keys declarations (`<file>:<func>` or `<file>:<Recv>.<func>`, confirmed in phase 3). A cve `TestCopiedFilesCarryNotice` guards the notices.
- **Memory:** keep `bound-ingest-memory` D1 to D3, and bound the NVD feed (the largest): convert and write one year at a time, drop each converted year once written, and hold at most `insertBatch` records in the writer. `GOMEMLIMIT` stays 8GiB.
- **Upstream globals:** `ingest` still calls `SetUpstreamSettings` (spec §4). go-cve's `config.Revision` is read only by its `db` package and its `version` command (checked at v0.16.2), so cve's `ApplyUpstreamSettings` becomes a no-op, like cpe's.
- **Before each commit:** `make lint test`. `make lint` runs with the `integration` tag, so every tagged file must compile at every commit. A task that changes PostgreSQL code also runs `make test-integration`. Before the last commit: `make check`, `make test-integration` and `make e2e`.
- **Test names:** a test name in a tagged file must never be declared in an untagged file of the same package in the same commit. Port a test, then delete its original in the same task.
- **Fixtures:** fixture constructors are functions returning fresh values (`parityRecords(feed)`), never shared package variables that a load could change (phase 3 F1, phase 2 F12). The record writer zeroes what it consumed.
- **Determinism:** a determinism test builds each fixture item at least 25 times with shuffled input order (phase 2 F11).
- **Guarantees are ported, not dropped:** a test that holds our code to upstream through PostgreSQL or a linkname is deleted only in the task that replaces its guarantee with a golden recorded from upstream, a hash test, or both (phase 2 I2).

## Review focus

These are the inputs most likely to bite a user that no task's feature tests would otherwise exercise. Each is pinned by a test in the task named.

1. **An upgrade from phase 3.** The cve data is in PostgreSQL and no cve file exists; each loaded feed has a file status record (status moved to files in phase 0). All six operations answer empty or 404, `/readyz` answers 200, and `/v1/sources` shows each loaded feed `unavailable` with `the data now lives in storage.dir; run vulnfeed ingest cve`. A config file or environment that still sets `database.*` is refused at load with a message naming `storage.dir` (Task 6 `TestStatusEndpointCveItems`; Task 8 `TestLoadRefusesDatabaseSettings`).
2. **A republish during `listCvesByCpe`.** The ID list is cached for generation 1, a feed republishes, and a second request rebuilds the list for generation 2 before the first request reads its details. The first response's page and details all come from the generation its view holds. The list's built stamp differs from the view's, so the list is recomputed uncached on that view (Task 6 `TestByCpeDuringRepublish`, `TestByCpeRebuiltOnStaleStamp`).
3. **One CVE spread over many upstream records of one feed.** A CVE named by several Cisco advisories, by several EUVD records (one of which lists the same alias twice), or by JVN entries in different years arrives across writer flushes and years. Its `record` row holds every record, ordered by `recordOrder`, with EUVD's duplicate kept as today's alias JOIN returns it (Task 5 `TestWriterMergesAcrossFlushes`, `TestEuvdDuplicateAliasKept`, `TestJvnMergeAcrossYears`).
4. **A record key outside the API's CVE form.** A Palo Alto or Cisco advisory whose `cve_id` is its own advisory ID, an EUVD `GHSA-…` alias, and an NVD `CVE-2024-123` are skipped at load and counted in one warning. No response changes: `getCve` already refuses such IDs with 422, `listCveIds` and the CPE lists already drop them, and an advisory left with no CVE is not listed (Task 1 seeds; Task 5 `TestLoadFileSkipsMalformedIDs`; Task 6 `TestParity`).
5. **An NVD tree that does not match what `Convert` returned.** A converted CVE whose file is not at `<year>/<CveID>.json`, or a CVE that reaches the writer twice, loads with NULL `source` and `source_sha256` and one warning naming the count, never failing the item (phase 2 notes, "source capture never fails an item"). A `Rejected` CVE is not stored, as today (Task 5 `TestLoadNvdSourceMissing`, `TestLoadNvdRejectedSkipped`).

## Owner decisions pending (default taken unless the owner says otherwise)

- **D1. `VULNFEED_DATABASE_*` environment variables.** Spec §7 refuses a *config file* that still sets `database.*`. An operator upgrading with an old compose file sets them as environment variables instead (`VULNFEED_DATABASE_SERVE_DSN`, `VULNFEED_DATABASE_INGEST_DSN`), which viper would silently ignore once the keys are gone.
  - **Default A:** refuse both, with the same message, through `viper.IsSet` (file and bound environment). The spec's reason, telling an operator still pointing at PostgreSQL where the data lives, applies to both.
  - **B:** refuse the file only, as the spec says; stale environment variables are ignored.
- **D2. `modernc.org/sqlite` version.** At plan time the latest is v1.64.0, published 2026-12-01 (four days old); v1.63.0 is 2026-11-22. Both are stable tags. **Default:** pin the latest stable tag found in Task 11 step 1 and record its date and SQLite version; the owner may ask for an older one.
- **Controller rulings (2026-12-05).**
  - **D1:** Default A is taken: refuse both the file key and the environment variables.
  - **D2:** in Task 11 step 1, pin the newest `modernc.org/sqlite` tag that is at least 7 days old and has no reported regression for its bundled SQLite. Maturity is preferred over freshness. Record the tag, its date and its SQLite version.
- **Phase 3 open decision, carried:** the invalid-UTF-8 NVD CPE row is still the owner's call (spec, phase 3 notes). Phase 4 must not change cpe's handling of it.

## Builder calls (spec "Left to the builder", or forced by the spec's own rules)

- **`record` has no `year` and `number` columns.** Spec §3 lists them so that `listCveIds` can be ordered in SQL by (year, number). `cveid.Compare` treats a number past int64 as numeric (`TestCompareMalformedAndEdges`, `CVE-2024-99999999999999999999`), which a STRICT `INTEGER` column cannot hold: the insert would fail a load that succeeds today. The list is built once per generation tuple and cached, so `ListRecordIDs` reads the primary key and `cveid.Sort` orders it in Go, as today. Recorded as a departure in Task 13.
- **`cpe_row` column names** follow `models.CpeBase` in snake case, except `update`, an SQL keyword, which is `cpe_update`. `seq` is a per-build counter, unique on its own, so a merge never renumbers rows. `env` is the JSON of the row's `EnvCpes`, NULL when there are none (always, with `full=false`).
- **`part` CHECK in ('a','o','h') is safe.** go-cpe's `WellFormedName.Set` refuses any other part, and refuses a logical value for part, so neither a stored row nor an accepted request can hold another (`common/well_formed_name.go` at the pinned pseudo-version; `naming.UnbindURI` decodes an empty part to `ANY`, which `Set` refuses). A model row whose `Part` is outside the set (a converter that builds `CpeWFN` by hand) could never equal a request's part today, so skipping its `cpe_row` changes no response; it is counted with the malformed IDs.
- **Feed arrays are sorted by `recordOrder`**, a natural key then the record's JSON bytes: `JvnID` (jvn), `EuvdID` (euvd), `AdvisoryID` (cisco, paloalto, fortinet), and the JSON bytes alone for nvd, vulncheck and mitre (one record per CVE in practice). Spec §6 prefers the converter's order where it is fixed. Here records of one CVE arrive across chunks, years and merges, so arrival order depends on the fetcher's walk order, which is UNVERIFIED as fixed for every feed. A key makes reloads byte-identical. Today's order is unspecified, so parity compares these arrays as multisets.
- **EUVD duplicates.** Today's `Get` joins `euvd_aliases` on `alias = ?`, so an EUVD record that lists the same CVE alias twice is returned twice. The writer appends a record once per matching alias, which reproduces it.
- **Advisory rows** hold only pairs whose CVE ID passes `cveid.Valid`, since `advisoryList` drops the rest today. EUVD's rows come from the same aliases (`GetAdvisoriesEuvd` takes aliases with the `CVE-` prefix; `cveid.Valid` then drops the rest).
- **Batch sizes:** the record writer flushes every `insertBatch` records (`store.DefaultBatch`, 5,000) through `store.Batcher`.
- **`recover.go` stays.** Spec §9 lists "`recover.go`'s need" as removed, but §6 keeps the batch fan-out of 8, and the ported filter runs on those worker goroutines. A panic there would end `serve`.
- **Redaction:** `ingest` keeps every generic pattern in `redact.go` (URL userinfo, keyword passwords, `dial`/`lookup` addresses), so a stored `lastError` keeps its current text. Only the ingest-DSN-derived values (`locationValues`, which needs `pgconn`) go, since there is no DSN.
- **`make test-integration` stays** as a target (CLAUDE.md, the spec's phase gate). Once no tagged file is left it runs the same tests as `make test` with the tag; its help text and `INTEGRATION_ENV` (testcontainers) go.
- **Dependencies that leave `go.mod`:** pgx, `gorm.io/driver/postgres`, `github.com/glebarez/go-sqlite`, `github.com/glebarez/sqlite`, and testcontainers-go with its postgres module (nothing uses them after Task 11). `github.com/knqyf263/go-cpe`, `github.com/hashicorp/go-version`, `github.com/knqyf263/go-rpm-version` and `github.com/MaineK00n/go-paloalto-version` become direct requirements of the port at the versions the module graph already selects. None is new to the binary.
- **Status records written only to `meta.source_status`** (runs before phase 0) are no longer read once the fallback goes (spec Phases, phase 4). Such an item reads `never-loaded` until its next ingest.

## Carried from phases 2 and 3 (controller)

Each is owned by the task named.

- **(a) Task 10:** before the driver switch, turn the goval-on-SQLite oracles (`internal/source/oval/upstream_reads_test.go`: `TestPackageReadsMatchUpstream`, `TestCveReadsMatchUpstream`) and the go-cpe one (`internal/source/cpe/upstream_reads_test.go`: `TestReadsMatchUpstream`) into recorded exhaustive goldens. Their `db` packages register glebarez's `sqlite` driver, and modernc registering the same name panics ("Register called twice").
- **(b) Task 13:** re-run `compare.sh` for `msrc`, `oval` and `cpe` beside `cve`, against `dc6c406`.
- **(c) Task 13:** TEST-019 measured again, `serve` memory with every item open and the `cache_size` knob.
- **(d) Task 13:** `/readyz` and `/v1/sources` cost with every item configured.
- **(e) Task 6:** the cve list cache takes `cache.Stamp.Gen` and `GetAt`, and honours `GetAt`'s built stamp where it combines a list with other reads. Whatever rule phase 3's final wave added to `internal/cache` for a never-seen older tuple applies unchanged.
- **(f) Task 11:** `gorm.io/driver/postgres` and pgx leave `go.mod`.
- **(g) Tasks 7 to 9:** `internal/db` (DSNs, `Prepare`, `LazyDriver`/`LazyPool`, overload mapping, `connect_timeout`) removed; the serve connection budget and `roles.sql` gone (Task 12); CLAUDE.md's "`serve`'s PostgreSQL use is bounded" rewritten (Task 13).
- **(h) Tasks 6 and 9:** the linkname driver, `TestLinknameSignatures`, `TestNewDBName` and `linkcheck.Signatures` removed. `linkcheck.ModuleDir` stays: the hash tests of cve, cpe and oval use it.
- **Task 6:** malformed parameter rows (whitespace-only, very long and dot-heavy values) for every path or query parameter that reaches a ported upstream function: `cpe` (ported matcher, `naming.UnbindURI`) and `cveId`. A 4xx problem+json or an empty 200, never a panic. In a new `malformed_test.go`, so `api_test.go` stays unchanged.

---

### Task 1: record the CVE parity goldens from today's path

Do this before any `cve` code changes.

**Files:**
- Create:
  - `internal/source/cve/parity_requests_test.go` (no build tag): fixtures, scenarios, seeds, golden I/O, `parityEqual`;
  - `internal/source/cve/parity_record_integration_test.go` (tag `integration`);
  - `internal/source/cve/testdata/parity/*.golden`;
  - `internal/source/cve/testdata/nvd/vuls-data-raw-nvd-api-cve/<year>/<CVE ID>.json`: NVD API 2.0 items, the shape `fetcher/nvd/nvd.go`'s `cve` type decodes;
  - `internal/source/cve/testdata/mitre/<year>/<CVE ID>.json`: CVE JSON 5 records.
- Test: `internal/source/cve/parity_test.go` (unit: `TestParityGoldens`, `TestParityEqual`, `TestParityFixturesFitPostgres`)

**Interfaces:**
- Produces, all in `parity_requests_test.go`; Tasks 5 and 6 reuse them:
  - **`func upstreamSettings(t *testing.T)`** calls `ingest.SetUpstreamSettings("")` (go-cve's converters read `full`).
  - **`func nvdTree(t *testing.T) string`** and **`func mitreTree(t *testing.T) string`:** a fresh copy of the testdata tree in `t.TempDir()`, plus an empty directory for every year from 1999 to `thisYear()` that has none. `nvd.Convert` and `mitre.Convert` fail on a missing year directory, and the ported loops (like upstream's) delete the tree when done.
  - **`func parityRecords(feed string) []any`:** fresh upstream models for each iterator-or-slice feed and for jvn (as `models.Vulncheck`, `models.Euvd`, `models.Cisco`, `models.Paloalto`, `models.Fortinet`, `models.Jvn`). nvd and mitre come from the trees through upstream's `Convert`. Together they must hold at least:
    - the coverage fixtures (`fxNvd` and its siblings, rebuilt per call), so every mapped field is set and any association that upstream's `Get` does not preload shows as a golden difference;
    - one CVE in all eight feeds (BR-001);
    - two JVN records of one CVE, in different years;
    - a CVE named by two Cisco advisories and by two EUVD records, one of which lists that alias twice;
    - non-CVE-form keys: a Palo Alto and a Cisco advisory whose `CveID` is the advisory ID, an EUVD `GHSA-xxxx-yyyy-zzzz` alias, an NVD item `CVE-2024-123` (Review focus 4);
    - the CPE cases of today's `loadCpeRowRecords` and `loadCpeRecords` (`internal/source/cve/cpe_rows_integration_test.go`, `list_integration_test.go`): verified-feed rows hiding VulnCheck and JVN rows, VulnCheck-only and JVN-only matches, version ranges (semver and rpm-style), a `pan-os` range, an escaped product (`multi\-tool`), `ANY` and `NA` versions;
    - in the NVD tree: a negated configuration, a non-vulnerable CPE under an `AND` configuration (both dropped with `full=false`), a `Rejected` item, an item with a `us-cert` reference, and every metric version;
    - every time with whole microseconds, and every string under 255 bytes with no NUL, so PostgreSQL stores it unchanged.
  - **`type parityScenario struct{ Name string; Feeds config.CVESource; Loaded []string }`** and **`var parityScenarios`:**
    - `all`: every feed enabled and loaded;
    - `default`: `config` defaults (jvn off) with every feed loaded;
    - `verified-off`: nvd, fortinet, paloalto and cisco disabled but loaded, so VulnCheck and JVN rows decide;
    - `paloalto-only`: every feed enabled, only paloalto loaded;
    - `never`: every feed enabled, nothing loaded;
    - `none`: every feed disabled, all loaded.
  - **`func paritySeeds(t *testing.T) []string`:** request lines derived only from the fixtures. A line is `GET <path>` or `POST <path> <body>`:
    - `getCve` for every fixture CVE ID, `CVE-2099-0000001`, `cve-2024-1` (422), `CVE-2024-123` (422), a whitespace-only and a 300-character ID;
    - `getCvesBatch`: every fixture ID in chunks of 50 in fixture order, one with repeats and unknowns, 51 IDs (422), an empty list (422);
    - `listCveIds` walked with no query, `?limit=1` and `?limit=2`; `?cursor=!!` (422); `?limit=0` and `?limit=51` (422);
    - for every distinct (part, vendor, product) of the fixtures' CPE rows, the product URI and each fixture version's URI: `listCveIds?cpe=` walked at `limit=1`, and `listCvesByCpe?cpe=` walked at `limit=1` and with no limit;
    - bad CPEs: `cpe:/:acme:gadget`, `cpe:2.3:a:acme:gadget:1.0:*:*:*:*:*:*:*`, `cpe:/a`, a whitespace-only value, a 300-character URI and a dot-heavy `cpe:/a:...:...`;
    - `listCveAdvisories` for each of euvd, fortinet, paloalto and cisco, walked with no query and at `limit=1`; `jvn`, `nvd` and `nosuch` (404); `?cursor=!!` (422).
  - **Golden format:** as cpe's: one file per scenario, `testdata/parity/<name>.golden`, one line per response, `<request>\t<status>\t<body without its trailing newline>`, in request order. A walk writes one line per page and follows `nextCursor`.
  - **`func cveHandler(t *testing.T, r Reader) http.Handler`**, **`func parityDo(t *testing.T, h http.Handler, line string) (status int, body []byte)`**, **`type parityLine struct{ Request string; Status int; Body []byte }`**, **`func readParityGolden(t *testing.T, name string) []parityLine`**, **`func parityGoldenNames() []string`**.
  - **`func parityEqual(got, want []byte) bool`:** byte equality, or else equality after sorting, by their JSON, the arrays of unspecified order (Global constraints, Order): each of the eight feed arrays of every CVE detail, and every array nested inside one of their elements. Top-level `items`, `cves` and `cveIds` arrays are never sorted.

- [ ] **Step 1: Write the recorder**

`TestRecordParity` (tag `integration`) runs only when `VULNFEED_RECORD_PARITY=1`. For each scenario, it:
1. starts a fresh database (`loadDB`) and migrates the cve schema with `cvedb.NewDB`;
2. loads each feed in `Loaded`:
   - vulncheck, euvd, cisco, paloalto and fortinet through upstream's `InsertVulncheck`/`InsertEuvd`/`InsertCisco`/`InsertPaloalto`/`InsertFortinet` over `parityRecords`;
   - nvd, mitre and jvn through `gormInsert(t, sourceDSN, records)`, a test helper that opens GORM with `gorm.io/driver/postgres` on the source DSN and `Create`s each record with its associations. Upstream's `insertNvd`, `insertMitre` and `insertJvn` are unexported and their `Insert*` download. nvd and mitre records come from `nvd.Convert(nvdTree(t), year)` and `mitre.Convert(mitreTree(t), year)` for each fixture year;
   - then `UpsertFetchMeta` with a fixed `LastFetchedAt`, so the list cache's stamp exists;
3. serves `NewStore(pg.ServeDSN, scenario.Feeds, logger)` through `cveHandler`;
4. runs every seed and writes the golden.

- [ ] **Step 2: Write the unit tests**

```go
func TestParityGoldens(t *testing.T)            // every scenario has a golden; non-continuation requests equal paritySeeds in order; each continuation's cursor is the previous line's nextCursor;
                                                 // never.golden and none.golden hold only 404s, empty pages, {"cves":…} with no CVE, and the 4xx lines
func TestParityEqual(t *testing.T)              // two details whose nvd array and whose cisco[0].references are permuted: equal; a permuted top-level items array: not equal; a changed string anywhere: not equal
func TestParityFixturesFitPostgres(t *testing.T) // every time.Time in parityRecords and the converted trees equals itself truncated to the microsecond; every string is valid UTF-8, has no NUL and is under 256 bytes
```

- [ ] **Step 3: Record**

Run `VULNFEED_RECORD_PARITY=1 go test -tags=integration ./internal/source/cve/ -run '^TestRecordParity$' && go test ./internal/source/cve/ -run '^TestParity(Goldens|Equal|FixturesFitPostgres)$'`.

Expected: PASS, with 6 golden files. Paste `wc -l internal/source/cve/testdata/parity/*.golden` into the commit message.

- [ ] **Step 4: Commit** `owned-sqlite-storage: record cve parity goldens from the PostgreSQL path`

### Task 2: CVE SQLite schema and sqlc queries

**Files:**
- Create:
  - `internal/source/cve/sqlc.yaml` (cpe's, unchanged);
  - `internal/source/cve/sql/schema.sql` and `internal/source/cve/sql/query.sql`;
  - `internal/source/cve/sqlitedb/` (generated);
  - `internal/source/cve/sqlite.go`.
- Test: `internal/source/cve/schema_test.go`

**Interfaces:**
- Produces:
  - **`sqlite.go`:** `const storeSchemaVersion = 1`; `//go:embed sql/schema.sql` as `schemaSQL`; `func storeItem(feed string) string` (returns `feed`; a one-line test calls it, so `unused` passes at this commit, phase 3 F3).
  - **`schema.sql`:**
    - `record(cve_id TEXT PRIMARY KEY CHECK (<oval's CVE GLOB form>), model BLOB NOT NULL, source BLOB, source_sha256 TEXT CHECK (<oval's hex form>), CHECK ((source IS NULL) = (source_sha256 IS NULL))) STRICT, WITHOUT ROWID`;
    - `cpe_row(part TEXT NOT NULL CHECK (part IN ('a','o','h')), vendor, product, cve_id REFERENCES record (cve_id), seq INTEGER, uri, fs, wfn, version, cpe_update, edition, language, software_edition, target_sw, target_hw, other, version_start_including, version_start_excluding, version_end_including, version_end_excluding, env BLOB, PRIMARY KEY (part, vendor, product, cve_id, seq)) STRICT, WITHOUT ROWID`. Every text column `TEXT NOT NULL`, `''` for absent;
    - `advisory(advisory_id TEXT NOT NULL, cve_id TEXT NOT NULL CHECK (<CVE GLOB form>), PRIMARY KEY (advisory_id, cve_id)) STRICT, WITHOUT ROWID`.
  - **`query.sql`:**
    - `GetRecord :one`: `SELECT model FROM record WHERE cve_id = ?`;
    - `GetRecordForMerge :one`: `SELECT model, source, source_sha256 FROM record WHERE cve_id = ?`;
    - `UpsertRecord :exec`: insert, `ON CONFLICT (cve_id) DO UPDATE SET model = excluded.model, source = excluded.source, source_sha256 = excluded.source_sha256`;
    - `ListRecordIDs :many`: `SELECT cve_id FROM record`;
    - `InsertCpeRow :exec`;
    - `ListCpeRows :many`: `SELECT cve_id, uri, version_start_excluding, version_start_including, version_end_excluding, version_end_including FROM cpe_row WHERE part = ? AND vendor = ? AND product = ?`;
    - `InsertAdvisory :exec`: `INSERT OR IGNORE`;
    - `ListAdvisories :many`: `SELECT advisory_id, cve_id FROM advisory ORDER BY advisory_id, cve_id`.

- [ ] **Step 1: Write the failing tests**

```go
func TestSchemaIsStrict(t *testing.T)    // PRAGMA table_list: record, cpe_row, advisory strict = 1 and WITHOUT ROWID
func TestSchemaChecks(t *testing.T)      // on a NewBuild running schemaSQL: cve_id "CVE-2024-123", "cve-2024-1234", "CVE-2024-12a4" fail; part "x" fails; a cpe_row for an absent record fails (FK);
                                         // source without source_sha256 fails; a 63-char or upper-case sha256 fails; valid rows insert
func TestQueryPlans(t *testing.T)        // 2,000 records, 20,000 cpe_rows over 300 products, 3,000 advisories; ANALYZE; EXPLAIN QUERY PLAN:
                                         //   GetRecord, GetRecordForMerge: "SEARCH record USING PRIMARY KEY";
                                         //   ListCpeRows: "SEARCH cpe_row USING PRIMARY KEY (part=? AND vendor=? AND product=?)";
                                         //   ListRecordIDs and ListAdvisories: no "USE TEMP B-TREE"; no detail starting "SCAN" for a query with a WHERE
func TestSchemaVersionMatchesSchema(t *testing.T) // as cpe's: schema.sql's hash pinned beside storeSchemaVersion
func TestStoreItem(t *testing.T)         // storeItem("nvd") == "nvd"
```

- [ ] **Step 2: Run them to see them fail**

Run `go test ./internal/source/cve/ -run 'Schema|QueryPlans|StoreItem'`. Expected: FAIL (`sqlitedb` is undefined).

- [ ] **Step 3: Write the SQL, run `make sqlc`, then `git add internal/source/cve/sqlitedb`**

`sqlc-check` fails on untracked generated files (phase 2 F3).

- [ ] **Step 4: Run the checks**

Run `go test ./internal/source/cve/ -run 'Schema|QueryPlans|StoreItem' && make sqlc-check`. Expected: PASS, and an empty diff.

A failing plan check is fixed in the query or the keys, never in the assertion.

- [ ] **Step 5: Commit** `owned-sqlite-storage: cve SQLite schema and sqlc queries`

### Task 3: port go-cve's CPE matching and record its answers

The linknamed functions still exist in this task, so they are the oracle that records the golden.

**Files:**
- Create:
  - `internal/source/cve/match.go`, carrying go-cve's Apache-2.0 notice for v0.16.2;
  - `internal/source/cve/notice_test.go`;
  - `internal/source/cve/port_test.go`;
  - `internal/source/cve/match_test.go`;
  - `internal/source/cve/testdata/match.golden`.
- Modify: `go.mod` and `go.sum` (`go mod tidy`: go-cpe, go-version, go-rpm-version and go-paloalto-version become direct, at the versions already selected; nothing new).

**Interfaces:**
- Produces (`match.go`), each a copy of the upstream function in `db/db.go` at v0.16.2 with only these changes: names, `log.Debugf` calls dropped, `xerrors` replaced by `fmt.Errorf` with `%w`:
  - `func cpeMatch(specifiedURI string, cpeBase models.CpeBase) (isExactVerMatch, isRoughVerMatch, isVendorProductMatch bool, err error)` (`match`);
  - `func samePartVendorProduct(cpeA, cpeB string) (bool, error)` (`isSamePartVendorProduct`);
  - `func filterByCpeURI(uri string, d *models.CveDetail) error` (`filterCveDetailByCpeURI`);
  - their helpers under their upstream names: `makeVersionConstraint`, `matchSemver`, `matchRpmVer`, `matchPANOSVer`, `isSuperORSubset`, `isCpeURIAlsoDefinedInVerifiedDataSource`.
- Produces (`port_test.go`):
  - **`var portHashes = map[string]string{…}`**, keyed `db/db.go:<name>` for the nine functions above, `db/rdb.go:RDBDriver.Get` (which records a CVE's array holds, per feed), `db/rdb.go:RDBDriver.GetCveIDs`, `db/rdb.go:RDBDriver.getCveIDsByPartVendorProduct`, `db/rdb.go:RDBDriver.GetByCpeURI`, and `db/rdb.go:RDBDriver.GetAdvisories{Euvd,Fortinet,Paloalto,Cisco}`. Tasks 4 and 5 add their keys. Take the sums from the first run's "got" output, after reading each function at the tag (`gh api "repos/vulsio/go-cve-dictionary/contents/db/db.go?ref=v0.16.2" --jq .content | base64 -d`).
  - **`var copiedFromGoCVE = []string{"match.go"}`**; Task 4 adds `fetch.go`, Task 5 `rules.go`.

- [ ] **Step 1: Write the failing tests**

```go
func TestPortMatchesUpstream(t *testing.T)     // scanHTTPPaths(upstreamSourceDir(t)) hashes for every portHashes key equal the pinned sums
func TestCopiedFilesCarryNotice(t *testing.T)  // each copiedFromGoCVE file carries "Apache License" and go.mod's go-cve version; no other non-test file carries a go-cve notice
func TestMatchGrid(t *testing.T)               // matchGrid() (below) through cpeMatch and samePartVendorProduct equals testdata/match.golden line by line
func TestMatchGridMatchesLinkname(t *testing.T) // the golden equals matchRow and samePVP (the linknames) over matchGrid(); deleted in Task 6 with the linknames
func TestFilterMatchesLinkname(t *testing.T)   // for every fixture detail (Task 1's records grouped by CVE) and every grid URI: filterByCpeURI and filterByCpe leave equal details; deleted in Task 6
```

`matchGrid()` (in `match_test.go`) crosses:
- request URIs: every fixture CPE URI with its version, without it, with `-` (NA), with an update, the `cpe:/a:paloaltonetworks:pan-os:<v>` forms with and without an update, rpm-style versions (`1.2-3.el9`), unparseable versions (`1..2`, `v1`), and a wrong part, vendor and product of each;
- rows: every fixture `CpeBase`, plus rows with each single version bound, both bounds, unparseable bounds, `ANY` and `NA` versions.

A golden line is `<uri>\t<row uri>\t<bounds>\t<exact> <rough> <vp> <err != nil>` for `cpeMatch`, and `<a>\t<b>\t<same> <err != nil>` for `samePartVendorProduct`.

- [ ] **Step 2: Run them to see them fail**

Run `go test ./internal/source/cve/ -run 'PortMatches|CopiedFiles|MatchGrid|FilterMatches'`. Expected: FAIL.

- [ ] **Step 3: Write `match.go`; record the golden with `VULNFEED_RECORD_MATCH=1 go test ./internal/source/cve/ -run '^TestMatchGridMatchesLinkname$'`, which writes it from the linknames**

- [ ] **Step 4: Run the checks**

Run `go test -race ./internal/source/cve/ && make lint && go mod tidy -diff`. Expected: PASS; `go mod tidy -diff` empty after the tidy, and the `go.mod` diff only moves the four modules from indirect to direct.

- [ ] **Step 5: Commit** `owned-sqlite-storage: port go-cve's CPE matching with its recorded answers`

### Task 4: the ported fetch loops

**Files:**
- Create: `internal/source/cve/fetch.go` (go-cve's Apache-2.0 notice), `internal/source/cve/fetch_test.go`
- Modify: `internal/source/cve/port_test.go` (`portHashes` and `copiedFromGoCVE`)

**Interfaces:**
- Produces (`fetch.go`):
  - **`type Emit func(rec any, source []byte) error`:** hands one upstream model (by value) and, for nvd only, its published bytes or nil, to the writer.
  - **`type FetchStep func(ctx context.Context, emit Emit) error`.**
  - **`var defaultSteps = map[string]FetchStep{…}`**, one per feed:
    - `FeedNVD`: `nvdYears`, the loop of `RDBDriver.InsertNvd`: `nvdFetch()`, `defer os.RemoveAll`, then for each year from 1999 to `thisYear()`, `nvdConvert(dir, year)`. Each record is emitted with the bytes of `<dir>/vuls-data-raw-nvd-api-cve/<year>/<CveID>.json`, or nil when that file cannot be read (Review focus 5). Each year's slice is dropped once emitted (bound-ingest-memory D3).
    - `FeedMitre`: `mitreYears`, the loop of `RDBDriver.InsertMitre`, the same shape with `mitreFetch`/`mitreConvert` and no source.
    - `FeedJVN`: `jvnYears`, the loop of `RDBDriver.InsertJvn`: `jvnFetchConvert(uniq, []string{"recent", "modified"})`, then for each year from 1998 to `thisYear()`, `jvnFetchConvert(uniq, []string{year})`, emit `uniq[year]`'s values in key order, then `delete(uniq, year)`.
    - `FeedVulnCheck`, `FeedEUVD`, `FeedCisco`, `FeedPaloAlto`: range over `vulncheckFetch(nil)`, `euvdFetch(nil)`, `ciscoFetch()` and `paloaltoFetch()`, stopping at the first error. `ctx` is checked between records.
    - `FeedFortinet`: `fortinetFetch()`, then each element.
  - **Seams** (package-level vars, initialised to upstream): `nvdFetch = nvd.Fetch`, `nvdConvert = nvd.Convert`, `mitreFetch = mitre.Fetch`, `mitreConvert = mitre.Convert`, `jvnFetchConvert = jvn.FetchConvert`, `vulncheckFetch = vulncheck.FetchConvert`, `euvdFetch = euvd.FetchConvert`, `ciscoFetch = cisco.FetchConvert`, `paloaltoFetch = paloalto.FetchConvert`, `fortinetFetch = fortinet.FetchConvert`, `thisYear = func() int { return time.Now().Year() }`.
  - `portHashes` gains `db/rdb.go:RDBDriver.InsertNvd`, `RDBDriver.InsertMitre` and `RDBDriver.InsertJvn`. `copiedFromGoCVE` gains `fetch.go`. The notice says what changed: the delete step and the transaction are gone (a new generation has no old rows), and `emit` replaces `insert*`.

- [ ] **Step 1: Write the failing tests** (`fetch_test.go`, all with `upstreamSettings(t)`)

```go
func TestNvdYearsEmitsConvertedWithSource(t *testing.T) // nvdFetch returns nvdTree(t): emitted CveIDs == every non-Rejected fixture item; each source == the file's bytes; the tree is removed afterwards
func TestNvdYearsSourceMissing(t *testing.T)   // nvdConvert wrapped to rename one record's CveID: that emit has nil source; the load goes on
func TestNvdYearsRange(t *testing.T)           // thisYear = 2001: nvdConvert called with "1999", "2000", "2001" in order
func TestMitreYearsEmitsConverted(t *testing.T) // as NVD, from mitreTree(t), source always nil
func TestJvnYearsMergesRecentAndYear(t *testing.T) // a fake jvnFetchConvert: "recent" fills year 2000's entry A, "2000" fills B: emitted once each, A's recent version kept as upstream's map assignment does; key order within a year
func TestIteratorStepsStopOnError(t *testing.T) // each iterator feed: (rec, nil), (zero, err): one emit, then the error wraps err
func TestStepsCancelled(t *testing.T)          // ctx cancelled after the first emit: each step returns context.Canceled
func TestDefaultStepsAreUpstream(t *testing.T) // every feed has a default step; every seam's reflect Pointer equals its upstream function's (phase 3 F16)
```

- [ ] **Step 2: Run them to see them fail**

Run `go test ./internal/source/cve/ -run 'Years|IteratorSteps|StepsCancelled|DefaultSteps|PortMatches'`. Expected: FAIL.

- [ ] **Step 3: Implement `fetch.go`**

- [ ] **Step 4: Run the checks**

Run `go test -race ./internal/source/cve/ && make lint`. Expected: PASS.

- [ ] **Step 5: Commit** `owned-sqlite-storage: port go-cve's year and JVN merge loops`

### Task 5: `cve` loads into a generation per feed (`FileSource`)

**Files:**
- Create:
  - `internal/source/cve/writer.go` (the record writer);
  - `internal/source/cve/rules.go` (go-cve's notice): which upstream records a CVE's array holds and the advisory rules, as data for the writer;
  - `internal/source/cve/load_postgres.go`: today's `feedStep`, `feedSteps`, `loadFeed`, `loadWith`, `nonEmpty`, the `*Insert` helpers, `feedCounts`, `checkNotEmpty`, `errEmptyAfterLoad`, `dialect` and `LoadStep`, with `loadWith` renamed `loadPostgres(ctx, sourceDSN, feed string, step LoadStep) error`. Only the tagged tests and the Task 1 recorder call it, until Task 6 deletes it;
  - `internal/source/cve/load_postgres_integration_test.go` (tag `integration`): today's untagged `TestEveryItemHasAStep`, `TestLoadUnknownFeed`, `TestLoadCancelledBeforeStart`, `TestNonEmpty`, `TestFeedCountsCoverEveryFeed` and their helpers `pairs`/`drain`, moved unchanged (phase 3 F4);
  - `cmd/vulnfeed/cve_test.go` (no tag).
- Modify:
  - `internal/source/cve/source.go`, `load.go` (rewritten for files), `version.go`;
  - every tagged file in `internal/source/cve` that calls `Source.Load` or `WithLoadSteps`: they call `loadPostgres`. `loadDB` sets `cveconfig.Revision = upstreamVersion()` itself;
  - `internal/source/cve/source_test.go`: drop `Schema` and `db.SourceSchemas`;
  - `internal/source/cve/port_test.go`;
  - `cmd/vulnfeed/ingest_test.go`: an ingest-cve-accepted test, if any, follows msrc's pattern (a `storage.dir` under a regular file: exit 1 naming `storage.dir`, no `preparing database`).
- Delete:
  - `internal/source/cve/load_test.go`'s current contents (its tests moved above; the file is rewritten below);
  - `cmd/vulnfeed/cve_integration_test.go` and `cmd/vulnfeed/cve_lists_integration_test.go`, whole. Their ingest cases are ported below. Their serve cases run `ingest cve`, which now writes files, while `serve` still reads PostgreSQL until Task 6, which ports them from `dc6c406` (phase 3 did the same with `cpe_serve_integration_test.go`). Deleting them also frees the names `withCveSteps`, `TestIngestCveFeedFailsExit3` and `TestIngestCveBusyExit1` for the untagged file.
- Test: `internal/source/cve/load_test.go` (new, unit, temp `storage.dir`), `internal/source/cve/writer_test.go`, `cmd/vulnfeed/cve_test.go`

**Interfaces:**
- Consumes: `ingest.FileSource`, `ingest.Run`; `store.NewBuild`, `store.Current`, `store.NewBatcher`, `store.Compress`, `store.DefaultBatch`; Task 2's `sqlitedb`, `schemaSQL`, `storeItem`, `storeSchemaVersion`; Task 4's `FetchStep`, `Emit`, `defaultSteps`; Task 1's fixtures.
- Produces:
  - **`func WithFetchSteps(steps map[string]FetchStep) Option`** replaces `WithLoadSteps`.
  - **`*cve.Source` implements `ingest.FileSource`:** `StoreItem(it) = storeItem(it.Feed)`, `SchemaVersion() = storeSchemaVersion`; `Schema` and `Load` are removed. **`ApplyUpstreamSettings()`** does nothing; `setUpstreamRevision` is deleted.
  - **`LoadFile(ctx, b, it) (store.Meta, error)`:** `ctx.Err()`; run `schemaSQL`; `newWriter(ctx, b.DB, it.Feed, b.Warn)`; run the feed's step (`WithFetchSteps` entry or `defaultSteps`) with `w.Add` as `emit`; `w.Close()`; then the guards; then `store.Meta{UpstreamVersion: upstreamVersion(), Records: w.Records()}`.
  - **Guards, before publish:** no record emitted gives `no <feed> records fetched`; records emitted but none stored gives `<feed> holds no records after the load`. Either way the build is discarded and `CURRENT` stays.
  - **`writer.go`:**
    - `func newWriter(ctx context.Context, db *sql.DB, feed string, warn func(string, ...any)) (*writer, error)`: `sqlitedb.Prepare`, then `store.NewBatcher(db, insertBatch, q.WithTx)` with `var insertBatch = store.DefaultBatch`.
    - `func (w *writer) Add(rec any, source []byte) error`: checks that `rec` is the feed's model type (`models.Nvd` for nvd, and so on), else an error naming both. It takes the record's keys (`recordKeys`, below), buffers it, and flushes at `insertBatch` buffered records.
    - Flush, per CVE in key order: `GetRecordForMerge`. If a row exists, decode its array, append, and give the CVE NULL `source` (an nvd CVE reached twice, Review focus 5). Then sort by `recordOrder`, encode as zstd JSON, `UpsertRecord`, insert the new records' `cpe_row`s (seq from the writer's counter; rows outside `part IN ('a','o','h')` are counted, not inserted) and `advisory` rows (`INSERT OR IGNORE`). The buffer is then released.
    - `Close()` flushes and commits. One `warn` line at the end, `skipped records and CPE rows outside the API's forms`, with `feed`, `records` and `cpeRows` counts, when either is non-zero; one with `feed` and `count` for nvd records stored without source.
    - `func (w *writer) Records() int64`, `Emitted() int64`.
  - **`rules.go`:**
    - `func recordKeys(feed string, rec any) []string`: the CVE IDs a record is filed under, as upstream's `Get` finds it. `CveID` for nvd, vulncheck, jvn, fortinet, paloalto and cisco; `CVEMetadata.CVEID` for mitre; for euvd, each alias that passes `cveid.Valid`, once per occurrence. Keys failing `cveid.Valid` are dropped and counted.
    - `func recordOrder(feed string) func(a, b []byte) int`, over the records' JSON, for the natural key named in Builder calls.
    - `func cpeRows(feed string, rec any) []models.CpeBase` (and each nvd row's `EnvCpes`): nvd `Cpes`, vulncheck `Cpes`, jvn `Cpes`, fortinet `Cpes`, paloalto `Affected`, cisco `Affected`; none for euvd and mitre.
    - `func advisoryPairs(feed string, rec any) [][2]string`: `(AdvisoryID, CveID)` for fortinet, paloalto and cisco; `(EuvdID, alias)` for each euvd alias with the `CVE-` prefix; only pairs whose CVE ID passes `cveid.Valid`.
    - `copiedFromGoCVE` gains `rules.go`; its notice cites `RDBDriver.Get`, `GetCveIDs` and the four `GetAdvisories*`, already hashed in Task 3.

- [ ] **Step 1: Write the failing tests**

`load_test.go` loads through `ingest.Run`, or `store.NewBuild` + `LoadFile` + `Publish`, over `t.TempDir()`, after `upstreamSettings(t)`:

```go
func publishFeed(t *testing.T, root, feed string, recs []any) store.Meta // helper, used by Task 6: NewBuild + LoadFile(WithFetchSteps that emits a fresh copy per call) + Publish; nvd and mitre from Task 1's trees through the real default steps with their seams pointed at the trees

func TestFileSourceIdentity(t *testing.T)        // StoreItem({Feed:"euvd"}) == "euvd"; SchemaVersion() == 1; NewSource satisfies ingest.FileSource and not ingest.DBSource
func TestLoadFilePublishesFeed(t *testing.T)     // every feed: CURRENT in cve/<feed>; meta Module "cve", Item the feed, UpstreamVersion == upstreamVersion(), UpstreamRevision "", Records == rows in record
func TestLoadFileStoresRecords(t *testing.T)     // every feed: decoding every record row gives, as a multiset per CVE, exactly the emitted records filed under recordKeys
func TestLoadFileCpeRows(t *testing.T)           // the cpe_row multiset (part, vendor, product, cve_id, uri, bounds) == cpeRows over the stored records; euvd and mitre files hold none
func TestLoadFileAdvisories(t *testing.T)        // euvd, fortinet, paloalto, cisco: advisory pairs == advisoryPairs over the fixtures; the other feeds hold none
func TestLoadFileNvdSource(t *testing.T)         // each nvd row's source decompresses to its tree file; source_sha256 is its SHA-256 in hex
func TestLoadNvdSourceMissing(t *testing.T)      // Review focus 5: a renamed file: that row's source and sha256 NULL, the item published, one warning with count 1
func TestLoadNvdRejectedSkipped(t *testing.T)    // the Rejected fixture item has no record row
func TestLoadFileSkipsMalformedIDs(t *testing.T) // Review focus 4: no row for CVE-2024-123, the advisory-ID keys or the GHSA alias; one warning with their counts; the advisory with no CVE has no advisory row
func TestWriterMergesAcrossFlushes(t *testing.T) // Review focus 3: insertBatch = 1; two cisco advisories of one CVE: one row with both, in AdvisoryID order, whatever the emit order
func TestEuvdDuplicateAliasKept(t *testing.T)    // an EUVD record listing CVE X twice: X's array holds it twice
func TestJvnMergeAcrossYears(t *testing.T)       // two JVN records of one CVE emitted in different years: one row with both, in JvnID order
func TestWriterRejectsWrongModel(t *testing.T)   // Add(models.Cisco{}) on the nvd writer: error naming both types
func TestBuildDeterministic(t *testing.T)        // every feed, 25 builds with emits shuffled: identical (cve_id, model bytes, source) and cpe_row and advisory dumps
func TestLoadFileFeedsAreSeparate(t *testing.T)  // reloading cisco leaves nvd's CURRENT and rows untouched
func TestLoadFileFetchFailureKeepsCurrent(t *testing.T) // Run: Failed 1; CURRENT unchanged; status/cve.json lastError names the fetch
func TestLoadFileEmptyFetchFails(t *testing.T)   // a step emitting nothing: "no paloalto records fetched"; no temp file left; CURRENT unchanged
func TestLoadFileEmptyLoadFails(t *testing.T)    // a step emitting only malformed-ID records: "paloalto holds no records after the load"; CURRENT unchanged
func TestLoadFileIteratorErrorKeepsCurrent(t *testing.T) // ports TestLoadIteratorErrorKeepsRows: an error after 3 records: CURRENT unchanged, status unavailable
func TestLoadFileCancelled(t *testing.T)         // ctx cancelled in the second flush: context.Canceled, CURRENT unchanged
func TestWriterReleasesConsumed(t *testing.T)    // after Close, the writer's buffer is empty and its capacity at most insertBatch (bound-ingest-memory D3)
func TestApplyUpstreamSettingsSetsNothing(t *testing.T) // cveconfig.Revision = "x"; ApplyUpstreamSettings(); still "x"
```

In `cmd/vulnfeed/cve_test.go`:
- `withCveSteps(t, steps map[string]cve.FetchStep)` and `cveFileStatus(t)` helpers;
- `TestIngestCveFeedFailsExit3`, ported onto a temp `storage.dir` with an unreachable ingest DSN: the cisco step fails: exit 3, paloalto `ok`, cisco `unavailable`, paloalto's `CURRENT` present, cisco's absent;
- `TestIngestCveBusyExit1`, ported: the cve lock held through `store.TryLock`: exit 1;
- `TestIngestCveNeedsNoDatabase`: `ingest cve --feed paloalto` with fixture steps and an unreachable ingest DSN exits 0 and logs no `preparing database`.

- [ ] **Step 2: Run them to see them fail**

Run `go test ./internal/source/cve/ ./cmd/vulnfeed/ -run 'FileSource|LoadFile|LoadNvd|Writer|EuvdDuplicate|JvnMerge|BuildDeterministic|ApplyUpstream|IngestCve'`. Expected: FAIL.

- [ ] **Step 3: Implement `writer.go`, `rules.go` and `LoadFile`; move the PostgreSQL load to `load_postgres.go`; port and delete**

- [ ] **Step 4: Run the checks**

Run `go test -race ./internal/source/cve/ ./internal/ingest/ ./cmd/vulnfeed/ && make lint && make test-integration`.

Expected: PASS. The tagged cve tests still pass through `loadPostgres`.

- [ ] **Step 5: Commit** `owned-sqlite-storage: load cve into a published generation per feed`

### Task 6: `cve` reads from files; parity; drop the PostgreSQL read path

This task also deletes everything that depends on the old `Store` or the PostgreSQL load (phase 2 F1). Its commit must pass `make lint` with the `integration` tag.

**Files:**
- Modify:
  - `internal/source/cve/store.go`, rewritten over `store.Reader`;
  - `internal/source/cve/lists.go`: `newLists(logger)` with no stamp function; `listStamp` goes;
  - `internal/source/cve/cpe.go`: `cpeIDs` and the details on one view;
  - `internal/source/cve/advisories.go`: `advisoryFeeds` becomes a set; the list is read from the `advisory` table;
  - `internal/source/cve/api.go`: the `Reader` interface (below); comments;
  - `internal/source/cve/list_api.go`: the `listCvesByCpe` handler calls `CpePage`; struct tags and texts unchanged;
  - `internal/source/cve/mount.go`: `Mount(storageDir string, cfg config.CVESource, logger *slog.Logger) (api.Mount, error)`, returning `Ready`;
  - `internal/source/cve/version.go`: package comment;
  - test fakes in `api_test.go`, `list_cpe_test.go`, `list_test.go`, `advisories_test.go`, `batch_test.go`, `recover_test.go`: the new `Reader` method; assertions unchanged;
  - `cmd/vulnfeed/modules.go`: `cve.Mount(cfg.Storage.Dir, cfg.Sources.CVE, logger)`;
  - `cmd/vulnfeed/overload_integration_test.go`: the cve mention in its comments (its cve cases go, below).
- Create: `internal/source/cve/reads.go` (the view's reads), `internal/source/cve/parity_test.go` (add `TestParity`), `internal/source/cve/cpepath_test.go`, `internal/source/cve/malformed_test.go`
- Delete:
  - from `internal/source/cve/`: `driver.go`, `driver.s`, `driver_test.go`, `linkname_test.go`, `ids.go`, `cpe_rows.go`, `cpe_rows_test.go`, `load_postgres.go`, `load_postgres_integration_test.go`, every `*_integration_test.go` (`parity_record_integration_test.go` included), `get_test.go`'s `fakeDB`-based tests (ported below), `store_test.go`'s PostgreSQL tests, and Task 3's `TestMatchGridMatchesLinkname` and `TestFilterMatchesLinkname` (their guarantee now lives in `match.golden`, the hash tests and `TestCpePathMatchesPerCVEPath`);
  - from `cmd/vulnfeed/overload_integration_test.go`: `TestServeCveStatementTimeoutIs503` and every cve row (the cve store no longer uses PostgreSQL).
- Test: `internal/source/cve/store_test.go`, `lists_test.go`, `cpepath_test.go`, `malformed_test.go`, `cmd/vulnfeed/cve_test.go`, `cmd/vulnfeed/modules_test.go`

**Interfaces:**
- Consumes: Task 1's scenarios, goldens and helpers; Task 3's `filterByCpeURI`, `cpeMatch`, `samePartVendorProduct`; Task 5's `publishFeed`; `store.NewReader`, `Handle`, `SchemaError`, `ErrNotPublished`, `ReadOutcome`; `cache.GetAt`.
- Produces:
  - **`func NewStore(storageDir string, feeds config.CVESource, logger *slog.Logger) *Store`:** one `*store.Reader[*sqlitedb.Queries]` per *enabled* feed, in feed order (nvd, vulncheck, euvd, cisco, paloalto, mitre, fortinet, jvn), opened lazily; `prepare` is `sqlitedb.Prepare`.
  - **`type view struct`**, one handle per enabled, published feed, in feed order:
    - `func (s *Store) acquire(ctx context.Context) (*view, error)`: `ErrNotPublished` skips the feed; any other error releases what it holds and returns `s.readFailure(ctx, feed, err)`, cpe's mapping over `store.ReadOutcome` with the log line `the cve data cannot be read; CVE requests answer 503 until the next ingest cve`;
    - `func (v *view) stamp() cache.Stamp`: `Stamp{Gen: "<feed>=<gen>;…"}`, cpe's format;
    - `func (v *view) empty() bool`, `func (v *view) release()`.
  - **`reads.go`**, each through the view's handles, errors through `readFailure`:
    - `func (v *view) detail(ctx context.Context, id string) (models.CveDetail, bool, error)`: `GetRecord` on each handle, decoded into that feed's slice; found when any feed has a record;
    - `func (v *view) ids(ctx context.Context) ([]string, error)`: the union of `ListRecordIDs`, `cveid.Sort`ed;
    - `func (v *view) cpeIDs(ctx context.Context, cpe string) ([]string, error)`: today's `cpeRowIDs` decisions over `ListCpeRows` of the CPE-bearing handles, verified feeds first (nvd, fortinet, paloalto, cisco, then vulncheck, jvn), with `cpeMatch` and `samePartVendorProduct`;
    - `func (v *view) advisories(ctx context.Context, feed string) ([]AdvisoryCves, error)`: `ListAdvisories` grouped by advisory ID, each `cveIds` `cveid.Sort`ed, through `advisoryList`'s rules.
  - **The `Reader` interface (`api.go`):** `Get`, `Batch`, `ListIDs` and `ListAdvisories` keep their signatures. `CpeDetails(ctx, cpe, ids)` becomes **`CpePage(ctx context.Context, cpe string, pick func(ids []string) (api.Page[string], error)) (api.Page[CveDetail], error)`**: the store acquires one view, takes the CPE's ID list from the cache, calls `pick` (the handler's `api.Paginate`), and reads the picked IDs' details on the same view. A `pick` error is returned unchanged, so a bad cursor stays 422.
  - **Store methods:** each acquires a view and defers its release; `v.empty()` answers as never loaded (not found, nil list, empty page). `ListAdvisories` for a disabled feed answers nil and acquires nothing (BR-002), as today. Lists use `s.lists.GetAt(ctx, v.stamp(), key, build)` with today's keys (`ids`, `cpe:<uri>`, `advisories:<feed>`). In `CpePage`, a list whose built stamp differs from the view's is recomputed uncached on the view (carry e). `Batch` keeps `batchConcurrency` 8, `recovered` and errgroup, all on one view. `s.betweenReads`, a test seam, runs between the ID list and the detail reads.
  - **`func (s *Store) Ready(ctx context.Context) error`:** the first non-nil `Check` over the enabled feeds' readers. **`func (s *Store) Close()`.**
  - `statusEndpoint` needs no change: cve is a `FileSource`.

- [ ] **Step 1: Write the failing tests**

```go
func TestParity(t *testing.T) {
	// for each parityScenarios entry: publishFeed every Loaded feed into a fresh t.TempDir(); NewStore(root, sc.Feeds);
	// for every line of testdata/parity/<sc.Name>.golden: run it through cveHandler; status equal and parityEqual(body, golden);
	// also: lines replayed == lines recorded, > 0, and the count compared byte for byte is logged
}
func TestCpePathMatchesPerCVEPath(t *testing.T) // ports TestCpeRowsMatchPerCVEPath onto files: for every parity scenario and every grid URI (Task 3), v.cpeIDs ==
                                                 // the per-CVE reference: for every stored CVE, v.detail, filterByCpeURI, kept when a CPE-bearing feed has a record left, in cveid order
func TestCpeListsKeepOnlyCveIDs(t *testing.T)   // ports: no listed ID fails cveid.Valid
func TestStoreNeverLoaded(t *testing.T)         // empty storage dir: Get not found, ListIDs nil, ListAdvisories nil, CpePage an empty page; Ready nil; nothing created under the dir
func TestStoreDisabledFeedNotRead(t *testing.T) // nvd disabled with a schema-2 file: 200s from the others; Ready nil; nvd records absent from Get (BR-002)
func TestStoreSchemaMismatch(t *testing.T)      // cisco published with schema 2: every operation 503 "the CVE database is unavailable"; Ready returns *store.SchemaError; one open attempt across 10 requests
func TestStoreMissingGeneration(t *testing.T)   // through HTTP: paloalto's CURRENT names a deleted file: 503; after a new publish: 200 with the new data
func TestListsFollowGeneration(t *testing.T)    // ListIDs built once for g1; republish fortinet with a new CVE: the next ListIDs holds it, built once more; a third call builds nothing
func TestByCpeDuringRepublish(t *testing.T)     // Review focus 2: betweenReads publishes nvd g2 that drops a matching CPE: that response's page and details come from g1
func TestByCpeRebuiltOnStaleStamp(t *testing.T) // Review focus 2: a second request builds the cpe list for g2 before the first (holding g1) reads it: the first's list is computed uncached on g1
func TestBatchOneGeneration(t *testing.T)       // a batch of 50 while cisco republishes 10 times: every cisco record in the answer carries the same generation marker
func TestCursorAcrossRepublish(t *testing.T)    // walk listCveIds?limit=1 to page 3; republish with an ID before the cursor: the next page continues after the cursor's key, no 422, no repeat
func TestStoreConcurrentReads(t *testing.T)     // 16 goroutines x the six operations for 2 s while paloalto publishes 10 generations whose records carry a marker: no error; each response holds one marker; -race clean
func TestStoreWritesNothing(t *testing.T)       // after every operation on a published dir, the file list and mtimes under storage.dir are unchanged (TEST-004 for cve)
func TestGetMasksDisabled(t *testing.T)         // ports get_test.go's masking tests onto files (TestGetMasksDisabled, TestGetOnlyDisabledIsUnknown, TestGetUnknown, TestGetMasksJvnByDefault)
```

In `lists_test.go`, the stamp tests use `GetAt` with fixed `Stamp{Gen: …}` values. In `store_test.go`, `TestEnabledFeeds`: readers exist for the enabled feeds only, in feed order.

`malformed_test.go` (carried): for `cveId` (getCve), the batch body's IDs, and `cpe` (both list operations), whitespace-only, 4,096-character and dot-heavy values give a 4xx problem+json and never a panic; the handler runs over a published `all` scenario store.

In `cmd/vulnfeed/cve_test.go`, port the serve cases of the two files Task 5 deleted (read them at `dc6c406`) onto a temp `storage.dir`, `serveHandler`, `withCveSteps` and `runCLI ingest cve`:
- `TestServeCveDisabledFeedWithOldFile` (from `TestServeCveDisabledFeedWithOldRows`);
- `TestServeCveNeverLoaded`, `TestServeCveListsNeverLoaded`;
- `TestServeCveUnreadableGeneration` (replaces `TestServeCveListsDatabaseDown`): a schema-2 generation answers 503 with the fixed text;
- `TestServeReadyzFollowsCveGeneration`, through `newReadiness(dbUp, dir, []func(context.Context) error{mount.Ready})` as cpe's: never loaded and upgrade-from-phase-3 give 200, a schema-2 file gives 503, a disabled feed's bad file gives 200.

In `cmd/vulnfeed/modules_test.go`, `TestStatusEndpointCveItems` (Review focus 1): with a file record for (cve, paloalto) and no files, the status is `unavailable` with the moved text; after a generation is published in `cve/paloalto`, `ok`; `cve/jvn`, disabled by default, stays `disabled`.

- [ ] **Step 2: Run them to see them fail**

Run `go test ./internal/source/cve/ ./cmd/vulnfeed/ -run 'Parity$|CpePath|CpeLists|Store|ListsFollow|ByCpe|BatchOne|CursorAcross|GetMasks|Malformed|EnabledFeeds|ServeCve|ReadyzFollowsCve|StatusEndpointCve'`. Expected: FAIL.

- [ ] **Step 3: Implement the file-backed store; update `modules.go`; delete the PostgreSQL read path, the linknames and their tests**

- [ ] **Step 4: Run the checks**

Run `go test -race ./internal/source/cve/ ./cmd/vulnfeed/ && make lint && make test-integration && make spec && git diff --exit-code api/ && git diff dc6c406 -- internal/source/cve/api.go internal/source/cve/list_api.go`.

Expected:
- PASS;
- `api/` unchanged;
- the `api.go` and `list_api.go` diffs touch only the `Reader` interface, the `listCvesByCpe` handler body and comments. Read them.

A golden that fails stops the task. Find the cause and never re-record. A difference that cannot be removed stops for the owner (spec "Open questions").

- [ ] **Step 5: Confirm no PostgreSQL, linkname or upstream `db` code is left in cve**

```sh
rg -n 'go:linkname|gorm\.io|jackc/pgx|internal/db"|cvedb\.' internal/source/cve
go list -f '{{join .Imports "\n"}}' ./internal/source/cve | rg 'jackc/pgx|internal/db$|go-cve-dictionary/db$|gorm.io'
go list -deps ./internal/source/cve | rg 'go-cve-dictionary/db$|gorm.io/driver'
```

Expected: all three print nothing.

- [ ] **Step 6: Commit** `owned-sqlite-storage: serve cve from its generations`

### Task 7: `serve` without PostgreSQL (readiness, status, O5)

**Files:**
- Modify:
  - `cmd/vulnfeed/serve.go`: no serve pool, no `newServePool`, no `database` log line; `newReadiness(dir string, mounts []func(context.Context) error) api.Pinger`, which stats `storage.dir` (a missing directory is ready, as now) then runs every mount's `Ready`;
  - `cmd/vulnfeed/modules.go`: `statusEndpoint(cfg config.Config, logger *slog.Logger)`; `List` reads `status.Files` only; `mergedStatus` goes;
  - `internal/status/`: delete `store.go` (`DB`, `RecordSuccess`, `RecordFailure`, `List`) and `store_integration_test.go`; `Merge` and the `meta.source_status` paths of `endpoint.go` go if nothing else uses them; `movedText` now applies to a file record without an error only;
  - `internal/api/ready.go`: the description (O5) and the comments (`Pinger` no longer names pgx);
  - `internal/api/api.go`: `Version = "0.1.1"`;
  - `api/openapi.yaml`, `api/openapi-3.0.yaml`: regenerated;
  - every untagged cmd test calling `newReadiness` or `statusEndpoint` with a pool (`readiness_test.go`, `cpe_test.go`, `cve_test.go`, `modules_test.go`, `serve_test.go`, `mount_test.go`).
- Delete, once ported: `cmd/vulnfeed/readiness_integration_test.go`, `sources_integration_test.go`, `msrc_serve_integration_test.go`, `connect_timeout_integration_test.go`, `overload_integration_test.go`.
- Test: `cmd/vulnfeed/readiness_test.go`, `cmd/vulnfeed/sources_test.go` (new, untagged), `cmd/vulnfeed/msrc_test.go` or the existing untagged msrc file, `internal/api/ready_test.go`

**Interfaces:**
- Produces:
  - **O5 text**, exactly: `Description: "Returns 200 when storage.dir is readable and the published data of every enabled source item is in a schema this build reads, 503 otherwise."`. The 503 detail `database is unreachable` and the nil-Pinger text stay (Global constraints, API).
  - `api.Readiness(p Pinger)` keeps its signature; `readiness` implements `Pinger` without a database.

- [ ] **Step 1: Write the failing tests**

```go
func TestReadinessNeedsNoDatabase(t *testing.T)      // newReadiness(dir, nil) on a missing dir: nil; on a dir under a regular file: error naming storage.dir; a mount Ready error: returned
func TestServeStartsWithoutDatabase(t *testing.T)    // serve's handler builds with no database settings at all; /healthz 200; /readyz 200 on an empty storage.dir
func TestServeListSources(t *testing.T)              // ports sources_integration_test.go onto status files: TestServeListSources, TestServeListSourcesFreshDeployment (missing status dir: 200), TestServeListSourcesReadRefused (corrupt file: 503)
func TestServeReadyzFollowsMsrcGeneration(t *testing.T) // ported untagged from msrc_serve_integration_test.go, as cpe's
func TestServeMsrcReadsReadOnly(t *testing.T)        // ported untagged: no file under storage.dir changes after the msrc operations
func TestServeMsrcNeverLoaded(t *testing.T)          // ported untagged
func TestServeMsrcDisabledWithOldFile(t *testing.T)  // ported untagged from TestServeMsrcDisabledWithOldRows
func TestReadyDescription(t *testing.T)              // the registered operation's Description equals the O5 text
```

`TestOnlyIngestWrites` (a PostgreSQL snapshot) is not ported: each module's `TestStoreWritesNothing` and `TestServeMsrcReadsReadOnly` hold that `serve` writes nothing under `storage.dir`. `TestServeConnectTimeoutDefault`, `TestServeTooManyConnectionsIs503`, `TestServeCveStatementTimeoutIs503` and `TestServeRoleLimitKeepsIngest` test PostgreSQL behaviour only and go.

- [ ] **Step 2: Run them to see them fail**

Run `go test ./cmd/vulnfeed/ ./internal/api/ -run 'NeedsNoDatabase|WithoutDatabase|ServeListSources|ReadyzFollowsMsrc|ServeMsrc|ReadyDescription'`. Expected: FAIL.

- [ ] **Step 3: Make the changes; run `make spec`**

- [ ] **Step 4: Run the checks**

```sh
go test -race ./cmd/vulnfeed/ ./internal/api/ ./internal/status/ && make lint && make test-integration
git diff dc6c406 -- api/
make api-breaking BASE=dc6c406
```

Expected: PASS. The `api/` diff is exactly the `/readyz` description and `info.version` in each of the two files, four changed lines in all. `api-breaking` reports no breaking change.

- [ ] **Step 5: Commit** `owned-sqlite-storage: serve without PostgreSQL`

### Task 8: `ingest` and configuration without PostgreSQL

**Files:**
- Modify:
  - `internal/config/config.go`: delete `Database`, its defaults, `validateDSN`, `roleName` and the pgx import; refuse `database.*` (below);
  - `internal/config/database_test.go`: rewritten as the refusal tests; `config_test.go`, `compose_test.go`: drop `database.*` expectations;
  - `cmd/vulnfeed/ingest.go`: no `Prepare`, no `IngestDSN`, no `preparing database`;
  - `internal/ingest/source.go`: delete `DBSource`; `CheckSources` requires `FileSource`; drop the `internal/db` import;
  - `internal/ingest/run.go`: delete `Options.IngestDSN`, the `DBSource` branch, `runner.db`/`sourceDSN`; `load` calls `loadFile` only;
  - `internal/ingest/redact.go`: `newRedactors(httpProxy string)`; delete `locationValues` and the `pgconn` import; keep every pattern in `location`;
  - `internal/ingest/ingesttest/fake.go`: delete the PostgreSQL `Fake` (its hooks move onto `FileFake` where a test needs them: `Fail`, `Panic`, `Hold`, `Disable`, `AfterLoad`, `Applied`, `LoadsBeforeApply`); delete `fake_integration_test.go`;
  - `internal/ingest/run_test.go`, `select_test.go`, `redact_test.go`, `cmd/vulnfeed/ingest_test.go`, `msrc` cmd tests, `upstream_settings_test.go`: onto `FileFake` and files.
- Delete, once ported: `cmd/vulnfeed/ingest_integration_test.go`, `cmd/vulnfeed/msrc_integration_test.go`.
- Test: `internal/config/database_test.go`, `internal/ingest/run_test.go`, `internal/ingest/redact_test.go`, `cmd/vulnfeed/ingest_test.go`

**Interfaces:**
- Produces:
  - **Refusal:** after reading the file and before `UnmarshalExact`, any key `database` or under `database.` set in the file, or (owner D1, default A) a set `VULNFEED_DATABASE_INGEST_DSN`, `VULNFEED_DATABASE_SERVE_DSN` or `VULNFEED_DATABASE_SERVE_ROLE`, fails `Load` with exactly: `database.<key>: PostgreSQL is no longer used; vulnfeed keeps all data in storage.dir. Remove the database settings and run vulnfeed ingest for each source`. The first offending key in sorted order is named.
  - `ingest.Options` loses `IngestDSN`. `ingest.Source` implementations are `FileSource`s only.

- [ ] **Step 1: Write the failing tests**

```go
func TestLoadRefusesDatabaseSettings(t *testing.T) // Review focus 1: a file with database.serve_dsn: error with the exact text naming database.serve_dsn and storage.dir;
                                                    // database.ingest_dsn and an unknown database.foo the same; VULNFEED_DATABASE_SERVE_DSN set (D1 A): the same; unset: Load succeeds
func TestLoadHasNoDatabaseDefaults(t *testing.T)    // Load("") succeeds with no PostgreSQL setting in Config (compile-level: the field is gone; the test asserts the error-free load and storage.dir default)
func TestCheckSourcesFileOnly(t *testing.T)         // a source that is not a FileSource is refused, naming it
func TestRedactorsKeepGenericPatterns(t *testing.T) // the record redactor still replaces URL userinfo, password=…, "dial tcp host:443: " and "lookup host: " as today
func TestIngestPartialExit3(t *testing.T)           // ported untagged onto FileFake: and likewise TestIngestAllFailExit1, TestIngestBusyExit1, TestIngestAllNoSources, TestIngestAllRunsEverySource,
                                                    // TestIngestAllBusySourceExit3, TestIngestSelectedFeedOnly, TestIngestAppliesSourceSettings, TestIngestSetsUpstreamSettings, TestIngestOvalNoReleaseIsNothing,
                                                    // TestIngestPanicExit3, TestIngestAllSourceStopsOthersRun, TestIngestStoppedSourceExit1
func TestIngestMsrc(t *testing.T)                   // ported untagged: and TestIngestMsrcFailsExit1, TestIngestAllIncludesMsrc, TestIngestMsrcBusyExit1
func TestIngestNeedsNoDatabase(t *testing.T)        // ingest all with fixture steps and no database settings: exit 0; stderr has no "database"
```

- [ ] **Step 2: Run them to see them fail**

Run `go test ./internal/config/ ./internal/ingest/... ./cmd/vulnfeed/ -run 'Refuses|NoDatabase|CheckSourcesFileOnly|GenericPatterns|IngestPartial|IngestAll|IngestBusy|IngestSelected|IngestApplies|IngestSets|IngestOval|IngestPanic|IngestStopped|IngestMsrc'`. Expected: FAIL.

- [ ] **Step 3: Make the changes; port and delete**

- [ ] **Step 4: Run the checks**

Run `go test -race ./... && make lint && make test-integration`. Expected: PASS.

`make e2e` is broken from here until Task 12 (compose still passes `VULNFEED_DATABASE_*`), as phase 3 accepted between its Tasks 4 and 7. Only Tasks 12 and 13 run it.

- [ ] **Step 5: Commit** `owned-sqlite-storage: ingest and configuration without PostgreSQL`

### Task 9: delete `internal/db` and tidy the module

**Files:**
- Delete: `internal/db/` (with `dbtest/`), `internal/linkcheck`'s `Signatures` and its tests and testdata (keep `ModuleDir` and a test of it)
- Modify:
  - `internal/archtest/archtest.go` and `boundaries_test.go`: the shared-package list without `internal/db`;
  - `.golangci.yml`: depguard rules naming `internal/db`, pgx or testcontainers;
  - `Makefile`: `test-integration`'s help text (no PostgreSQL, no testcontainers) and `INTEGRATION_ENV`/`PODMAN_SOCKET` removed;
  - `go.mod`, `go.sum`: `go mod tidy`.
- Test: `internal/archtest` and the whole suite

**Interfaces:** none new.

- [ ] **Step 1: Delete `internal/db` and the linkcheck signature check; update archtest, depguard and the Makefile; `go mod tidy`**

- [ ] **Step 2: Run the checks**

```sh
go build ./... && go vet ./... && make lint test test-integration sqlc-check tidy
rg -n 'testcontainers' go.mod
go list -deps ./cmd/vulnfeed | rg 'jackc/pgx|gorm.io/driver|internal/db$|-dictionary/db$'
rg -n 'internal/db|dbtest|pgxpool|pgconn' --type go .
```

Expected: PASS; the three `rg` print nothing. pgx and `gorm.io/driver/postgres` may stay in `go.mod` until Task 11: the goval and go-cpe oracle tests still link those libraries' `db` packages, which import them. `go mod why -m github.com/jackc/pgx/v5` must name only those test packages.

- [ ] **Step 3: Commit** `owned-sqlite-storage: drop internal/db`

### Task 10: record the goval and go-cpe read oracles

**Files:**
- Modify: `internal/source/oval/upstream_reads_test.go`, `internal/source/cpe/upstream_reads_test.go`: become recorders (below)
- Create:
  - `internal/source/oval/testdata/upstream/reads.golden`, `internal/source/oval/recorded_reads_test.go`;
  - `internal/source/cpe/testdata/upstream/reads.golden`, `internal/source/cpe/recorded_reads_test.go`.
- Test: the two `recorded_reads_test.go`

**Interfaces:**
- Produces (carry a):
  - **oval:** `TestRecordUpstreamReads` (in `upstream_reads_test.go`, runs only with `VULNFEED_RECORD_UPSTREAM=1`) walks what `TestPackageReadsMatchUpstream` and `TestCveReadsMatchUpstream` walk today: every package of every fixture root, with no arch and with each arch, at `limit=1` and the default, and every CVE. It writes goval's own `GetByPackName`/`GetByCveID` answers, mapped through `upstreamDefinitions`, one JSON line per request keyed `<family>/<release>\t<op>\t<key>\t<arch>\t<limit>`. `TestPackageReadsMatchRecorded` and `TestCveReadsMatchRecorded` replay every line against our `Store` with today's `sameDefinitions` comparison, and assert a non-empty answer per family (phase 2 final-review Minor 2).
  - **cpe:** `TestRecordUpstreamReads` writes go-cpe's `GetVendorProducts`, `GetCpesByVendorProduct` per pair and `GetSimilarCpesByTitle(title, 1, edlib.Jaro)` per title; `TestReadsMatchRecorded` replays them with today's comparison.
  - The two `upstream_reads_test.go` recorders are deleted in Task 11 with the driver switch. A golden then changes only on a goval or go-cpe bump, which must re-record it from a commit before Task 11 or a throwaway module (recorded in the rules files, Task 13).
  - The old `TestPackageReadsMatchUpstream`, `TestCveReadsMatchUpstream` and cpe `TestReadsMatchUpstream` stay in this task beside the replays, and go with the recorders in Task 11.

- [ ] **Step 1: Write the recorders and the replay tests**

- [ ] **Step 2: Record and replay**

Run `VULNFEED_RECORD_UPSTREAM=1 go test ./internal/source/oval/ ./internal/source/cpe/ -run '^TestRecordUpstreamReads$'`, then `go test ./internal/source/oval/ ./internal/source/cpe/ -run 'Recorded|MatchUpstream'`. Expected: PASS; paste the golden line counts into the commit message.

- [ ] **Step 3: Check that a replay can fail**

Edit one line of each golden by hand (one definition ID; one CPE URI), run the replays, see each FAIL naming that request, and restore the goldens (`git diff --exit-code -- internal/source/*/testdata/upstream`).

- [ ] **Step 4: Run** `make lint test`. Expected: PASS.

- [ ] **Step 5: Commit** `owned-sqlite-storage: record the goval and go-cpe read oracles`

### Task 11: switch the SQLite driver to `modernc.org/sqlite`

**Files:**
- Modify: `internal/store/driver.go`, `go.mod`, `go.sum`
- Delete: `internal/source/oval/upstream_reads_test.go`, `internal/source/cpe/upstream_reads_test.go` (the recorders)
- Test: the whole suite

- [ ] **Step 1: Verify and choose the version (owner D2)**

```sh
curl -s https://proxy.golang.org/modernc.org/sqlite/@latest
GOFLAGS=-mod=mod go list -m -versions modernc.org/sqlite
```

Take the latest stable tag (at plan time v1.64.0, `Time` 2026-12-01T02:31:14Z, commit `6a88625b`). Find its bundled SQLite in the module source: `rg -o 'SQLITE_VERSION = "[0-9.]+"' $(go env GOMODCACHE)/modernc.org/sqlite@<v>/lib/sqlite_linux_amd64.go` (3.54.1 for v1.64.0, read from `lib/sqlite_darwin_arm64.go`). Check its `go.mod` `go` directive is at most 1.27. Record the version, date, SQLite version and libc version in the commit message.

- [ ] **Step 2: Switch**

- `go get modernc.org/sqlite@<v>`, then `go mod tidy`.
- `internal/store/driver.go`: `import _ "modernc.org/sqlite"`; `Driver` stays `"sqlite"` (modernc registers `driverName = "sqlite"`, `sqlite.go` at v1.64.0). The comment drops glebarez and says modernc passes `mode=ro&immutable=1` to SQLite because it opens with `SQLITE_OPEN_URI` (`conn.go`), and that `_pragma` values run as given.
- Delete the two recorders and the old oracle tests (`TestPackageReadsMatchUpstream`, `TestCveReadsMatchUpstream`, cpe `TestReadsMatchUpstream`): their guarantee is Task 10's replays.

- [ ] **Step 3: Run the checks**

```sh
make lint test test-integration sqlc-check tidy
CGO_ENABLED=0 go build ./... && GOOS=darwin go build ./... && GOOS=windows go build ./...
go list -deps ./cmd/vulnfeed | rg 'glebarez|jackc/pgx|-dictionary/db$'
go list -deps -test ./... | rg 'glebarez|jackc/pgx|-dictionary/db$'
rg -n 'glebarez|jackc/pgx|gorm.io/driver/postgres' go.mod
```

Expected: PASS. Every module's `TestQueryPlans`, `TestStoreWritesNothing` and the store's immutable-open tests pass on the new SQLite. The three `rg` print nothing: the phase exit criterion, and carry (f). A query-plan failure is fixed in the query or index and recorded as a departure in Task 13, never by loosening the assertion. If `go.mod` keeps a line, `go mod why -m <module>` names the importer; remove that use or report it.

- [ ] **Step 4: Commit** `owned-sqlite-storage: switch the SQLite driver to modernc.org/sqlite`

### Task 12: deployment without PostgreSQL

**Files:**
- Modify:
  - `deploy/compose.yaml`: delete the `postgres` service, `pgdata`, every `VULNFEED_DATABASE_*` and every `depends_on: postgres`; the header comment;
  - `deploy/.env.example`: no passwords; keep or drop the file as the compose file needs it;
  - `Makefile`: `up`'s comment, `clean`'s help text (deletes `vfdata` only; spec §7's `make clean-all` is `make clean` in this repo);
  - `deploy/e2e.sh` (below);
  - `deploy/tests/full-ingest.sh`: no `postgres` in `up`; the schema-size query goes; every source is sized with `du` of `vfdata`, per item;
  - `deploy/tests/compare.sh`: a `cve` mode; each side starts `postgres` only when its compose file defines it (`config --services`), so an old ref with PostgreSQL and the new tree without both run;
  - `deploy/tests/compose.yaml`: no PostgreSQL override;
  - `examples/`: only if one reads PostgreSQL (none is expected; check).
- Delete: `deploy/sql/`, `deploy/initdb/`
- Test: `make e2e`

**Interfaces:**
- **`deploy/e2e.sh`:**
  - drop "PostgreSQL has no host port" and reword the `/readyz` check ("once serve reads storage.dir");
  - the CVE part: after `ingest cve --feed paloalto`, check `cve/paloalto/CURRENT` in `vfdata` through a created container (`vfdata_file_exists`). The CVE ID comes from `GET /v1/cves/advisories/paloalto` (the first `cveIds[0]`), and is cross-checked: it must appear in a `listCveIds` walk, and `getCve` must answer it with `paloalto` records. The three existing checks stay;
  - `ex_cpe` comes from that `getCve` answer: the first `.paloalto[].affected[].uri` starting `cpe:/`;
  - `psql_one` goes.
- **`compare.sh <old-git-ref> cve`:**
  - **Feeds:** both sides run `ingest cve` with the default feeds (jvn off). The GHCR and GitHub feeds cannot be pinned, so the ingests run back to back, and each side first records the GHCR manifest digests of the five GHCR feeds (`<side>-feeds.txt`) for triage.
  - **Requests**, made once from the old side:
    - the full `listCveIds` walk at `limit=50`, compared as one concatenated list;
    - `COMPARE_SAMPLE` (2,000) IDs sampled from it (seed 5): `getCve` each, and `getCvesBatch` over them in chunks of 50;
    - `COMPARE_CPE` (default 200) CPE URIs sampled from those answers' `affected`/`cpes` URIs, each as given and without its version: `listCveIds?cpe=` and `listCvesByCpe` walked at `limit=50`;
    - every `listCveAdvisories` walk for euvd, fortinet, paloalto and cisco at `limit=25`;
    - `getCve` for `CVE-2099-0000001` and `listCveIds?cursor=!!`.
  - **Comparison:** status, then bodies byte for byte; a differing body is compared again after a `jq` canonicalization that sorts the arrays `parityEqual` sorts. A difference counts only after it is checked against the feed (`tests/README.md`).
  - The `msrc`, `oval` and `cpe` modes are unchanged apart from the optional `postgres` service.

- [ ] **Step 1: Update compose, the Makefile, e2e, full-ingest and compare; delete `deploy/sql` and `deploy/initdb`**

- [ ] **Step 2: Run** `make e2e`. Expected: every check passes; no `postgres` container is created (`podman ps -a --filter label=com.docker.compose.project=vulnfeed-e2e` shows none during the run).

- [ ] **Step 3: Run** `bash -n deploy/tests/compare.sh deploy/tests/full-ingest.sh deploy/e2e.sh && rg -n 'postgres|psql|pgdata|DATABASE' deploy examples Makefile`. Expected: syntax OK; `rg` prints only `compare.sh`'s optional-service lines and comments about the old ref.

- [ ] **Step 4: Commit** `owned-sqlite-storage: deploy without PostgreSQL`

### Task 13: real-data comparisons, TEST-019, docs, final verification

The owner's `vulnfeed-local` stack must be down before Steps 1 and 2. Each run's result goes into `deploy/tests/README.md`.

**Files:**
- Create: `deploy/tests/latency.sh`: `latency.sh <base-url> <requests-file>` replays the file one request at a time with `curl -w '%{time_total}'` and prints the count, p50 and p95.
- Modify:
  - `deploy/tests/README.md`: the comparisons and the measurements;
  - `CLAUDE.md`: line 5 (no PostgreSQL schemas), the repo map (`internal/db` gone; `internal/store`; `deploy/` without `sql/`), the "Upstream drivers in `serve`" section (deleted), "Upstream globals" (cve and cpe set no `config.Revision`), "`serve`'s PostgreSQL use is bounded" (rewritten: every item has one `store.Reader` of at most 4 connections, `store.readConns`; `serve` holds no server connection; the 499 and 503 rules), "Writes and status" (status files only), "Module boundaries" (`internal/store` in the shared list), the commands block (`make test-integration`, `make clean`), and "Local environment" (port 5432 no longer needed; the testcontainers lines);
  - `.claude/rules/upstream-cve.md`, rewritten: the item layout (`cve/<feed>/`) and the three tables; what cve relies on upstream (the fetchers and converters, the ported loops `fetch.go`, the ported matching `match.go`, `rules.go`, `TestPortMatchesUpstream`, `TestCopiedFilesCarryNotice`, `match.golden`, `TestHTTPPathsMatchUpstream`, `TestFieldCoverage`, the parity goldens); "On a go-cve bump": `TestPortMatchesUpstream`, `TestMatchGrid` (re-recording `match.golden` needs upstream's unexported functions, so a bump re-derives it in a throwaway module), `TestDefaultStepsAreUpstream`, `TestLoadFileStoresRecords`, `TestParity`;
  - `.claude/rules/upstream-oval.md` and `upstream-cpe.md`: the oracles are recorded goldens now, and how to re-record one on a bump;
  - `.claude/rules/core.md`: `internal/db` gone; `DBSource` gone; the store driver; `internal/cache` for cve; `/readyz`; `internal/status` without the table; `internal/linkcheck` (`ModuleDir` only); the `debug-sql` and `OpenDB` paragraphs removed;
  - `.claude/rules/deploy.md`: compose without PostgreSQL, e2e's CVE inputs, `full-ingest.sh`, `compare.sh … cve`, the roles paragraph removed;
  - `.claude/rules/build-ci.md`: the `make test-integration` note, if it names testcontainers;
  - `README.md` and `deploy/README.md`: storage, the quick start without passwords, the upgrade note (each source reads as never loaded until `ingest <source>`; PostgreSQL data is not migrated; release notes say so);
  - the spec: append "What phase 4 (`cve`) built that these updates must record" and "Where phase 4 departs from this spec", in the style of phases 1 to 3. Do not edit `docs/architecture/`.
- Test: the runs and the full verification below

- [ ] **Step 1: Compare every source against `dc6c406`** (carry b)

Run `deploy/tests/compare.sh dc6c406 cve`, then the same for `msrc`, `oval` and `cpe`.

Expected: `compare: 0 of N requests differ` and exit 0 for each. Any difference is checked against the feed, counts only if the feed did not change between the ingests, and is recorded in the README's "Comparisons" table with its triage. A counted difference stops for the owner.

- [ ] **Step 2: Full ingest and TEST-019** (carries c, d)

Run `make full-ingest SOURCES="cve"`, then `deploy/tests/full-ingest.sh --keep all` and, on that stack:
- `ingest cve` time (target under 11 min, half of 22) and peak `anon` (compare with the 8 GiB `GOMEMLIMIT`, phase 3 F15; record `memory.peak` beside it);
- `storage.dir` size, per item and in all (target under 12.1 GB);
- `latency.sh` with 2,000 `getCve` IDs sampled from `listCveIds` (target p95 at most 10 ms, all feeds loaded) and 2,000 `listOvalByPackage` requests (target p95 at most 10 ms);
- `serve` peak memory after the latency runs and one build of every list (target under 195 MB, 156 MB plus 25%), from the container's cgroup `memory.peak`;
- `/readyz` and `/v1/sources` time with every item configured, p50 and p95 over 200 requests.

If `serve` memory misses its target, retry with the Reader's `_pragma=cache_size(-N)` lowered (spec Risks) and record both runs. A target still missed is a decision for the owner, not a pass: stop.

- [ ] **Step 3: Write the docs and the spec sections**

The spec sections cover:
- `docs/architecture/`: ADR-009 (now the whole store) superseding ADR-002; ADR-001 (no `db` package, no linkname); `02-REQUIREMENTS.md` CON-002 ("SQLite files in `storage.dir`"), NFR-003 (Step 2's figures), NFR-005 (read-only mount plus `immutable=1`), FR-013 (the O5 rule); `04-DOMAIN-MODEL.md` (status files; the CVE storage row); `06-ARCHITECTURE.md` ("Database setup" and "Serve's connection bounds" removed, the configuration table without `database.*`, "Local deployment (compose)", "Security" without the role recipe); `01-PROBLEM-STATEMENT.md`, `05-ARCHITECTURE-EVALUATION.md`; `08-IMPLEMENTATION-ROADMAP.md` (phase 4 as built, the connection-bound line removed); `09-VALIDATION-PLAN.md` (TEST-001 and TEST-004 retired; TEST-012's cve cases and TEST-021 renamed or gone, with their successors; the CVE parity goldens, `match.golden`, the recorded oval and cpe oracles, `compare.sh … cve`, TEST-019's new figures);
- the archived `cve-source` scenarios this phase supersedes: "CVE endpoints need the database" (now an unreadable generation), the missing-table and post-load empty-check scenarios, and any scenario naming the fetch-meta stamp;
- departures: no `year`/`number` columns; `cpe_update`; `seq` as a counter; `recordOrder` for feed arrays; EUVD duplicates; advisory rows filtered at load; `recover.go` kept; `ApplyUpstreamSettings` a no-op; redaction kept; `make clean` (not `clean-all`); D1 and D2 as taken.

- [ ] **Step 4: Run the full verification**

```sh
make check && make test-integration && make e2e
git diff dc6c406 -- api/
go list -deps ./cmd/vulnfeed | rg 'glebarez|jackc/pgx|-dictionary/db$'
```

Expected: every target PASSes; the `api/` diff is O5's four lines; `rg` prints nothing.

- [ ] **Step 5: Commit** `owned-sqlite-storage: phase 4 comparisons, TEST-019, docs and the architecture update list`

---

## After this plan

Stop for the owner, who reviews the branch and opens the `staging` → `master` pull request. Follow-ups, not in this phase:
- the `.claude/hooks/` port check and SessionStart `DOCKER_HOST` export, which still mention PostgreSQL and testcontainers;
- a way to re-record the goval, go-cpe and go-cve oracles on an upstream bump now that their `db` packages cannot link beside modernc;
- the `/readyz` 503 detail text (`database is unreachable`), kept by O5.
