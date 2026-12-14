# Tasks

Every task is one commit, and each message starts with `harden-ingest-fetch:`.

Within each task, the order is:
- the spec scenario it implements;
- a failing test;
- the code.

Lint before each commit (`go tool -modfile=tools/go.mod golangci-lint run`). Integration tests run against PostgreSQL through testcontainers on Podman, with the `CLAUDE.md` settings (`DOCKER_HOST` set to the Podman socket, `TESTCONTAINERS_RYUK_DISABLED=true`). Unit tests never touch the network: stalls, proxies and redirects come from `httptest` servers and refusing proxies.

No task changes the OpenAPI output, so `api/` stays unchanged and `spec` leaves no diff. No task edits `docs/`, `api/` or `Dockerfile`.

## 1. Baseline

- [x] 1.1 On branch `harden-ingest-fetch`, record the baseline before any code. Verify `make check` and `make test-integration` both pass, and note the times in the commit message.

## 2. Bounded default transport and the proxy (design D1, D2 b, D3, D10)

- [x] 2.1 **Install the bounded transport.** Spec: `ingest-runs` "A stalled fetch fails its item" and "The default HTTP transport is set by ingest only".
  - **Test first,** in `internal/ingest` (`upstream_test.go`), with the idle and header timeouts lowered through unexported package variables. After `SetUpstreamSettings`:
    - `http.DefaultTransport` is an `*http.Transport`, and `Clone()` works on it;
    - a server that sends headers and part of a body, then stalls, makes the body read fail with a timeout ("Server stops sending mid-body");
    - a server that never sends headers makes the request fail at the header timeout ("Server never answers");
    - a server that sends a chunk more often than the idle timeout completes ("Slow but steady transfer");
    - a pooled HTTP/1 connection reused just before its idle deadline still gets its response, because a write moves the deadline (D1);
    - with a proxy URL set, a request goes through a test proxy, and a proxy that stalls mid-body fails the same way ("Stall through the proxy");
    - each test restores Go's transport.
  - **Code:** in `internal/ingest/upstream.go`:
    - `SetUpstreamSettings(httpProxy string) error` replaces `http.DefaultTransport` with a clone of Go's default transport;
    - its `DialContext` wrapper moves the deadline on every `Read` and `Write`;
    - `ResponseHeaderTimeout` is 60 s and the idle timeout 2 min (constants, O2 a);
    - `Proxy` is `http.ProxyURL(httpProxy)`, or `http.ProxyFromEnvironment` when empty;
    - a proxy URL that does not parse returns an error that does not repeat the value.
  - **Verify:** the new tests pass.

- [x] 2.2 **Set `http-proxy` to empty** (O1 b). Spec: `ingest-runs` MODIFIED "Upstream library settings are set by ingest only".
  - **Test first:** `TestSetUpstreamSettings` expects `http-proxy` to be `""` whatever proxy is passed. A new assertion checks that the transport's `Proxy` returns the passed URL for an `https` and an `http` request.
  - **Code:**
    - `viper.Set("http-proxy", "")` and the doc comment in `upstream.go`;
    - update every caller of the new signature: `cmd/vulnfeed/ingest.go:46` (a returned error fails the command), `cmd/vulnfeed/cve_integration_test.go`, `internal/source/{cve,cpe,oval}/load_integration_test.go` and `internal/source/oval/fetch_test.go`;
    - `logUpstreamSettings` also logs the proxy, redacted with `ingest.RedactProxy`.
  - **Verify:**
    - `go test ./internal/ingest/... ./cmd/vulnfeed/...` passes;
    - `internal/source/oval` `TestEveryFamilyHasAStep` still sees every family's first host at the refusing proxy, now through the transport;
    - `internal/ingest` `TestRedact*` and `cmd/vulnfeed` `TestIngest*` show no proxy credentials in logs ("Recorded errors carry no secrets").

- [x] 2.3 **Serve and spec leave the transport alone.** Spec: `ingest-runs` "The default HTTP transport is set by ingest only", scenario "Serve leaves the transport alone".
  - **Test first:** in `cmd/vulnfeed/upstream_settings_test.go`, `TestServeSettingsHelper` records whether `http.DefaultTransport` is still Go's original value after `spec` and after building serve's handler. `TestServeLeavesUpstreamSettingsUnset` asserts it is.
  - **Code:** none expected.
  - **Verify:** the test passes. Add the transport check to `cmd/vulnfeed/ingest_integration_test.go:240`'s settings assertion.

- [x] 2.4 **The proxy covers the GHCR fetches** (CR-009). Spec: `service-config` "The ingest proxy covers every fetch", scenario "GHCR fetch through the proxy".
  - **Test first,** each module with its own refusing proxy, as in `internal/source/oval/fetch_test.go`, after `ingest.SetUpstreamSettings(proxyURL)`:
    - in `internal/source/cpe`, `fetchers[FeedNVD]()` fails, and the proxy saw `ghcr.io:443`. This fails on `master`: go-cpe's `fetch` has no proxy branch;
    - in `internal/source/cve`, go-cve's `fetcher.FetchFromGHCR("vuls-data-raw-paloalto-json")` fails the same way, and the proxy saw `ghcr.io:443`.

    Neither test may call the `fetchFile` paths, whose 20 retries with backoff would make the test slow.
  - **Code:** none beyond 2.1 and 2.2.
  - **Verify:** both tests pass, with no network access.

- [x] 2.5 **Item-level stall** (TEST-011, TEST-016). Spec: `ingest-runs` "A stalled fetch fails its item", scenarios "Server stops sending mid-body" and "Hold released after a stalled fetch".
  - **Test first,** in `internal/source/oval`, an integration test with the timeouts lowered. An OVAL item whose feed URL is a stalling `httptest` server (the Fedora port's base URL variables point there):
    - fails, recorded `unavailable` with a timeout error;
    - the earlier rows stay, and the next item loads;
    - a second `ingest.Run` of the source right after is not busy.
  - **Code:** none beyond 2.1. If the lowered timeout variables cannot be reached from the module's test, export a test-only setter from `internal/ingest` under a name that marks it for tests.
  - **Verify:** `go test -tags integration ./internal/source/oval/...` passes.

## 3. Bump guard on the upstream HTTP paths (design D8)

- [x] 3.1 **Guard each module's upstream client code.**
  - **Test first:** each module gets a test, with the mechanism of `TestFedoraPortMatchesUpstream` (`go list -m -json`, AST byte-range hashes):
    - `internal/source/cve` `TestHTTPPathsMatchUpstream` hashes go-cve's `fetcher.fetchFile`, `fetcher.FetchFromGHCR` and `fetcher/jvn.collectCertLinks`;
    - `internal/source/cpe` hashes go-cpe's `fetcher/util.fetchFile` and `fetcher/nvd.fetch`;
    - `internal/source/oval` hashes goval's `fetcher/util.fetchFileWithUA`.

    Each test also scans its upstream module's non-test `.go` files outside `commands/` and `cmd/` for `http.Client{`, `http.Transport{` and `"http-proxy"`, and fails on a site not in its list.
  - **Code:** the hash lists, set by hand after reading the functions at the pinned tags.
  - **Verify:** the tests pass. Editing one recorded hash makes its test fail (check by hand, then revert).

- [x] 3.2 **Update CLAUDE.md.**
  - In "Design invariants", the `http-proxy` value becomes empty, with `ingest.http_proxy` on the bounded default transport. The default transport and the git environment are listed as ingest-only process globals.
  - Add the three bump-guard tests to each upstream's bump checklist.
  - **Verify:** `grep -n 'http-proxy' CLAUDE.md` shows the new value, and `make hooks-test` passes.

## 4. Archive names (design D4)

- [x] 4.1 **Refuse non-local archive names.** Spec: `ingest-runs` "Archive entries stay inside their directory", scenario "Traversal entry in a GHCR layer".
  - **Test first:** `cmd/vulnfeed` `TestDefaultGODEBUG` runs `go list -f '{{.DefaultGODEBUG}}' .` and expects `tarinsecurepath=0` and `zipinsecurepath=0` in it. This fails on `master`, where the output is empty.
  - **Code:** two `//go:debug` lines above `package main` in `cmd/vulnfeed/main.go`, with a comment naming CR-038 and D4.
  - **Verify:**
    - the test passes;
    - `go vet ./cmd/vulnfeed` reports no misplaced directive;
    - `go build ./cmd/vulnfeed` succeeds.

- [x] 4.2 **Confirm the real artifact names.** Spec: scenario "Real artifacts still load".
  - Build the binary and run a full `vulnfeed ingest cve` and `vulnfeed ingest cpe`, the TEST-019 route, against a `vulnfeed-local` compose database (check ports 5432 and 8080 first).
  - Record in `measurements.md` the feeds run, and that no item failed with `insecure file path`.
  - **An insecure-path failure stops apply for the owner** (design Risks).
  - **Verify:** both runs exit 0 with every enabled item `ok` in `/v1/sources`.
  - **Route changed by the owner (2026-11-27):** the run uses the `vulnfeed-test` project of task 4.3 instead of `vulnfeed-local`, whose volume and `:local` images other worktrees share.

- [x] 4.3 **A reusable compose project for full real ingests** (owner-approved scope addition, 2026-11-27; done before 4.2).
  - `deploy/tests/compose.yaml`: an override of `deploy/compose.yaml` (the deployment's settings and hardening stay), with the project name `vulnfeed-test`, its own image tags `localhost/vulnfeed:test` and `localhost/vulnfeed-ingest:test`, and the API on `127.0.0.1:${VULNFEED_TEST_PORT:-18080}` only (`ports: !override`); its volume is `vulnfeed-test_pgdata`.
  - `deploy/tests/full-ingest.sh`: builds the test images, starts the stack with throwaway `test-only-` passwords, runs the ingests it is given (default `cve`, then `cpe`), samples each ingest container's memory and `/tmp`, prints each item's outcome, the schema sizes and `/v1/sources`, and removes the project, its volume and its images unless `--keep` (`--down` removes a kept stack). It refuses a busy port, port 8080 and an existing `vulnfeed-test` project, and names no other project.
  - `deploy/tests/README.md` (purpose, use, a full run's time, memory and disk, and that it reaches the network); `make full-ingest`; `deploy/tests/.env` git-ignored.
  - Hooks: `bash-guard.sh` accepts `vulnfeed-test` as this repository's project, stricter than before about look-alike names; `port-check.sh` checks 18080 (or `VULNFEED_TEST_PORT`) for it; `pin-check.sh` also checks compose files in `deploy/` subdirectories. New cases in `.claude/hooks/test/run.sh`.
  - CLAUDE.md: the repo map's `deploy/` row, the command list and "Local environment" name `vulnfeed-test`.
  - **Verify:** `make hooks-test` passes; `podman compose ... config` shows one published port, `127.0.0.1:18080`; a short run (`"cve --feed paloalto"`) and the full run of 4.2 pass and leave nothing behind.

## 5. Git environment (design D5)

- [x] 5.1 **Set the git environment at ingest start.** Spec: `ingest-runs` "Git runs without system, global or artifact hooks", scenario "Host binary run".
  - **Test first:** in `internal/ingest`:
    - after `SetUpstreamSettings`, the eight variables hold the `Dockerfile:38-46` values;
    - `git -C <tmp repo> config --get core.fsmonitor` and `--get core.hooksPath` print `false` and `/dev/null`, for a repository whose `.git/config` sets other values, with `HOME` pointing at a directory whose `.gitconfig` sets `core.hooksPath`. Skip when `git` is not on `PATH`;
    - each test restores the environment.
  - **Code:** `os.Setenv` of the eight variables in `SetUpstreamSettings`, with a comment tying them to the Dockerfile and to `add-cve-module` D15.
  - **Verify:** the tests pass.

- [x] 5.2 **Serve and spec set no git variables.** Spec: scenario "Serve leaves git settings unset".
  - **Test first:** `TestServeSettingsHelper` compares the eight variables before and after `spec` and serve's handler are built, and `TestServeLeavesUpstreamSettingsUnset` asserts they did not change.
  - **Verify:** the test passes.

## 6. MSRC per-record budget (design D6, O3 a)

- [x] 6.1 **Measure the largest raw record.**
  - With a throwaway script in the scratch directory (not committed), stream the current `vulnerability.json.gz` and `supercedence.json.gz` at the commit `main` resolves to, and find the largest record in bytes, counting the whitespace before it.
  - Record the commit, both maxima and the date in `measurements.md`.
  - **If the largest is over 1 MiB, stop for the owner** before fixing 16 MiB.
  - **Verify:** the figures are recorded.

- [x] 6.2 **Enforce the budget.** Spec: `msrc-source` "Each MSRC record has a size budget", scenarios "One huge record", "Long whitespace run" and "Records under the budget".
  - **Test first:** in `internal/source/msrc` `decode_test.go`, at the real 16 MiB budget:
    - a vulnerability array whose second record holds a 17 MiB string fails with the file name, `record 2` and `record too large`;
    - a supersedence array with 17 MiB of whitespace between records fails with `record too large`;
    - a 16 MiB minus 1 KiB record decodes;
    - the existing `TestDecode*` cases still pass.
  - **Code:**
    - in `decode.go`, a budget reader between the input and `json.Decoder`, and `errRecordTooLarge`;
    - `records` sets the limit to `dec.InputOffset()` plus the budget before each `More`, `Decode` and `end`;
    - a `recordBudget` constant (16 MiB), held on `Source` like `maxDecompressed`, with an unexported `withRecordBudget` option.
  - **Verify:** `go test ./internal/source/msrc/...` passes, and so does `go test -race -run TestDecode ./internal/source/msrc/` (time recorded).

- [x] 6.3 **Keep the rows on a too-large record** (TEST-011, MSRC case).
  - **Test first:** add a `record_too_large` case to `load_integration_test.go` `TestLoadFailureKeepsRows`, through `withRecordBudget(64 << 10)` and a 65 KiB record. The earlier rows are unchanged, and the error names `record too large`.
  - **Verify:** `go test -tags integration -race -run TestLoadFailureKeepsRows ./internal/source/msrc/` passes, in about a second.

## 7. MSRC redirects (design D7)

- [x] 7.1 **Refuse redirects off the first request's scheme and host.** Spec: `msrc-source` "MSRC redirects stay on GitHub over HTTPS".
  - **Test first:**
    - a table test of the redirect check:
      - `https` to `http` on the same host is refused;
      - `https` to another host is refused;
      - `https` to the same host on another path is followed;
      - the 11th redirect is refused.
    - `fetch_test.go` cases through `httptest`:
      - the raw server redirects a file to a second server: the load fails with the redirect refused, and the second server's request counter stays at 0 ("Redirect to plain HTTP" and "Redirect to another host");
      - the API server redirects the ref call to another path on itself, and the ref resolves ("Redirect on the same host").
  - **Code:** `CheckRedirect` on the client in `newFetcher` (`fetch.go:54-75`). The error names only the target's scheme and host.
  - **Verify:** `go test ./internal/source/msrc/...` passes, and so does the existing `TestDownloadProxy`.

## 8. Amazon Linux 1 refused (design D9, O4 a)

- [x] 8.1 **Refuse `amazon: ["1"]`.** Spec: `service-config` "Amazon Linux 1 is refused".
  - **Test first:** in `internal/config/oval_test.go`:
    - the file `sources.oval.amazon: ["2023", "1"]` and `VULNFEED_SOURCES_OVAL_AMAZON=1` each fail, naming `sources.oval.amazon` and plain HTTP;
    - `["2023", "2"]` loads;
    - `cmd/vulnfeed` gets an exit-2 test for the file case.
  - **Code:** a per-family refusal map on `ovalReleaseLists` (`config.go:99-108`), checked in the release-list validation after the format check.
  - **Verify:** `go test ./internal/config/... ./cmd/vulnfeed/...` passes.

## 9. Integration checks

- [x] 9.1 Run `go tool -modfile=tools/go.mod golangci-lint run` and `make check` (lint, test, hooks-test, spec). Verify both pass and `git status` shows no `api/` diff.
- [x] 9.2 Run `make test-integration`. Verify it passes within its 15-minute budget, and compare the per-package times with 1.1.
- [x] 9.3 Run `make e2e` (project `vulnfeed-e2e`). Verify every check passes: the ingest image now runs with the bounded transport and with the git variables set twice, by `ENV` and by `ingest`.
- [x] 9.4 Run `openspec validate harden-ingest-fetch --strict`, then `openspec validate --all --strict` once the sibling changes' planning is complete. Verify both report valid.

## Workflow follow-up

- The owner runs `/openspec-verify-change` and then archives the change.
- The archive commit triggers `sync-docs-harden-ingest-fetch`, which applies the doc updates listed in design.md: the 06 `http-proxy` row and the transport limits, trust boundary 1 and "Security", the Amazon row, 09's trust boundaries and the TEST-011/016 notes, the 08 note, and the `add-oval-module` D3/D5, `add-msrc-module` D3 and `add-cve-module` D15 notes.
- `review-security-pass` takes up the residuals recorded in design Risks: trickle feeds, a lazy fetch by a tampered artifact, older host git, and body-size caps.
