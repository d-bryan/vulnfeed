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

### Requirement: A missing CPE table after the first load is a read failure
Whether the `cpe` source was ever loaded SHALL be decided once per list build, from its fetch metadata. Once a CPE feed has loaded, a missing `categorized_cpes` table during a read of `listCpeVendorProducts`, `listCpes` or `searchCpes` SHALL be a 500 problem+json that hides its cause, never an empty page or no matches, and the failed read SHALL not be cached. This is new behaviour. (BR-002, FR-006)

#### Scenario: Table missing after the stamp
- **GIVEN** the `cpe` schema has fetch metadata from an earlier load, but its `categorized_cpes` table does not exist
- **WHEN** a client calls `GET /v1/cpes/vendor-products` (`listCpeVendorProducts`)
- **THEN** the response is 500 problem+json, not a 200 with an empty page

#### Scenario: Not cached
- **GIVEN** a `listCpeVendorProducts` request failed because `categorized_cpes` was missing
- **WHEN** `ingest cpe` creates the table and a client repeats the request
- **THEN** the response is 200 with the pairs the enabled feeds hold

#### Scenario: Never loaded is still empty
- **GIVEN** a prepared database where `ingest cpe` has never run
- **WHEN** a client calls `GET /v1/cpes/vendor-products`
- **THEN** the response is 200 with no items and no `nextCursor`
