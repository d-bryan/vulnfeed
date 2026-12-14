# Spec Delta

## MODIFIED Requirements

### Requirement: First run creates the roles
On an empty data volume, the PostgreSQL container SHALL create the database `vulnfeed`, the role `vulnfeed_ingest` with `CONNECT` and `CREATE` on it, and the role `vulnfeed_serve` with `CONNECT`, `default_transaction_read_only = on`, a connection limit of 50 and `statement_timeout = 60s`, so that `serve` can never take the connections `ingest` or an administrator needs. Users with their own PostgreSQL SHALL find the same statements documented. (NFR-004, NFR-005, spike S4 role recipe)

#### Scenario: Roles after first start
- **WHEN** compose starts on an empty volume
- **THEN** both roles exist with those privileges and settings

#### Scenario: Existing volume
- **WHEN** compose starts on a volume that was initialised before
- **THEN** the init script does not run again and the data is kept

#### Scenario: Serve role limits
- **WHEN** compose has started on an empty volume
- **THEN** `pg_roles.rolconnlimit` for `vulnfeed_serve` is 50 and `vulnfeed_ingest` has no limit
- **AND** in a session of `vulnfeed_serve`, `pg_settings` reports `statement_timeout` as 60000 milliseconds

#### Scenario: Ingest connects while serve is at its limit
- **GIVEN** `vulnfeed_serve` holds 50 connections
- **WHEN** `vulnfeed_ingest` connects
- **THEN** the connection succeeds
- **AND** a 51st `vulnfeed_serve` connection is refused with SQLSTATE 53300
