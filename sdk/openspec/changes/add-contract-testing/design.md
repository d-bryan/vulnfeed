# Design

## Context

See proposal.md for why. State after `add-sdk-generation`:

- The five SDKs are generated, built by `make build`, and carry the typed error helper (SPEC-002 section 4.6a). `tests/<target>/` holds the helper tests, run by `make test-unit`, each with a local HTTP server.
- The pinned spec has 16 operations. `health` and `ready` are still in the SDKs; `add-sdk-customization` (M4) removes them by listing them under `excludeOperations` in `config/sdk-common.yaml` (SPEC-002 section 4.4).
- SPEC-003 section 4.3 and ADR-0008 plan Prism 5.16.0 as a container image pinned by digest. Docker Hub has no `stoplight/prism:5.16.0` image: its newest tag is `5.15.10` (2026-04-20). The version M0 confirmed is the npm package `@stoplight/prism-cli` 5.16.0 (2026-07-17, needs Node 24.18 or later; `mise.toml` pins Node 24.22.3).
- The planned change `add-integration-testing` already declares 18 scenarios of capability `sdk-scenarios` in its delta spec, and M3b implements them. A check that counted every active change would fail from this change on.
- The CI parity test (`tools/sdktool/repocheck/ci_parity_test.go`) requires the make targets called by the CI jobs, in order, to equal `CHECK_TARGETS`.

## Goals / Non-Goals

**Goals:**

- One Prism process per `make test-contract` run, started and stopped by one script whatever the tests do.
- Contract tests that read alike in the five languages: one test per operation, named after it, one call each.
- Operation and scenario coverage computed by `sdktool` from the spec and test markers, so no list of operations or scenarios is kept by hand.

**Non-Goals:**

- Asserting response values: Prism's static bodies are examples and placeholders. Contract tests assert the call succeeds and returns the documented type.
- Pagination, conditional requests and server error paths, which need the real server (`add-integration-testing`).
- Tests that call `health` and `ready` beyond M4: `add-sdk-customization` deletes them with the operations.

## Decisions

### D1. Prism from npm, pinned by a lockfile (ADR-0018, Proposed)

`test/prism/package.json` depends on exactly `@stoplight/prism-cli` 5.16.0, and the committed `test/prism/package-lock.json` pins every transitive package by integrity hash; `npm ci` installs it. Node comes from `mise.toml` locally and from `jdx/mise-action` in CI, the same as the build jobs. `tools/versions.env` records `PRISM_VERSION=5.16.0` in place of `PRISM_IMAGE`, and a repocheck test keeps it equal to the `package.json` version.

ADR-0018 records the change to ADR-0008's "pinned by digest" and amends it; SPEC-003 section 4.3 follows.

Alternatives: the `5.15.10` image by digest (keeps the container rule, but is a version M0 did not test, and the 3.1 handling changed in 5.16.0); building our own image from the npm package (a Dockerfile to maintain, for no gain over the lockfile).

### D2. `test/prism/with-mock.sh` owns the mock's lifetime

`make test-contract` runs `test/prism/with-mock.sh <command>`. The script:

1. fails at once if something already answers on `127.0.0.1:4010`, naming the port;
2. runs `npm ci` in `test/prism/` when `node_modules` is missing or older than the lockfile;
3. starts `prism mock -h 127.0.0.1 -p 4010 --seed vulnfeed-sdk spec/upstream/openapi.yaml` in the background, logging to `build/prism.log`; the seed makes a `Prefer: dynamic=true` answer the same on every run (see D4);
4. sets `trap` on `EXIT`, `INT` and `TERM` to stop that process and wait for it;
5. polls `GET /v1/sources` for up to 60 seconds, and on timeout prints the log tail and exits non-zero;
6. runs the command and exits with its status.

The mock serves the 3.1 file, never `spec/derived/` (ADR-0008, ADR-0016): the derived file is what the SDKs were generated from, and testing against the original is what shows the 3.0 document lost nothing.

Alternative: compose with `test/prism/compose.yaml` (needs a container image, see D1, and a compose provider for Podman).

### D3. Test layout and selection

Contract tests sit in a `contract` folder of each test project, and each framework keeps them out of `make test-unit`:

| Target | Contract tests | `test-unit` runs | `test-contract` runs |
|---|---|---|---|
| `typescript-fetch`, `typescript-angular` | `tests/<target>/contract/*.test.ts` | `vitest run --exclude 'contract/**'` | `vitest run contract/` |
| `go` | package `tests/go/contract`, files tagged `//go:build contract` | `go test ./...` | `go test -tags contract ./contract/...` |
| `java` | `src/test/java/io/github/dbryan/vulnfeed/tests/contract/` | `mvn test` (surefire excludes `**/contract/**`) | `mvn test -Pcontract` (profile includes only `**/contract/**`) |
| `python` | `tests/python/contract/`, module marker `pytest.mark.contract` | `pytest -m "not contract"` | `pytest -m contract` |

The markers and frameworks are SPEC-003 section 4.2's. The mock's URL comes from `VULNFEED_MOCK_URL`, default `http://127.0.0.1:4010`.

### D4. What one contract test does

One test per operation, its name containing the `operationId`, with `op: <operationId>` in the comment directly above it. It calls the SDK method once with valid inputs taken from the spec's examples (`CVE-2024-3094`, `KB5034441` and the like) and asserts that the call succeeds and returns the documented type: `isinstance` in Python, the generated `instanceOfX` guard in typescript-fetch, the typed result in Go and Java, and, because Angular models are interfaces with no runtime decoder, the documented type's first required property in Angular. A failure therefore names the operation, whether the SDK could not parse the body ("Responses parse into documented types") or Prism answered `422` to a request that breaks the spec ("Requests conform to the contract"). No SDK follows `nextCursor` on its own, so a paged operation is one call; the test never reads the cursor back.

The documented `404` test (marker `op: getCve`) asks Prism for that response with the header `Prefer: code=404`, set the way each SDK allows:

| Target | Header set through | Status and `ErrorModel` read through |
|---|---|---|
| `typescript-fetch` | the call's `initOverrides` `{ headers: { Prefer: 'code=404' } }` | `toProblem(e)` |
| `typescript-angular` | an `HttpContextToken` in the call's `options.context`, turned into the header by an `HttpInterceptorFn` in `provideHttpClient(withFetch(), withInterceptors([preferInterceptor]))`; `options.httpHeaderAccept` for the 404 | `toProblem(e)` |
| `go` | `cfg.AddDefaultHeader("Prefer", "code=404")` | `AsProblem(err, resp)` |
| `java` | the call's `headers` map, `Map.of("Prefer", "code=404")` (every generated method has that overload) | `Problems.status(e)`, `Problems.errorModel(e)` |
| `python` | `_headers={"Prefer": "code=404"}` on the call | `to_problem(e)` |

It asserts status `404` and a readable `title`, never the body's `status` field, which Prism fills from the schema example (`400`). The 404 request also accepts `application/problem+json`: the generated SDKs ask for `application/json` only, and Prism serves the documented 404 only to a request that accepts its media type, otherwise falling back to the 200.

`searchCpes` asks Prism for a dynamic body (`Prefer: dynamic=true`, deterministic through the seed) in all five SDKs. Its static body fills the `number`/`float` field `CpeMatch.score` with `-3.4028236692e+38`, just outside float32's range, which the Go SDK's `float32` field rightly refuses; the server documents the score as above 0 and at most 1 without schema bounds. Recommended server work in `DEPENDENCIES.md`: bounds or an example on `CpeMatch.score`.

### D5. Operation coverage from the spec (`sdktool contract-coverage`)

The operations to cover are the `operationId`s of `spec/derived/openapi-3.0.yaml` minus `excludeOperations` in `config/sdk-common.yaml` (absent until M4, so all 16 now; 14 after M4 without a change here). The markers are `op:` comment lines (`//` or `#`) in files under a `contract` folder of `tests/<target>/`; the M2 helper tests sit outside it and do not count. Output is one line per gap, `<operationId>: no contract test in <target>`, and a non-zero exit. `make test-contract` runs it first, for the selected targets (`--targets`), before starting Prism.

The marker scanner is one package, `internal/markers`, shared with D7; it skips `node_modules`, `target`, `build` and `dist`.

### D6. Added-field tests against a local stub (TEST-020)

Two shared bodies, `test/contract/added-fields/list-cve-ids.json` (a page with `addedLater` next to `items` and `nextCursor`) and `test/contract/added-fields/get-cve.json` (a CVE whose `nvd` record has `addedLater`), are served by a local HTTP server that each test starts, the pattern the helper tests use. Each test asserts the declared values in the file (`items`, `nextCursor`, `cveId` and the `nvd` record's ID). The bodies start from Prism's static response for the operation with schema-valid values, then gain the one field. The tests live in the `contract` folders with `op: listCveIds` and `op: getCve` markers and run with the contract tests, but do not use Prism.

Alternatives: Prism's dynamic mode (adds random undeclared fields, so not deterministic, see SPEC-003 section 4.3); feeding a body to each SDK's HTTP layer (five different seams, and it skips the transport the SDK really uses).

### D7. Scenario coverage (`sdktool scenarios-check`)

The scenario set is the main spec `openspec/specs/sdk-scenarios/spec.md`, with the delta of each active change that has a `tasks.md` applied over it: ADDED requirements add their scenarios, MODIFIED requirements replace theirs, REMOVED ones drop theirs, RENAMED ones keep theirs under the new name. A change without `tasks.md` has not started implementing, so its scenarios are not yet owed; this is why `add-integration-testing`'s 18 scenarios do not fail this change, and they are owed once M3b writes its tasks. The delta spec of `scenario-coverage` states the rule.

Markers are `scenario:` comment lines in `tests/<target>/`. The command prints a table, one row per scenario and one column per target (`yes` or `-`), then the problems: `<title>: no test in <target>` for a gap, `<file>:<line>: scenario "<title>" is not in sdk-scenarios` for an unknown marker. It exits non-zero if there is any problem. With no `sdk-scenarios` scenarios (now), it prints an empty table and exits zero.

### D8. Make targets and CI

- `test-contract: check-lang` runs `contract-coverage` for the selected targets, then `with-mock.sh` around a loop of `test-contract-<target>`. As with `test-unit`, the SDKs must be built first; `make check` runs `build` earlier.
- `scenarios-check` builds `sdktool` and runs it.
- `CHECK_TARGETS := openspec-check sdktool-check spec-check generate-check build test-unit test-contract scenarios-check`.
- CI gains job `contract`, a matrix over the five targets running `make build test-contract LANG=${{ matrix.target }}` with `jdx/mise-action` as in job `build`, and job `scenarios` running `make scenarios-check` with `actions/setup-go`.
- Two jobs call `build`, so the parity test compares the CI targets in order of first appearance (a second `build` is the same target, and `make check` runs it once). The test for that comes first.

## Risks / Trade-offs

- [Python models validate string patterns; a Prism placeholder such as `"string"` in a patterned field would fail decoding] → M0 saw Prism fill bodies from schema examples. If an operation still fails for this reason, its test asks for that response with `Prefer: example=<name>` where the spec has one, or else `Prefer: dynamic=true`, in all five SDKs alike, and `tests/README.md` records it with a recommended server change (more examples) in `DEPENDENCIES.md`.
- [A generated model may reject an undeclared field despite `additionalProperties: true`] → That is the defect TEST-020 exists to find. The fix follows ADR-0007's order (config option before template override) and lands in this change.
- [Port 4010 already in use locally] → `with-mock.sh` refuses to start and names the port, rather than testing against an unknown server.
- [npm registry content changes] → `npm ci` installs only what the lockfile names, checked by integrity hash; changing the version changes both `package.json` and `tools/versions.env`, held equal by a repocheck test.
- [Prism is slow to start on a cold CI runner] → the 60 second readiness wait prints the Prism log on timeout.
