# Tasks

Commit after each task: `fix-oval-read-consistency: <step>`. Run the integration tests with `go test -tags integration ./internal/source/oval/...` against PostgreSQL through testcontainers on Podman. The SessionStart hook exports `DOCKER_HOST` and `TESTCONTAINERS_RYUK_DISABLED=true`; see CLAUDE.md, "Local environment".

## 1. CR-014: confirm orphan rows by test, then pause for the owner (design D6, O2)

- [x] 1.1 Add `TestReloadOrphans` (`internal/source/oval/load_integration_test.go`). It loads every fixture family as `loadEveryFamily` does, reloads each one, and counts, as the ingest role, the child rows whose parent row is gone, for each relation listed in design D6. Table and column names come from goval's models. It `t.Log`s the counts per table and fails while any count is non-zero. Verify: the test runs and its log shows the counts.
- [x] 1.2 **PAUSE for the owner.** Report the orphan counts per table from 1.1, the expected result (`components` only, equal to the first Red Hat load's components), and the branch options:
  - A: delete the orphans;
  - B: record a known limit;
  - C: refuted, no orphans.

  Recommend A if orphans are confirmed, C if none. Do not start section 2 before the owner answers. Record the answer in design.md's Owner decisions as O2, decided with its date. For the branch not taken, tick its tasks in 1.3 to 1.5 with "(not taken: branch X chosen)".
- [x] 1.3 **Branch A, delete:**
  - Add `resolutions` and `components`, with their ID columns, to `table.go` and `TestOvalTableNames`.
  - In `load.go`, after the `InsertOval` loop and before the final `UpsertFetchMeta`, delete, as the ingest role through a pgx connection on the source DSN, the rows of each table 1.1 found orphaned whose parent is gone. A failure fails the item.
  - Change `TestReloadOrphans` to assert zero orphans.
  - Add `TestReloadKeepsReachableComponents`: the Red Hat answers through `PackagePage` and `ByCve` are equal before and after a reload.
  - Add the scenario "Reload leaves no orphan rows" under a MODIFIED "An OVAL release load replaces that release's definitions" in the delta spec, with the full current requirement text.

  Verify: both tests pass, and `openspec validate fix-oval-read-consistency --strict` passes.
- [x] 1.4 (not taken: branch A chosen) **Branch B, known limit:** change `TestReloadOrphans` into a characterization test. It asserts that each orphaned table's count after a reload equals the count the previous load stored, with a comment that names the gorm and goval mechanism (design Context) and that a failure means a bump changed it. Add the known limit and the measured growth per Red Hat load to design.md's doc updates. Verify: the test passes.
- [x] 1.5 (not taken: branch A chosen) **Branch C, refuted:** keep `TestReloadOrphans` asserting zero as a regression guard. Record CR-014 as refuted, with the test name, in design.md's doc updates for the archive summary. Verify: the test passes.

## 2. Read-during-reload tests and hooks, written to fail first (design D5)

- [x] 2.1 Add the package-private hook fields `betweenReads` and `afterAdvisoryBuild` to `Store` (`store.go`), each nil in production and documented as msrc's `beforeCommit` is:
  - call `betweenReads` in `PackagePage` after the ID query and before `loadDefinitions`;
  - call `afterAdvisoryBuild` in `Advisories` after the build returns.

  Verify: `go test ./internal/source/oval/...` passes unchanged.
- [x] 2.2 Add `TestPackagePageDuringReload` (spec scenario "Package page during a reload"). It loads a fixture release with more than one definition for a package and takes page 1 at `limit=1` as the expected answer. It then sets `betweenReads` to reload the same release with `mustLoadItem`, and asserts the page equals the expected one and carries a `nextCursor`. Verify: it fails on today's code (empty items or packages); record the failure in the commit message.
- [x] 2.3 Add `TestAdvisoriesDuringReload` (spec scenario "Advisory list built during a reload"). With `afterAdvisoryBuild` set to reload the release once, the first answer equals one load's first page, and the next request answers from the new load. Also add `TestLoadStampsEachReload` (`load_integration_test.go`): two loads of one release give two different `GetLastModified` stamps. Verify: the advisory test fails on today's code, because the list is cached under the old stamp; the stamp test passes.

## 3. Package pages in one snapshot (design D1)

- [x] 3.1 In `pages.go`, run the ID query and `loadDefinitions` on one transaction from the store's GORM handle, `Begin(&sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})`, always rolled back. Keep the `neverLoaded` handling and correct the "left out" comment. Verify: `TestPackagePageDuringReload`, `TestPackagePagesMatchUpstream`, `TestPackagePagesEmpty`, `TestByPackageDedupAndOrder`, `TestByPackageArch`, `TestByPackageServicePack`, `TestServeReadsReadOnly`, `TestStoreNeverLoaded`, `TestStoreUnavailable` and `TestStoreRecoversAfterOutage` pass.

## 4. `listOvalByCve` through our own snapshot read (design D2, owner decision O1 a)

- [x] 4.1 Add `TestCveLookupMatchesUpstream` (spec scenario "Same as upstream"). For every CVE of every fixture root, read as the ingest role, with no arch and with each arch the root's packages carry, `ByCve` must equal `definitions(GetByCveID(...))` through the driver. Every family must be compared. Verify: it passes on today's code, which proves the comparison is right before the read changes.
- [x] 4.2 Add `TestCveLookupDuringReload` (spec scenario "CVE lookup during a reload"). It uses `betweenReads` and asserts the answer equals the one taken before the reload. Verify: it fails until 4.3, because today `ByCve` never calls the hook: record that in the commit.
- [x] 4.3 Make `ByCve` read the matching definition IDs: `SELECT DISTINCT` definitions' row ID and `definitionId`, joining `roots`, `advisories` and `cves`, with names from `table.go`, the release from `normalizeRelease`, and `arch` cleared outside amazon, oracle and fedora. Then call `betweenReads`, then `loadDefinitions`, all in D1's transaction, and map the result through `definitions()`. Update the comments in `store.go`, `pages.go` and `table.go` that list our reads. Verify: `TestCveLookupDuringReload`, `TestCveLookupMatchesUpstream`, `TestByCve`, `TestServeReadsReadOnly` and `TestStoreNeverLoaded` pass.

## 5. Advisory builds check the stamp (design D3)

- [x] 5.1 In `lists.go`, after each build, read `GetLastModified` again:
  - equal to the build's stamp: keep the list;
  - different: cache nothing and build once more under the new stamp, checked the same way;
  - a second mismatch: return `ErrUnavailable` and log a warning naming the release.

  Cover the Debian path too. Add a unit test of the retry and 503 path with a stubbed stamp sequence (`lists_test.go`). Verify: `TestAdvisoriesDuringReload`, the new unit test, `TestAdvisoriesPerFamily`, `TestDebianAdvisoriesMatchUpstream` and the existing `lists_test.go` tests pass.

## 6. Definition IDs unique per root (design D4)

- [x] 6.1 Add a unit test of the pure check (`load_test.go`):
  - a repeat in one root fails with the family, the release and the ID;
  - the same ID in two roots passes;
  - no repeats passes.

  Verify: it fails to compile or fails until 6.2.
- [ ] 6.2 Add the check in `load.go` after the D6 count and before the first `InsertOval`, over every root the build returned. Verify: the 6.1 test passes.
- [ ] 6.3 Add `TestLoadRepeatedDefinitionIDFails` (`load_integration_test.go`; spec scenario "Repeated definition ID"). It loads `debian/12`'s sample, reloads it with one definition repeated (the sample bytes edited in the test), and asserts that the load fails naming `debian`, `12` and the ID, and that the `stored` rows equal the first load's. Also add a `cmd/vulnfeed` check that the run exits 1 with the item `unavailable`, beside `TestIngestOvalReleaseFailsExit3`. Verify: both pass, and `TestLoadSUSEPartialFailure` and the TEST-009 build tests still pass.

## 7. Integration checks

- [ ] 7.1 `go run ./cmd/vulnfeed spec` leaves `api/` with no diff: this change alters no OpenAPI output.
- [ ] 7.2 `go tool -modfile=tools/go.mod golangci-lint run` passes, and `make check` (lint, `go test ./...`, hooks-test, spec) passes.
- [ ] 7.3 `make test-integration` passes, with the new tests listed in the run.
- [ ] 7.4 `openspec validate fix-oval-read-consistency --strict` and `openspec validate --all --strict` pass.
- [ ] 7.5 Update design.md's doc updates with what was built: the branch taken in section 1, and the test names as written. This is the list the `sync-docs-fix-oval-read-consistency` follow-up applies; `docs/` stays unedited here. Verify: every doc update names its test or code location.

## Workflow follow-up

- Archive with `/openspec-archive-change` once the owner has reviewed the change. The archive hook then scaffolds `sync-docs-fix-oval-read-consistency` for the `docs/architecture/`, `CLAUDE.md` and `openspec/config.yaml` updates.
