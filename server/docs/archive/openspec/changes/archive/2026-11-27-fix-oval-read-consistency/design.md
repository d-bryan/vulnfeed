# Design

## Context

See `proposal.md` (Why, What Changes) for the motivation and scope, and `specs/oval-source/spec.md` for the behaviour. This section covers only the state that shapes the approach. Upstream is read at goval-dictionary v0.15.3 (CON-003) from the module cache (`$GOMODCACHE/github.com/vulsio/goval-dictionary@v0.15.3`), with gorm v1.25.7, gorm.io/driver/postgres v1.5.7 and pgx v5.13.0 as pinned in `go.mod`.

- **How goval writes a root.** `InsertOval` (`db/rdb.go:409-520`) opens one transaction. It finds the old root, deletes its definitions' advisories with `Select(clause.Associations).Unscoped().Delete` (`:444-457`), then the definitions the same way (`:459-462`), then the root (`:465`). It inserts the new root and its rows and returns `tx.Commit().Error`. Every row ID changes on every load. The root's `Timestamp` is whatever the build set: every `glue_*.go` sets `time.Now()` (for example `glue_redhat.go:54`), so it changes on every load. GORM stores it as `timestamptz` (`gorm.io/driver/postgres@v1.5.7/postgres.go:235-239`). Loads of the `oval` source never overlap, because each run holds the source's advisory lock (`internal/ingest/lock.go:25`, `run.go:73`).
- **How we read a root today, each statement on its own under READ COMMITTED:**
  - `PackagePage` (`internal/source/oval/pages.go:52-74`) runs the ID query on the pgx pool (`:79-126`), then `loadDefinitions` (`:131-180`): a GORM `Find` by row ID plus seven or eight `Preload` statements over `database/sql` on the same pool (`:184-205`). If a definition is missing between the two reads, it is left out silently (`:175`), while the cursor comes from the ID list (`:65`).
  - `ByCve` (`store.go:148-161`) calls goval's `GetByCveID` (`db/rdb.go:248-301`): a `Find` with joins, then the same preloads.
  - `Advisories` (`lists.go:156-187`) reads the stamp with `GetLastModified` (`db/rdb.go:546-564`). It then builds the list under that stamp: goval's `GetAdvisories` (`db/rdb.go:303-407`, a `Find` and two or three preloads), or, for Debian, our own single statement (`debian_advisories.go:25-74`).

  A commit that lands between two of these statements produces the CR-012 failures: definitions with no packages or CVEs, a short page that still carries a `nextCursor`, or an advisory list cached under a stamp from another load.
- **Why components are left behind (CR-014, traced, not yet run).** For a has-many association, gorm's `DeleteBeforeAssociations` (`callbacks/delete.go:44-75`) builds the nested delete from `reflect.New(rel.FieldSchema.ModelType)`, an empty model. So the `Resolution → Components` condition is `IN ()`: `GetIdentityFieldValuesMap` skips zero keys (`schema/utils.go:123-132`), and `withoutConditions` then skips the delete (`delete.go:67-75`). Only `models/redhat/redhat.go:71-91` fills resolutions and components. Our Red Hat fixture holds them (`testdata/feeds/redhat/rhel-9-including-unpatched.oval.xml`); the RHSA file holds none.
- **Definition IDs (CR-044).** The page key is `definitionId` alone (`pages.go:37-41`), and `api.Paginate` resumes strictly after the key (`internal/api/page.go:74`). ADR-005's OVAL bullet states "`definitionId` is unique within a root, so the cursor resumes after a reload". `add-oval-module` D16 measured that once (525,486 definitions, 525,486 distinct (root, `definitionId`) pairs), and nothing enforces it. Red Hat's converter keeps only the first definition of each ID; Debian's does not (`models/debian/debian.go:19-60`). goval deduplicates SUSE answers by `DefinitionID` (`db/rdb.go:236-241`, `:290-295`). `definitions()` deduplicates by row ID and orders by `definitionId`, then row ID (`store.go:168-188`).
- **PostgreSQL REPEATABLE READ.** A transaction sees one snapshot taken at its first statement that is not transaction control, and read-only transactions never get serialization failures (PostgreSQL docs, "13.2.2. Repeatable Read Isolation Level", read through Context7 on 2026-11-26). GORM's `(*DB).Begin(opts ...*sql.TxOptions)` (`gorm@v1.25.7/finisher_api.go:662-687`) begins on the `database/sql` pool. pgx's stdlib maps `sql.LevelRepeatableRead` and `ReadOnly` to `pgx.RepeatableRead` and `pgx.ReadOnly` (`pgx/v5@v5.13.0/stdlib/sql.go:481-490`).

## Goals / Non-Goals

**Goals:**
- Every OVAL answer comes from one load of each root it reads (spec, "OVAL reads see each root from one load").
- `listOvalByPackage`'s cursor key is unique within a root because the load enforces it (spec, "An OVAL load with a repeated definition ID fails").
- Find out by test whether reloads leave orphan rows, and bring the result to the owner (CR-014).

**Non-Goals:**
- Changing goval, or asking for a change (no upstream engagement).
- Changing the OpenAPI output. Cursors stay opaque `definitionId` keys, and no schema changes.
- Consistency across roots. A SUSE release's service packs are separate roots and stay separate transactions (spec scenario "SUSE service pack fails part way").
- Consistency across the pages of a walk. A reload during a walk may skip or repeat the items it changed (`02-REQUIREMENTS.md`, "Mid-walk re-ingest"; spec pagination, "Cursors survive a re-ingest").
- Pool size, timeouts and 503 for overload (`bound-serve-database-access`); empty-load floors (`guard-empty-loads`).

## Decisions

### D1. A package page reads in one read-only REPEATABLE READ transaction (CR-012)

`PackagePage` opens one transaction through GORM: `Begin(&sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})`. It runs the matching-ID query and every statement of `loadDefinitions` on that transaction's connection, so all of them see the snapshot that the ID query, the first statement, takes. The transaction is always rolled back, because it wrote nothing.
- Unchanged: the queries, the preloads, the Red Hat filter and the `neverLoaded` handling. A 42P01 aborts the transaction and still answers an empty page.
- Because the snapshot holds every key's definition, a page that returns a `nextCursor` holds `limit` items. The "left out" branch (`pages.go:175`) becomes unreachable; it stays as a defensive skip with its comment corrected.
- Owner: `oval` module (`pages.go`). Role: `serve`'s read-only role. `TestPackagePagesMatchUpstream` keeps holding the walks to `GetByPackName`.

*Alternatives:*
- **SERIALIZABLE READ ONLY DEFERRABLE.** It gives the same guarantee for a read-only transaction, but may wait for a safe snapshot. Not needed.
- **Detect missing rows and retry.** This catches a short page, but not a `Find` that ran before the commit with preloads after it: the old row IDs are gone after the commit, so the preloads come back empty with nothing to count against.
- **One SQL statement with JSON aggregation in place of GORM's preloads.** It rewrites goval's model loading and couples us to every child table. Rejected.

### D2. `listOvalByCve` gets our own snapshot read (owner decision O1 a, 2026-11-26)

**(a), chosen: our own snapshot read.** `ByCve` reads the IDs of the release's definitions whose advisory names the CVE. The query joins `roots` (family, release), `definitions`, `advisories` and `cves` (`cves.cve_id = $3`), as `GetByCveID` does (`db/rdb.go:255-259`). It then loads them with the same `loadDefinitions` as D1, inside the same kind of transaction.
- Release normalised with `normalizeRelease`; `arch` cleared outside amazon, oracle and fedora; Red Hat's packages filtered. The result goes through `definitions()`.
- Names come from `table.go`, which already has every column needed.
- `TestCveLookupMatchesUpstream` holds every CVE of every fixture root, with and without each arch, equal to `definitions(GetByCveID(...))` (spec scenario "Same as upstream").
- This adds a sixth kind of read of upstream tables, which ADR-001 and ADR-005 record as bounded couplings (doc updates below).
- goval deduplicates SUSE answers by `DefinitionID` and we deduplicate by row ID. These agree because D4 makes `definitionId` unique per root.

**(b), not chosen: a stamp check around goval's read.** Read `GetLastModified` before and after `GetByCveID`, and retry once when the two differ, as D3 does for the advisory builds. No new coupling, and less code. It is sound for the reasons in D3. Its test can only commit a reload between goval's call and the second stamp read: it cannot reach inside `GetByCveID`, whose `*gorm.DB` is unexported. So the test shows that the retry works, not that a torn read is caught.

**(c): rejected under both.** Our own snapshot read for the advisory builds too. It would port the per-family rules of `GetAdvisories` (`db/rdb.go:303-407`, about 100 lines) and add one more coupling.

Why (a) was recommended and chosen:
- It is the stronger guarantee: no reliance on stamps and no retry path.
- It reuses D1's machinery.
- Its read-during-reload test commits a reload between the ID query and the GORM load, exactly where a tear happens.
- The proposal recommended the same.

With (a), `ByCve` gets the D5 hook and `TestCveLookupDuringReload`, and the doc updates below include the CVE read.

### D3. Advisory builds check the stamp and retry once (CR-012; part of O1)

`Advisories` already reads the root's stamp before it builds. After the build, it reads the stamp again.
- If they are equal, the list is kept under that stamp, as today.
- If they differ, nothing is cached, and the build runs once more under the new stamp, checked the same way.
- If the second check also fails, the request answers 503 (`ErrUnavailable`) and logs a warning naming the release. Nothing is cached.

This applies to goval's `GetAdvisories` and to the Debian read. The Debian read is one statement, but its stamp can belong to another load.

Why a stamp comparison detects every commit of the root between the two reads:
- `InsertOval` replaces a root in one transaction.
- Each load sets a new `Timestamp`, stored to the microsecond.
- Loads of `oval` never overlap.

So two equal readings bracket no commit of that root. `TestLoadStampsEachReload` pins the "new `Timestamp` per load" premise. The two-in-a-row case needs two commits of the same root within one build: the largest build took 0.62 s (ADR-005), and every load fetches before it writes. 503 is the existing answer for a transient read condition, and clients retry it. This follows from the proposal's plan and the spec; it is not raised as a decision. The singleflight key already carries the stamp (`lists.go:75`), so a retried build under a new stamp is a new flight.

### D4. Each root's definition IDs are checked at load, before any write (CR-044)

In `load`, after the build and the D6 count, and before the first `InsertOval`, each root's `DefinitionID`s go into a set. The first repeat fails the load with `definition <id> appears twice in oval <family> <release> (release <root release>)`. Nothing is written, so the release keeps its earlier rows and is recorded `unavailable` (ADR-006). The check covers every root the build returns, because every root is written. The same ID in two roots, such as two SUSE service packs, is allowed. Owner: `oval` module (`load.go`), a pure check that needs no database role.

This is settled by an accepted ADR and by project convention, so it is not raised:
- **ADR-005** builds the OVAL cursor on "`definitionId` is unique within a root". Making that true keeps the ADR's basis; changing the key would not.
- **`add-oval-module` D6** ("Empty loads fail", `load.go:73-78`) turns an upstream data condition that would break our guarantees into a recorded failure before any write.
- **`msrc`** fails a load on a duplicate ID and keeps the earlier rows (TEST-011, `TestLoadFailureKeepsRows`).
- **The measured data** has no repeats (D16), so no current release starts failing.

*Alternatives:*
- **Warn and load.** ADR-005's premise would then be false for that root, and a repeat on a page boundary would be skipped.
- **Break ties by row ID in the cursor key.** Row IDs change on every load, so a cursor held across a reload would repeat its boundary definition, for a definition the reload did not change. That weakens "Cursors survive a re-ingest". It also still disagrees with goval's SUSE deduplication.
- **Keep the first and drop the rest, as Red Hat's converter does.** This changes the feed's content, against "Values are as the feed states them" (spec, "OVAL definition fields").

*Fixture:* the proposal's "add a duplicate to the equivalence fixture" becomes a load fixture: `debian/12`'s sample with one definition repeated, built in the test. Under D4 such a root can never reach the database the equivalence test reads. A unit test covers the pure check, including the same ID in two roots.

### D5. Read-during-reload tests use a test hook on the store

The precedent is `msrc`'s `beforeCommit` (`internal/source/msrc/source.go:42-45`, `load.go:130-131`). `Store` gets two package-private hook fields, both nil in production:
- `betweenReads`, run after the ID query and before the GORM load, in pages and in `ByCve`;
- `afterAdvisoryBuild`, run between a build and the stamp check.

The tests set a hook that reloads the same release synchronously through `mustLoadItem`. The reload commits on its own connection while the request is in flight.
- `TestPackagePageDuringReload` and `TestCveLookupDuringReload` assert the answer equals the one taken before the reload.
- `TestAdvisoriesDuringReload` asserts the answer equals one load's list, and that the next request answers from the new load.

The tests are written first and run red against today's code: empty `affectedPackages`, or a short page with a cursor. (Under the unchosen (b), the CVE test could only have committed after `GetByCveID`.)

### D6. CR-014: confirm by test, then the owner decides (owner decision 2026-11-26)

`TestReloadOrphans` loads every fixture family as `loadEveryFamily` does, reloads each one, and counts, as the ingest role, the child rows whose parent row is gone, for each parent-child relation in goval's models:
- `definitions → roots`;
- `packages`, `references`, `advisories` and `debians` → `definitions`;
- `cves`, `bugzillas`, `resolutions` and `cpes` → `advisories`;
- `components → resolutions`.

Names come from the models, as in `table.go`. This covers more than the proposal's "`redhat/9` twice, components" at no extra cost, so the owner decides on the full picture. The trace predicts orphans in `components` only, as many as the first Red Hat load stored.

Until the owner decides, the test fails when any orphan exists and logs the counts per table. Apply then **pauses** with the result. The three branches, each fully planned in `tasks.md`:

- **A, delete the orphans (if confirmed and chosen).** After the `InsertOval` loop and before the final `UpsertFetchMeta`, `load` deletes, as the ingest (migrating) role, the rows of each orphaned table whose parent is gone (expected: `components` with no `resolutions` row). It uses a pgx connection on the load's source DSN, and names from `table.go`, which gains `resolutions` and `components`. It runs on every family's load. That is cheap (`idx_component_resolution_id`) and also clears the orphans earlier loads left. A failure fails the item, as a failed `UpsertFetchMeta` after the inserts already does (`load.go:86-89`). This is a new bounded coupling under ADR-001, a write in goval's tables beyond its API. Its guards:
  - `TestReloadOrphans`, which then asserts zero;
  - a test that every reachable component survives: the Red Hat answers through pages and `ByCve` are equal before and after a reload;
  - `TestOvalTableNames`, extended.

  The delta spec gains a scenario "Reload leaves no orphan rows" under a MODIFIED "An OVAL release load replaces that release's definitions".
- **B, record a known limit (if confirmed and chosen).** No code. The test becomes a characterization test: it asserts that the orphan count equals the previous load's component count, so a goval or gorm bump that changes the behaviour fails it and prompts a revisit. The limit and its growth per load are recorded through the `sync-docs` follow-up.
- **C, refuted (no orphans).** The test stays as a guard asserting zero. CR-014 is recorded as refuted in the archive summary. No owner choice is left, but apply still reports the result at the pause.

### D7. Upstream functions, modules and roles

| Piece | Upstream function, verified at the pinned version | Module, file | Role |
|---|---|---|---|
| Package pages (D1) | none at run time; held to `GetByPackName` (`db/rdb.go:191`) | `oval`, `pages.go` | `serve`, read-only |
| CVE lookup (D2 a) | none at run time; held to `GetByCveID` (`db/rdb.go:248`) | `oval`, `store.go`/`pages.go` | `serve`, read-only |
| Advisory builds (D3) | `GetLastModified` (`db/rdb.go:546`), `GetAdvisories` (`db/rdb.go:303`) | `oval`, `lists.go` | `serve`, read-only |
| ID check (D4) | none; runs before `InsertOval` (`db/rdb.go:409`) | `oval`, `load.go` | none (no database access) |
| Orphan delete (D6 A only) | none; runs after `InsertOval` | `oval`, `load.go`, `table.go` | `ingest`, migrating |
| Transactions | gorm `(*DB).Begin` (v1.25.7); `database/sql` `TxOptions`, `LevelRepeatableRead`; pgx stdlib `BeginTx` (v5.13.0) | `oval` | `serve`, read-only |

No version, flag or configuration key is added. Nothing here is `UNVERIFIED`; the CR-014 outcome is open until the test runs (D6).

### D8. Check against the accepted ADRs

- **ADR-001:** no change of decision. D2 (a) adds a read, and D6 A would add a write, to the bounded-coupling list. Both are amendments of the kind `add-oval-module` O4 and O9 made, recorded through `sync-docs`. Neither supersedes the ADR.
- **ADR-005:** the cursor key is unchanged. D4 makes its OVAL premise enforced.
- **ADR-006:** a failed check keeps the earlier rows and flags the item.
- **ADR-003 and ADR-004:** DTOs and OpenAPI are unchanged.
- **ADR-002, ADR-007 and ADR-008:** untouched.

## Risks / Trade-offs

- **[A page or CVE read now holds one pool connection for all its statements]** (D1, D2 a). Before, they could spread over connections. The worst measured page is 0.157 s warm. → Shared with `bound-serve-database-access`, which sizes the pool and sets `statement_timeout`. If it adds `idle_in_transaction_session_timeout`, the transaction never idles between statements, so the two do not conflict. Whichever change lands second checks this.
- **[A REPEATABLE READ snapshot keeps old row versions for the length of a request]** → It lasts milliseconds. Vacuum is only delayed.
- **[The stamp check relies on a new `Timestamp` per load]** (D3) → `TestLoadStampsEachReload`. The glue sets `time.Now()`, and a goval bump that ported glue differently would fail the test.
- **[A future feed repeats a definition ID, and that release stops loading]** (D4) → It keeps its earlier rows and shows `unavailable` with the ID in `/v1/sources`. To reverse, switch D4 to keep-first.
- **[`TestCveLookupMatchesUpstream` and SUSE]** (D2 a) → Equality for SUSE depends on D4. Rows loaded before this change were measured unique (D16).
- **[Shared files with sibling changes]:**
  - `load.go` with `guard-empty-loads` (the same spot after the build and before the write: CR-013's package floor beside D4's check);
  - `store.go` with `bound-serve-database-access` (error mapping, pool) and `fix-api-data-edge-cases` (if it touches OVAL DTO mapping);
  - `pages.go` with `harden-deployment-config` (the CR-045 licence header only).

  → Whichever lands second rebases; no behaviour overlaps.
- **[D6 A writes goval's tables outside its API]** → Only if the owner chooses it. Guarded by the three tests named in D6, and recorded under ADR-001.

## Migration Plan

No schema, configuration or OpenAPI change: `go run ./cmd/vulnfeed spec` leaves `api/` unchanged. Deploying needs nothing beyond the new binary. Under D6 A, the first load of each release after the upgrade also clears the orphans earlier loads left. Rollback is a revert. Under D6 A, rows already deleted stay deleted, which is harmless because nothing reads them.

## Doc updates this change implies (for `sync-docs-fix-oval-read-consistency`; never edited here)

Updated at apply (task 7.5) with what was built: D6 branch A (owner decision O2, 2026-11-27) and the tests as written.

- **`02-REQUIREMENTS.md`, "Exceptions, data ownership and race cases"** (line 65, "Concurrent ingest and serve"): replace "Readers see a root either old or new" with how it is made true:
  - one REPEATABLE READ, read-only snapshot per package page and per CVE lookup (O1 a; `internal/source/oval/pages.go`, `snapshot`; `TestPackagePageDuringReload`, `TestCveLookupDuringReload`);
  - the stamp check on advisory builds, one rebuild, then 503 (`lists.go`, `Advisories`; `TestAdvisoriesDuringReload`, `TestAdvisoryStampCheck`).

  Add the repeated-definition-ID load failure (`load.go`, `uniqueDefinitionIDs`; `TestLoadRepeatedDefinitionIDFails`), and that a load deletes the components a reload leaves behind (`load.go`, `deleteOrphanComponents`; `TestReloadOrphans`).
- **`06-ARCHITECTURE.md`:**
  - the `oval` reads list (around line 327): the snapshot transaction (`pages.go`), and the CVE lookup, now our own read in that snapshot instead of goval's `GetByCveID` (O1 a; `Store.ByCve`, `cveDefinitions`). The CVE lookup now runs on the oval read pool (`db.PoolConns` = 4), not through the driver; goval's driver keeps only the stamp reads and `GetAdvisories`;
  - "Consistency" (line 369): the same, plus the advisory stamp check;
  - the `oval` load sequence: the definition-ID check before the first `InsertOval`, and the orphan-components delete after the last.
- **ADR-001, "Our code also reads upstream tables directly":**
  - an "OVAL CVE lookup" read (O1 a; `pages.go`, `cveDefinitions`, names from `table.go`) and `TestCveLookupMatchesUpstream` and `TestCveLookupDuringReload` in the risks and validation lists;
  - a new **write** in goval's tables outside goval's API (O2 A): "OVAL orphan cleanup", `ingest` as the migrating role, `load.go` `deleteOrphanComponents`, deleting `components` rows whose `resolutions` row is gone, after each load's `InsertOval` loop. Its cause (gorm v1.25.7 `DeleteBeforeAssociations` skips the nested has-many delete from `InsertOval`'s `Select(clause.Associations)`) and its guards: `TestReloadOrphans`, `TestReloadKeepsReachableComponents`, `TestOvalTableNames` (which now names `resolutions` and `components`). An amendment of the bounded-coupling list, not a supersession.
- **ADR-005, OVAL bullet:** "`definitionId` is unique within a root" becomes "enforced at load (`fix-oval-read-consistency` D4; `uniqueDefinitionIDs`, `TestUniqueDefinitionIDs`, `TestLoadRepeatedDefinitionIDFails`)". The Consequences count of read kinds rises from five to six. Add the new tests to the validation line, and amend the Status line.
- **`09-VALIDATION-PLAN.md`:**
  - TEST-011, OVAL case: the repeated-ID load failure (`TestLoadRepeatedDefinitionIDFails`; `cmd/vulnfeed` `TestIngestOvalRepeatedDefinitionIDExit1`, exit 1);
  - TEST-012, OVAL case: `TestPackagePageDuringReload`, `TestCveLookupDuringReload`, `TestAdvisoriesDuringReload`, and `TestCveLookupMatchesUpstream` beside `TestPackagePagesMatchUpstream`;
  - CR-014: confirmed (4 orphan `components` per Red Hat fixture reload, equal to the components the load stored) and fixed by the orphan delete (`TestReloadOrphans` asserts zero).
- **`CLAUDE.md` and `openspec/config.yaml` OVAL invariants and bump checklist:**
  - the snapshot reads (`pages.go`, `snapshot`): package pages and CVE lookup;
  - the CVE read and its tests (O1 a): `TestCveLookupMatchesUpstream`, `TestCveLookupDuringReload`; the module now reads goval's tables in three places (Debian's advisories in `debian_advisories.go`; package pages and CVE lookup in `pages.go`) and writes them in one (`load.go`);
  - the stamp-check premise and `TestLoadStampsEachReload`;
  - the definition-ID check (`TestUniqueDefinitionIDs`, `TestLoadRepeatedDefinitionIDFails`);
  - the cleanup write (O2 A) and its tests (`TestReloadOrphans`, `TestReloadKeepsReachableComponents`, `TestOvalTableNames`); on a goval or gorm bump, `TestReloadOrphans` shows whether the nested delete still skips components.

## Owner decisions

- **O1, CR-012 read strategy for goval-driver reads: decided 2026-11-26, (a) "Snapshot + stamp"**: our own snapshot read for `listOvalByCve` (D2) and a stamp check with one retry for the advisory builds, then 503 (D3). Not chosen: (b), stamp check and retry for both; (c), our own reads for the advisory builds too. Raised because it adds a bounded coupling under ADR-001/ADR-005, which no document settles; every earlier read of goval's tables was an owner decision (O4, O9).
- **O2, CR-014 orphan rows: decided 2026-11-26: confirm with a test first.** The choice between deleting the orphans (D6 A, a new ADR-001 coupling) and recording a known limit (D6 B) is **deferred to apply**, where the test result decides whether it arises; apply pauses there.
  - **Decided 2026-11-27 (owner, at apply): A, delete the orphans.** `TestReloadOrphans` confirmed the trace: after a reload of every fixture family, `components` held 4 orphans of 8 rows, equal to the 4 components the first load stored (all from the Red Hat v2 fixture); every other relation held 0. Not chosen: B (known limit). C (refuted) did not arise.
- **CR-044: not raised.** Settled by ADR-005's premise, `add-oval-module` D6 and `msrc`'s duplicate-ID precedent (D4).

## Open Questions

- No Q- ID is touched (Q-001 to Q-010 checked).
- **New and deferred, answered at apply by `TestReloadOrphans`:** do reloads leave orphan rows, and in which tables (D6)? **Answered 2026-11-27:** yes, in `components` only (4 per reload of the Red Hat fixture, equal to the components the load stored); resolved by O2 A.

## Apply notes

- **Owner answer at the pause (O2):** A, delete the orphan components, decided 2026-11-27 after `TestReloadOrphans` showed 4 orphans of 4 components per reload (Owner decisions above). Tasks 1.4 (branch B, known limit) and 1.5 (branch C, refuted) were not taken and are ticked as such.
- **New bounded write in goval's tables (for the ADR-001 amendment the sync-docs follow-up carries; ADR-001 itself is not edited here).** `load.go`, `deleteOrphanComponents`: after each load's `InsertOval` loop and before the final `UpsertFetchMeta`, the ingest role deletes the `components` rows whose `resolutions` row is gone. It goes through its own pgx connection on the source DSN, with names from `table.go`. This is a write outside goval's API. It runs on every family's load, and a failure fails the item. Its guards are `TestReloadOrphans` (now asserting zero across all ten parent-child relations of goval's models), `TestReloadKeepsReachableComponents` (70 Red Hat answers, reaching 14 components, are equal before and after a reload) and `TestOvalTableNames`.
- **`TestReloadOrphans` covers every relation of D6:** `definitions`, `packages`, `references`, `advisories`, `debians`, `cves`, `bugzillas`, `resolutions`, `cpes` and `components`. Table and column names come from goval's models through gorm's schema parser.
- **Nested list order is compared as a set in the new equality tests.** A definition's packages, references, CVEs, bugzillas, resolutions (with their components) and CPEs come from preloads with no `ORDER BY`, in goval and in our reads alike. Their order is not specified, and it differed between two loads of the same Red Hat fixture. `TestReloadKeepsReachableComponents`, `TestPackagePageDuringReload`, `TestCveLookupDuringReload` and `TestCveLookupMatchesUpstream` compare through `canonical`, which sorts those lists. `TestPackagePagesMatchUpstream` still compares exact JSON and passes. No behaviour changed. The instability itself predates this change and is outside its scope.
- **Task 2.3's red premise:** the plan expected `TestAdvisoriesDuringReload` to fail on the old code "because the list is cached under the old stamp".
  - Its spec-level checks pass on the old code: the first answer is one load's list, and the next request reads the new stamp and rebuilds. A hook placed after the build cannot tear the build, because goval's `GetAdvisories` is one driver call and Debian's read is one statement.
  - The test therefore also asserts D3's own effect: a build that a reload overtook is not kept under the earlier stamp. That assertion is what failed on the old code and passes now.
  - Nothing specified was narrowed. The D3 retry and 503 path is held by the unit test `TestAdvisoryStampCheck` (unchanged, moved once, moved twice). Debian's path is covered by the integration subtest only, since our Debian read needs a pool.
- **Task 6.1:** the test was made red with a stub `uniqueDefinitionIDs` that returned nil, so that every commit still builds and passes lint. Task 6.2 replaced the stub.
- **Snapshot reads within `bound-serve-database-access`'s bounds:**
  - `snapshot` (`pages.go`) begins the transaction through GORM over `stdlib.OpenDBFromPool` on the oval `LazyPool`. It holds one of that pool's `db.PoolConns` (4) connections for the ID query and the preload statements, and acquires nothing else while it is open.
  - `ByCve` moved from goval's driver (bounded by `LazyDriver.Do`, `db.DriverCalls` = 8) to that pool. `TestOvalConnectionsBounded` now peaks at 4 connections for 40 concurrent lookups (8 before), which is still under `DriverCalls + PoolConns` = 12.
  - The advisory stamp re-read is its own `drv.Do` call after the build's call returns. No `fn` passed to `Do` calls `Do`.
  - A failed `Begin`, and every failed statement inside the snapshot, go through `db.ReadFailure`. A 42P01 still gives an empty answer. `Paginate`'s 422 passes through unchanged. A 60 s `statement_timeout` cancel (57014) is still classed as overloaded, which answers 503.
  - `default_transaction_read_only = on` agrees with the read-only transaction. In production the transaction never idles between statements; only the test hooks pause inside it.
- **`ByCve` applies `normalizeRelease` itself**, as the package pages do, in place of goval's `formatFamilyAndOSVer`. `TestReleaseRulesMatchUpstream` holds the rule.
- **Definition keys now sort by `definitionId`, then row ID**, the order `definitions()` uses. Row IDs only break ties, so the cursor (a `definitionId`) is unchanged. D4 makes ties impossible within a root.
- **Apply-time choice in `Advisories`:** a build whose release has no root by the time the stamp is read again answers an empty list rather than 503. This matches the never-loaded answer. It cannot happen while `InsertOval` replaces a root in one transaction.
- **Task 7.4:** `openspec validate fix-oval-read-consistency --strict` passes. `openspec validate --all --strict` reports 17 passed and 5 failed. The 5 failures are proposal-only changes on master that this branch does not touch: `fix-api-data-edge-cases`, `guard-empty-loads`, `harden-deployment-config`, `harden-ingest-fetch` and `harden-serve-http`, each failing with "Change must have at least one delta".
- **Tasks 7.1 and 7.2** were committed together, as one check step.
- **Final checks (2026-11-27):** `make check` passes (lint 0 issues, every package ok, hooks-test 81 passed, `api/` unchanged). `make test-integration` passes (`-race`): `cmd/vulnfeed` 69.7 s, `internal/api` 3.3 s, `archtest` 1.2 s, `buildinfo` 1.2 s, `cache` 1.3 s, `config` 1.3 s, `cveid` 1.2 s, `db` 16.7 s, `ingest` 25.1 s, `ingest/ingesttest` 4.0 s, `source/cpe` 24.3 s, `source/cve` 39.8 s, `source/msrc` 39.1 s, `source/oval` 51.7 s, `status` 8.4 s. Each new test was run on its own under `-race` and passes. `make e2e` was not run, because no task requires it.
