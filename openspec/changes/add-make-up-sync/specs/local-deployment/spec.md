# Spec Delta

## ADDED Requirements

### Requirement: make up starts the stack and syncs every source
`make up` SHALL build the `serve` and `ingest` images, start the `vulnfeed-local` compose project, and wait until PostgreSQL is healthy and `serve` is running. Then it SHALL run `compose run --rm ingest $(SYNC)`, with `SYNC` defaulting to `all`, so that every source, feed and release that `deploy/config.yaml` and `deploy/.env` enable is loaded. New. (NFR-004, FR-010)

#### Scenario: Full sync on up
- **GIVEN** the passwords are set in `deploy/.env` and the data volume's roles match them
- **WHEN** the user runs `make up` with network access
- **THEN** compose starts PostgreSQL and `serve`, and the sync starts only after PostgreSQL's healthcheck passes
- **AND** `ingest all` runs once in the `ingest` image, and `make up` reports its outcome

#### Scenario: One source
- **WHEN** the user runs `make up SYNC=msrc`
- **THEN** the sync runs `ingest msrc` only

#### Scenario: Sync skipped
- **WHEN** the user runs `make up SYNC=`
- **THEN** the stack starts, no `ingest` runs, and `make up` says that the sync was skipped

### Requirement: A partial sync warns without failing make up
After the sync, `make up` and `make sync` SHALL exit 0 when `ingest` exits 0. When `ingest` exits 3 (partial success), they SHALL print a warning that names `GET /v1/sources` and `examples/check-sources.sh`, and exit 0. Any other `ingest` exit code SHALL fail them with that code. New. (BR-004, ADR-006, FR-011)

#### Scenario: Every item loaded
- **WHEN** `ingest` exits 0
- **THEN** `make up` exits 0 with no warning

#### Scenario: Some items failed
- **WHEN** `ingest` exits 3
- **THEN** `make up` prints a warning naming `GET /v1/sources` and `examples/check-sources.sh`
- **AND** `make up` exits 0, and the stack keeps serving what loaded

#### Scenario: Nothing loaded or bad configuration
- **WHEN** `ingest` exits 1 or 2
- **THEN** `make up` exits non-zero and the stack stays up

### Requirement: make sync refreshes the data of a running stack
`make sync` SHALL run the same sync as `make up`, with the same `SYNC` setting and the same exit rule, against the running `vulnfeed-local` project, without building images or restarting `serve`. New. (FR-010, NFR-008)

#### Scenario: Refresh without a rebuild
- **WHEN** the stack is up and the user runs `make sync`
- **THEN** `ingest all` runs once, no image is built, and the `serve` container is not recreated

### Requirement: make down keeps the data; make clean-all removes it
`make down` SHALL stop and remove the `vulnfeed-local` containers and network and keep the data volume. `make clean-all` SHALL also remove the data volume, which deletes every loaded source and the first-run roles, and `bin/`. New. (NFR-004)

#### Scenario: Down then up keeps the data
- **WHEN** the user runs `make down` and then `make up SYNC=`
- **THEN** the data loaded before `make down` is served again

#### Scenario: Clean-all starts from empty
- **WHEN** the user runs `make clean-all` and then `make up`
- **THEN** PostgreSQL starts on an empty volume, creates the roles from `deploy/.env`, and the sync loads the data again

### Requirement: Image targets work with either engine and with no image present
`make image` SHALL remove the previously built `vulnfeed` images and build both images with the engine in `ENGINE` (default `podman`). `make clean-image` SHALL succeed when no `vulnfeed` image exists. New. (NFR-004)

#### Scenario: First build on a clean machine
- **WHEN** no `vulnfeed` image exists and the user runs `make image`
- **THEN** both images are built, and the run does not fail in `clean-image`

#### Scenario: Docker instead of Podman
- **WHEN** the user runs `make image ENGINE=docker`
- **THEN** both images are built with `docker`
