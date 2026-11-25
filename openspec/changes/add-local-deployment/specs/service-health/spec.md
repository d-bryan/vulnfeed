# Spec Delta

## ADDED Requirements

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
