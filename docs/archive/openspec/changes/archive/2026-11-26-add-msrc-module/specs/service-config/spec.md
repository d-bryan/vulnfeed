## ADDED Requirements

### Requirement: MSRC source switch
The setting `sources.msrc.enabled` SHALL enable or disable the MSRC source, default true. A value that is not a boolean SHALL be rejected at startup with an error naming the setting. Its environment variable is `VULNFEED_SOURCES_MSRC_ENABLED`. (BR-002, FR-009, 06-ARCHITECTURE.md Configuration)

#### Scenario: Default
- **WHEN** `sources.msrc.enabled` is not given
- **THEN** it resolves to true

#### Scenario: Environment override
- **WHEN** `VULNFEED_SOURCES_MSRC_ENABLED=false` is set
- **THEN** `sources.msrc.enabled` resolves to false

#### Scenario: Invalid switch
- **WHEN** `sources.msrc.enabled` is `maybe`
- **THEN** startup fails with an error naming `sources.msrc.enabled`
- **AND** the process exits with code 2

### Requirement: MSRC data ref setting
The setting `sources.msrc.ref` SHALL name the windows-vuln-feed branch, tag or commit SHA that MSRC data is fetched from, default `main`. A value that is empty, longer than 100 characters, starts with `-` or `/`, contains `..`, or holds a character other than a letter, digit, `.`, `_`, `-` or `/` SHALL be rejected at startup with an error naming the setting. Its environment variable is `VULNFEED_SOURCES_MSRC_REF`. This is new behaviour. (FR-009, CON-003, owner decision O1)

#### Scenario: Default
- **WHEN** `sources.msrc.ref` is not given
- **THEN** it resolves to `main`

#### Scenario: Commit pin
- **WHEN** `VULNFEED_SOURCES_MSRC_REF=eaf98924d2a791efbf172a16fdf88bf20919e413` is set
- **THEN** `sources.msrc.ref` resolves to that SHA

#### Scenario: Invalid ref
- **WHEN** `sources.msrc.ref` is `../main` or `main?x=1`
- **THEN** startup fails with an error naming `sources.msrc.ref`
- **AND** the process exits with code 2

### Requirement: MSRC stale threshold setting
The setting `sources.msrc.stale_after` SHALL hold the MSRC source's own stale threshold as a duration, with no default: when it is not given, the MSRC item uses the global `stale_after`. A given value SHALL be rejected at startup unless it parses as a duration greater than zero. Its environment variable is `VULNFEED_SOURCES_MSRC_STALE_AFTER`. (NFR-008, Q-001 answered in `add-ingest-framework` design D5)

#### Scenario: Not given
- **GIVEN** the global `stale_after` is `168h` and `sources.msrc.stale_after` is not given
- **WHEN** the MSRC item last succeeded 8 days ago
- **THEN** `GET /v1/sources` reports it `stale`

#### Scenario: Given
- **GIVEN** `sources.msrc.stale_after` is `48h`
- **WHEN** the MSRC item last succeeded 3 days ago
- **THEN** `GET /v1/sources` reports it `stale`

#### Scenario: Invalid duration
- **WHEN** `sources.msrc.stale_after` is `0s`
- **THEN** startup fails with an error naming `sources.msrc.stale_after`
- **AND** the process exits with code 2
