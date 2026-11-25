# Spec Delta

## MODIFIED Requirements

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

### Requirement: Ingest validates its source argument
`vulnfeed ingest <source>` SHALL accept a source that the binary knows, or `all`. Any other value SHALL fail with a usage error that names it and lists the known sources. Until source modules exist the binary knows none, so only `all` is accepted. (FR-010)

#### Scenario: No source modules yet
- **WHEN** the user runs `vulnfeed ingest cve`
- **THEN** standard error names `cve` as an unknown source
- **AND** the process exits with code 2

#### Scenario: Missing source argument
- **WHEN** the user runs `vulnfeed ingest` with no argument
- **THEN** usage is printed to standard error
- **AND** the process exits with code 2

#### Scenario: All is accepted
- **WHEN** the user runs `vulnfeed ingest all`
- **THEN** the argument is accepted

## ADDED Requirements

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
