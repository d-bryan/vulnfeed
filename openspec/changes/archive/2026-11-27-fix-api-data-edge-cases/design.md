# Design

## Context

See `proposal.md` (Why) and the review findings it cites (CR-015, CR-016, CR-031, CR-034, CR-036, CR-037 in `docs/reviews/2026-11-26-full-code-review.md`). The code is `master` `d215b2c`, after `lift-shared-module-code`. That change moved the list cache that the review's CR-034 line numbers point at into `internal/cache`. Upstream code was read in the module cache at the pinned versions: go-cve-dictionary v0.16.2, go-cpe-dictionary v0.10.0, windows-vuln-feed `v0.0.0-20261125090156-eaf98924d2a7`.

**CVE IDs in lists (CR-015, CR-031)**
- `internal/cveid` holds the API's form `^CVE-\d{4}-\d{4,}$` (`cveid.go:16`), `Valid` and `Compare`. Cursors use it: `cveOrder.Valid` is `cveid.Valid` (`internal/source/cve/order.go:11-15`).
- The lists filter more loosely, with `strings.HasPrefix(id, "CVE-")`: `enabledIDs` at `ids.go:120` and `cpeRowIDs` at `cpe_rows.go:186`. A stored `CVE-2024-123` would be listed. A page ending on it returns a `nextCursor` that `api.Paginate` refuses with 422 (`internal/api/page.go:68-72`), so the walk stops.
- `advisoryList` (`advisories.go:36-45`) copies upstream's map with no filter. Upstream behaves differently per feed:
  - **Cisco:** go-cve's fetcher stores the advisory ID as `CveID` when the advisory names no CVE (`fetcher/cisco/cisco.go:163-165`).
  - **Palo Alto:** it stores `adv.CVEMetadata.CVEID`, which is `PAN-SA-…` for such advisories (`fetcher/paloalto/paloalto.go:248`; upstream's own test expects `PAN-SA-2015-0005` at `paloalto_test.go:319`).
  - **Fortinet:** the converter skips a vulnerability with no CVE (`fetcher/fortinet/fortinet.go:68-70`), so an advisory with none has no row.
  - **EUVD:** `GetAdvisoriesEuvd` keeps only `CVE-` aliases (`db/rdb.go:855-873`), so an EUVD record with none is not in the map.
  - `GetAdvisoriesCisco` and `GetAdvisoriesPaloalto` return every `cve_id` as stored (`db/rdb.go:1373-1385`, `1468-1479`).
- `speed-up-cpe-matching` D7 counted 267 of 7,132 Cisco rows and 111 of 601 Palo Alto rows holding an advisory ID. It changed the CPE lists only.
- The integration test `TestFeedIDReadsMatchUpstream` (`list_integration_test.go:110`) holds `enabledIDs` equal to upstream's `GetCveIDs`, which filters only EUVD aliases (`db/rdb.go:491-551`). It passes today because the fixtures hold no non-CVE ID outside EUVD.

**Source status (CR-016)**
- Only `ingest` creates `meta` and `meta.source_status` (`internal/db/prepare.go`).
- `status.List` (`internal/status/store.go:73-89`) passes every error up. The handler (`endpoint.go:63-71`) answers every error with 503 "the database cannot be read". It has no logger, so the cause is lost.
- On PostgreSQL 18, the version compose pins (`deploy/compose.yaml:16`), a `SELECT` from `meta.source_status` fails with SQLSTATE 42P01 both when the table is missing and when the schema is missing. `parserOpenTable` opens the relation with `missing_ok` and raises `ERRCODE_UNDEFINED_TABLE` for a schema-qualified name (`src/backend/parser/parse_relation.c`, `REL_18_STABLE`, read 2026-11-26). `db.IsUndefinedTable` (`internal/db/pgerr.go`) matches 42P01, and every source module already reads it as "never loaded".
- `statusEndpoint` (`cmd/vulnfeed/modules.go:110-126`) builds the endpoint. `serve` passes it the read-only pool (`serve.go:111`).

**CPE cache stamp (CR-034)**
- `internal/cache.Lists` is shared by `cve` and `cpe` (`lift-shared-module-code` D4). Its stamp is one `time.Time`, `fetch_meta.LastFetchedAt` (`internal/cache/lists.go:17-19`). `lookup` resets every entry when the stamp differs from the entries' stamp in either direction (`lists.go:94-102`). So a request that read the stamp before a load, and reaches `lookup` after a newer build, wipes that build and sets the cache back to the old stamp. Then the next request resets it again. `keep` already refuses to store a build whose stamp the cache has moved past (`lists.go:113-118`; `TestListsOlderStampNotKept`).
- `cpe` `loadWith` (`internal/source/cpe/load.go:194-209`) runs: `maxCpeID`, the step (upstream's `InsertCpes`, one transaction that deletes the feed's rows and inserts the new ones), `checkCommitted`, and only then `LastFetchedAt = now` and `UpsertFetchMeta`. When the insert commits but the check, or the metadata write, then fails, the CPEs are new while the stamp is old. The cache keeps answering from the replaced CPEs until the next successful load.
- `categorized_cpes.id` is `int64` named `ID` (go-cpe `models/models.go:57`). With GORM's default it is the auto-increment primary key, so new rows take sequence values above every earlier one. `checkCommitted` already relies on this. `MAX(id)` is a primary-key index lookup.

**MSRC (CR-036, CR-037)**
- **The skip.** `Load` (`internal/source/msrc/load.go:30-77`) migrates, resolves the ref, and returns early when `load_meta.commit_sha` equals the resolved SHA (`load.go:49-56`; `add-msrc-module` O8, D6).
  - `load_meta` holds only `commit_sha` and `loaded_at` (`migrate.go:31-35`; schema version 1 is the latest, `migrate.go:21-39`).
  - Each record is stored as `json.Marshal` of upstream's decoded `model.Vulnerability` (`load.go:151`). So a windows-vuln-feed bump that adds a field changes what a load would store, yet the skip keeps the old rows.
  - The code pin is available as `upstreamVersion()` (`version.go:18-20`, through `internal/buildinfo.ModuleVersion`). It returns `buildinfo.Unknown` without build info (`internal/buildinfo/buildinfo.go:12`).
- **`kbIds` order.** windows-vuln-feed's publisher sorts each entry's successors with `slices.Sort` on `[]string` (`pkg/cmd/root.go:76`, `golang.org/x/exp/slices`). That is byte order: `"5034441"` sorts before `"890830"`.
  - Its builder collects successors by DFS from each direct successor (`pkg/supercedence/builder/builder.go:65-87`). A cycle back to the start KB puts the KB in its own list.
  - We store the list as published (`load.go:176`) and map it unchanged (`map.go:64-68`), but document it "in ascending order" (`dto.go:74`; `04-DOMAIN-MODEL.md:60`; `06-ARCHITECTURE.md:119`).
  - The decoder checks that each successor is non-empty, not that it is digits (`decode.go:109-116`).

**OpenAPI**
- `info.version` is `0.1.0` and "stays 0.1.0 until the v0.1.0 tag" (`internal/api/api.go:21-24`, `add-service-foundation` D6). No change since then has bumped it, including those that added operations.

## Goals / Non-Goals

**Goals:**
- Every ID a CVE list returns is a valid cursor key. No advisory's own ID appears as a CVE.
- `/v1/sources` works on a fresh deployment and logs the failures it reports.
- The CPE caches follow the database's committed state. No request with an older stamp can roll a cache back.
- An MSRC load skips only when nothing that shapes the stored rows has changed.
- `kbIds` matches its documentation and never names the requested KB.

**Non-Goals:**
- The CVE cache's own stamp gap (a CVE load that commits and then fails before upstream writes `LastFetchedAt`). The review did not report it, and the CVE load path is upstream's (`guard-empty-loads` and `harden-ingest-runs` touch it). The shared forward-only rule (D4) does apply to `cve`.
- Cancelled-request logging in the source modules (CR-033), and "never migrated" decided from the stamp (CR-032). Both belong to `bound-serve-database-access`.
- Empty loads and the CPE row-count check (CR-002, CR-035; `guard-empty-loads`).
- Merging data across sources (OOS-003, BR-001), and any upstream change (none sought).

## Decisions

### Owner decisions

The proposal raised three decisions to settle here (CR-015, CR-036, CR-037). This design adds a fourth (CR-034's mechanism), because both options change an accepted ADR's text or leave the proposal's promise partly unmet. The owner decided all four on 2026-11-26, each as recommended, and confirmed that `info.version` stays `0.1.0`. The specs and the decisions below follow these answers.

- **O1. CVE-less advisories in `listCveAdvisories` (CR-015). Decided 2026-11-26: (a) drop them.**
  - (a) Leave out an advisory with no CVE ID left after D1's filter. All four feeds then behave alike, because upstream's EUVD read (`db/rdb.go:855-873`) and Fortinet converter (`fortinet.go:68-70`) already leave such advisories out. The operation exists to map advisories to CVEs (FR-005, "advisory-to-CVE mappings"). About 267 Cisco and 111 Palo Alto advisories disappear from the lists, and nothing else about them is lost: `getCve` never served them (422).
  - (b) List them with `cveIds: []`. This keeps a complete catalogue for Cisco and Palo Alto only, since EUVD and Fortinet cannot list theirs, and clients must handle empty mappings. The OVAL module does this for goval's advisories (`internal/source/oval/order.go:22-24`), but goval stores no fake CVE IDs, and modules share no rules on this.
- **O2. The MSRC skip rule (CR-036; amends `add-msrc-module` O8). Decided 2026-11-26: (a) extend it to the code pin and the schema version (migration 2).**
  - (a) Record the windows-vuln-feed code pin and the MSRC schema version with the commit, and skip only when all three match (D5). A bump reloads once. An unchanged run stays at the measured 0.2 s with no download (NFR-003, `add-msrc-module` `measurements.md`).
  - (b) Keep O8 as built, and document that a bump needs a new commit or a manual `DELETE FROM msrc.load_meta`. There is no flag for it, and with `ref` pinned to a SHA, the stored records never gain a new field (CR-036's failure scenario).
  - (c) Drop the skip and always reload: 3.1 s, 80 MB, two downloads per run. This reverses O8 outright, for a saving of 2.9 s per run.
- **O3. `kbIds` order (CR-037). Decided 2026-11-26: (a) sort numerically in the mapper.**
  - (a) Sort at read time in the mapper: digit strings by length, then by text, so no size overflows; any non-digit ID after them, in byte order. This is the shape of `cveid.Compare` (`lift-shared-module-code` O2). It makes the existing documentation ("ascending", `04:60`, `06:119`, `dto.go:74`) true for the KB numbers it describes. It needs no reload and no stored-data change. Only the order inside the array changes.
  - (b) Keep upstream's byte order and reword the description to "in the publisher's order (byte order of the digit strings)". This needs no code change, but `04` and `06` must be reworded, and clients must sort KB numbers themselves.
  - Either way, the KB itself is removed from its own list (D6). The proposal states that rule, so it is not part of this decision.
- **O4. How the CPE stamp follows every committed insert (CR-034). Decided 2026-11-26: (a) add `MAX(id)` to the stamp; the ADR-005 and ADR-001 text is amended through `sync-docs-fix-api-data-edge-cases`.**
  - (a) The CPE stamp becomes `(LastFetchedAt, MAX(categorized_cpes.id))`, read by `serve` as the read-only role (D4). Every insert that commits rows takes new sequence IDs, so the stamp changes at the insert's own commit. That covers a failed check, a failed metadata write and a crash in between. The cost is one primary-key index read per CPE list request. ADR-005's cache text ("dropped when `cpe.fetch_meta.LastFetchedAt` changes", ADR-005 lines 29 and 37) and ADR-001's "CPE operations" coupling (`categorized_cpes` read by `serve`) are **amended**, not superseded: the ADR's decision, a stamp-scoped cache of sorted sets, stands. That follows the precedent of the earlier ADR-005 amendments (`add-cpe-module` O1, `add-oval-module` O9 and O10).
  - (b) `ingest` writes `LastFetchedAt` right after the insert returns, before the commit check. No `serve` change and no ADR text change. But a crash, or a failed metadata write, between the insert's commit and that write still leaves the cache on replaced CPEs. An uncommitted insert also drops the cache for nothing. Under (b), the `cpe-source` scenario "Insert committed, load failed" would be narrowed to a failed commit check.

Settled by the design, a convention or the proposal, so not raised:
- **`info.version` stays `0.1.0`** (D7). The proposal suggested a patch bump. The convention in `internal/api/api.go:21-23` (`add-service-foundation` D6) keeps 0.1.0 until the v0.1.0 tag, and every earlier contract change followed it. The change is description text only, not breaking.
- **A KB entry whose only successor is the KB itself answers 404** (D6). `add-msrc-module` O4 chose 404 over "200 with empty `kbIds`" for a KB that nothing supersedes.
- **The forward-only cache rule lives in the shared `internal/cache`**, so `cve` gets it too (D4). `lift-shared-module-code` D4 made the cache one type for both modules.

### D1. One CVE ID rule for every CVE list (CR-031, CR-015)

- `enabledIDs` (`ids.go:120`), `cpeRowIDs` (`cpe_rows.go:186`) and `advisoryList` keep an ID only when `cveid.Valid(id)` holds. That is the same function the cursors use, so a listed ID is always a valid cursor key.
- **`TestFeedIDReadsMatchUpstream`** keeps comparing with upstream's `GetCveIDs`, but filters upstream's set with `cveid.Valid` first. Its fixtures gain a malformed ID (`CVE-2024-123` in `nvds`) and a Cisco advisory ID, so the documented deviation is exercised. A bump that renames a table still fails it. The ADR-001 coupling text ("the eight columns go-cve's `GetCveIDs` reads") is unchanged.
- **Module and role:** `cve`, `serve`, read-only role. No new read: the filter runs on rows already read.
- **Alternatives:**
  - Loosen `cveOrder.Valid` to accept any `CVE-` prefix. Cursors would then carry IDs that `getCve` refuses (spec `cve-source`, "CVE ID format").
  - Filter in SQL. That puts a regex dialect in the query, and the Go rule is the one the API enforces.

### D2. Advisory `cveIds` (CR-015, O1)

- `advisoryList` filters each advisory's IDs with `cveid.Valid`, sorts with `cveid.Sort` and compacts, as today. Under O1 (a), it then skips an advisory whose list is empty. The filter runs once, when the list is built for the cache, so pages and cursors are unaffected: `advisoryOrder` keys on `advisoryId`.
- **Module and role:** `cve`, `serve`, read-only role. The upstream reads are unchanged: `GetAdvisoriesEuvd`, `GetAdvisoriesFortinet`, `GetAdvisoriesPaloalto` and `GetAdvisoriesCisco` (go-cve v0.16.2 `db/rdb.go`).
- **Alternatives:** filter at read time per page. That breaks fixed page sizes and repeats work the cache exists to save.

### D3. `/v1/sources` before the first ingest, and its logging (CR-016)

- `status.List` returns `nil, nil` when `db.IsUndefinedTable(err)`. The endpoint then derives every item `never-loaded`, or `disabled`, as for any item with no record (`list`, `endpoint.go:83-109`; `Derive`). This is the rule every source module already follows for its own tables.
- `status.Endpoint` gains a `Logger *slog.Logger`. For any other `List` error, the handler logs at ERROR, with the error, and still answers the same 503 body.
  - pgx messages name host and user, never a password (`internal/db/lazy.go:134`). That is the policy the source modules' logs follow, and the body still names nothing.
  - A request whose context is cancelled is logged at DEBUG, not ERROR. That is the direction `bound-serve-database-access` sets for the modules (CR-033).
  - A nil logger discards, as in `spec`.
- `cmd/vulnfeed` passes `serve`'s logger into `statusEndpoint`.
- **Module and role:** `internal/status`, `serve`, read-only role. `ingest` is unaffected: it runs `Prepare` before any status write.
- **Alternatives:**
  - Create `meta.source_status` from `serve`. That breaks "Only ingest writes" (NFR-008, spec `ingest-runs`) and the read-only role.
  - Map the error in the handler instead of `List`. That leaves `List`'s other callers (tests) with a different notion of "no records".

### D4. The CPE stamp and a cache that only moves forward (CR-034, O4)

- **The stamp type (`internal/cache`).** `StampFunc` returns a `cache.Stamp{At time.Time; Seq int64}` instead of a bare `time.Time`.
  - Two stamps are equal when `At.Equal` and `Seq` match. The singleflight key adds `Seq`.
  - `cve` passes `Seq: 0` (`cve/lists.go:33-46`), so its behaviour is unchanged apart from the next point.
- **Forward only (`internal/cache`).** The cache keeps a short list of the stamps it has replaced (the last 8).
  - A request whose stamp is one of them is answered from the current entry when there is one. Otherwise it builds without keeping, and `keep` already refuses. It never resets the cache.
  - Any stamp not seen before resets it, as today.
  - "Older" means "already replaced", not "smaller", so a clock that steps back on the ingest host cannot freeze the cache. Neither can a `MAX(id)` that falls after a feed is emptied.
  - The answer from the current entry is at least as new as the one the request would have built, since both come after the load that replaced its stamp.
- **The CPE stamp (O4 (a)).**
  - `cpe` `listStamp` (`cpe/lists.go:37-50`) reads `GetFetchMeta` through the linknamed driver, as today. Then, through the read-only pool, it reads `SELECT COALESCE(MAX(id), 0) FROM categorized_cpes`, named from `tableNames()` (`table.go:21-52`; `TestCpeTableName`).
  - A 42P01 on the `GetFetchMeta` read means not migrated, as today. A 42P01 on the `MAX(id)` read is a read failure, not never-loaded (apply note 6): the fetch metadata read just before it already said a feed loaded (`bound-serve-database-access` D7, CR-032).
  - Every committed insert with rows raises `MAX(id)` at its own commit, under READ COMMITTED. A request that sees the new CPEs therefore also sees a new stamp.
- **Module and role:** `cpe` and `cve` (shared cache), `serve`, read-only role. Upstream functions: go-cpe v0.10.0 `db.DB.GetFetchMeta` (via the linknamed driver), unchanged.
- **Alternatives:**
  - O4 (b), above.
  - Compare stamps by value (`At`, then `Seq`). That is clock-dependent, and it breaks when `MAX(id)` falls.
  - A per-request bypass with no memory of replaced stamps. That does not stop the reset.

### D5. MSRC skip rule (CR-036, O2)

- **Migration 2** adds `load_meta.code_version text NOT NULL DEFAULT ''` and `load_meta.schema_version int NOT NULL DEFAULT 0`. A row written before this change gets the defaults, so it matches nothing and the next run reloads once.
- **`replace`** writes the commit, `upstreamVersion()` and `latestVersion()` in its existing transaction (`load.go:126-129`).
- **`Load`** skips only when the stored commit, code version and schema version all equal the resolved SHA, `upstreamVersion()` and `latestVersion()`. A code version of `buildinfo.Unknown` never matches, so a binary without build info always reloads.
- `Source` takes the code version from a field that defaults to `upstreamVersion`, so integration tests can simulate a bump.
- `/v1/sources` still records the data commit (`LoadedVersion`, O6). Nothing in `serve` changes: `serve` never reads `load_meta`.
- **Module and role:** `msrc`, `ingest`, migrating role. No upstream function is called; the module imports only windows-vuln-feed's model packages.
- **Our own code.** A change to what `Load` stores, beyond the upstream model, must come with a new migration step (it may be a no-op step), so the recorded schema version changes. `migrate.go`'s comment says so.
- **Alternatives:**
  - O2 (b) and (c), above.
  - Hash the binary. Every unrelated release would then reload.

### D6. `kbIds`: numeric order, never the KB itself (CR-037, O3)

- `mapSupersedence` removes `kbID` from the successors and, under O3 (a), sorts them with a digit-string comparator: digits only, by length, then by text; anything else after, in byte order.
- `Store.Supersedence` answers not-found when nothing is left. The handler then gives the existing 404, "no supersedence recorded" (`api.go:88-90`).
- The stored rows stay as published (`add-msrc-module` D4). This is read-time work over one row, so it needs no reload, and it interacts with neither O2 nor the skip.
- **Module and role:** `msrc`, `serve`, read-only role.
- **Alternatives:**
  - Sort at load time. That needs a reload, and it changes stored data that D4 keeps as upstream wrote it.
  - Parse the IDs as integers. That needs an overflow rule for no benefit, since the decoder does not guarantee digits.

### D7. OpenAPI output

- **Descriptions change; no schema changes:**
  - `AdvisoryCves.cveIds`: "The CVE IDs the advisory covers, each once, in numeric order. An advisory that names no CVE is not listed." (wording per O1).
  - `listCveAdvisories`: adds that advisories without a CVE are left out (O1 (a)).
  - `listCveIds`: adds "Only IDs of the form CVE-YYYY-NNNN… are listed".
  - `KbSupersededBy.kbIds`: "… in ascending numeric order; never the KB itself" (wording per O3).
- `api/openapi.yaml` and `api/openapi-3.0.yaml` are regenerated with `go run ./cmd/vulnfeed spec` and committed.
- **`info.version`** stays `0.1.0` (Owner decisions, settled list).
- **The SDKs:** description text and array order only. No SDK type changes.

### ADR and invariant check

- **ADR-001:** no new linkname. Under O4 (a), `serve`'s reads of `categorized_cpes` gain `MAX(id)`, named from the model (an amended coupling bullet). Upstream's GORM structs stay in their modules.
- **ADR-003:** the DTO field names are unchanged. The filtering and sorting happen in our mappers.
- **ADR-004:** a 3.0.3 output, regenerated.
- **ADR-005:** cursors, page sizes and stamp-scoped caches are unchanged. Under O4 (a), the CPE stamp text is amended.
- **ADR-006:** no deletes. A dropped advisory is not served, but its rows stay.
- **ADR-008:** untouched.
- **Invariants:**
  - `serve` still only reads, and calls only `OpenDB`.
  - Only `ingest` writes (the MSRC migration and `load_meta`).
  - Modules import no other module, and `internal/cache` and `internal/status` import no module.
  - Every operation keeps its `OperationID` and `Tags`.

### Sources

- The file:line references above, at `d215b2c`.
- go-cve-dictionary v0.16.2, go-cpe-dictionary v0.10.0 and windows-vuln-feed `v0.0.0-20261125090156-eaf98924d2a7`, read in `$(go env GOMODCACHE)`.
- PostgreSQL `REL_18_STABLE` and `REL_17_STABLE`, `src/backend/parser/parse_relation.c` (`parserOpenTable`), read through the GitHub API on 2026-11-26.
- The compose image tag `postgres:18.7-trixie` (`deploy/compose.yaml:16`).

## Risks / Trade-offs

- **[Shared files with sibling changes planned in parallel]:**
  - `internal/source/cve/{ids.go,cpe_rows.go}` and the cache stamp: `bound-serve-database-access` (CR-032 decides "never migrated" from the stamp);
  - `internal/source/cpe/load.go`: `guard-empty-loads` (CR-002, CR-035);
  - `internal/source/cpe/lists.go`: `harden-serve-http` (CR-017);
  - `internal/status/store.go` and the `source-status` spec: `harden-ingest-runs` (CR-054). Different requirement blocks.

  → Whichever lands second rebases. The `cache.Stamp` type is the likeliest conflict. It is a small, mechanical change, and each change keeps its own tests.
- **[A CPE insert that commits zero rows (an empty fetch) does not raise `MAX(id)`.]** → Its `LastFetchedAt` write still changes the stamp when the load succeeds. `guard-empty-loads` makes empty CPE loads fail before any write.
- **[O4 (a) adds one index read to every CPE list request.]** → It is a backward scan of the primary key, one row. The stamp read already costs one round trip.
- **[Removing up to about 378 advisories from Cisco and Palo Alto lists (O1 (a)) is visible to clients that walked them.]** → Pre-release (0.1.0, never pushed). The spec and description state it.
- **[A real MSRC successor ID that is not digits would sort last.]** → No such ID is known. The real data's successor IDs were not scanned for it (UNVERIFIED). The rule is total either way.
- **[Upgrade reloads MSRC once (O2 (a)).]** → 3.1 s, intended.

## Migration Plan

- **MSRC:** migration 2 runs on the next `ingest msrc`, and that run reloads once (D5). `serve` needs nothing, and it never reads `load_meta`.
- **Everything else** is code only.
- **Rollback:** revert the commits. A binary at schema version 1 refuses a database at version 2 ("use a newer vulnfeed", `migrate.go:58-61`), so rolling MSRC back also needs the `msrc` tables dropped and a fresh `ingest msrc`. `06-ARCHITECTURE.md` ("MSRC migrations") gives no rollback for a migration, so this is the first one the docs will need to state.

## Doc updates for `sync-docs-fix-api-data-edge-cases`

These are for the follow-up only. This change does not edit `docs/`.
- **`02-REQUIREMENTS.md`:**
  - FR-003: listed IDs are CVE IDs only.
  - FR-005: `cveIds` CVE IDs only, and CVE-less advisories left out (per O1).
  - FR-009: `kbIds` order (per O3), and the skip rule (per O2).
  - FR-011: `/v1/sources` before the first ingest.
- **`04-DOMAIN-MODEL.md`:**
  - `AdvisoryCves` (line 54): CVE IDs only, per O1.
  - `KbSupersedence` (line 60): "ascending numeric order; never the KB itself" (or the O3 (b) wording).
- **`06-ARCHITECTURE.md`:**
  - `listCveIds` (line 93): CVE IDs only, by the full pattern.
  - `listCveAdvisories` (line 96): per O1.
  - `getKbSupersedence` (line 119): per O3.
  - "MSRC migrations" (line 285): version 2 and the skip rule.
  - `internal/status` row (line 25): no table means never loaded; errors logged.
  - `internal/cache` row: forward-only stamps.
- **`adr/ADR-005-cursor-pagination.md`** (O4 (a)): the CPE stamp is `LastFetchedAt` plus `MAX(categorized_cpes.id)`, and a replaced stamp never resets a cache. Add the amendment to the Status line.
- **`adr/ADR-001-embed-upstream-libraries.md`** (O4 (a)): the "CPE operations" bullet gains the `MAX(id)` stamp read.
- **`08-IMPLEMENTATION-ROADMAP.md`:** the phase 3 note "an unchanged commit is not reloaded (O8)" gains "with the same code pin and schema version" (O2).
- **`09-VALIDATION-PLAN.md`:** TEST-012 notes the CVE lists' full-pattern filter (the walk tests gain malformed IDs). TEST-008's MSRC note is unchanged.
- **`CLAUDE.md`** is not in `docs/`, so this change updates it in its tasks: the `cpe` reads (O4 (a)) and the MSRC bump note (O2).

## Open Questions

- No Q ID is touched. Q-008, the `stale` trigger, is unaffected: the MSRC skip still records the same commit.
- O1 to O4 were decided by the owner on 2026-11-26 (Owner decisions). No new question.

## Apply notes

Recorded while applying. The planning above is unchanged except the one correction in D4 (note 6).

1. **Worktree.** `EnterWorktree` refused the session (it started at the repository root, not inside a worktree), so all work ran in `.claude/worktrees/fix-api-data-edge-cases` through absolute paths. No other worktree or the main checkout was touched.
2. **Baseline (1.1).** `make check` passed in about 25 s. `make test-integration` passed, per package: `cmd/vulnfeed` 91.2 s, `internal/db` 25.5, `ingest` 44.5, `ingesttest` 4.3, `source/cpe` 44.9, `source/cve` 63.5, `source/msrc` 58.3, `source/oval` 57.5, `status` 11.6, the rest 1 to 3 s.
3. **CVE lists (2.1, 2.2).** `loadEveryFeed` gained `CVE-2024-123` in `cve.nvds`, shared by every test that uses it. `TestFeedIDReadsMatchUpstream` filters upstream's set with `cveid.Valid` and fails if the fixtures hold nothing to filter. The new test is `TestListIDsLeavesOutMalformedIDs`. For the CPE lists the existing `TestCpeListsKeepOnlyCveIDs` (which already held the advisory-ID rows from `speed-up-cpe-matching` D7) gained an NVD row `CVE-2024-123`, instead of a new test.
4. **Advisories (3.1).** The malformed-ID and own-ID cases are a new `TestAdvisoryListKeepsCveIDsOnly`, not extra cases in `TestAdvisoryList`, which stays as it was. The Cisco row with `cve_id` equal to its `advisory_id` is inserted inside `TestListAdvisoriesOnFixtures`, not in `loadEveryFeed`, so the other tests keep their fixtures. `advisoryList` also drops an advisory whose upstream list is empty, which the spec's "no CVE ID in the CVE ID format" covers.
5. **`/v1/sources` (4.1, 4.2).** The integration tests "Fresh deployment" and "Read refused" are in `cmd/vulnfeed/sources_integration_test.go`, where serve's handler and logger are built, not in `internal/status`. `TestListBeforeFirstIngest` in `internal/status` proves 42P01 for both a missing schema and a missing table on PostgreSQL 18. A cancelled request still answers 503 (the spec's body, unchanged) and is logged at DEBUG; the source modules answer 499 for it through `api.ReadError`, which this change did not extend to `/v1/sources`.
6. **CPE stamp (6.1), a correction to D4.** A 42P01 on the `MAX(id)` read is a read failure, not never-loaded, because master's `TestListMissingTableAfterLoad` (`bound-serve-database-access` D7, CR-032) holds that a missing `categorized_cpes` beside existing fetch metadata is a 500. Never-loaded is decided by the `GetFetchMeta` read alone. The tests are `TestListsFollowCommittedInsertOfFailedLoad` (also checks `ListEntries` and `Search`) and `TestListsFollowSuccessfulLoad` (`ListPairs`), in `internal/source/cpe/stamp_integration_test.go`. `TestListsFollowSuccessfulLoad` does not repeat the `ListEntries` and `Search` checks.
7. **Cache (5.1, 5.2).** `cache.Lists` has a `seen` flag and the replaced stamps in `old` (last 8, `replacedMax`). Extra tests: `TestListsUnseenEarlierStampResets` (an earlier `At` and a falling `Seq` both reset) and `TestListsRemembersEightReplacedStamps` (the ninth-oldest is forgotten). The fakes in `cve` and `cpe` `lists_test.go` return `cache.Stamp{At: ...}`.
8. **MSRC (7.1, 7.2, 8.1).** `Source.codeVersion` is set by the unexported option `withCodeVersion`. `loadedCommit` became `readLoadMeta`, returning a `loadMeta{commit, codeVersion, schemaVersion}`. `TestMigrateNewerSchemaFails` now inserts `latestVersion()+1` and checks the exact message. `mapSupersedence` also lists each KB once, and always returns a non-nil list; `Store.Supersedence` answers not-found when it is empty. `TestGoldenKbSupersedence` is unchanged.
9. **OpenAPI (9.1).** Only description text changed, in `api/openapi.yaml` and `api/openapi-3.0.yaml`; a second `spec` run leaves no diff. The doc tags of `AdvisoryCves.cveIds` and `KbSupersededBy.kbIds` changed in commits 3.1 and 8.1, so `api/` was stale at those two commits and `make check` would have failed there. It passes from 9.1 on.
10. **Final checks (10.1).** `make check` and `make test-integration` pass, lint reports 0 issues, and `openspec validate fix-api-data-edge-cases --strict` passes. `openspec validate --all --strict` fails for five other changes (`fix-oval-read-consistency`, `guard-empty-loads`, `harden-deployment-config`, `harden-ingest-fetch`, `harden-serve-http`): they have no spec deltas yet, as planned, and are not touched here.
11. **Doc updates (10.2).** The list under "Doc updates for `sync-docs-fix-api-data-edge-cases`" stands, with one addition: ADR-005's CPE stamp text and `06-ARCHITECTURE.md`'s `internal/cache` row should say that a missing CPE table beside existing fetch metadata is a read failure (note 6). `docs/` has no diff on this branch.
