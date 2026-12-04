# Spec Delta

## MODIFIED Requirements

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
