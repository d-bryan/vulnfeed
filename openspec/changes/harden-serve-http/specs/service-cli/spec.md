# Spec Delta

## MODIFIED Requirements

### Requirement: Serve starts the API
`vulnfeed serve` SHALL start the HTTP API on the configured listen address and keep running until it receives SIGINT or SIGTERM, then stop accepting connections, let in-flight requests finish for up to 10 seconds and exit with code 0. When the 10 seconds run out, or a second SIGINT or SIGTERM arrives first, it SHALL log a WARN line, close the remaining connections and still exit with code 0. (ADR-001, ADR-008)

#### Scenario: Default listen address
- **WHEN** `vulnfeed serve` runs with no config file and no environment override
- **THEN** it listens on `127.0.0.1:8080` and on no other address (TEST-018, unit level)

#### Scenario: Graceful shutdown
- **WHEN** `vulnfeed serve` is running and receives SIGTERM
- **THEN** it stops listening
- **AND** exits with code 0

#### Scenario: Shutdown overruns its budget
- **GIVEN** `vulnfeed serve` received SIGTERM while a request is still running
- **WHEN** that request has not finished 10 seconds later
- **THEN** a WARN line says the shutdown ran out of time
- **AND** the remaining connections are closed
- **AND** the process exits with code 0

#### Scenario: Second signal during shutdown
- **GIVEN** `vulnfeed serve` received SIGINT or SIGTERM and is waiting for in-flight requests
- **WHEN** it receives a second SIGINT or SIGTERM
- **THEN** a WARN line says the shutdown was forced
- **AND** the remaining connections are closed at once, without waiting for the rest of the 10 seconds
- **AND** the process exits with code 0

## ADDED Requirements

### Requirement: Serve limits idle and slow connections
`vulnfeed serve` SHALL close a keep-alive connection that stays idle for 120 seconds, SHALL stop writing a response 60 seconds after the request's headers were read, and SHALL refuse a request whose header block is larger than 64 KiB. These limits are fixed, not configuration. This is new behaviour. (NFR-005, ADR-008)

#### Scenario: Idle keep-alive connection
- **GIVEN** a client that sent one request and keeps its connection open
- **WHEN** it sends nothing more for 120 seconds
- **THEN** `serve` closes the connection

#### Scenario: Oversized request headers
- **WHEN** a client sends a request whose header block is larger than 64 KiB
- **THEN** `serve` answers 431 and closes the connection without calling any operation

#### Scenario: Response that cannot be written in time
- **GIVEN** a request whose response is not fully written 60 seconds after its headers were read
- **WHEN** the operation finishes
- **THEN** the client does not receive a complete response and its connection is closed
- **AND** `serve` keeps serving other connections
