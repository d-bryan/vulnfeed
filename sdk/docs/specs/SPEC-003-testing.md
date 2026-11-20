# SPEC-003: Build gates, contract tests, integration tests and examples

Status: Design reference
Related: ADR-0005, ADR-0008, ADR-0013

## 1. Purpose

Prove that every SDK builds, matches the contract, and works against the real server loaded with known data, at the same level of coverage in all five languages.

## 2. Capabilities

| Capability | Created by change | Requirements |
|---|---|---|
| `sdk-build-gates` | `add-sdk-generation` | `openspec/changes/add-sdk-generation/specs/sdk-build-gates/spec.md`, then `openspec/specs/sdk-build-gates/spec.md` once archived |
| `contract-testing` | `add-contract-testing` | `openspec/changes/add-contract-testing/specs/contract-testing/spec.md`, then `openspec/specs/contract-testing/spec.md` once archived |
| `scenario-coverage` | `add-contract-testing` | `openspec/changes/add-contract-testing/specs/scenario-coverage/spec.md`, then `openspec/specs/scenario-coverage/spec.md` once archived |
| `integration-testing` | `add-integration-testing` | `openspec/changes/add-integration-testing/specs/integration-testing/spec.md`, then `openspec/specs/integration-testing/spec.md` once archived |
| `sdk-scenarios` | `add-integration-testing` | `openspec/changes/add-integration-testing/specs/sdk-scenarios/spec.md`, then `openspec/specs/sdk-scenarios/spec.md` once archived |
| `sdk-examples` | `add-integration-testing` | `openspec/changes/add-integration-testing/specs/sdk-examples/spec.md`, then `openspec/specs/sdk-examples/spec.md` once archived |

## 3. Requirements

Requirements live in OpenSpec, not in this file (ADR-0013). This file holds the durable design the changes and their `design.md` files refer to.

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

- `scenario: <exact scenario title>` for tests that implement a scenario of capability `sdk-scenarios`
- `op: <operationId>` for contract tests

Example in Go:

```go
// scenario: Unknown CVE ID is not found
func TestUnknownCveIsNotFound(t *testing.T) {
```

### 4.3 Prism

`test/prism/compose.yaml` runs `stoplight/prism` (pinned by digest) with `mock /spec/openapi.yaml`, mounting `spec/upstream/openapi.yaml`. Request validation that fails the call and the `Prefer: code=404` header are confirmed in M0.

### 4.4 Integration stack

| Service | Image | Notes |
|---|---|---|
| `postgres` | `postgres:18-alpine` (digest) | Init scripts in `test/postgres/init/` restore the dump into `vulnfeed` and `vulnfeed_partial`, then run `UPDATE core.feed SET active_generation = NULL WHERE name = 'oval';` in `vulnfeed_partial`. |
| `redis` | `redis:8-alpine` (digest) | Default config. |
| `api` | `ghcr.io/d-bryan/vulnerability-feed@<digest>` | `serve`, DSN to `vulnfeed`, `VF_REDIS_URL` set, `VF_HTTP_ADDR=0.0.0.0:8080` because the server binds to `127.0.0.1` by default. Published at `127.0.0.1:8080`. |
| `api-partial` | same image | DSN to `vulnfeed_partial`, no Redis. Published at `127.0.0.1:8081`. |

`ENGINE ?= podman`; CI uses `ENGINE=docker`. The SQL in the init script follows the server's `core` schema at the pinned tag.

### 4.5 Scenario source and expected values

The scenario list is the capability `sdk-scenarios` itself: `openspec/specs/sdk-scenarios/spec.md`, or the delta in an active change before archive. There is no separate scenario file. `sdktool scenarios-check` reads the `#### Scenario:` titles from there and matches them to test markers. Which API instance a scenario uses (`api` or `api-partial`) follows from its GIVEN step and is set in the test.

`test/fixtures/expected.yaml` holds the known CVE, product, CPE, OVAL package and version, KB chain and current KB. It is written in M3b from the fixture data, and updated in the same commit as any `make pin` that changes the fixtures. The scenario check flags CVE and KB literals in `tests/` that match values in `expected.yaml`.

### 4.6 Behaviour differences

Where SDKs cannot behave the same (for example how a `304` surfaces), `tests/README.md` records the difference per target with the reason. A scenario is never skipped silently.

### 4.7 Examples

`examples/<target>/kb-superseded/`, under about 40 lines each. Arguments: the KB (default the known KB from `expected.yaml`, preferably `KB5034441` if the fixtures contain it). The README links all five.

## 5. Open questions (M0)

- Does Angular's HttpClient run under Vitest in Node with `provideHttpClient(withFetch())`? If not, use a minimal Angular test app and update section 4.2.
- Prism flags for request validation and for the `Prefer: code=404` header.
