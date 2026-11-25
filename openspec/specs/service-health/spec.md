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
