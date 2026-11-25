# service-health Specification

## Purpose

Lets a user, a container runtime or a script check that the `vulnfeed serve` process is alive. Readiness, which also checks the database and schema versions, is added to this capability later.

## Requirements

### Requirement: Liveness endpoint
`serve` SHALL answer `GET /healthz` (`operationId: health`, tag `meta`) with 200 and the JSON body `{"status":"ok"}` while the process runs, without touching any database or upstream host. (FR-013, 06-ARCHITECTURE.md API surface)

#### Scenario: Process is up
- **WHEN** a client calls `GET /healthz` on a running `serve`
- **THEN** the response is 200 with `Content-Type: application/json`
- **AND** the body is `{"status":"ok"}`

#### Scenario: No database needed
- **WHEN** `serve` runs with no database reachable
- **THEN** `GET /healthz` still returns 200

### Requirement: Health response schema
The 200 response of `health` SHALL be described by a named schema, `HealthStatus`, with one required string property `status` whose only value is `ok`. (FR-013, ADR-003)

#### Scenario: Schema in the spec
- **WHEN** the spec is generated
- **THEN** `GET /healthz` 200 references `HealthStatus`
- **AND** `HealthStatus.status` is a required string with `enum: [ok]`

### Requirement: Health rejects other methods
`/healthz` SHALL accept only `GET`. Other methods SHALL get 405 problem+json. (FR-013)

#### Scenario: POST to health
- **WHEN** a client sends `POST /healthz`
- **THEN** the response is 405 with `Content-Type: application/problem+json`

### Requirement: Readiness endpoint
`serve` SHALL answer `GET /readyz` (`operationId: ready`, tag `meta`) with 200 and the JSON body `{"status":"ready"}` when the serve connection gets an answer from PostgreSQL within 2 seconds, and with 503 problem+json saying the database is unreachable otherwise. The schema-version check of FR-013 is not part of this requirement. (FR-013, 06-ARCHITECTURE.md API surface)

#### Scenario: Database reachable
- **WHEN** a client calls `GET /readyz` and PostgreSQL answers on the serve connection
- **THEN** the response is 200 with the body `{"status":"ready"}`

#### Scenario: Database down
- **WHEN** a client calls `GET /readyz` and PostgreSQL does not answer within 2 seconds
- **THEN** the response is 503 with `Content-Type: application/problem+json`
- **AND** the body's `detail` says the database is unreachable, without host names or passwords

#### Scenario: Serve starts before the database
- **WHEN** `serve` starts while PostgreSQL is still down
- **THEN** `serve` keeps running, `/healthz` returns 200 and `/readyz` returns 503 until PostgreSQL answers

### Requirement: Readiness response schema
The 200 response of `ready` SHALL be described by a named schema, `ReadyStatus`, with one required string property `status` whose only value is `ready`. Its error responses SHALL reference the shared problem schema. (FR-013, ADR-003)

#### Scenario: Schema in the spec
- **WHEN** the spec is generated
- **THEN** `GET /readyz` 200 references `ReadyStatus`
- **AND** `ReadyStatus.status` is a required string with `enum: [ready]`
- **AND** the operation documents a 503 response referencing `ErrorModel`
