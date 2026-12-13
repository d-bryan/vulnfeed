# Owned SQLite storage: design

- Date: 2026-12-04. Topic: `owned-sqlite-storage`.
- Status: draft, for the owner's approval.
- Evidence:
  - the code review of `internal/source` and `internal/db` (this conversation, summarised under "Why");
  - spike s5-storage, `spikes/s5-storage/RESULT.md`;
  - the owner's model proposal (`vulnfeed-model-proposal/`, untracked) and its evaluation.

## Owner decisions taken

- **O1, direction** (2026-12-04):
  - Replace PostgreSQL with owned SQLite files, one per ingest item, read through sqlc-generated code.
  - Fold in the model proposal's fidelity ideas:
    - each source's own record for NVD and OVAL;
    - natural keys;
    - closed vocabularies as CHECK constraints;
    - load provenance.
  - Do not adopt the proposal's canonical cross-source model, its detection layer, its new sources or its own parsers. Those reopen OOS-001 and OOS-003 and replace every upstream.
- **O2, rollout:**
  - One design, implemented phase by phase: framework, then `msrc`, `oval`, `cpe`, `cve`.
  - The API is unchanged at every phase.
  - PostgreSQL is removed in the last phase.
- **O3, API scope:** store the NVD and OVAL source records now, and keep the OpenAPI output byte-identical (an empty `make spec` diff). Exposing the trees is a later, additive change.
- **O4, OVAL atomicity:**
  - Each OVAL item, a configured release with all its roots, is published whole.
  - A reload that fails on any root keeps the earlier load of every root, and the status is `unavailable`.
  - This supersedes the archived `oval-source` scenario "SUSE service pack fails part way" (`docs/archive/openspec/specs/oval-source/spec.md`), where earlier service packs kept the new data. The archive is not edited; this spec is the later source.
- **O5, `/readyz` text:** phase 4 may change the `/readyz` operation's description, and only that, since PostgreSQL is gone. It comes with a non-breaking `info.version` bump. Every other phase keeps an empty `make spec` diff.

## Why

**Today's layout belongs to the upstream libraries.**
- About 104 of the 110 tables in the dump are upstream GORM tables (94 in `cve` alone), and `serve` reads them through linknamed upstream drivers.
- Roughly 1,900 production lines exist only to work around that layout:
  - `cve` about 860, `oval` about 715, `cpe` about 330;
  - `LazyDriver`, plus part of `internal/ingest/upstream.go`.
- About 4,000 test lines hold that code equal to upstream.

**The review also found defects that come from the layout:**
- `getCve` reads upstream across up to about 92 statements with no snapshot, so a reload can tear a record.
- One query per NVD CPE row (N+1).
- `cve.euvd_aliases.alias` and `oval.cves.cve_id` have no index.
- List caches go stale after a committed load whose stamp write fails.

**Fidelity is lost before storage** (verified in upstream code):
- go-cve v0.16.2 `fetcher/nvd/nvd.go:170-228` skips negated configurations and nodes, flattens AND/OR, and drops `matchCriteriaId`. With `full=false`, which `ingest` sets, it also drops every non-vulnerable "running on/with" CPE.
- goval v0.15.3's `models.Definition` keeps no criteria tree.

**Spike s5 measured the alternative on the same data.** Owned SQLite files, built from today's fetchers:

| Measure | Today (PostgreSQL) | Owned SQLite |
|---|---|---|
| NVD write | about 217 s | 47 s |
| `getCve` p50 | 1.19 ms | 0.29 ms |
| `getCve`, 8 workers | about 900/s | 9,000/s |
| OVAL package page p50 | 2.5 ms | 0.53 ms |

Most remaining load time is the network fetch.

## Goals

1. Each source module owns its storage: plain SQLite files whose schema we write, and whose queries sqlc generates.
2. No upstream `db` package, linkname, GORM table or PostgreSQL in the end state.
3. The API contract does not change:
   - `make spec` shows no diff in any phase, except the `/readyz` description in phase 4 (O5);
   - `make api-breaking` stays green;
   - responses are equal to today's for the same data (parity tests).
4. Loading a source is atomic per item and never exposes half a load. A failed item keeps the previous data and is flagged (BR-004, ADR-006, NFR-006).
5. NVD records and OVAL definitions are kept as their publishers wrote them, beside what the API maps from.
6. `serve` reads with no server, no roles and no connection budget. `ingest` writes, and only `ingest` writes.
7. Tests that need data run on temp files, so CI can run them. CI still starts no database.

## Non-goals

- New API fields. Exposing NVD configuration trees or OVAL criteria is a later additive change (O3).
- A merged cross-source view (OOS-003), host or package matching (OOS-001), and new sources (CSAF VEX, CVE 5, WSUS, KEV, EPSS).
- Migrating existing PostgreSQL data. A moved source is reloaded by `ingest`.
- Publishing built files as OCI artifacts ("build once, ship a snapshot"). The layout makes it possible later, and this change does not build it.
- Keeping every revision of a source record. Only the current load is kept.
- Validating source records against the publishers' JSON Schema or XSD.

## Anti-goals

The change fails, even if it works, if any of these happen:
- an API response differs from today's for the same data, or a client's SDK changes. The one exception: arrays whose order today is unspecified and varies between loads, such as GORM preloads with no `ORDER BY` or JVN's map-order inserts. These must hold the same members, and the new store gives them a fixed order (§6);
- `serve` can see a partly built file, or two different loads of one item within one request;
- a failed or empty load replaces good data;
- the new store reintroduces what the change removes: upstream schemas, linknames, or a per-module copy of upstream query code without a test that holds it to upstream.

## Constraints

**Still binding**
- ADR-003 (own DTOs; upstream types never leave their module).
- ADR-004, ADR-005 (cursors stay opaque, and their encoding stays where parity needs it).
- ADR-006, ADR-007, ADR-008.
- BR-001 to BR-004, CON-001, CON-003 (upstream fetchers and models stay, pinned), CON-005 to CON-007, NFR-001 to NFR-008, FR-001 to FR-013.

**Superseded or amended by this change (proposals; the owner applies them, see "`docs/architecture/` updates")**
- ADR-002 and CON-002 (PostgreSQL, schema per source).
- ADR-001's use of upstream `db` packages.
- NFR-005's read-only role.
- FR-013's readiness rule.

**Project rules**
- Pin everything: sqlc as its own `tools/sqlc/go.mod`; drivers at exact versions.
- `serve` sets no upstream globals.
- Module boundaries (TEST-010, depguard).
- `CGO_ENABLED=0` for both images.
- The owner's SQL rules for SQLite:
  - STRICT tables;
  - foreign keys on, where a file has any;
  - schema changes only through each module's versioned schema (here, a rebuild; see "Schema versions");
  - query plans checked on realistic data before a query is called fast.

## Approaches considered

| Approach | Evidence | Outcome |
|---|---|---|
| A. Today: upstream GORM tables in PostgreSQL, one schema per source | The review: the workarounds, the defects, the lost trees | Replaced |
| B. Owned bbolt files | Spike s5: fastest point reads (0.036 ms). Weak on scans (3.7 s for every NVD ID) and on unsorted index writes (23 s for OVAL against SQLite's 3 s). Hand-written key encodings | Not chosen: its point-read lead is invisible behind HTTP |
| **C. Owned SQLite files with sqlc** | Spike s5: NVD write 47 s, `getCve` p50 0.29 ms, best scans, smallest uncompressed file. Keeps SQL, `EXPLAIN` and typed queries | **Chosen (O1)** |
| D. The owner's canonical model (proposal B/C), in PostgreSQL | Schema checked on invented data only. Reopens OOS-001 and OOS-003, replaces all four upstreams, likely breaks the API | Not chosen (O1); its fidelity, natural-key and provenance ideas are adopted |
| E. Upstream GORM tables on SQLite (pure Go through `glebarez/sqlite`) | Possible with `CGO_ENABLED=0`; not measured | Not chosen: keeps every upstream workaround and the lost trees |

## Design

### 1. Data directory

One configured directory holds all data: `storage.dir`. It defaults to `./data` for a host binary, and compose sets `/var/lib/vulnfeed`.

```text
<storage.dir>/
  <source>/
    .lock                          ingest's per-source lock (flock)
    <item>/                        e.g. cve/nvd, cpe/vuls, oval/redhat-9, msrc/msrc
      CURRENT                      one line: the name of the live generation file
      <generation>.sqlite          a complete, immutable build of the item
  status/
    <source>[-<feed>][-<family>-<release>].json    the item's last outcome
```

- **Generations.** A generation is named `<UTC yyyymmddThhmmssZ>-<8 hex random>.sqlite`. Names sort by time.
- **Publishing a generation:**
  1. `ingest` builds a new generation under a temp name (`.<generation>.sqlite.tmp`).
  2. It closes the file, `fsync`s it and renames it to its final name.
  3. It writes `CURRENT` through a temp file, `fsync`, rename and `fsync` of the directory.
- **No file is ever replaced while open.** That holds on Windows too, where renaming over an open file fails. `serve` only ever opens a generation that `CURRENT` names. A rename replaces `CURRENT` only, and `serve` holds that file open only to read one line. A sharing violation there is retried.
- **Garbage collection.** After a publish, `ingest` deletes generations older than the previous one. Keeping the previous one lets in-flight readers finish. A delete that fails (Windows, file still open) is left for the next run.
- **Local disk only.** `storage.dir` must be on a local filesystem. flock and SQLite's locking are unreliable on network filesystems. This goes in the deployment docs.

*My call:* generations plus a pointer, rather than renaming over the live file. It is portable, and each request reads one immutable file.

### 2. File format (every item file)

- **Engine:** SQLite, STRICT tables, `WITHOUT ROWID` where the key is natural.
- **Build settings:** `journal_mode=OFF`, `synchronous=OFF`, then `ANALYZE`. The file is not live until it is published.
- **Opened by `serve`:** `mode=ro&immutable=1`, so it writes nothing (no `-journal`, `-wal` or `-shm`) and suits a read-only mount.
- **`meta` table** in every file, one row with:
  - `module`: CHECK in `('cve','cpe','oval','msrc')`;
  - `item`;
  - `schema_version`: that module's integer;
  - `code_version`: the vulnfeed build;
  - `upstream_version`: the library version, or the data revision for `msrc`;
  - `upstream_revision`: the OCI digest or git commit of the fetched snapshot where the fetcher exposes one, else empty;
  - `generation`, `loaded_at` (UTC, RFC 3339), and `records`.
- **Records:** the upstream model each DTO maps from, as `json.Marshal`, compressed with zstd (klauspost/compress, already in the module graph).
  - In the spike this gave NVD 4.9× and OVAL 6.2×, at 4–6 µs to decode one record.
  - Indexed fields are plain columns, never JSON.
- **Source records** (goal 5): a `source` BLOB (zstd of the published bytes) and `source_sha256`. NVD and the OVAL-format families have them; other feeds leave them NULL.
- **Natural keys and closed vocabularies:**
  - Keys come from the standards where the standard makes them unique: CVE ID per feed, OVAL definition ID per root, KB number. go-cpe's categorized CPE rows have no such key (§3).
  - CHECK constraints hold the forms the API already requires:
    - CVE IDs `^CVE-\d{4}-\d{4,}$`, the same as `cveid.Pattern`, enforced at ingest as a Go check, since SQLite has no regex;
    - CPE `part` in `('a','o','h')`;
    - KB numbers all digits.
  - A record outside those forms is skipped at ingest and counted in the load log, never stored. This must not change any response. Every operation already rejects or drops such IDs, and the parity tests prove it.

### 3. Per-source files

| Source | Item file | Tables (key → use) |
|---|---|---|
| `msrc` | `msrc/msrc` | `vulnerability(cve_id PK, record)` → `getMsrcVulnerability`; `kb_supersedence(kb_id PK, superseded_by)` → `getKbSupersedence` (`superseded_by` as today, numeric order kept by the mapper) |
| `oval` | `oval/<family>-<release>`, one per configured release. A configured SUSE or openSUSE release such as `15` holds every root its glue builds (15 and 15.1 to 15.7) | `definition(os_version, def_id, model, source, source_sha256)` PK (os_version, def_id); `package(os_version, name, def_id, arch)`, keyed (os_version, name, def_id, arch), → `listOvalByPackage` with the optional arch; `cve(os_version, cve_id, def_id)` PK → `listOvalByCve`; `advisory(os_version, advisory_id, cve_id)` PK → `listOvalAdvisories`. `os_version` is the root's version, so a definition ID may repeat across roots, as `uniqueDefinitionIDs` allows today |
| `cpe` | `cpe/<feed>` (nvd, vuls, jvn) | `cpe(vendor, product, cpe_uri, cpe_fs, title, deprecated)`, rows as fetched (rowid table, no natural key: one URI can carry several titles, and JVN's rows repeat), with indexes (vendor, product) and (title) → `listCpeVendorProducts`, `listCpes`, `searchCpes`. The reads keep today's `DISTINCT` rules (`rows.go`) |
| `cve` | `cve/<feed>` (8 feeds) | `record(cve_id PK, year, number, model, source, source_sha256)`: one row per CVE per feed, holding that feed's array for the CVE (FR-001's per-feed arrays) → `getCve`, `getCvesBatch`, `listCveIds`; `cpe_row(part, vendor, product, cve_id, seq, uri, fs, version, update, …, version_start_including, version_start_excluding, version_end_including, version_end_excluding, env)` keyed (part, vendor, product, cve_id, seq) → the ID step of `listCvesByCpe`, for the 6 CPE-bearing feeds; `advisory(advisory_id, cve_id)` PK → `listCveAdvisories` for euvd, fortinet, paloalto, cisco |

**Source records**
- **NVD:** the API item exactly as published, read from the tree that `nvd.Fetch` restores (one file per CVE).
- **OVAL-format families** (Red Hat, Oracle, Debian, Ubuntu, SUSE): the `<definition>` element exactly as published. The build step's XML decoder takes it from its input offsets, so the criteria tree with its `test_ref`s and comments is kept. The tests, objects and states it references are not.
- **Alpine, Amazon and Fedora** keep `source` NULL in this change.

**CPE rows for the CVE module**
- The `cpe_row` columns are `models.CpeBase`'s fields, so the matching code receives exactly what upstream's matcher reads today.
- `env` holds the `EnvCpes` the model carries; it stays empty with `full=false`.

### 4. Ingest

- **Source interface.** `ingest.Source.Load(ctx, sourceDSN, item)` becomes `Load(ctx, w *store.Build, item)`. `store.Build` is the new generation under construction:
  - its `*sql.DB`;
  - its `meta` row;
  - `Publish`, which `ingest.Run` calls after `Load` returns nil.
- **Each module's load:**
  1. Runs the upstream fetch and convert steps it uses today:
     - `nvd.Fetch` and `nvd.Convert`;
     - `mitre.Fetch` and `mitre.Convert`;
     - the `FetchConvert` iterators of VulnCheck, EUVD, Cisco and Palo Alto;
     - `jvn.FetchConvert`, which fills a map;
     - `fortinet.FetchConvert`;
     - goval's fetchers plus the ported glue;
     - go-cpe's fetchers;
     - `msrc`'s own fetcher.

     Some steps today live only inside upstream's `Insert*` bodies: the year loop of NVD and MITRE (`Fetch`, then `Convert` year by year), and JVN's merge of `uniqCves` into records. These are ported, each with its Apache-2.0 notice and a hash test (§6).
  2. Writes rows with sqlc's prepared statements, in transactions of bounded size, sorted by key where the order is free.
  3. Fills `meta`.
  - Upstream `Insert*`, `NewDB`, `MigrateDB` and `fetch_meta` are no longer used.
- **Guards kept, now before publish:**
  - empty fetch;
  - empty load;
  - package floor and repeated definition IDs (OVAL);
  - record checks (MSRC);
  - count checks.

  Any failure discards the build and keeps the live generation. The checks that exist only because of upstream behaviour go away: the CPE commit check, `Count*` after `Insert*`, the orphan-components delete, and reliance on a missing `tx.Rollback()`.
- **Skip an unchanged load.** `msrc`'s rule (the same commit, code pin and schema version) carries over through `meta`. Other modules reload as they do today.
- **Lock.** A non-blocking exclusive file lock on `<storage.dir>/<source>/.lock` replaces the PostgreSQL advisory lock: `flock` on Linux and macOS, `LockFileEx` on Windows, both through `golang.org/x/sys`. Linux is the supported runtime (`06-ARCHITECTURE.md`). macOS and Windows builds only need to compile and are not tested. A second concurrent run of the same source is refused, as FR-010 requires today. `Prepare` and its lock go away with PostgreSQL.
- **Status.** After each item, `ingest` writes the item's status file through a temp file and rename. It holds the fields `meta.source_status` holds today:
  - source, feed and release;
  - `lastAttemptAt` and `lastSuccessAt`;
  - `lastError`, redacted as now;
  - `upstreamVersion`, through `LoadedVersioner` as now.

  States are still derived when `/v1/sources` is read (NFR-008).
- **What `ingest` no longer needs:** `database.*` once PostgreSQL is gone, `db.Prepare`, `connect_timeout`, roles and `idle_session_timeout`. Upstream globals and the HTTP transport rules are unchanged. `ingest` still sets them, because the fetchers read them.

### 5. Serve

- **One handle per item file:** `store.Reader`, shared in `internal/store`.
  - `Acquire(ctx)` reads `CURRENT` and opens the named generation when it differs from the open one. It then returns a reference-counted handle that the request holds to its end. A replaced handle closes when its last reference is released.
  - The check is a small file read per acquire, not a timer (NFR-008).
  - Per-file pools: `SetMaxOpenConns(4)` and the same idle count; sqlc `Prepare` runs once per opened generation.
- **Consistency.**
  - A request reads each file it needs through one handle, so it sees one generation of each item: a whole old load or a whole new one.
  - Requests that span items (`getCve` across feeds, `listCveIds` across feeds) see each item at one generation. Today's feeds load independently, so this is the same per-feed guarantee, without the tearing the review found inside one feed.
- **Missing files and outdated schemas.**
  - **No `CURRENT`:** the item's data reads as empty or not found, as an unmigrated schema does today (missing-table handling). Its `/v1/sources` state follows its status record. With no record, it is `never-loaded`. With a record, it is `unavailable`, with a `lastError` saying the data now lives in `storage.dir` and needs `ingest <source>`. So "status history is never erased" (archived `source-status` spec) still holds across a phase upgrade. *My call.*
  - **Overlapping OVAL releases.** When configuration names both a SUSE release and one of its service packs (`15` and `15.3`), the service pack's own item answers requests for it, and the broader item answers only for roots with no item of their own. Today the last load wins. *My call:* a fixed rule instead of load order.
  - **Schema version not this binary's:** the item's endpoints answer 503, and `/v1/sources` shows `unavailable` with a `lastError` saying the data needs `ingest`.
- **List caches.** `internal/cache` stays. The stamp becomes the tuple of the open generations of the items a list reads, replacing `LastFetchedAt` plus `MAX(id)`. The stale-cache defect goes, because a stamp can no longer lag a committed load.
- **`/v1/sources`** reads the status files. A missing `status/` directory reads as no records: 200 on a fresh deployment, as today.
- **`/readyz`** is 200 when `storage.dir` is readable and every published item's schema version is one this binary reads. During phases 0 to 3 it also needs PostgreSQL for the sources still on it. Its OpenAPI description changes in phase 4 only (O5).
- **Removed from `serve` at the end:** the serve pool, `LazyDriver`, `LazyPool`, the 44-connection budget, SQLSTATE overload mapping and `connect_timeout`.
  - 499 for a client that left stays.
  - 503 now means an unreadable file, an outdated schema or a missing generation.

### 6. Reads stay equal to today's

| Operation | Today | Owned SQLite |
|---|---|---|
| `getCve`, `getCvesBatch` | upstream `Get` over 8 feeds, then mask and map | one `record` read per enabled feed's file, then the same mask and map. The batch fan-out stays at 8 |
| `listCveIds` | cached union of 8 narrow reads, `cveid.Valid`, numeric order | cached union of the enabled feeds' `record` keys, ordered by (year, number). Cursor encoding unchanged |
| `listCvesByCpe` and the CPE form of `listCveIds` | CPE rows plus linknamed `matchRow`, `samePVP`, `filterByCpe` | `cpe_row` by (part, vendor, product) plus the same matching (below) |
| `listCveAdvisories` | upstream `GetAdvisories*` | `advisory` table, same order and `cveid.Valid` filter |
| `listCpeVendorProducts`, `listCpes`, `searchCpes` | narrow reads of `categorized_cpes` filtered by `fetch_type` | the enabled feeds' files, unioned with the same distinct and order rules; the search gate and Jaro scoring unchanged |
| `listOvalByPackage`, `listOvalByCve` | snapshot reads plus goval preloads | `package` or `cve` table, then `definition` by key, in one file |
| `listOvalAdvisories` | goval `GetAdvisories` / Debian's own read | `advisory`, filled at ingest by the same rules (Debian's DSA rule included) |
| `getMsrcVulnerability`, `getKbSupersedence` | PostgreSQL primary-key reads | SQLite primary-key reads |

- **Copied upstream logic.** Where today's behaviour comes from upstream functions, the module ports them with their Apache-2.0 notice, and a test hashes the upstream source at the pinned tag, as `TestFedoraPortMatchesUpstream` does. The list:
  - go-cve:
    - CPE matching (`match`, `isSamePartVendorProduct`, `filterCveDetailByCpeURI`);
    - the `GetAdvisories*` rules;
    - the NVD and MITRE year loops and JVN's merge loop from `Insert*` (§4).
  - goval:
    - `GetAdvisories`;
    - the arch filter and Debian preload of `GetByPackName` and `GetByCveID`;
    - `formatFamilyAndOSVer`'s release rules and `filterByRedHatMajor`, already copied.

  This replaces the linknames and the upstream reads.
- **Order.** Each array keeps today's order where today's order is defined. Where it isn't (GORM preloads with no `ORDER BY`; JVN's map-order inserts), the new store fixes one: the converter's output order, and where that also varies, the natural key. Parity compares those arrays as multisets.
- **Known divergence kept on purpose.** The review found that `listCvesByCpe` returns MITRE and EUVD records unfiltered, against the archived spec's wording. Parity keeps today's behaviour. Fixing it is a separate change.

### 7. Configuration and deployment

- **New key:** `storage.dir`. `database.ingest_dsn`, `database.serve_dsn` and `database.serve_role` stay until phase 4, then go. A config file that still sets them is refused at load, with a message naming `storage.dir`, as Amazon Linux `1` is refused today.
- **Compose:**
  - A named volume `vfdata` is mounted read-write at `/var/lib/vulnfeed` in `ingest` and read-only in `serve`.
  - `serve` keeps `read_only: true`, `no-new-privileges` and `cap_drop: [ALL]`.
  - The `postgres` service, `initdb/` and `deploy/sql/roles.sql` go in phase 4.
- **`make` targets:**
  - `make clean-all` deletes `vfdata` instead of `vulnfeed-local_pgdata` once PostgreSQL is gone.
  - `make sync`, `make e2e` and `make full-ingest` keep their meaning.
- **Driver:**
  - Phases 0 to 3 use the `sqlite` driver of `github.com/glebarez/go-sqlite` v1.21.2 (SQLite 3.41.2), which the upstream `db` packages already link. Importing `modernc.org/sqlite` beside it panics ("Register called twice").
  - In phase 4, no upstream `db` package is linked any more: the fetchers and models link only `gorm.io/gorm`. Checked with `go list -deps` on go-cve's `fetcher/{nvd,mitre,vulncheck,euvd,jvn}`, go-cpe's `fetcher/nvd` and goval's `fetcher/redhat` and `models/redhat`. The module then switches to `modernc.org/sqlite` at a version verified then.

### 8. Code layout and boundaries

- **`internal/store`** (shared, imports no module and no upstream package):
  - the data-dir layout;
  - `Build` (create, `meta`, publish, GC);
  - `Reader` (acquire, reopen, close);
  - the flock lock;
  - status files;
  - zstd helpers.
- **`internal/source/<x>`:**
  - `schema.sql` and `query.sql`, with `sqlitedb/` generated by sqlc. sqlc runs as `go tool -modfile=tools/sqlc/go.mod sqlc generate`, pinned at v1.31.1.
  - Generated code is committed. `make check` fails on a regeneration diff, as `spec` does for OpenAPI.
- **`internal/db`** shrinks phase by phase and is deleted in phase 4, together with `dbtest/`.
- **depguard and TEST-010:** `internal/store` joins the shared packages. Each module's generated `sqlitedb` package belongs to its module.
- **Upstream settings:** `internal/ingest/upstream.go` keeps setting viper keys, the transport and the git environment. `debug-sql` and `OpenDB` go away.

### 9. Removed in the end state

- **`cve`:** the linknames in `driver.go`/`driver.s`, `ids.go`, `cpe_rows.go`'s PostgreSQL reads, `recover.go`'s need, `mask` before reading (feeds are separate files, so a disabled feed is simply not read), `nonEmpty`/`checkNotEmpty`/`feedCounts` as upstream workarounds (the guards stay), and `TestLinknameSignatures`.
- **`cpe`:** the commit and short-insert checks, the `MAX(id)` stamp and `table.go`'s GORM schema parse.
- **`oval`:** `pages.go`'s snapshot SQL, `debian_advisories.go`'s PostgreSQL read, `deleteOrphanComponents`, `store.go`'s dedup and the stamp bracket.
- **Shared:**
  - `internal/db` and `internal/linkcheck`, if nothing else uses it;
  - `deploy/sql/`, `deploy/initdb/` and PostgreSQL in compose and e2e.
- **CLAUDE.md** sections on upstream table reads, linknames, connection bounds and roles are rewritten as each phase lands.

## Phases

Each phase ships on its own, with `make check`, `make test-integration`, `make e2e` and the API unchanged.

**No parallel copy, no backend switch.** A phase's first task records the moved source's responses on its fixtures from today's code: the parity goldens. The new path must then reproduce them. The phase's last task deletes the source's PostgreSQL code, linknames and upstream-equality tests, so nothing holds two layouts after a phase lands. *My call.*

| Phase | Scope | Exit criteria |
|---|---|---|
| 0. Framework | `internal/store`, `tools/sqlc`, `storage.dir`, the compose volume. `ingest.Run`'s lock and status move to files for every source. `/v1/sources` reads the files, falling back to `meta.source_status` for an item without a status file until phase 4 | `/v1/sources` is unchanged across an upgrade. A second concurrent run is refused through flock. Status writes are atomic |
| 1. `msrc` | Its own tables move into `msrc/msrc` | Parity for both MSRC operations. Skip-unchanged is kept |
| 2. `oval` | Every family and release. OVAL source records stored | Parity for all three OVAL operations on every fixture family. A read during reload shows whole generations. A SUSE reload failing on one root keeps every root's earlier load (O4). `TestCopiedFilesCarryNotice` is still green |
| 3. `cpe` | Three feeds | Parity for all three CPE operations. Search gate behaviour unchanged |
| 4. `cve`, then PostgreSQL removed | Eight feeds; NVD source records stored; CPE matching ported with hash tests. Then remove PostgreSQL from config, compose, e2e, `internal/db`, the roles and the status fallback, and switch the driver | Parity for all six CVE operations. `go list -deps ./cmd/vulnfeed` shows no upstream `db` package, pgx or glebarez. TEST-019 measured again (below) |

**Upgrades:** after upgrading to a phase's release, the moved source reads as never loaded until `ingest <source>` runs. Its PostgreSQL data is not migrated. Release notes say so. *My call*, following from O2 and the non-goal of migrating data.

## Verification

- **Parity goldens (per phase).**
  - **Recording:** before the phase changes any code, today's path (PostgreSQL, testcontainers) loads the source's fixtures. Every operation is then called through the Huma API with a fixed set of requests: IDs, cursors walked to the end, disabled feeds and unknown keys. The JSON bodies are recorded as goldens.
  - **Checking:** the new path must reproduce them. Bodies compare byte for byte, except arrays of unspecified order, which compare as multisets (§6).
  - **Afterwards:** the goldens stay as file-based tests, and CI runs them. The DTO goldens (TEST-008, TEST-009) and the cursor walks (TEST-012) remain.
- **Real-data comparison (per phase, local).** Run the previous release's images and the phase's images on two `deploy/tests` stacks against the same live feeds, sample 2,000 IDs or keys per operation as spike s5 did, and diff the API responses under the same order rule. Feeds can change between the two ingests, so the two run back to back and a difference is checked against the feed before it counts.
- **Generation safety.** A test reads continuously while an item is republished:
  - every response comes from one generation;
  - no read fails;
  - the previous generation is deleted only after its last reader.
- **Guards.** The current empty-load and failure tests carry over: a failed or empty load leaves `CURRENT` unchanged and records `unavailable`.
- **Query plans.** A test runs `EXPLAIN QUERY PLAN` on every query against a fixture file and fails on a `SCAN` of a table the query filters.
- **Performance (TEST-019, phase 4, reference machine).** Measured and recorded against these targets from spike s5. Missing one is a decision for the owner, not a silent pass:

  | Measure | Target |
  |---|---|
  | `ingest cve` | under half today's 22 min |
  | `getCve` p95, all feeds loaded | at most 10 ms |
  | `listOvalByPackage` p95 | at most 10 ms |
  | `storage.dir` size | under today's 12.1 GB |
  | `serve` peak memory | under today's 156 MB cached-lists figure plus 25% |

- **CI** runs the file-based tests. PostgreSQL parity tests stay local (`make test-integration`) until phase 4.

## `docs/architecture/` updates this change implies (the owner decides when)

- **New ADR-009**, owned SQLite storage, one file per item, generations: supersedes ADR-002. Amend ADR-001 so that upstream `db` packages, linknames and table reads are no longer used, while fetchers and models stay. Note ADR-003's field-coverage tests (unchanged).
- **`02-REQUIREMENTS.md`:**
  - CON-002 becomes "SQLite files in `storage.dir`";
  - NFR-003 gets new figures after phase 4;
  - NFR-005's read-only role becomes a read-only mount plus `immutable=1`;
  - FR-013's readiness rule;
  - A-001 and A-004 (spikes S1 and S4) become historical.
- **`04-DOMAIN-MODEL.md`:** status records live in status files, and the states are unchanged.
- **`06-ARCHITECTURE.md`:** "Database setup", "Serve's connection bounds", the configuration table (`storage.dir`; `database.*` removed), "Local deployment (compose)" and "Security" (role recipe removed; read-only volume).
- **`08-IMPLEMENTATION-ROADMAP.md`:** the five phases.
- **`09-VALIDATION-PLAN.md`:** TEST-001 and TEST-004 retired after phase 4; parity tests and the generation-safety test added; TEST-019 targets.

**What phase 1 (`msrc`) built that these updates must record.** Found by reading `docs/architecture/` against the code at the phase's last commit; none of it is edited yet.

- **`04-DOMAIN-MODEL.md`:**
  - the storage row "MSRC (`msrc` schema) ... This service (own tables and migrations)" becomes one SQLite generation per load under `<storage.dir>/msrc/msrc/`, with no migrations;
  - the `ingest msrc` row says the commit is recorded in the generation's `meta` and that the skip rule compares the commit, the code pin and the schema version there, instead of "`msrc` tables replaced".
- **`02-REQUIREMENTS.md`:** CON-002 lists `cve`, `cpe` and `oval` as the PostgreSQL schemas, with `msrc` in `storage.dir`; FR-009 is unchanged on the wire (parity goldens).
- **`01-PROBLEM-STATEMENT.md`:** the storage row `(cve, cpe, oval, msrc)` follows the same change.
- **`05-ARCHITECTURE-EVALUATION.md`:** "the `msrc` and status tables are owned by this service" becomes "the `msrc` file and the status files".
- **`06-ARCHITECTURE.md`:**
  - "Database setup": `Prepare` creates `cve`, `cpe`, `oval` and `meta`, never `msrc`. A deployed `msrc` schema is left in place, unread and undropped;
  - "Serve's connection bounds": 3 x 8 + 4 x 4 = 40 connections, not 44, under the unchanged `CONNECTION LIMIT 50`;
  - the MSRC module's package detail: no migrations, a `store.Reader` over the published generation, `ErrUnavailable` keeping its "database" text.
- **`08-IMPLEMENTATION-ROADMAP.md`:** the line "so `serve` holds at most 44" (the connection bound, about line 120) becomes 40; add phase 1 as built, with the real-data comparison pending the owner's run of `deploy/tests/compare.sh <old-git-ref> msrc`.
- **`09-VALIDATION-PLAN.md`:** the MSRC parity goldens (34, in `internal/source/msrc/testdata/parity/`) and `compare.sh` are the phase's evidence.
- **ADR-002** (superseded by the new ADR-009 above) names the four schemas; its Status line changes with that ADR.

**Where phase 1 departs from this spec.** Both are recorded here; §1 and §2 above are not edited.

- **`meta` for `msrc`.** `upstream_version` holds the windows-vuln-feed code pin and `upstream_revision` the data commit, not the data revision in `upstream_version` that §2 names. The skip rule compares both, with the schema version. `/v1/sources` still reports the commit as `upstreamVersion`, through the status record.
- **Status files.** There is one file per source, `status/<source>.json`, holding a JSON array of that source's item records. §1 shows one file per item (`<source>[-<feed>][-<family>-<release>].json`). Each record rewrites its source's whole file through a temporary name, under that source's lock.

**What phase 2 (`oval`) built that these updates must record.** Found by reading `docs/architecture/` against the code at the phase's last commit; none of it is edited yet.

- **`04-DOMAIN-MODEL.md`:**
  - the storage row "OVAL (`oval` schema) ... `db.DB` interface" becomes one SQLite generation per configured release under `<storage.dir>/oval/<family>-<release>/`, written by `LoadFile` from goval's fetchers, models and the ported glue, with no goval `db` package;
  - the `ingest oval` row: a release is written whole into one generation and published only when every root loaded (O4), not "per root, as goval's `InsertOval` replaces it"; its last sentence ("A SUSE release that fails part way keeps the service packs it already replaced") is superseded by O4.
- **`02-REQUIREMENTS.md`:** CON-002 lists `cve` and `cpe` as the PostgreSQL schemas, with `msrc` and `oval` in `storage.dir`. The TEST rows and the requirement text that name the removed PostgreSQL tests follow `09-VALIDATION-PLAN.md` below.
- **`01-PROBLEM-STATEMENT.md`:** the storage row `(cve, cpe, oval, msrc)` follows the same change.
- **`05-ARCHITECTURE-EVALUATION.md`:** "upstream schemas are owned by upstream migrations; the `msrc` and status tables are owned by this service" becomes: upstream schemas for `cve` and `cpe`; the `msrc` and `oval` files and the status files are this service's.
- **`06-ARCHITECTURE.md`:**
  - "Database setup": `Prepare` creates `cve`, `cpe` and `meta`, never `msrc` or `oval`. A deployed `oval` schema is left in place, unread and undropped (`TestPrepareLeavesOvalSchemaAlone`);
  - "Serve's connection bounds": 2 x 8 + 3 x 4 = 28 connections (the `cve` and `cpe` drivers and pools, and the serve pool), not 40, under the unchanged `CONNECTION LIMIT 50`;
  - the OVAL module's package detail: no snapshot reads, no linknamed `newDB`, no goval table reads and no orphan-components delete. A `store.Reader` per configured item; the package and CVE reads take definition IDs from the `package` or `cve` table and read each `definition` by key on the same handle; the advisory list is built from the `advisory` table, which ingest fills by goval's rules (Debian's DSA rule included), and is cached per generation. `ErrUnavailable` keeps its "database" text.
- **`08-IMPLEMENTATION-ROADMAP.md`:** the connection bound, now "at most 44" (about line 120, never updated for phase 1's 40), becomes 28; add phase 2 as built, with its real-data comparison (`deploy/tests/compare.sh d10a3f3 oval`, recorded in `deploy/tests/README.md`).
- **`09-VALIDATION-PLAN.md`:**
  - the OVAL parity goldens (13 files, 419 requests, in `internal/source/oval/testdata/parity/`, replayed by `TestParity` through `LoadFile` and the API) and `compare.sh <old-git-ref> oval` are the phase's evidence;
  - TEST-004's OVAL case (`TestServeReadsReadOnly`, `TestServeEmptySchemaCreatesNothing` in `oval`), TEST-011's OVAL cases (`TestLoadInsertFailureKeepsRows`, `TestLoadSUSEPartialFailure`, `TestLoadNoPackagesFailsBeforeWrite`, `TestLoadRepeatedDefinitionIDFails`), TEST-012's OVAL cases (`cmd/vulnfeed` `TestServeOvalOperations`, `TestPackagePagesMatchUpstream`, `TestCveLookupMatchesUpstream`, the three `...DuringReload` tests, `TestReloadOrphans`, `TestReloadKeepsReachableComponents`), TEST-015's `TestServeOvalRemovedRelease` (its rule is held by `TestResolve` and `TestOvalNotConfigured`; no serve-level test of an ingested, then unconfigured, release remains), TEST-021's OVAL `TestLinknameSignatures` and `TestNewDBName`, and `TestInsertRootsDropsStored` name tests that are gone or renamed. Their successors: `TestLoadFile*` (among them `TestLoadFileRepeatedDefinitionIDFails`, `TestLoadFileNoPackagesFails`, `TestLoadFileFailingRootKeepsEveryRoot` for O4, `TestWriteRootsDropsStored`), the untagged `TestStalledFetchFailsItem` and `cmd/vulnfeed` `TestIngestOval*`, `TestPackagePageDuringRepublish`, `TestCveLookupDuringRepublish`, `TestAdvisoryCacheFollowsGeneration`, `TestStoreConcurrentReads`, and `TestPackageReadsMatchUpstream` and `TestCveReadsMatchUpstream`, which hold every fixture read to goval's own `GetByPackName` and `GetByCveID` on goval's SQLite driver. `ADR-001` and `ADR-005` name some of the same tests;
  - TEST-019: the full `ingest oval` measurement on files (`deploy/tests/README.md`).
- **The archived `oval-source` scenario "SUSE service pack fails part way"** is superseded by O4. The archive is not edited.
- **ADR-001 and ADR-002** name `oval`'s linkname driver and schema; they change with the new ADR-009 above.

**Where phase 2 departs from this spec.** Recorded here; the sections above are not edited.

- **No CVE form check on `advisory`.** §2 says a record outside the CVE ID form is skipped at ingest. That holds for the `cve` lookup table, whose CHECK and Go check skip and count it. The `advisory` table keeps non-form CVE IDs, because `listOvalAdvisories` lists them today, sorted last, and parity requires the same answer.
- **Foreign keys in every build.** `store.NewBuild` opens every build with `foreign_keys(1)`, not only files with foreign keys (§2 "foreign keys on, where a file has any"); a file with none is unaffected.
- **Per-key definition reads.** §6 says `package` or `cve` table, then `definition` by key. The reads do that one key at a time (`GetDefinition` per ID of the page) on one handle, not with one `IN` query.
- **Non-normalized releases read their own item.** A configured release whose normalized form differs from itself (`debian` `12.5`, which `releaseValue` allows) reads its own item, `debian-12.5`, at the normalized `os_version`, which answers empty, as today. Loading it no longer replaces the base release's data: on PostgreSQL, `InsertOval` found the old root by the normalized version, so a `12.5` load replaced root `12` with a root no read reached. Whether goval's Debian fetcher accepts `12.5` at all is UNVERIFIED. Only a SUSE service pack of a configured dotless base reads another item, the base's (§5's overlap rule).

**Phase 2 notes.** Choices taken while building phase 2 that the sections above leave open or that later phases must keep.

- **Storage-failure parity, owner default A.** PostgreSQL's `varchar(255)` overflow, NUL byte and invalid UTF-8 failures are not reproduced: a value PostgreSQL refused now loads. §4 drops checks that exist only for upstream behaviour. Cost if wrong: Go checks added later.
- **Source capture never fails an item for an unsupported input.** A feed file that declares a non-UTF-8 encoding, or holds a definition without an id, gives `errNoSource`: the item loads with NULL `source` and `source_sha256` and a warning naming it. Any other capture error fails the item. This follows the anti-goal that a feed that loads today keeps loading.
- **Fixed order only where the converter's varies.** `canonicalOrder` sorts Red Hat and Fedora `AffectedPacks` and Fedora `Advisory.Cves` by every field, the three lists that goval builds from a map (`TestBuildDeterministic`, 25 builds of each fixture item). Every other array keeps the converter's order (§6).
- **The goval-on-SQLite read oracles become goldens before phase 4.** `TestPackageReadsMatchUpstream` and `TestCveReadsMatchUpstream` link goval's `db` package beside our driver; both use `glebarez/go-sqlite` today. Phase 4's switch to `modernc.org/sqlite` makes goval's `db` package unlinkable, so these two must be turned into recorded exhaustive goldens before that switch.
- **`make sqlc-check` and the CI `sqlc` job.** Phase 1's pathspec matched no file, so its regeneration check could never fail; phase 2 fixed the pathspec (`internal/source/*/sqlitedb/*`) and added the CI job (Risks). The job's first real CI run is pending the owner's push.

**What phase 3 (`cpe`) built that these updates must record.** Found by reading `docs/architecture/` against the code at the phase's last commit; none of it is edited yet.

- **`04-DOMAIN-MODEL.md`:** the storage row "CPE (`cpe` schema) ... `db.DB` interface; fetchers" becomes one SQLite generation per enabled feed under `<storage.dir>/cpe/<feed>/` (`nvd`, `vuls`, `jvn`), written by `LoadFile` from go-cpe's fetchers and `ConvertToModels` with the ported insert loop, with no go-cpe `db` package. The `CpeVendorProduct` and `CpeEntry` rows are unchanged on the wire (parity goldens).
- **`02-REQUIREMENTS.md`:** CON-002 lists `cve` as the one PostgreSQL schema, with `msrc`, `oval` and `cpe` in `storage.dir`. The TEST rows and requirement text that name the removed PostgreSQL tests follow `09-VALIDATION-PLAN.md` below.
- **`01-PROBLEM-STATEMENT.md`:** the storage row `(cve, cpe, oval, msrc)` follows the same change.
- **`05-ARCHITECTURE-EVALUATION.md`:** the upstream schema owned by upstream migrations is `cve`'s alone; the `msrc`, `oval` and `cpe` files and the status files are this service's.
- **`06-ARCHITECTURE.md`:**
  - "Database setup": `Prepare` creates `cve` and `meta` only, never `msrc`, `oval` or `cpe`. A deployed `cpe` schema is left in place, unread and undropped (`TestPrepareLeavesCpeSchemaAlone`);
  - "Serve's connection bounds": 1 x 8 + 2 x 4 = 16 connections (the `cve` driver and pool, and the serve pool), not 28, under the unchanged `CONNECTION LIMIT 50`. The paragraph saying the `cpe` store follows the same rules (about line 399) goes;
  - the CPE module's package detail (about line 374): no linkname, no `table.go`/`TestCpeTableName`, no `fetch_meta`, no `MAX(id)` stamp, no commit check. One `store.Reader` per enabled feed; a request holds one view (a handle per enabled, published feed) to its end; the list cache's stamp is the view's generation tuple (`cache.Stamp.Gen`, `GetAt`), and `Search` ranks uncached when its cached titles belong to another generation; `/readyz` checks the enabled cpe items (`Mount.Ready`). `ErrUnavailable` keeps its "database" text.
- **`08-IMPLEMENTATION-ROADMAP.md`:** the connection bound (about line 120, "at most 44", 28 after phase 2) becomes 16; add phase 3 as built, with its real-data comparison (`deploy/tests/compare.sh 64b8220 cpe`) and the full `ingest cpe` measurement, both recorded in `deploy/tests/README.md`.
- **`09-VALIDATION-PLAN.md`:**
  - the CPE parity goldens (5 scenario files, 624 requests, in `internal/source/cpe/testdata/parity/`, replayed by `TestParity` through `LoadFile` and the API) and `compare.sh <old-git-ref> cpe` are the phase's evidence;
  - TEST-021 is retired for `cpe`: `TestNewDBName` and `TestLinknameSignatures` are gone with the linkname. The oracle `TestReadsMatchUpstream` now runs on go-cpe's own SQLite driver, test-only;
  - TEST-004's, TEST-011's, TEST-012's and TEST-014's CPE cases name tests that are gone or renamed (`TestServeReadsReadOnly`, `TestServeEmptySchemaCreatesNothing`, `TestLoadDetectsUncommittedInsert`, `TestLoadDetectsShortInsert`, `TestListsFollowCommittedInsertOfFailedLoad`, `TestStoreCpeRecoversAfterOutage`, `TestCpeConnectionsBounded`, `TestCpeTableName`, `TestReadsNeverLoaded`, all in `cpe`). Their successors: `TestStoreWritesNothing`, `TestStoreNeverLoaded`, `TestLoadFile*` (among them `TestLoadFileShortConvertFails`, `TestLoadFileEmptyChunkFails`, `TestLoadFileRejectsEntryWithoutOneCPE`, `TestLoadFileRejectsUnparseableCPE`, `TestLoadFileSkipsUnstorableRows`, `TestLoadFileOnlyUnstorableFails`), `TestListsFollowGeneration`, `TestSearchDuringRepublish`, `TestSearchRanksOwnGeneration`, `TestCursorAcrossRepublish`, `TestStoreConcurrentReads`, `TestStoreSchemaMismatch`, `TestConvertMatchesUpstream`, and in `cmd/vulnfeed` `TestServeCpe*` and `TestServeReadyzFollowsCpeGeneration`. `ADR-001` and `ADR-005` name some of the same tests and reads;
  - TEST-019: the full `ingest cpe` measurement on files (`deploy/tests/README.md`).
- **The archived `cpe-source` scenarios this phase supersedes** (the archive is not edited):
  - "A missing CPE table after the first load is a read failure" (a 500) and "CPE operations need the database"'s "any other read failure SHALL be a 500": an unreadable generation, an outdated schema or a missing generation now answers 503, per §5;
  - "New CPEs not committed" and "A short CPE insert is reported" ("CPEs dropped by the insert", "Every CPE dropped"): a short conversion now fails the item before publish and keeps the earlier generation, and its error says so; there is no commit to check;
  - "CPE lists follow every committed insert", scenario "Insert committed, load failed": impossible by construction, since a failed load publishes nothing;
  - "CPE loads record the upstream version" in go-cpe's fetch metadata: the version is recorded in the generation's `meta` and the status record only;
  - "CPE reads hold a bounded number of connections" (12) and "CPE operations answer 503 while the database is overloaded": `cpe` holds no PostgreSQL connection.
- **ADR-001, ADR-002 and ADR-005** name `cpe`'s linkname driver, schema and `categorized_cpes` reads; they change with the new ADR-009 above.

**Where phase 3 departs from this spec.** Recorded here; the sections above are not edited.

- **NUL and invalid UTF-8 are skipped and counted** (owner decision, 2026-12-05; phase 3 as first built failed the item, as PostgreSQL did). A row with a NUL byte or invalid UTF-8 in any column is never stored (`checkStorable`), because the cursor keys join columns with a NUL separator and `listCpes` answers such a path value as matching nothing without a read. The load skips such a row, counts it in its log, and stores the rest; a load that skips every row fails (phase 3 notes, below). Other PostgreSQL limits are not reproduced (phase 2 ruling A, below).
- **No `part` column.** §2's `part IN ('a','o','h')` belongs to `cve`'s `cpe_row` (phase 4); a CPE of part `ANY` is listed today, and a CHECK would drop it.
- **The count guard moved before publish.** §4 keeps "count checks" and §9 removes the "short-insert checks". Both hold: the same rule (converted equals fetched for `nvd` and `vuls`, above zero for `jvn`) now runs over the converter's output before publish, not after an insert.
- **Convert chunks of 5,000.** `ConvertToModels` runs over chunks of `convertChunk` (5,000) entries, not upstream's `batch-size` of 25; for single-CPE entries the converted rows are the same set at any chunk size.
- **`ApplyUpstreamSettings` is a no-op**, like `msrc`'s: go-cpe reads `config.Revision` only in its `db` package and `version` command.
- **Readers for enabled feeds only.** A disabled feed's file is never opened, and `Ready` checks only enabled feeds (BR-002).
- **The duplicate-key `formattedString` rule.** The one free choice in today's answers, which `formattedString` a duplicate (uri, deprecated), or (title, uri, deprecated) in a search, keeps, is now fixed: the first feed in feed order (`nvd`, `vuls`, `jvn`), then the smallest `cpe_fs` in byte order.
- **`ListTitles` filters `title > ''`**, not `title <> ''`. The result is identical (every non-empty string sorts after the empty one), and the plan becomes a `SEARCH` of the title index instead of a `SCAN`, which the Verification rule on query plans requires (`TestQueryPlans`).
- **Corrections to §3 and §9 the plan found.** §3 says JVN's rows repeat; at v0.10.0 go-cpe's JVN fetcher keys its entries by URI, so they do not (the table still has no natural key, because one URI can carry several titles: `vuls` keys its entries by title). §9's removed "short-insert checks" and §4's kept "count checks" are reconciled as above. §5's 503 for an unreadable item supersedes the archived 500.

**Phase 3 notes.** Choices and rulings taken while building phase 3 that the sections above leave open or that later phases must keep.

- **Owner default A, as realized.** The ruling (no load that fails today may succeed, and no response may change) was first to be met by the count guard. Building showed that upstream's converter crashes the process (`send on closed channel` on a worker goroutine, outside skip-and-flag) on an entry with several CPE strings or one it cannot parse, and hangs forever on an entry with none, today as on PostgreSQL. So every entry is now checked before conversion to hold exactly one CPE string that the converter's own parser unbinds (`checkConvertible`), and the item fails naming it. Today's process crash or hang becomes an ordinary item failure, and other items and sources go on (ADR-006). The count guard and the empty-chunk rule stay as defence against an upstream change. Cost if wrong: a feed with one such entry fails the item instead of crashing the process.
- **An empty chunk fails the item**, as gorm's `ErrEmptySlice` fails upstream's `tx.Create` on a chunk that converts to no rows. Cost if wrong: a `jvn` load with an all-unconvertible chunk fails instead of publishing the rest.
- **Phase 2 ruling A carries.** go-cpe's `varchar(255)` failure is not reproduced: a longer value now loads. A row with NUL or invalid UTF-8 is still never stored; it is skipped and counted (above).
- **`ListTitles` uses `title > ''`** (above), result-identical, a `SEARCH` and not a `SCAN`.
- **`cache.Stamp.Gen` and `GetAt`.** The list cache takes a caller-supplied stamp, the view's generation tuple, each name quoted so none can run into the next. `GetAt` returns the stamp its value was built under, which can be newer than the caller's: pairs and entries may be answered from the newer entry (the response is still one generation's), but `Search`, which combines cached titles with its own reads, compares the two and ranks uncached on a mismatch (`TestSearchRanksOwnGeneration`). An unseen tuple behind the cache's, such as a view taken between two feeds' publishes in one `ingest cpe` run, must not reset it (final review finding 1): `cache.Config.Older` orders tuples by each feed's per-Reader install number (`store.Handle.Installed`, carried in `cache.Stamp.Order`; generation names do not sort in publish order within one second), and a tuple behind on any feed, or missing a published feed, is built uncached at its own stamp and never kept (`TestListsIgnoreIntermediateView`). Phase 4's `cve` lists can take both over.
- **The shared `store.ReadOutcome`.** The read-error mapping that `msrc` and `oval` duplicated (not published reads as empty or not found; an ended request context keeps its error, 499; anything else is logged once and wrapped in the module's `ErrUnavailable`, 503) is one helper in `internal/store`, used by all three file modules.
- **`store.DefaultBatch`** (5,000) is the one insert batch size of the module loads; each module keeps its own `insertBatch` variable, initialised from it, as a test seam.
- **DECIDED by the owner on 2026-12-05: skip and count the `nvd` CPE rows that cannot be stored.** On 2026-12-05 one NVD CPE of 2,123,952 (`hucommerce`'s `magyar_kiegészítések_woocommerce_webáruházakhoz`) has non-ASCII letters in its product. go-cpe's WFN escaping (`knqyf263/go-cpe` `naming.UnbindFS`) escapes such a value byte by byte (`café` becomes `caf\<0xc3>\<0xa9>`), so the converted product and formatted string are not valid UTF-8. (Earlier text here said the title too; the title and URI pass through valid, as `TestHucommerceConvertsUnstorable` shows by running go-cpe's conversion on the entry.) PostgreSQL refuses the row and the pre-phase-3 build fails the whole `nvd` item, keeping its earlier rows (`invalid byte sequence for encoding "UTF8": 0xc3 0x5c`); phase 3 as first built refused it the same way, failing the item and keeping its earlier generation, so no deployment could load `nvd` CPEs until the feed or go-cpe changed. The options put to the owner, each changing what loads:
  - **Skip and count (chosen).** A row whose converted values are not valid UTF-8 (or hold NUL) is skipped with a warning, and the count goes into the load log (the status was proposed too; the owner deferred it, below), as oval's CVE-form check skips and counts a non-form ID. Cost if wrong: a load that fails today succeeds without those rows, departing from default A.
  - **Repair the escaping.** Escape per character instead of per byte, so `café` stores as `caf\é`. Cost if wrong: the stored and served values depart from upstream's.
  - **Keep failing.** Not today's behaviour for a deployment that upgrades. The PostgreSQL build fails `nvd` but keeps serving the NVD CPEs it loaded before the bad row appeared; after phase 3, CPE operations answer empty until `ingest cpe` runs (nothing is carried over from PostgreSQL), and that run cannot load `nvd`. Cost: an upgraded deployment loses every NVD CPE it serves today, indefinitely, keeping only `vuls` (and `jvn` where enabled), until NVD or go-cpe changes; a fresh deployment never has them.

  **What loads and what is counted.** `writeFeed` skips a converted row that `checkStorable` refuses (a NUL byte, or invalid UTF-8, in the vendor, product, URI, formatted string or title) and stores every other row. `checkStorable` is unchanged, so no such row is ever stored, and no read (pairs, a pair's CPEs, title search) can return it (`TestLoadFileSkipsUnstorableRows`). The count guard still compares the converter's output, skipped rows included, with the fetched count. A load that skips a row logs one warning with the count and up to three examples, and its summary line (`cpe rows stored`) carries `skipped_unstorable` beside `rows`. A load that skips every row fails (`errNoStorableCPEs`) and keeps its earlier generation, as an empty fetch does (`TestLoadFileOnlyUnstorableFails`). The count goes to the load log only (the warning and `skipped_unstorable`), not to the status record (`status/<source>.json`) or `/v1/sources`, neither of which has a field for it. The owner deferred a status field on 2026-12-05 ("log only for now"): one covering every source's skip counts (cpe's unstorable rows, oval's non-form CVE IDs, cve's malformed IDs) is a follow-up change with its own spec.

  This was the decision that gated phase 3 reaching `master`.

  An off-tree experiment that skips the row loads the other 2,123,951 rows at a 1.27 GiB peak resident set into a 522 MiB generation, so that row was the only blocker. Phase 4's runs on the build that skips settled it: `ingest all` loaded `nvd` with 2,124,047 rows and `skipped_unstorable` 1 (that row), and `compare.sh dc6c406 cpe` with `nvd` differed in 4 of 6 requests, all from this owner-decided departure, none counted. Before them, `compare.sh` had compared only `vuls` (0 of 6 requests differ). Evidence: `deploy/tests/README.md`, the 2026-12-05 `cpe` rows.
- **`make sqlc-check` stays as it is** (controller ruling). A stale staged generated file already fails it: `make sqlc` rewrites the work tree to sqlc's output, and `git diff --exit-code` compares the work tree with the index (reproduced on 2026-12-05 with a staged edit of `internal/source/cpe/sqlitedb/models.go`: exit 2). Diffing against `HEAD` as well would fail every commit that changes a query, before the regenerated code is committed, and adds nothing in CI's clean checkout. The one real gap is an obsolete tracked file that sqlc no longer writes (after a query file is removed); neither diff catches it.
- **The go-cpe-on-SQLite oracle becomes goldens before phase 4.** `TestReadsMatchUpstream` links go-cpe's `db` package (glebarez) beside our driver. Phase 4's switch to `modernc.org/sqlite` makes it unlinkable, so, like goval's two oracles, it must be turned into recorded exhaustive goldens before that switch.

**What phase 4 (`cve`, PostgreSQL removed) built that these updates must record.** Found by reading `docs/architecture/` against the code at the phase's last commit; none of it is edited yet. With this phase every source is on `storage.dir`, so most items below replace the PostgreSQL text whole rather than shrink a count.

- **ADR-009** (the new ADR above) now covers the whole store: all four sources as SQLite generations under `storage.dir`, no PostgreSQL, no roles, no connection budget. It supersedes ADR-002, whose Status line changes with it.
- **ADR-001:** no module uses an upstream `db` package, `newDB`, `OpenDB`, a linkname or an upstream table; the fetchers, converters and models stay. Lines 39 to 53 (the linknamed drivers, the three CVE helpers `filterByCpe`, `matchRow`, `samePVP` and their tests, the ID-masking, CPE and Debian table reads), line 60's linkname risk and line 65's TEST-004 and TEST-021 evidence follow. Upstream behaviour is now held by ported code with hash tests (`TestPortMatchesUpstream`) and by goldens recorded from upstream (`match.golden`, `filter.golden`, the oval and cpe `reads.golden`). No test binary may link an upstream `db` package either: each brings glebarez's driver, which registers `sqlite` beside `modernc.org/sqlite` and panics. ADR-003's field-coverage tests are unchanged (`TestFieldCoverage`).
- **ADR-005:** the cache stamp is the view's generation tuple (`cache.Stamp.Gen` and `Order`, `GetAt`, `cache.OlderByOrder`), not `fetch_meta.LastFetchedAt` (line 29) or `MAX(id)`; ID masking reads only the enabled feeds' files, since a disabled feed's file is never opened (line 30); `cpe`'s cursor keys still join with `\x00`, now because `checkStorable` never stores a NUL (line 39). The "six kinds of read" coupled to upstream tables (lines 55 to 60, among them line 57's `TestCpeTableQueries` and `TestCpeRowsMatchPerCVEPath` and line 58's `TestReadsMatchUpstream`, `TestCpeTableName` and `MAX(id)`) are gone; their guarantees are `TestCpePathMatchesPerCVEPath`, `TestFilterGolden`, `TestMatchGrid`, `TestReadsMatchRecorded`, `TestPackageReadsMatchRecorded` and `TestCveReadsMatchRecorded`.
- **`02-REQUIREMENTS.md`:**
  - CON-002 (line 54) becomes "SQLite files in `storage.dir`, one generation per item and load"; nothing names PostgreSQL 18 or a schema;
  - NFR-003 (line 33) gets phase 4's figures, measured on 2026-12-05 on a Podman machine with 8 vCPUs and 14.9 GiB (`deploy/tests/README.md`, TEST-019):
    - `ingest cve` 476 s (7 min 56 s; target under 11 min, half of 22: pass), peak `anon` 1.16 GiB against the 8 GiB `GOMEMLIMIT` (12.11 GiB `memory.peak` with the page cache);
    - `ingest all` 1,158 s, exit 0, peak `anon` 5.70 GiB during SLES 15 (7.65 GiB on PostgreSQL; `cpe` 1.23 GiB against 4.36 GiB; `memory.peak` 12.41 GiB);
    - `storage.dir` 11,986 MiB in all: `cve` 8,248 MiB, `oval` 3,107 MiB, `cpe` 522 MiB, `msrc` 108 MiB (target under 12.1 GB, the 12,071 MiB the four PostgreSQL schemas held: pass, by 0.7 %);
    - `getCve` over 2,000 IDs sampled from 439,178: p50 2.37 ms, p95 3.57 ms (repeated: 1.44 ms, 2.09 ms); `listOvalByPackage` over 2,000 requests across the 18 releases: p50 1.81 ms, p95 7.57 ms (repeated: 1.83 ms, 7.51 ms); targets p95 at most 10 ms: pass;
    - `serve` memory, target under 195 MB (the 156 MB baseline plus 25%): MISS, accepted by the owner (2026-12-05): 294 MB process memory on a fresh `serve` after the CVE lists and both latency runs, 737 MB with every CPE list too, and 3,370 MB cgroup `memory.peak` on the stack's `serve` (about 2.5 GB of it page cache; process peak 1,651 MB). The baseline-equivalent set (the CVE ID list, the four advisory lists and the seven CPE lists) is 179.7 MB `podman stats`, 192.3 MB `memory.peak`, which fits (phase 4 notes);
    - `/readyz` p50 0.91 ms, p95 1.25 ms and `/v1/sources` p50 4.35 ms, p95 4.73 ms over 200 requests with 28 items enabled; with all 30, 0.88 ms, 1.06 ms and 4.38 ms, 4.93 ms.

    Its "beside PostgreSQL" and per-schema sizes go;
  - NFR-005 (line 35): the read-only role becomes a read-only mount (`:ro` in compose) plus `mode=ro&immutable=1` on every open; the role script and its passwords go;
  - FR-013 (line 23): `/readyz` is 200 when `storage.dir` is readable (a missing directory counts) and the published data of every enabled item is in a schema this build reads (O5); "the DB is reachable" goes;
  - A-001 and A-004 (lines 74, 77) become historical: they validated PostgreSQL schemas and linknamed drivers, neither of which exists.
- **`04-DOMAIN-MODEL.md`:** line 3's "each in its own PostgreSQL schema" and the "Why separate schemas" section (line 15) go; the CVE storage row (line 9) becomes one SQLite generation per enabled feed under `<storage.dir>/cve/<feed>/`, written by `LoadFile` from go-cve's fetchers and converters with the ported year and merge loops, with no go-cve `db` package; the status row (line 13) becomes the status files `<storage.dir>/status/<source>.json`, with the states unchanged. `CveDetail` and the advisory DTOs are unchanged on the wire (parity goldens).
- **`01-PROBLEM-STATEMENT.md`:** "Storage in PostgreSQL" (line 27) and the storage row (line 46) become SQLite files under `storage.dir`; the `fetch_meta` collision (line 73) stays as history.
- **`05-ARCHITECTURE-EVALUATION.md`:** CON-002 (line 8), "a service-owned status table" (line 11), "plus PostgreSQL via compose" (line 25) and data ownership (line 28): every file under `storage.dir` and the status files are this service's; no upstream schema remains.
- **`06-ARCHITECTURE.md`:**
  - the CLI table's `ingest` row (line 15): no `Prepare`, advisory lock, `NewDB` or `idle_session_timeout`; a file lock per source and one generation per item;
  - the package table: `internal/ingest` (line 26: no `internal/db` dependency; `newRedactors(httpProxy)`), `internal/source/cve` (line 32: a `store.Reader` per enabled feed over its own tables, not go-cve's `db.DB`; the empty-load rule is now "no records fetched" and "holds no records after the load", both before publish), and the `internal/db` row, which goes;
  - the repo map's `deploy/` row (line 38): no `initdb/10-roles.sh` or `sql/roles.sql`;
  - the 503 rule for SQLSTATE class 53 and 57014 (line 102) goes; 503 now means an unreadable generation, an outdated schema or a missing generation (§5);
  - the configuration table (line 215 on, line 226): `database.ingest_dsn`, `database.serve_dsn`, `database.serve_role` and the `connect_timeout` default go; `database.*` and non-empty `VULNFEED_DATABASE_*` are refused at load (D1);
  - "Database setup" (line 285 on, with "Roles", line 289, the preparation paragraph, line 309, and the connection-limit paragraph, line 301) goes whole;
  - the `cpe` and `oval` paragraphs that still describe `pgxpool` reads and goval table reads (lines 363, 374, 376, 381) go, with `TestReadsMatchUpstream` replaced by `TestReadsMatchRecorded`;
  - the `cve` store paragraph (line 383: lazy driver open, unreachable PostgreSQL, 8 concurrent `Get`s of about 60 queries) becomes: one record read per enabled feed's file, the batch fan-out of 8 (`batchConcurrency`), worker panics recovered (`recover.go`);
  - "Serve's connection bounds" (line 385 on) goes whole; the search gate (line 388) stays, without its pool arithmetic;
  - "Local deployment (compose)" (line 401 on, lines 422, 427, 431): no `postgres` service, no passwords, no first-run script; `make clean` deletes `vfdata` only; "fits 12 GiB beside PostgreSQL" goes;
  - "Security" (line 459 on, lines 480, 484): no role, connection limit or statement timeout; `serve` mounts `storage.dir` read-only and opens every file immutable. `lastError` redaction stays (`location`).
- **`08-IMPLEMENTATION-ROADMAP.md`:** the connection-bound line (line 120, "at most 44", 16 after phase 3) goes; add phase 4 as built, with its real-data comparison (`deploy/tests/compare.sh dc6c406 cve`, and `msrc`, `oval` and `cpe` again against `dc6c406`) and the measurements above, both recorded in `deploy/tests/README.md`.
- **`09-VALIDATION-PLAN.md`:**
  - TEST-001 and TEST-004 (lines 7, 10) are retired: no PostgreSQL schema or upstream driver exists. NFR-005's read-only property is now `TestStoreWritesNothing` (`cve`, `cpe`) and `internal/store` `TestReadOnlyOpenRefusesWrites`;
  - TEST-021 (line 27) is retired for `cve` as for `cpe` and `oval`: `TestNewDBName`, `TestLinknameSignatures` and `linkcheck.Signatures` are gone with the last linkname. Its successors are `TestPortMatchesUpstream`, `TestPortCoversMatchGo` and the recorded `match.golden` (`TestMatchGrid`, 4,467 lines) and `filter.golden` (`TestFilterGolden`, 9,178 lines);
  - TEST-011's, TEST-012's and TEST-014's CVE cases (lines 17, 18, 20) name tests that are gone or renamed: `TestLoadFailureKeepsRows`, `TestCursorWalk` and `TestCursorAcrossReload` (`walk_integration_test.go`), `TestFeedIDReadsMaskDisabledFeeds`, `TestCpeListsOnFixtures`, `TestListAdvisoriesOnFixtures`, `TestServeCveDisabledFeedWithOldRows`, and every `*_integration_test.go` of `cve` and `cmd/vulnfeed`. Their successors: `TestLoadFile*` (among them `TestLoadFileFetchFailureKeepsCurrent`, `TestLoadFileIteratorErrorKeepsCurrent`, `TestLoadFileEmptyFetchFails`, `TestLoadFileEmptyLoadFails`, `TestLoadFileSkipsMalformedIDs`), `TestCursorAcrossRepublish`, `TestStoreDisabledFeedNotRead`, `TestGetMasksDisabled`, `TestListAdvisoriesDisabledFeed`, `TestCpeListsKeepOnlyCveIDs`, `TestParity` (six scenarios, 1,104 requests in `internal/source/cve/testdata/parity/`, which walk every paged operation), and in `cmd/vulnfeed` `TestIngestCveFeedFailsExit3` and `TestServeCveDisabledFeedWithOldFile`;
  - the cross-module PostgreSQL tests are gone with `internal/db`: `TestServeCannotWrite`, the `Prepare` tests, `TestServeConnectTimeoutDefault`, `TestServeTooManyConnectionsIs503`, `TestServeCveStatementTimeoutIs503`, `TestServeRoleLimitKeepsIngest`, `TestServeListSourcesDatabaseDown`, `TestOnlyIngestWrites` and the database-down readiness tests. Their successors are `TestReadinessNeedsNoDatabase`, `TestServeStartsWithoutDatabase`, `TestIngestNeedsNoDatabase`, `TestRefusesDatabaseSettings` and `internal/config` `TestLoadRefusesDatabaseSettings`;
  - the phase's evidence is the CVE parity goldens, `match.golden`, `filter.golden`, the recorded oval and cpe oracles (`TestPackageReadsMatchRecorded`, `TestCveReadsMatchRecorded`, `TestReadsMatchRecorded`) and `compare.sh <old-git-ref> cve`;
  - TEST-019 (line 25): the figures above; the ones that came from PostgreSQL are history.
- **The archived scenarios this phase supersedes** (the archive is not edited):
  - `cve-source` "CVE endpoints need the database" (database down, paged, back): `cve` reads no database; an unreadable generation, an outdated schema or a missing generation answers 503, per §5, and the next request after a publish answers normally;
  - `cve-source` "A missing CVE table after the first load is a read failure" (a 500, not cached; "never loaded is still empty"): a missing or unreadable generation is a 503, never cached, and a never-published feed still reads as empty;
  - `cve-source` "A CVE load that leaves its feed empty fails", scenario "Empty download inside the insert" ("the earlier rows cannot be kept") and "Lists follow the emptied feed": a load that writes no record fails before publish and keeps the earlier generation, so a feed is never emptied;
  - `cve-source` "CVE loads record the upstream version" in "the upstream fetch metadata in the `cve` schema": the version is recorded in the generation's `meta` and the status record only; no fetch-meta stamp exists;
  - `cve-source` "Serve reads CVE data without writing" (read-only role, empty schema), "CVE endpoints answer 503 while the database is overloaded" and "CVE reads hold a bounded number of connections" (12): no role, connection or SQLSTATE; `TestStoreWritesNothing` and `TestStoreNeverLoaded` hold the read-only and never-loaded cases;
  - the PostgreSQL requirements of the other archived specs: all of `database-setup`; `local-deployment` "One command starts the API and PostgreSQL", "PostgreSQL is not published", "Passwords are required, never defaulted", "First run creates the roles", "Role passwords stay off the command line" and "Role script is safe to re-run"; `service-config` "Database connection settings", "Serve role setting" and "Connection attempts time out by default" (now refused, D1); `source-status` "Status needs the database"; and `service-health` "Readiness endpoint"'s database condition (O5).
- **ADR-001, ADR-002 and ADR-005** name `cve`'s linkname driver, schema and table reads; they change with the new ADR-009 above.

**Where phase 4 departs from this spec.** Recorded here; the sections above are not edited.

- **No `year` or `number` columns.** §3's `record(cve_id PK, year, number, …)` and §6's "ordered by (year, number)" are met by `cveid.Sort` over the stored keys in Go; the table is `record(cve_id, model, source, source_sha256)`. A record's `model` holds the feed's whole array for that CVE, as one zstd JSON array.
- **`cpe_update`, `wfn` and `seq`.** §3's `update` column is `cpe_update` (`UPDATE` is an SQL keyword); `wfn` is stored beside `uri` and `fs`, as `models.CpeBase` carries it; `seq` is kept (a choice §"Left to the builder" allows) as a per-build counter in emit order, not a rowid.
- **`recordOrder` for feed arrays.** Each feed's records for one CVE are stored in a fixed order (`recordOrder`), since go-cve's `Get` uses GORM `Find` with no `ORDER BY`; child arrays inside a record keep the converter's order. Parity compares feed arrays as multisets.
- **EUVD duplicates.** An EUVD record is stored under each of its aliases that is in the CVE form, and an EUVD record that lists one CVE twice sits in that CVE's array twice, as go-cve's alias join answers it (`TestEuvdDuplicateAliasKept`); every non-CVE alias is skipped and counted, which on real data is a large, routine count.
- **Advisory rows filtered at load.** §2's skip-and-count also applies to `advisory`: a pair whose CVE ID fails `cveid.Valid` is dropped at load and counted (`advisories`), where today's reads filtered them at answer time; the answers are unchanged (`fix-api-data-edge-cases` D1, D2). Unlike `oval`'s advisory table (phase 2 departure), no response lists a non-form CVE ID here. Rows go in with `ON CONFLICT DO NOTHING`, not `INSERT OR IGNORE`, which would also swallow CHECK failures.
- **`recover.go` kept.** §9 lists `recover.go`'s need as removed. A worker panic in `getCvesBatch` or `listCvesByCpe` still ends the process without it, so it stays, with its tests ported (`TestBatchRecoversWorkerPanic`, `TestCpePageRecoversWorkerPanic`, `TestBatchPanicIsA500`).
- **`ApplyUpstreamSettings` is a no-op** for `cve`, like `cpe`'s and `msrc`'s: go-cve reads `config.Revision` only in its `db` package and `version` command. Only `oval` still sets it (§8 names no change).
- **Redaction kept.** §4 drops `database.*` and its DSNs, but `lastError` still drops every host, port, database and role shape (`location`), because upstream and Go's net errors still carry them; only the by-value database password went, with the DSN it came from.
- **`make clean`, not `make clean-all`.** §7 names `make clean-all`; the target is `make clean`, which now deletes `vfdata` only. An older deployment's `vulnfeed-local_pgdata` is no longer in the compose file, so `down -v` leaves it; `deploy/README.md` says to remove it by hand.
- **D1, refusal of PostgreSQL settings** (owner decision, phase 4). §7 refuses a config file that sets `database.*`. The build also refuses a bare `database` key and any non-empty `VULNFEED_DATABASE_INGEST_DSN`, `VULNFEED_DATABASE_SERVE_DSN` or `VULNFEED_DATABASE_SERVE_ROLE`; an empty variable counts as unset, as for every `VULNFEED_*` variable. The error names the first key in sorted order, never its value, and both commands exit 2: `<key>: PostgreSQL is no longer used; vulnfeed keeps all data in storage.dir. Remove the database settings and run vulnfeed ingest for each source`. Cost if wrong: an operator with an old compose environment removes the variables.
- **D2, the driver version** (owner decision, phase 4). `modernc.org/sqlite` v1.63.0 (tagged 2026-11-22, commit 65d59984), bundling SQLite 3.54.1, with `modernc.org/libc` v1.80.1 as its go.mod requires. It is the newest tag at least 7 days old on 2026-12-05 with no reported regression (v1.64.0, 2026-12-01, was too new). Every `TestQueryPlans` passed unchanged on 3.54.1. `fileURI` always builds `file:` URIs, which this driver hands to SQLite whole, so `mode=ro&immutable=1` applies (`TestReadOnlyOpenRefusesWrites`). An open issue against v1.60.1 (GitHub mirror #19, a parse failure on windows/amd64 under load during `ALTER TABLE`) does not touch this use; recheck it before the next driver bump.
- **The `/v1/sources` 503 texts** no longer say "database": `source status is unavailable: storage.dir is not configured` and `… the status files in storage.dir cannot be read`. Neither is in the OpenAPI document. The `/readyz` 503 detail (`database is unreachable`) and the modules' `ErrUnavailable` texts (`the CVE database is unavailable`, …) stay byte for byte (O5 allows the description only).
- **A mount error** is the usage error `source module <name>: <err>`, not `database.serve_dsn (<module>): <err>`.
- **Upgrade notes.** The old `meta.source_status` fallback is gone with PostgreSQL, so an item whose last outcome was recorded only there reads `never-loaded`; one recorded in a status file since phase 0 reads `unavailable` with `the data now lives in storage.dir; run vulnfeed ingest <source>` until its source loads (`README.md`, `deploy/README.md`).

**Phase 4 notes.** Choices and rulings taken while building phase 4 that the sections above leave open or that later phases must keep.

- **`nvd` CPE rows: skip and count** (owner decision 2026-12-05, phase 3 notes above). Unchanged here; the full `ingest all` on this build stored 2,124,047 `nvd` rows and skipped 1 (`skipped_unstorable` 1, the `hucommerce` CPE), and `vuls` 506 rows, none skipped. The count stays in the load log only; a status field covering every source's skip counts (cpe's unstorable rows, oval's non-form CVE IDs, cve's malformed IDs and aliases) is a deferred follow-up with its own spec.
- **Upstream crashes outside the run** (ruling F13). go-cve's `nvd.Convert` and `mitre.Convert` run `convertToModel` on worker goroutines and give up after ten minutes, closing the channels those workers send on; a panic there, or the timeout, ends the process outside skip-and-flag, as it did on PostgreSQL. No input known to panic has been found, so nothing pre-validates the trees (`fetch.go`'s header). Cost if wrong: one odd NVD or MITRE file ends `ingest cve` for every source; revisit if one is found.
- **NVD source records.** A CVE stores its NVD API item as published only when exactly one `nvd` record with a tree file reached it; one reached twice, or with no file, stores NULL and is counted (`nvd records stored without their source`). The full ingests counted none: neither run's log has a `nvd records stored without their source` line (2026-12-05).
- **Known upstream divergence kept.** go-cve's MITRE fetcher reads a KEV entry's date from `date_added` (`fetcher/mitre/types.go`) while the records carry `dateAdded`, so the date falls back to `1000-01-01`. The goldens record today's behaviour; fixing it is a separate change.
- **CPE rows keyed by their stored columns.** `cpe_row` is keyed by each `CpeBase`'s own part, vendor and product, never re-derived from its URI, as `cpe_rows.go` read them on PostgreSQL. `TestCpePathMatchesPerCVEPath` takes upstream's `GetByCpeURI` (candidates by stored key, then the filter) as its reference, because the fixtures hold rows under keys upstream never writes; on upstream-written data the two coincide.
- **The upstream oracles are recorded goldens.** goval's and go-cpe's read oracles became `reads.golden` replays before the driver switch (as the phase 2 and 3 notes required), go-cve's CPE matching and filter became `match.golden` and `filter.golden`, all recorded through the upstream code before it became unlinkable. Re-recording one on an upstream bump happens outside this tree: from a throwaway worktree at `ab8406a` (the last commit with the oval and cpe recorders) or a throwaway module that links the upstream `db` package, and for go-cve's two, which need the unexported `match`, `isSamePartVendorProduct` and `filterCveDetailByCpeURI`, a throwaway module that linknames them, after the recorders at `2169981`. `.claude/rules/upstream-{oval,cpe,cve}.md` give the steps. The oval recorder sorts goval's unspecified-order arrays before writing, so a re-recording must be byte-stable.
- **`go mod tidy`'s indirect lines.** The tidy after removing PostgreSQL and testcontainers added `github.com/rogpeppe/go-internal v1.14.1 // indirect`, and the driver switch added `gopkg.in/check.v1 // indirect` (a test dependency of `gopkg.in/yaml.v2`'s own tests). Neither is a chosen dependency, and neither is linked into a binary or test binary of this module.
- **The list cache's `At`/`Seq` stamp.** `cache.Stamp.At`, `Seq`, `StampFunc` and `Get`, the PostgreSQL-era fetch-time stamp, have no module user left; both `cve` and `cpe` stamp with `Gen` and `Order`. Removing them is a follow-up.
- **`serve` memory: MISS, accepted by the owner (2026-12-05).** TEST-019's `serve` target, under 195 MB (the 156 MB baseline plus 25%, Verification), was missed as measured: 294 MB process memory on a fresh `serve` after the CVE lists and both latency runs, 737 MB with every CPE list too, and 3,370 MB cgroup `memory.peak` on the stack's `serve` (about 2.5 GB of it page cache; process peak 1,651 MB). The owner accepted it as measured: "accept this speed and the cache as it is; if it becomes a performance issue later, come back to it." Context: the baseline-equivalent set (the CVE ID list, the four advisory lists and the seven CPE lists) is 179.7 MB `podman stats`, 192.3 MB `memory.peak`, which fits; the growth beyond it comes from the OVAL latency run (about 70 to 85 MB, not Go garbage, which fits SQLite's per-connection page caches; UNVERIFIED, no heap profile), the CPE caches (their own 512 MB budget, O6) and page cache, which on SQLite lands in `serve`'s cgroup. There is no crash risk: `serve` has no `mem_limit`, and its `GOMEMLIMIT` is a soft 1GiB. The plan's retry with a lower `cache_size` could not run, because the Reader's URI is fixed in code; it is a specified follow-up (below).
- **Per-module views.** `cve`'s `view` block repeats `cpe`'s shape (acquire, stamp, release), as the plan prescribes per module. A generic view in `internal/store` across `msrc`, `oval`, `cpe` and `cve` is a follow-up refactor.

**Follow-ups after phase 4** (not in this change):

- `.claude/hooks/`: the port check still names 5432, and the SessionStart hook still exports `DOCKER_HOST` and `TESTCONTAINERS_RYUK_DISABLED` for testcontainers, which nothing uses (`session-start.sh`, `hooks/test/run.sh`, `.claude/rules/hooks.md`);
- a way to re-record the goval, go-cpe and go-cve oracles inside the tree on an upstream bump, now that their `db` packages cannot link beside `modernc.org/sqlite` (today: a throwaway worktree or module, above);
- the `/readyz` 503 detail text (`database is unreachable`), kept by O5;
- a status field for every source's skip counts (owner, 2026-12-05);
- **`serve` memory** (owner's acceptance, 2026-12-05; trigger: a deployment with a hard memory limit, or a performance problem): an explicit smaller SQLite `cache_size` on the read-only open, at `internal/store/reader.go:320`, for example `_pragma=cache_size(-512)` as a named constant beside `readConns`, with a test that each pooled connection reports it (`PRAGMA cache_size`). Then re-measure `serve`'s process memory after the CVE lists and both latency runs against 195 MB, with the CPE caches counted against their own 512 MB budget (O6), page cache recorded but not gated, and p95 at most 10 ms kept; `listOvalByPackage`'s p95 of 7.57 ms is the closest to its limit;
- `deploy/tests/compare.sh` line 1075, cosmetic: when the outcome request differs, the listing reads `out-*/outcome.status`, which does not exist (a "No such file or directory" on stderr); the count is right;
- stale PostgreSQL wording in code comments and CI comments (`internal/status` `movedText` and `Item.Published`, `.github/workflows/ci.yml`), and the unused `cache` stamp fields above.

## Risks

- **sqlc in CI (resolved, first CI run pending).** The pinned sqlc v1.31.1 builds and runs with `CGO_ENABLED=0` (`go tool -modfile=tools/sqlc/go.mod sqlc version`, and `make sqlc-check` with `CGO_ENABLED=0` in a Linux `golang:1.27.4-trixie` container, both exit 0), so no C toolchain is needed. CI job `sqlc` runs `make sqlc-check`, which also fails on an untracked generated file. (Phase 1's pathspec `internal/source/*/sqlitedb` matched no file, so its `git diff --exit-code` could never fail; the pathspec is now `internal/source/*/sqlitedb/*`, proven to fail on a staged stale file and on an untracked one.) The job itself is UNVERIFIED until the owner's first push runs it. If it ever cannot build sqlc, CI skips the regeneration check and `make check` keeps it locally.
- **The SQLite driver lags until phase 4** (glebarez bundles 3.41.2). Every feature used, STRICT and `WITHOUT ROWID` included, exists in 3.41. Nothing newer may be used before phase 4.
- **Windows file semantics** (not a supported runtime). The design never renames over an open file. Whether glebarez or modernc opens files with delete sharing is UNVERIFIED, so a failed GC delete is retried, never fatal.
- **`serve` memory with about 30 open files** (8 + 3 + up to about 18 + 1) at 4 connections each. SQLite's page cache is per connection (default 2 MiB). It is measured in phase 4; a lower `cache_size` is the knob. Phase 4 measured it: MISS against the 195 MB target, accepted by the owner on 2026-12-05 (phase 4 notes); the lower `cache_size` is a specified follow-up, for a deployment with a hard memory limit or a performance problem.
- **Ported matching drifts from upstream.** Hash tests per ported function, as for the Fedora and Ubuntu ports.
- **Disk during a reload.** A new generation exists beside the live one, briefly holding two copies of an item. At most one extra NVD-sized file (about 1 GiB with compressed records, estimated).

## Left to the builder

These are minor calls: a builder may change them without the owner, if nothing above changes.

- Batch sizes per write transaction.
- The exact zstd level.
- Whether `cpe_row` keeps `seq` or uses a rowid.
- Index names.
- The status file's JSON field order.
- The test fixture set for parity, drawn from today's `testdata/`.
- Generation name format beyond "sorts by time, unique".
- Whether `meta` also records per-table counts.
- How `store.Reader` signals a reopen to the list cache, provided the stamp rule in §5 holds.

## Open questions

None at this time. Any decision raised in implementation (a target in Verification missed, or a parity difference that cannot be removed) stops for the owner.
