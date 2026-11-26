# ingest-runs Specification

## Purpose

Defines how an ingest run behaves for any source: which items it loads, how one failed item is skipped and flagged without stopping the run, how two runs of a source are kept apart, which upstream library settings it sets, and that ingest is the only writer.

## Requirements

### Requirement: A run loads a source item by item
A source SHALL be loaded as a list of items, each a feed or a family and release. An ingest run SHALL load the selected items that configuration enables, one at a time, in the source's fixed order, and SHALL not load a disabled item. (FR-010, BR-002)

#### Scenario: Every enabled item is loaded
- **GIVEN** a known source with enabled items `a` and `b` and disabled item `c`
- **WHEN** the user runs `vulnfeed ingest <source>`
- **THEN** `a` is loaded, then `b`
- **AND** `c` is not loaded and its status is not changed

#### Scenario: Nothing enabled
- **GIVEN** a known source whose items are all disabled
- **WHEN** the user runs `vulnfeed ingest <source>`
- **THEN** no item is loaded, an INFO line says there was nothing to ingest
- **AND** the process exits with code 0

### Requirement: A failed item is skipped and flagged
When an item fails to fetch or load, the run SHALL log the failure with the source, item and error, record the item as failed with that error, keep the rows the item already had, and continue with the next item. (ADR-006, NFR-006, BR-004, TEST-011)

#### Scenario: One item of three fails
- **GIVEN** a known source with enabled items `a`, `b` and `c`, where `b` fails to load
- **WHEN** the user runs `vulnfeed ingest <source>`
- **THEN** `a` and `c` are loaded and recorded as succeeded
- **AND** `b` is recorded as failed with its error, and an ERROR log line names the source, `b` and the error
- **AND** the rows `b` held before the run are unchanged

### Requirement: One run per source at a time
At most one ingest run SHALL work on a given source at a time. A run that finds the source busy SHALL load nothing, record nothing for it, and report that source as busy. The hold SHALL end when the run ends, however it ends. Runs of different sources SHALL not block each other. (FR-010, TEST-016)

#### Scenario: Second run of the same source
- **GIVEN** an ingest run of source `s` is in progress
- **WHEN** the user runs `vulnfeed ingest s` again
- **THEN** standard error says source `s` is already being ingested
- **AND** the second process exits with code 1 without loading or recording anything

#### Scenario: Hold released when a run is killed
- **GIVEN** an ingest run of source `s` was killed with SIGKILL
- **WHEN** the user runs `vulnfeed ingest s`
- **THEN** the run proceeds

#### Scenario: Different sources run together
- **GIVEN** an ingest run of source `s` is in progress
- **WHEN** the user runs `vulnfeed ingest t` for another source `t`
- **THEN** the run of `t` proceeds

### Requirement: Ingest all
`vulnfeed ingest all` SHALL run every known source in a fixed order, each as its own run under its own one-run-per-source rule, preparing the database once. A source that fails or is busy SHALL not stop the sources after it. (FR-010)

#### Scenario: A busy source does not stop the others
- **GIVEN** known sources `s` and `t`, and an ingest run of `s` in progress
- **WHEN** the user runs `vulnfeed ingest all`
- **THEN** `s` is reported busy and `t` is loaded

#### Scenario: No sources known
- **GIVEN** the binary knows no source
- **WHEN** the user runs `vulnfeed ingest all`
- **THEN** the database is prepared, an INFO line says there was nothing to ingest
- **AND** the process exits with code 0

### Requirement: Upstream library settings are set by ingest only
At the start of an ingest run, before any item loads, `ingest` SHALL set every global setting the embedded upstream libraries read: `batch-size` 25, `threads` the number of CPUs, `wait` 0, `full` false, `without-jvncert` false, `no-details` false, `log-json` true and `http-proxy` from `ingest.http_proxy`. `serve` and `spec` SHALL set none of them. (ADR-001, NFR-007, spike S4 decision D2)

#### Scenario: Settings in place before the first item
- **WHEN** an ingest run loads its first item
- **THEN** every listed setting holds its listed value

#### Scenario: Serve leaves them unset
- **WHEN** `vulnfeed serve` has started
- **THEN** none of the listed settings is set

### Requirement: Only ingest writes
Rows in the vulnfeed schemas SHALL change only while `ingest` runs: preparing the database or loading items. `serve` and `spec` SHALL write nothing, and nothing SHALL write on a timer or when a time threshold passes. (NFR-005, NFR-008)

#### Scenario: A threshold passes with no ingest
- **GIVEN** an item last loaded 8 days ago with a 7-day stale threshold
- **WHEN** a client calls `GET /v1/sources` (`listSources`)
- **THEN** the item is reported `stale`
- **AND** no row in any vulnfeed schema changed

### Requirement: Recorded errors carry no secrets
The error recorded for a failed item, and every log line about it, SHALL contain no database password and no credentials from `ingest.http_proxy`. (NFR-007)

#### Scenario: Proxy credentials in a failure
- **GIVEN** `ingest.http_proxy` is `http://user:secret@proxy:3128` and an item fails while fetching
- **WHEN** the failure is recorded and logged
- **THEN** neither the recorded error nor the log line contains `secret`

### Requirement: Source upstream settings are set by ingest only
At the start of an ingest run, before any item of a source loads, `ingest` SHALL set the global settings that source supplies for its own upstream library, such as the revision the upstream records with its data, once per run. `serve` and `spec` SHALL set none of them. (ADR-001, spike S1 decision D2)

#### Scenario: CVE revision in place before the first item
- **WHEN** an ingest run of `cve` loads its first item
- **THEN** go-cve-dictionary's revision setting holds the pinned module version

#### Scenario: CPE revision in place before the first item
- **WHEN** an ingest run of `cpe` loads its first item
- **THEN** go-cpe-dictionary's revision setting holds the pinned module version

#### Scenario: OVAL revision in place before the first item
- **WHEN** an ingest run of `oval` loads its first item
- **THEN** goval-dictionary's revision setting holds the pinned module version

#### Scenario: Serve leaves them unset
- **WHEN** `vulnfeed serve` has started
- **THEN** no source's upstream settings are set

#### Scenario: Spec leaves them unset
- **WHEN** `vulnfeed spec` has run
- **THEN** no source's upstream settings are set
