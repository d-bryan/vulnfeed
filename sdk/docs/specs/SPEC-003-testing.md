# SPEC-003: Build gates, contract tests, integration tests and examples

Status: Design reference
Related: ADR-0005, ADR-0008, ADR-0013, ADR-0015, ADR-0017

## 1. Purpose

Prove that every SDK builds, matches the contract, tolerates fields added to responses later, and works against the real `vulnfeed` server loaded with known data, at the same level of coverage in all five languages.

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

Toolchain versions are pinned in `tools/versions.env`. These gates are `vulnfeed`'s TEST-007 ("the five SDKs compile from `openapi-3.0.yaml`"), which its validation plan hands to this repo (ADR-0015).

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

`test/prism/compose.yaml` runs `stoplight/prism` (pinned by digest) with `mock /spec/openapi.yaml`, mounting `spec/upstream/openapi.yaml`. Request validation that fails the call and the `Prefer: code=404` header are confirmed in M0. `vulnfeed` puts examples on schema properties, not on responses; whether Prism builds usable bodies from them is an M0 question (SPEC-001 section 5).

### 4.3a Added-field test (TEST-020)

`vulnfeed` sets `additionalProperties: true` on every object so that an SDK generated from an older spec accepts fields added later (its NFR-001), and hands the proof to this repo as TEST-020. Prism serves only what the spec declares, so these tests serve a doctored response instead: a small stub per test run, or a recorded body fed to the SDK's HTTP layer, decided in `add-contract-testing`'s design. Two cases, each in all five SDKs with an `op:` marker:

- a `listCveIds` page with one extra top-level field next to `items` and `nextCursor`;
- a `getCve` body with one extra field inside an `nvd` record.

### 4.4 Integration stack

Integration tests run on a developer machine only (ADR-0017). CI has no integration job.

| Service | Image | Notes |
|---|---|---|
| `postgres` | `postgres:18-alpine` (digest in `tools/versions.env`) | Init scripts in `test/postgres/init/` create the databases `vulnfeed` and `vulnfeed_partial`, run the pinned `spec/upstream/roles/roles.sql` once per database (it grants on the database named by the `psql` variable `DBNAME`) with `VULNFEED_INGEST_PASSWORD` and `VULNFEED_SERVE_PASSWORD` set to throwaway values, then restore `test/fixtures/fixtures.dump` into `vulnfeed` and `test/fixtures/fixtures-partial.dump` into `vulnfeed_partial`. |
| `api` | `images.serve` from `spec/spec.lock` | `vulnfeed serve` with the serve role's connection string for `vulnfeed` and a listen address of `0.0.0.0:8080` inside the container, set through `vulnfeed`'s settings (names read from its `deploy/compose.yaml` and `deploy/.env.example` at the pinned tag). Published at `127.0.0.1:8080`. |
| `api-partial` | same image | Same, for `vulnfeed_partial`. Published at `127.0.0.1:8081`. |

Both API instances read `test/fixtures/vulnfeed-config.yaml`, the same settings file the snapshot build gives the ingest image (section 4.4a). This matters because serve builds the `listSources` answer from its own configured sources, feeds and releases, answers empty arrays for CVE feeds its configuration disables, and answers `404` for OVAL releases it does not configure; ingest and serve must agree. The file also sets `stale_after` far beyond any snapshot's age (for example `87600h`), so a snapshot older than the server's default of 168h still reports its sources as `ok`. The API instances are reached as `localhost` or `127.0.0.1`, which the server accepts without an `allowed_hosts` entry.

`ENGINE ?= podman`.

### 4.4a Snapshot build

`make fixtures` builds the two dumps on the developer's machine:

1. Check `spec/upstream/roles/10-roles.sh` and `spec/upstream/roles/roles.sql` against their hashes in `spec/spec.lock`.
2. Start PostgreSQL 18 and create the server's roles with the pinned `roles.sql`, as in section 4.4.
3. Run the pinned ingest image (`images.ingest` from the lock) with `test/fixtures/vulnfeed-config.yaml` for `cve`, then `cpe`, then `msrc`.
4. `pg_dump --format=custom` to `test/fixtures/fixtures-partial.dump`.
5. Run the ingest image for `oval`.
6. Start the pinned serve image on the full database with the same settings file and read `listSources`. If any item the file enables is not `ok` (for example `unavailable` after a failed download), stop, print those items and keep no dump.
7. `pg_dump --format=custom` to `test/fixtures/fixtures.dump`.
8. Write `test/fixtures/snapshot.json`: the SHA-256 of both dumps and the `listSources` answer.

Rules:

- The dumps and `test/fixtures/snapshot.json` are git-ignored: they describe the local snapshot only. `make fixtures` refuses to replace existing dumps unless `REBUILD=1` is given.
- `test/fixtures/vulnfeed-config.yaml` is handwritten and committed, and is the one settings file for both the ingest runs and the stack's API instances. MSRC is pinned to a commit SHA through `sources.msrc.ref`; exactly one OVAL family with one release is enabled, and every other OVAL family is set to `[]` (`vulnfeed` enables nine families by default, and only the file can turn one off); the CVE and CPE feeds are the smallest set that still gives a CVE with records in at least two feeds, a CPE matched by at least three CVEs, and a KB with supersedence. The exact feeds are chosen in `add-integration-testing`'s design after M0 measures time and size. CVE, CPE and OVAL data come from rolling upstream sources, so every rebuild can differ.
- From a local pin (ADR-0014), `make fixtures` uses the local ingest and serve images recorded in the lock, and exits non-zero, naming the image, when the lock has no entry for one of them. The role files come from `spec/upstream/roles/`, so `SERVER_REPO` is not needed again.

### 4.5 Scenario source and expected values

The scenario list is the capability `sdk-scenarios` itself: `openspec/specs/sdk-scenarios/spec.md`, or the delta in an active change before archive. There is no separate scenario file. `sdktool scenarios-check` reads the `#### Scenario:` titles from there and matches them to test markers. Which API instance a scenario uses (`api` or `api-partial`) follows from its GIVEN step and is set in the test.

`test/fixtures/expected.yaml` holds the known CVE (with the feeds that have records for it), the known CPE and its CVE IDs, the CPE title query, the known OVAL package with its definition IDs, the known KB with its superseding KBs, the current KB without supersedence, and the known MSRC CVE with a product and KB. Values are exact and describe one snapshot. `expected.yaml` records which one under `snapshot:`, as the SHA-256 of `fixtures.dump` and of `fixtures-partial.dump` it was written from. Every build of the snapshot gives new dumps, even from the same pinned images, because CVE, CPE and OVAL data roll upstream; the dump hashes are therefore the snapshot's identity. (The `upstreamVersion` that `listSources` reports cannot serve: for CVE, CPE and OVAL it is the version of the library linked into the image, which only a new pin changes.)

Before any test, `make test-integration` runs `sdktool snapshot-check`. It exits non-zero, before starting the stack, when no dump exists (telling the caller to run `make fixtures`), or when the local dumps' SHA-256 differ from `snapshot:` in `expected.yaml`. In the second case it prints both hashes and says to refresh `expected.yaml`, values and `snapshot:` together, from the local snapshot in one commit. `make fixtures` never writes `expected.yaml`; a person refreshes it deliberately, reading values from the local snapshot.

The scenario check flags CVE and KB literals in `tests/` that match values in `expected.yaml`.

### 4.6 Behaviour differences

Where SDKs cannot behave the same (for example a generator that rejects a malformed CVE ID or a 51-ID batch on the client side instead of sending it), `tests/README.md` records the difference per target with the reason. A scenario is never skipped silently.

### 4.7 Examples

`examples/<target>/kb-superseded/`, under about 40 lines each, calling `getKbSupersedence`. Argument: a KB number, digits only (default the known KB from `expected.yaml`). The README links all five.

### 4.8 Release reminder

`make release-prep` does not run the integration suite. It prints one line reminding the owner to run `make test-integration` before tagging.

## 5. Open questions (M0)

- Does Angular's HttpClient run under Vitest in Node with `provideHttpClient(withFetch())`? If not, use a minimal Angular test app and update section 4.2.
- Prism flags for request validation and for the `Prefer: code=404` header, and mock bodies from schema-level examples.
- Time, peak memory and disk of the snapshot build on a developer machine, and whether the chosen feeds meet the content rules of section 4.4a.
