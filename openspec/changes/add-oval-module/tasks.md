# Tasks

Every task is one commit whose message starts with `add-oval-module:`. Within each task:
- write the named tests first from their spec scenarios, see them fail, then write the code;
- run lint on its own before committing (`go tool -modfile=tools/go.mod golangci-lint run`).

**Test rules:**
- Integration tests carry `//go:build integration` and use `internal/db/dbtest` (PostgreSQL 18.7, pinned by digest). Locally they run on Podman with the CLAUDE.md `DOCKER_HOST` and `TESTCONTAINERS_RYUK_DISABLED=true` settings.
- No test touches the network except the e2e script (group 12) and the measurement (group 13):
  - feed loads replace the fetch step through `WithFetchSteps`;
  - the build step runs on sample files in `internal/source/oval/testdata/feeds/`;
  - the Fedora fetcher runs against `httptest`.
- Nothing under `docs/` is edited. Design D14 lists the updates for `sync-docs-add-oval-module`.

## 1. Upstream dependency and version (design D2)

- [x] 1.1 Test first: in `internal/source/oval`, `TestUpstreamVersion` asserts the version read from build info equals the `github.com/vulsio/goval-dictionary` requirement in `go.mod` (`v0.15.3`, CON-003), and `TestUpstreamVersionUnknown` asserts `unknown` without the entry. Add the dependency (`go get github.com/vulsio/goval-dictionary@v0.15.3`, then `go mod tidy`) and `version.go`. Verify:
  - the tests pass;
  - `go list -m github.com/vulsio/goval-dictionary gorm.io/gorm gorm.io/driver/postgres` prints v0.15.3, v1.25.7 and v1.5.7. Record any other version minimum version selection raises in the commit message;
  - lint passes, so depguard and `internal/archtest` (TEST-010) accept the package.
- [x] 1.2 Re-check the other modules against the new module graph: `go test ./...` and `go test -tags integration ./internal/source/... ./cmd/vulnfeed/...`. Verify both pass unchanged. `make e2e` runs again in task 12.2.

## 2. Configuration (spec `service-config` "OVAL release lists", "OVAL stale threshold setting", "Environment variable names"; design D12)

- [x] 2.1 Tests first in `internal/config`:
  - `TestOVALDefaults`: the 06-ARCHITECTURE.md matrix (scenario "Defaults");
  - `TestOVALFamilyOffInFile`: `fedora: []` (scenario "Family turned off in the file");
  - `TestOVALEnvList`: `VULNFEED_SOURCES_OVAL_UBUNTU=24.04`, and `=24.04,22.04` giving two releases;
  - `TestOVALSuseEnv`: `VULNFEED_SOURCES_OVAL_SUSE_SUSE_ENTERPRISE_SERVER=15`;
  - `TestEnvNameHyphen`: the `-` to `_` mapping, with `VULNFEED_SERVER_LISTEN` unchanged;
  - `TestOVALInvalidRelease`: `bookworm`, `../12`, `1.2.3`, ` 12` and empty, in YAML and in the environment, each naming the key;
  - `TestOVALRepeatedRelease`; `TestOVALUnknownFamily` (`gentoo`);
  - `TestOVALStaleAfterUnset`, `TestOVALStaleAfterSet` (`48h`) and `TestOVALStaleAfterInvalid` (`-1h`, `soon`).

  Add `Sources.OVAL` (`OVALSource`), the defaults, the replacer change, release validation and `BindEnv` for `sources.oval.stale_after`. Confirm at viper v1.21.0 that environment lists decode through `StringToSliceHookFunc(",")`, and remove the UNVERIFIED mark in design D12 with the source. Verify the tests pass, and that a `cmd/vulnfeed` test maps an invalid OVAL release to exit 2.
- [x] 2.2 Add the commented `sources.oval` block to `deploy/config.yaml`, with the empty-list note from design D12. Verify `TestLoadComposeConfigFile` still finds the defaults.

## 3. The OVAL source and its items (spec `oval-source` "OVAL release items", `service-cli`, `ingest-runs`; designs D1, D2, D3, D12)

- [x] 3.1 Tests first in `internal/source/oval`:
  - `TestItemsOrder`: 18 items under defaults, families in spec order and releases in configured order, each `Switch` `sources.oval.<key>` (SUSE ones under `sources.oval.suse.`);
  - `TestItemsEmptyFamily`: an emptied family has no items;
  - `TestFamilyTable`: each of the nine names maps to its goval family constant (`config.Debian` … `config.SUSEEnterpriseServer`, `config.OpenSUSELeap`), and only the two SUSE families allow service packs;
  - `TestStaleAfter`;
  - `TestApplyUpstreamSettings`: goval's `config.Revision` equals `UpstreamVersion()`.

  Add `source.go` and `families.go` (`NewSource`, `Name` `oval`, `Schema` `oval`, `WithFetchSteps`). Verify the tests pass.
- [x] 3.2 Tests first in `cmd/vulnfeed`:
  - `TestIngestUnknownSourceListsAll`: `nope` names `cve`, `cpe`, `oval` and `msrc`;
  - `TestIngestOvalSelection`: `--family debian --release 12` plans `debian/12` only;
  - `TestIngestOvalReleaseOfAnotherFamily`: exit 2;
  - `TestIngestAllOrder`: `cve`, `cpe`, `oval`, `msrc`;
  - `TestSourcesListsOvalReleases`: 18 `oval` entries with the family as `feed`, between `cpe` and `msrc`;
  - extend `TestServeLeavesUpstreamSettingsUnset` and `TestIngestAppliesSourceSettings` for goval's `config.Revision` (scenario "OVAL revision in place before the first item").

  Make `newSources` return `cve`, `cpe`, `oval`, `msrc`. Verify `go test ./cmd/vulnfeed/...` passes.

## 4. Ported glue, build step per distro (spec `oval-source` "An OVAL release load replaces that release's definitions"; designs D3, D10; TEST-009)

Each task adds `glue_<distro>.go`, ported from goval v0.15.3 `commands/fetch-<distro>.go` with the fetch split from a pure build. It also adds small sample feed files under `testdata/feeds/<distro>/`, trimmed from the real feeds to a few definitions and committed with their source URL and date. The golden test checks roots, release keys and definition counts.

- [x] 4.1 Debian and Ubuntu: `TestBuildDebian` (one root `debian`/`12`; a definition with a DSA; package version `0` dropped), and `TestBuildUbuntu` (one root `ubuntu`/`24.04`; through the ported converter of task 5.3, `notFixedYet` from a "might be affected and may need fixing" criterion and the fixed version from an "is affected and has been fixed" one, dates from `public_date`; owner decision O8). Include the timestamp parse error case for each. Verify the tests pass.
- [x] 4.2 Alpine: `TestBuildAlpine`: `main.yaml` and `community.yaml` merged into one root `alpine`/`3.24`, definition IDs `def-<repo>-<ver>-<CVE>`. Verify the test passes.
- [x] 4.3 Red Hat: `TestBuildRedHat`: a v2 and a v1 sample, deduplicated by definition ID in upstream's file order, unaffected and `** REJECT **` definitions skipped. Verify the test passes.
- [x] 4.4 Oracle: `TestBuildOracle`: a sample naming Oracle Linux 9 and 10 yields only the requested release's root. A release the sample lacks yields no root (TEST-009, "Oracle filter by release correct"). Verify the test passes.
- [x] 4.5 Amazon: `TestBuildAmazon`: updateinfo samples for 2023 (core and livepatch) and 2 (core and one extras topic) give roots `amazon`/`2023` and `amazon`/`2` with arch-bearing packages. Verify the test passes.
- [x] 4.6 SUSE: `TestBuildSUSE`: a trimmed SLES 15 sample yields roots `15`, `15.6`, `15.7` under `suse.linux.enterprise.server`. A Leap 16.0 sample yields one root `16.0`. The `1000-01-01` advisory dates are kept in the model. Verify the test passes.

## 5. The ported Fedora fetcher and Ubuntu converter (spec `oval-source` "Fedora releases load without the Modular repository", "Ubuntu releases load the packages Canonical's feed names"; designs D4, D15; owner decisions S3 D1, O8)

- [x] 5.1 Tests first: `TestFedoraFetch` serves, from `httptest`:
  - `updates/45/Everything/{x86_64,aarch64}/repodata/repomd.xml` and their zstd and gzip updateinfo;
  - no `Modular` path;
  - one Bugzilla answer for an unreliable title.

  It asserts the merged advisories (security only, packages deduplicated across arches, CVE IDs from the title, the description and Bugzilla). `TestFedoraFetchArchive` covers a release below 43 using the archive URL. `TestBuildFedora` is the golden for the build. Port `fedora.go` from `spikes/s3/fedora_diag.go`, with base URLs as package variables, and add `third_party/goval-dictionary/LICENSE` (and NOTICE if upstream has one) with the file-header attribution. Verify the tests pass.
- [x] 5.2 Test first: `TestFedoraPortMatchesUpstream` hashes the upstream `fetcher/fedora` functions the port copies, read from the module cache through `go list -m -json github.com/vulsio/goval-dictionary`, and compares them with the committed hashes. Verify it passes at v0.15.3 and fails when one hash is edited (checked once, then reverted).
- [x] 5.3 Tests first (owner decision O8, raised at apply): `TestUbuntuConvert` over the noble sample: "is affected and has been fixed" gives the fixed version from the state, "might be affected and may need fixing" gives `notFixedYet` with no version, `public_date` in RFC 3339 is kept; `TestUbuntuConvertOlderPhrasing`: a definition in goval's older phrasing converts as `ubuntu.ConvertToModel` converts it. Port `ubuntu.go` from goval v0.15.3 `models/ubuntu` (header attribution; the `no-details` branch dropped, design D15) and call it from `glue_ubuntu.go`. Verify the tests pass.
- [x] 5.4 Test first: `TestUbuntuPortMatchesUpstream` hashes the upstream `models/ubuntu` declarations the port copies, as 5.2 does. Verify it passes at v0.15.3 and fails when one hash is edited (checked once, then reverted).

## 6. Loads (spec `oval-source` "An OVAL release load replaces …", "An OVAL load that stores nothing fails", "OVAL loads record the upstream version"; designs D3, D6)

- [x] 6.1 Integration tests first in `internal/source/oval`, with fetch steps replaced through `WithFetchSteps` by sample bodies:
  - `TestLoadMigratesAndStampsFetchMeta`: an empty schema is migrated; `fetch_meta` holds revision `v0.15.3` and a recent `LastFetchedAt`, also for `fedora`;
  - `TestLoadReplacesOnlyItsRelease`: reloading `alpine/3.24` leaves `alpine/3.23` untouched (scenario "Reload");
  - `TestLoadFetchFailureKeepsRows` (scenario "Missing URL", store level);
  - `TestLoadInsertFailureKeepsRows`: a definition whose `DefinitionID` overflows its `varchar(255)` column fails the insert after the delete, and `debian/12`'s earlier rows remain (scenario "Insert fails part way");
  - `TestLoadSUSEPartialFailure`: the same failure in service pack `15.4` leaves `15` to `15.3` new and `15.4` onward old (scenario "SUSE service pack fails part way").

  Write `load.go` (the shared body, deferred `CloseDB`). Verify with `go test -tags integration ./internal/source/oval/...`.
- [x] 6.2 Test first: `TestLoadEmptyFailsBeforeWrite`. An Oracle sample without release `8.9` fails with `no definitions loaded for oracle 8.9` (scenario "Release the feed does not hold"). An earlier `oracle/9` load's rows and every other root are untouched. Implement the check (design D6). Verify the test passes.
- [x] 6.3 Test first: `TestEveryFamilyHasAStep`. Every family in `families.go` has a fetch step that calls the upstream fetcher design D3 names, or the ported Fedora fetcher. Fill in the steps. Verify the test and lint pass; real downloads are proven in groups 12 and 13.
- [x] 6.4 Integration test in `cmd/vulnfeed`: `TestIngestOvalReleaseFailsExit3` (TEST-011, OVAL case; phase 2 gate). After a first load of every alpine and debian item, a step for `debian/12` answering with goval's 404 error and fixture steps for the rest give:
  - exit 3;
  - `debian/12` `unavailable` with its error and its earlier rows kept;
  - the others loaded, with `upstreamVersion` `v0.15.3` on `/v1/sources` (scenario "Version recorded").

  Verify `go test -tags integration ./cmd/vulnfeed/...` passes.

## 7. Read driver, store and configured releases (spec `oval-source` "Serve reads OVAL data without writing", "Only configured releases are served", "OVAL answers before the first load and while the database is away"; designs D7, D8, D11)

- [x] 7.1 Test first: `TestNewDBName` (TEST-021, `oval`). Add `driver.go` and the empty `driver.s`. Verify the test and lint pass.
- [x] 7.2 Tests first: `TestResolve`, table-driven over the default snapshot:
  - `debian/12` resolves; `debian/11` and `gentoo/1` are 404;
  - `suse-enterprise-server/15.7` resolves to (`suse.linux.enterprise.server`, `15.7`) under O1 a;
  - `suse-enterprise-server/15.x` and `opensuse-leap/16.0.1` are 404;
  - an emptied family is 404.

  Add `store.go`: `NewStore`, the lazy driver and read pool, the snapshot, `ErrUnavailable`, `openCause` and the classification through `db.IsUndefinedTable`/`db.IsUnreachable`. Verify the tests pass.
- [x] 7.3 Integration tests first:
  - `TestServeReadsReadOnly` (TEST-004, OVAL): after a fixture load, every store read as the serve role leaves the table list and row counts unchanged;
  - `TestServeEmptySchemaCreatesNothing`;
  - `TestStoreNeverLoaded`: `42P01` gives empty answers;
  - `TestStoreUnavailable`: a closed port gives `ErrUnavailable` with no host in the error;
  - `TestStoreRecoversAfterOutage`, through the TCP forwarder pattern of `msrc`.

  Verify they pass.

## 8. DTOs and mappers (spec `oval-source` "OVAL definition fields"; design D10; owner decision O3)

- [x] 8.1 Tests first:
  - golden files in `testdata/*.golden.json` for one definition of each family, built in test code, including Debian's record, Red Hat's resolutions and Amazon's repository;
  - `TestDatePlaceholdersOmitted`: zero and `1000-01-01` dates are absent;
  - `TestOvalFieldCoverage`, over the ten goval model structs, each field mapped or omitted with a reason.

  Add `dto.go` and `map.go`. Verify the tests pass, and that `internal/api` registration rejects no name (each schema starts with `Oval`).

## 9. Lookups by package and CVE (spec `oval-source` "OVAL definitions by package", "OVAL definitions by CVE"; design D7)

- [x] 9.1 Integration tests first, over fixture loads of `amazon/2023`, `debian/12` and `suse-enterprise-server/15`:
  - `TestByPackageDedupAndOrder`: a definition with two matching package rows appears once; results in `definitionId` order;
  - `TestByPackageArch`: `aarch64` narrows Amazon's packages, and the parameter changes nothing for Debian;
  - `TestByPackageServicePack`: `15.7` reads the 15.7 root;
  - `TestByCve`: a known CVE gives its definitions, an unknown one an empty list.

  Add the two store reads. Verify they pass.

## 10. Advisories (spec `oval-source` "List OVAL advisories"; design D9; owner decision O4)

- [x] 10.1 Test first: `TestOvalTableNames`. `debians.dsa`, `definitions`, `roots(family, os_version)`, `advisories(definition_id)` and `cves(advisory_id, cve_id)` resolve from goval's models through `gorm.io/gorm/schema`. Add `table.go`. Verify the test passes.
- [x] 10.2 Integration test first: `TestDebianAdvisoriesMatchUpstream`. The same Debian fixture is loaded into a SQLite goval database (`NewDB("sqlite3", <temp file>, …)`) and into PostgreSQL; our narrow read equals upstream's `GetAdvisories` on SQLite. Also assert that upstream's `GetAdvisories` for Debian fails on PostgreSQL, so the workaround's reason is pinned. Add `debian_advisories.go`. Verify the test passes.
- [x] 10.3 Tests first:
  - `TestAdvisoryOrder`: byte order, with `cveIds` deduplicated and numeric;
  - `TestAdvisoryCacheStamp`: a changed `GetLastModified` drops only that key;
  - `TestAdvisoryCacheNeverLoaded`;
  - `TestAdvisoryCacheLRU` (64 keys);
  - integration `TestAdvisoriesPerFamily`: Alpine is empty, and the Amazon fixture repeats a CVE once.

  Add `lists.go` and `order.go`. Verify the tests pass.

## 11. API and wiring (spec `oval-source` operations; `api-contract`; designs D7 to D12)

- [x] 11.1 Tests first in `internal/source/oval` (`api_test.go`, with a fake reader):
  - operation IDs, tags and paths as in 06-ARCHITECTURE.md;
  - 404 problem+json for an unconfigured release and an unknown family;
  - 422 for a malformed `cveId`, an empty or 257-character `name`, and `limit=26`;
  - 503 without host, role or password;
  - 500 hiding its cause;
  - an empty `definitions` list and an empty page before a load.

  Add `api.go` (`Register`). Verify the tests pass.
- [x] 11.2 Integration tests first in `cmd/vulnfeed`:
  - `TestServeOvalOperations`: after fixture loads, all three operations answer 200, and a cursor walk of `listOvalAdvisories` at `limit=1` and at the default returns each item once (TEST-012, OVAL case);
  - `TestServeOvalRemovedRelease` (scenario "Release removed from configuration");
  - `TestSpecIgnoresOvalConfig` (TEST-014, OVAL case).

  Wire `moduleDeps.OVAL`, `modules` and the store in `serve.go` and `newServeHandler`. Verify the tests pass.
- [x] 11.3 Regenerate the contract: `go run ./cmd/vulnfeed spec`. Commit `api/openapi.yaml` and `api/openapi-3.0.yaml`. Verify:
  - the diff only adds the three operations, the `oval` tag and the `Oval*` and `PageOvalAdvisoryCves` schemas;
  - every new object schema has `additionalProperties: true`;
  - `info.version` stays `0.1.0`;
  - `make check` (which includes TEST-005 locally) passes.

## 12. Deployment, end to end and repository docs (spec `local-deployment`; design D12)

- [x] 12.1 Extend `deploy/e2e.sh` with the OVAL steps of design D12: Alpine 3.24 loaded and the three operations, the 404 for `debian/11`, and the alpine `3.99` real missing URL giving exit 1 and `unavailable`. Update `deploy/README.md`: OVAL is available; emptying a family needs the config file; the AL2 plain-HTTP catalog note (O6). Verify `bash -n deploy/e2e.sh` passes.
- [x] 12.2 Run `make e2e` with ports 5432 and 8080 checked free first. Verify every check passes, including the earlier CVE, CPE and MSRC ones (TEST-017, OVAL part).
- [x] 12.3 Update `CLAUDE.md`:
  - the repo map row for `internal/source/oval`;
  - the `serve` invariant: the linkname, the Debian narrow read, the ported Fedora fetcher;
  - the bump checklist from design D14.

  Verify `make hooks-test` passes and the protected-paths hook allows the edit.

## 13. Measurement (TEST-019, NFR-003; design D13; owner decision O7)

- [x] 13.1 Run one full default `ingest oval` on `vulnfeed-local` by hand, and record in `openspec/changes/add-oval-module/measurements.md`:
  - time per release;
  - the `oval` schema size and rows per root;
  - the ingest container's `memory.peak`;
  - the worst `listOvalByPackage` and a `listOvalByCve` per family (bytes, first and warm latency);
  - `listOvalAdvisories` for SLES 15.7 and Debian 12;
  - `serve` memory with every advisory cache built.

  Check the four gates. If any fails, stop for the owner with the figures and options. Verify the file holds every figure and the gate verdicts.

  Two gates failed; the owner chose O9 (page `listOvalByPackage`) and O10 (gate the advisory caches on their live data), raised at apply (design D13, D16).
- [x] 13.2 Page `listOvalByPackage` (O9, design D16). Tests first:
  - `TestReleaseRulesMatchUpstream`: hashes goval's `formatFamilyAndOSVer`, `major`, `majorDotMinor`, `getAmazonLinuxVer` and `filterByRedHatMajor` (`db/db.go`), as 5.2 does;
  - `TestNormalizeRelease`: our release normalisation for each family;
  - integration `TestPackagePagesMatchUpstream`: over fixture loads of every family, walking every page at `limit=1` and at the default gives exactly `definitions(GetByPackName(...))`, with and without `arch`, including SLES service packs; a never-loaded schema gives an empty page;
  - `api_test.go`: `listOvalByPackage` pages (25 and a cursor, a walk, 422 for `limit=26` and a bad cursor, an empty page before a load).

  Add `pages.go` (the narrow ID read, the page load through GORM on the read pool with goval's models and preloads, the ported `filterByRedHatMajor`), replace `Store.ByPackage` with the paged read, page the operation (`PageOvalDefinition`), and update `cmd/vulnfeed` tests, `deploy/e2e.sh` (`items` for the package call) and `deploy/README.md`. Regenerate `api/`: the diff only changes `listOvalByPackage`'s query and response and adds `PageOvalDefinition`; `info.version` stays `0.1.0`. Verify `make check` and `go test -tags integration ./internal/source/oval/... ./cmd/vulnfeed/...` pass.
- [x] 13.3 Advisory cache size (O10, design D13). Test first: `TestAdvisoryListBytes` computes the estimate for a small list by hand (40 bytes per advisory, 16 per string header, plus string bytes) and checks the cache's total follows builds and evictions. Add `advisoryListBytes`, log it with each build and the cache's total. Verify the tests pass.
- [x] 13.4 Measure again on `vulnfeed-local` (the loaded schema; rebuild `serve`): for SLES 15.7 `OES-release`, Ubuntu 22.04 `linux-riscv` and RHEL 9 `kernel-rt`, the first, a middle and the last page of `listOvalByPackage` (bytes, first and warm latency) and a full walk's time; the logged advisory cache total with every list built. Record them in `measurements.md` with the restated gates' verdicts (page at most 64 MB and 5 s warm; lists' live data at most 128 MB). Run `make e2e` again. If a gate fails, stop for the owner.

## 14. Final checks

- [x] 14.1 Run:
  - `go tool -modfile=tools/go.mod golangci-lint run`;
  - `go test ./...`;
  - `go test -tags integration ./...`;
  - `make check`;
  - `openspec validate --all --strict`;
  - `go run ./cmd/vulnfeed spec` followed by `git diff --exit-code api/`.

  Verify all pass. List the `docs/architecture/` IDs whose status moved, for the archive: TEST-003, TEST-004, TEST-008, TEST-009, TEST-011, TEST-012, TEST-014, TEST-017, TEST-019 and TEST-021; A-003; Q-006 answered; Q-007 and Q-008 touched; ADR-007 accepted (O5).

## Workflow follow-up

- `/openspec-verify-change add-oval-module`, then `/openspec-archive-change add-oval-module`. The archive hook scaffolds `sync-docs-add-oval-module`, which applies design D14's doc updates, the ADR-001 note and ADR-007's acceptance after the owner reviews its planning.
- Phase 2's gate is then met, and phase 4 (`harden-e2e-checks`, `review-security-pass`, which now carries the AL2 plain-HTTP exception, then the first push) is next.
