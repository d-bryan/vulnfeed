# integration-testing

## Purpose

Defines how the local integration snapshot is built from the pinned `vulnfeed` images or from a server export, the local stack that serves it, and how the integration suite runs every SDK against it on a developer machine.

## Requirements

### Requirement: Snapshot has a full and a partial data directory
`make fixtures` SHALL build `test/fixtures/data/full/` from the items `test/fixtures/vulnfeed-config.yaml` enables, by running the ingest image recorded in `spec/spec.lock` for `cve`, `cpe`, `msrc` and `oval`, or, when `FROM=<dir>` is given, by copying those items from the server export in `<dir>`; and then `test/fixtures/data/partial/`, the full directory without its OVAL items and without `status/oval.json`.

#### Scenario: First build from the ingest image
- **GIVEN** no directory exists under `test/fixtures/data/`
- **WHEN** `make fixtures` is run
- **THEN** both directories exist
- **AND** the git-ignored `test/fixtures/snapshot.json` holds both directory identities, the ingest image reference and the full instance's `listSources` answer

#### Scenario: First build from an export
- **GIVEN** no directory exists under `test/fixtures/data/` and `<dir>` holds every enabled item
- **WHEN** `make fixtures FROM=<dir>` is run
- **THEN** `test/fixtures/data/full/` holds each enabled item's `CURRENT` file and current generation and each enabled source's status file, and nothing else
- **AND** `snapshot.json` records the absolute export path and, per item, the generation name, `schema_version`, `code_version`, `upstream_version` and `upstream_revision`
- **AND** no file under `<dir>` changed

#### Scenario: Partial directory
- **WHEN** `make fixtures` has built the snapshot
- **THEN** `test/fixtures/data/partial/` holds every file of `test/fixtures/data/full/` except those under `oval/` and `status/oval.json`

#### Scenario: Lock without an ingest image
- **GIVEN** `spec/spec.lock` has no ingest image entry
- **WHEN** `make fixtures` is run without `FROM`
- **THEN** it exits non-zero before starting any container and names the missing ingest image

#### Scenario: Public image pulled without a login
- **GIVEN** `spec/spec.lock` records source `release`, the ingest image is not in the local image store, the container engine has no login for `ghcr.io`, and the server's images are public
- **WHEN** `make fixtures` is run
- **THEN** it pulls the pinned image anonymously before starting any ingest

#### Scenario: Registry refuses an anonymous pull
- **GIVEN** `spec/spec.lock` records source `release`, the ingest image is not in the local image store, the container engine has no login for `ghcr.io`, and the registry refuses an anonymous pull, as it does for a fork whose images are private
- **WHEN** `make fixtures` is run
- **THEN** it exits non-zero before starting any ingest, names `ghcr.io`, and prints `podman login ghcr.io` as the fix

### Requirement: Integration stack from source
When `FROM_SOURCE=1` is given, `make fixtures` and `make test-integration` SHALL first build the `serve` and `ingest` targets of `../server/Dockerfile` as `SERVER_IMAGE` (default `localhost/vulnfeed:local`) and `SERVER_INGEST_IMAGE` (default `localhost/vulnfeed-ingest:local`), and use those images in place of the published images `spec/spec.lock` records; without it they SHALL use the recorded images (MR-SDK-025). It stays local only (ADR-0017).

#### Scenario: Stack from images built from source
- **GIVEN** `FROM_SOURCE=1`
- **WHEN** `make test-integration` is run
- **THEN** both server images are built from `../server/Dockerfile` and both API instances run `localhost/vulnfeed:local`

#### Scenario: Snapshot from images built from source
- **GIVEN** `FROM_SOURCE=1` and no `FROM`
- **WHEN** `make fixtures` is run
- **THEN** the ingest runs use `localhost/vulnfeed-ingest:local`, the serve check uses `localhost/vulnfeed:local`, and `snapshot.json` records `localhost/vulnfeed-ingest:local`

### Requirement: Export copies are checked first
When `FROM` is given, `make fixtures` SHALL exit non-zero before writing under `test/fixtures/data/`, printing every problem, if the export lacks an enabled item's `CURRENT` file or the generation it names, if the generations of one source carry different `schema_version` values, if the `sqlite3` command is missing, or if the settings pin `sources.msrc.ref` to a commit SHA that differs from the MSRC generation's `upstream_revision`.

#### Scenario: Missing item
- **GIVEN** the export has no `oval/debian-12/CURRENT`
- **WHEN** `make fixtures FROM=<dir>` is run
- **THEN** it exits non-zero, names `oval/debian-12`, and no directory exists under `test/fixtures/data/`

#### Scenario: Mixed schema versions
- **GIVEN** the export's `cve/nvd` generation has `schema_version` 1 and its `cve/paloalto` generation has 2
- **WHEN** `make fixtures FROM=<dir>` is run
- **THEN** it exits non-zero and names both items with their versions

#### Scenario: MSRC commit other than the pin
- **GIVEN** the settings pin `sources.msrc.ref` to `be0cda9a1595f6a83bfaa57ca6efa47dbc52a506` and the export's MSRC generation has `upstream_revision` `0b4ca38ef81b450fbe185f0d14604eb267c37b02`
- **WHEN** `make fixtures FROM=<dir>` is run
- **THEN** it exits non-zero and prints both SHAs

### Requirement: Failed build keeps no snapshot
If any item `test/fixtures/vulnfeed-config.yaml` enables is not `ok` when the build checks it through the pinned serve image, or any ingest run or copy fails, `make fixtures` SHALL exit non-zero, print the cause, and keep no directory under `test/fixtures/data/` and no `snapshot.json`.

#### Scenario: Upstream download failed
- **GIVEN** the OVAL release's download fails, so `listSources` reports it `unavailable`
- **WHEN** `make fixtures` finishes its ingest runs
- **THEN** it exits non-zero, prints the OVAL release with status `unavailable`, and no directory exists under `test/fixtures/data/`

### Requirement: Snapshot is built once
When either data directory already exists, `make fixtures` SHALL change no file and exit non-zero unless `REBUILD=1` is given.

#### Scenario: Existing snapshot
- **GIVEN** both data directories exist
- **WHEN** `make fixtures` is run without `REBUILD=1`
- **THEN** it exits non-zero, prints that a snapshot exists and how to rebuild it, and changes no file

#### Scenario: Deliberate rebuild
- **GIVEN** both data directories exist
- **WHEN** `make fixtures REBUILD=1` is run
- **THEN** both data directories and `test/fixtures/snapshot.json` are written again
- **AND** `test/fixtures/expected.yaml` is unchanged

### Requirement: Fixture data directories
The integration stack SHALL mount `test/fixtures/data/full/` read-only as the `storage.dir` of the full API instance and `test/fixtures/data/partial/` read-only as that of the partial API instance.

#### Scenario: Partial data
- **WHEN** the integration stack starts
- **THEN** the API instance on `test/fixtures/data/partial/` reports its OVAL release as `never-loaded` and every CVE, CPE and MSRC item that `test/fixtures/vulnfeed-config.yaml` enables as `ok`

### Requirement: Ingest and serve share one settings file
The snapshot build and both API instances of the integration stack SHALL read the same settings file, `test/fixtures/vulnfeed-config.yaml`.

#### Scenario: Disabled OVAL family
- **GIVEN** `test/fixtures/vulnfeed-config.yaml` sets the OVAL family `ubuntu` to `[]`
- **WHEN** the integration stack starts
- **THEN** neither API instance lists an `ubuntu` release in `listSources`

### Requirement: Pinned server image
The integration stack SHALL run the serve image recorded in `spec/spec.lock` for both API instances.

#### Scenario: New pin
- **GIVEN** `make pin` recorded a new serve image digest
- **WHEN** the integration stack starts
- **THEN** both API instances run the image with that digest

### Requirement: Snapshot mismatch stops the suite
If the identity of either local data directory differs from its identity under `snapshot:` (keys `full` and `partial`) in `test/fixtures/expected.yaml`, or either directory is missing or empty, `make test-integration` SHALL exit non-zero before starting the stack. A directory's identity is the SHA-256 of its manifest: one `<relative path> <size>` line per regular file, sorted by path.

#### Scenario: Snapshot rebuilt since expected values were written
- **GIVEN** `test/fixtures/data/full/` was rebuilt, so its identity differs from `full` under `snapshot:` in `expected.yaml`
- **WHEN** `make test-integration` is run
- **THEN** it exits non-zero before any test, prints both identities, and prints that `expected.yaml` must be refreshed, values and `snapshot:` together, from the local snapshot

#### Scenario: No snapshot yet
- **GIVEN** no data directory exists under `test/fixtures/data/`, or one is empty
- **WHEN** `make test-integration` is run
- **THEN** it exits non-zero before any test and prints that `make fixtures` builds the snapshot

#### Scenario: Matching snapshot
- **GIVEN** the identities of both local data directories match `full` and `partial` under `snapshot:` in `expected.yaml`
- **WHEN** `make test-integration` is run
- **THEN** the snapshot check passes and the stack starts

### Requirement: Local ports only
The integration stack SHALL publish its ports on `127.0.0.1` only: the full API on `8080` and the partial API on `8081`, or on the ports `VULNFEED_FULL_PORT` and `VULNFEED_PARTIAL_PORT` name when they are set.

#### Scenario: Port bindings
- **WHEN** the integration stack is running
- **THEN** no service listens on an address other than `127.0.0.1`

#### Scenario: Moved ports
- **GIVEN** `VULNFEED_FULL_PORT=18080` and `VULNFEED_PARTIAL_PORT=18081`
- **WHEN** `make test-integration` starts the stack
- **THEN** the APIs are published on `127.0.0.1:18080` and `127.0.0.1:18081`, and the tests receive `VULNFEED_URL` and `VULNFEED_PARTIAL_URL` for those ports

### Requirement: Wait for readiness
`make test-integration` SHALL start tests only after `/readyz` returns `200` on both API instances.

#### Scenario: Healthy stack
- **WHEN** both instances report ready
- **THEN** the tests start

#### Scenario: One instance still starting
- **GIVEN** the full API is ready and the partial API is not
- **WHEN** `make test-integration` checks readiness
- **THEN** no test has started yet

### Requirement: Readiness timeout
If both API instances are not ready within 120 seconds, `make test-integration` SHALL print every service log, stop the stack and exit non-zero.

#### Scenario: Unreadable data
- **GIVEN** the partial API cannot read a generation in its data directory
- **WHEN** 120 seconds pass without both instances ready
- **THEN** every service log is printed, the stack is stopped and the command exits non-zero

### Requirement: Every SDK runs every scenario
`make test-integration` SHALL run every scenario of capability `sdk-scenarios` against each of the five SDKs and run the five examples.

#### Scenario: Single target
- **WHEN** `make test-integration LANG=python` is run
- **THEN** every scenario runs against the Python SDK and the Python example runs

### Requirement: Shared expected values
Integration tests SHALL take fixture identifiers and expected values only from `test/fixtures/expected.yaml`.

#### Scenario: Hardcoded CVE identifier
- **GIVEN** a test contains the literal CVE identifier that `expected.yaml` names as the known CVE
- **WHEN** `make scenarios-check` is run
- **THEN** it fails and prints the test file and line

### Requirement: Stack is always stopped
`make test-integration` SHALL stop the integration stack when the tests end, whether they pass or fail.

#### Scenario: Failing test
- **GIVEN** one integration test fails
- **WHEN** the run ends
- **THEN** no container from the stack is running

### Requirement: Integration suite stays out of CI
`make check` SHALL NOT run `make fixtures` or `make test-integration`.

#### Scenario: Check without a snapshot
- **GIVEN** a checkout with no data directory under `test/fixtures/data/`
- **WHEN** `make check` is run
- **THEN** it builds no snapshot, starts no integration stack, and its result does not depend on the missing snapshot
