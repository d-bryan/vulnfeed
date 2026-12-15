# Tests

Handwritten tests of the five generated SDKs (SPEC-003). Each folder is one target and uses its SDK from the local checkout; nothing here is generated.

## Layout and layers

| Layer | Where | Run with | Needs |
|---|---|---|---|
| Unit: typed error helper | `tests/<target>/` outside `contract/` | `make test-unit` | `make build` |
| Contract: every operation against a Prism mock of `spec/upstream/openapi.yaml`, plus the added-field tests | `tests/<target>/contract/` (Java: `src/test/java/io/github/dbryan/vulnfeed/tests/contract/`) | `make test-contract` | `make build`, Node (Prism runs from `test/prism/`) |
| Integration: every `sdk-scenarios` scenario and the `kb-superseded` example against the local stack | `tests/<target>/integration/` (Java: `src/test/java/io/github/dbryan/vulnfeed/tests/integration/`) | `make test-integration` (not in `make check`, ADR-0028) | `make build`, a container engine, and `test/fixtures/expected.yaml`, which describes the generated data |

`LANG=<target>` runs one target, for example `make build test-contract LANG=go`.

How each framework keeps the layers apart: Vitest runs `contract/` or `integration/` for those layers and excludes both from unit runs; Go files carry the build tag `contract` or `integration`; Maven profiles `contract` and `integration` include only their folder; pytest markers `contract` and `integration` (registered in `tests/python/pytest.ini`).

`make test-contract` first runs `sdktool contract-coverage`, which fails, naming the operation and the target, if an operation the SDKs expose has no contract test. It then starts Prism on `127.0.0.1:4010` with `test/prism/with-mock.sh`, which stops it again on every exit path. `VULNFEED_MOCK_URL` points the tests at another mock.

## The integration layer

`make test-integration` first runs `make server-image`, which builds the `serve` target of `../server/Dockerfile` as `SERVER_IMAGE` (default `localhost/vulnfeed:local`), and `make dataset`, which replaces `build/dataset/` with two copies of a vulnfeed `storage.dir`, `full/` and `partial/` (the full one without OVAL), written by the server's `cmd/synthdata` from invented records through the server's real load code (ADR-0028, SPEC-003 section 4.4a). Nothing is downloaded and nothing is committed. On a warm cache the dataset takes about a second and the whole run, image build included, about 40 seconds.

It then runs `test/stack.sh`, which starts `test/compose.yaml`: two API instances of that image, each on its dataset directory mounted read-only, answer on `127.0.0.1:8080` (full) and `127.0.0.1:8081` (partial). The stack stops on every exit path, and after 120 seconds without both instances ready it prints every service log and stops. Where something else already serves `8080` (such as the server's own `deploy/compose.yaml`), `VULNFEED_FULL_PORT=18080 VULNFEED_PARTIAL_PORT=18081 make test-integration` moves the stack; the tests and examples follow through `VULNFEED_URL` and `VULNFEED_PARTIAL_URL`. `ENGINE=docker` runs it with Docker in place of Podman.

Every identifier and expected value comes from `test/fixtures/expected.yaml`, which describes the invented records, so the same values hold on every machine. A record that changes in `server/internal/source/*/` changes its value there in the same commit. `make scenarios-check` rejects a test that writes out one of its CVE IDs, CPE URIs or KB numbers.

## Markers

One per line, in a comment directly above the test:

- `op: <operationId>` marks a contract test. Only files under a `contract` folder count for `contract-coverage`.
- `scenario: <exact scenario title>` marks a test of a scenario in `docs/requirements/sdk-scenarios.md`; `make scenarios-check` requires one in every target and rejects a title that file does not have.
- `sdk-examples: <title>` marks the tests that run a target's `kb-superseded` example.

The helper tests use `sdk-generation: <title>` and the contract tests `scenario of contract-testing: <title>` to name the scenarios of their own capabilities without being read as `sdk-scenarios` markers.

## Added-field tests (TEST-020)

`test/contract/added-fields/list-cve-ids.json` and `get-cve.json` are a `listCveIds` page and a `getCve` body, each with one field the pinned spec does not declare (`addedLater`). Each target serves them from a local HTTP server started by the test and checks that the declared values decode unchanged.

## Undecodable responses (contract-testing, "Unparseable response")

Every contract test fails, naming its operation, when the SDK cannot decode a mock response:

- **Go:** `check(op, ...)` returns `<op>: <error>` for any SDK error, and `ok` fails the test with it. `TestUnparseableResponseNamesTheOperation` feeds the SDK a truncated `getCve` body and checks that `check` names `getCve`.
- **TypeScript (fetch and Angular):** `ok(op, call)` catches anything the call throws, a JSON parse error included, and rethrows it as `<op>: ...`.
- **Java:** `ok(op, call)` turns the client's `ApiException` into `<op>: status ...`; any other exception fails the JUnit test, which is named after the operation.
- **Python:** the generated client raises while decoding, before `ok` runs, so the pytest test fails; it is named `test_contract_<operation>`.

Only Go has a negative test; the other four rely on the behavior above.

## The stack and the mock tested without containers

`tools/sdktool/repocheck/stack_test.go` runs `test/stack.sh` with a fake container engine and two stand-in API servers, and checks `test/compose.yaml` and the fixture wiring; it runs in `make check`. `STACK_READY_WITHIN` (seconds, default 120) exists only for its timeout case. `tools/sdktool/repocheck/prism_mock_test.go` (build tag `prism`) runs `test/prism/with-mock.sh` against the real Prism; `make test-contract` runs it first. Never check `make test-integration` with `make -n`: lines that call `$(MAKE)` still run, and that one starts the real stack.

## Differences between targets

- **`searchCpes` uses a dynamic mock body, in all five targets.** Prism's static body fills `CpeMatch.score` (`number`, `float`, no bounds in the spec) with `-3.4028236692e+38`, just outside float32's range, and the Go SDK's `float32` field refuses it. The test asks for `Prefer: dynamic=true`; `with-mock.sh` starts Prism with `--seed vulnfeed-sdk`, so the body is the same on every run. Recommended server work in `DEPENDENCIES.md`.
- **The documented 404 needs `Accept: application/problem+json`.** Prism serves a response only in a media type the request accepts and otherwise falls back to the 200. Go, Python and Angular ask for `application/json` only, so their 404 tests add `application/problem+json`; Java sends both and fetch sends `*/*`, so theirs need nothing extra. The real server does not negotiate.
- **Angular checks the body's shape.** Its models are TypeScript interfaces and `HttpClient` only parses JSON, so its contract tests check the documented type's first required property; the other targets check the decoded type (Python `isinstance`, fetch `instanceOfX`, typed results in Go and Java).
- **Error text.** Each SDK's error message says something different about a failed call. Go's `err.Error()` reads `<status> <title> (<detail>)` for a declared status (the `client.mustache` override, SPEC-002 section 4.8; before 0.1.4 it printed pointer addresses) and only the status line for an undeclared one. Java's message is `<operationId> call failed with: <status> - <body>`, Python's `str()` lists the status, reason, headers, body and, for a declared status, the decoded `ErrorModel`, typescript-fetch's `ResponseError` always says `Response returned an error code`, and Angular passes on `HttpClient`'s `HttpErrorResponse`. None of that text is an interface: use each SDK's typed error helper for the status and the `ErrorModel`.
- **Batch over the limit, Python.** The Python SDK checks `maxItems` before sending, so a 51-ID batch raises its own `pydantic.ValidationError` and never reaches the server; the other four SDKs send it and get the server's `422`. The scenario allows both.
- **Angular outside a component tree.** The Angular example builds its injector with `createApplication`, calls `enableProdMode()` (the development-mode checks read the DOM, which Node lacks), and installs the built SDK as a pnpm `file:` copy whose Angular peers resolve in the example, because a linked SDK resolves a second copy of `@angular/core` (`NG0203`). Under npm this needed `install-links=true` (ADR-0020).
- **Examples run as built programs.** Go's test builds the example and runs the binary, because `go run` reports every failing exit as `1`; Java runs it as a single-file program on the test JVM's class path; the TypeScript examples run with `node main.ts` (Node 24 strips types).
- **User agent.** Go and Python send `User-Agent: vulnfeed-sdk-<target>/<VERSION>` from the general property `httpUserAgent`. typescript-fetch and Java (`native`) have no option for it and send their runtime's default; Angular runs in browsers, which do not let a page set the header. Setting it there would take template overrides or caller code (capability `sdk-customization`).
- **Unknown enum values, Python.** The Python generator has no `enumUnknownDefaultCase`, so a `SourceStatus.status` the pinned spec does not list fails to decode with a `ValueError` (`tests/python/test_customization.py` keeps this true). Java maps such a value to `UNKNOWN_DEFAULT_OPEN_API`; Go and the TypeScript SDKs keep the string.
- **Headers per call.** fetch `initOverrides`, Python `_headers`, Java's `headers` overload of every method, Go a client with `AddDefaultHeader`, Angular an `HttpContextToken` read by an interceptor.
