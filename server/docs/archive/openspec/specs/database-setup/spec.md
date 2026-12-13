# database-setup Specification

## Purpose

Defines how `vulnfeed` uses PostgreSQL: the read-only role for `serve` and the migrating role for `ingest`, one schema per source selected by `search_path`, and the idempotent preparation that makes every schema `ingest` creates readable by `serve` without an admin step.

## Requirements

### Requirement: Serve uses a read-only connection
`serve` SHALL connect to PostgreSQL only through the serve connection, as the serve role, and every write attempted through it SHALL be refused by the database. (NFR-005, ADR-002, TEST-004)

#### Scenario: Write through the serve connection
- **GIVEN** the roles were created by the documented admin step and `ingest` has prepared the database
- **WHEN** a statement that writes, such as `CREATE TABLE` or `INSERT`, runs on the serve connection
- **THEN** PostgreSQL refuses it and nothing changes

### Requirement: One schema per source
Each source SHALL reach PostgreSQL with its own schema as the only entry of `search_path`: `cve`, `cpe`, `oval` or `msrc`. Tables an upstream library creates through that connection SHALL land in that schema only. (CON-002, ADR-002, TEST-001)

#### Scenario: Tables land in the source's schema
- **WHEN** a table is created without a schema name through the connection for source `cpe`
- **THEN** it exists in schema `cpe` and in no other schema

#### Scenario: Source connection string
- **WHEN** the connection for source `oval` is derived from the ingest connection string
- **THEN** it carries `search_path=oval` and keeps every other parameter of the original

### Requirement: Ingest prepares the database before loading a source
Before `ingest` loads any source, it SHALL prepare the database as the ingest role: create the schemas `cve`, `cpe`, `oval`, `msrc` and the status schema `meta` if missing, create the status table in `meta` if missing, and grant the serve role read access. Preparation SHALL be idempotent and SHALL create nothing in `public`. (ADR-002, CON-002, FR-011, spike S1 consequence 1)

#### Scenario: First preparation
- **WHEN** preparation runs on a database where only the roles exist
- **THEN** the five schemas exist, owned by the ingest role
- **AND** the status table exists in `meta` and the serve role can select from it
- **AND** `public` holds no table

#### Scenario: Repeated preparation
- **WHEN** preparation runs a second time
- **THEN** it succeeds and changes nothing, and status records already in the table are kept

#### Scenario: Database unreachable
- **WHEN** preparation cannot connect to PostgreSQL
- **THEN** the error names the database host and the ingest role, without the password
- **AND** no source is loaded

### Requirement: Serve can read everything ingest creates
After preparation, the serve role SHALL be able to read every schema and table the ingest role creates later, with no further grant and no admin step. Tables that existed before preparation in those schemas SHALL be readable too. (NFR-005, spike S4 new fact 1)

#### Scenario: Table created after preparation
- **GIVEN** preparation has run
- **WHEN** the ingest role creates a table in schema `cve` and inserts a row
- **THEN** the serve role can select that row

#### Scenario: Table created before preparation
- **GIVEN** the ingest role created a table in schema `cve` before preparation ran
- **WHEN** preparation runs
- **THEN** the serve role can select from that table

### Requirement: Passwords never appear in logs or errors
Connection strings SHALL be logged and reported with any password removed. (NFR-007)

#### Scenario: Unreachable database in an error
- **WHEN** a connection string containing a password fails to connect
- **THEN** the logged error contains the host, port, database and role, and not the password

### Requirement: Concurrent preparations are serialized
Preparations started by concurrent `ingest` processes SHALL run one after another, so that each succeeds, on a fresh database and on a prepared one alike. (FR-010, FR-011, ADR-002)

#### Scenario: Concurrent preparations on a fresh database
- **GIVEN** a database where only the roles exist
- **WHEN** several preparations start at the same moment, as from `vulnfeed ingest cve` and `vulnfeed ingest oval` started together
- **THEN** every one of them succeeds

#### Scenario: Concurrent preparations on a prepared database
- **GIVEN** a database that is already prepared
- **WHEN** several preparations start at the same moment
- **THEN** every one of them succeeds and status records already in the table are kept
