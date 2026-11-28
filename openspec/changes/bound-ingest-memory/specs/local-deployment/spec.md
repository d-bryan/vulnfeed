## MODIFIED Requirements

### Requirement: Serve has a soft memory limit
Compose SHALL set the Go runtime's soft memory limit, `GOMEMLIMIT`, in the `vulnfeed` (serve) container to `VULNFEED_SERVE_GOMEMLIMIT`, default `1GiB`, derived from the measured `serve` cache budgets. This is new behaviour. (NFR-003; `add-cpe-module` O6; review CR-055)

#### Scenario: Default memory limit
- **GIVEN** `VULNFEED_SERVE_GOMEMLIMIT` is not set
- **WHEN** compose is up
- **THEN** the `vulnfeed` container's environment holds `GOMEMLIMIT=1GiB`

#### Scenario: Memory limit changed on purpose
- **GIVEN** `deploy/.env` sets `VULNFEED_SERVE_GOMEMLIMIT=2GiB`
- **WHEN** compose is up
- **THEN** the `vulnfeed` container's environment holds `GOMEMLIMIT=2GiB`

## ADDED Requirements

### Requirement: Ingest has a soft memory limit
Compose SHALL set `GOMEMLIMIT` in the `ingest` container to `VULNFEED_INGEST_GOMEMLIMIT`, with the default the design records, so the garbage collector keeps the process near its live data instead of letting it grow toward twice that between collections. The limit SHALL be soft: compose SHALL set no hard memory limit on `ingest`, and a run whose live data exceeds the value SHALL go on. This is new behaviour. (NFR-003, NFR-004, ADR-006)

#### Scenario: Default ingest memory limit
- **GIVEN** `VULNFEED_INGEST_GOMEMLIMIT` is not set
- **WHEN** the user runs `podman compose -f deploy/compose.yaml run --rm ingest <source>`
- **THEN** the `ingest` container's environment holds `GOMEMLIMIT` with the default value (TEST-017)

#### Scenario: Ingest memory limit changed on purpose
- **GIVEN** `deploy/.env` sets `VULNFEED_INGEST_GOMEMLIMIT=12GiB`
- **WHEN** the user runs `podman compose -f deploy/compose.yaml run --rm ingest <source>`
- **THEN** the `ingest` container's environment holds `GOMEMLIMIT=12GiB`

#### Scenario: Ingest memory limit turned off
- **GIVEN** `deploy/.env` sets `VULNFEED_INGEST_GOMEMLIMIT=off`
- **WHEN** the user runs `podman compose -f deploy/compose.yaml run --rm ingest <source>`
- **THEN** the `ingest` container's environment holds `GOMEMLIMIT=off` and ingest runs with no soft limit

#### Scenario: No hard limit on ingest
- **WHEN** compose's `ingest` service is inspected
- **THEN** it sets no memory limit, so the container's bound is the machine's memory (`harden-deployment-config` O1)

#### Scenario: Full sync fits the measured machine
- **GIVEN** the default soft limit and the default oval releases, SLES 15 included
- **WHEN** a full `ingest all` runs on the `vulnfeed-test` project
- **THEN** the run exits 0 or 3, and the ingest container's peak anonymous memory is at most the default limit plus 1 GiB, which fits the 8-vCPU, 12 GiB machine NFR-003's figures were measured on beside PostgreSQL (TEST-019)
