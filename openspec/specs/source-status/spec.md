# source-status Specification

## Purpose

Defines the status of every configured source, feed and release: what ingest records about each load, how the reported state is derived from that record and the configuration, and how clients read it through `GET /v1/sources`.

## Requirements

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

### Requirement: Reported state is derived when read
Each item's state SHALL be derived when it is read, never stored: `disabled` when configuration turns it off; otherwise `never-loaded` with no recorded attempt; `unavailable` when the last attempt failed; `stale` when the last success is older than the item's stale threshold; `ok` otherwise. (FR-011, NFR-008, ADR-006)

#### Scenario: Never loaded
- **WHEN** an enabled item has no recorded attempt
- **THEN** its state is `never-loaded`

#### Scenario: Unavailable keeps its data
- **WHEN** an enabled item's last attempt failed after an earlier success
- **THEN** its state is `unavailable` and its last success time is still reported

#### Scenario: Fresh
- **WHEN** an enabled item last succeeded 6 days ago and its stale threshold is 7 days
- **THEN** its state is `ok`

#### Scenario: Stale
- **WHEN** an enabled item last succeeded 8 days ago and its stale threshold is 7 days
- **THEN** its state is `stale`

#### Scenario: Disabled wins
- **WHEN** configuration disables an item that has recorded loads
- **THEN** its state is `disabled` and its recorded times are still reported

### Requirement: Status history is never erased
Ingest SHALL never delete an item's status record, and no item with a recorded attempt SHALL be reported `never-loaded` again. Records of items no longer in the configuration SHALL be kept but not reported. (ADR-006, BR-004, 04-DOMAIN-MODEL.md source status lifecycle)

#### Scenario: Item removed from configuration
- **GIVEN** an item with recorded loads
- **WHEN** configuration no longer lists it
- **THEN** `GET /v1/sources` does not list it and its record still exists

### Requirement: Per-source stale threshold
An item's stale threshold SHALL be its source's own threshold when the source defines one, and the global `stale_after` otherwise. (NFR-008)

#### Scenario: Source override
- **GIVEN** the global `stale_after` is 7 days and source `s` defines 30 days
- **WHEN** an item of `s` last succeeded 8 days ago
- **THEN** its state is `ok`

### Requirement: List sources endpoint
`GET /v1/sources` (`listSources`, tag `meta`) SHALL return 200 with a `SourceList` whose `items` hold one `SourceStatus` per configured item of every known source, in a fixed order, unpaged. Each entry SHALL carry `source`, `feed` and `release` where they apply, `enabled`, `status`, `lastSuccessAt`, `lastAttemptAt`, `lastError` and `upstreamVersion` where known. (FR-011, NFR-008, 04-DOMAIN-MODEL.md SourceStatus)

#### Scenario: No sources known
- **GIVEN** the binary knows no source
- **WHEN** a client calls `GET /v1/sources`
- **THEN** the response is 200 with `items` empty or `null`

#### Scenario: Configured items listed
- **GIVEN** a known source with configured items `a` and `b`, where only `a` was ever loaded
- **WHEN** a client calls `GET /v1/sources`
- **THEN** `items` lists `a` with its state and times, then `b` with state `never-loaded` and no times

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

### Requirement: Sources before the first ingest
Before any ingest has created the status records, `GET /v1/sources` SHALL return 200 with a `SourceList` holding every configured item, each `never-loaded`, or `disabled` where configuration turns it off, with no times, error or version. (FR-011, NFR-008, 04-DOMAIN-MODEL.md source status lifecycle)

#### Scenario: Fresh deployment
- **GIVEN** a database in which no `vulnfeed ingest` has ever run, so the status schema and table do not exist
- **WHEN** a client calls `GET /v1/sources`
- **THEN** the response is 200 with one entry per configured item, in the fixed order, each `never-loaded` or `disabled`
