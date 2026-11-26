## MODIFIED Requirements

### Requirement: Ingest accepts a known source
`vulnfeed ingest <source>` SHALL accept a source that the binary knows, or `all`. Any other value SHALL fail with a usage error that names it and lists the known sources. The binary knows the sources `cve`, `cpe`, `oval` and `msrc`; each later source module adds its own name. (FR-010)

#### Scenario: Unknown source
- **WHEN** the user runs `vulnfeed ingest nope`
- **THEN** standard error names `nope` as an unknown source and lists `cve`, `cpe`, `oval` and `msrc`
- **AND** the process exits with code 2

#### Scenario: CVE is accepted
- **WHEN** the user runs `vulnfeed ingest cve`
- **THEN** the argument is accepted

#### Scenario: CPE is accepted
- **WHEN** the user runs `vulnfeed ingest cpe`
- **THEN** the argument is accepted

#### Scenario: OVAL is accepted
- **WHEN** the user runs `vulnfeed ingest oval --family debian --release 12`
- **THEN** the arguments are accepted and only `debian/12` loads

#### Scenario: OVAL release of another family
- **WHEN** the user runs `vulnfeed ingest oval --family debian --release 24.04`
- **THEN** standard error says no item of source `oval` matches the selection
- **AND** the process exits with code 2

#### Scenario: Missing source argument
- **WHEN** the user runs `vulnfeed ingest` with no argument
- **THEN** usage is printed to standard error
- **AND** the process exits with code 2

#### Scenario: All is accepted
- **WHEN** the user runs `vulnfeed ingest all`
- **THEN** the argument is accepted
- **AND** the run includes `cve`, then `cpe`, then `oval`, then `msrc`
