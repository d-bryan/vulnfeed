# Tasks

Every task is one commit, and each message starts with `harden-serve-http:`. Within each task:
- write the test first and see it fail;
- then write the code and see the test pass;
- run lint before committing (`go tool -modfile=tools/go.mod golangci-lint run`).

Integration tests run on Podman with the `CLAUDE.md` settings. No task edits `docs/`; the design lists the doc updates for `sync-docs-harden-serve-http`.

## 1. Baseline

- [ ] 1.1 Record the baseline on branch `harden-serve-http` (off `master`, already carrying the planning commits). Verify that `make check` and `make test-integration` pass, and note both in the commit message.

## 2. Server limits (spec service-cli, "Serve limits idle and slow connections"; design D1, O3)

- [ ] 2.1 Set the limits.
  - **Test first** (`cmd/vulnfeed/serve_test.go`):
    - `TestServeLimits` asserts the server `serve` builds has `IdleTimeout` 120 s, `WriteTimeout` 60 s, `MaxHeaderBytes` 64 KiB and `ReadHeaderTimeout` 10 s, and no `ReadTimeout`. To make that observable, extract `newHTTPServer(h)`.
    - `TestServeOversizedHeaders` sends an 80 KiB header to `startServe` and expects 431, with no handler called.
    - `TestServeIdleConnectionClosed` and `TestServeWriteTimeout` use the same constructor with the timeouts shortened through an unexported test hook: an idle keep-alive connection is closed, and a handler slower than the write timeout leaves the client without a complete response while a second connection is still served.
  - **Code:** the constants and `newHTTPServer` in `serve.go`. Each constant's comment gives its reason (O3).
  - **Verify:** the four tests pass; `go test ./cmd/vulnfeed/` passes.

## 3. Shutdown outcome (spec service-cli, "Serve starts the API"; design D2, O2)

- [ ] 3.1 Close the connections when a shutdown overruns.
  - **Test first:** `TestServeShutdownOverrun` stands in for SIGTERM, keeps a handler running past a shortened shutdown budget (a test hook), and expects:
    - `serve` returns nil (exit 0);
    - a WARN line saying the shutdown ran out of time;
    - the held connection closed, and the handler's request context cancelled.
  - **Code:** `serve` calls `srv.Close()` and logs WARN on the deadline, instead of returning the error.
  - **Verify:** the new test, `TestServeGracefulShutdown` and `TestServeSIGTERMExitsZero` pass.
- [ ] 3.2 Handle a second signal.
  - **Test first:** `TestServeSecondSignal` sends two values on the signal channel while a handler blocks. It expects that `serve` returns nil well before the 10 s budget, logs a WARN line saying the shutdown was forced, and closes the connection.
  - **Code:**
    - `newServeCmd` uses `signal.Notify` on a buffered channel (stopped with `signal.Stop` on return), in place of `signal.NotifyContext`;
    - `serve` takes the channel, starts `Shutdown` on the first value, and calls `srv.Close()` on the second;
    - `startServe` in the tests feeds the channel.
  - **Verify:** every `serve` test in `cmd/vulnfeed` passes, including `TestServeSIGTERMExitsZero` with the real binary.

## 4. Host check (spec api-contract, "Requests for unknown host names are refused"; spec service-config, "Allowed host names setting"; design D3, O1)

- [ ] 4.1 Add the `server.allowed_hosts` setting.
  - **Test first** (`internal/config/config_test.go`):
    - the default is an empty list;
    - YAML and `VULNFEED_SERVER_ALLOWED_HOSTS=vulnfeed.lan,api.home.arpa` both give two names;
    - `vulnfeed.lan:8080`, `*`, `192.0.2.1`, `http://x`, an empty entry and a 254-character name are each a usage error naming `server.allowed_hosts`.
  - **Code:**
    - `Server.AllowedHosts []string` (`mapstructure:"allowed_hosts"`) with its default;
    - list reading shared with `releaseList`'s string/list split;
    - a host-name check.
  - **Verify:** the config tests pass, and `cmd/vulnfeed` `TestSpecIgnoresConfig` (`spec_test.go:109`) gains the variable and still passes.
- [ ] 4.2 Add the middleware.
  - **Test first:** `internal/api/host_test.go` `TestCheckHost` is a table:
    - accepted: `localhost:8080`, `LOCALHOST`, `127.0.0.1:8080`, `[::1]:8080`, `[::1]`, `192.0.2.10:8080`, `[fe80::1%25en0]:8080`, and a configured `vulnfeed.lan:8080` in any case;
    - refused with 421 `application/problem+json` naming `server.allowed_hosts`, without the inner handler being called: `attacker.example:8080`, `localhost.attacker.example`, an empty `Host`, and an unlisted `vulnfeed.lan`.

    Also assert that a refusal logs one INFO line.
  - **Code:** `internal/api/host.go`, `CheckHost(next, allowed, logger)`, using `writeProblem` and `huma.Error421MisdirectedRequest`.
  - **Verify:** the test passes; `TestModuleBoundaries` (archtest) and depguard pass.
- [ ] 4.3 Wire the check into `serve`.
  - **Test first:** in `cmd/vulnfeed`, a test builds the handler through `newServeHandler` with `server.listen` `0.0.0.0:0` and with `127.0.0.1:0`. On both, `GET /healthz` answers 421 with `Host: attacker.example` and 200 with `Host: 127.0.0.1`. With `server.allowed_hosts: [vulnfeed.lan]`, `Host: vulnfeed.lan` answers 200.
  - **Code:** `newServeHandler` returns `api.CheckHost(a.Handler(), cfg.Server.AllowedHosts, logger)`. `spec` is unchanged.
  - **Verify:**
    - the test passes;
    - `go run ./cmd/vulnfeed spec` leaves `api/` unchanged (no 421 is declared);
    - `make test-integration` passes, since the serve integration tests call `127.0.0.1`.
- [ ] 4.4 Document the setting in the deployment files.
  - Add a commented `#server:` / `#  allowed_hosts: []` entry to `deploy/config.yaml`.
  - Add one paragraph to `deploy/README.md` beside the "no authentication" note (line 175): unlisted names get 421, and how to list one.
  - Add an e2e check to `deploy/e2e.sh`: a request to the published port with `Host: attacker.example` answers 421, which proves the check runs under compose's `0.0.0.0` listener.
  - **Verify:** `make e2e` passes with the new check counted. `harden-e2e-checks` also edits `e2e.sh`; rebase whichever lands second.

## 5. `listCpes` input limits (spec cpe-source, "Pair path value limits"; design D4)

- [ ] 5.1 Add `maxLength:"255"` to both path parameters.
  - **Test first:** in `internal/source/cpe/api_test.go`:
    - `TestCpeListsBadInput` gains a 256-character `vendor` and `product` (422 naming `path.vendor` and `path.product`);
    - a new case shows that a 255-character value (multibyte runes included) answers 200;
    - `TestCpeOperations` asserts `maxLength: 255` on both parameters in the OpenAPI document.
  - **Code:** the struct tags in `api.go`.
  - **Verify:** the tests pass.
- [ ] 5.2 Short-circuit NUL and invalid UTF-8.
  - **Test first:** `TestListCpesImpossibleValues`. The fake `Reader` counts `ListEntries` calls. `/v1/cpes/a%00b/c` and `/v1/cpes/golang/%FF` answer 200 with no items and no `nextCursor`, with zero reader calls and no log line.
  - **Code:** the check in the `listCpes` handler.
  - **Verify:** the test passes.
- [ ] 5.3 Stop caching empty pair lists.
  - **Test first:** `internal/source/cpe/lists_test.go` `TestEmptyPairListNotCached` drives the `ListEntries` build through the cache with the `stamps` fake and a counting build:
    - an empty result answers `nil, nil` and is built again on the next call;
    - a non-empty result is built once.
  - **Code:**
    - extract the build so the test can inject rows;
    - add the `errNoEntries` sentinel, mapped to `nil, nil` in `ListEntries`;
    - leave `internal/cache` unchanged.
  - **Verify:** the new test passes, and `TestPairListsLRU` and the cpe integration tests (`go test -tags integration ./internal/source/cpe/...`) still pass.

## 6. Search bound and cancellation (spec cpe-source, "Search runs within a concurrency bound"; design D5, O3)

- [ ] 6.1 Cancel the ranking.
  - **Test first:** in `search_test.go`, `TestRankTitlesCancelled` passes an already-cancelled context with a large title list and expects `context.Canceled`, with the scan stopping before every title is scored (count through a test hook or a timing bound). `TestSearchParallelMatchesSerial` and the other search tests are updated to the new signature.
  - **Code:**
    - `rankTitles(ctx, …) ([]scored, error)`, checking `ctx.Err()` every 4,096 titles per chunk;
    - `Search` returns the error before `titleCPEs`.
  - **Verify:** every `internal/source/cpe` unit test passes.
- [ ] 6.2 Add the 2-slot gate.
  - **Test first:** in `api_test.go`, the fake `Reader`'s `Search` blocks on a channel. Then:
    - `TestSearchBusy` starts 2 blocked searches, and expects a third to answer 503 problem+json with `Retry-After: 1` and a "busy" detail after the (test-shortened) slot wait;
    - `TestSearchSlotFrees` releases one of the two within the wait, and expects the third to answer 200;
    - `TestSearchWaitCancelled` cancels a waiting request's context, and expects it to return without taking a slot.

    `TestCpeOperations` asserts that `searchCpes` still declares only 422, 500 and 503.
  - **Code:** the gate in `Register` (`api.go`): constants `searchSlots = 2`, `searchWait = 2 * time.Second` and `retryAfter = "1"`, and `huma.ErrorWithHeaders` around `huma.Error503ServiceUnavailable`.
  - **Verify:** the tests pass; `go run ./cmd/vulnfeed spec` leaves `searchCpes` unchanged in `api/`.

## 7. `getCvesBatch` body errors (spec api-contract, "Body-reading operations declare the framework's body errors"; design D7, O5)

- [ ] 7.1 Declare the four statuses.
  - **Test first:** in `internal/source/cve` (the API tests):
    - `getCvesBatch` declares 400, 408, 413, 415, 422 and 503 in the OpenAPI document, each with `application/problem+json`;
    - posting `{"cveIds": [` gives 400, a 1 MiB + 1 body gives 413 and `Content-Type: text/plain` gives 415, all problem+json;
    - 408 is shown through `httptest.NewServer` with a client that sends the headers and stalls the body past Huma's 5 s `BodyReadTimeout`. Mark that case `testing.Short()`-skippable if it is too slow.
  - **Code:** `Errors: []int{400, 408, 413, 415, 422, 503}` in `cve/api.go`.
  - **Verify:** the tests pass.

## 8. Contract regeneration (design ADR check, O4)

- [ ] 8.1 Regenerate the contract.
  - Run `go run ./cmd/vulnfeed spec` and commit `api/openapi.yaml` and `api/openapi-3.0.yaml`.
  - Check the diff: only `maxLength: 255` on the two `listCpes` parameters, and the 400, 408, 413 and 415 responses of `getCvesBatch`.
  - `info.version` stays `0.1.0` (O4: the change is minor-class, and `add-service-foundation` D6 holds the number until the v0.1.0 tag). Say so in the commit message.
  - **Verify:** a second `spec` run leaves no diff, and `cmd/vulnfeed` `TestServedSpecEqualsWritten` (`spec_test.go:245`) passes.

## 9. Final checks

- [ ] 9.1 Run the full set and record the results in the commit message:
  - `go tool -modfile=tools/go.mod golangci-lint run`;
  - `make check`, which runs lint, `go test ./...`, hooks-test and the spec diff;
  - `make test-integration`;
  - `make e2e`;
  - `openspec validate harden-serve-http --strict`.

## Workflow follow-up

- `/openspec-verify-change harden-serve-http`, then archive. The archive summary lists:
  - the intended additive contract change, which TEST-006 may flag for `maxLength`;
  - the doc updates in design.md for `sync-docs-harden-serve-http`.
