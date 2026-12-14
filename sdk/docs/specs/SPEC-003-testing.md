# SPEC-003: Build gates, contract tests, integration tests and examples

Status: Design reference
Related: ADR-0005, ADR-0008, ADR-0021, ADR-0015, ADR-0017

## 1. Purpose

Prove that every SDK builds, matches the contract, tolerates fields added to responses later, and works against the real `vulnfeed` server loaded with known data, at the same level of coverage in all five languages.

## 2. Capabilities

| Capability | Created by change | Requirements |
|---|---|---|
| `sdk-build-gates` | `add-sdk-generation` | `docs/requirements/sdk-build-gates.md` |
| `contract-testing` | `add-contract-testing` | `docs/requirements/contract-testing.md` |
| `scenario-coverage` | `add-contract-testing` | `docs/requirements/scenario-coverage.md` |
| `integration-testing` | `add-integration-testing` | `docs/requirements/integration-testing.md` |
| `sdk-scenarios` | `add-integration-testing` | `docs/requirements/sdk-scenarios.md` |
| `sdk-examples` | `add-integration-testing` | `docs/requirements/sdk-examples.md` |

## 3. Requirements

Requirements live in `docs/requirements/`, not in this file (ADR-0021). This file holds the durable design that the requirements and the design docs in `docs/superpowers/specs/` refer to.

## 4. Design

### 4.1 Build gates

| Target | Gate |
|---|---|
| `typescript-fetch` | `pnpm install --frozen-lockfile` from the root lockfile, `tsc --noEmit`, `pnpm run build` |
| `typescript-angular` | `pnpm install --frozen-lockfile` from the root lockfile, `pnpm run build` (ng-packagr) |
| `go` | `go vet ./...`, `go build ./...` (no `go mod tidy`: the generated `go.mod` and `go.sum` carry entries tidying would change) |
| `java` | `mvn -B install -DskipTests` (install, so `tests/java` resolves the SDK from the local Maven repository) |
| `python` | install in a fresh virtual environment with `mypy` and `types-python-dateutil`, `mypy` on the package, `python -c "import vulnfeed_sdk"` |

The generator writes no lockfile, and nothing handwritten goes under the generated SDK directories, so the two TypeScript SDKs form the root pnpm workspace and the root `pnpm-lock.yaml` pins their build dependencies (ADR-0020). A generated `package.json` that the lockfile does not match fails the gate; refresh it with `pnpm install --lockfile-only` in the same change. The workspace hoists `tslib`, which the generated Angular `package.json` does not declare. Without `types-python-dateutil`, `mypy` fails on the generated `api_client.py` (M0). All five gates passed in M0 on the `vulnfeed` `v0.1.0` 3.0 file.

Toolchain versions are pinned in `tools/versions.env` and, for local work, in `mise.toml` (`mise trust && mise install`). These gates are `vulnfeed`'s TEST-007 ("the five SDKs compile from `openapi-3.0.yaml`"), which its validation plan hands to this repo (ADR-0015).

### 4.2 Test code layout

Handwritten tests live outside the generated folders and use the SDK through a local path:

| Target | Folder | Framework | SDK reference |
|---|---|---|---|
| `typescript-fetch` | `tests/typescript-fetch/` | Vitest | `file:../../typescript-fetch` |
| `typescript-angular` | `tests/typescript-angular/` | Vitest with `@angular/core/testing` and `provideHttpClient(withFetch())` | `file:../../typescript-angular` build output |
| `go` | `tests/go/` | `go test`, build tags `contract` and `integration` | `replace` directive to `../../go` |
| `java` | `tests/java/` | JUnit 5, Maven profiles `contract` and `integration` | SDK installed in the local Maven repository by `make build` |
| `python` | `tests/python/` | pytest, markers `contract` and `integration` | `pip install -e ../../python` |

Contract tests sit in a `contract` folder of each test project (Java: package `io.github.dbryan.vulnfeed.tests.contract`), and the frameworks keep the layers apart: Vitest `--exclude 'contract/**'` for unit runs and `vitest run contract/` for contract runs, Go build tag `contract`, Maven profile `contract`, pytest marker `contract` registered in `tests/python/pytest.ini` (`add-contract-testing` design D3).

Markers, one per line in a comment directly above the test:

- `scenario: <exact scenario title>` for tests that implement a scenario of capability `sdk-scenarios`
- `op: <operationId>` for contract tests; `sdktool contract-coverage` requires one per operation the SDKs expose (the derived spec's operations minus `excludeOperations`) in each target's `contract` folder

Example in Go:

```go
// scenario: Unknown CVE ID is not found
func TestUnknownCveIsNotFound(t *testing.T) {
```

### 4.3 Prism

Prism 5.16.0 runs from its npm package (`@stoplight/prism-cli`, exact version in `test/prism/package.json`, pinned by `test/prism/pnpm-lock.yaml`, ADR-0018 and ADR-0020): Docker Hub has no 5.16.0 image. `test/prism/with-mock.sh` starts `prism mock` on `127.0.0.1:4010` with `spec/upstream/openapi.yaml`, waits until it answers, runs the contract tests, and stops it on every exit path. M0 confirmed on the 3.1 file:

- Static mocks are built from `vulnfeed`'s schema-level `examples` and type placeholders (`"string"`), which is enough for shape and status assertions.
- `Prefer: code=404` is honoured. The body is built from the `ErrorModel` examples, so its `status` field reads `400`; tests assert the HTTP status, not the body's `status`.
- Invalid requests (a missing required parameter, a pattern mismatch, `limit=0`, a 51-ID batch) are answered `422` with a problem body.
- `nextCursor` in a static mock is the literal `"string"`; a contract test never follows it.
- Dynamic mode (`Prefer: dynamic=true`) adds random undeclared properties to objects; the added-field tests (section 4.3a) use a deterministic doctored response instead.

`make test-contract` first runs `tools/sdktool/repocheck/prism_mock_test.go` (build tag `prism`), which runs `test/prism/with-mock.sh` around a passing and a failing command and checks that the mock serves `spec/upstream/openapi.yaml`, stops every time, and answers `searchCpes` without `title` with a `4xx`.

### 4.3a Added-field test (TEST-020)

`vulnfeed` sets `additionalProperties: true` on every object so that an SDK generated from an older spec accepts fields added later (its NFR-001), and hands the proof to this repo as TEST-020. Prism serves only what the spec declares, so these tests serve a doctored response instead: each test starts a local HTTP server that serves a recorded body from `test/contract/added-fields/` (`list-cve-ids.json`, `get-cve.json`, each with the undeclared field `addedLater`), and checks the declared values. Two cases, each in all five SDKs with an `op:` marker, run by `make test-contract`:

- a `listCveIds` page with one extra top-level field next to `items` and `nextCursor`;
- a `getCve` body with one extra field inside an `nvd` record.

### 4.4 Integration stack

Integration tests run on a developer machine only (ADR-0017). CI has no integration job. Since `vulnfeed` v0.1.1 the server keeps its data in SQLite files under `storage.dir`, and the stack has no database (ADR-0022).

| Service | Image | Notes |
|---|---|---|
| `api` | `images.serve` from `spec/spec.lock` | `vulnfeed serve` on `test/fixtures/data/full/`, mounted read-only at `/var/lib/vulnfeed` with `VULNFEED_STORAGE_DIR=/var/lib/vulnfeed`, and a listen address of `0.0.0.0:8080` inside the container, set through `vulnfeed`'s settings (names read from its `deploy/compose.yaml` at the pinned tag). Published at `127.0.0.1:8080`. |
| `api-partial` | same image | Same, on `test/fixtures/data/partial/`. Published at `127.0.0.1:8081`. |

`test/stack.sh` starts and always stops the stack; `VULNFEED_FULL_PORT` and `VULNFEED_PARTIAL_PORT` move its ports when `8080` is taken, still on `127.0.0.1` only. `tools/sdktool/repocheck/stack_test.go` runs `test/stack.sh` in `make check` with a fake container engine and two stand-in API servers (readiness wait, timeout, always stopping, the pinned image, moved ports) and checks `test/compose.yaml` and the fixture wiring statically; its timeout case sets `STACK_READY_WITHIN` (seconds, default 120), which nothing else sets.

Both API instances read `test/fixtures/vulnfeed-config.yaml`, the same settings file the snapshot build uses (section 4.4a). This matters because serve builds the `listSources` answer from its own configured sources, feeds and releases, answers empty arrays for CVE feeds its configuration disables, and answers `404` for OVAL releases it does not configure; the build and serve must agree. Serve reports an enabled item with no status record as `never-loaded`, which is how the partial instance reports its OVAL release. The file also sets `stale_after` far beyond any snapshot's age (for example `87600h`), so a snapshot older than the server's default of 168h still reports its sources as `ok`. The API instances are reached as `localhost` or `127.0.0.1`, which the server accepts without an `allowed_hosts` entry.

Serve treats a missing or empty `storage.dir` as ready, so readiness alone cannot tell an empty mount from a snapshot; `sdktool snapshot-check` (section 4.5) runs first and refuses a missing or empty data directory.

`ENGINE ?= podman`. The server's images on `ghcr.io` are public (since 2026-12-10; private from 2026-11-30 until then): `make fixtures` and a stack start pull them without a login. When the registry refuses an anonymous pull, as for a fork whose images are private, `make fixtures` stops and prints `podman login ghcr.io` with a token that can read the packages as the fix.

### 4.4a Snapshot build

`make fixtures` builds the snapshot on the developer's machine (ADR-0022): two copies of a `storage.dir`, `test/fixtures/data/full/` and `test/fixtures/data/partial/`. A `storage.dir` holds, per item (`cve/nvd`, `cpe/nvd`, `oval/debian-12`, `msrc/msrc`), a `CURRENT` file naming the live generation and the immutable generation files `<yyyymmddThhmmssZ>-<8hex>.sqlite`, and per source a `status/<source>.json`.

The full directory comes from one of two paths, both working in `build/fixtures/full/`, which is removed on every exit path:

- **Pinned ingest** (no `FROM`): run the pinned ingest image (`images.ingest` from the lock) with `test/fixtures/vulnfeed-config.yaml` for `cve`, `cpe`, `msrc` and `oval`, with the work directory bound as `storage.dir`. The image runs as UID 65532; Podman maps that user to the caller (`--userns=keep-id:uid=65532,gid=65532`), Docker runs it as the caller (`--user <uid>:<gid>`, `HOME=/tmp`).
- **Copy from an export** (`FROM=<dir>`, for example a server checkout's `make export` output): before anything is copied, check that the export holds every enabled item's `CURRENT` file and the generation it names, read each generation's `meta` row with the `sqlite3` command (opened read-only and immutable), refuse mixed `schema_version` values within a source, and, when `sources.msrc.ref` is a commit SHA, refuse MSRC data whose `upstream_revision` differs. Then copy each enabled item's `CURRENT` file and current generation and each enabled source's status file, as copy-on-write clones where the filesystem supports them and plain copies otherwise, never hard links. Generations built from a server checkout record `code_version` `(devel)`; that is accepted, printed and recorded.

Then, on both paths:

1. Start the pinned serve image on the work directory, mounted read-only, with the same settings file, and read `listSources`. If any item the file enables is not `ok` (for example `unavailable` after a failed download), stop, print those items and keep no snapshot.
2. Derive the partial directory: every file of the full one except those under `oval/` and `status/oval.json`.
3. Move both into `test/fixtures/data/` and write `test/fixtures/snapshot.json`: both directory identities (section 4.5), `builtBy` (`ingest` with the ingest image, or `export` with the absolute export path), per item the generation and, for an export, its `schema_version`, `code_version`, `upstream_version` and `upstream_revision`, and the `listSources` answer.

Rules:

- `test/fixtures/data/` and `test/fixtures/snapshot.json` are ignored by version control: they describe the local snapshot only. `make fixtures` refuses to replace an existing snapshot unless `REBUILD=1` is given, and a failed build keeps none.
- `test/fixtures/vulnfeed-config.yaml` is handwritten and committed, and is the one settings file for the snapshot build and the stack's API instances. MSRC is pinned to a commit SHA through `sources.msrc.ref`; exactly one OVAL family with one release is enabled, and every other OVAL family is set to `[]` (`vulnfeed` enables nine families by default, and only the file can turn one off); the CVE and CPE feeds are the smallest set that still gives a CVE with records in at least two feeds, a CPE matched by at least three CVEs, and a KB with supersedence. M0 measured a set that meets these needs: CVE feeds `nvd` and `paloalto`, CPE feed `nvd`, OVAL `debian` `["12"]`, MSRC at a pinned commit (`docs/m0-findings.md` section 9). CVE, CPE and OVAL data come from rolling upstream sources, so every rebuild can differ. Measured times and sizes are in `tests/README.md`.
- The ingest path exits non-zero, naming the image, when the lock has no entry for one it needs. The export path needs no ingest image.
- `FROM_SOURCE=1` (MR-SDK-025) builds `../server/Dockerfile` targets `serve` and `ingest` as `localhost/vulnfeed:local` and `localhost/vulnfeed-ingest:local` (`make server-images`, names from `SERVER_IMAGE` and `SERVER_INGEST_IMAGE`) before `make fixtures` and `make test-integration`, which then run those images instead of the lock's: `sdktool fixtures --serve-image --ingest-image`, and `test/stack.sh` with `FROM_SOURCE=1` and `SERVER_IMAGE`. Without it, the published images by digest from `spec/spec.lock` stay the default.

### 4.5 Scenario source and expected values

The scenario list is the capability `sdk-scenarios` itself: `docs/requirements/sdk-scenarios.md`. There is no separate scenario file; a missing or empty list fails the check. `sdktool scenarios-check` reads the `#### Scenario:` titles from there and matches them to test markers. Which API instance a scenario uses (`api` or `api-partial`) follows from its GIVEN step and is set in the test.

`test/fixtures/expected.yaml` holds the known CVE (with the feeds that have records for it), the known CPE and its CVE IDs, the CPE title query (the CPE's full product title, such as `Palo Alto Networks PAN-OS`; M0 showed that short queries rank other products first), the known OVAL package with its definition IDs, the known KB with its superseding KBs, the current KB without supersedence, and the known MSRC CVE with a product and KB. Values are exact and describe one snapshot. `expected.yaml` records which one under `snapshot:`, as the identities `full` and `partial` of the two data directories it was written from. A directory's identity is the SHA-256 of its manifest, one `<relative path> <size>` line per regular file, sorted by path (ADR-0022). Every load gives its generation a new, unique name and generation files never change, so every rebuild and every other export gives new identities, and checking them costs a directory walk, not hashing gigabytes. (The `upstreamVersion` that `listSources` reports cannot serve: for CVE, CPE and OVAL it is the version of the code that loaded the data, which only a new pin changes.)

Before any test, `make test-integration` runs `sdktool snapshot-check`. It exits non-zero, before starting the stack, when a data directory is missing or empty (telling the caller to run `make fixtures`), or when a directory's identity differs from `snapshot:` in `expected.yaml`. In the second case it prints both identities and says to refresh `expected.yaml`, values and `snapshot:` together, from the local snapshot in one commit. `make fixtures` never writes `expected.yaml`; a person refreshes it deliberately, reading values from the local snapshot.

The scenario check flags CVE and KB literals in `tests/` that match values in `expected.yaml`.

### 4.6 Behaviour differences

Where SDKs cannot behave the same (for example a generator that rejects a malformed CVE ID or a 51-ID batch on the client side instead of sending it), `tests/README.md` records the difference per target with the reason. A scenario is never skipped silently.

### 4.7 Examples

`examples/<target>/kb-superseded/`, under about 40 lines each, calling `getKbSupersedence`. Argument: a KB number, digits only, with no default, so no example repeats a value from `expected.yaml`; without it the example prints its usage and exits 2. The README links all five.

### 4.8 Release reminder

No release step runs the integration suite. `make changelog`, whose output the release pull request's comment holds, ends with one line reminding the owner to run `make test-integration` locally before merging the release pull request (ADR-0027).

## 5. Answers from M0

All answered in `docs/m0-findings.md` (2026-11-30):

- Angular under Vitest in Node works without a test app: `TestBed.initTestEnvironment(BrowserTestingModule, platformBrowserTesting())`, providers `provideZonelessChangeDetection()`, `provideHttpClient(withFetch())` and `BASE_PATH`, and `import '@angular/compiler'` first (the SDK is partially compiled by ng-packagr). Because the SDK is linked from its build folder, which has its own `node_modules`, `tests/typescript-angular/vitest.config` sets `resolve.dedupe` for `@angular/core`, `@angular/common`, `@angular/platform-browser` and `rxjs`, and `server.deps.inline` for the SDK; without it, two Angular copies give `NG0203`.
- Prism: section 4.3.
- Snapshot build: section 4.4a.
