## MODIFIED Requirements

### Requirement: Ingest records each item's outcome
After each item it loads, ingest SHALL record for that item: the time of the attempt, the upstream version that loaded it, and either the time of the success (clearing any earlier error) or the error. The upstream version SHALL be the data revision the load reports, for a source that fetches data at a moving ref, and the upstream library version otherwise. A failure SHALL keep the earlier success time. (FR-011, ADR-006, `add-msrc-module` owner decision O6)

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
