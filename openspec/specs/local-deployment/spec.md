# local-deployment Specification

## Purpose

Defines the one-command local deployment: the `vulnfeed` container image and the compose file that runs it next to PostgreSQL, what is published to the host and where, how secrets are supplied, and the first-run role setup.

## Requirements

### Requirement: One command starts the API and PostgreSQL
`podman compose -f deploy/compose.yaml up` (or `docker compose`) SHALL start PostgreSQL 18.7 and `vulnfeed serve`, with no manual database setup beyond supplying the passwords. (NFR-004, TEST-017)

#### Scenario: Compose up
- **GIVEN** the passwords are set in `deploy/.env`
- **WHEN** the user runs compose `up` on an empty volume
- **THEN** `GET http://127.0.0.1:8080/healthz` returns 200
- **AND** `GET http://127.0.0.1:8080/readyz` returns 200 once PostgreSQL accepts connections

### Requirement: API published on loopback by default
Compose SHALL publish the API port on the host address `VULNFEED_PUBLISH_ADDR`, default `127.0.0.1`, and the host port `VULNFEED_PUBLISH_PORT`, default `8080`. (ADR-008, NFR-005, TEST-018)

#### Scenario: Default publish address
- **WHEN** compose runs with neither variable set
- **THEN** the API is reachable at `127.0.0.1:8080` on the host
- **AND** a connection to port 8080 on the host's network address is refused

#### Scenario: Publish address changed on purpose
- **WHEN** compose runs with `VULNFEED_PUBLISH_ADDR=0.0.0.0`
- **THEN** the API is published on every host interface
- **AND** `serve` logs the warning that the API has no authentication

### Requirement: PostgreSQL is not published
Compose SHALL NOT publish the PostgreSQL port to the host. Only containers on the compose network reach it. (NFR-005)

#### Scenario: No database port on the host
- **WHEN** compose is up
- **THEN** no host port maps to the PostgreSQL container

### Requirement: Passwords are required, never defaulted
Compose SHALL refuse to start when the PostgreSQL superuser, ingest or serve password is unset or empty, and the repository SHALL contain no password, only `deploy/.env.example` naming the variables. (NFR-005)

#### Scenario: Missing password
- **WHEN** compose `up` runs without `VULNFEED_SERVE_PASSWORD`
- **THEN** compose fails before starting any container, naming `VULNFEED_SERVE_PASSWORD`

### Requirement: First run creates the roles
On an empty data volume, the PostgreSQL container SHALL create the database `vulnfeed`, the role `vulnfeed_ingest` with `CONNECT` and `CREATE` on it, and the role `vulnfeed_serve` with `CONNECT` and `default_transaction_read_only = on`. Users with their own PostgreSQL SHALL find the same statements documented. (NFR-004, NFR-005, spike S4 role recipe)

#### Scenario: Roles after first start
- **WHEN** compose starts on an empty volume
- **THEN** both roles exist with those privileges and settings

#### Scenario: Existing volume
- **WHEN** compose starts on a volume that was initialised before
- **THEN** the init script does not run again and the data is kept

### Requirement: Ingest runs through compose
`compose run --rm ingest <source>` SHALL run `ingest` in the same image, in a one-shot service that `up` does not start, connected as the ingest role. Only that service SHALL receive the ingest role's credentials; the long-running `serve` service receives only the serve connection string. (FR-010, NFR-004, NFR-005)

#### Scenario: Ingest with no source modules yet
- **WHEN** the user runs `compose run --rm ingest cve`
- **THEN** the command exits 2 naming `cve` as an unknown source, as outside compose

#### Scenario: Serve holds no write credentials
- **WHEN** compose is up
- **THEN** the `serve` container's environment contains the serve connection string and no ingest connection string or ingest password

### Requirement: Minimal, pinned image
The `vulnfeed` image SHALL contain the binary, CA certificates and nothing else needed at run time, run as a non-root user, and be built from base images pinned by digest. (CON-007, CLAUDE.md pinning rule)

#### Scenario: Image user
- **WHEN** the image runs
- **THEN** the process runs as a non-root user

#### Scenario: Entry point
- **WHEN** the image runs with no command
- **THEN** it runs `vulnfeed serve`
