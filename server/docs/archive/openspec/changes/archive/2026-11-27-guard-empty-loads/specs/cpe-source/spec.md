## MODIFIED Requirements

### Requirement: A CPE feed load replaces that feed's data
Loading a CPE feed SHALL replace all of that feed's CPEs with the feed's current content, when that content holds at least one CPE, and leave the other feeds' CPEs unchanged. A feed that fails to fetch or load, or whose new CPEs are not committed, SHALL keep its earlier CPEs and be recorded `unavailable`, and the run SHALL continue with the next feed. (FR-010, ADR-006, BR-004, NFR-006)

#### Scenario: Reload
- **GIVEN** `vuls` was loaded before
- **WHEN** `vulnfeed ingest cpe --feed vuls` succeeds
- **THEN** the `vuls` CPEs match the feed's current content
- **AND** the `nvd` CPEs are unchanged

#### Scenario: Unreachable feed
- **GIVEN** `nvd` was loaded before and its download now fails
- **WHEN** the user runs `vulnfeed ingest cpe`
- **THEN** the `nvd` CPEs are unchanged and its status is `unavailable` with the error
- **AND** `vuls` loads
- **AND** the process exits with code 3 (TEST-011, CPE case)

#### Scenario: Insert fails part way
- **GIVEN** `vuls` was loaded before
- **WHEN** a reload of `vuls` fails after some of its new CPEs were written
- **THEN** the `vuls` CPEs are those of the earlier load
- **AND** its status is `unavailable` with the error

#### Scenario: New CPEs not committed
- **GIVEN** `vuls` was loaded before
- **WHEN** a reload of `vuls` reports success but its new CPEs did not replace the earlier ones
- **THEN** the load is recorded `unavailable` with an error saying the new CPEs were not committed
- **AND** the `vuls` CPEs are those of the earlier load

## ADDED Requirements

### Requirement: An empty CPE fetch fails before writing
A CPE feed load whose fetch yields no CPE SHALL fail before anything is written, keep the feed's earlier CPEs, and be recorded `unavailable` with an error saying no CPEs were fetched. This is new behaviour: upstream deletes the feed's CPEs and inserts none (owner decision 2026-11-26, following `add-oval-module` D6). (BR-004, ADR-006, NFR-006)

#### Scenario: Empty fetch over earlier CPEs
- **GIVEN** `nvd` was loaded before
- **WHEN** a reload of `nvd` fetches no CPE
- **THEN** the `nvd` CPEs are unchanged
- **AND** its status is `unavailable` with an error saying no CPEs were fetched
- **AND** `vuls` loads and the process exits with code 3 (TEST-011, CPE case)

#### Scenario: First load with an empty fetch
- **GIVEN** `vuls` has never loaded
- **WHEN** a load of `vuls` fetches no CPE
- **THEN** its status is `unavailable` with an error saying no CPEs were fetched

### Requirement: A short CPE insert is reported
A CPE feed load whose new CPEs were committed SHALL be recorded `unavailable` with an error giving the number inserted and the number fetched when, for `nvd` or `vuls`, it stored fewer CPEs than its fetch yielded, or, for any feed, it stored none. The error SHALL NOT say the earlier CPEs were kept. The CPE operations SHALL answer from the stored CPEs on the next request. This is new behaviour. (FR-011, ADR-006, NFR-006)

#### Scenario: CPEs dropped by the insert
- **GIVEN** a `vuls` fetch that yields 3 CPEs
- **WHEN** the insert stores 2 of them and commits
- **THEN** the load is recorded `unavailable` with an error saying 2 of 3 CPEs were inserted

#### Scenario: Every CPE dropped
- **GIVEN** a `jvn` fetch that yields 2 CPEs
- **WHEN** the insert stores none of them and commits
- **THEN** the load is recorded `unavailable` with an error saying 0 of 2 CPEs were inserted
- **AND** the error does not say the earlier CPEs are still in place

#### Scenario: Complete insert
- **GIVEN** an `nvd` fetch that yields current and deprecated CPEs
- **WHEN** the insert stores every one of them
- **THEN** the load succeeds
