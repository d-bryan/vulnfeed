## ADDED Requirements

### Requirement: An OVAL load keeps one form of the data at a time
A SUSE release load SHALL stop holding a feed file's raw content once that file is parsed, and every OVAL release load SHALL stop holding a root once it is stored, so a release's peak memory is not the sum of the raw file, the parsed file and every root. What a load stores, and the order in which it stores the roots, SHALL not change. This is new behaviour. (NFR-003, ADR-006)

#### Scenario: Raw SUSE file released after parsing
- **GIVEN** the fetched files of `suse-enterprise-server/15`
- **WHEN** the SUSE build turns them into roots
- **THEN** none of the fetched files still holds its raw content
- **AND** the roots are the same as before this change: 15 and 15.1 to 15.7, in release order, with the same definitions (TEST-009)

#### Scenario: Stored roots released during the load
- **GIVEN** a SUSE release that builds several roots
- **WHEN** the load stores them one by one
- **THEN** each root is stored whole, and once stored the load no longer holds it while the next root is stored

#### Scenario: A failed insert keeps the earlier service packs' outcome
- **GIVEN** a loaded `suse-enterprise-server/15`
- **WHEN** a reload stores service packs 15 to 15.3 and then fails on 15.4
- **THEN** 15 to 15.3 hold the new definitions and 15.4 to 15.7 the earlier ones, as without this change
- **AND** the item's status is `unavailable` with the error (TEST-011)

#### Scenario: SLES 15 peak memory
- **WHEN** a standalone `vulnfeed ingest oval --family suse-enterprise-server --release 15` runs on the `vulnfeed-test` project
- **THEN** its peak anonymous memory is recorded beside the figure before this change, and is not higher (TEST-019)
