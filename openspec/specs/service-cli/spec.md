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
The system SHALL exit with code 0 on success, 1 on a runtime failure and 2 on a usage error (unknown subcommand, flag or argument, or invalid configuration). `ingest` SHALL exit with code 3 when some selected items succeeded and others failed or were busy, and with 1 when items were selected but none succeeded. (NFR-006, Q-002 answered in `add-ingest-framework` design D2)

#### Scenario: Runtime failure
- **WHEN** `vulnfeed spec --out <dir>` cannot write to `<dir>`
- **THEN** the error is logged
- **AND** the process exits with code 1

#### Scenario: Invalid configuration is a usage error
- **WHEN** `vulnfeed serve` starts with a `server.listen` value that is not a valid host and port
- **THEN** the process exits with code 2 before listening

#### Scenario: Partial success
- **GIVEN** a known source with enabled items `a` and `b`, where `b` fails to load
- **WHEN** the user runs `vulnfeed ingest <source>`
- **THEN** the process exits with code 3

#### Scenario: Every item fails
- **GIVEN** a known source whose every enabled item fails to load
- **WHEN** the user runs `vulnfeed ingest <source>`
- **THEN** the process exits with code 1

#### Scenario: Source busy
- **GIVEN** an ingest run of source `s` is in progress
- **WHEN** the user runs `vulnfeed ingest s`
- **THEN** the process exits with code 1

### Requirement: Structured logs
Every subcommand SHALL write its logs to standard error as one JSON object per line, with at least a timestamp, a level and a message, and with an error under the key `error`. Log lines from the embedded upstream libraries SHALL follow the same format, and no subcommand SHALL write progress bars or other non-JSON text to standard error or standard output. (NFR-007)

#### Scenario: A log line is JSON
- **WHEN** `vulnfeed serve` starts successfully
- **THEN** standard error receives a JSON line at level INFO naming the listen address

#### Scenario: Upstream log line
- **WHEN** an embedded upstream library logs a warning with an error value during `ingest`
- **THEN** standard error receives one JSON line at level WARN with the upstream message and the error under the key `error`
- **AND** standard output receives nothing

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

### Requirement: Ingest selection flags
`vulnfeed ingest <source>` SHALL accept `--feed`, `--family` and `--release` to narrow the run to matching items. A flag the source does not use, a value that matches none of its items, a selected item that configuration disables, or any of these flags with `all` SHALL be a usage error that names the problem. (FR-010)

#### Scenario: Flag with all
- **WHEN** the user runs `vulnfeed ingest all --feed nvd`
- **THEN** standard error says selection flags need a single source
- **AND** the process exits with code 2

#### Scenario: Unknown feed
- **GIVEN** a known source with feeds `a` and `b`
- **WHEN** the user runs `vulnfeed ingest <source> --feed z`
- **THEN** standard error names `z` and lists `a` and `b`
- **AND** the process exits with code 2

#### Scenario: Disabled item selected
- **GIVEN** a known source whose feed `c` is disabled in configuration
- **WHEN** the user runs `vulnfeed ingest <source> --feed c`
- **THEN** standard error says `c` is disabled in configuration
- **AND** the process exits with code 2

#### Scenario: Selected feed only
- **GIVEN** a known source with enabled feeds `a` and `b`
- **WHEN** the user runs `vulnfeed ingest <source> --feed b`
- **THEN** only `b` is loaded
