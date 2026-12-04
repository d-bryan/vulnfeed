## ADDED Requirements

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
