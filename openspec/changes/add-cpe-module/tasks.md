# Tasks

Every task is one commit whose message starts with `add-cpe-module:`. Within each task:
- write the named tests first from their spec scenarios, see them fail, then write the code;
- run lint on its own before committing (`go tool -modfile=tools/go.mod golangci-lint run`).

Integration tests carry `//go:build integration` and use `internal/db/dbtest` (PostgreSQL 18.7 pinned by digest). Locally they run on Podman with the CLAUDE.md `DOCKER_HOST` and `TESTCONTAINERS_RYUK_DISABLED=true` settings. No test except the e2e script (group 12) and the measurement (group 13) touches the network: feed loads in tests replace the fetch step with fixture `FetchedCPEs` (task 4.1). Nothing under `docs/` is edited (design D17 lists the updates for `sync-docs-add-cpe-module`).

## 1. Upstream dependency and version (design D2)

- [x] 1.1 Test first: `TestUpstreamVersion` in `internal/source/cpe` asserts the version read from build info equals the `github.com/vulsio/go-cpe-dictionary` requirement in `go.mod` (`v0.10.0`, CON-003), and `TestUpstreamVersionUnknown` asserts `unknown` without the entry. Add the dependency (`go get github.com/vulsio/go-cpe-dictionary@v0.10.0`, then `go mod tidy`) and `version.go`. Verify:
  - the tests pass;
  - `go list -m github.com/vulsio/go-cpe-dictionary oras.land/oras-go/v2 github.com/cheggaaa/pb/v3 github.com/klauspost/compress` prints v0.10.0, v2.7.0, v3.3.0 and v1.20.4 (record any difference in the commit message);
  - lint passes, so depguard and `internal/archtest` (TEST-010) accept the new package.
- [x] 1.2 Re-check the CVE module against the raised `oras-go`: run `go test ./internal/source/cve/...` and `go test -tags integration ./internal/source/cve/... ./cmd/vulnfeed/...`. Verify both pass unchanged (`make e2e` with the Palo Alto GHCR load runs again in task 12.2).

## 2. Configuration (spec `service-config` "CPE feed switches", "CPE stale threshold setting"; design D11)

- [x] 2.1 Tests first in `internal/config`:
  - `TestCPESwitchDefaults`: `nvd` and `vuls` true, `jvn` false;
  - `TestCPESwitchEnv`: `VULNFEED_SOURCES_CPE_JVN=true`;
  - `TestCPESwitchInvalid`: `maybe` for `sources.cpe.vuls`, in YAML and in the environment, is rejected naming the key;
  - `TestCPEStaleAfterUnset`, `TestCPEStaleAfterSet` (`720h`), `TestCPEStaleAfterInvalid` (`0s`, `soon`, naming `sources.cpe.stale_after`).

  Add `Sources.CPE` (`CPESource`) with strict boolean validation, `BindEnv` for `sources.cpe.stale_after`, and `validateStaleAfter`. Verify the tests pass, and that a `cmd/vulnfeed` test maps an invalid CPE switch to exit 2.

## 3. The CPE source and its items (spec `cpe-source` "CPE feeds", `ingest-runs`, `service-cli`; designs D1, D2, D12)

- [x] 3.1 Tests first in `internal/source/cpe`:
  - `TestItemsOrder`: `nvd`, `vuls`, `jvn`, each `Switch` named `sources.cpe.<feed>`;
  - `TestItemsEnabled`: follows the configuration, `jvn` off by default;
  - `TestStaleAfter`: zero when unset, the value when set;
  - `TestApplyUpstreamSettings`: sets go-cpe's `config.Revision` to `UpstreamVersion()`.

  Add `source.go` (`NewSource`, `Name` `cpe`, `Schema` `cpe`, `WithLoadSteps`); `Load` dispatches through a step table that group 4 fills. Verify the tests pass.
- [x] 3.2 Tests first in `cmd/vulnfeed` (spec `service-cli`, `ingest-runs`, `cpe-source` "Listed in source status"):
  - `TestIngestUnknownSourceListsCpe`: `nope` → its name, `cve` and `cpe` on stderr, exit 2;
  - `TestIngestCpeAccepted`; `TestIngestAllIncludesCpe` (after `cve`);
  - `TestIngestCpeJvnDisabled`: `ingest cpe --feed jvn` under defaults → exit 2 naming `sources.cpe.jvn`;
  - `TestSourcesListsCpeFeeds`: three `cpe` entries after the `cve` ones, `jvn` `disabled`;
  - extend `TestServeLeavesUpstreamSettingsUnset` and its helper (`upstream_settings_test.go`) to assert go-cpe's `config.Revision` is empty after `serve` and `spec` (scenarios "Serve leaves them unset", "Spec leaves them unset");
  - extend `TestIngestAppliesSourceSettings` to cover `cpe` (scenario "CPE revision in place before the first item").

  Make `newSources` return `cve` then `cpe`. Verify `go test ./cmd/vulnfeed/...` passes.

## 4. Feed loads and the commit check (spec `cpe-source` "A CPE feed load replaces that feed's data", "CPE loads record the upstream version"; design D3)

- [x] 4.1 Integration tests first in `internal/source/cpe`, with fetch steps replaced by fixture `FetchedCPEs` through `WithLoadSteps`:
  - `TestLoadMigratesAndStampsFetchMeta`: on an empty `cpe` schema, `Load` migrates it and `fetch_meta` holds the revision `v0.10.0` and a recent `LastFetchedAt`;
  - `TestLoadReplacesOnlyItsFeed`: reloading `vuls` with new fixtures replaces its rows and leaves `nvd` fixture rows untouched (scenario "Reload");
  - `TestLoadFetchFailureKeepsRows`: a failing fetch leaves the earlier `vuls` rows (scenario "Unreachable feed");
  - `TestLoadInsertFailureKeepsRows`: a fixture CPE whose URI exceeds the 255-character column makes the insert fail after the delete; the earlier rows remain (scenario "Insert fails part way").

  Write the shared sequence (`NewDB`, `GetFetchMeta`, `OutDated`, `UpsertFetchMeta`, fetch, `InsertCpes`, `LastFetchedAt`, deferred `CloseDB`). Verify with `go test -tags integration ./internal/source/cpe/...`.
- [x] 4.2 Commit check (O5). Integration test first: `TestLoadDetectsUncommittedInsert` (scenario "New CPEs not committed"): a step that reports CPEs but writes nothing fails the load with "the new CPEs were not committed", both over earlier `vuls` rows and over an empty table; a normal reload, and a reload of an unchanged feed, pass. Add `TestCpeTableName`: `categorized_cpes` and the `id` and `fetch_type` columns resolve from `models.CategorizedCpe` through `gorm.io/gorm/schema`. Implement the `max(id)` read before the step and the post-insert count through a short-lived pgx connection on the ingest DSN (design D3). Verify the tests pass.
- [x] 4.3 Test first: `TestEveryItemHasAStep`: the step table covers `nvd` (`fetcher/nvd.FetchNVD`, `models.NVD`), `vuls` (`fetcher/vuls.FetchVuls`, `models.Vuls`) and `jvn` (`fetcher/jvn.FetchJVN`, `models.JVN`). Fill in the steps. Verify the test and lint pass. Real downloads are proven by tasks 12.2 (`vuls`) and 13.1 (`nvd`).
- [x] 4.4 Integration test in `cmd/vulnfeed`: `TestIngestCpeFeedFailsExit3` (TEST-011, CPE case): a failing `nvd` step and a fixture `vuls` step give exit 3, `nvd` `unavailable` with its error and its earlier rows kept, `vuls` loaded, and `upstreamVersion` `v0.10.0` on `/v1/sources` (scenario "Version recorded"). Verify `go test -tags integration ./cmd/vulnfeed/...` passes.

## 5. Read driver and store (spec `cpe-source` "Serve reads CPE data without writing", "CPE operations need the database"; designs D4, D9, D16)

- [x] 5.1 Test first: `TestNewDBName` (TEST-021 for `cpe`): `newDB("postgres")` returns a driver whose `Name()` is `"postgres"`. Add `driver.go` with the bodyless `//go:linkname newDB github.com/vulsio/go-cpe-dictionary/db.newDB`, `import _ "unsafe"` and an empty `driver.s` (S4 D1), with the same lint handling as `internal/source/cve/driver.go`. Verify the test and lint pass.
- [x] 5.2 Tests first (copied in kind from `internal/source/cve`, design D16):
  - `TestOpenRetries` (unit, injected opener): a failed open gives `ErrUnavailable` and is retried; a success is kept;
  - `TestReadUnreachableIsUnavailable` (unit): a network error, SQLSTATE 57P01 and 08006, unexpected EOF and a bad connection give `ErrUnavailable`; a syntax error does not;
  - `TestOpenCauseHidesDSN`: the logged open error never contains the DSN's password.

  Add `store.go`: the lazy driver (`OpenDB` only, `db.SourceDSN(serveDSN, "cpe")`), the lazy read pool, the error classification and `openCause`, and the `sources.cpe` snapshot. Verify the tests pass.

## 6. Narrow reads (spec `cpe-source` "Disabled CPE feeds look empty", "List the CPEs of a pair"; design D5, O1)

- [x] 6.1 Integration tests first:
  - `TestReadsMatchUpstream`: fixtures in all three fetch types, with names that include `_`; with every feed enabled, our pairs equal `GetVendorProducts`' two lists merged, our entries for each pair equal `GetCpesByVendorProduct`, and our CPEs for a title equal those `GetSimilarCpesByTitle` returns for it, all through the linknamed driver as the serve role;
  - `TestReadsMaskDisabledFeeds`: with `vuls` disabled, no pair, entry or title comes from `vuls` rows;
  - `TestReadsWildcardsLiteral`: product `linux%` and `linux_kerne_` match nothing;
  - `TestServeReadsReadOnly` (TEST-004, CPE): after a fixture load as the ingest role, every read through the serve role succeeds, and the `cpe` table list and row counts are unchanged;
  - `TestServeEmptySchemaCreatesNothing` and `TestReadsNeverLoaded`: on a prepared, never-loaded `cpe` schema, reads return nothing (`42P01`) and create no table.

  Add `rows.go`: names from `models.CategorizedCpe` via `gorm.io/gorm/schema`, `fetch_type = ANY($1)`, exact `=` for vendor and product, empty titles left out. Verify `go test -tags integration ./internal/source/cpe/...` passes.

## 7. DTOs, golden and coverage tests (spec `cpe-source` "CPE responses use the service's own types"; design D10)

- [x] 7.1 Add the field-coverage test over `models.CategorizedCpe` with `mapped` (`CpeURI`, `CpeFS`, `Deprecated`, `Title`, `Vendor`, `Product`), `used` (`FetchType`) and `omitted` (`ID` and the WFN attributes, each with a reason) lists; it fails on an unlisted or vanished field. Add the golden helper with `-update`. Write `CpeVendorProduct`, `CpeEntry` (`uri`, `formattedString`, `deprecated`), `CpeMatch` (`title`, `score`, `uri`, `formattedString`, `deprecated`) and `CpeSearchResult` (`matches`), their row mappers, and `testdata/vendor-products.golden.json`, `entries.golden.json`, `search.golden.json` (TEST-008). Verify the coverage and golden tests pass.

## 8. Cache and the two lists (spec `cpe-source` "List CPE vendor/product pairs", "List the CPEs of a pair", "CPE lists page with cursors", "CPE operations before the first load"; design D6)

- [x] 8.1 Unit tests first, against fake reads and stamps:
  - `TestListsRebuildOnNewStamp`, `TestListsSingleflight`, `TestListsErrorsNotCached`, `TestPairListsLRU` (128);
  - `TestListsNeverLoaded`: a missing `fetch_meta` gives empty lists and builds nothing;
  - `TestPairOrder`: byte order by vendor then product, each pair once, deprecated-only pairs included;
  - `TestEntryOrder`: by `uri`, current before deprecated, a CPE in both states twice;
  - `TestCursorKeys`: `\x00`-joined keys; `Valid` rejects a key without exactly one separator, or an entry key not ending in `0` or `1`.

  Add `lists.go` (copied in kind from `internal/source/cve/lists.go`, D16) and the two `api.Order` values. Verify the tests pass with `-race`.

## 9. Search (spec `cpe-source` "Search CPEs by title", "Search input limits"; design D8, O3)

- [x] 9.1 Unit tests first:
  - `TestSearchExactTitleScoresOne`;
  - `TestSearchOrder`: score descending, then title, then `uri`; equal scores give the same order on every call;
  - `TestSearchDropsZeroScores`: a query sharing no character gives no matches;
  - `TestSearchLimitCountsItems`: the top `limit` titles are flattened and cut at `limit` items;
  - `TestSearchParallelMatchesSerial`: the chunked scan returns what a single-goroutine scan of `edlib.StringsSimilarity(..., edlib.Jaro)` returns.

  Add `search.go`: the cached title set (an entry of the D6 cache), the parallel top-N in `GOMAXPROCS` chunks, then the read of the chosen titles' CPEs. Verify the tests pass with `-race`.

## 10. API and wiring (spec `cpe-source` operations, "Disabled CPE feeds look empty" scenario "Contract unchanged"; designs D9, D12)

- [x] 10.1 Tests first with `humatest`, against a fake reader:
  - `listCpeVendorProducts` and `listCpes` → 200 pages; `limit=51` and `limit=0` → 422; a cursor from another operation → 422 at `query.cursor`; an unknown pair → empty page;
  - `searchCpes` → 200; no `title`, `title=` or 129 characters → 422; `limit=0` and `51` → 422; no `limit` → at most 50;
  - reader unavailable → 503 problem+json naming no host, role or password; another read error → 500 with a generic body;
  - every operation has its explicit `OperationID` and the tag `cpe`.

  Add `api.go` (`Register(Reader, *slog.Logger) api.Module`) with `api.IDPageQuery` for the lists, and `minLength:"1"`, `maxLength:"128"`, `required:"true"` and the `limit` bounds for search. Verify the tests pass.
- [x] 10.2 Tests first in `cmd/vulnfeed`: `TestSpecIgnoresCpeConfig` (TEST-014): `spec` output is byte-identical with `sources.cpe.vuls=false` and `sources.cpe.jvn=true`. Add `moduleDeps.CPE`, `cpe.Register` in `modules`, and the CPE store in `serve` (built from the snapshot, opened by nothing at startup, closed by `newServeHandler`). Verify `go test ./cmd/vulnfeed/...` passes.
- [x] 10.3 Regenerate the contract with `make spec`, then inspect `api/openapi-3.0.yaml`: three operations under the tag `cpe`; `CpeVendorProduct`, `CpeEntry`, `CpeMatch`, `CpeSearchResult`, `PageCpeVendorProduct` and `PageCpeEntry` present and unique; `additionalProperties: true` on each; arrays nullable; `info.version` still `0.1.0`. Commit `api/`. Verify `make check` passes (spec diff clean).

## 11. Integration through the binary (spec `cpe-source` end to end)

- [x] 11.1 Integration tests first in `cmd/vulnfeed`, with fixture steps:
  - `TestServeCpeOperations`: after loading `nvd` and `vuls` fixtures, the three operations answer as the spec's examples, and a full walk of both lists at `limit=1` and at the default returns each item once (TEST-012, scenario "Cursor walk");
  - `TestServeCpeDisabledFeedWithOldRows` (TEST-014): load both, restart the serve handler with `vuls` disabled; no pair, entry or match comes from `vuls`;
  - `TestServeCpeAllFeedsDisabled`: empty pages and no matches;
  - `TestServeCpeNeverLoaded`: empty answers, and `/v1/sources` reports the enabled CPE feeds `never-loaded`;
  - `TestServeCpeFollowsLoad` (scenario "New pair after a load"): a reload that adds a pair shows it on the next walk without restarting.

  Verify `go test -tags integration ./cmd/vulnfeed/...` passes.

## 12. Compose config file and end-to-end check (spec `local-deployment`; designs D13, D14; Q-009)

- [x] 12.1 Test first: `TestLoadComposeConfigFile` in `internal/config` loads `deploy/config.yaml` and asserts it equals the defaults. Add the comment-only `deploy/config.yaml` documenting the `sources.cve` and `sources.cpe` switches (fall back to `sources: {}` if a comment-only file fails to load, and say so in the commit message). In `deploy/compose.yaml`, mount `${VULNFEED_CONFIG_FILE:-./config.yaml}` read-only at `/etc/vulnfeed/config.yaml` in `vulnfeed` and `ingest`, give `vulnfeed` `command: ["--config=/etc/vulnfeed/config.yaml", "serve"]` and `ingest` `entrypoint: ["/usr/local/bin/vulnfeed", "ingest", "--config=/etc/vulnfeed/config.yaml"]`. Add `VULNFEED_CONFIG_FILE` to `deploy/.env.example`. Update `deploy/README.md`: the file, the precedence (environment wins), "no credentials in the file", and restarting `vulnfeed` after a change; remove the Q-009 "defaults under compose" note. Verify the test passes and `podman compose -f deploy/compose.yaml config` renders both mounts.
- [x] 12.2 Extend `deploy/e2e.sh` (TEST-017 CPE part and Q-009; design D14):
  - before `up`, write a config file under `deploy/` (gitignored, removed on exit) with `sources.cve.cisco: false`, `sources.cpe.jvn: true` and `server.listen: 127.0.0.1:9090`, and set `VULNFEED_CONFIG_FILE` in the script's env file;
  - the existing `/healthz` check still passing on the published port shows the environment's `0.0.0.0:8080` wins over the file (scenario "Environment still wins");
  - `/v1/sources` reports `cve`/`cisco` `disabled` and `cpe`/`jvn` `never-loaded` (scenario "Serve honours the file");
  - `compose run --rm ingest cve --feed cisco` exits 2 naming `sources.cve.cisco` (scenario "Ingest honours the file");
  - `compose run --rm ingest cpe --feed vuls` exits 0; pick `vendor`, `product` and `title` from `cpe.categorized_cpes` with `psql`; `listCpeVendorProducts` holds the pair, `listCpes` for it has an entry with `uri` and `formattedString`, and `searchCpes?title=<title>&limit=1` returns that title with score 1 (scenario "Ingest loads a CPE feed").

  Check ports 5432 and 8080 are free, then run `make e2e`. Verify it passes, including the existing CVE checks with the raised `oras-go`; record the confirmed `categorized_cpes` table name and the check count in the commit message.

## 13. Measurement and gates (TEST-019, NFR-003; design D15, O4)

- [x] 13.1 On `vulnfeed-local`, run one full default `ingest cpe` and record in `openspec/changes/add-cpe-module/measurements.md`: wall time per feed; the `cpe` schema's total size; rows per fetch type; distinct pairs and titles; peak memory of the ingest container; the goroutine count at the end of the `nvd` load (a debug log line or `runtime.NumGoroutine` in a measurement-only build, not committed); peak temporary disk during the `nvd` fetch; `serve` memory with the pair set, the title set and ten pair lists built; first and warm latency of `listCpeVendorProducts`, `listCpes` for `linux`/`linux_kernel`, and `searchCpes` with `limit=50`. Note the date and machine. Verify every gate: peak ingest memory at most 6.3 GiB; warm `searchCpes` at most 1 s and the first after a load at most 10 s; CPE caches in `serve` at most 512 MB (256 MB until owner decision O6; `title` capped at 128 characters by O7). **If a gate fails, stop apply for the owner** with the measurement and the fallbacks in design D15.

## 14. Repository notes and final checks

- [x] 14.1 Update `CLAUDE.md` (not under `docs/`): the repo map row for `internal/source/cpe`; the `serve` invariant (the `cpe` module's linknamed `newDB` and its reads of `categorized_cpes`, with their tests); the upstream-bump check list from design D17; the compose config file (Q-009) in place of "sources.* keep their defaults". Verify `make hooks-test` still passes and the file states only what was built.
- [ ] 14.2 Run, in order, each on its own:
  - `go tool -modfile=tools/go.mod golangci-lint run`;
  - `go test ./...`;
  - `go test -tags integration ./...` (Podman);
  - `make check`;
  - `make e2e` (ports 5432 and 8080 checked free first);
  - `openspec validate --all --strict`.

  Verify all pass, and record the results in the final commit message.

## Workflow follow-up

- Verify the change (`/openspec-verify-change add-cpe-module`), then archive it after the owner's review. The archive commit triggers `sync-docs-add-cpe-module`, which carries design D17's updates into `docs/architecture/`, including the one-line ADR-005 amendment (O1) and the `04-DOMAIN-MODEL.md` CPE form (O2).
- `add-msrc-module` builds on the compose config file (task 12.1) and merges after this change.
