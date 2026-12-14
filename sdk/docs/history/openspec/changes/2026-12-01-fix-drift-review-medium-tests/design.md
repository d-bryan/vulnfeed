# Design

## Context

See proposal.md (Why).

`test/stack.sh` starts the integration stack with `"$ENGINE" compose -f test/compose.yaml`:
1. It refuses ports already answering.
2. It exports `VULNFEED_SERVE_IMAGE` from `build/sdktool lock image serve`.
3. It polls `/readyz` on both API ports once a second, for up to 120 seconds after `compose up -d`.
4. On timeout it prints `compose logs` and exits 1.
5. It runs the command, and a trap runs `compose down` on every exit.

`test/prism/with-mock.sh` installs Prism from `test/prism/pnpm-lock.yaml`, starts `prism mock` on `127.0.0.1:4010` with `spec/upstream/openapi.yaml`, logs that to `build/prism.log`, runs the command, and kills Prism on exit. Neither script has a test today.

The integration suite itself needs the pinned server image, a local snapshot and a container engine, so it stays out of `make check` (ADR-0017). The scenarios about the stack's own control flow do not need any of that.

## Goals / Non-Goals

**Goals:**
- Every scenario of `integration-testing` and `contract-testing` that the review listed has a test that runs in `make check`, or is mapped to the test that already exercises its behavior.
- No container starts in `make check`.

**Non-Goals:**
- Starting the real stack in CI.
- New SDK-level negative tests beyond the Go one (see proposal, Out of scope).

## Decisions

### D1: Test `test/stack.sh` with a fake engine and stand-in APIs

`tools/sdktool/repocheck/stack_test.go` runs the real `test/stack.sh` with:
- **`ENGINE`:** a fake engine script in a temporary directory. It appends each call's arguments and the current `VULNFEED_SERVE_IMAGE` to a log. On `up` it creates a marker file. On `logs` it prints `fake service log`. On `down` it creates a second marker.
- **`VULNFEED_FULL_PORT` and `VULNFEED_PARTIAL_PORT`:** two free ports. The test starts two Go HTTP servers on them only after the `up` marker appears, because `stack.sh` refuses ports that already answer. Each server answers `/readyz` with `200`, or with `503` until a set number of probes has passed, or always `503`.
- **The command:** an `sh -c` script that records `VULNFEED_URL`, `VULNFEED_PARTIAL_URL` and the partial `/readyz` status at the moment it starts, then exits with a chosen code.

`stack.sh` needs `build/sdktool`, which the CI job `sdktool` does not build, so the test builds it first with `go build -o <root>/build/sdktool`, as the Makefile does. Cases:

| Scenario | Setup | Asserts |
|---|---|---|
| Healthy stack | both `200` | exit 0, command ran, `compose down` called |
| One instance still starting | partial `503` for the first 2 probes | the command saw partial `200`, the partial server served at least 2 `503` before |
| Broken database connection | partial always `503`, `STACK_READY_WITHIN=2` | exit 1, stderr names the timeout, `compose logs` called and `fake service log` printed, `down` called, command not run |
| Failing test | both `200`, command exits 1 | exit 1, `down` called |
| New pin | both `200` | the `VULNFEED_SERVE_IMAGE` at `up` equals `build/sdktool lock image serve` |
| Moved ports | the two free ports | the command's `VULNFEED_URL` and `VULNFEED_PARTIAL_URL` use them |

The timeout override is the one change to `stack.sh`: `ready_within=${STACK_READY_WITHIN:-120}`, documented in its header as for tests. The requirement "Readiness timeout" (120 seconds) is unchanged, because nothing but the test sets it.

The test needs `bash` and `curl`, which `stack.sh` already needs. It writes `build/stack.log` as a real run does.

### D2: Static checks of the stack's wiring

Same file:
- **Port bindings:** every `ports:` entry in `test/compose.yaml` starts with `127.0.0.1:` and defaults to 8080 or 8081.
- **New pin:** the `api` and `api-partial` image is `${VULNFEED_SERVE_IMAGE...}`.
- **Disabled OVAL family:** both instances mount `./fixtures/vulnfeed-config.yaml`, the file `sdktool fixtures` uses (`fixtures.Settings`), and that file sets `ubuntu: []`.
- **Partial database:** `api-partial` uses the database `vulnfeed_partial`, and `test/postgres/init/20-fixtures.sh` restores `fixtures-partial.dump` into it.

The runtime halves of "Partial database" and "Disabled OVAL family" are already the `sdk-scenarios` tests "Partial server reports OVAL never loaded" and "Every configured source is listed", run in all five SDKs by `make test-integration`. The static test names them in its comments.

"Single target" goes in `lang_test.go`: `make -n test-integration LANG=python` prints `for t in python;` and no other target.

### D3: Test `with-mock.sh` against the real Prism, in `make test-contract`

`tools/sdktool/repocheck/prism_mock_test.go`, build tag `prism`, runs `test/prism/with-mock.sh`:
- **Passing run:** with `true` it exits 0, and nothing answers on `127.0.0.1:4010` afterwards.
- **Failing run:** with `false` it exits 1, and nothing answers afterwards.
- **Mock serves the 3.1 file:** `build/prism.log` names `spec/upstream/openapi.yaml`.
- **Required parameter not sent:** with a command that requests `GET /v1/cpes/search` without `title` and then with `title=Go`, the first answer is 4xx and the second 200.

The test needs Node and pnpm, which the CI job `sdktool` lacks, so it is tagged and run by `make test-contract` as its first step, before the mock starts for the SDK tests (port 4010 must be free). The `contract` CI matrix therefore runs it once per target; the cost is a few seconds of Prism start-up.

### D4: "Unparseable response" in the Go contract tests

The Go helper `ok` becomes a thin wrapper over `check(op, v, resp, err) error`. `TestUnparseableResponseNamesTheOperation` points the Go SDK at an `httptest` server that returns a truncated JSON body for `getCve`, and asserts that `check` returns an error naming `getCve`. The other four targets' contract tests fail on any error their SDK raises or returns. `tests/README.md` records this per target, instead of adding four more negative tests.

### D5: The changelog scenario marker

`TestPreparedReleaseIsTheTarget` already implements "Release prepared but not tagged". It gets the scenario marker comment; no code changes.

## Risks / Trade-offs

- [A free port picked by the test is taken before the stand-in server binds it] → Rare, and the test fails loudly rather than passing; it can be retried.
- [`stack.sh` timing: the stand-in starts after `up`, and `stack.sh` polls once a second] → The healthy case takes about one second; the timeout case is held to 2 seconds by `STACK_READY_WITHIN`.
- [The Prism test downloads nothing new, but needs `test/prism/node_modules`] → `with-mock.sh` installs it from the lockfile on first use, as it does today.
