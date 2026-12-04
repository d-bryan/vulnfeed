# Spec Delta

## ADDED Requirements

### Requirement: Database connection settings
The settings `database.ingest_dsn` and `database.serve_dsn` SHALL hold the PostgreSQL connection string (URL or keyword form) each command uses, with defaults `postgres://vulnfeed_ingest@127.0.0.1:5432/vulnfeed` and `postgres://vulnfeed_serve@127.0.0.1:5432/vulnfeed`. A value that does not parse, or that sets `search_path` itself, SHALL be rejected at startup. (ADR-002, NFR-005)

#### Scenario: Environment names
- **WHEN** the settings are `database.ingest_dsn` and `database.serve_dsn`
- **THEN** their environment variables are `VULNFEED_DATABASE_INGEST_DSN` and `VULNFEED_DATABASE_SERVE_DSN`

#### Scenario: Defaults
- **WHEN** neither setting is given
- **THEN** `serve` connects as `vulnfeed_serve` and `ingest` as `vulnfeed_ingest`, both to database `vulnfeed` on `127.0.0.1:5432`

#### Scenario: Invalid connection string
- **WHEN** `database.serve_dsn` is `postgres://[bad`
- **THEN** startup fails with an error naming `database.serve_dsn` and without any password
- **AND** the process exits with code 2

#### Scenario: search_path is set by vulnfeed only
- **WHEN** `database.ingest_dsn` contains `search_path=public`
- **THEN** startup fails with an error naming `database.ingest_dsn` and `search_path`

### Requirement: Serve role setting
The setting `database.serve_role` SHALL name the role that `ingest` grants read access to, default `vulnfeed_serve`, and SHALL be rejected unless it is a lower-case PostgreSQL identifier (`[a-z_][a-z0-9_]*`, at most 63 characters). (ADR-002, NFR-005)

#### Scenario: Invalid role name
- **WHEN** `database.serve_role` is `serve; drop`
- **THEN** startup fails with an error naming `database.serve_role`
- **AND** the process exits with code 2
