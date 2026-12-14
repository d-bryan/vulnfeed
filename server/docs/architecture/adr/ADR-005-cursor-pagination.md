# ADR-005: Cursor pagination over cached sorted sets

- Status: Accepted (page sizes 2026-11-24; mechanism signed off by the owner 2026-11-25, `add-cursor-pagination` O1; CPE matching amended 2026-11-25, `speed-up-cpe-matching` O1; CPE module reads amended 2026-11-26, `add-cpe-module` O1; OVAL amended 2026-11-26, `add-oval-module` O9, O10; CPE stamp amended 2026-11-27, `fix-api-data-edge-cases` O4; OVAL reads amended 2026-11-27, `fix-oval-read-consistency` O1; stamps, masking and reads amended 2026-12-10, ADR-009: every list now reads this service's own SQLite generations)
- Date: 2026-11-24
- Requirement IDs: FR-003, FR-004, FR-005, FR-006, FR-007, FR-008, NFR-003
- Supersedes: none

## Context

Page sizes of 25 to 50, depending on payload size, were requested [explicit]. The upstream `db.DB` interfaces return complete sets: all CVE IDs, whole advisory maps, all vendor/product pairs [explicit, from code]. There is one user and no SLA.

## Decision drivers

- Pages that stay stable across a re-ingest.
- No dependency on upstream table layouts.
- A simple cursor for the SDKs.

## Options considered

1. Sort each set once per source, cache it in memory, and use a keyset cursor over it.
2. Offset pagination.
3. Query the upstream tables directly with keyset SQL.

## Decision and rationale

Option 1:
- **Requests and responses:** requests take `limit` and `cursor`; responses return `{ "items": [...], "nextCursor": "..." }`. The generic `Page[T]` is named `Page<T>` in the spec, for example `PageCveDetail` (TEST-002). `nextCursor` is absent on the last page. `items` is required but may be `null`, because arrays stay nullable (ADR-004).
- **Cursor:** the last sort key, base64url-encoded without padding. The next page starts at the first item whose key sorts strictly after it, so a cursor still resumes when its own key is gone. A cursor that does not decode to a valid key is 422.
- **Cache:** each sorted set is built on its first request and shared by concurrent first requests (singleflight). Every paged request takes the cache's stamp; when it changes, the whole cache is dropped. Nothing refreshes on a timer. Per-CPE lists are kept in an LRU of 128 and hold IDs only. Built as `internal/source/cve/lists.go` (`add-cursor-pagination` D1); since amended 2026-11-26 (`lift-shared-module-code` D4), the cache type is the shared `internal/cache.Lists`, and `internal/source/cve/lists.go` configures it. *Amended 2026-11-27 (`fix-api-data-edge-cases` D4, O4):* a stamp is `internal/cache.Stamp`, a time plus a sequence number, and a stamp the cache has already replaced never resets it (the last 8 are remembered), so a request that read its stamp before a load cannot roll a newer build back. *Amended 2026-12-10 (ADR-009):* the stamp is the view's generation tuple: the generation file of each enabled, published feed the list reads (`cache.Stamp.Gen`), with each feed's install number (`Stamp.Order`, `store.Handle.Installed`). The caller passes it to `GetAt`, and `cache.OlderByOrder` places an unseen tuple behind the cache's, or one it cannot order, so that tuple is built for its caller alone, never kept, and never resets the cache (`TestListsIgnoreIntermediateView`). A published generation never changes, so a stamp cannot lag a load. Until then the stamp was `fetch_meta.LastFetchedAt`, read on every paged request; `Stamp.At` and `Seq` remain in the type, unused.
- **Masking (BR-002):** the CVE ID set excludes IDs whose only records are in disabled feeds. The `cve` module reads the `record` keys of each enabled feed's own file; a disabled feed's file is never opened (`TestStoreDisabledFeedNotRead`; *amended 2026-12-10*, ADR-009). Until then, since upstream's `GetCveIDs` returns one unmasked union, it read each enabled feed's CVE-ID column of upstream's tables itself, the eight columns `GetCveIDs` reads (`add-cursor-pagination` O2, D3).
- **CPE lists** (amended 2026-11-25, `speed-up-cpe-matching` O1, D2, D3, D7):
  - **Reads:** a CPE list is matched from the CPE rows with the requested part, vendor and product, in the `cpe_row` table of each enabled CPE-bearing feed's file, six feeds in all (*amended 2026-12-10*, ADR-009; until then the six CPE-bearing upstream tables).
  - **Decision per CVE:** verified feeds (NVD, Fortinet, Palo Alto, Cisco) decide first. VulnCheck and JVN rows count only where the CVE has no verified row. Each row is decided with upstream's `match` and `isSamePartVendorProduct`, ported and held to upstream by `TestPortMatchesUpstream` and `TestMatchGrid` (*amended 2026-12-10*, ADR-009; until then called through go:linkname).
  - **IDs:** only `CVE-` IDs are kept, because upstream's Palo Alto and Cisco tables hold an advisory's own ID where it has no CVE (since 2026-11-27 the full pattern `^CVE-\d{4}-\d{4,}$`, as for every CVE list; `fix-api-data-edge-cases` D1).
  - **Unchanged:** the result is a sorted set like the others, cached, invalidated and paged as above.
- **CPE module lists** (amended 2026-11-26, `add-cpe-module` O1, D5, D6): `listCpeVendorProducts` and `listCpes` page the same way over the `cpe` module's own cache (`internal/source/cpe/lists.go`; since amended 2026-11-26, `lift-shared-module-code` D4, its own instance of the shared `internal/cache.Lists`):
  - **Entries:** the pair set as a fixed entry, and per-pair CPE lists in an LRU of 128. The cache is dropped when its stamp changes. *Amended 2026-11-27 (`fix-api-data-edge-cases` O4, D4):* the stamp is `LastFetchedAt` plus `MAX(categorized_cpes.id)`, which `serve` reads as the read-only role, one primary-key lookup per request, so the cache is dropped at every insert that commits rows, even when the load then fails before it writes `LastFetchedAt`. A missing `fetch_meta` table is never loaded; a missing `categorized_cpes` at the `MAX(id)` read is a read failure (`bound-serve-database-access` D7). *Amended 2026-12-10 (ADR-009):* the stamp is the view's generation tuple, as for `cve` above, and `Search` ranks uncached when its cached titles belong to another generation than its own reads (`TestSearchRanksOwnGeneration`). A failed load publishes nothing, so no stamp can follow a failed insert; `fetch_meta` and `MAX(categorized_cpes.id)` are no longer read. *Note 2026-11-27 (`harden-serve-http` D4):* an unknown pair's empty list is not kept, because the build answers with a module-local sentinel that the cache treats as a failed build, so a client asking for made-up pairs cannot fill the LRU. The answer is still an empty page with no `nextCursor`.
  - **Order:** sorted in Go in byte order: pairs by vendor, then product; CPE entries by `uri`, current before deprecated.
  - **Cursor keys:** join the parts with `\x00`, which no stored value holds, so key order is tuple order. *Amended 2026-12-10 (ADR-009):* a row with a NUL byte is never stored (`checkStorable`; it is skipped and counted at load); until then PostgreSQL text could not hold one.
  - **Reads:** the sets come from the enabled feeds' own `cpe` tables, unioned with the same distinct and order rules and matched with `=` (*amended 2026-12-10*, ADR-009; `TestReadsMatchRecorded`). Until then they came from narrow reads of go-cpe's `categorized_cpes`, filtered by the enabled feeds' `fetch_type`, because upstream's own reads do not filter by feed, and match with `LIKE`, where `%`, `_` and `\` are special.
- **Defaults:** 50 for ID lists and 25 for full objects, and the default is also the maximum.
- **MSRC:** no paged endpoint. Both MSRC operations are single-key lookups (`add-msrc-module` O2).
- **OVAL** (amended 2026-11-26, `add-oval-module` O4, O9, O10, D9, D16):
  - **Advisories:** `listOvalAdvisories` pages over the `oval` module's own cache (`internal/source/oval/lists.go`): one sorted list per (family, release), built on its first request, an LRU of 64. Its stamp is the root's load time (`GetLastModified`), and a changed stamp drops that key only. A stamp before 1970, goval's answer for a root that does not exist yet, counts as never loaded, so nothing is cached. The lists come from goval's `GetAdvisories`, except Debian's, which comes from a narrow read (O4). Items are sorted by `advisoryId` in byte order, with `cveIds` deduplicated and in numeric order. *Amended 2026-11-27 (`fix-oval-read-consistency` D3):* a list is kept only when the stamp read again after its build is unchanged; a moved stamp builds once more under the new one, and a second move answers 503. *Amended 2026-12-10 (ADR-009):* the stamp is the generation file of the release's item, so a publish rebuilds that key only, and a stamp cannot lag a load (`TestAdvisoryCacheFollowsGeneration`). The list is read from the item's `advisory` table, which `ingest` fills by goval's rules, Debian's DSA rule included (`TestReadRulesMatchUpstream`). The load-time stamp, the rule for a stamp before 1970, Debian's narrow read and the stamp read after each build went with goval's tables.
  - **Packages:** `listOvalByPackage` is paged without a cache (O9). Each request reads the IDs of the release's definitions with an affected package of that name, sorts them by `definitionId` in byte order, and loads only the page's definitions. `definitionId` is unique within a root, so the cursor resumes after a reload. Unpaged answers reached 215.6 MB before. *Amended 2026-11-27 (`fix-oval-read-consistency` D1, D4):* the uniqueness is enforced at load: a root that repeats a definition ID fails before any write (`uniqueDefinitionIDs`; `TestUniqueDefinitionIDs`, `TestLoadRepeatedDefinitionIDFails`). A page's two reads run in one read-only REPEATABLE READ snapshot. *Amended 2026-12-10 (ADR-009):* the IDs come from the item's `package` table, and each page's definitions are read by key from its `definition` table, on one handle of one generation, so a republish is wholly outside the page (`TestPackagePageDuringRepublish`); a repeated definition ID within a root still fails the load (`TestLoadFileRepeatedDefinitionIDFails`).

Offset pages shift during a re-ingest. Option 3 would couple us to upstream table layouts, which ADR-003 is meant to avoid.

Option 3's SQL is used in two places. *Amended 2026-12-10 (ADR-009):* both now read this service's own tables, so neither couples the API to upstream's layout. OVAL's package pages read their matching IDs from the item's `package` table on each request (above), and are held to goval's unpaged `GetByPackName`, recorded, by `TestPackageReadsMatchRecorded`. Matching a large CPE through upstream's per-CVE `Get` took 114 s for `cpe:/o:linux:linux_kernel`. The owner chose SQL over the CPE rows (`speed-up-cpe-matching` O1), which took 0.42 s when measured on 2026-11-25. What holds that SQL to upstream:
- the matching is upstream's, ported (`TestPortMatchesUpstream`, `TestMatchGrid`), as is the per-CVE filter (`TestFilterGolden`);
- an equivalence test holds the row-built lists to upstream's per-CVE `GetByCpeURI` rule (`TestCpePathMatchesPerCVEPath`; until 2026-12-05 `TestCpeRowsMatchPerCVEPath`, and the table names came from upstream's model types).

## Consequences

- Positive: stable pages. *Amended 2026-12-10 (ADR-009):* no read is coupled to upstream tables any more. The six kinds of read that were (the CVE-ID columns of the masking reads, the six CPE tables of the CPE lists, go-cpe's `categorized_cpes` and its `MAX(id)` stamp, the Debian advisory read, the OVAL package pages and the OVAL CVE lookup) now read the modules' own tables. Their guarantees are `TestCpePathMatchesPerCVEPath`, `TestFilterGolden`, `TestMatchGrid`, `TestReadsMatchRecorded`, `TestPackageReadsMatchRecorded` and `TestCveReadsMatchRecorded`.
- Negative: memory grows with the largest set (all CVE IDs); the first request after an ingest pays the sort cost.
- New risks: memory on small machines. Measured 2026-11-25 (`speed-up-cpe-matching` `measurements.md`): about 156 MB in `serve` with every CVE list and seven CPE lists cached, against 6.3 GiB for the ingest itself. First-page latency of large CPE lists is no longer open (Q-010, answered).

  The `cpe` module's caches hold more (`add-cpe-module` `measurements.md`, 2026-11-25): `serve` reaches 379 to 424 MB with every CPE cache built, mostly the 2,093,696 distinct titles that `searchCpes` scores. That is within the owner's 512 MB budget for the CPE caches (`add-cpe-module` O6).

  The `oval` module's advisory lists (`add-oval-module` `measurements.md`, 2026-11-26) hold 368,143 advisories with 3,014,904 CVE IDs across all 30 roots: about 111.4 MB of live list data, under its 128 MB gate (O10). `serve`'s container reaches about 640 MB once every list is built, mostly what building them left behind; that figure is recorded, not gated. The package pages cache nothing: `serve` held 15.4 MB after walking the three largest packages.

  *Note, 2026-12-10 (ADR-009):* TEST-019 measured `serve` again on SQLite on 2026-12-05 (`deploy/tests/README.md`), against a target of under 195 MB (the 156 MB above plus 25 %): 294 MB on a fresh `serve` after the CVE lists and both latency runs, 737 MB with every CPE list too. The set that matches the 156 MB baseline (the CVE ID list, the four advisory lists and the seven CPE lists) is 179.7 MB by `podman stats`. The owner accepted the miss on 2026-12-05; a smaller SQLite `cache_size` on the read-only open is the follow-up.

## Validation and reversal trigger

- Cursor-walk test (TEST-012): passes (`TestCursorWalk`, `TestCursorAcrossReload`, 2026-11-25). Since 2026-12-05 (ADR-009) `TestParity` walks every paged operation of each module to its end, against goldens recorded from the PostgreSQL build, and `TestCursorAcrossRepublish` (`cve`, `cpe`) keeps a cursor working across a republish.
- Set sizes after a full ingest (TEST-019), 2026-11-25:
  - 432,430 CVE IDs and 430,284 EUVD advisories, each built in about 2 s on its first request after a load;
  - warm pages in about 1 ms;
  - CPE lists, measured after `speed-up-cpe-matching`:
    - 0.42 s for `cpe:/o:linux:linux_kernel` (22,230 CVEs), which took 114 s on the old per-CVE path;
    - 0.89 s for `cpe:/o:linux:linux_kernel:6.1.10`;
    - 20 to 40 ms for products with a few hundred CVEs.
- The `cpe` module's lists after a full `ingest cpe` (TEST-019, `add-cpe-module` `measurements.md`), 204,421 pairs:
  - `listCpeVendorProducts`: 0.42 s on its first request after a load, about 1 ms warm;
  - `listCpes`: 33 ms first for `linux/linux_kernel`, 111 ms for `vim/vim`, about 1 ms warm.
- The `oval` module after a full `ingest oval` (TEST-019, `add-oval-module` `measurements.md`, 2026-11-26):
  - `listOvalAdvisories`: 0.62 s on its first request for SLES 15.7 (32,355 advisories), 0.07 s for Debian 12, 0.8 to 1.2 ms warm;
  - `listOvalByPackage`: at most 1.88 MB and 0.157 s warm per page for the largest package (SLES 15.7 `OES-release`, 30,052 definitions, 1,203 pages). Each page re-reads every matching ID, so walking all of it takes 238.5 s;
  - cursor walks (TEST-012): `TestServeOvalOperations`, `TestOvalPackagePages` and `TestPackagePagesMatchUpstream`, at `limit=1` and the default; since 2026-11-27 also `TestPackagePageDuringReload` (a reload between a page's two reads) and `TestUniqueDefinitionIDs` and `TestLoadRepeatedDefinitionIDFails` (the key's premise; `fix-oval-read-consistency` D1, D4).
- Status of the trigger: met neither on memory nor on first-page latency. Q-010 is answered.
- Switch hot endpoints to option 3 if memory or first-page latency is unacceptable on a laptop.
