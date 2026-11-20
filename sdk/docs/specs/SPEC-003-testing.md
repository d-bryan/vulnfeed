# SPEC-003: Build gates, contract tests, integration tests and examples

Status: Draft for implementation
Related: ADR-0005, ADR-0008, ADR-0011

## 1. Purpose

Prove that every SDK builds, matches the contract, and works against the real server loaded with known data, at the same level of coverage in all five languages.

## 2. System names

| Name | What it is |
|---|---|
| the build step | `make build` |
| the contract suite | `make test-contract`: tests in `tests/<target>/` marked `contract`, run against Prism |
| the integration stack | `test/compose.yaml` and its database init scripts |
| the integration suite | `make test-integration`: tests in `tests/<target>/` marked `integration`, plus the examples |
| the scenario check | `make scenarios-check` (sdktool `scenarios-check`) |
| the SDK under test | whichever generated SDK a test is exercising, called by test code ("the caller") |
| the example | each `examples/<target>/kb-superseded` program |

## 3. Requirements

### 3.1 Build gates

| ID | Requirement | Verified by |
|---|---|---|
| TST-001 | When `make build` is run, the build step shall run the build gate in section 4.1 for each target. | CI `build` job |
| TST-002 | If a build gate fails, then the build step shall exit non-zero and name the target. | CI `build` job on a broken branch in M2 |

### 3.2 Contract suite

| ID | Requirement | Verified by |
|---|---|---|
| TST-010 | When `make test-contract` is run, the contract suite shall start Prism serving `spec/upstream/openapi.yaml` on `127.0.0.1:4010`. | CI `contract` job |
| TST-011 | The contract suite shall call every operation of each generated SDK at least once with valid inputs. | sdktool test `TestContractCoverage` comparing operationIds in the spec with `op: <operationId>` markers in contract tests |
| TST-012 | If the SDK under test cannot parse a Prism response into the documented type, then the contract suite shall fail that test. | Contract tests |
| TST-013 | If Prism reports that a request breaks the spec, then the contract suite shall fail that test. | Contract test with a deliberately wrong parameter in M3 (removed after) |
| TST-014 | When a contract test asks Prism for a documented `404` response, the contract suite shall assert that the SDK under test raises a typed Problem. | Contract tests |
| TST-015 | When the contract tests finish, the contract suite shall stop Prism, including after a failure. | CI `contract` job |

### 3.3 Integration stack and suite

| ID | Requirement | Verified by |
|---|---|---|
| TST-020 | When the integration stack starts, the integration stack shall restore `test/fixtures/fixtures.dump` into the databases `vulnfeed` and `vulnfeed_partial`. | CI `integration` job |
| TST-021 | When the integration stack restores `vulnfeed_partial`, the integration stack shall clear the active generation of the `oval` feed in that database. | Scenario `feed.not-loaded` |
| TST-022 | The integration stack shall run the server image whose digest is in `spec/spec.lock`. | Inspection of `test/compose.yaml` rendering |
| TST-023 | The integration stack shall publish ports on `127.0.0.1` only. | Inspection of `test/compose.yaml` |
| TST-024 | When `make test-integration` is run, the integration suite shall wait until `/readyz` returns `200` on both API instances before running tests. | CI `integration` job |
| TST-025 | If `/readyz` does not return `200` on both API instances within 120 seconds, then the integration suite shall print the logs of every service, stop the stack and exit non-zero. | Manual test in M3b with a broken DSN |
| TST-026 | The integration suite shall run every scenario in `test/scenarios.yaml` against each generated SDK. | Scenario check (TST-030) plus CI `integration` job |
| TST-027 | The integration suite shall read expected values from `test/fixtures/expected.yaml`. | Code review; scenario check rejects literal fixture IDs (section 4.5) |
| TST-028 | When the integration tests finish, the integration suite shall stop the stack, including after a failure. | CI `integration` job |
| TST-029 | While Redis is stopped, the integration suite shall pass every scenario except `headers.generation-and-cache`. | Manual test in M3b |

### 3.4 Scenario requirements

The scenario ID is the requirement ID. Each one is implemented once in every target and listed with the same statement in `test/scenarios.yaml`. "The known CVE", "the known KB" and similar refer to entries in `test/fixtures/expected.yaml`.

| ID | Requirement | Verified by |
|---|---|---|
| `feeds.list` | When the caller lists feeds, the SDK under test shall return four feeds, each with a generation. | Integration tests, all targets |
| `cve.get.found` | When the caller requests the known CVE, the SDK under test shall return its NVD, OVAL and Windows parts with the expected values. | Integration tests, all targets |
| `cve.get.include-subset` | When the caller requests the known CVE with `include=nvd`, the SDK under test shall return the NVD part with no OVAL or Windows part. | Integration tests, all targets |
| `cve.get.not-found` | If the caller requests a CVE ID that no feed contains, then the SDK under test shall raise a typed Problem with type `not-found`. | Integration tests, all targets |
| `cve.get.invalid-id` | If the caller requests a malformed CVE ID, then the SDK under test shall raise a typed Problem with type `invalid-parameter` and at least one entry in `invalid_params`. | Integration tests, all targets |
| `cve.batch.with-missing` | When the caller requests a batch with the known CVE and one unknown CVE ID, the SDK under test shall return the known CVE in `items` and the unknown ID in `missing`. | Integration tests, all targets |
| `cve.batch.too-large` | If the caller requests a batch of 201 CVE IDs, then the SDK under test shall raise a typed Problem with type `batch-too-large`. | Integration tests, all targets |
| `cves.list.paginate` | When the caller lists CVEs for the known product with `limit=2` and follows `next` until it is null, the SDK under test shall return every expected CVE exactly once. | Integration tests, all targets |
| `cpes.search` | When the caller searches CPEs with the known title query, the SDK under test shall return the known CPE first. | Integration tests, all targets |
| `cpe.cves` | When the caller requests CVEs for the known CPE name, the SDK under test shall return the expected CVE IDs. | Integration tests, all targets |
| `oval.package.affected` | When the caller requests the known OVAL package with a version, the SDK under test shall return each definition with the expected `affected` value. | Integration tests, all targets |
| `oval.unknown-release` | If the caller requests an OVAL release that is not configured, then the SDK under test shall raise a typed Problem with type `unknown-release`. | Integration tests, all targets |
| `windows.kb.get` | When the caller requests the known KB as `KB<n>` and as `<n>`, the SDK under test shall return identical results. | Integration tests, all targets |
| `windows.kb.superseded-by` | When the caller requests the transitive replacements of the known KB, the SDK under test shall return the expected KBs and depths in order. | Integration tests, all targets |
| `headers.generation-and-cache` | When the caller makes the same request twice through the raw response method, the SDK under test shall expose `X-Feed-Generation` on both responses and `X-Cache: hit` on the second. | Integration tests, all targets |
| `etag.revalidate-304` | When the caller repeats a request with the first response's `ETag` in `If-None-Match`, the SDK under test shall report status `304`. | Integration tests, all targets; how each SDK reports it is in `tests/README.md` |
| `feed.not-loaded` | While the OVAL feed is not loaded, when the caller requests an OVAL endpoint, the SDK under test shall raise a typed Problem with type `feed-not-loaded`. | Integration tests against `api-partial`, all targets |
| `example.kb-superseded` | When the example runs with the known KB, the example shall print the expected newest replacement and exit 0. | Integration suite runs all five examples |

### 3.5 Scenario check

| ID | Requirement | Verified by |
|---|---|---|
| TST-030 | When `make scenarios-check` is run, the scenario check shall exit non-zero if any target has no test marked with a scenario ID from `test/scenarios.yaml`. | sdktool test `TestScenariosMissing` |
| TST-031 | If a test marker names an ID that is not in `test/scenarios.yaml`, then the scenario check shall exit non-zero and print the file and line. | sdktool test `TestScenariosUnknown` |
| TST-032 | When `make scenarios-check` is run, the scenario check shall print a table of scenario IDs by target. | sdktool golden test |
| TST-033 | If a statement in `test/scenarios.yaml` differs from the statement for the same ID in this spec, then the scenario check shall exit non-zero. | sdktool test `TestScenarioStatementsMatch` |

### 3.6 Examples

| ID | Requirement | Verified by |
|---|---|---|
| TST-040 | When the example runs with a KB that has replacements, the example shall print `KB<n> is superseded; newest replacement: KB<m>` and exit 0. | Scenario `example.kb-superseded` |
| TST-041 | When the example runs with a KB that has no replacement, the example shall print `KB<n> is current` and exit 0. | Integration suite runs each example with the current KB from `expected.yaml` |
| TST-042 | While `VULNFEED_URL` is unset, the example shall use `http://127.0.0.1:8080` as the base URL. | Integration suite runs the examples without `VULNFEED_URL` |
| TST-043 | If the API returns an error, then the example shall print the Problem type and exit 1. | Integration suite runs each example with the argument `KBabc` and expects `invalid-parameter` and exit 1 |
| TST-044 | The example shall import only the SDK under test and the language's standard library. | Inspection |

## 4. Design

### 4.1 Build gates

| Target | Gate |
|---|---|
| `typescript-fetch` | `npm ci`, `tsc --noEmit`, `npm run build` |
| `typescript-angular` | `npm ci`, `npm run build` |
| `go` | `go vet ./...`, `go build ./...` |
| `java` | `mvn -B verify -DskipTests` |
| `python` | install in a fresh virtual environment, `mypy` on the package, `python -c "import vulnfeed_sdk"` |

Toolchain versions are pinned in `tools/versions.env`.

### 4.2 Test code layout

Handwritten tests live outside the generated folders and use the SDK through a local path:

| Target | Folder | Framework | SDK reference |
|---|---|---|---|
| `typescript-fetch` | `tests/typescript-fetch/` | Vitest | `file:../../sdks/typescript-fetch` |
| `typescript-angular` | `tests/typescript-angular/` | Vitest with `@angular/core/testing` and `provideHttpClient(withFetch())` | `file:../../sdks/typescript-angular` build output |
| `go` | `tests/go/` | `go test`, build tags `contract` and `integration` | `replace` directive to `../../sdks/go` |
| `java` | `tests/java/` | JUnit 5, Maven profiles `contract` and `integration` | SDK installed in the local Maven repository by `make build` |
| `python` | `tests/python/` | pytest, markers `contract` and `integration` | `pip install -e ../../sdks/python` |

Markers, one per line in a comment directly above the test:

- `scenario: <id>` for scenario implementations
- `op: <operationId>` for contract tests

### 4.3 Prism

`test/prism/compose.yaml` runs `stoplight/prism` (pinned by digest) with `mock /spec/openapi.yaml`, mounting `spec/upstream/openapi.yaml`. Request validation that fails the call (TST-013) and the `Prefer: code=404` header (TST-014) are confirmed in M0.

### 4.4 Integration stack

| Service | Image | Notes |
|---|---|---|
| `postgres` | `postgres:18-alpine` (digest) | Init scripts in `test/postgres/init/` restore the dump into `vulnfeed` and `vulnfeed_partial`, then run `UPDATE core.feed SET active_generation = NULL WHERE name = 'oval';` in `vulnfeed_partial`. |
| `redis` | `redis:8-alpine` (digest) | Default config. |
| `api` | `ghcr.io/d-bryan/vulnerability-feed@<digest>` | `serve`, DSN to `vulnfeed`, `VF_REDIS_URL` set, `VF_HTTP_ADDR=0.0.0.0:8080` because the server binds to `127.0.0.1` by default. Published at `127.0.0.1:8080`. |
| `api-partial` | same image | DSN to `vulnfeed_partial`, no Redis. Published at `127.0.0.1:8081`. |

`ENGINE ?= podman`; CI uses `ENGINE=docker`. The SQL in the init script follows the server's `core` schema at the pinned tag.

### 4.5 `test/scenarios.yaml` and `expected.yaml`

```yaml
- id: cve.get.not-found
  requirement: "If the caller requests a CVE ID that no feed contains, then the SDK under test shall raise a typed Problem with type `not-found`."
  operation: getCve
  server: api
```

Fields: `id`, `requirement` (identical to section 3.4), `operation` (operationId, or `raw` for header checks), `server` (`api` or `api-partial`).

`test/fixtures/expected.yaml` holds the known CVE, product, CPE, OVAL package and version, KB chain and current KB. It is written in M3b from the fixture data, and updated in the same commit as any `make pin` that changes the fixtures. The scenario check flags CVE and KB literals in `tests/` that match values in `expected.yaml`.

### 4.6 Behaviour differences

Where SDKs cannot behave the same (for example how a `304` surfaces), `tests/README.md` records the difference per target with the reason. A scenario is never skipped silently.

### 4.7 Examples

`examples/<target>/kb-superseded/`, under about 40 lines each. Arguments: the KB (default the known KB from `expected.yaml`, preferably `KB5034441` if the fixtures contain it). Each carries the `scenario: example.kb-superseded` marker. The README links all five.

## 5. Open questions (M0)

- Does Angular's HttpClient run under Vitest in Node with `provideHttpClient(withFetch())`? If not, use a minimal Angular test app and update section 4.2.
- Prism flags for TST-013 and TST-014.
