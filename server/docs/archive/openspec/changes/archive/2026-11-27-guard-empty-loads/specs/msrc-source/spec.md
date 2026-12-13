## ADDED Requirements

### Requirement: An empty MSRC file fails the load
An MSRC load in which the vulnerability file or the supersedence file yields no record to store SHALL fail as a whole, keep the earlier MSRC rows and recorded commit, and be recorded `unavailable` with an error naming the file. This is new behaviour: an empty array would otherwise replace the source with nothing (following the owner's 2026-11-26 decision that empty loads fail). (BR-004, ADR-006, NFR-006)

#### Scenario: Empty vulnerability file
- **GIVEN** MSRC data loaded from commit A
- **WHEN** a load from commit B fetches a vulnerability file holding an empty array
- **THEN** the MSRC rows are those of commit A
- **AND** the item is recorded `unavailable` with an error naming the vulnerability file (TEST-011, MSRC case)

#### Scenario: Empty supersedence file
- **GIVEN** MSRC data loaded from commit A
- **WHEN** a load from commit B fetches a supersedence file in which no entry has a successor
- **THEN** the MSRC rows are those of commit A
- **AND** the item is recorded `unavailable` with an error naming the supersedence file
