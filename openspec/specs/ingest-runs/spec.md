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
`vulnfeed ingest all` SHALL run every known source in a fixed order, each as its own run under its own one-run-per-source rule, preparing the database once. A source that fails, is busy, has no configured item, or whose run stops with an error of its own SHALL not stop the sources after it. (FR-010, NFR-006)

#### Scenario: A busy source does not stop the others
- **GIVEN** known sources `s` and `t`, and an ingest run of `s` in progress
- **WHEN** the user runs `vulnfeed ingest all`
- **THEN** `s` is reported busy and `t` is loaded

#### Scenario: No sources known
- **GIVEN** the binary knows no source
- **WHEN** the user runs `vulnfeed ingest all`
- **THEN** the database is prepared, an INFO line says there was nothing to ingest
- **AND** the process exits with code 0

#### Scenario: A source with no configured item does not stop the others
- **GIVEN** `oval` with every release list empty
- **WHEN** the user runs `vulnfeed ingest all`
- **THEN** an INFO line says `oval` had nothing to ingest, and `cve`, `cpe` and `msrc` run
- **AND** the exit code depends only on those three sources

#### Scenario: A source whose run stops does not stop the others
- **GIVEN** known sources `s` and `t`, where the run of `s` stops with an error of its own after some of its items loaded
- **WHEN** the user runs `vulnfeed ingest all`
- **THEN** an ERROR log line names `s` and the error
- **AND** `t` is loaded
- **AND** the process exits with code 3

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

### Requirement: A source with no configured item has nothing to ingest
A source with no configured item at all, run with no selection flag, SHALL have nothing to ingest: an INFO line SHALL say so and the run SHALL go on as for a source whose items are all disabled, whether the source is named on its own or runs as part of `all`. A selection flag given for such a source SHALL stay a usage error. (FR-010, BR-003, ADR-007)

#### Scenario: Source with no configured item
- **GIVEN** `oval` with every release list empty, so it has no item
- **WHEN** the user runs `vulnfeed ingest oval`
- **THEN** no item is loaded, an INFO line names `oval` and says there was nothing to ingest
- **AND** the process exits with code 0

#### Scenario: Selection flag for a source with no configured item
- **GIVEN** `oval` with every release list empty
- **WHEN** the user runs `vulnfeed ingest oval --family debian`
- **THEN** standard error says source `oval` has no configured item
- **AND** the process exits with code 2

### Requirement: A panic while loading is an item failure
A panic while an item loads, on the goroutine that runs the load, SHALL be handled as that item's failure under the skip-and-flag rule. The recorded error SHALL say that the load panicked, and the ERROR log line SHALL also carry the stack trace. (ADR-006, NFR-006, NFR-007, TEST-011)

#### Scenario: An item panics
- **GIVEN** a known source with enabled items `a`, `b` and `c`, where loading `b` panics before it writes
- **WHEN** the user runs `vulnfeed ingest <source>`
- **THEN** `a` and `c` are loaded and recorded as succeeded
- **AND** `b` is recorded as failed with an error saying the load panicked, and its rows are unchanged
- **AND** an ERROR log line names the source, `b`, the panic and its stack trace
- **AND** the process exits with code 3

### Requirement: An unrecorded outcome fails the item
When an item's outcome cannot be recorded but the run still holds its source, the item SHALL count as failed, an ERROR log line SHALL name the source, the item and the write error, and the run SHALL continue with the next item. (ADR-006, NFR-006)

#### Scenario: An outcome cannot be recorded
- **GIVEN** a known source with enabled items `a`, `b` and `c`, where `b` loads but its outcome cannot be written, and the run still holds the source
- **WHEN** the user runs `vulnfeed ingest <source>`
- **THEN** an ERROR log line names the source, `b` and the write error
- **AND** `c` is loaded and recorded as succeeded
- **AND** the process exits with code 3

### Requirement: The hold outlasts an idle session
A run's hold on its source SHALL not end because the run's database session sits idle while an item loads, whatever idle-session timeout the database or role sets. (FR-010, TEST-016)

#### Scenario: Hold survives an idle-session timeout
- **GIVEN** the ingest role's `idle_session_timeout` is 1 second, and an item of source `s` takes longer than that to load
- **WHEN** a second run of `s` starts while that item loads
- **THEN** the second run reports `s` busy
- **AND** the first run records the item's outcome

### Requirement: A lost hold stops the source
A run that loses its hold on its source, or its database session, SHALL load no further item of that source. Its source SHALL then count as stopped by an error. (FR-010, ADR-006)

#### Scenario: Hold lost
- **GIVEN** a run of source `s` with items `a` and `b`, whose database session ends while `a` loads
- **WHEN** `a` finishes
- **THEN** `b` is not loaded
- **AND** an ERROR log line names `s` and says its run stopped

### Requirement: A stopped source counts against the exit code
A source whose run stops with an error of its own (it cannot connect, cannot take or loses its hold, or cannot record outcomes) SHALL be logged at ERROR with the source's name and the error, and SHALL count against the exit code like a failed item: 3 when any item of the run loaded, otherwise 1. This applies to a single source and to `all`. (FR-010, NFR-006, Q-002 answered)

#### Scenario: Only a stopped source
- **GIVEN** a known source `s` whose run stops with an error of its own before any item loads
- **WHEN** the user runs `vulnfeed ingest s`
- **THEN** an ERROR log line names `s` and the error
- **AND** the process exits with code 1
