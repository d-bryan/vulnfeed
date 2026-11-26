## MODIFIED Requirements

### Requirement: Ingest records each item's outcome
After each item it loads, ingest SHALL record the attempt time and either the success time with the upstream version that loaded it, clearing any earlier error, or the error. The upstream version SHALL be the data revision the load reports, for a source that fetches data at a moving ref, and the library version otherwise. A failure SHALL keep the earlier success time and upstream version, for every source. (FR-011, ADR-006, `add-msrc-module` O6, `harden-ingest-runs` O2)

#### Scenario: Success after a failure
- **GIVEN** an item whose last attempt failed with an error
- **WHEN** ingest loads it successfully
- **THEN** its last attempt and last success times are the time of this load, and no error is recorded

#### Scenario: Failure after a success
- **GIVEN** an item last loaded successfully at time T
- **WHEN** ingest fails to load it
- **THEN** its error is recorded, its last attempt time is updated, and its last success time is still T

#### Scenario: Library version
- **GIVEN** a source that reports no data revision, such as `cve`
- **WHEN** ingest loads one of its items successfully
- **THEN** the recorded upstream version is the pinned library version

#### Scenario: Data revision
- **GIVEN** a source that reports the data revision it loaded, such as `msrc`
- **WHEN** ingest loads its item successfully from commit A
- **THEN** the recorded upstream version is A

#### Scenario: Revision on failure
- **GIVEN** a source that reports data revisions, whose last success recorded revision A
- **WHEN** ingest fails to load its item
- **THEN** the recorded upstream version is still A

#### Scenario: Library version on failure
- **GIVEN** an item of a source that reports no data revision, such as `cve`, last loaded successfully by library version v1
- **WHEN** a binary built with library version v2 fails to load it
- **THEN** the recorded upstream version is still v1

#### Scenario: First load fails
- **GIVEN** an item with no recorded attempt
- **WHEN** ingest fails to load it
- **THEN** its error and attempt time are recorded, and it has no recorded upstream version
- **AND** `GET /v1/sources` (`listSources`) answers 200 with that item's `upstreamVersion` absent

## ADDED Requirements

### Requirement: Recorded errors name no database location
The error recorded for a failed item, which `GET /v1/sources` returns as `lastError` without authentication, SHALL name neither the host, port or database nor the role of the ingest connection, in any form a connection string or connection error carries them. The rest of the error SHALL be kept. This is new behaviour. (FR-011, NFR-005, ADR-008, `harden-ingest-runs` O1)

#### Scenario: Connection string in a failure
- **GIVEN** the ingest connection string `postgres://vulnfeed_ingest:pw@db.internal:5432/vulnfeed`, and an item whose load fails with an error that quotes its source connection string `postgres://vulnfeed_ingest:pw@db.internal:5432/vulnfeed?search_path=cve`
- **WHEN** a client calls `GET /v1/sources` (`listSources`)
- **THEN** the response is 200 and that item's `lastError` contains none of `db.internal`, `5432`, `vulnfeed_ingest` or `/vulnfeed`
- **AND** it still contains the rest of the error

#### Scenario: Connection error in a failure
- **GIVEN** an item whose load fails because the database refused or could not resolve its connection, with an error that names the role, database, address and host name
- **WHEN** the failure is recorded
- **THEN** the recorded error names none of them
- **AND** the ERROR log line for the failure still names the host
