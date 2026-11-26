# Tasks

Every task is one commit, and each message starts with `add-msrc-module:`. Within each task:
- write the named tests first from their spec scenarios, see them fail, then write the code;
- run lint on its own before committing (`go tool -modfile=tools/go.mod golangci-lint run`).

Integration tests carry `//go:build integration` and use `internal/db/dbtest` (PostgreSQL 18.7 pinned by digest). Locally they run on Podman with the CLAUDE.md `DOCKER_HOST` and `TESTCONTAINERS_RYUK_DISABLED=true` settings.

Only the e2e script (group 9) and the measurement (group 10) touch the network. Every other test serves the resolve call and both files from an `httptest` server, through the base-URL option (design D2). Fixtures are hand-built, never real MSRC data (design D11).

## 1. Base and dependency

- [x] 1.1 Rebase `add-msrc-module` on `master` once `add-cpe-module` has merged (owner merge order). Verify:
  - `git log` shows `add-cpe-module`'s commits under this branch;
  - `make check` passes before any code of this change.

  Done 2026-11-26, before apply: rebased onto `master` 8dad650 without conflicts. `make check` passed: lint, unit tests, hooks-test 77/77, no `api/` diff. The planning commits were fast-forwarded to `master`. Design "Rebase review" records the re-check of O1 to O8.
- [x] 1.2 Add a commented `#  msrc:` block to `deploy/config.yaml` after the `cpe` block, in that block's form (design D12): `enabled: true`, `ref: main` (commented: a branch, tag or commit SHA; a SHA pins the data), `stale_after: 168h` (commented: unset means the global stale_after). Change nothing in `compose.yaml`. Verify:
  - every added line is a comment, so the file still changes no setting;
  - `make check` passes.

  The helper question this task used to carry is settled: `add-cpe-module` copied the helpers, and task 3.1 removes both copies (design D9).
- [x] 1.3 Test first: `TestUpstreamVersion` in `internal/source/msrc` asserts that the build-info version equals the `github.com/vulsio/windows-vuln-feed` requirement in `go.mod`, and `unknown` without build info. Add the dependency at `v0.0.0-20261125090156-eaf98924d2a7` (`go get`, then `go mod tidy`). Verify:
  - the test passes;
  - `go list -m github.com/vulsio/windows-vuln-feed` prints that version;
  - `go mod tidy` adds no other module to `go.mod`'s direct requirements and upgrades no existing one (diff reviewed);
  - lint passes, so depguard and `internal/archtest` (TEST-010) accept the new package.

## 2. Configuration (spec `service-config`, design D12)

- [x] 2.1 Tests first in `internal/config`:
  - `TestMSRCDefaults`: enabled true, ref `main`, `stale_after` zero;
  - `TestMSRCEnv`: `VULNFEED_SOURCES_MSRC_ENABLED=false`, `VULNFEED_SOURCES_MSRC_REF=<40-hex SHA>`;
  - `TestMSRCInvalid`: `maybe` for `enabled`, `../main`, `main?x=1`, `-x`, an empty ref and a 101-character ref, and `0s` for `stale_after`, each rejected and naming its key.

  Add `Sources.MSRC`. Verify the tests pass, and that a `cmd/vulnfeed` test maps an invalid `sources.msrc.ref` to exit 2.

## 3. Shared error helpers and the ingest version hook (spec `source-status`, design D7, D9)

- [x] 3.1 Move `isUndefinedTable` and `isUnreachable` to `internal/db` as `IsUndefinedTable` and `IsUnreachable`, with their unit cases moved to `internal/db` (`TestIsUnreachable`: network error, 57P01, 08006, unexpected EOF and bad connection give true; a syntax error does not). `cve` and `cpe` call them. Delete both copies, `internal/source/cve/store.go:234-262` and `internal/source/cpe/store.go:162-190`, so one implementation remains. Move `cpe`'s `isUndefinedTable` case from `store_test.go` into `internal/db`, and switch the call in `cpe`'s `rows_integration_test.go` to `db.IsUndefinedTable`. Leave each module's `ErrUnavailable`/`readError` in place (design D8, D9). Verify `go test ./internal/db/... ./internal/source/cve/... ./internal/source/cpe/...`, and the `cve` and `cpe` integration tests, pass unchanged.
- [x] 3.2 Tests first, for the `source-status` scenarios "Library version", "Data revision" and "Revision on failure":
  - `TestRunRecordsLoadedVersion` (integration, `internal/ingest`): a fake implementing `LoadedVersioner` records its loaded version on success, and keeps the earlier version on a later failure;
  - `TestRunWithoutLoadedVersioner`: `ingesttest.Fake` still records `UpstreamVersion()` on success and failure;
  - `TestRecordFailureKeepsVersion` (`internal/status`): an empty version keeps the stored one, and a non-empty version overwrites it.

  Add `LoadedVersioner` to `internal/ingest/source.go`, use it in `Run`, and change `RecordFailure`'s upsert. Verify the tests pass and the existing `cve` and `cpe` ingest tests are unchanged.

  Done with one addition the spec implies: the `SourceStatus.upstreamVersion` field doc said "upstream library version", which the modified requirement makes wrong for `msrc`. It now names the data commit for `msrc`. `api/` was regenerated in the same commit: one `description` line per file, no schema or type change.

## 4. The source, fetch and decode (spec `msrc-source` "MSRC item", "MSRC data comes from one commit of the configured ref", "MSRC input is checked before it is stored"; design D1 to D3)

- [x] 4.1 Tests first in `internal/source/msrc`:
  - `TestItems`: one item with no feed, enabled by `sources.msrc.enabled`, switch `sources.msrc.enabled`;
  - `TestStaleAfter`;
  - `TestApplyUpstreamSettingsNoop`.

  Add `source.go`. Verify the tests pass, and that `cmd/vulnfeed` `TestIngestMsrcFeedFlag` exits 2 with "does not use --feed".
- [x] 4.2 Tests first, against `httptest`:
  - `TestResolveRef`: 200 with a SHA → the SHA; 422 → an error naming the ref; a body that is not 40 lower-case hex characters → an error;
  - `TestDownloadLimits`: a compressed body over 64 MiB, and a body decompressing past 1 GiB (a generated gzip stream), each fail without a truncated success;
  - `TestDownloadProxy`: a configured `ingest.http_proxy` is used.

  Add `fetch.go`. Verify the tests pass.
- [x] 4.3 Tests first:
  - `TestDecodeVulnerabilities` and `TestDecodeSupersedence`: element by element, in order;
  - `TestDecodeRejects`: not an array, trailing data, an empty `CVEID` or `KBID`, U+0000 in a nested string, malformed JSON; each error names the file and the ID where there is one;
  - `TestDecodeSkipsEmptySupersedence`.

  Add `decode.go`. Verify the tests pass.

## 5. Tables, migrations and the load (spec `msrc-source` "An MSRC load replaces all MSRC data at once", "An unchanged commit is not reloaded", "A failed MSRC load keeps the data", "Serve reads MSRC data without writing"; design D4 to D6)

- [x] 5.1 Tests first (integration):
  - `TestMigrateCreatesTables`: the four tables exist in `msrc` only, and the serve role can select from each after `db.Prepare`;
  - `TestMigrateIdempotent`;
  - `TestMigrateNewerSchemaFails`.

  Add `migrate.go`. Verify the tests pass.
- [x] 5.2 Tests first (integration, with `httptest` serving two commits A and B):
  - `TestLoadReplaces`: B's rows exactly, after A;
  - `TestLoadReadsDuringLoad`: a concurrent reader sees A's record until B commits, never an empty table;
  - `TestLoadSkipsUnchangedCommit`: no file request, no row change, `LoadedVersion` A;
  - `TestLoadFailureKeepsRows`: a 404 file, a malformed file and a duplicate CVE ID each leave A's rows and return an error;
  - `TestLoadTempFilesRemoved`.

  Add `load.go`. Verify the tests pass.
- [x] 5.3 Wire `msrc.NewSource(cfg.Sources.MSRC, cfg.Ingest.HTTPProxy)` into `newSources` after `cve` and `cpe` (design D13). Tests first in `cmd/vulnfeed` (integration, `httptest` upstream):
  - `TestIngestMsrc`: exit 0, and `/v1/sources` shows `msrc` `ok` with the commit SHA as `upstreamVersion`;
  - `TestIngestMsrcFailsExit1` (TEST-011, MSRC case): rows kept, `unavailable`, version kept;
  - `TestIngestAllIncludesMsrc`;
  - `TestIngestMsrcBusyExit1` (TEST-016 re-run).

  Verify the tests pass.

## 6. DTOs, mapping and golden tests (spec `msrc-source` "MSRC records are returned as upstream states them"; design D10, D11)

- [x] 6.1 Tests first:
  - `TestGoldenMsrcVulnerability` and `TestGoldenKbSupersedence` (TEST-008), from fixtures covering the cases in design D11;
  - `TestMsrcFieldCoverage`: fails on any upstream field neither mapped nor omitted with a reason; `UpdateID`, `Product` and `UpdateIDs` are omitted, citing O3.

  Add `dto.go` (with `doc` tags, including the HTML note and the transitive `kbIds`) and `map.go`, then write the golden files with `-update` and review them. Verify the tests pass.

## 7. Read side and operations (spec `msrc-source` "Get an MSRC vulnerability", "Get KB supersedence", "MSRC ID formats", "Disabled MSRC source looks empty", "MSRC endpoints before the first load", "MSRC endpoints need the database"; design D8, D13)

- [x] 7.1 Tests first (unit, with a fake reader):
  - `TestGetMsrcVulnerability`: 200, and 404 with its detail;
  - `TestGetKbSupersedence`: 200, and 404 whose detail says no supersedence is recorded;
  - `TestMsrcIDFormats`: `ADV190017`, `cve-2024-38063`, `KB4503327` and `123` are 422;
  - `TestMsrcDisabled`: 404 without a read;
  - `TestMsrcErrors`: unreachable gives 503 naming no host, role or password; other errors give 500 with the cause hidden.

  Add `store.go` and `api.go`; `moduleDeps` gains `MSRC`, `modules` registers `msrc`, and `newServeHandler` builds and closes the store. Verify the tests pass.
- [x] 7.2 Tests first (integration):
  - `TestServeMsrcReadsReadOnly` (TEST-004, MSRC case): 200 from loaded rows, with no table or row change;
  - `TestServeMsrcNeverLoaded`: a prepared database with no `msrc` tables answers 404 for both operations, `serve` creates no table, and `/v1/sources` shows `never-loaded`;
  - `TestServeMsrcDisabledWithOldRows` (TEST-014, MSRC case);
  - `TestStoreMsrcUnavailableAfterOutage`: stopping PostgreSQL after a read gives 503.

  Verify the tests pass.

  Also added `TestStoreMsrcRecoversAfterOutage` for the spec scenario "Database back". A TCP forwarder in front of PostgreSQL is cut and then restored on the same port, and the same store answers again. A restarted test container would come back on another port.
- [x] 7.3 Regenerate the contract: `go run ./cmd/vulnfeed spec`. Test `TestSpecIgnoresMsrcConfig`: with `sources.msrc.enabled` false, both files are byte-identical (TEST-014). Verify:
  - `api/` diff against `master` holds only the two operations, the eight new schemas, and task 3.2's `upstreamVersion` description;
  - `info.version` is still `0.1.0`;
  - the `Msrc*`, `KbSupersedence` and `KbSupersededBy` names do not collide;
  - `make check` passes. Commit `api/`.

## 8. Repo documentation outside `docs/` (design D16)

- [x] 8.1 Update `CLAUDE.md`: a repo-map row for `internal/source/msrc`; the invariant notes that `msrc` sets no upstream globals (no-op `ApplyUpstreamSettings`) and has no linkname; the `LoadedVersioner` hook in the `internal/ingest` row. Update `deploy/README.md`: `ingest msrc`, `sources.msrc.ref` as the data rollback, and clearing `msrc.load_meta` to force a reload. Verify `make hooks-test` passes and the protected-paths hook allowed both edits.

## 9. End to end (TEST-017, MSRC part; design D14)

- [x] 9.1 Extend `deploy/e2e.sh` as design D14 describes. Check that ports 5432 and 8080 are free, then run `make e2e`. Verify the new checks pass against live GitHub data, and that the script still cleans up (`down -v`, project `vulnfeed-e2e`).

## 10. Measurement (TEST-019, NFR-003; design D15)

- [x] 10.1 On local compose (`vulnfeed-local`), run `ingest msrc` twice and record design D15's figures, with the data commit and the date, in `openspec/changes/add-msrc-module/measurements.md`. Verify the file holds every figure, or `UNVERIFIED` with the reason.

## 11. Final checks

- [ ] 11.1 Run, in order, each on its own:
  - `go tool -modfile=tools/go.mod golangci-lint run`;
  - `go test ./...`;
  - `go test -tags integration ./...` (Podman);
  - `make check`, which leaves no `api/` diff;
  - `make e2e`;
  - `openspec validate --all --strict`.

  Verify all pass, and record the results in the final commit message.

## Workflow follow-up

- Verify the change (`/openspec-verify-change add-msrc-module`), then archive it after the owner's review. The archive commit triggers `sync-docs-add-msrc-module`, which plans the `docs/architecture/` updates in design D16, including the ADR-007 note and the CON-003 rewording. `docs/` is not edited here.
