# Spec Delta

## ADDED Requirements

### Requirement: CPE feed switches
The settings `sources.cpe.nvd`, `sources.cpe.vuls` and `sources.cpe.jvn` SHALL each enable or disable one CPE feed. `nvd` and `vuls` SHALL default to true and `jvn` to false. A value that is not a boolean SHALL be rejected at startup with an error naming the setting. (BR-002, FR-006, 06-ARCHITECTURE.md Configuration)

#### Scenario: Defaults
- **WHEN** no `sources.cpe` setting is given
- **THEN** `nvd` and `vuls` are enabled and `jvn` is disabled

#### Scenario: Environment override
- **WHEN** `VULNFEED_SOURCES_CPE_JVN=true` is set
- **THEN** `sources.cpe.jvn` resolves to true

#### Scenario: Invalid switch
- **WHEN** `sources.cpe.vuls` is `maybe`, in the config file or the environment
- **THEN** startup fails with an error naming `sources.cpe.vuls`
- **AND** the process exits with code 2

### Requirement: CPE stale threshold setting
The setting `sources.cpe.stale_after` SHALL hold the CPE source's own stale threshold as a duration, with no default: when it is not given, CPE items use the global `stale_after`. A given value SHALL be rejected at startup unless it parses as a duration greater than zero. Its environment variable is `VULNFEED_SOURCES_CPE_STALE_AFTER`. (NFR-008, Q-001 answered in `add-ingest-framework` design D5)

#### Scenario: Not given
- **GIVEN** the global `stale_after` is `168h` and `sources.cpe.stale_after` is not given
- **WHEN** a CPE feed last succeeded 8 days ago
- **THEN** `GET /v1/sources` reports it `stale`

#### Scenario: Given
- **GIVEN** `sources.cpe.stale_after` is `720h`
- **WHEN** a CPE feed last succeeded 8 days ago
- **THEN** `GET /v1/sources` reports it `ok`

#### Scenario: Invalid duration
- **WHEN** `sources.cpe.stale_after` is `0s`
- **THEN** startup fails with an error naming `sources.cpe.stale_after`
- **AND** the process exits with code 2
