## MODIFIED Requirements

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
