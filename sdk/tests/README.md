# Tests

Handwritten tests of the five generated SDKs (SPEC-003). Each folder is one target and uses its SDK from the local checkout; nothing here is generated.

## Layout and layers

| Layer | Where | Run with | Needs |
|---|---|---|---|
| Unit: typed error helper | `tests/<target>/` outside `contract/` | `make test-unit` | `make build` |
| Contract: every operation against a Prism mock of `spec/upstream/openapi.yaml`, plus the added-field tests | `tests/<target>/contract/` (Java: `src/test/java/io/github/dbryan/vulnfeed/tests/contract/`) | `make test-contract` | `make build`, Node (Prism runs from `test/prism/`) |
| Integration: client scenarios against the local fixture stack | arrives with `add-integration-testing` | `make test-integration` | `make fixtures` |

`LANG=<target>` runs one target, for example `make build test-contract LANG=go`.

How each framework keeps the layers apart: Vitest runs `contract/` only for `test-contract` and excludes it otherwise; Go contract files carry the build tag `contract`; Maven profile `contract` includes only `**/contract/**`; pytest marker `contract` (registered in `tests/python/pytest.ini`).

`make test-contract` first runs `sdktool contract-coverage`, which fails, naming the operation and the target, if an operation the SDKs expose has no contract test. It then starts Prism on `127.0.0.1:4010` with `test/prism/with-mock.sh`, which stops it again on every exit path. `VULNFEED_MOCK_URL` points the tests at another mock.

## Markers

One per line, in a comment directly above the test:

- `op: <operationId>` marks a contract test. Only files under a `contract` folder count for `contract-coverage`.
- `scenario: <exact scenario title>` marks a test of a scenario of capability `sdk-scenarios`; `make scenarios-check` requires one in every target and rejects a title the capability does not have.

The helper tests use `sdk-generation: <title>` and the contract tests `scenario of contract-testing: <title>` to name the scenarios of their own capabilities without being read as `sdk-scenarios` markers.

## Added-field tests (TEST-020)

`test/contract/added-fields/list-cve-ids.json` and `get-cve.json` are a `listCveIds` page and a `getCve` body, each with one field the pinned spec does not declare (`addedLater`). Each target serves them from a local HTTP server started by the test and checks that the declared values decode unchanged.

## Differences between targets

- **`searchCpes` uses a dynamic mock body, in all five targets.** Prism's static body fills `CpeMatch.score` (`number`, `float`, no bounds in the spec) with `-3.4028236692e+38`, just outside float32's range, and the Go SDK's `float32` field refuses it. The test asks for `Prefer: dynamic=true`; `with-mock.sh` starts Prism with `--seed vulnfeed-sdk`, so the body is the same on every run. Recommended server work in `DEPENDENCIES.md`.
- **The documented 404 needs `Accept: application/problem+json`.** Prism serves a response only in a media type the request accepts and otherwise falls back to the 200. Go, Python and Angular ask for `application/json` only, so their 404 tests add `application/problem+json`; Java sends both and fetch sends `*/*`, so theirs need nothing extra. The real server does not negotiate.
- **Angular checks the body's shape.** Its models are TypeScript interfaces and `HttpClient` only parses JSON, so its contract tests check the documented type's first required property; the other targets check the decoded type (Python `isinstance`, fetch `instanceOfX`, typed results in Go and Java).
- **Go error messages print pointer addresses.** The generator's `formatErrorMessage` prints `ErrorModel`'s pointer fields `Title` and `Detail` with `%s`, so `err.Error()` reads `422 Unprocessable Entity %!s(*string=0x78c14ef93e40)`. Use `vulnfeed.AsProblem` for the status and the `ErrorModel`. Fixing the text needs a template override (ADR-0007, last resort); not done.
- **Headers per call.** fetch `initOverrides`, Python `_headers`, Java's `headers` overload of every method, Go a client with `AddDefaultHeader`, Angular an `HttpContextToken` read by an interceptor.
