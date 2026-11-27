# Spec Delta

## MODIFIED Requirements

### Requirement: One binary with three subcommands
The system SHALL ship as one executable, `vulnfeed`, with exactly the subcommands `serve`, `ingest`, `spec` and `version`. Running it with no subcommand or an unknown one SHALL print usage to standard error and exit with the usage-error code. (ADR-001, NFR-004)

#### Scenario: Subcommands are listed
- **WHEN** the user runs `vulnfeed --help`
- **THEN** the output lists `serve`, `ingest`, `spec` and `version`
- **AND** the process exits with code 0

#### Scenario: Unknown subcommand
- **WHEN** the user runs `vulnfeed frobnicate`
- **THEN** usage is printed to standard error
- **AND** the process exits with code 2

## ADDED Requirements

### Requirement: Version reports the build
`vulnfeed version` SHALL write one JSON object to standard output and exit 0, without reading configuration or opening a database. The object SHALL hold the binary's module version and VCS revision as the Go toolchain recorded them at build time, whether the working tree was modified, the Go version, and the version of each of the four embedded upstream modules. This is new behaviour. (NFR-007)

#### Scenario: A release build
- **WHEN** a binary built from a tagged commit with a clean working tree runs `vulnfeed version`
- **THEN** standard output is one JSON object whose `version` is the tag, whose `revision` is the commit and whose `modified` is false
- **AND** its `upstreams` object names `go-cve-dictionary`, `go-cpe-dictionary`, `goval-dictionary` and `windows-vuln-feed` with the versions `go.mod` pins

#### Scenario: No build information
- **WHEN** the binary carries no VCS information (built outside a repository or with `-buildvcs=false`)
- **THEN** `version` is the toolchain's placeholder and `revision` is empty, and the command still exits 0

#### Scenario: No configuration needed
- **WHEN** `vulnfeed version` runs with no configuration file and no database reachable
- **THEN** it exits 0
