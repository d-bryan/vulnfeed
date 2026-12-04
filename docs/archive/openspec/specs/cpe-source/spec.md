# cpe-source Specification

## Purpose

Defines the CPE source: which CPE feeds it loads and how, how `serve` reads them without writing, and how the three CPE operations answer, including for disabled feeds, before the first load and while the database is away.

## Requirements

### Requirement: CPE feeds
The source `cpe` SHALL have three feed items, in this fixed order: `nvd`, `vuls`, `jvn`. Each SHALL be enabled by its own `sources.cpe` switch. `jvn` SHALL be disabled by default and the others enabled. (FR-006, FR-010, BR-002)

#### Scenario: Default run
- **GIVEN** the default configuration
- **WHEN** the user runs `vulnfeed ingest cpe`
- **THEN** the run loads `nvd`, then `vuls`
- **AND** it does not load `jvn`

#### Scenario: One feed
- **WHEN** the user runs `vulnfeed ingest cpe --feed vuls`
- **THEN** only `vuls` loads

#### Scenario: Listed in source status
- **WHEN** a client calls `GET /v1/sources` (`listSources`)
- **THEN** the list holds one entry per CPE feed with source `cpe`, in the fixed order, after the `cve` entries
- **AND** the `jvn` entry is `disabled` under the default configuration

### Requirement: A CPE feed load replaces that feed's data
Loading a CPE feed SHALL replace all of that feed's CPEs with the feed's current content, when that content holds at least one CPE, and leave the other feeds' CPEs unchanged. A feed that fails to fetch or load, or whose new CPEs are not committed, SHALL keep its earlier CPEs and be recorded `unavailable`, and the run SHALL continue with the next feed. (FR-010, ADR-006, BR-004, NFR-006)

#### Scenario: Reload
- **GIVEN** `vuls` was loaded before
- **WHEN** `vulnfeed ingest cpe --feed vuls` succeeds
- **THEN** the `vuls` CPEs match the feed's current content
- **AND** the `nvd` CPEs are unchanged

#### Scenario: Unreachable feed
- **GIVEN** `nvd` was loaded before and its download now fails
- **WHEN** the user runs `vulnfeed ingest cpe`
- **THEN** the `nvd` CPEs are unchanged and its status is `unavailable` with the error
- **AND** `vuls` loads
- **AND** the process exits with code 3 (TEST-011, CPE case)

#### Scenario: Insert fails part way
- **GIVEN** `vuls` was loaded before
- **WHEN** a reload of `vuls` fails after some of its new CPEs were written
- **THEN** the `vuls` CPEs are those of the earlier load
- **AND** its status is `unavailable` with the error

#### Scenario: New CPEs not committed
- **GIVEN** `vuls` was loaded before
- **WHEN** a reload of `vuls` reports success but its new CPEs did not replace the earlier ones
- **THEN** the load is recorded `unavailable` with an error saying the new CPEs were not committed
- **AND** the `vuls` CPEs are those of the earlier load

### Requirement: CPE loads record the upstream version
Each successful CPE feed load SHALL record the pinned go-cpe-dictionary version both in the item's status and in the upstream's own fetch metadata in the `cpe` schema. (S1 decision D2, FR-011)

#### Scenario: Version recorded
- **WHEN** a CPE feed load succeeds
- **THEN** `GET /v1/sources` shows the feed's `upstreamVersion` as the pinned go-cpe-dictionary version
- **AND** the upstream fetch metadata in the `cpe` schema records the same version as its revision

### Requirement: Serve reads CPE data without writing
`serve` SHALL read CPE data through the read-only connection and SHALL neither create, migrate nor change anything in the `cpe` schema, whatever state that schema is in. (NFR-005, A-004, ADR-001)

#### Scenario: Reads succeed read-only
- **GIVEN** a loaded `cpe` schema and `serve` connected as the read-only role
- **WHEN** a client calls each of the three CPE operations
- **THEN** each response is 200
- **AND** no write, DDL or migration is attempted (TEST-004, TEST-021)

#### Scenario: Empty schema
- **GIVEN** the `cpe` schema exists but no CPE feed has ever loaded
- **WHEN** `serve` starts
- **THEN** it starts normally and creates no table

### Requirement: List CPE vendor/product pairs
`GET /v1/cpes/vendor-products` (`listCpeVendorProducts`, tag `cpe`) SHALL page, at most 50 at a time, every distinct vendor/product pair that has a CPE, current or deprecated, in an enabled CPE feed. Each item is a `CpeVendorProduct` with `vendor` and `product`, listed once, sorted by vendor then product in byte order. (FR-006, ADR-005)

#### Scenario: First page
- **GIVEN** loaded CPEs for more than 50 pairs
- **WHEN** a client calls `GET /v1/cpes/vendor-products`
- **THEN** the response is 200 with 50 items in vendor, then product, order and a `nextCursor`

#### Scenario: Deprecated-only pair
- **GIVEN** a pair whose only CPEs are deprecated
- **WHEN** a client walks `listCpeVendorProducts`
- **THEN** the pair is listed once

#### Scenario: Pair in two feeds
- **GIVEN** `nvd` and `vuls` both have CPEs for `golang`/`go`
- **WHEN** a client walks `listCpeVendorProducts`
- **THEN** `golang`/`go` is listed once

### Requirement: List the CPEs of a pair
`GET /v1/cpes/{vendor}/{product}` (`listCpes`, tag `cpe`) SHALL page, at most 50 at a time, the CPEs of enabled CPE feeds whose vendor and product equal the path values exactly. Each item is a `CpeEntry` with `uri` (CPE 2.2 URI), `formattedString` (CPE 2.3) and `deprecated`, sorted by `uri` in byte order, current before deprecated. A pair with no such CPE SHALL answer 200 with an empty page. (FR-006, ADR-005)

#### Scenario: Known pair
- **GIVEN** loaded CPEs for `golang`/`go`
- **WHEN** a client calls `GET /v1/cpes/golang/go`
- **THEN** the response is 200 with items in `uri` order
- **AND** each item carries the CPE's 2.2 URI (starting `cpe:/a:golang:go`) as `uri`, its 2.3 string (such as `cpe:2.3:a:golang:go:1.3:rc1:*:*:*:*:amd64:*`) as `formattedString`, and `deprecated`

#### Scenario: Unknown pair
- **WHEN** a client calls `GET /v1/cpes/nobody/nothing`
- **THEN** the response is 200 with no items and no `nextCursor`

#### Scenario: Wildcards are literal
- **GIVEN** loaded CPEs for `linux`/`linux_kernel` and none for a product named `linux%`
- **WHEN** a client calls `GET /v1/cpes/linux/linux%25`
- **THEN** the response is 200 with no items

#### Scenario: Current and deprecated
- **GIVEN** one CPE that `nvd` marks deprecated and another enabled feed lists as current
- **WHEN** a client lists its pair
- **THEN** the CPE appears twice, `deprecated` false first, then true

### Requirement: Search CPEs by title
`GET /v1/cpes/search` (`searchCpes`, tag `cpe`) SHALL return a `CpeSearchResult` whose `matches` hold the CPEs of the enabled-feed titles most similar to `title` by Jaro similarity, at most `limit` items. Each `CpeMatch` has `title`, `score` (above 0, at most 1), `uri`, `formattedString` and `deprecated`. Matches SHALL be ordered by score descending, then title and then `uri` in byte order. The operation is not paged. (FR-006)

#### Scenario: Exact title
- **GIVEN** a loaded CPE titled `Go Programming Language amd64 go1.3rc1`
- **WHEN** a client calls `GET /v1/cpes/search?title=Go%20Programming%20Language%20amd64%20go1.3rc1&limit=1`
- **THEN** the response is 200 with one match carrying that title, score 1 and its CPE

#### Scenario: Limit counts CPEs
- **GIVEN** loaded titles each with one or more CPEs
- **WHEN** a client calls `GET /v1/cpes/search?title=go&limit=3`
- **THEN** `matches` holds at most 3 items, each title's CPEs together and in `uri` order

#### Scenario: Ties ordered by title
- **GIVEN** two titles with the same score for the query
- **WHEN** a client searches
- **THEN** the title that sorts first in byte order comes first, on every call

#### Scenario: Nothing similar
- **WHEN** a client searches for a title that shares no character with any loaded title
- **THEN** the response is 200 with no matches

### Requirement: Search input limits
`searchCpes` SHALL require `title`, 1 to 128 characters long, and SHALL accept `limit` from 1 to 50, defaulting to 50. Any other value SHALL be rejected with 422 problem+json before anything is read. This is new behaviour. (FR-006)

#### Scenario: Default limit
- **WHEN** a client calls `GET /v1/cpes/search?title=go` with no `limit`
- **THEN** at most 50 matches are returned

#### Scenario: Missing or empty title
- **WHEN** a client calls `GET /v1/cpes/search` with no `title`, or with `title=`
- **THEN** the response is 422 problem+json

#### Scenario: Title too long
- **WHEN** a client calls `searchCpes` with a `title` of 129 characters
- **THEN** the response is 422 problem+json

#### Scenario: Limit out of range
- **WHEN** a client calls `searchCpes` with `limit=0` or `limit=51`
- **THEN** the response is 422 problem+json

### Requirement: CPE lists page with cursors
`listCpeVendorProducts` and `listCpes` SHALL take `limit` (1 to 50, default 50) and `cursor`, and SHALL follow the shared paging rules: an opaque `nextCursor` absent on the last page, 422 for a cursor the operation did not return, each item exactly once over a full walk, and the latest load reflected on the next request without restarting `serve`. (FR-006, ADR-005)

#### Scenario: Cursor walk
- **GIVEN** loaded CPEs
- **WHEN** a client walks `listCpeVendorProducts`, and `listCpes` for a pair, at `limit=1` and at the default
- **THEN** each walk returns every item exactly once, in order (TEST-012)

#### Scenario: Limit above the page size
- **WHEN** a client calls `GET /v1/cpes/vendor-products?limit=51`
- **THEN** the response is 422 problem+json

#### Scenario: Foreign cursor
- **WHEN** a client passes a `nextCursor` from `listCveIds` to `listCpes`
- **THEN** the response is 422 problem+json at `query.cursor`

#### Scenario: New pair after a load
- **GIVEN** `serve` has answered `GET /v1/cpes/vendor-products` once
- **WHEN** an ingest adds CPEs for a new pair and a client walks the list again
- **THEN** the walk includes the new pair

### Requirement: Disabled CPE feeds look empty
A CPE feed disabled in configuration SHALL contribute nothing to any CPE operation, even when its CPEs remain from an earlier load. The spec files SHALL be the same whichever CPE feeds are enabled. (BR-002)

#### Scenario: Disabled feed with old rows
- **GIVEN** `vuls` was loaded and is then disabled, and `nvd` has no CPE for `golang`/`go`
- **WHEN** a client lists vendor/product pairs, lists `golang`/`go`, and searches for a `vuls` title
- **THEN** no pair, entry or match comes from `vuls` (TEST-014)

#### Scenario: All feeds disabled
- **GIVEN** every CPE feed is disabled
- **WHEN** a client calls any CPE operation
- **THEN** the lists answer an empty page and search answers no matches

#### Scenario: Contract unchanged
- **WHEN** `vulnfeed spec` runs with `sources.cpe.vuls` false and `sources.cpe.jvn` true
- **THEN** both spec files are identical to those written with the default configuration (TEST-014)

### Requirement: CPE operations before the first load
While no CPE feed has ever loaded into the `cpe` schema, `listCpeVendorProducts` and `listCpes` SHALL answer 200 with an empty page, and `searchCpes` 200 with no matches, never a 5xx. This is new behaviour. (BR-002, FR-011)

#### Scenario: Never loaded
- **GIVEN** a prepared database where `ingest cpe` has never run
- **WHEN** a client calls `GET /v1/cpes/vendor-products`, `GET /v1/cpes/golang/go` and `GET /v1/cpes/search?title=go`
- **THEN** each response is 200 with no items or matches
- **AND** `GET /v1/sources` reports every enabled CPE feed as `never-loaded`

### Requirement: CPE operations need the database
While the database cannot be reached, the three CPE operations SHALL return 503 problem+json naming no host, role or password, and `serve` SHALL keep running. Once the database answers again, they SHALL answer normally without a restart. Any other read failure SHALL be a 500 problem+json that does not reveal its cause. This is new behaviour. (NFR-005, FR-006)

#### Scenario: Database down
- **GIVEN** `serve` is running and PostgreSQL is unreachable
- **WHEN** a client calls `GET /v1/cpes/vendor-products`
- **THEN** the response is 503 problem+json
- **AND** its body contains no host name, role name or password

#### Scenario: Database back
- **GIVEN** a CPE request returned 503 because PostgreSQL was unreachable
- **WHEN** PostgreSQL answers again and a client repeats the request
- **THEN** the response is 200

### Requirement: CPE responses use the service's own types
CPE responses SHALL use only the service's own camelCase types, `CpeVendorProduct`, `CpeEntry`, `CpeMatch`, `CpeSearchResult`, `PageCpeVendorProduct` and `PageCpeEntry`, whose names are unique across the API, and SHALL expose no upstream database identifier or feed-internal field. (ADR-003, BR-001)

#### Scenario: Golden mapping
- **WHEN** fixed CPE rows are mapped to a page of pairs, a page of entries and a search result
- **THEN** the JSON matches the golden files (TEST-008)

#### Scenario: Upstream field change
- **WHEN** the upstream CPE record gains or loses a field
- **THEN** the field-coverage test fails until the field is mapped or omitted with a reason

### Requirement: CPE operations answer 503 while the database is overloaded
While PostgreSQL refuses work for lack of resources (SQLSTATE class 53, such as "too many connections") or cancels a statement at the serve role's statement timeout, `listCpeVendorProducts`, `listCpes` and `searchCpes` SHALL answer 503 problem+json naming no host, role or password, as they do while it cannot be reached, never 500. This is new behaviour. (NFR-005, NFR-007)

#### Scenario: Too many connections
- **GIVEN** `serve` is running and PostgreSQL refuses the serve role's new connections with SQLSTATE 53300
- **WHEN** a client calls `GET /v1/cpes/vendor-products` (`listCpeVendorProducts`) and the read needs a new connection
- **THEN** the response is 503 problem+json
- **AND** its body contains no host name, role name or password

#### Scenario: Statement timeout
- **GIVEN** a CPE read runs longer than the serve role's `statement_timeout` and the client is still waiting
- **WHEN** PostgreSQL cancels the statement (SQLSTATE 57014)
- **THEN** the response is 503 problem+json naming no host, role or password

### Requirement: A cancelled CPE request is not a read failure
When a client goes away before its CPE read finishes, `serve` SHALL NOT log the read as failed at ERROR and SHALL NOT report the database as unreachable; it SHALL log the cancellation at DEBUG only. A context deadline SHALL never count as an unreachable database. This is new behaviour. (NFR-007)

#### Scenario: Client disconnects
- **GIVEN** a `GET /v1/cpes/golang/go` (`listCpes`) request is waiting on a database read
- **WHEN** the client closes the connection
- **THEN** `serve` writes no ERROR log line for that request
- **AND** no log line says the cpe database cannot be reached

### Requirement: CPE reads hold a bounded number of connections
`serve` SHALL hold at most 12 PostgreSQL connections for the `cpe` source at once: at most 8 concurrent reads through the upstream driver and at most 4 for its own narrow reads. A request that finds every slot busy SHALL wait for one until its client goes away, rather than fail. This is new behaviour. (NFR-005, ADR-001)

#### Scenario: Many concurrent requests
- **GIVEN** a loaded `cpe` source
- **WHEN** 40 clients call `GET /v1/cpes/vendor-products` at the same time
- **THEN** every response is 200
- **AND** the serve role never holds more than 12 connections for the `cpe` source

### Requirement: A missing CPE table after the first load is a read failure
Whether the `cpe` source was ever loaded SHALL be decided once per list build, from its fetch metadata. Once a CPE feed has loaded, a missing `categorized_cpes` table during a read of `listCpeVendorProducts`, `listCpes` or `searchCpes` SHALL be a 500 problem+json that hides its cause, never an empty page or no matches, and the failed read SHALL not be cached. This is new behaviour. (BR-002, FR-006)

#### Scenario: Table missing after the stamp
- **GIVEN** the `cpe` schema has fetch metadata from an earlier load, but its `categorized_cpes` table does not exist
- **WHEN** a client calls `GET /v1/cpes/vendor-products` (`listCpeVendorProducts`)
- **THEN** the response is 500 problem+json, not a 200 with an empty page

#### Scenario: Not cached
- **GIVEN** a `listCpeVendorProducts` request failed because `categorized_cpes` was missing
- **WHEN** `ingest cpe` creates the table and a client repeats the request
- **THEN** the response is 200 with the pairs the enabled feeds hold

#### Scenario: Never loaded is still empty
- **GIVEN** a prepared database where `ingest cpe` has never run
- **WHEN** a client calls `GET /v1/cpes/vendor-products`
- **THEN** the response is 200 with no items and no `nextCursor`

### Requirement: An empty CPE fetch fails before writing
A CPE feed load whose fetch yields no CPE SHALL fail before anything is written, keep the feed's earlier CPEs, and be recorded `unavailable` with an error saying no CPEs were fetched. This is new behaviour: upstream deletes the feed's CPEs and inserts none (owner decision 2026-11-26, following `add-oval-module` D6). (BR-004, ADR-006, NFR-006)

#### Scenario: Empty fetch over earlier CPEs
- **GIVEN** `nvd` was loaded before
- **WHEN** a reload of `nvd` fetches no CPE
- **THEN** the `nvd` CPEs are unchanged
- **AND** its status is `unavailable` with an error saying no CPEs were fetched
- **AND** `vuls` loads and the process exits with code 3 (TEST-011, CPE case)

#### Scenario: First load with an empty fetch
- **GIVEN** `vuls` has never loaded
- **WHEN** a load of `vuls` fetches no CPE
- **THEN** its status is `unavailable` with an error saying no CPEs were fetched

### Requirement: A short CPE insert is reported
A CPE feed load whose new CPEs were committed SHALL be recorded `unavailable` with an error giving the number inserted and the number fetched when, for `nvd` or `vuls`, it stored fewer CPEs than its fetch yielded, or, for any feed, it stored none. The error SHALL NOT say the earlier CPEs were kept. The CPE operations SHALL answer from the stored CPEs on the next request. This is new behaviour. (FR-011, ADR-006, NFR-006)

#### Scenario: CPEs dropped by the insert
- **GIVEN** a `vuls` fetch that yields 3 CPEs
- **WHEN** the insert stores 2 of them and commits
- **THEN** the load is recorded `unavailable` with an error saying 2 of 3 CPEs were inserted

#### Scenario: Every CPE dropped
- **GIVEN** a `jvn` fetch that yields 2 CPEs
- **WHEN** the insert stores none of them and commits
- **THEN** the load is recorded `unavailable` with an error saying 0 of 2 CPEs were inserted
- **AND** the error does not say the earlier CPEs are still in place

#### Scenario: Complete insert
- **GIVEN** an `nvd` fetch that yields current and deprecated CPEs
- **WHEN** the insert stores every one of them
- **THEN** the load succeeds

### Requirement: CPE lists follow every committed insert
`listCpeVendorProducts`, `listCpes` and `searchCpes` SHALL reflect, on the next request, every change to the CPEs that an ingest committed, including a load that is recorded `unavailable` because a step after its insert failed. They SHALL never answer from CPEs that a committed insert has replaced. (FR-006, ADR-005, NFR-008)

#### Scenario: Insert committed, load failed
- **GIVEN** `serve` has answered `GET /v1/cpes/vendor-products` once
- **WHEN** a reload of `vuls` commits CPEs for a new pair and then fails before it records its fetch time, so the load is recorded `unavailable`
- **THEN** the next walk of `GET /v1/cpes/vendor-products` includes the new pair

#### Scenario: Successful load
- **GIVEN** `serve` has answered `GET /v1/cpes/vendor-products` once
- **WHEN** a reload of `vuls` that adds a new pair succeeds
- **THEN** the next walk of `GET /v1/cpes/vendor-products` includes the new pair

### Requirement: Pair path value limits
`listCpes` SHALL accept `vendor` and `product` of at most 255 characters each, the stored columns' width, and SHALL reject a longer value with 422 problem+json before anything is read; both spec files SHALL carry the limit. A value holding a NUL character or bytes that are not valid UTF-8 SHALL answer 200 with an empty page without reading, since no stored CPE can hold it. A pair with no CPE SHALL leave nothing cached. This is new behaviour. (FR-006, NFR-005)

#### Scenario: Value too long
- **WHEN** a client calls `GET /v1/cpes/<256 characters>/go`
- **THEN** the response is 422 problem+json naming `path.vendor`

#### Scenario: Longest accepted value
- **WHEN** a client calls `listCpes` with a `product` of exactly 255 characters
- **THEN** the response is 200

#### Scenario: Limit in the contract
- **WHEN** the spec is generated
- **THEN** the `vendor` and `product` path parameters of `listCpes` declare `maxLength: 255` in both spec files (TEST-005)

#### Scenario: NUL in a path value
- **WHEN** a client calls `GET /v1/cpes/a%00b/c`
- **THEN** the response is 200 with no items and no `nextCursor`
- **AND** no database read is made and no ERROR line is logged

#### Scenario: Invalid UTF-8 in a path value
- **WHEN** a client calls `GET /v1/cpes/golang/%FF`
- **THEN** the response is 200 with no items and no `nextCursor`
- **AND** no database read is made

#### Scenario: Unknown pairs are not cached
- **GIVEN** a loaded `cpe` schema
- **WHEN** a client lists a pair with no CPE, twice
- **THEN** both answers are empty pages
- **AND** no list is kept for that pair after either request

### Requirement: Search runs within a concurrency bound
At most 2 `searchCpes` requests SHALL rank titles at once. A request that cannot start within 2 seconds SHALL answer 503 problem+json with a `Retry-After` header, and a request whose client has gone SHALL stop ranking. This is new behaviour. (FR-006, NFR-005, `add-cpe-module` O7)

#### Scenario: Bound reached
- **GIVEN** 2 searches are ranking titles
- **WHEN** a third search cannot start within 2 seconds
- **THEN** it answers 503 problem+json with `Retry-After: 1`
- **AND** its body says the search is busy, naming no host, role or password

#### Scenario: Slot frees in time
- **GIVEN** 2 searches are ranking titles
- **WHEN** a third search arrives and one of the two finishes within 2 seconds
- **THEN** the third search answers 200

#### Scenario: Client goes away
- **GIVEN** a search is ranking titles
- **WHEN** its client disconnects
- **THEN** the ranking stops before scanning every title, and its slot is freed

#### Scenario: Contract unchanged
- **WHEN** the spec is generated
- **THEN** `searchCpes` declares the same responses as before: 422, 500 and 503
