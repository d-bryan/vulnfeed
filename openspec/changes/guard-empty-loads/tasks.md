# Tasks

Each task is one commit, and every message starts with `guard-empty-loads:`.

Within each task:
- write the test first and see it fail (or, for a pinning test, see it pass against today's code), then change the code;
- run `go tool -modfile=tools/go.mod golangci-lint run` before committing.

Integration tests carry `//go:build integration` and use `internal/db/dbtest`. They run on Podman with the `CLAUDE.md` settings (`DOCKER_HOST`, `TESTCONTAINERS_RYUK_DISABLED=true`). No test touches the network: loads replace their fetch or step, as the existing load tests do.

Nothing under `docs/` is edited. The design lists the updates for `sync-docs-guard-empty-loads`. The OpenAPI output does not change, so `api/` is not regenerated, and `make check`'s spec diff proves this.

## 1. Baseline

- [x] 1.1 On branch `guard-empty-loads`, which already carries the planning commits, record the baseline before any code. Verify that `make check` and `make test-integration` both pass, and note the per-package times in the commit message.

## 2. CPE: empty fetch and short insert (design D2, D3, D6; spec `cpe-source`)

- [x] 2.1 Empty fetch fails before `InsertCpes` (D2; scenarios "Empty fetch over earlier CPEs" and "First load with an empty fetch").
  - **Test first:**
    - unit `TestFetchStepEmptyFails`: `fetchStep` with a fetcher returning empty `FetchedCPEs` and a fake `cpedb.DB` (the interface embedded, `InsertCpes` recorded) returns an error containing "no CPEs fetched", and `InsertCpes` is never called;
    - integration `TestLoadEmptyFetchKeepsRows`: over earlier `nvd` rows, a load with `fetchStep(emptyFetcher, models.NVD)` fails with "no CPEs fetched". `storedCPEs` is unchanged and `LastFetchedAt` has not moved. On an empty schema the same load fails too.
  - **Code:** `errNoCPEs` and the `n == 0` return in `fetchStep` (`internal/source/cpe/load.go:50-67`).
  - **Also:** remove the empty reload from `TestLoadDetectsUncommittedInsert`'s "reloads pass" case (`load_integration_test.go:217-222`), which asserted the old behaviour.
  - **Verify:** `go test ./internal/source/cpe/...` and `go test -tags integration ./internal/source/cpe/...` pass.
- [x] 2.2 Commit check compares counts (D3; scenarios "CPEs dropped by the insert", "Every CPE dropped", "Complete insert", "New CPEs not committed").
  - **Test first:** integration `TestLoadDetectsShortInsert`:
    - a `vuls` step that reports 3 CPEs and inserts 2 fails with "inserted 2 of 3 CPEs";
    - a `jvn` step that reports 2 and inserts 0 fails with "inserted 0 of 2 CPEs", and its error does not contain "still in place";
    - a `jvn` step that reports 3 and inserts 2 passes, because the exact check covers only `nvd` and `vuls`;
    - an `nvd` fixture with current and deprecated CPEs, all inserted, passes.

    Update `TestLoadDetectsUncommittedInsert`: "over earlier rows" keeps `errNotCommitted`, and "over an empty table" now expects "inserted 0 of 1 CPEs".
  - **Code:** in `checkCommitted` (`load.go:108-126`), `old > 0` gives `errNotCommitted`. Otherwise, a typed `shortInsertError{inserted, fetched}` is returned when `total < fetched` for `nvd` and `vuls`, or `total == 0` for any feed.
  - **Verify:** the integration tests above pass.
- [x] 2.3 A short insert still stamps `LastFetchedAt` (D6; requirement "A short CPE insert is reported": the CPE operations answer from the stored CPEs).
  - **Test first:** extend `TestLoadDetectsShortInsert`. After the `vuls` 2-of-3 failure, `fetch_meta.LastFetchedAt` has moved. After an `errNotCommitted` failure it has not (the existing assertion stays).
  - **Code:** in `loadWith` (`load.go:198-210`), on a `shortInsertError` (`errors.As`), set `meta.LastFetchedAt` and call `UpsertFetchMeta`, join any error to the check's, then return.
  - **Verify:** `go test -tags integration ./internal/source/cpe/...` passes.
- [x] 2.4 `CLAUDE.md`, the `cpe` invariant: the commit check after each insert also compares the row count with the fetched count (exact for `nvd` and `vuls`, zero for `jvn`), and an empty fetch fails before `InsertCpes` (`guard-empty-loads` D2, D3). Verify that `make hooks-test` passes and that the text names the tests from 2.1 and 2.2.

## 3. CVE: empty fetch before the insert (design D4; spec `cve-source`, "An empty CVE fetch fails before writing")

- [x] 3.1 The `nonEmpty` helper.
  - **Test first:** unit `TestNonEmpty` in `internal/source/cve`:
    - an empty sequence returns an error naming the feed ("no paloalto records fetched");
    - a sequence whose first pair is an error returns that error;
    - one pair, then many pairs, are re-yielded in order;
    - a consumer that stops early, followed by the returned `stop`, runs the source sequence's deferred clean-up (a flag set in a `defer`);
    - a panic in the source sequence comes out of the consumer's range.
  - **Code:** `nonEmpty[T any](feed string, seq iter.Seq2[T, error]) (iter.Seq2[T, error], func(), error)` over `iter.Pull2`, in `internal/source/cve/load.go`.
  - **Verify:** `go test ./internal/source/cve/...` passes.
- [x] 3.2 Wire it into the steps.
  - **Steps:**
    - `vulncheck`, `euvd`, `cisco` and `paloalto` call `nonEmpty` on `FetchConvert`'s sequence and `defer stop()` before `Insert*`;
    - `fortinet` fails with "no fortinet records fetched" when `len(advs) == 0` (`load.go:30-72`).
  - **Test first:** integration `TestLoadEmptyFetchKeepsRows` (scenarios "Empty advisory stream", "Empty advisory list", "First load with an empty fetch"):
    - over earlier `paloalto` rows, a step built like the real one (`nonEmpty` over an empty sequence, then `drv.InsertPaloalto`) fails with "no paloalto records fetched", and `CountPaloalto` is unchanged;
    - the same for `fortinet` with an empty slice;
    - on a fresh schema, an empty `cisco` step fails.

    To keep that wiring under test without the network, factor each feed's step body into a function that takes the fetch result, for example `paloaltoInsert(drv, seq)`.
  - **Verify:** `go test -tags integration ./internal/source/cve/...` passes.

## 4. CVE: count after every load (design D5, D6; spec `cve-source`, "A CVE load that leaves its feed empty fails")

- [x] 4.1 Post-load zero count.
  - **Test first:** integration `TestLoadEmptyAfterInsertFails` (scenario "Empty download inside the insert"). Over earlier `fortinet` rows, a replaced step `drv.InsertFortinet(nil)` commits an empty feed (replaced steps skip D4). The load fails with "fortinet holds no records after the load", and `CountFortinet` is 0.

    Add unit `TestFeedCountsCoverEveryFeed`: the feed-to-`Count*` table has an entry for each of the eight feed constants.
  - **Code:** a `feedCounts` map from feed to the `db.DB` method (`CountNvd` … `CountJvn`, go-cve v0.16.2 `db/db.go:51-58`). After a successful step, `loadWith` (`load.go:127-135`) calls it and fails on 0.
  - **Verify:** `go test ./internal/source/cve/...` and `go test -tags integration ./internal/source/cve/...` pass.
- [x] 4.2 A failed count still stamps `LastFetchedAt` (D6; scenario "Lists follow the emptied feed").
  - **Test first:**
    - extend `TestLoadEmptyAfterInsertFails`: `fetch_meta.LastFetchedAt` moved;
    - extend `TestLoadFailureKeepsRows`: a failing step still leaves it unchanged;
    - integration `TestListsFollowEmptiedFeed`, at store level, as the existing list tests are: build `listCveIds` over loaded `fortinet` IDs, empty the feed as in 4.1, and see the next walk list none of them.
  - **Code:** on the zero count, stamp as on success, join any error, and return the count error.
  - **Verify:** `go test -tags integration ./internal/source/cve/...` passes.

## 5. CVE: CR-030 record (design D9)

- [x] 5.1 Pin the outcome.
  - **Test (passes on today's code):** integration `TestLoadIteratorErrorKeepsRows` (scenario "Fetch fails part way"). Over earlier `euvd` rows, a step whose sequence yields one record, then an error, into `drv.InsertEuvd` fails, and `CountEuvd` read through a new driver still sees the earlier rows. This must be the test's last `euvd` load, because the uncommitted transaction keeps its row locks; say so in a comment.
  - **Code:** rewrite the comment at `internal/source/cve/load.go:17-20`. It should say that upstream deletes and inserts in one transaction; that `InsertEuvd`, `InsertCisco`, `InsertPaloalto` and `InsertFortinet` return without `tx.Rollback()` on a mid-stream error (go-cve v0.16.2 `db/rdb.go:916`, `:1428`, `:1523`, `:1185`); and that their rows survive because the transaction never commits.
  - **Verify:** `go test -tags integration ./internal/source/cve/...` passes.
- [x] 5.2 `CLAUDE.md`: the `cve` invariant and bump checklist gain:
  - the four `Insert*` that do not roll back, with `TestLoadIteratorErrorKeepsRows` and `TestLoadFailureKeepsRows`;
  - the empty-fetch peek and the post-load `Count*` (`TestLoadEmptyFetchKeepsRows`, `TestLoadEmptyAfterInsertFails`);
  - the source (`guard-empty-loads` D4, D5, D9).

  Verify that `make hooks-test` passes.

## 6. OVAL: package floor (design D7, O1; spec `oval-source`, "An OVAL load that stores nothing fails")

- [x] 6.1 `packagesFor` and the check.
  - **Test first:**
    - unit `TestPackagesFor`, beside `TestDefinitionsFor` (`internal/source/oval/load_test.go`), sums `AffectedPacks` over the same roots, with SUSE service-pack roots and roots of other releases ignored;
    - integration `TestLoadNoPackagesFailsBeforeWrite` (scenario "Definitions without packages"). Over a loaded `ubuntu/24.04`, a sample whose criterion comments are rewritten to an unknown phrase fails with "no affected packages loaded for ubuntu 24.04", and `stored(t, dsn)` is unchanged;
    - the Debian 12 sample, in which one definition has no package, still loads (scenario "Some definitions without packages"; already covered by `TestLoadReplacesOnlyItsRelease` or a new assertion).
  - **Code:** `packagesFor(f, rel, roots)` and the zero check after `definitionsFor` in `load` (`internal/source/oval/load.go:76-78`).
  - **Verify:** `go test ./internal/source/oval/...` and `go test -tags integration ./internal/source/oval/...` pass.

## 7. OVAL: unrecognised Ubuntu phrases counted (design D8, O1; spec `oval-source`, "Unrecognised Ubuntu phrases are counted")

- [x] 7.1 Tally in the converter, one warning per file.
  - **Test first:**
    - unit `TestUbuntuConvertUnknownPhrase`: two criteria with an unknown phrase give no package, the others give theirs, and the tally holds count 2 with the phrase as an example (at most 3 distinct examples);
    - `TestBuildUbuntuLogsOnce`: capture log15's root handler (restore it with `t.Cleanup`) and see exactly one `Failed to detect patch status.` record for the file, with `Count` 2;
    - update `TestUbuntuConvert`, `TestUbuntuConvertOlderPhrasing` and `TestUbuntuConvertObjectWithoutPackage` for the new return value.
  - **Code:**
    - `walkUbuntuCriterion` records instead of logging (`ubuntu.go:223-225`);
    - `ubuntuConvertToModel` returns the tally;
    - `buildUbuntu` (`glue_ubuntu.go:34-37`) logs once per file when the count is above 0;
    - add the change to the port header's list (`ubuntu.go:7-25`).
  - **Verify:**
    - `go test ./internal/source/oval/...` passes;
    - `TestUbuntuPortMatchesUpstream` passes unchanged;
    - the TEST-009 build goldens are unchanged (`ubuntu.golden.json`).

## 8. MSRC: empty file fails (design D10, O3; spec `msrc-source`, "An empty MSRC file fails the load")

- [ ] 8.1 Count what `CopyFrom` stored.
  - **Test first:** `internal/source/msrc` `TestLoadFailureKeepsRows` gains two cases through `msrctest` (scenarios "Empty vulnerability file", "Empty supersedence file"):
    - a vulnerability file holding `[]`;
    - a supersedence file whose entries all lack successors.

    Each fails with an error naming its file and keeps the earlier rows and recorded commit, as the existing cases check.
  - **Code:** `copyVulnerabilities` and `copySupersedence` (`internal/source/msrc/load.go:140-185`) keep `CopyFrom`'s `int64` and return "<file>: no records" on 0, inside `replace`'s transaction.
  - **Verify:** `go test -tags integration ./internal/source/msrc/...` passes, and so does the 1 MiB oversized case.

## 9. Integration checks

- [ ] 9.1 Exit codes follow from item errors. Confirm that `cmd/vulnfeed` `TestIngestCveFeedFailsExit3` and `TestIngestCpeFeedFailsExit3` (TEST-011) still pass: an empty load is one more item error, recorded `unavailable` with exit 3. Verify with `go test -tags integration ./cmd/vulnfeed/...`.
- [ ] 9.2 Run the full checks:
  - `go tool -modfile=tools/go.mod golangci-lint run`, `go test ./...`, `make check` (with the spec diff: `api/` unchanged) and `make test-integration` pass;
  - `openspec validate guard-empty-loads --strict` passes.

  Record the per-package times beside 1.1's in the commit message.

## Workflow follow-up

- The owner starts apply, and later the archive. The archive summary lists the doc updates in design.md ("Doc updates this change implies") for `sync-docs-guard-empty-loads`, including the CR-030 correction of `add-cve-module` design line 90 carried into `02` and `06`.
- `openspec validate --all --strict` runs before any PR, once the sibling changes' planning is complete.
