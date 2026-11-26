# Spec Delta

## ADDED Requirements

### Requirement: CPE operations answer 503 while the database is overloaded
While PostgreSQL refuses work for lack of resources (SQLSTATE class 53, such as "too many connections") or cancels a statement at the serve role's statement timeout, `listCpeVendorProducts`, `listCpes` and `searchCpes` SHALL answer 503 problem+json naming no host, role or password, as they do while it cannot be reached, never 500. This is new behaviour. (NFR-005, NFR-007)

#### Scenario: Too many connections
- **GIVEN** `serve` is running and PostgreSQL refuses the serve role's new connections with SQLSTATE 53300
- **WHEN** a client calls `GET /v1/cpes/vendor-products` (`listCpeVendorProducts`) and the read needs a new connection
- **THEN** the response is 503 problem+json
- **AND** its body contains no host name, role name or password

#### Scenario: Statement timeout
- **GIVEN** a CPE read runs longer than the serve role's `statement_timeout` and the client is still waiting
- **WHEN** PostgreSQL cancels the statement (SQLSTATE 57014)
- **THEN** the response is 503 problem+json naming no host, role or password

### Requirement: A cancelled CPE request is not a read failure
When a client goes away before its CPE read finishes, `serve` SHALL NOT log the read as failed at ERROR and SHALL NOT report the database as unreachable; it SHALL log the cancellation at DEBUG only. A context deadline SHALL never count as an unreachable database. This is new behaviour. (NFR-007)

#### Scenario: Client disconnects
- **GIVEN** a `GET /v1/cpes/golang/go` (`listCpes`) request is waiting on a database read
- **WHEN** the client closes the connection
- **THEN** `serve` writes no ERROR log line for that request
- **AND** no log line says the cpe database cannot be reached

### Requirement: CPE reads hold a bounded number of connections
`serve` SHALL hold at most 12 PostgreSQL connections for the `cpe` source at once: at most 8 concurrent reads through the upstream driver and at most 4 for its own narrow reads. A request that finds every slot busy SHALL wait for one until its client goes away, rather than fail. This is new behaviour. (NFR-005, ADR-001)

#### Scenario: Many concurrent requests
- **GIVEN** a loaded `cpe` source
- **WHEN** 40 clients call `GET /v1/cpes/vendor-products` at the same time
- **THEN** every response is 200
- **AND** the serve role never holds more than 12 connections for the `cpe` source
