# Tasks

Every task is one commit whose message starts with `add-ingest-framework:`. Within each task:
- write the named test first from its spec scenario, see it fail, then write the code;
- run lint on its own before committing (`go tool -modfile=tools/go.mod golangci-lint run`).

Integration tests carry `//go:build integration` and use `internal/db/dbtest` (PostgreSQL 18.7 pinned by digest). Locally they run on Podman with the CLAUDE.md `DOCKER_HOST` and `TESTCONTAINERS_RYUK_DISABLED=true` settings.

## 1. Settings (spec `service-config`, designs D5, D7, D11)

- [x] 1.1 Tests first in `internal/config`:
  - `TestStaleAfterDefault`: 168h;
  - `TestStaleAfterEnv`: `VULNFEED_STALE_AFTER=72h`;
  - `TestStaleAfterInvalid`: `0s`, `-1h`, `soon` and `7d` are rejected, naming `stale_after`, and the `7d` error suggests `168h`;
  - `TestHTTPProxyDefault`: empty;
  - `TestHTTPProxyEnv`: `VULNFEED_INGEST_HTTP_PROXY`;
  - `TestHTTPProxyInvalid`: `ftp://user:secret@proxy`, `proxy:3128` and `http://` are rejected, naming `ingest.http_proxy`, and no error contains `secret`.

  Add `StaleAfter time.Duration` and `Ingest.HTTPProxy`. Verify the tests pass and `cmd/vulnfeed` maps these errors to exit 2.

## 2. Package boundaries (design D12)

- [x] 2.1 Add depguard rules: `internal/ingest` and `internal/status` deny `internal/source/`. Extend `internal/archtest` (TEST-010) with the same rule and a fixture that proves it catches a violation. Verify `go test ./internal/archtest/...` and lint pass.

## 3. Status table (spec `database-setup`, design D4)

- [x] 3.1 Integration tests first in `internal/db`:
  - `TestPrepareCreatesStatusTable`: `meta.source_status` exists with the design's columns and primary key, and the serve role can select from it;
  - `TestPrepareKeepsStatusRows`: a row inserted before a second `Prepare` is still there.

  Extend `TestPrepareCreatesSchemas` to assert `public` is still empty. Add the `CREATE TABLE IF NOT EXISTS` to `Prepare`'s transaction. Verify with `go test -tags integration ./internal/db/...`.

## 4. Status records and derivation (spec `source-status`, designs D4, D5)

- [x] 4.1 Unit tests first in `internal/status`: `TestDerive`, table-driven with a fixed clock, covering:
  - `disabled` with recorded loads;
  - `never-loaded`;
  - `unavailable` after a success, keeping `lastSuccessAt`;
  - `ok` at 6 days and `stale` at 8 days with a 7-day threshold;
  - `ok` at 8 days with a 30-day source threshold;
  - a source threshold of 0, which falls back to the global value.

  Implement `Derive`. Verify the tests pass.
- [x] 4.2 Integration tests first:
  - `TestRecordSuccess`: attempt and success times set, error cleared, version stored;
  - `TestRecordFailureKeepsSuccess`;
  - `TestRecordNeverDeletes`: rows of items no longer configured remain;
  - `TestListRows`: reads as the serve role.

  Implement the status store (upsert on the ingest pool; read on any pool, schema-qualified). Verify with `go test -tags integration ./internal/status/...`.

## 5. Upstream log routing (spec `service-cli` "Structured logs", design D6)

- [x] 5.1 Add `github.com/inconshreveable/log15 v3.0.0-testing.5+incompatible`, and check that `go.sum` and the indirect versions match the design's table. Tests first in `cmd/vulnfeed`:
  - `TestUpstreamLogLevels`: Crit and Error give ERROR, Warn gives WARN, Info gives INFO, and Debug is dropped;
  - `TestUpstreamLogErrKey`: `err` becomes `error`, and every line carries `logger: upstream`;
  - `TestUpstreamLogNotOnStdout`: through `run()`, a log15 call writes one JSON line to stderr and nothing to stdout.

  Install the handler in `run()` before any subcommand. Verify the tests pass.

## 6. Upstream settings (spec `ingest-runs` "Upstream library settings are set by ingest only", design D7)

- [x] 6.1 Add `internal/ingest/upstream.go` with `SetUpstreamSettings(proxy string)` and `UpstreamSettings() map[string]any`, and a forbidigo path exclusion for that file only in `.golangci.yml`. Tests first:
  - `TestSetUpstreamSettings`: every key holds the design's value, including `log-json` true and `threads == runtime.NumCPU()`;
  - `TestForbidigoStillBansViperElsewhere`: a lint probe on its own line, removed after it fails as expected.

  Verify the tests and lint pass.

## 7. Ingest runs (spec `ingest-runs`, designs D2, D3, D8, D9, D12, D13)

- [x] 7.1 Define `Source` and `Item`, and the selection logic. Unit tests first:
  - `TestSelectAll`;
  - `TestSelectFeed`;
  - `TestSelectUnusedFlag`: `--family` on feed-only items;
  - `TestSelectUnknownValue`: lists the valid values;
  - `TestSelectDisabledOnly`: names the config switch;
  - `TestSourceNameAllReserved`.

  Implement them. Verify the tests pass.
- [x] 7.2 Add the fake source `internal/ingest/ingesttest`: configurable items, failures and errors; it loads rows into its own table in the `cve` schema through the source DSN. Verify its own test, `TestFakeLoadsRows`, passes under `-tags integration`.
- [x] 7.3 Integration tests first for `ingest.Run`:
  - `TestRunLoadsEnabledItemsInOrder`;
  - `TestRunSkipsDisabled`: no status row written;
  - `TestRunNothingEnabled`: INFO line, result 0;
  - `TestRunSkipsAndFlagsFailedItem`: `a` and `c` succeed, `b` is recorded failed, an ERROR line names source, item and error, and `b`'s earlier rows are unchanged (TEST-011, framework half);
  - `TestRunRedactsSecrets`: an item error containing the database password and the proxy's `user:secret` is stored and logged without either.

  Implement `Run` (per-source DSN, item loop, status write after each `Load`, redaction). Verify the tests pass.
- [x] 7.4 Integration tests first for the lock:
  - `TestLockBusy`: a second run of the same source returns busy, loads nothing, records nothing;
  - `TestLockReleasedOnKill`: the test binary re-executes itself as a helper that takes the lock, the parent kills it with SIGKILL, then the parent's run proceeds;
  - `TestLockDifferentSources`;
  - `TestLockKeysDistinct` (unit).

  Implement the advisory lock (`pg_try_advisory_lock(0x76666564, crc32(source))` on a dedicated connection). Verify the tests pass (TEST-016).

## 8. The ingest command (spec `service-cli`, designs D2, D8, D9)

- [x] 8.1 Tests first in `cmd/vulnfeed`, with the fake source injected through a `sources` seam:
  - `TestIngestUnknownSource`: `ingest cve` still exits 2 naming `cve`;
  - `TestIngestMissingArg`;
  - `TestIngestAllAccepted`;
  - `TestIngestAllWithFlags`: exit 2, "selection flags need a single source";
  - `TestIngestUnknownFeed`: exit 2, lists the feeds;
  - `TestIngestDisabledFeed`: exit 2, names the switch.

  Add `all` and the `--feed`, `--family` and `--release` flags. Verify the tests pass.
- [x] 8.2 Integration tests first:
  - `TestIngestPartialExit3`;
  - `TestIngestAllFailExit1`;
  - `TestIngestBusyExit1`: standard error says the source is already being ingested;
  - `TestIngestAllNoSources`: prepares, INFO "nothing to ingest", exit 0;
  - `TestIngestSelectedFeedOnly`;
  - `TestIngestSetsUpstreamSettings`: `UpstreamSettings()` is set after the run starts, and the proxy is logged without userinfo.

  Wire `SetUpstreamSettings`, `Prepare` (once) and `Run` into the command, and add `exitPartial = 3` and the result-to-exit mapping. Verify the tests pass.
- [ ] 8.3 Update `deploy/README.md`:
  - `ingest all`;
  - the exit codes 0, 1, 2 and 3;
  - `VULNFEED_STALE_AFTER` and `VULNFEED_INGEST_HTTP_PROXY`.

  Verify every command in it still runs as written against `podman compose`.

## 9. `GET /v1/sources` (spec `source-status`, designs D10, D16)

- [x] 9.1 Unit tests first in `internal/status`:
  - `TestListSourcesOperation`: `listSources`, tag `meta`, 200 `SourceList` with nullable `items` of `SourceStatus`, the status enum, and a documented 503 referencing `ErrorModel`;
  - `TestListSourcesNoSources`: 200, `items` empty or null;
  - `TestListSourcesOrderAndStates`: through a fake reader with a fixed clock, items come back in source order, an unloaded item is `never-loaded` with no times, and empty `feed` and `release` are omitted;
  - `TestListSourcesReadError`: 503 problem+json, no host or role in `detail`.

  Implement `status.Register`. Verify the tests pass.
- [x] 9.2 Wire it in `cmd/vulnfeed/modules.go`: the serve pool in `serve`, a nil reader in `spec`. Integration tests first:
  - `TestServeListSources`: rows written by the ingest role are read by `serve`;
  - `TestServeListSourcesDatabaseDown`: 503;
  - `TestOnlyIngestWrites`: snapshot every table in the five schemas, call `/v1/sources` with an item 8 days old, see `stale`, and the snapshot is unchanged;
  - `TestServeLeavesUpstreamSettingsUnset`: `UpstreamSettings()` all nil after `serve` and `spec` start.

  Verify the tests pass and `TestSpecIgnoresConfig` still passes.
- [x] 9.3 Run `go run ./cmd/vulnfeed spec` and commit the regenerated `api/openapi.yaml` and `api/openapi-3.0.yaml` (additive: `listSources`, `SourceList`, `SourceStatus`; `info.version` stays 0.1.0). Verify a second run leaves `git diff --exit-code api/` clean and the `api-contract` tests pass.

## 10. Project notes

- [x] 10.1 Update `CLAUDE.md`:
  - the invariants: the viper key list with values (`log-json` true), the one file allowed to set them, the log15 bridge, and `debugSQL` always false;
  - the repo map: `internal/ingest`, `internal/status`.

  Verify the paths and names it cites exist (`rg` each one).

## 11. Final checks

- [ ] 11.1 Run, in order, each on its own:
  - `go tool -modfile=tools/go.mod golangci-lint run`;
  - `go test ./...`;
  - `go test -tags integration ./...` (Podman);
  - `make check`;
  - `make e2e` (ports 5432 and 8080 checked free first);
  - `openspec validate --all --strict`.

  Verify all pass, and record the results in the final commit message.

## Workflow follow-up

- Verify the change (`/openspec-verify-change add-ingest-framework`), then archive it and sync the specs after the owner's review.
- The doc updates listed in design.md go to the owner (or `sync-architecture-docs`); `docs/` is not edited here.
