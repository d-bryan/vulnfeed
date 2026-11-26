## ADDED Requirements

### Requirement: OVAL release lists
`sources.oval` SHALL hold one release list per family: `debian`, `ubuntu`, `alpine`, `redhat`, `oracle`, `amazon`, `fedora`, and under `suse`, `suse-enterprise-server` and `opensuse-leap`, defaulting to the matrix in 06-ARCHITECTURE.md. Each release SHALL be a number or two dot-separated numbers, listed once; anything else, or an unknown family, SHALL be rejected at startup naming the setting. (CON-005, ADR-007, BR-003)

#### Scenario: Defaults
- **WHEN** no `sources.oval` setting is given
- **THEN** the lists resolve to debian `13`, `12`; ubuntu `24.04`, `22.04`; alpine `3.24`, `3.23`; redhat `9`, `8`; oracle `10`, `9`; amazon `2023`, `2`; fedora `45`, `44`; suse-enterprise-server `15`, `12`; opensuse-leap `16.0`, `15.6`

#### Scenario: Family turned off in the file
- **WHEN** the config file sets `sources.oval.fedora: []`
- **THEN** the fedora list is empty and the other lists keep their defaults

#### Scenario: Environment override
- **WHEN** `VULNFEED_SOURCES_OVAL_UBUNTU=24.04` is set
- **THEN** the ubuntu list is `24.04` alone

#### Scenario: SUSE list from the environment
- **WHEN** `VULNFEED_SOURCES_OVAL_SUSE_SUSE_ENTERPRISE_SERVER=15` is set
- **THEN** the suse-enterprise-server list is `15` alone

#### Scenario: Invalid release
- **WHEN** `sources.oval.debian` lists `bookworm` or `../12`
- **THEN** startup fails with an error naming `sources.oval.debian`
- **AND** the process exits with code 2

#### Scenario: Repeated release
- **WHEN** `sources.oval.alpine` lists `3.24` twice
- **THEN** startup fails with an error naming `sources.oval.alpine`
- **AND** the process exits with code 2

#### Scenario: Unknown family
- **WHEN** the config file sets `sources.oval.gentoo: ["1"]`
- **THEN** startup fails with an error naming the unknown setting
- **AND** the process exits with code 2

### Requirement: OVAL stale threshold setting
The setting `sources.oval.stale_after` SHALL hold the OVAL source's own stale threshold as a duration, with no default: when it is not given, every OVAL item uses the global `stale_after`. A given value SHALL be rejected at startup unless it parses as a duration greater than zero. Its environment variable is `VULNFEED_SOURCES_OVAL_STALE_AFTER`. (NFR-008, Q-001 answered in `add-ingest-framework` design D5)

#### Scenario: Not given
- **GIVEN** the global `stale_after` is `168h` and `sources.oval.stale_after` is not given
- **WHEN** an OVAL item last succeeded 8 days ago
- **THEN** `GET /v1/sources` reports it `stale`

#### Scenario: Given
- **GIVEN** `sources.oval.stale_after` is `48h`
- **WHEN** an OVAL item last succeeded 3 days ago
- **THEN** `GET /v1/sources` reports it `stale`

#### Scenario: Invalid duration
- **WHEN** `sources.oval.stale_after` is `-1h`
- **THEN** startup fails with an error naming `sources.oval.stale_after`
- **AND** the process exits with code 2

## MODIFIED Requirements

### Requirement: Environment variable names
Each setting's environment variable SHALL be its dotted key in upper case, with dots and hyphens replaced by underscores and the prefix `VULNFEED_`. This is new behaviour; the design names no variables. (ADR-008)

#### Scenario: Listen address variable
- **WHEN** the setting is `server.listen`
- **THEN** its environment variable is `VULNFEED_SERVER_LISTEN`

#### Scenario: Key with a hyphen
- **WHEN** the setting is `sources.oval.suse.opensuse-leap`
- **THEN** its environment variable is `VULNFEED_SOURCES_OVAL_SUSE_OPENSUSE_LEAP`
