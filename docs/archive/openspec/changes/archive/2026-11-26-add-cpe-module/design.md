# Design

## Context

See `proposal.md` (Why, What Changes) for motivation and scope. This section covers only the state that shapes the approach.

- **Upstream, pinned at go-cpe-dictionary v0.10.0 (CON-003).** Read at the tag with `gh api` on 2026-11-25:
  - `db.DB` (`db/db.go:14-29`): `OpenDB(dbType, dbPath string, debugSQL bool, Option)`, `CloseDB`, `MigrateDB`, `IsGoCPEDictModelV1`, `GetFetchMeta`, `UpsertFetchMeta`, `GetVendorProducts`, `GetCpesByVendorProduct`, `GetSimilarCpesByTitle`, `InsertCpes(models.FetchType, models.FetchedCPEs)`, `IsDeprecated` (a stub that always answers false, `db/rdb.go:368-372`). The exported `NewDB` (`db/db.go:37`) runs `OpenDB`, `IsGoCPEDictModelV1` and `MigrateDB`; the unexported `newDB(dbType string) (DB, error)` (`db/db.go:60`) only builds the driver.
  - **One table of CPEs:** `MigrateDB` creates `FetchMeta` and `CategorizedCpe` (`db/rdb.go:140-145`). `CategorizedCpe` (`models/models.go:56-74`) holds `FetchType` (`nvd`, `jvn`, or `vls` for vuls, `models/models.go:33-40`), `Title`, `CpeURI` (the 2.2 URI binding), `CpeFS` (the 2.3 formatted string), the eleven WFN attributes and `Deprecated`. `ConvertToModels` fills `CpeURI` and `CpeFS` from the same parsed name (`models/models.go:102-119`), so every row has both forms whichever form the feed gave.
  - **Reads:**
    - `GetVendorProducts` returns every distinct (vendor, product) as two lists, current and deprecated (`db/rdb.go:220-241`);
    - `GetCpesByVendorProduct` matches with `vendor LIKE ? and product LIKE ?`, so `%` and `_` in a name act as wildcards, and returns `cpe_uri` only (`db/rdb.go:244-258`);
    - `GetSimilarCpesByTitle` reads every distinct title on each call, fuzzy-matches them with go-edlib, then reads each chosen title's `cpe_uri` (`db/rdb.go:261-290`).
    - None of them filters by `fetch_type`.
  - **Load:** `InsertCpes` deletes one fetch type's rows by ID and inserts the new ones, both in `batch-size` chunks, inside one transaction (`db/rdb.go:292-366`). An error rolls back. The `Commit` result is ignored (`db/rdb.go:304`).
  - **Fetchers** each return the whole feed before anything is written: `fetcher/nvd.FetchNVD` (GHCR `vuls-data-db:vuls-data-raw-nvd-api-cpe` and `…-cpematch`, each unpacked into `os.MkdirTemp` and checked out with `git -C <dir> restore .`, `fetcher/nvd/nvd.go:42-65, 200-288`), `fetcher/vuls.FetchVuls` (`https://raw.githubusercontent.com/vulsio/go-cpe-dictionary/master/annotation/vuls.json`, `fetcher/vuls/vuls.go:15`), `fetcher/jvn.FetchJVN` (JVN RSS per year from 2002, `fetcher/jvn/jvn.go:68-78`).
  - `ConvertToModels` starts `viper.GetInt("threads")` workers through `util.GenWorkers` on each call and never closes their task channel (`models/models.go:93`, `util/util.go:16-27`), so every insert chunk leaves that many idle goroutines until the process exits.
  - `config.Revision` (`config/config.go:7`) is written into `fetch_meta` by `GetFetchMeta` and `UpsertFetchMeta` (`db/rdb.go:206, 214`). `fetch_meta` has one row for the whole schema; each feed's load stamps `LastFetchedAt` (`commands/fetchnvd.go:61-64`).
  - The upstream server's fuzzy search defaults to `edlib.Jaro` when no algorithm is given (`server/server.go:162-166`).
- **go-edlib v1.7.0** (MIT, required by go-cpe): `StringsSimilarity(str1, str2 string, algo Algorithm) (float32, error)` and `FuzzySearchSet(str string, strList []string, quantity int, algo Algorithm) ([]string, error)` (`string-analysis.go:30, 122`). `FuzzySearchSet` keeps the top `quantity` with an unstable `sort.Sort` and, when fewer strings score above zero, pads its result with empty strings (`string-analysis.go:122-138`; `internal/orderedmap/orderedmap.go`).
- **Our seams**, unchanged from `add-cve-module`: `ingest.Source` (`internal/ingest/source.go`), the `ApplyUpstreamSettings` call after `ingest.SetUpstreamSettings` (`cmd/vulnfeed/ingest.go:46-48`), `newSources` and `moduleDeps` (`cmd/vulnfeed/modules.go`), `api.Paginate`, `api.IDPageQuery` and `api.Page[T]` (`internal/api/page.go`), `db.SourceDSN`. The `internal/source/cpe` depguard rule already exists (`.golangci.yml:48-56`).
- **The CVE module's patterns this design repeats**, each accepted in `add-cve-module` or `add-cursor-pagination`: the lazily opened linknamed driver (D4), `42P01` read as an empty source (D5), the `sources.<source>` snapshot taken at `serve` start (D6), the per-source revision hook (D2), ported feed loads (D3), golden and field-coverage tests (D9, D10), and the list cache keyed on `LastFetchedAt` (`internal/source/cve/lists.go`).

## Goals / Non-Goals

**Goals:**
- FR-006 behind the same guarantees the CVE endpoints give: masked disabled feeds, empty answers before the first load, 503 while the database is away, stable cursors.
- Keep go-cpe's types inside `internal/source/cpe`; only our DTOs reach the API.
- Make an upstream bump visible: a link failure if `newDB` changes, a failing test if `CategorizedCpe` changes, a failing equivalence test if our reads stop agreeing with upstream's.
- Compose honours `sources.*` settings for every source, present and future (Q-009).

**Non-Goals:**
- Any change to `internal/source/cve`. FR-004 keeps reading go-cve's own CPE tables.
- Writing to upstream's tables from our code. Loads go through `InsertCpes` only.
- Tuning ingest. `batch-size` stays 25 and `threads` the CPU count (S4 D2; `internal/ingest/upstream.go:32-33`); TEST-019 measures.
- A choice of fuzzy-search algorithm in the API.

## Decisions

### Owner decisions

**Taken before planning (2026-11-25):**

| # | Question | Chosen |
|---|---|---|
| — | Q-009: how compose passes `sources.*` settings | A mounted config file read with `--config`, so later modules need no compose edit. This change implements it (D13) |
| — | Merge order with `add-msrc-module` | `add-cpe-module` merges first; `add-msrc-module` relies on D13 |

**Raised by this design, answered by the owner (2026-11-25):**

| # | Question | Options | Chosen |
|---|---|---|---|
| O1 | How `serve` reads the `cpe` schema (D5) | a. Own narrow reads of `categorized_cpes`, filtered by enabled fetch type, names from upstream's model, held equal to upstream's reads by a test; amends ADR-005's list of bounded couplings. b. Upstream's three read functions only | **a** (recommended). The ADR-005 amendment is a doc update for `sync-docs-add-cpe-module` (D17); the reads join the upstream-bump checks (D17) |
| O2 | The `CpeEntry.uri` form, which `04-DOMAIN-MODEL.md` defers to phase 2 (D7) | a. 2.2 URI only. b. 2.3 formatted string only. c. Both, as `uri` and `formattedString`, like `CveCpe` | **c** (recommended), on `CpeEntry` and `CpeMatch`. Closes the `04-DOMAIN-MODEL.md` TBD (doc update, D17) |
| O3 | What `searchCpes` returns (D8) | The package in D8: Jaro, one item per CPE, `limit` counts items with default 50, `title` 1 to 256 characters (128 since O7), ties by title, `deprecated` on each match. Alternatives per point in D8 | **D8 as written** (recommended) |
| O4 | The measurement gates (D15) | As written, or other thresholds | **As written.** A failed gate stops apply for the owner |
| O5 | Upstream ignores `tx.Commit()`'s result (`db/rdb.go:304`) | Owner asked for at least a test or a post-load check, so a failed commit is not recorded `ok` | A post-load check (D3, "Commit check"); not a tradeoff, so not raised |

**Raised in apply by the TEST-019 gates (task 13.1), answered by the owner (2026-11-26).** Both failures follow from 2,093,696 distinct titles, against the design's UNVERIFIED estimate of about 1.4 million (`measurements.md`):

| # | Question | Options | Chosen |
|---|---|---|---|
| O6 | `serve` memory with every CPE cache built is 379 to 424 MB, over the 256 MB gate (D15) | a. Raise the gate to 512 MB and keep the design. b. Compact the title cache (one buffer with offsets), then re-measure against 256 MB. c. D15's fallback: no title cache, reading about 70 MB of titles from PostgreSQL per search, which breaks the 1 s search gate | **a** (recommended): the gate is 512 MB |
| O7 | Warm `searchCpes` takes 1.28 to 1.35 s at the 256-character `title` limit, over the 1 s gate (D15); 0.77 to 0.84 s at 128. Real titles: p99.9 105, max 194 characters; 119 longer than 128 | a. Cap `title` at 128 characters (spec "Search input limits"). b. Keep 256 and restate the gate for queries up to 128 characters. c. Cap at 150 (worst case about 0.95 s) | **a** (recommended): `title` is 1 to 128 characters. The contract is not yet published, so no SDK breaks; `info.version` stays 0.1.0 |

**Defaults set without asking**, not objected to at the owner's review (2026-11-25), and kept:
- `listCpeVendorProducts` lists each pair that has any CPE, current or deprecated, once (D6).
- `listCpes` for a pair with no CPE in an enabled feed answers an empty page, not 404, like every other list (D6).
- Both lists sort in byte order, with `\x00` joining the parts of a cursor key (D6).
- Code shared in kind with `internal/source/cve` is copied, not lifted into a common package (D16).

### D1. Module layout and roles

`internal/source/cpe` owns all of it, one concern per file, mirroring `internal/source/cve`:

| File | Holds | DB role |
|---|---|---|
| `source.go` | `Source` (`ingest.Source`): three items in fixed order, switches, `StaleAfter`, `UpstreamVersion`, `ApplyUpstreamSettings`; `WithLoadSteps` for tests | none |
| `load.go` | One step per feed (D3) | ingest DSN, `search_path=cpe`, migrating through `NewDB` |
| `driver.go`, `driver.s` | `//go:linkname newDB github.com/vulsio/go-cpe-dictionary/db.newDB` (D4) | none |
| `store.go` | Lazy driver and read pool, `ErrUnavailable`, error classification, the masking snapshot (D4, D9) | serve DSN, `search_path=cpe`, read-only, `OpenDB` only |
| `rows.go` | The narrow reads (D5) | serve, read-only pool |
| `table.go` | The table and column names of `categorized_cpes`, from upstream's model with GORM's default naming; used by `rows.go` and the commit check (D3, D5). Added in apply | none |
| `lists.go` | The cache (D6) | none |
| `order.go` | `pairOrder` and `entryOrder`, the `\x00`-joined cursor keys, and sorting by key (D6). Added in apply | none |
| `search.go` | Top-N title search (D8) | none |
| `dto.go`, `map.go` | DTOs and row mappers (D10) | none |
| `api.go` | `Register(Reader, *slog.Logger) api.Module`: the three operations | none |
| `version.go` | go-cpe's version from build info; sets go-cpe's `config.Revision` (D2) | none |

The serve-side DSN is `db.SourceDSN(cfg.Database.ServeDSN, "cpe")`, as for CVE (ADR-002).

### D2. Upstream revision (follows `add-cve-module` D2)

- `version.go` reads `runtime/debug.ReadBuildInfo()` for `github.com/vulsio/go-cpe-dictionary`, preferring a `Replace` version, else `unknown`. `UpstreamVersion()` returns it.
- `ApplyUpstreamSettings()` sets `github.com/vulsio/go-cpe-dictionary/config.Revision` to it. `ingest` calls it once per planned source (`cmd/vulnfeed/ingest.go:48`); `serve` and `spec` never do.
- `cmd/vulnfeed/upstream_settings_test.go` also asserts go-cpe's `config.Revision` is empty after `serve` and `spec` start.
- No new viper key: go-cpe reads `batch-size`, `threads`, `log-json`, `http-proxy` and `wait`, all set today (`internal/ingest/upstream.go:32-39`; 06-ARCHITECTURE.md "Database setup").

### D3. One load per feed, ported from upstream's command (follows `add-cve-module` D3)

Each `Load` runs the body of upstream's `commands/fetch<feed>.go` (v0.10.0) through the ingest DSN:

```
drv := db.NewDB("postgres", sourceDSN, false, db.Option{})   // migrates the cpe schema (ingest role)
defer drv.CloseDB()                                           // upstream's commands never close it
meta := drv.GetFetchMeta(); if meta.OutDated() -> error ("schema version is old")
drv.UpsertFetchMeta(meta)
cpes := <fetch>()                                             // whole feed in memory; nothing written yet
drv.InsertCpes(<fetch type>, cpes)                            // delete + insert in one transaction
meta.LastFetchedAt = time.Now(); drv.UpsertFetchMeta(meta)
```

| Feed (switch) | Fetch | Fetch type | Downloads from | Needs `git` |
|---|---|---|---|---|
| `nvd` (`sources.cpe.nvd`, on) | `fetcher/nvd.FetchNVD()` | `models.NVD` (`nvd`) | GHCR `vuls-data-raw-nvd-api-cpe` (989 MB) and `vuls-data-raw-nvd-api-cpematch` (724 MB), manifests read 2026-11-25 | yes (CON-007) |
| `vuls` (`sources.cpe.vuls`, on) | `fetcher/vuls.FetchVuls()` | `models.Vuls` (`vls`) | `raw.githubusercontent.com/vulsio/go-cpe-dictionary/master/annotation/vuls.json` (506 entries, all `golang:go`, read 2026-11-25) | no |
| `jvn` (`sources.cpe.jvn`, off) | `fetcher/jvn.FetchJVN()` | `models.JVN` (`jvn`) | `jvndb.jvn.jp` RSS, one file per year from 2002 | no |

- **Failure behaviour:** a failed fetch writes nothing, and a failed insert rolls back, so a failed feed keeps its rows (BR-004). The framework records it `unavailable` (ADR-006).
- **Why port, not call:** the commands read the database type and path from global viper and set the logger, as go-cve's do.
- **Commit check (O5):** upstream ignores `tx.Commit()`'s result (`db/rdb.go:304`), so `InsertCpes` can return nil while nothing changed. `Load` checks the outcome itself, through a short-lived pgx connection on the same ingest DSN:
  - before the feed step, it reads `max(id)` of `categorized_cpes` (0 when the table is empty);
  - after `InsertCpes` returns nil, it counts this fetch type's rows, and those with an ID at or below that maximum;
  - any such old row, or no row at all when the fetch returned CPEs, fails the load with "the new CPEs were not committed". The item is then `unavailable` and keeps whatever rows it had (BR-004, ADR-006).
  - It holds because `InsertCpes` deletes every row of the fetch type and new rows take IDs from the table's sequence, above every earlier ID; the per-source lock keeps any other load from writing meanwhile (FR-010). Table and column names come from `models.CategorizedCpe`, as in D5.
  - *Alternatives:* comparing row counts before and after (a reload of an unchanged feed, such as `vuls`, gives the same count, so a lost commit hides); recording the risk only. Neither is better, so this was not raised.
  - `TestLoadDetectsUncommittedInsert` replaces the step with one that reports CPEs but writes nothing, over earlier rows and over an empty table.
- **Known limits:** upstream ignores `ctx`, so cancelling stops between feeds. The `vuls` file comes from upstream's `master` branch, not the tag; it is data, like the GHCR artifacts fetched by tag.

### D4. The read driver (follows `add-cve-module` D4)

`driver.go` follows S4 D1: a bodyless `func newDB(dbType string) (cpedb.DB, error)` linked to `github.com/vulsio/go-cpe-dictionary/db.newDB`, `import _ "unsafe"`, and an empty `driver.s`. `TestNewDBName` asserts `newDB("postgres")` returns a driver whose `Name()` is `"postgres"` (TEST-021 for `cpe`).

The store opens it with `OpenDB("postgres", serveSourceDSN, false, db.Option{})` on the first request that needs it, under a mutex, keeping a success and retrying a failure on the next request. `serve` thus starts while PostgreSQL is down. The driver is used for `GetFetchMeta` (the cache stamp, D6) and, in tests, for the equivalence checks (D5). `openCause` keeps upstream's outer error text, which repeats the DSN (`db/rdb.go:115`), out of the log, as in CVE.

### D5. How `serve` reads the `cpe` schema (O1: owner chose a)

Upstream's reads cannot serve FR-006 as the CVE endpoints are served (Context):
- none filters by `fetch_type`, so a disabled feed's rows, kept from an earlier load, would still be listed, against BR-002 as the CVE module applies it (TEST-014, CVE);
- `GetCpesByVendorProduct` treats `%` and `_` as wildcards, and `_` is common in CPE names (`linux_kernel`). Found in apply (task 6.1): `\` is LIKE's escape character, so a value stored WFN-escaped, as every name with `-` or `.` is (`multi\-tool`), never matches itself through upstream's read;
- `GetSimilarCpesByTitle` reads every title on every call, and its padding and unstable ties (Context) give empty or reordered results;
- only `cpe_uri` is returned, which settles O2 as "2.2 only".

| Option | What | Evidence |
|---|---|---|
| **a. Own narrow reads (recommended)** | Three `SELECT`s over `categorized_cpes` through a lazily opened read-only `pgxpool` on the same DSN, each with `fetch_type = ANY($enabled)`: distinct (`vendor`, `product`); distinct (`cpe_uri`, `cpe_fs`, `deprecated`) for one exact (`vendor`, `product`); distinct non-empty `title`, and (`title`, `cpe_uri`, `cpe_fs`, `deprecated`) for chosen titles. Table and column names come from `models.CategorizedCpe` through `gorm.io/gorm/schema` with GORM's default naming, as `internal/source/cve/ids.go` does. `TestReadsMatchUpstream` loads fixtures into all three fetch types and asserts that, with every feed enabled, our pairs equal `GetVendorProducts`, our entries for a pair equal `GetCpesByVendorProduct` (on names without wildcards), and our CPEs for a title equal what `GetSimilarCpesByTitle` returns for it | The same bounded coupling the owner chose for CVE masking (`add-cursor-pagination` O2) and CPE matching (`speed-up-cpe-matching` O1). ADR-005's Consequences list "two kinds of read"; this is a third, so ADR-005 gains a line through `sync-docs-add-cpe-module` |
| b. Upstream's reads only | `GetVendorProducts`, `GetCpesByVendorProduct` (with `%`, `_` and `\` escaped first), `GetSimilarCpesByTitle` | No masking: BR-002 holds only for rows no load wrote, so the `cpe-source` spec would say a disabled feed's old rows still show. Search reads every title per request (about 1.4 million, UNVERIFIED until TEST-019). `uri` only (O2 a) |

**Chosen: a** (owner, 2026-11-25). The reads are three short queries with names from upstream's model and an equivalence test, the pattern already accepted twice. The driver stays in use for `GetFetchMeta` and the tests (D4).

### D6. Cached sorted sets and cursors (ADR-005, option 1)

The two lists page over sorted sets cached in `serve`, as ADR-005 decides; nothing pages in SQL.
- **Cache (`lists.go`):** a copy of `internal/source/cve/lists.go`'s shape (D16): entries built on first request, one build per key at a time (singleflight), dropped together when `cpe.fetch_meta.LastFetchedAt` changes (read through the driver's `GetFetchMeta`), failed builds not kept, nothing on a timer. Fixed entries: the pair set and the title set (D8). Per-pair CPE lists live in an LRU of 128. A missing `fetch_meta` table (`42P01`) means never loaded: empty answers, nothing built.
- **`listCpeVendorProducts`:** items `CpeVendorProduct`, sorted by (`vendor`, `product`) in byte order. A pair appears once when any enabled-feed CPE has it, current or deprecated; `listCpes` then shows which of its CPEs are deprecated. *Alternatives:* only pairs with a current CPE (deprecated-only pairs become unreachable through the list), or a `deprecated` flag per pair as upstream's two lists suggest (a pair listed twice). Neither is in `04-DOMAIN-MODEL.md`.
- **`listCpes`:** items `CpeEntry`, sorted by (`uri`, `deprecated`), false first. A CPE stored both current and deprecated (NVD marks it deprecated, another feed does not) appears twice, once per flag. A pair with no enabled-feed CPE answers an empty page, as `listCveIds?cpe=` does for an unknown CPE.
- **Cursor keys:** `vendor + "\x00" + product`, and `uri + "\x00" + "0"|"1"`. PostgreSQL text cannot hold `\x00`, so the separator never appears in a value and byte order of the key equals the tuple order. `Valid` accepts a key with exactly one separator (and `0` or `1` after it for entries). `api.Paginate` base64url-encodes it, so cursors stay opaque.
- **Page size:** `api.IDPageQuery` (limit 1 to 50, default 50; 06-ARCHITECTURE.md API surface). Page schemas: `PageCpeVendorProduct`, `PageCpeEntry`.
- **Sorting in Go**, not `ORDER BY`, so the order does not depend on the database collation.

### D7. The CPE forms in `CpeEntry` and `CpeMatch` (O2: owner chose c)

`04-DOMAIN-MODEL.md`: "which form `uri` exposes, or both, is decided in phase 2".

| Option | Fields | For | Against |
|---|---|---|---|
| a. 2.2 only | `uri` | Upstream's own API returns it; FR-004's `cpe` parameter takes 2.2 URIs, so a client passes it straight to `listCveIds?cpe=` | NVD publishes 2.3; the 2.3 string must be derived client-side |
| b. 2.3 only | `formattedString` | NVD's current form | Cannot be passed to FR-004 as is |
| **c. Both (recommended)** | `uri` (2.2), `formattedString` (2.3) | Both are stored per row (Context), the names match `CveCpe` (`api/openapi.yaml`), and `uri` feeds FR-004 | Two fields; needs O1 a (upstream's reads return `cpe_uri` only) |

### D8. Search (O3: owner accepted the package)

`GET /v1/cpes/search?title=&limit=` (`searchCpes`), not paged. The owner accepted the recommended column as a whole (2026-11-25); the alternatives stay for the record:

| Point | Recommended | Alternative | Why |
|---|---|---|---|
| Algorithm | `edlib.Jaro`, fixed | expose upstream's 11 algorithms as a parameter | upstream server's default (`server/server.go:162-166`); FR-006 names no parameter |
| Candidates | the cached distinct titles of enabled feeds (D5 a) | upstream's call per request (D5 b) | masking; one read per load instead of per request |
| Ranking | our own top-N: `edlib.StringsSimilarity(title, candidate, edlib.Jaro)` over the candidates in `GOMAXPROCS` chunks, merged; score 0 dropped; ties broken by title in byte order | `edlib.FuzzySearchSet` | `FuzzySearchSet` pads with empty strings and orders ties unstably (Context); a parallel scan bounds latency (D15) |
| Item | one `CpeMatch` per CPE of a chosen title: `title`, `score` (Jaro similarity, 0 to 1), the CPE (O2), `deprecated` | one item per title with a list of CPEs | `04-DOMAIN-MODEL.md` gives `CpeMatch` as `uri`, `title`, `score`; `deprecated` is new and matches `CpeEntry` |
| Order | score descending, then title, then (`uri`, `deprecated`) | upstream's order | deterministic output for SDK users and golden tests |
| `limit` | counts items, 1 to 50, default 50; the top `limit` titles are taken, then the flattened list is cut at `limit` | counts titles (upstream's `n`), so a response may exceed 50 items | "max 50" (FR-006) then bounds the response; default equals maximum as ADR-005 sets for pages |
| `title` | required, 1 to 128 characters; 422 otherwise (256 until O7) | no upper bound | each comparison costs about query length × window, so a request's time grows linearly with `title`'s length; 128 keeps a warm search under 1 s over 2.09 million titles (O7, `measurements.md`) |
| Response | `CpeSearchResult` `{ "matches": [CpeMatch] }` | a bare array | object schemas can gain fields later without breaking SDKs (ADR-004; S2 D1), as `CveBatch` does |

Empty answers: no title with a score above 0, all feeds disabled, or nothing loaded give `matches` empty.

### D9. Disabled feeds, an unloaded schema, an unreachable database (follows `add-cve-module` D4 to D6)

- **Masking:** the enabled fetch types come from the `sources.cpe` snapshot taken when `serve` starts (`nvd`, `vls`, `jvn`). With none enabled, every operation answers empty without reading.
- **Never loaded:** SQLSTATE `42P01` from any read, the stamp included, means an empty source: empty pages and an empty search, never 5xx.
- **Unreachable:** a failed open, or a read failing with pgx's `ConnectError`, a network error, unexpected EOF, `driver.ErrBadConn`, or SQLSTATE class 08 or 57P01 to 57P03, gives `ErrUnavailable`: 503 problem+json naming no host, role or password. Any other read error is a 500 whose body hides the cause; the cause is logged.
- **`spec`** registers the same operations with a nil reader, so the contract never depends on configuration (TEST-014).

### D10. DTOs, golden and coverage tests (ADR-003, TEST-008)

| DTO | Fields | Notes |
|---|---|---|
| `CpeVendorProduct` | `vendor`, `product` | values as upstream stores them (WFN attribute values) |
| `CpeEntry` | `uri`, `formattedString` (O2), `deprecated` | |
| `CpeMatch` | `title`, `score`, `uri`, `formattedString` (O2), `deprecated` | `score` is a `float32` |
| `CpeSearchResult` | `matches[]` | |

None collides with an existing schema (`CveCpe`, `NvdCpe` are the only `Cpe` names in `api/openapi.yaml`); `internal/api` rejects a duplicate anyway.
- **Golden tests:** `internal/source/cpe/testdata/*.golden.json` for a page of pairs, a page of entries and a search result, from rows built in test code; `-update` regenerates, as in CVE.
- **Field-coverage test:** walks `models.CategorizedCpe` and requires each field to be mapped (`CpeURI`, `CpeFS`, `Deprecated`, `Title`, `Vendor`, `Product`), used but not exposed (`FetchType`, for masking), or omitted with a reason (`ID`; `Part` and the other WFN attributes, carried by `uri`). An added or removed upstream field fails it.

### D11. Configuration (follows `add-cve-module` D11)

- `internal/config` gains `Sources.CPE` (`CPESource`): `NVD`, `Vuls`, `JVN` (`bool`, strict, defaults true, true, false; 06-ARCHITECTURE.md Configuration) and `StaleAfter` (no default; reuses `validateStaleAfter`; bound with `BindEnv` as `sources.cve.stale_after` is).
- Environment: `VULNFEED_SOURCES_CPE_NVD`, `…_VULS`, `…_JVN`, `…_STALE_AFTER`.
- Item switches name `sources.cpe.<feed>`, so `ingest cpe --feed jvn` under the default configuration is a usage error naming `sources.cpe.jvn`.

### D12. Wiring in `cmd/vulnfeed` (follows `add-cve-module` D12)

- `newSources` returns `cve` then `cpe`: the order of `ingest all` and `/v1/sources`.
- `moduleDeps` gains `CPE cpe.Reader`; `modules` appends `cpe.Register(d.CPE, logger)`. `spec` passes the zero value.
- `serve` builds `cpe.NewStore(cfg.Database.ServeDSN, cfg.Sources.CPE, logger)`; it opens nothing at startup. `newServeHandler` closes it with the pool and the CVE store.

### D13. Compose reads a mounted config file (Q-009, owner decision)

- **The file:** `deploy/config.yaml`, committed, with every setting commented out, so by default it changes nothing. It documents the `sources.*` switches with their defaults. That a comment-only YAML file loads cleanly is UNVERIFIED; `TestLoadComposeConfigFile` in `internal/config` loads `deploy/config.yaml` and asserts the result equals the defaults. Fallback if it fails: the file holds `sources: {}`.
- **The mount:** both `vulnfeed` and `ingest` mount `${VULNFEED_CONFIG_FILE:-./config.yaml}` read-only at `/etc/vulnfeed/config.yaml`, in the style of the existing `./initdb` mount. `VULNFEED_CONFIG_FILE` goes into `deploy/.env.example`.
- **The flag:** `vulnfeed` gets `command: ["--config=/etc/vulnfeed/config.yaml", "serve"]`, so the image's own `CMD ["serve"]` is unchanged (spec `local-deployment`, "Entry point"). `ingest` gets `entrypoint: ["/usr/local/bin/vulnfeed", "ingest", "--config=/etc/vulnfeed/config.yaml"]`, so `compose run --rm ingest cpe --feed vuls` appends its arguments. `--config` is a persistent flag on the root command (`cmd/vulnfeed/root.go:44`); the `=` form avoids depending on how cobra reads a separated value before a subcommand.
- **Precedence:** environment variables still win over the file (spec `service-config`). Compose keeps setting the DSNs, `server.listen` and the proxy from `deploy/.env`, so the file never needs a password, and `serve` still listens on `0.0.0.0:8080` inside the container whatever the file says (ADR-008 is unaffected).
- **One file for both services**, so `ingest` loads exactly the feeds `serve` shows. `serve` reads it at start (D9), so a change needs `compose up -d --force-recreate vulnfeed`; `deploy/README.md` says so, and says to keep credentials out of the file, since both containers read it.
- *Alternatives the owner did not choose* (Q-009): a pass-through list per module in `compose.yaml`; an `env_file`.

### D14. End-to-end check (TEST-017, CPE part; Q-009)

`deploy/e2e.sh` gains, after the CVE steps:
1. **Config file:** before `up`, the script writes a config file under `deploy/` (removed on exit, gitignored) with `sources.cve.cisco: false` and `sources.cpe.jvn: true`, and points `VULNFEED_CONFIG_FILE` at it in its env file. A path inside the repository is used because the Podman machine shares it with the VM.
2. Assert `/v1/sources` reports `cve`/`cisco` `disabled` and `cpe`/`jvn` `never-loaded`: `serve` read the file.
3. Assert `compose run --rm ingest cve --feed cisco` exits 2 naming `sources.cve.cisco`: `ingest` read the file. No network is used.
4. Run `compose run --rm ingest cpe --feed vuls`; assert exit 0.
5. Pick `vendor`, `product` and `title` from `cpe.categorized_cpes` with `psql`. The table name follows GORM's default naming of `CategorizedCpe`; `TestCpeTableName` pins it in code, and the first e2e run confirms it.
6. Assert `listCpeVendorProducts` is 200 and holds the pair; `listCpes` for it is 200 with at least one entry; `searchCpes?title=<title>&limit=1` returns that title with score 1.

### D15. Measurement and gates (TEST-019, NFR-003)

**Run:** one full default `ingest cpe` on `vulnfeed-local`, by hand, recorded in `openspec/changes/add-cpe-module/measurements.md` (as `add-cve-module` D14):
- wall time per feed; `pg_total_relation_size` over the `cpe` schema; row count per fetch type; distinct pairs and titles;
- peak memory of the ingest container, and the goroutine count at the end of the load (the leak in Context);
- peak disk under the container's temporary directory during the `nvd` fetch;
- `serve` memory with the pair set, the title set and ten per-pair lists built;
- first and warm latency of `listCpeVendorProducts`, `listCpes` for a large pair (for example `linux`/`linux_kernel`), and `searchCpes` with `limit=50`.

**Gates** (accepted by the owner, O4; apply stops for the owner if one fails):
- peak ingest memory at most the CVE figure, 6.3 GiB (NFR-003, `add-cve-module` `measurements.md`); fallback options are the owner's (`batch-size` and `threads` are set once for all sources, S4 D2);
- warm `searchCpes` at most 1 s, and a first request after a load at most 10 s;
- CPE caches in `serve` at most 512 MB (256 MB until O6); fallback: drop the title cache and read titles per search.

Measured 2026-11-25 (`measurements.md`): peak ingest memory 4.79 GiB, a first search after a load 1.44 s, warm searches 0.18 to 0.84 s for titles up to 128 characters, `serve` at 379 to 424 MB with every CPE cache built. Two gates failed as first written, and the owner answered O6 and O7; all four pass as amended.

### D16. Code shared in kind with `internal/source/cve`: copy, not lift

`isUnreachable`, `isUndefinedTable`, `openCause` and the cache shape exist in `internal/source/cve`, which `cpe` may not import (TEST-010).
- **Default: copy** them into `internal/source/cpe`, with their tests. `internal/source/cve` stays untouched, and `add-msrc-module`, planned in parallel, has no refactor to merge with.
- *Alternative:* lift them into a shared package (for example `internal/db` for the error classification) and switch `cve` over in this change. Better once a third user exists; OVAL is that user.

### D17. Doc updates this change implies

Applied by `sync-docs-add-cpe-module`, not here:
- `06-ARCHITECTURE.md`: a "CPE operations" section (D6, D8, D9); the `internal/source/cpe` row; `sources.cpe.stale_after` in the configuration block; the narrow CPE reads under "Narrow reads" and `cpe` under "`serve` drivers"; the compose config file in "Local deployment", replacing the Q-009 sentence; `make e2e`'s CPE checks.
- `04-DOMAIN-MODEL.md`: `CpeEntry` and `CpeMatch` gain `formattedString` (O2) and `deprecated`, `CpeMatch` its `score` range and order (O3), and `CpeSearchResult` is added. This closes the TBD "which form `uri` exposes, or both, is decided in phase 2".
- `02-REQUIREMENTS.md`: FR-006's acceptance detail; NFR-003's CPE numbers; "Concurrent ingest and serve" for go-cpe (one transaction per fetch type, `Commit` unchecked).
- `09-VALIDATION-PLAN.md`: TEST-004, 008, 011, 012, 014, 017, 019 and 021 for CPE; remove the go-cpe line from "Claims that are not verified".
- The owner's gate decisions in apply (`measurements.md`): O6, a CPE cache budget in `serve` of 512 MB, measured at 379 to 424 MB with every CPE cache built (06-ARCHITECTURE.md beside the CVE cache figures, and TEST-019 in 09-VALIDATION-PLAN.md); O7, `searchCpes`' `title` capped at 1 to 128 characters, because warm search time grows linearly with its length over 2.09 million titles (06-ARCHITECTURE.md's CPE operations, and FR-006's acceptance detail in 02-REQUIREMENTS.md). NFR-003 gains the CPE ingest figures: 6.5 minutes, 4.79 GiB peak, 913 MB on disk, 8.68 GiB peak temporary disk.
- `08-IMPLEMENTATION-ROADMAP.md`: phase 2 progress.
- `10-OPEN-QUESTIONS.md`: Q-009 answered and implemented.
- ADR-005, one line under Consequences: coupling to upstream tables also covers the `cpe` module's reads of `categorized_cpes` (pairs, entries of a pair, titles), named from upstream's model and held to upstream's reads by `TestReadsMatchUpstream` (O1).
- `openspec/config.yaml` context: the `cpe` module's linkname and narrow reads.
- `CLAUDE.md` (repo map, the `serve` invariant, the compose note) is not under `docs/`, so this change updates it (tasks).

**Check on every go-cpe bump.** The `CLAUDE.md` invariant list ("Check all of these on every upstream bump") and 06-ARCHITECTURE.md gain these, each with the test that pins it:
- the linknamed `db.newDB` (`TestNewDBName`, TEST-021);
- the reads of `categorized_cpes` by `serve`: pairs, the entries of a pair, titles and the CPEs of chosen titles, filtered by `fetch_type` (`TestReadsMatchUpstream`, `TestCpeTableName`; O1);
- the commit check's reads of `id` and `fetch_type` by `ingest` (`TestLoadDetectsUncommittedInsert`; O5);
- the fields of `models.CategorizedCpe` (the field-coverage test, D10);
- upstream's insert behaviour this design relies on or works around: one transaction per fetch type, the ignored commit result, and one result per `FetchedCPE` in `ConvertToModels` (Context; Risks).

### ADR check

| ADR | Status | This design |
|---|---|---|
| ADR-001 embed upstream libraries | Accepted | Embeds go-cpe. `serve` never calls `NewDB` or `MigrateDB` (D4) |
| ADR-002 schema per source | Accepted | `search_path=cpe` for both roles (D1) |
| ADR-003 own versioned DTOs | Accepted | D10. Upstream types stay in the module; its model only names columns (D5) |
| ADR-004 server emits 3.0 | Accepted | Additive operations and schemas only |
| ADR-005 cursor pagination | Accepted (amended) | Cached sorted sets, keyset cursors (D6). O1 a adds a third bounded read: an amendment of its Consequences, not a conflict with its decision |
| ADR-006 skip and flag | Accepted | Per-feed rollback (D3) plus the framework |
| ADR-007 pinned upstream, config release scope | Proposed | Uses the CON-003 pin only; nothing relies on its unaccepted parts |
| ADR-008 no auth, loopback default | Accepted | The config file cannot change the publish address; the container's listen address stays an environment variable (D13) |

No conflict, so no superseding ADR is needed.

## Risks / Trade-offs

- **[Leaked goroutines during the `nvd` insert]** `ConvertToModels` leaves `threads` goroutines per 25-row chunk (Context). With about 1.4 million NVD CPEs (UNVERIFIED) and 8 CPUs that is roughly 450,000 idle goroutines, likely 1 to 4 GB, held until the process exits, through later sources of `ingest all` too. → Measured (D15) with a gate. We do not work around upstream's insert.
- **[`Commit` error ignored]** A failed commit returns success (`db/rdb.go:304`). → The commit check (D3) turns it into a failed load, recorded `unavailable` with the old rows kept.
- **[`vuls` titles repeated]** `ConvertToModels` reads one result per `FetchedCPE`; a title with several CPEs would drop CPEs and can panic a worker. Today every title has one CPE (checked 2026-11-25, tag and `master`). → The e2e run notices a crash; a later file change would show there first.
- **[Temporary disk for `nvd`]** Each GHCR artifact is unpacked and checked out under `/tmp` in the ingest container, one at a time. → Measured (D15).
- **[Coupling to `categorized_cpes`]** (O1 a) → Names from upstream's model, `TestReadsMatchUpstream`, and `TestCpeTableName`; checked on every upstream bump (CLAUDE.md gains it).
- **[Search cost]** Jaro over every title per request. → Parallel scan, title length cap, gate (D15).
- **[oras-go v2.6.0 to v2.7.0 under go-cve]** → The CVE load and driver tests and `make e2e` (paloalto from GHCR) run again after the bump.
- **[Config file read by both containers]** A credential written into it would reach `serve`. → README warning; the committed file holds none; compose passes credentials only through the environment.
- **[`raw.githubusercontent.com` and JVN reachability]** Adds two hosts to A-005's anonymous-read assumption. → `vuls` is on the e2e path, so CI sees it.

## Migration Plan

Nothing to migrate. The `cpe` schema exists (`db.Prepare`), and upstream creates its tables on the first `ingest cpe`. Compose users with no `VULNFEED_CONFIG_FILE` get the committed file, which changes nothing. Rollback: revert the change; the `cpe` tables stay, inert without the module.

## Open Questions

- **Q-001:** touched. CPE uses the global `stale_after` unless `sources.cpe.stale_after` is set.
- **Q-005:** touched. A second vulsio library; not answered here.
- **Q-009:** answered by the owner (2026-11-25), implemented in D13.
- **Owner decisions:** O1 to O4 answered on 2026-11-25 (table above); O5 settled in D3; O6 and O7, raised by the TEST-019 gates in apply, answered on 2026-11-26. None are pending.
- **New, deferrable:** the NVD CPE row and title counts, the ingest memory and temporary disk, and search latency: all recorded by TEST-019 (D15).
