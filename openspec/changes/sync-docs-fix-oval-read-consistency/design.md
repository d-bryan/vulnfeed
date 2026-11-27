# Design

## Context

`fix-oval-read-consistency` is archived at `openspec/changes/archive/2026-11-27-fix-oval-read-consistency/` (commit `d61c5d3`). Its design ends with the doc-update list, the owner decisions and "Apply notes". What it built, from its commits (`git log --oneline --grep '^fix-oval-read-consistency:'`, tasks 1.1 to 7.5) and the code on `master` (checked by symbol):

| Finding | What the code does now |
|---|---|
| CR-012, package pages (D1) | `PackagePage` (`internal/source/oval/pages.go`) runs the matching-ID query and every statement of `loadDefinitions` inside `snapshot`, which begins one read-only REPEATABLE READ transaction through GORM over `stdlib.OpenDBFromPool` on the oval `LazyPool` (`Begin(&sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})`) and always rolls it back. A key with no row is still skipped, but the comment now says none can be missing. A failed `Begin` goes through `db.ReadFailure`; a 42P01 still answers empty (`TestPackagePageDuringReload`; `TestPackagePagesMatchUpstream` unchanged) |
| CR-012, CVE lookup (D2, O1 a) | `Store.ByCve` (`store.go`) no longer calls goval's `GetByCveID`. In the same `snapshot`, `cveDefinitions` (`pages.go`) reads the definition keys with `SELECT DISTINCT`, joining `definitions`, `roots`, `advisories` and `cves` on family, release and `cves.cve_id`, as `GetByCveID` joins them (`db/rdb.go:254-258` at v0.15.3); `loadModels` loads them with goval's preloads, and `definitions()` deduplicates and orders them. Release normalised with `normalizeRelease`, `arch` cleared outside amazon, oracle and fedora, Red Hat packages through `filterByRedHatMajor` (`TestCveLookupMatchesUpstream`: every CVE of every fixture root, with and without each arch, equal to `GetByCveID`; `TestCveLookupDuringReload`) |
| Connections (apply notes) | `ByCve` moved from goval's driver (`LazyDriver.Do`, `db.DriverCalls` = 8) to the oval pool (`db.PoolConns` = 4). `TestOvalConnectionsBounded` (40 concurrent `ByCve`) peaked at 4 in apply, 8 before, and still asserts at most `DriverCalls + PoolConns` = 12. goval's driver now serves only `GetLastModified` and `GetAdvisories` (`lists.go`, `stamp`, `buildAdvisories`) |
| CR-012, advisory builds (D3) | `Advisories` (`lists.go`) reads the stamp, builds, then reads the stamp again (its own `drv.Do` call). Equal: the list is cached under it. Moved: nothing is kept (`stampMovedError`) and the build runs once more under the new stamp. Moved again: 503 (`ErrUnavailable`) and a WARN "an OVAL advisory list changed twice while it was built; the request answers 503" naming the release. A release gone at the second read answers an empty list (`TestAdvisoriesDuringReload`, `TestAdvisoryStampCheck`; the premise of a new `Timestamp` per load: `TestLoadStampsEachReload`) |
| CR-044 (D4) | `load` (`load.go`) calls `uniqueDefinitionIDs` after the definitions and package-floor checks and before the first `InsertOval`. A repeat fails with "definition <id> appears twice in oval <family> <release> (release <root release>)"; the same ID in two roots is allowed (`TestUniqueDefinitionIDs`, `TestLoadRepeatedDefinitionIDFails`; `cmd/vulnfeed` `TestIngestOvalRepeatedDefinitionIDExit1`, exit 1) |
| CR-014 (D6, O2 A) | `load` calls `deleteOrphanComponents` after the `InsertOval` loop and before the final `UpsertFetchMeta`: on its own `pgx.Connect` to the source DSN (the ingest role), `DELETE FROM components c WHERE NOT EXISTS (SELECT 1 FROM resolutions r WHERE r.id = c.resolution_id)`, names from `tableNames()`. A failure fails the item; the roots stay replaced. Cause: goval's `InsertOval` deletes old advisories with `Select(clause.Associations).Unscoped().Delete` (`db/rdb.go:452`), and gorm v1.25.7's `DeleteBeforeAssociations` builds the nested has-many delete from an empty model and skips it when its `IN` list is empty (`callbacks/delete.go:44-75`). `TestReloadOrphans` first showed 4 orphan `components` of 8 rows after a reload of every fixture family, equal to the 4 the first load stored (all Red Hat); it now asserts zero across all ten parent-child relations. `TestReloadKeepsReachableComponents`: 70 Red Hat answers reaching 14 components are equal before and after a reload |
| Names (`table.go`) | `names` gains `advisoryID`, `cves`, `cveAdvisory`, `cveID`, `resolutions`, `resolutionID`, `components`, `componentResolution`; its comment lists all four users (`TestOvalTableNames`) |
| Nested order (apply notes) | A definition's packages, references, CVEs, bugzillas, resolutions with their components and CPEs come from preloads with no `ORDER BY`, in goval (`db/rdb.go:259-277`) and ours alike; their order differed between two loads of one fixture. The new equality tests compare them sorted (`canonical`); no behaviour changed |

- **Checks run** (archived design, "Apply notes"): `make check` (lint 0 issues, `api/` unchanged), `make test-integration` under `-race`, `openspec validate fix-oval-read-consistency --strict`. `make e2e` was not run.
- **Apply deviations:** none narrows the spec. Task 2.3's red premise was recorded and its test also asserts D3's own effect; definition keys sort by `definitionId`, then row ID; `ByCve` applies `normalizeRelease` itself.

**The docs as they stand on `master`:**
- **`06-ARCHITECTURE.md`:**
  - Components table, `internal/source/oval` row (line 33): "the Debian advisory read and the paged package reads"; its failure cell ends with the `guard-empty-loads` D7 clause and the drift sentence.
  - OVAL operations (lines 138 to 150): `listOvalByCve` (line 142) states the answer only; "Every OVAL operation" (lines 145 to 150) names no consistency and no nested order.
  - Cache, OVAL bullet (line 175): "a changed stamp drops that key only".
  - "Narrow reads", the `oval` paragraph (lines 364 to 366): "reads goval's tables itself in two places", Debian advisories and package pages.
  - "Serve's connection bounds", Bound (line 372): "serve's reads open no transaction"; "oval 8 (each against 12)".
  - "Consistency" (line 434): "so a reader sees a root either old or new", inferred from `InsertOval`'s one transaction.
- **`02-REQUIREMENTS.md`, "Concurrent ingest and serve"** (line 65): "goval replaces per root … Readers see a root either old or new."
- **`04-DOMAIN-MODEL.md`:** `OvalDefinition` row (line 46); `ingest oval` row (line 72), whose failure cell ends with the `guard-empty-loads` D7 clause.
- **ADR-001:** the read list (lines 49 to 55), the package-pages bullet (line 54), the risks (line 57) and the validation line (line 62).
- **ADR-005:** Status (line 3), OVAL Advisories (line 44) and Packages (line 45), "Option 3's SQL is used in two places" (line 49), "five kinds of read" (lines 55 to 60), the OVAL validation bullet (line 84).
- **`09-VALIDATION-PLAN.md`:** the header (line 3) ends with the `harden-deployment-config` sentence, then the CI-typed sentence; TEST-011 (line 17) ends with the go-cpe "Caveat:"; TEST-012 (line 18) ends with the `fix-api-data-edge-cases` sentence.
- **`08-IMPLEMENTATION-ROADMAP.md`:** the last note is `harden-deployment-config` (lines 167 to 179); line 181 is the closing estimates paragraph.
- **`CLAUDE.md`:** the `internal/source/oval/` repo-map row (line 27); the `oval` invariants (lines 113 to 115: "in two places") and the paragraph with the reliances and the bump checklist (line 117, which already names `harden-ingest-fetch`'s `TestHTTPPathsMatchUpstream`).
- **`openspec/config.yaml`:** the first invariant's `oval` sentence (lines 36 to 42): "reads goval's tables itself in two places".

## Goals / Non-Goals

**Goals:**
- Every doc statement about how the `oval` module reads and writes goval's tables, how a reader sees a reloaded root, the advisory cache's stamp, the package cursor's premise and the oval connection figures matches the code on `master`.
- ADR-001 and ADR-005 record the new couplings as amendments, under the project's conventions.

**Non-Goals:**
- Restating the requirements: the synced `oval-source` spec holds them.
- Re-deciding O1 or O2.
- Documenting the other changes merged on 2026-11-27, `harden-ingest-fetch` included. Where an edited row or paragraph holds their text (`guard-empty-loads`' package floor, `bound-serve-database-access`'s bounds, `harden-ingest-fetch`'s `TestHTTPPathsMatchUpstream`), it stays as it is.
- Deciding whether nested OVAL lists should get a fixed order.

## Decisions

### Owner decisions

None. Every item follows from what was built and from O1 a and O2 A, which the archived change records. Three points need a note, and none is a decision:
- **ADR-001's form.** The archived design calls both new couplings amendments of the bounded-coupling list, not a supersession (its D8), and asks for no Status change on ADR-001. They are recorded the way `fix-api-data-edge-cases` O4 amended ADR-001: dated, inside the Consequences list. The orphan delete does not contradict the decision (embed the upstreams as libraries in one binary): it adds one bounded statement after goval's own insert, with its guards, as the commit check added a bounded read.
- **ADR-005's Status line** is amended, because the archived design says so ("amend the Status line"), in the form its Status line already uses: `; <what> amended <date>, <change> <owner decision>`.
- **Nested list order** is recorded as a fact (apply notes), not as a contract promise or a fix.

### D1. `06`, Components table: the `oval` row

The row keeps its column count; text is inserted or appended, never removed.
- **Second cell:** "the Debian advisory read and the paged package reads" becomes "the Debian advisory read, and the paged package reads and the CVE lookup, each in one read-only snapshot (`fix-oval-read-consistency` D1, D2)".
- **Failure cell:** after the `guard-empty-loads` D7 sentence, add "A root that repeats a definition ID fails before any write too, and after its inserts each load deletes the `components` a reload left behind (`fix-oval-read-consistency` D4, D6)." The drift sentence stays.

### D2. `06`, OVAL operations and the cache

- **`listOvalByCve`** (line 142): append "It reads in one read-only snapshot, as `listOvalByPackage` does (`fix-oval-read-consistency` D2, O1 a)."
- **"Every OVAL operation"**: two sub-bullets after the last one:
  - each answer comes from one load of each root it reads; an advisory list whose release is reloaded twice while it is built answers 503 (`fix-oval-read-consistency`; see Consistency);
  - the lists inside a definition (`affectedPackages`, `references`, and in `advisory` the `cves`, `bugzillas`, `affectedResolutions` with their `components`, and `affectedCpes`) come in no fixed order, in goval's reads and ours alike: the preloads have no `ORDER BY`.
- **Cache, OVAL bullet** (line 175): after "a changed stamp drops that key only." add "A build is kept only when the stamp, read again after it, is unchanged (`fix-oval-read-consistency` D3; see Consistency)."

### D3. `06`, "Narrow reads": the `oval` paragraph

- "reads goval's tables itself in two places" becomes "in three places". This is rewritten because it is now wrong.
- **Package pages** bullet: append "Both steps run in one read-only REPEATABLE READ transaction, begun through GORM over that pool (`snapshot`), so a reload that commits between them is wholly outside the page (`fix-oval-read-consistency` D1; `TestPackagePageDuringReload`)."
- **New bullet, CVE lookup** (`pages.go`, `cveDefinitions`; O1 a, D2): `listOvalByCve` reads the IDs of the release's definitions whose advisory names the CVE (`SELECT DISTINCT`, joining `roots`, `advisories` and `cves` as `GetByCveID` does, `db/rdb.go:254-258` at v0.15.3), then loads them with the same preloads in the same snapshot, in place of goval's `GetByCveID`. `TestCveLookupMatchesUpstream` and `TestCveLookupDuringReload`. goval's driver now serves only `GetLastModified` and `GetAdvisories`.
- **New paragraph, the one write** (`load.go`, `deleteOrphanComponents`; O2 A, D6; CR-014): when it runs, as which role and through what; the cause (gorm v1.25.7 `DeleteBeforeAssociations`, `callbacks/delete.go:44-75`, under `InsertOval`'s `Select(clause.Associations)`); the confirmed count (4 of 4 per Red Hat fixture reload); every family's load, which also clears earlier loads' orphans; a failure fails the item; the guards `TestReloadOrphans` (ten relations), `TestReloadKeepsReachableComponents` and `TestOvalTableNames` (now naming `resolutions` and `components`).

### D4. `06`, "Serve's connection bounds" and "Consistency"

- **Bound:** "serve's reads open no transaction" becomes "serve's driver calls open no transaction". It is rewritten because it is now wrong: the `oval` snapshot opens one, on the oval pool, not a gorm pool. After the measured peaks add: since `fix-oval-read-consistency` moved `listOvalByCve` to the oval pool, oval's peak for 40 concurrent CVE lookups is 4 (`TestOvalConnectionsBounded`, which still asserts at most 12), and a snapshot holds one pool connection for all its statements and acquires nothing else while open. The original "oval 8" figure stays as the `bound-serve-database-access` measurement.
- **Consistency:** "…returns the commit's error (`db/rdb.go:409-520` at v0.15.3), so a reader sees a root either old or new." is rewritten, because the inference was wrong (CR-012): one transaction per root alone did not keep our multi-statement reads whole. The new text says that since `fix-oval-read-consistency` a reader does see a root either old or new: package pages and CVE lookups in one snapshot (D1, D2), advisory builds kept only under an unchanged stamp (D3). After the advisory-cache sentence (`add-oval-module` D3, D9), add:
  - why the stamp check suffices: each load gives its root a new `Timestamp` (`TestLoadStampsEachReload`) and loads of `oval` never overlap; a moved stamp builds once more, a second move answers 503 with a WARN naming the release (`TestAdvisoriesDuringReload`, `TestAdvisoryStampCheck`);
  - the definition-ID check before the first `InsertOval` (D4; `TestUniqueDefinitionIDs`, `TestLoadRepeatedDefinitionIDFails`);
  - the orphan delete after the last (D6, O2 A; pointing to "Narrow reads").

  The MSRC sentences and the two panic sub-bullets stay as they are.

### D5. `02`, "Concurrent ingest and serve"

- "Readers see a root either old or new." becomes a sentence that says how our reads make it true (`fix-oval-read-consistency`, CR-012): one read-only REPEATABLE READ snapshot per package page and per CVE lookup (`TestPackagePageDuringReload`, `TestCveLookupDuringReload`), and the advisory stamp check, one rebuild, then 503 (`TestAdvisoriesDuringReload`, `TestAdvisoryStampCheck`). Rewritten for the same reason as D4.
- After the SUSE sentence (`add-oval-module` D3): a load fails before any write when one root holds a definition ID twice (`TestLoadRepeatedDefinitionIDFails`; D4), and after its inserts it deletes the `components` rows that `InsertOval`'s nested delete leaves behind (`TestReloadOrphans`; O2 A, D6).

### D6. `04`

- **`ingest oval` failure cell** (line 72): after "(`guard-empty-loads` D7)" add "; so does a root that holds one definition ID twice (`fix-oval-read-consistency` D4)". The row keeps its column count.
- **`OvalDefinition` row** (line 46): append "The nested lists (`affectedPackages`, `references`, and in `advisory` the `cves`, `bugzillas`, `affectedResolutions` with their `components`, and `affectedCpes`) come in no fixed order, in goval's reads and ours alike (`fix-oval-read-consistency` apply notes)". The row keeps its column count.

### D7. ADR-001

All additions are dated; the Status, the Decision and the earlier notes are unchanged.
- **Package-pages bullet** (line 54): append "*Amended 2026-11-27 (`fix-oval-read-consistency` D1):* both reads run in one read-only REPEATABLE READ transaction."
- **New read bullet after it, "OVAL CVE lookup"** (`serve`, read-only role), marked *Added 2026-11-27 (`fix-oval-read-consistency` O1 a, D2)*: the IDs of the definitions whose advisory names the CVE, then those definitions with goval's preloads, in one snapshot, in place of `GetByCveID`, whose `Find` and preloads ran as separate statements (CR-012).
- **New bullet after the read list, before the MSRC bullet:** "*Note, 2026-11-27 (`fix-oval-read-consistency` O2 A, D6):* our code also writes goval's tables in one place outside goval's API." It gives: `ingest`, migrating role; `load.go` `deleteOrphanComponents` after each load's `InsertOval` loop; `components` whose `resolutions` row is gone; the gorm v1.25.7 cause; the guards; "An amendment of the bounded-coupling list; the decision is unchanged."
- **Risks** (line 57): the goval list gains `TestCveLookupMatchesUpstream` (every fixture CVE lookup against `GetByCveID`) and `TestReloadOrphans` and `TestReloadKeepsReachableComponents` (the orphan cleanup), and `TestOvalTableNames` is noted as also naming `resolutions` and `components`.
- **Validation** (line 62): append that `TestCveLookupMatchesUpstream` does the same for the OVAL CVE lookup, and `TestReloadOrphans` and `TestReloadKeepsReachableComponents` for the cleanup (2026-11-27).

### D8. ADR-005

- **Status:** append "; OVAL reads amended 2026-11-27, `fix-oval-read-consistency` O1" inside the parenthesis.
- **OVAL Advisories** (line 44): append "*Amended 2026-11-27 (`fix-oval-read-consistency` D3):* a list is kept only when the stamp read again after its build is unchanged; a moved stamp builds once more under the new one, and a second move answers 503."
- **OVAL Packages** (line 45): after "so the cursor resumes after a reload." append "*Amended 2026-11-27 (`fix-oval-read-consistency` D1, D4):* the uniqueness is enforced at load: a root that repeats a definition ID fails before any write (`uniqueDefinitionIDs`; `TestUniqueDefinitionIDs`, `TestLoadRepeatedDefinitionIDFails`). A page's two reads run in one read-only REPEATABLE READ snapshot."
- **Consequences** (line 55): "five kinds of read" becomes "six kinds of read" (now wrong); a sixth sub-bullet, "the `oval` module's CVE lookup (`TestCveLookupMatchesUpstream`; `fix-oval-read-consistency` O1 a)".
- **Validation** (line 84, OVAL cursor walks): append "; since 2026-11-27 also `TestPackagePageDuringReload` (a reload between a page's two reads) and `TestUniqueDefinitionIDs` and `TestLoadRepeatedDefinitionIDFails` (the key's premise; `fix-oval-read-consistency` D1, D4)".
- **Not changed:** "Option 3's SQL is used in two places" (line 49). Option 3 is keyset SQL for paging; the CVE lookup is not paged.

### D9. `09` and `08`

- **`09` header:** before the CI-typed sentence, one sentence on `fix-oval-read-consistency` (2026-11-27; review findings CR-012, CR-014 and CR-044): the read-during-reload cases of TEST-012, the CVE lookup held to goval, the repeated-ID case of TEST-011; CR-014 confirmed by `TestReloadOrphans` before the fix (4 orphan `components` per Red Hat fixture reload, equal to what the first load stored; every other relation 0), then asserting zero with the delete, and `TestReloadKeepsReachableComponents`; `make check`, `make test-integration` and `openspec validate fix-oval-read-consistency --strict` passed, and `make e2e` was not run.
- **TEST-011:** before "Caveat:", the repeated-ID case: `debian/12` keeps its definitions and is `unavailable` with an error naming the ID (`TestUniqueDefinitionIDs`, `TestLoadRepeatedDefinitionIDFails`), and the run exits 1 (`cmd/vulnfeed` `TestIngestOvalRepeatedDefinitionIDExit1`).
- **TEST-012:** appended at the end: the three read-during-reload tests, `TestCveLookupMatchesUpstream` beside `TestPackagePagesMatchUpstream`, and that the new equality tests compare nested lists sorted, since their order is not fixed.
- **`08`:** "Update 2026-11-27, `fix-oval-read-consistency`" after the `harden-deployment-config` note and before the closing estimates paragraph, in the same shape: what is fixed (CR-012, CR-014, CR-044), the owner's decisions (O1 a, O2 A; ADR-001 and ADR-005 amended, not superseded), no OpenAPI change, `make e2e` not run, no gate moves. The entry names no "next".

### D10. `CLAUDE.md`

- **Repo-map row `internal/source/oval/`:** "The shared load with the empty-load and package-floor checks (`load.go`)" becomes "The shared load with the empty-load, package-floor and definition-ID checks and the orphan-components delete (`load.go`)"; "the paged package reads (`pages.go`)" becomes "the paged package reads and the CVE lookup's reads, each in one read-only snapshot (`pages.go`)". The row keeps two columns.
- **Invariants:** "It reads goval's tables itself in two places, as the read-only role, with names from `table.go` (`TestOvalTableNames`):" becomes "It reads goval's tables itself in three places, as the read-only role, and writes them in one, as the ingest role, with names from `table.go` (`TestOvalTableNames`, which also names `resolutions` and `components`):" (now wrong, so rewritten). The package-reads bullet gains the snapshot (`snapshot`, D1, `TestPackagePageDuringReload`). Two bullets follow: the CVE lookup (`cveDefinitions`, O1 a, D2; `TestCveLookupMatchesUpstream`, `TestCveLookupDuringReload`; the oval pool, so goval's driver serves only the advisory stamps and `GetAdvisories`), and the one write (`deleteOrphanComponents`, O2 A, D6; the gorm cause; a failure fails the item; `TestReloadOrphans`, `TestReloadKeepsReachableComponents`).
- **Reliances and bump checklist** (line 117): the reliances gain "on each load giving its root a new `Timestamp`, which the advisory builds' stamp check needs (`fix-oval-read-consistency` D3; `TestLoadStampsEachReload`)", and a sentence on the definition-ID check (D4; `TestUniqueDefinitionIDs`, `TestLoadRepeatedDefinitionIDFails`). The checklist gains `TestOvalTableNames`, `TestCveLookupMatchesUpstream`, the three read-during-reload tests, `TestLoadStampsEachReload`, and `TestReloadOrphans` (which shows whether the nested delete still skips components after a goval or gorm bump) with `TestReloadKeepsReachableComponents`. "those two upstream behaviours" becomes "those three" with `fix-oval-read-consistency` D3 added to the citation. `harden-ingest-fetch`'s `TestHTTPPathsMatchUpstream` stays where it is.

### D11. `openspec/config.yaml`

In the first invariant, "reads goval's tables itself in two places, as the read-only role, named from its models (table.go): Debian advisories, … and the paged package reads (pages.go; TestPackagePagesMatchUpstream)." becomes three reads (the package pages and the CVE lookup, each in one read-only REPEATABLE READ snapshot; `TestCveLookupMatchesUpstream` added) and one sentence on the ingest-role write (load.go; `TestReloadOrphans`, `TestReloadKeepsReachableComponents`). The rest of the file is unchanged.

### Items checked that need no change

- **`01`, `03`, `05`, `07`, `10`:** nothing they state changed, and no Q is touched (Q-001 to Q-010 checked). `05`'s "readers see the old or the new data" (line 29) evaluates option 1 in general and is now true for OVAL as well.
- **FR-007 and FR-008 rows of `02`:** their text and tests hold; the consistency mechanism lives in the race-case bullet, as the CVE, CPE and MSRC ones do.
- **`02` "Mid-walk re-ingest":** unchanged; cursors across pages may still skip or repeat changed items (the archived design's Non-Goals).
- **NFR-006, ADR-006:** a repeated definition ID is one more skip-and-flag failure; neither text changes, and TEST-011 records the case.
- **The diagrams:** `ingest-flow.mmd` shows the general load and its outcomes; the cleanup is a step inside "Replace rows".
- **`README.md`:** its status paragraph names no hardening change.
- **The OpenAPI contract:** unchanged (archived task 7.1: `spec` leaves `api/` unchanged).
- **The review report, the frozen package snapshot and `machine-readable/`:** never edited.
- **The archived change's artifacts:** never edited.

### ADR check

- **ADR-001:** amended, not superseded: one read and one write added to the bounded-coupling list, each named from goval's models and guarded by tests. The decision and Status are unchanged.
- **ADR-005:** the cursor key is unchanged; its OVAL premise is now enforced (D4), the sixth read is counted, and the Status line records the amendment.
- **ADR-006:** a failed definition-ID check keeps the earlier rows and flags the release; no change.
- **ADR-002, ADR-003, ADR-004, ADR-007, ADR-008:** untouched. The schemas, DTO fields, OpenAPI, pins and network defaults do not change.

### Sources

- The archived change's design (D1 to D8, O1, O2, the doc-update list, Apply notes), proposal and tasks; its commits and the archive commit `d61c5d3`.
- The code on `master`: `internal/source/oval/{load.go,pages.go,store.go,lists.go,table.go}`; tests found with `grep -rn 'func <Test>('`: `TestReloadOrphans`, `TestReloadKeepsReachableComponents`, `TestLoadStampsEachReload`, `TestLoadRepeatedDefinitionIDFails` (`load_integration_test.go`), `TestUniqueDefinitionIDs` (`load_test.go`), `TestCveLookupMatchesUpstream`, `TestPackagePagesMatchUpstream` (`pages_integration_test.go`), `TestPackagePageDuringReload`, `TestCveLookupDuringReload`, `TestAdvisoriesDuringReload` (`reload_integration_test.go`), `TestAdvisoryStampCheck` (`lists_test.go`), `TestOvalTableNames` (`table_test.go`), `TestOvalConnectionsBounded` (`connections_integration_test.go`), `cmd/vulnfeed` `TestIngestOvalRepeatedDefinitionIDExit1`; `db.DriverCalls` = 8 and `db.PoolConns` = 4 (`internal/db/lazy.go`).
- goval-dictionary v0.15.3 in the module cache: `db/rdb.go` `GetByCveID` at line 248 (joins at 254-258, preloads at 259-277 without `ORDER BY`), `InsertOval` at 409 (`Select(clause.Associations).Unscoped().Delete` at 452 and 458), `GetLastModified` at 546. gorm v1.25.7: `callbacks/delete.go:44-75`.
- Run results (the 4 orphans of 8 rows, the peak of 4, 70 answers reaching 14 components) are as the archived apply notes record them; they were not re-run here (no containers).

## Risks / Trade-offs

- **[Siblings edit the same text.]** `harden-ingest-fetch`'s follow-up will touch `CLAUDE.md`'s oval paragraph, the 08 notes and the 09 header. → Each edit here inserts or appends, keeps `TestHTTPPathsMatchUpstream` in place, and whichever follow-up merges later rebases.
- **[The `oval` row, the `oval` reads paragraph and Consistency repeat facts in short form.]** → The row and 04 name each case in one clause with design IDs; "Narrow reads" gives the read and write mechanisms and Consistency the read guarantee, so a later change edits one place each.
- **[The nested-order sentence could be read as a contract promise.]** → It states that no order is promised; any fix would be its own change.

## Migration Plan

None: documentation only.

## Open Questions

None. No Q ID is touched, and no new question arises.
