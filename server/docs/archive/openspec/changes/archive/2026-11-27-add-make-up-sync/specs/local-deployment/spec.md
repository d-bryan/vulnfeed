# Spec Delta

## ADDED Requirements

### Requirement: make up starts the stack
`make up` SHALL build the `serve` and `ingest` images, start the `vulnfeed-local` compose project, and return once PostgreSQL is healthy and `serve` is running. It SHALL NOT run `ingest`. New. (NFR-004)

#### Scenario: Stack up without a sync
- **GIVEN** the passwords are set in `deploy/.env`
- **WHEN** the user runs `make up`
- **THEN** compose starts PostgreSQL and `serve`, and `make up` exits 0 once PostgreSQL's healthcheck passes
- **AND** no `ingest` container runs

#### Scenario: The stack does not start
- **WHEN** compose cannot start a service, or PostgreSQL never becomes healthy
- **THEN** `make up` exits non-zero

### Requirement: make sync runs the full synchronization from the feeds
`make sync` SHALL run `compose run --rm ingest $(SYNC)` against the running `vulnfeed-local` project, with `SYNC` defaulting to `all`, so that every source, feed and release that `deploy/config.yaml` and `deploy/.env` enable is loaded from its feeds. It SHALL NOT build images or recreate `serve`. New. (FR-010, NFR-004, NFR-008)

#### Scenario: Full synchronization
- **GIVEN** the stack is up and the data volume's roles match `deploy/.env`
- **WHEN** the user runs `make sync` with network access
- **THEN** `ingest all` runs once in the `ingest` image, no image is built, and the `serve` container is not recreated

#### Scenario: One source
- **WHEN** the user runs `make sync SYNC=msrc`
- **THEN** the sync runs `ingest msrc` only

### Requirement: A partial sync warns without failing make sync
`make sync` SHALL exit 0 when `ingest` exits 0. When `ingest` exits 3 (partial success), it SHALL print a warning that names `GET /v1/sources` and `examples/check-sources.sh`, and exit 0. Any other `ingest` exit code SHALL fail it; `make` then exits non-zero and reports the `ingest` code (`Error N`). New. (BR-004, ADR-006, FR-011)

#### Scenario: Every item loaded
- **WHEN** `ingest` exits 0
- **THEN** `make sync` exits 0 with no warning

#### Scenario: Some items failed
- **WHEN** `ingest` exits 3
- **THEN** `make sync` prints a warning naming `GET /v1/sources` and `examples/check-sources.sh`
- **AND** `make sync` exits 0, and the stack keeps serving what loaded

#### Scenario: Nothing loaded or bad configuration
- **WHEN** `ingest` exits 1 or 2
- **THEN** `make sync` exits non-zero and the stack stays up

### Requirement: make down keeps the data; make clean-all removes it
`make down` SHALL stop and remove the `vulnfeed-local` containers and network and keep the data volume. `make clean-all` SHALL also remove the data volume, which deletes every loaded source and the first-run roles, and `bin/`. New. (NFR-004)

#### Scenario: Down then up keeps the data
- **WHEN** the user runs `make down` and then `make up`
- **THEN** the data loaded before `make down` is served again, without a sync

#### Scenario: Clean-all starts from empty
- **WHEN** the user runs `make clean-all`, then `make up` and `make sync`
- **THEN** PostgreSQL starts on an empty volume and creates the roles from `deploy/.env`, and the sync loads the data again

### Requirement: Image targets work with either engine and with no image present
`make image` SHALL remove the previously built `vulnfeed` images and build both images with the engine in `ENGINE` (default `podman`). `make clean-image` SHALL succeed when no `vulnfeed` image exists. New. (NFR-004)

#### Scenario: First build on a clean machine
- **WHEN** no `vulnfeed` image exists and the user runs `make image`
- **THEN** both images are built, and the run does not fail in `clean-image`

#### Scenario: Docker instead of Podman
- **WHEN** the user runs `make image ENGINE=docker`
- **THEN** both images are built with `docker`
