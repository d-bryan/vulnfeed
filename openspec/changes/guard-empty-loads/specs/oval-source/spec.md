## MODIFIED Requirements

### Requirement: An OVAL load that stores nothing fails
A release load that would store no definition for its configured release, or definitions that name no affected package, SHALL fail before any write with an error naming the family and release, and SHALL keep that release's earlier definitions. This is new behaviour: upstream skips an unknown Debian, Ubuntu, Oracle or Amazon release without error, and builds Ubuntu definitions without packages from phrases it does not know. (BR-004, ADR-006)

#### Scenario: Release the feed does not hold
- **GIVEN** `sources.oval.oracle` lists `8.9`, which the Oracle feed does not split out
- **WHEN** the user runs `vulnfeed ingest oval --family oracle --release 8.9`
- **THEN** the item is recorded `unavailable` with an error saying no definitions were loaded for `oracle` `8.9`
- **AND** the process exits with code 1

#### Scenario: Definitions without packages
- **GIVEN** a loaded `ubuntu/24.04`
- **WHEN** a reload's feed phrases every package status in a way the converter does not recognise
- **THEN** the item is recorded `unavailable` with an error saying no affected packages were loaded for `ubuntu` `24.04`
- **AND** the `ubuntu/24.04` definitions are those of the earlier load (TEST-011, OVAL case)

#### Scenario: Some definitions without packages
- **GIVEN** a `debian/12` feed in which one definition names no package and the others do
- **WHEN** the release loads
- **THEN** the load succeeds and stores every definition

## ADDED Requirements

### Requirement: Unrecognised Ubuntu phrases are counted
An Ubuntu criterion whose phrase matches neither Canonical's current nor its older phrasing SHALL give no package. A release load SHALL log one warning per feed file giving the number of such criteria and at most three example phrases, instead of one warning per criterion. This is new behaviour. (FR-007, NFR-006)

#### Scenario: Unknown phrase
- **GIVEN** an Ubuntu 24.04 feed file in which two criteria use a phrase the converter does not recognise and the others use known phrases
- **WHEN** the release loads
- **THEN** those two criteria give no package and the others give their packages
- **AND** the log holds one warning for the file with a count of 2 and the unknown phrase as an example (TEST-009)
