# Design

## Context

See proposal.md (Why). What exists today:

- `internal/api/page.go` has `Page[T]` (`items`, `nextCursor`, omitted when empty). How cursors are made was left to this change.
- `internal/source/cve` serves `getCve` and `getCvesBatch` through `Store`, which opens upstream's driver lazily with `OpenDB` only, as the read-only role. The driver comes from upstream's unexported `db.newDB` through `//go:linkname` (S4 D1, `driver.go`, pinned by `TestNewDBName`).
  - A never-migrated schema (SQLSTATE `42P01`) reads as an empty source.
  - An unreachable database gives `ErrUnavailable`, which the operations answer with 503.
- `serve`'s `http.Server` sets only `ReadHeaderTimeout`, so a slow first request is not cut off by the server.

Upstream reads at go-cve-dictionary v0.16.2 (`db/db.go`, `db/rdb.go`), the pinned version (CON-003):

| Read | Returns | Cost |
|---|---|---|
| `GetCveIDs()` | Unsorted union of the CVE IDs of all eight feeds (eight `Pluck`s; EUVD from `euvd_aliases.alias` with prefix `CVE-`) | Eight narrow queries; no per-feed split, so disabled feeds cannot be masked |
| `GetCveIDsByCpeURI(uri)` | Per-feed ID lists (`models.CveIDs`) | A candidate query, then a full `Get` per candidate, one after another (about 22 ms each, `add-cve-module` `measurements.md`) |
| `GetByCpeURI(uri)` | Every matched `CveDetail`, filtered to the matching records | Same loop; returns all details at once |
| `GetAdvisoriesEuvd/Fortinet/Paloalto/Cisco/Jvn()` | `map[advisoryID][]cveID` | One query each; EUVD reads every row with its aliases, in batches of 100 |
| `GetFetchMeta()` | `fetch_meta`, with `LastFetchedAt` | One row |

The unexported helpers behind the CPE reads are the method `(*RDBDriver).getCveIDsByPartVendorProduct(uri) ([]string, error)` (`rdb.go`), the candidate query joining each feed's CPE table on part, vendor and product, and `filterCveDetailByCpeURI(uri, *models.CveDetail) error` (`db.go`), which keeps the matching records of each feed and sets their `DetectionMethod`. `GetByCpeURI` keeps a CVE when any of `Nvds`, `Vulnchecks`, `Jvns`, `Fortinets`, `Paloaltos` or `Ciscos` is non-empty after the filter.

Upstream opens GORM with the default naming strategy, and no model at v0.16.2 overrides `TableName` (`rdb.go` `OpenDB`; `models/*.go`).

## Goals / Non-Goals

**Goals:**
- One pagination mechanism in `internal/api` that every source module uses, so CPE and OVAL reuse it in phase 2.
- The CVE list operations with BR-002 masking, the lifecycle rules of `getCve`, and pages that stay valid across a re-ingest.
- Numbers for ADR-005's reversal trigger.

**Non-Goals:**
- Changing `getCve` or `getCvesBatch`.
- A configurable cache size, a warm-up at start, or background refresh. Nothing refreshes on a timer (NFR-008).
- Any write from `serve`.

## Decisions

### Owner decisions taken (2026-11-25)

| # | Question | Options | Chosen |
|---|---|---|---|
| O1 | ADR-005 mechanism: sorted sets cached in memory, invalidated on `LastFetchedAt`, keyset cursor | Accept and measure here; keyset SQL (option 3, superseding ADR) | **Accept, measure here** (recommended). ADR-005 becomes Accepted; D10 measures it |
| O2 | How `listCveIds` masks disabled feeds | Own narrow per-feed reads; upstream reads plus a `Get` per candidate; no masking (spec change) | **Own narrow per-feed reads** (recommended). D3 |
| O3 | How CPE matching runs | Own loop over two linknamed upstream helpers at concurrency 8; upstream's exported functions only | **Own loop, linknamed helpers** (recommended). D4 |
| O4 | Q-003: keep JVN in `listCveAdvisories` while JVN is off | Yes, with an empty page when off (recommended); No | **No.** `jvn` answers 404 whatever the configuration, so the contract does not depend on configuration and BR-002 holds. FR-005's feed list loses JVN. D5 |

One contract choice was made as a default rather than asked, because it is cheap to flip at review: **CVE IDs sort numerically**, by year and then by number, so `CVE-2024-9999` comes before `CVE-2024-10000` (D2). The alternative, plain string order, puts `CVE-2024-10000` first; clients cannot tell the difference except in the order of items.

### D1. Where the cache lives, and when it is rebuilt

The cache lives in `internal/source/cve`, in a `lists` value owned by `Store`. It holds:
- the masked, sorted CVE ID list;
- one sorted `[]AdvisoryCves` per enabled advisory feed;
- a bounded LRU of per-CPE ID lists, 128 entries.

Each entry is built on first use. `golang.org/x/sync/singleflight` (v0.25.0, already in `go.mod`) collapses concurrent builds of one key into one.

Every paged request first reads `GetFetchMeta()`, one query. When `LastFetchedAt` differs from the stamp the cache was built under, the whole cache is dropped, and the entry is rebuilt with the new stamp. This is ADR-005's invalidation, and it is what makes "Lists follow the latest load" hold without a timer. The stamp is read before a build, so an ingest that finishes during a build is seen on the next request.

`LastFetchedAt` is per source, set after each feed load (`load.go`). Each feed's insert commits in one transaction before that (go-cve, every `Insert<Feed>`), so a build never sees half a feed.

- **Build errors are not cached.** A never-migrated schema (`42P01` from `GetFetchMeta` or a read) answers an empty page and caches nothing. An unreachable database gives `ErrUnavailable` (503).
- **Alternatives rejected:**
  - A per-entry stamp: dropping everything is simpler and matches one source-wide `LastFetchedAt`.
  - Caching CPE details: `GetByCpeURI`-sized detail sets are too large to hold.

### D2. Order, cursor and `limit` (`internal/api`)

A generic helper in `internal/api/page.go` pages a sorted slice. Its inputs are the slice, a key function, a comparison on keys, the request's `cursor` and `limit`, and a parser that checks a decoded cursor key. It returns the `Page[T]`.

- **Cursor:** `base64.RawURLEncoding` of the last item's key: the CVE ID, or the advisory ID. The next page starts at the first item whose key sorts strictly after the cursor's key (binary search). A cursor names a position, not an offset, so it survives a re-ingest even when its own key is gone.
- **Malformed cursor:** a cursor that is not base64url, or whose key the operation cannot parse (a CVE-list cursor that is not a CVE ID), is 422 problem+json at `query.cursor`.
- **Order:** CVE IDs by (year, number) as integers. Advisory IDs in byte order, since their formats differ per feed (`EUVD-…`, `FG-IR-…`, `PAN-SA-…`, `cisco-sa-…`). The `cveIds` inside an `AdvisoryCves` item are sorted numerically and deduplicated.
- **`limit`:** a query parameter with Huma tags `minimum:"1"`, `maximum:"<size>"` and `default:"<size>"` (Huma v2.41.0 `schema.go` reads all three). Huma answers a `limit` out of range with 422 before the handler runs.
- **`nextCursor`:** omitted when no item follows the page. The full set is in memory, so the last page is known.

### D3. The masked CVE ID set (O2)

`Store` opens a small `pgxpool` (pgx v5.13.0, as `serve` already uses) lazily, with the same read-only `search_path=cve` DSN as the driver. It runs one `SELECT DISTINCT <column> FROM <table>` per enabled feed: the same eight reads as upstream's `GetCveIDs`. For EUVD that is `alias` from the alias table, keeping the values with prefix `CVE-`.

Table and column names are not typed by hand. They come from upstream's model types (`models.Nvd`, `models.Vulncheck`, `models.Jvn`, `models.EuvdAlias`, `models.Fortinet`, `models.MitreCVEMetadata`, `models.Paloalto`, `models.Cisco`) through `gorm.io/gorm/schema.Parse` with the default `NamingStrategy`. That is the same rule upstream's `gorm.Open` uses, at gorm v1.25.7, already in the module graph; this change makes it a direct dependency. Identifiers are quoted with pgx's `pgx.Identifier.Sanitize`.

The union of the enabled feeds' sets is parsed, sorted numerically, and cached (D1).

**Guard:** an integration test loads the CVE fixtures with every feed enabled and asserts that the union of the eight reads equals upstream's `GetCveIDs()` as a set. A bump that renames a table or column, or that changes what `GetCveIDs` counts, fails it. A second assertion runs the reads as the read-only role and checks that nothing is created, as `TestServeEmptySchemaCreatesNothing` does.

Module: `cve`. Role: the read-only serve role. This is the one place the module reads upstream tables outside upstream's own functions; the reason is O2.

### D4. CPE matching (O3)

Two more linknamed declarations in `internal/source/cve/driver.go`, next to `newDB`:
- `candidates` → `github.com/vulsio/go-cve-dictionary/db.(*RDBDriver).getCveIDsByPartVendorProduct`, declared as `func(*cvedb.RDBDriver, string) ([]string, error)`;
- `filterByCpe` → `github.com/vulsio/go-cve-dictionary/db.filterCveDetailByCpeURI`, declared as `func(string, *models.CveDetail) error`.

Linknaming a method symbol is **UNVERIFIED** for this toolchain. Task 2.1 proves both links build and behave before anything depends on them. If the method link cannot be made to work, apply stops and goes back to the owner: O3's other option is the fallback.

**Per-CPE list** (cached, D1):
1. The candidate IDs, from `candidates(drv.(*cvedb.RDBDriver), uri)`.
2. `Get` for each candidate, at `batchConcurrency` (8), as `Batch` does.
3. The disabled feeds masked (`mask`), then `filterByCpe` run.
4. The candidate is kept when any of the six CPE-bearing feeds is non-empty: `GetByCpeURI`'s rule at v0.16.2.

The kept IDs are sorted numerically. Only IDs are cached.

**`listCvesByCpe`:** pages the same per-CPE list at 25. For the page's IDs it runs `Get`, mask, `filterByCpe` and `mapDetail`, at concurrency 8. Both operations therefore agree on which CVEs match and in what order.

- **Masking before filtering** gives the spec's "enabled-feed records matching the CPE".
- **`DetectionMethod`,** set by the filter, is dropped by the mapper as today (`coverage_test.go`: "set only by upstream's search, never stored"). Exposing it is an open question.
- **CPE input:** `cpe` must parse with `github.com/knqyf263/go-cpe/naming.UnbindURI`, the parser upstream uses (pinned `v0.0.0-20201213041631-54f6ab28673f`, now a direct dependency). Anything else is 422 at `query.cpe`. CPE 2.3 formatted strings are out of scope.
- **Not used:** upstream's `GetCveIDsByCpeURI` uses `matchCpe`, which lists a JVN match only when NVD has none. That rule is not used here, so `listCveIds?cpe=` follows `GetByCpeURI`'s semantics, not `GetCveIDsByCpeURI`'s.

### D5. Advisory mappings (O4)

`listCveAdvisories` takes `{feed}` as a plain string; its doc lists `euvd`, `fortinet`, `paloalto` and `cisco`.
- `jvn` and any other value answer 404 problem+json (FR-005), whatever the configuration.
- An enum was rejected: Huma would answer an unknown value with 422, and FR-005 asks for 404.
- A disabled known feed answers an empty page without reading.
- An enabled feed's list comes from its exported `GetAdvisories<Feed>()`, sorted (D2) and cached (D1).

`AdvisoryCves` (`advisoryId`, `cveIds`) is the domain-model name (`04-DOMAIN-MODEL.md`) and is defined in the `cve` module. Its page schema is `PageAdvisoryCves`.

### D6. Operations and schemas

| Operation | Path | Query | Body | Schema |
|---|---|---|---|---|
| `listCveIds` | `GET /v1/cves/ids` | `cpe` (optional), `limit` (1 to 50, default 50), `cursor` | `api.Page[string]` | `PageString` |
| `listCvesByCpe` | `GET /v1/cves/by-cpe` | `cpe` (required), `limit` (1 to 25, default 25), `cursor` | `api.Page[CveDetail]` | `PageCveDetail` |
| `listCveAdvisories` | `GET /v1/cves/advisories/{feed}` | `limit` (1 to 25, default 25), `cursor` | `api.Page[AdvisoryCves]` | `PageAdvisoryCves` |

- **Operations:** each has an explicit `OperationID`, tag `cve`, and `Errors` (404 where it applies, 422, 503).
- **Schema names:** `PageCveDetail` follows the spike S2 rule (`Page` plus the item type's name). The docs' example `PageCve` names a type that does not exist, and the doc updates fix the example.
- **Routing:** Huma serves through Go's `http.ServeMux`, where the more specific pattern wins. So `/v1/cves/ids` and `/v1/cves/by-cpe` take precedence over `/v1/cves/{cveId}`, and `ids` cannot reach `getCve` anyway, since it fails the CVE ID pattern. A test pins this precedence.
- **`Reader`:** gains `ListIDs`, `ListByCpe` and `ListAdvisories`. A nil reader under `spec` answers 503, as today.

### D7. Errors and lifecycle

Errors follow the existing `readError` mapping: `ErrUnavailable` gives 503 and names no host, role or password; any other error is a logged 500 with no detail. Before the first load, every paged operation answers 200 with an empty page, never 5xx (modified "CVE endpoints before the first load").

### D8. Logging

Each cache build logs one `info` line with the entry (`ids`, `cpe`, or `advisories:<feed>`), the item count and the build time, under `source: cve`. These are the numbers D10 needs, and they show a slow first request in the logs.

### D9. Doc updates this change implies

For the `sync-docs-add-cursor-pagination` follow-up; this change leaves `docs/` alone:
- `02-REQUIREMENTS.md`:
  - FR-003: numeric order.
  - FR-004: CPE 2.2 URI input; details keep only the matching records.
  - FR-005: the feeds are `euvd`, `fortinet`, `paloalto` and `cisco`; `jvn` is 404.
  - Q-003: answered No (O4).
- `10-OPEN-QUESTIONS.md`: Q-003 answered. Any new questions from the Open Questions section.
- `adr/ADR-005-cursor-pagination.md`:
  - Status Accepted (O1).
  - The masking reads (D3), the per-CPE LRU and singleflight (D1, D4), the validation numbers (D10).
  - The example `PageCve` becomes `PageCveDetail`.
- `adr/ADR-001` or `06-ARCHITECTURE.md`: two more linknamed upstream helpers (D4); narrow per-feed reads under the read-only role (D3).
- `06-ARCHITECTURE.md`:
  - "Pagination (ADR-005)": cursor and order (D2), invalidation (D1), CPE matching (D4), JVN (D5).
  - "CVE operations": the three list operations.
- `04-DOMAIN-MODEL.md`: the `Page[T]` example; `AdvisoryCves` ordering.
- `09-VALIDATION-PLAN.md`: TEST-012 implemented; TEST-014's list cases; TEST-019's CVE cache figures.
- `08-IMPLEMENTATION-ROADMAP.md`: the phase 1 gate's cursor-walk item done.
- `CLAUDE.md` and `openspec/config.yaml` invariants: linknamed helpers beyond `newDB`; the narrow reads.

**Added after apply (task 12.2)**, from what was built:
- `adr/ADR-005-cursor-pagination.md`, validation:
  - the `measurements.md` figures: about 148 MB in `serve` with every CVE list cached; about 2 s for the first request of the ID and EUVD lists; about 5 ms per candidate for a CPE list, so 114 s for `cpe:/o:linux:linux_kernel`;
  - the earlier memory estimate (12.8 MB for the IDs) replaced by the measured about 48 MB;
  - the "New risks: memory (size TBD)" line answered.
- `ADR-001` / `06-ARCHITECTURE.md`:
  - the method linkname `(*RDBDriver).getCveIDsByPartVendorProduct` works on this toolchain; it was UNVERIFIED in D4, and `TestCandidatesLinkname` now pins it;
  - a CPE list build keeps one match flag per candidate, never the details, since the first version measured 5.2 GB.
- `06-ARCHITECTURE.md` "Database setup" or the `cve` module notes: the narrow reads keep only `CVE-` values from every feed, not only EUVD as upstream's `GetCveIDs` does; non-CVE values cannot be listed or sorted. `gorm.io/gorm` (v1.25.7) and `github.com/knqyf263/go-cpe` (pinned pseudo-version) became direct dependencies at their existing versions.
- `02-REQUIREMENTS.md` NFR-003: `serve`'s memory with the CVE caches (about 148 MB), next to the ingest figures.
- `09-VALIDATION-PLAN.md`:
  - TEST-012 passes: `TestCursorWalk` and `TestCursorAcrossReload` (`internal/source/cve/walk_integration_test.go`);
  - TEST-014's list cases pass: `TestFeedIDReadsMaskDisabledFeeds`, `TestCpeListsOnFixtures`, `TestListAdvisoriesOnFixtures`;
  - TEST-019's CVE cache figures;
  - the "Database back" case for the list operations is shown at unit level (`TestOpenRetries`, `TestListsErrorsNotCached`), because a restarted test container changes port.
- `CLAUDE.md` repo map:
  - `internal/api` has `Paginate`, `Order` and the page queries (`page.go`);
  - `internal/source/cve` has the list cache (`lists.go`), the narrow reads (`ids.go`), CPE matching (`cpe.go`), advisories (`advisories.go`), CVE order (`order.go`) and the list operations (`list_api.go`).
- `10-OPEN-QUESTIONS.md`: the new Q below on large-CPE first-request latency, if the owner keeps it open.

### D10. Measurement for ADR-005's reversal trigger

After a full default `ingest cve` on the `vulnfeed-local` stack (as in `add-cve-module` `measurements.md`), record the following in `measurements.md` in this change:
- `serve`'s container memory (`memory.current`) before and after building each cache entry;
- the first-request and warm latency of `listCveIds`, `listCveAdvisories` for `euvd` and `cisco`, and `listCvesByCpe` for one large CPE (`cpe:/o:linux:linux_kernel`) and one small one;
- the D8 build lines.

Then state whether the reversal trigger ("memory or first-page latency unacceptable on a laptop") is met. No target is set in the docs. A large first-request latency for a big CPE is expected and is recorded, not fixed here.

## Risks / Trade-offs

- [The method linkname does not build or call correctly] → Task 2.1 proves it first. On failure, apply stops for the owner, with O3's fallback.
- [The narrow reads drift from upstream's tables on a bump] → Names come from upstream's model types, and the equality test against `GetCveIDs` fails on any change in what is counted. Bumps are reviewed PRs (ADR-007).
- [The first request for a large CPE takes long: candidates × about 22 ms / 8, roughly 30 s for 10,000 CVEs (estimate, UNVERIFIED)] → `serve` has no write timeout, singleflight shares one build, and the result is cached until the next load. D10 measures it; the reversal trigger decides.
- [EUVD's advisory list is slow to build (upstream reads every row with aliases) and holds about 430k entries] → Built once per load. D10 measures memory and time.
- [One extra query per paged request (`GetFetchMeta`)] → One row, indexed by primary key. Accepted.
- [The cache is dropped as a whole on each feed load, so a walk during an ingest rebuilds several times] → Cursors are positions, so walks stay correct. The cost is rebuild time during ingests only.
- [Memory grows with the number of distinct CPEs requested] → LRU bound of 128 lists. A list holds IDs only.

## Migration Plan

Additive: three new operations and four schemas; `api/` is regenerated. No database change: `serve` reads only. Rollback is reverting the change's commits. SDKs built from the earlier spec keep working.

## Open Questions

- Q-003: answered No by the owner (O4). The follow-up records it.
- Q-004 (batch limit) is not touched.
- New, deferrable and additive later:
  - Expose upstream's per-record match method (exact, rough, vendor-product) in `listCvesByCpe`?
  - Accept CPE 2.3 formatted strings as `cpe`?
- New, from task 11.1, for the owner: is a 114 s first request acceptable for the largest CPEs (`cpe:/o:linux:linux_kernel`, 22,230 CVEs)? Later requests take about 1 ms, until the next load. ADR-005's reversal trigger is not met on memory, and the docs set no latency target. If it is not acceptable, the options for a later change are a higher CPE concurrency, warming chosen CPEs after an ingest, or keyset SQL for CPE matching (`measurements.md`).
