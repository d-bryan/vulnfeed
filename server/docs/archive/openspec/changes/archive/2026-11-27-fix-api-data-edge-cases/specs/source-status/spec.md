## ADDED Requirements

### Requirement: Sources before the first ingest
Before any ingest has created the status records, `GET /v1/sources` SHALL return 200 with a `SourceList` holding every configured item, each `never-loaded`, or `disabled` where configuration turns it off, with no times, error or version. (FR-011, NFR-008, 04-DOMAIN-MODEL.md source status lifecycle)

#### Scenario: Fresh deployment
- **GIVEN** a database in which no `vulnfeed ingest` has ever run, so the status schema and table do not exist
- **WHEN** a client calls `GET /v1/sources`
- **THEN** the response is 200 with one entry per configured item, in the fixed order, each `never-loaded` or `disabled`

## MODIFIED Requirements

### Requirement: Status needs the database
When the status records cannot be read, for any reason other than their not existing yet, `GET /v1/sources` SHALL return 503 problem+json without naming hosts, roles or passwords, and `serve` SHALL log the cause. (FR-011, NFR-005)

#### Scenario: Database unreachable
- **GIVEN** `serve` is running and PostgreSQL is stopped
- **WHEN** a client calls `GET /v1/sources`
- **THEN** the response is 503 with content type `application/problem+json`

#### Scenario: Read refused
- **GIVEN** the status table exists and `serve`'s role may not read it
- **WHEN** a client calls `GET /v1/sources`
- **THEN** the response is 503 problem+json naming no host, role or password
- **AND** `serve` logs an error line with the cause
