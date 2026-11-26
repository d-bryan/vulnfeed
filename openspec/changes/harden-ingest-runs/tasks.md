# Tasks

Each task is one commit, `harden-ingest-runs: <step>`. Integration tests run with `go test -tags integration` through testcontainers on Podman. The `SessionStart` hook exports `DOCKER_HOST` and `TESTCONTAINERS_RYUK_DISABLED=true`; see `CLAUDE.md` "Local environment". The order in each group is spec scenario, then a failing test, then code.

## 1. Fake source hooks (test support)

- [x] 1.1 Add three hooks to `internal/ingest/ingesttest/fake.go` (design D3, D4, D5, D8):
  - `Panic(label string, v any)`: the next load of `label` panics before it writes;
  - `AfterLoad(label string, fn func(ctx context.Context, sourceDSN string) error)`: runs after a successful load of `label`;
  - `SetUpstreamVersion(v string)`.

  Verify by extending `TestFakeLoadsRows` (`fake_integration_test.go`), or adding a sibling test, so each hook is exercised and `go test -tags integration ./internal/ingest/ingesttest/` passes.

## 2. CR-001: a source with no item has nothing to ingest (D1)

- [ ] 2.1 Add `TestSelectNoItems` to `internal/ingest/select_test.go` for "A source with no configured item has nothing to ingest": no flag gives `nil, nil`; `--family` gives a `*SelectionError` containing `has no configured item`. Verify that it fails against the current `Select`.
- [ ] 2.2 In `Select` (`internal/ingest/source.go`), check `len(src.Items()) == 0` first, as D1 describes. Verify with `TestSelectNoItems` and the existing `select_test.go` cases (`go test ./internal/ingest/`).
- [ ] 2.3 Add `TestIngestAllOvalWithoutReleases` to `cmd/vulnfeed/ingest_test.go`: `plan(newSources(cfg), "all", ingest.Selection{})` with all nine `sources.oval.*` lists empty plans `oval` with no items and the other three sources as usual, without error. Add `TestIngestOvalFlagWithoutReleases`: `ingest oval --family debian` exits 2 and stderr says `has no configured item`. Verify with `go test ./cmd/vulnfeed/`.
- [ ] 2.4 Add an integration test, `TestIngestOvalNoReleaseIsNothing` (`cmd/vulnfeed/ingest_integration_test.go`), for the scenario "Source with no configured item". `ingest oval` with empty lists exits 0, and an INFO line with `source=oval` says `nothing to ingest`. Verify with `go test -tags integration -run TestIngestOvalNoReleaseIsNothing ./cmd/vulnfeed/`.

## 3. CR-004: a panic in `Load` is the item's failure (D3)

- [ ] 3.1 Add `TestRunRecoversPanic` to `internal/ingest/run_integration_test.go` for "An item panics":
  - items `a`, `b` and `c`, with `b` panicking;
  - `a` and `c` succeed;
  - `b` is recorded with `load panicked`, and its earlier rows are kept;
  - the ERROR line has `item=b` and a `stack` attribute.

  Verify that it fails, because the test process crashes, before the code exists.
- [ ] 3.2 Add `loadItem` and `panicError` to `internal/ingest/run.go`, log the stack under `stack` and call `Run` through it. Update the godoc of `Source.Load` and `Run` to say that panics on goroutines that upstream starts stay fatal. Verify with `TestRunRecoversPanic`.
- [ ] 3.3 Add `TestIngestPanicExit3` to `cmd/vulnfeed/ingest_integration_test.go`: a fake with `a` loading and `b` panicking exits 3, not 2. Verify with `go test -tags integration -run TestIngestPanicExit3 ./cmd/vulnfeed/`.

## 4. CR-005 and CR-027: stopped sources, unrecorded outcomes, idle sessions (D2, D4, D5)

- [ ] 4.1 Add `Stopped` cases to `TestExitCodes` (`cmd/vulnfeed/errors_test.go`) for "A stopped source counts against the exit code":
  - `{Succeeded: 2, Stopped: 1}` exits 3;
  - `{Stopped: 1}` exits 1;
  - the partial message names the stopped count.

  Verify that they fail first.
- [ ] 4.2 Add `Result.Stopped` (summed by `Add`) in `internal/ingest/run.go`, and count it in `ingestOutcome` and `partialError` (`cmd/vulnfeed/errors.go`). Verify with `TestExitCodes`.
- [ ] 4.3 Add `TestRunUnrecordedOutcomeContinues` to `internal/ingest/run_integration_test.go` for "An outcome cannot be recorded":
  - the `AfterLoad` hook on `b` adds `CHECK (feed <> 'b')` to `meta.source_status`;
  - the result is `{Succeeded: 2, Failed: 1}` with no error;
  - `c` is recorded;
  - an ERROR line names `b`.

  Verify that it fails first.
- [ ] 4.4 Add `TestRunStopsWhenSessionLost` for "Hold lost": the `AfterLoad` hook on `a` calls `pg_terminate_backend` on the backend holding `LockKeys("fake")`, found through `pg_locks`. `b` is not loaded, `Run` returns an error, and the result has `Stopped: 1`. Verify that it fails first, because today's result has no `Stopped`.
- [ ] 4.5 In `Run`, on a failed status write: count the item `Failed`, then continue when `!conn.IsClosed() && ctx.Err() == nil`, otherwise return the error with `Stopped: 1`. Also set `Stopped: 1` on the connect and lock errors. Verify with `TestRunUnrecordedOutcomeContinues`, `TestRunStopsWhenSessionLost` and the existing `run_integration_test.go`.
- [ ] 4.6 Add `TestLockSurvivesIdleSessionTimeout` to `internal/ingest/lock_integration_test.go` for "Hold survives an idle-session timeout":
  - the container's superuser sets `ALTER ROLE <ingest> SET idle_session_timeout = '1s'`;
  - the first run holds item `a` for 2 s;
  - a second `Run` of the same source is `Busy`;
  - the first run records `a`.

  Verify that it fails first.
- [ ] 4.7 Build the lock connection with `pgx.ParseConfig`, `RuntimeParams["idle_session_timeout"] = "0"` and `pgx.ConnectConfig` (`run.go`). Verify with `TestLockSurvivesIdleSessionTimeout` and the existing lock tests.
- [ ] 4.8 Add `TestIngestAllSourceStopsOthersRun` and `TestIngestStoppedSourceExit1` to `cmd/vulnfeed/ingest_integration_test.go` for "A source whose run stops does not stop the others" and "Only a stopped source":
  - source `s` loads `a`, then its session is terminated through `AfterLoad`;
  - source `t` still loads;
  - the ERROR line names `s`;
  - the run exits 3, or 1 when nothing loaded.

  Verify that they fail first.
- [ ] 4.9 Change the target loop in `cmd/vulnfeed/ingest.go`: log `source run stopped; continuing with the next source` with `source` and `error`, keep going, and return `ingestOutcome(total)`. Verify with the 4.8 tests, `TestIngestBusyExit1`, `TestIngestPartialExit3` and `TestIngestAllRunsEverySource`.

## 5. CR-006: serialized preparation (D7)

- [ ] 5.1 Extend `TestLockKeysDistinct` (`internal/ingest/lock_test.go`) so that no known source's `LockKeys` equal `db.PrepareLockKeys()`. Add a `CheckSources` case in `select_test.go` that rejects a colliding source. Verify that both fail first, since the symbols are missing.
- [ ] 5.2 Add `db.AdvisoryLockNamespace` (`0x76666564`, moved from `internal/ingest/lock.go`) and `db.PrepareLockKeys()` (namespace, `0`) in `internal/db/prepare.go`. Make `ingest.LockKeys` use the namespace and `CheckSources` reject a collision. Verify with 5.1's tests and `go test ./internal/...`.
- [ ] 5.3 Add `TestPrepareConcurrent` to `internal/db/prepare_integration_test.go` for "Concurrent preparations on a fresh database" and "… on a prepared database":
  - 8 goroutines on a fresh database;
  - then 20 rounds on a prepared one with a status row;
  - every `Prepare` succeeds, and the row is kept.

  Verify that it fails, or flakes, against today's `Prepare`. If it cannot be made to fail, record that in the commit message: the review rated CR-006 PLAUSIBLE.
- [ ] 5.4 Make `SELECT pg_advisory_xact_lock($1, $2)` with `PrepareLockKeys()` the first statement of `Prepare`'s transaction. Verify with `TestPrepareConcurrent` and the existing `prepare_integration_test.go`.

## 6. CR-023: no database location in `lastError` (D6, O1)

- [ ] 6.1 Add `TestRedactForRecord` to `internal/ingest/redact_test.go` for "Connection string in a failure" and "Connection error in a failure":
  - real errors from `pgx.Connect` to `127.0.0.1:1` and to `db.invalid`;
  - a keyword DSN;
  - a URL DSN with `?search_path=cve`;
  - each wrapped in upstream's `"Failed to open DB. dbtype: %s, dbpath: %s, err: %w"`.

  The recorded text contains no host, port, user or database, and keeps `search_path=cve`, `dbtype` and the cause. The log text keeps the host, and the proxy host stays in both. Keep `TestRedact`'s cases for the log redactor. Verify that it fails first.
- [ ] 6.2 Split `newRedactor` into `newRedactors` (`forLog`, `forRecord`) with the structural and by-value location patterns of D6, and use `forLog` for log lines and `forRecord` for `RecordFailure` in `run.go`. Verify with `TestRedactForRecord`, `TestRedact` and `TestRunRedactsSecrets`.
- [ ] 6.3 Add `TestRunRecordsNoLocation` to `internal/ingest/run_integration_test.go`: an item fails with an error quoting the source DSN. The stored `last_error` has no host, port, user or database, and the ERROR log line still names the host. Verify with `go test -tags integration ./internal/ingest/`.

## 7. CR-054: a failure keeps the stored version (D8, O2)

- [ ] 7.1 Rewrite `TestRecordFailureKeepsVersion` (`internal/status/store_integration_test.go`) for the new `RecordFailure(ctx, d, k, at, errText)`, adding a library-versioned key:
  - a success with `v0.16.1`, then a failure, still shows `v0.16.1`;
  - a first-ever failure shows `""`.

  Update `TestRecordSuccess` and `TestRecordFailureKeepsSuccess`. Verify that it fails to compile first.
- [ ] 7.2 Drop `RecordFailure`'s `version` parameter: insert `''`, never update `upstream_version` on conflict. Remove `failVersion` from `Run`, and update the `LoadedVersioner` and `RecordFailure` godoc. Verify with `go test -tags integration ./internal/status/`.
- [ ] 7.3 Replace `TestRunWithoutLoadedVersioner` with `TestRunFailureKeepsLibraryVersion` for "Library version on failure" and "First load fails": succeed with `fake-v1`, call `SetUpstreamVersion("fake-v2")`, fail, and the record still says `fake-v1`; a fresh item that fails has `""`. Verify with `go test -tags integration ./internal/ingest/` and `TestRunRecordsLoadedVersion`.

## 8. Final checks

- [ ] 8.1 Run `go tool -modfile=tools/go.mod golangci-lint run` and `go test ./...`. Verify that both pass.
- [ ] 8.2 Run `make check`, which covers lint, tests, hooks-test and spec. Verify that `go run ./cmd/vulnfeed spec` leaves `api/` with no diff; this change has no OpenAPI change.
- [ ] 8.3 Run `make test-integration`. Verify that it passes within its 15-minute budget.
- [ ] 8.4 Run `openspec validate harden-ingest-runs --strict`. Verify that it passes. `--all` fails on sibling changes that have only a proposal, so run `openspec validate --all --strict` at archive time once they are planned.

## Workflow follow-up

- Run `/openspec-verify-change harden-ingest-runs`, then archive after the owner's review.
- The archive hook scaffolds `sync-docs-harden-ingest-runs` with the doc updates listed in `design.md`.
