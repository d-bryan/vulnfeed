# Tasks

Every task is one commit, and each message starts with `fix-api-data-edge-cases:`. Within each task:
- write the test first and see it fail;
- then write the code;
- run lint before committing (`go tool -modfile=tools/go.mod golangci-lint run`).

Integration tests run against PostgreSQL through testcontainers on Podman, with the `CLAUDE.md` socket and Ryuk settings (`make test-integration`). No task touches the network. Owner decisions O1 to O4 were taken as recommended (design, "Owner decisions").

## 1. Baseline

- [x] 1.1 On branch `fix-api-data-edge-cases`, which already carries the planning commits, record the baseline before any code. Verify that `make check` and `make test-integration` pass, and record the result in the commit message.

## 2. CVE lists keep well-formed CVE IDs only (spec `cve-source`, "CVE lists hold well-formed CVE IDs only"; design D1)

- [x] 2.1 Filter the CVE ID list with the full pattern.
  - **Test first** (`internal/source/cve/list_integration_test.go`):
    - Insert `CVE-2024-123` into `cve.nvds` with `superExec`. Assert that `ListIDs` leaves it out.
    - Assert that a walk of `GET /v1/cves/ids` at `limit=1` answers every `nextCursor` with 200 (scenario "Malformed stored ID"; TEST-012).
    - Update `TestFeedIDReadsMatchUpstream` to compare with upstream's `GetCveIDs` filtered by `cveid.Valid`, and give its fixtures the malformed ID.
  - **Code:** `enabledIDs` (`ids.go:120`) keeps an ID only when `cveid.Valid(id)`. Update the comment.
  - **Verify:** the new test and `TestFeedIDReadsMatchUpstream` pass; `make test-integration` passes.
- [x] 2.2 Filter the CPE lists with the full pattern.
  - **Test first** (`internal/source/cve/cpe_rows_integration_test.go`): a Cisco row matching a CPE whose `cve_id` is `cisco-sa-foo`, and an NVD row with `CVE-2024-123`. Assert:
    - `ListIDs` with that `cpe` and `listCvesByCpe` leave both out;
    - every `nextCursor` of both walks is answered 200 (scenario "Advisory ID in a CPE row").
  - **Code:** `cpeRowIDs` (`cpe_rows.go:186`) uses `cveid.Valid`, and `strings.HasPrefix` goes.
  - **Verify:** the new test and `TestCpeRowsMatchPerCVEPath` pass; `grep -n 'HasPrefix(.*"CVE-"' internal/source/cve/*.go` finds nothing outside tests.

## 3. Advisory `cveIds` (spec `cve-source`, "Advisory CVE IDs are CVE IDs" and "Advisories without a CVE are not listed"; design D2, O1)

- [ ] 3.1 Filter `cveIds` and drop advisories with no CVE.
  - **Test first:**
    - Extend `TestAdvisoryList` (`advisories_test.go`) with three cases:
      - `PAN-SA-2015-0005` mapped to itself is dropped;
      - `cisco-sa-bar` with `CVE-2024-0002` and `CVE-2024-12` keeps only `CVE-2024-0002`;
      - `PAN-SA-2024-0001` keeps `CVE-2024-0001`.
    - Add `TestListCveAdvisoriesSkipsCveLess`: 30 advisories, 5 of them CVE-less, answer one page of 25 with no `nextCursor` (scenario "Pages stay full").
    - In `TestListAdvisoriesOnFixtures`, insert a Cisco row whose `cve_id` equals its `advisory_id`, and assert it is not listed (scenario "Cisco advisory without a CVE").
  - **Code:** `advisoryList` (`advisories.go:36-45`) filters with `cveid.Valid`, sorts, compacts, and skips an advisory left empty. Update its comment and the `AdvisoryCves.CveIDs` doc tag (D7 wording).
  - **Verify:** the unit tests and `TestListAdvisoriesOnFixtures` pass.

## 4. `/v1/sources` before the first ingest, and its logging (spec `source-status`; design D3)

- [ ] 4.1 Treat a missing status table as no records.
  - **Test first** (`internal/status/store_integration_test.go`): on a `dbtest.Start` database where `db.Prepare` has not run, so neither `meta` nor the table exists, `status.List` as the serve role returns no records and no error. This proves the SQLSTATE is 42P01 on PostgreSQL 18.
  - **Code:** `List` (`store.go:73-89`) returns `nil, nil` when `db.IsUndefinedTable(err)`.
  - **Verify:** the new test passes, and `TestListRows` still passes.
- [ ] 4.2 Answer 200 on a fresh deployment and log read errors.
  - **Test first** (`internal/status/endpoint_test.go`):
    - With `List` returning no records, `GET /v1/sources` is 200, with every configured item `never-loaded` or `disabled` and no times (scenario "Fresh deployment").
    - Extend `TestListSourcesReadError`: an error from `List` gives the same 503 problem+json body, and the captured logger holds one ERROR line with the error.
    - A cancelled context logs at DEBUG only.
    - Add an integration test where `REVOKE SELECT` on the status table from the serve role gives 503 plus an ERROR log (scenario "Read refused").
  - **Code:**
    - `status.Endpoint` gains `Logger *slog.Logger` (nil discards). The handler logs as in D3.
    - `statusEndpoint` (`cmd/vulnfeed/modules.go:110`) takes the logger, and `serve.go:111` passes it.
  - **Verify:** the tests pass, and `cmd/vulnfeed` tests pass.

## 5. Shared cache stamps that only move forward (design D4)

- [ ] 5.1 Give the cache a composite stamp.
  - **Test first** (`internal/cache/lists_test.go`): `TestListsStampSeq`. A stamp with the same `At` and a new `Seq` drops the entries; an equal stamp reuses them.
  - **Code:**
    - Add `cache.Stamp{At time.Time; Seq int64}` with an `Equal` method. `StampFunc` returns it, and the singleflight key includes `Seq`.
    - `cve` and `cpe` `listStamp` return `Stamp{At: meta.LastFetchedAt}` for now.
  - **Verify:** every existing `internal/cache` test is adapted and passes, and so do the `cve` and `cpe` list tests.
- [ ] 5.2 Stop a replaced stamp from resetting the cache.
  - **Test first:** `TestListsReplacedStampKeepsNewer`:
    - Entries are built under S2.
    - A `Get` holding S1, which S2 replaced, returns S2's entry without building.
    - A `Get` holding S1 for a key S2 lacks builds that key but does not keep it.
    - A later `Get` under S2 still finds its entries.

    Also test that a stamp never seen before, even with an earlier `At`, resets the cache (no clock dependence).

    `TestListsOlderStampNotKept` still passes.
  - **Code:** `Lists` keeps the last 8 replaced stamps. `lookup` serves a replaced stamp from the current entries and never resets for one. `keep` refuses as today.
  - **Verify:** `go test -race ./internal/cache/` passes.

## 6. The CPE stamp follows every committed insert (spec `cpe-source`, "CPE lists follow every committed insert"; design D4, O4)

- [ ] 6.1 Add `MAX(id)` to the CPE stamp.
  - **Test first** (`internal/source/cpe`, integration). Answer `ListPairs` once, then run `loadWith` for `vuls` with a step that calls `drv.InsertCpes` with a new pair and then returns an error. The load fails before `UpsertFetchMeta`, and the next `ListPairs` includes the new pair (scenario "Insert committed, load failed").

    A successful reload that adds a pair is also reflected (scenario "Successful load"). Check that `searchCpes` and `listCpes` follow it too.
  - **Code:** `listStamp` (`cpe/lists.go:37-50`) also reads `SELECT COALESCE(MAX(id), 0) FROM categorized_cpes` through the read-only pool:
    - names come from `tableNames()`;
    - a 42P01 means not migrated;
    - an unreachable database goes through `db.ReadFailure`.

    It returns `Stamp{At, Seq: maxID}`.
  - **Verify:**
    - the new tests pass;
    - `TestServeReadsReadOnly` still shows no write;
    - `TestReadsNeverLoaded` still passes.
- [ ] 6.2 Update `CLAUDE.md`, "Design invariants": the `cpe` module's `serve` reads of `categorized_cpes` now include the `MAX(id)` cache stamp. Verify that `make hooks-test` passes and the diff touches only that bullet.

## 7. MSRC skip rule (spec `msrc-source`, "An unchanged commit is not reloaded"; design D5, O2)

- [ ] 7.1 Add migration 2.
  - **Test first** (`migrate_integration_test.go`):
    - A fresh migrate reaches version 2, and `load_meta` has `code_version` and `schema_version`.
    - A version-1 database with a `load_meta` row migrates to 2, and the row gets `''` and `0`.
    - `TestMigrateNewerSchemaFails` uses version 3.
  - **Code:** migration 2 in `migrate.go`, plus the comment that a change to what `Load` stores needs a new migration step.
  - **Verify:** the migrate tests pass.
- [ ] 7.2 Skip only when the commit, code pin and schema version all match.
  - **Test first** (`load_integration_test.go`):
    - `TestLoadSkipsUnchangedCommit` still skips with the same binary.
    - New tests reload when:
      - the code version differs (set through the `Source` field; scenario "New code pin");
      - `load_meta.schema_version` is below `latestVersion()` (scenario "New schema version");
      - the row holds `''` and `0`, reloading once and then skipping (scenario "Data stored before the pin was recorded");
      - the code version is `buildinfo.Unknown`.
    - `/v1/sources`' recorded version is still the commit.
  - **Code:**
    - `Source` gets a code-version field that defaults to `upstreamVersion`.
    - `replace` writes all three values.
    - `Load` compares all three (`load.go:49-56`), and `loadedCommit` becomes a read of the three columns.
  - **Verify:** the MSRC integration tests pass.
- [ ] 7.3 Update `CLAUDE.md`'s `msrc` invariant: a windows-vuln-feed bump, or a new MSRC migration, makes the next `ingest msrc` reload even when the commit is unchanged. Verify that the diff touches only that sentence.

## 8. `kbIds` order and self-exclusion (spec `msrc-source`, "KB supersedence order"; design D6, O3)

- [ ] 8.1 Sort numerically and drop the KB itself.
  - **Test first:**
    - Unit tests in `internal/source/msrc`:
      - `mapSupersedence("4000001", ["5034441", "890830"])` gives `["890830", "5034441"]` (scenario "Numeric order");
      - `["4000002", "4000001"]` for `4000001` gives `["4000002"]` (scenario "Cycle back to the KB");
      - a non-digit successor sorts after the digit IDs.
    - A store integration test: an entry whose only successor is itself answers not-found, and `GET /v1/msrc/kbs/4000009/supersedence` is 404 "no supersedence recorded" (scenario "Only itself").
    - `TestGoldenKbSupersedence` is unchanged (TEST-008).
  - **Code:**
    - `mapSupersedence` (`map.go:64-68`) filters and sorts with the digit-string comparator.
    - `Store.Supersedence` (`store.go:83-90`) returns not-found when nothing is left.
    - Update the `KbSupersededBy.KbIDs` doc tag (D7 wording).
  - **Verify:** the tests pass.

## 9. OpenAPI output (design D7)

- [ ] 9.1 Update the operation descriptions:
  - `listCveIds` (`cve/list_api.go:50`): only CVE-form IDs are listed.
  - `listCveAdvisories` (`cve/list_api.go:109`): advisories without a CVE are left out.

  Then regenerate with `go run ./cmd/vulnfeed spec` and commit `api/openapi.yaml` and `api/openapi-3.0.yaml`. `info.version` stays `0.1.0` (owner-confirmed, `add-service-foundation` D6).

  Verify:
  - the diff in `api/` is description text only, with no schema, path or `info.version` change;
  - a second `spec` run leaves no diff.

## 10. Final checks

- [ ] 10.1 Run the full suite on the finished branch. Verify that each of these passes:
  - `go tool -modfile=tools/go.mod golangci-lint run`
  - `go test ./...`
  - `make check`, including the spec diff and `hooks-test`
  - `make test-integration`
  - `openspec validate fix-api-data-edge-cases --strict`
  - `openspec validate --all --strict`
- [ ] 10.2 Check the design's "Doc updates for `sync-docs-fix-api-data-edge-cases`" against what was built, and correct it if anything differs. Verify that `docs/` has no diff on the branch.

## Workflow follow-up

- The owner reviews, then archives the change with `/openspec-archive-change`. The archive commit starts `sync-docs-fix-api-data-edge-cases`, which carries the ADR-005 and ADR-001 amendments (O4) and the other doc updates in design.md.
- No push, tag or PR from this change.
