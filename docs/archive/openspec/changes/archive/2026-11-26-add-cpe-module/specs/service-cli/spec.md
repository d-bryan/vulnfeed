# Spec Delta

## MODIFIED Requirements

### Requirement: Ingest accepts a known source
`vulnfeed ingest <source>` SHALL accept a source that the binary knows, or `all`. Any other value SHALL fail with a usage error that names it and lists the known sources. The binary knows the sources `cve` and `cpe`; each later source module adds its own name. (FR-010)

#### Scenario: Unknown source
- **WHEN** the user runs `vulnfeed ingest nope`
- **THEN** standard error names `nope` as an unknown source and lists `cve` and `cpe`
- **AND** the process exits with code 2

#### Scenario: CVE is accepted
- **WHEN** the user runs `vulnfeed ingest cve`
- **THEN** the argument is accepted

#### Scenario: CPE is accepted
- **WHEN** the user runs `vulnfeed ingest cpe`
- **THEN** the argument is accepted

#### Scenario: Missing source argument
- **WHEN** the user runs `vulnfeed ingest` with no argument
- **THEN** usage is printed to standard error
- **AND** the process exits with code 2

#### Scenario: All is accepted
- **WHEN** the user runs `vulnfeed ingest all`
- **THEN** the argument is accepted
- **AND** the run includes `cve`, then `cpe`
