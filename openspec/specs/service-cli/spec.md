# service-cli Specification

## Purpose

Defines the single `vulnfeed` binary that a user runs: its `serve`, `ingest` and `spec` subcommands, how they report problems through logs and exit codes, and how they reject invalid invocations.

## Requirements

### Requirement: One binary with three subcommands
The system SHALL ship as one executable, `vulnfeed`, with exactly the subcommands `serve`, `ingest` and `spec`. Running it with no subcommand or an unknown one SHALL print usage to standard error and exit with the usage-error code. (ADR-001, NFR-004)

#### Scenario: Subcommands are listed
- **WHEN** the user runs `vulnfeed --help`
- **THEN** the output lists `serve`, `ingest` and `spec`
- **AND** the process exits with code 0

#### Scenario: Unknown subcommand
- **WHEN** the user runs `vulnfeed frobnicate`
- **THEN** usage is printed to standard error
- **AND** the process exits with code 2

### Requirement: Exit codes
The system SHALL exit with code 0 on success, 1 on a runtime failure and 2 on a usage error (unknown subcommand, flag or argument, or invalid configuration). The partial-success code for `ingest` is not defined by this requirement. (NFR-006, Q-002)

#### Scenario: Runtime failure
- **WHEN** `vulnfeed spec --out <dir>` cannot write to `<dir>`
- **THEN** the error is logged
- **AND** the process exits with code 1

#### Scenario: Invalid configuration is a usage error
- **WHEN** `vulnfeed serve` starts with a `server.listen` value that is not a valid host and port
- **THEN** the process exits with code 2 before listening

### Requirement: Structured logs
Every subcommand SHALL write its logs to standard error as one JSON object per line, with at least a timestamp, a level and a message, and with an error under the key `error`. (NFR-007)

#### Scenario: A log line is JSON
- **WHEN** `vulnfeed serve` starts successfully
- **THEN** standard error receives a JSON line at level INFO naming the listen address

### Requirement: Serve starts the API
`vulnfeed serve` SHALL start the HTTP API on the configured listen address and keep running until it receives SIGINT or SIGTERM, then stop accepting connections, finish in-flight requests and exit with code 0. (ADR-001, ADR-008)

#### Scenario: Default listen address
- **WHEN** `vulnfeed serve` runs with no config file and no environment override
- **THEN** it listens on `127.0.0.1:8080` and on no other address (TEST-018, unit level)

#### Scenario: Graceful shutdown
- **WHEN** `vulnfeed serve` is running and receives SIGTERM
- **THEN** it stops listening
- **AND** exits with code 0

### Requirement: Warning on a non-loopback listen address
When the resolved listen address is not a loopback address, `vulnfeed serve` SHALL log a WARN line at startup stating that the API has no authentication and is reachable beyond this machine. This is new behaviour recommended by ADR-008's consequences. (ADR-008, NFR-005)

#### Scenario: Listening on all interfaces
- **WHEN** `vulnfeed serve` starts with `server.listen` set to `0.0.0.0:8080`
- **THEN** a WARN line says the API has no authentication and is reachable from other hosts
- **AND** the server still starts

#### Scenario: Loopback listen address
- **WHEN** `vulnfeed serve` starts with `server.listen` set to `127.0.0.1:8080` or `[::1]:8080`
- **THEN** no such warning is logged

### Requirement: Spec writes the contract without a database
`vulnfeed spec` SHALL write `openapi.yaml` and `openapi-3.0.yaml` into the directory given by `--out`, default `api`, without connecting to a database or reading any source configuration. (FR-012, ADR-004)

#### Scenario: Default output directory
- **WHEN** the user runs `vulnfeed spec` in the repository root with no database available
- **THEN** `api/openapi.yaml` and `api/openapi-3.0.yaml` are written
- **AND** the process exits with code 0

#### Scenario: Custom output directory
- **WHEN** the user runs `vulnfeed spec --out /tmp/x`
- **THEN** both files are written under `/tmp/x`, creating the directory if needed

### Requirement: Ingest validates its source argument
`vulnfeed ingest <source>` SHALL accept only a source that the binary knows. Until source modules exist, it knows none, so every invocation SHALL fail with a usage error that names the unknown source. (FR-010)

#### Scenario: No source modules yet
- **WHEN** the user runs `vulnfeed ingest cve`
- **THEN** standard error names `cve` as an unknown source
- **AND** the process exits with code 2

#### Scenario: Missing source argument
- **WHEN** the user runs `vulnfeed ingest` with no argument
- **THEN** usage is printed to standard error
- **AND** the process exits with code 2
