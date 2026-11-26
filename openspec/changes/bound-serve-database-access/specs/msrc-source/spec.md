# Spec Delta

## ADDED Requirements

### Requirement: MSRC endpoints answer 503 while the database is overloaded
While PostgreSQL refuses work for lack of resources (SQLSTATE class 53, such as "too many connections") or cancels a statement at the serve role's statement timeout, `getMsrcVulnerability` and `getKbSupersedence` SHALL answer 503 problem+json naming no host, role or password, as they do while it cannot be reached, never 500. This is new behaviour. (NFR-005, NFR-007)

#### Scenario: Too many connections
- **GIVEN** `serve` is running and PostgreSQL refuses the serve role's new connections with SQLSTATE 53300
- **WHEN** a client calls `GET /v1/msrc/vulnerabilities/CVE-2024-38063` (`getMsrcVulnerability`) and the read needs a new connection
- **THEN** the response is 503 problem+json
- **AND** its body contains no host name, role name or password

### Requirement: A cancelled MSRC request is not a read failure
When a client goes away before its MSRC read finishes, `serve` SHALL NOT log the read as failed at ERROR and SHALL NOT report the database as unreachable; it SHALL log the cancellation at DEBUG only. A context deadline SHALL never count as an unreachable database. This is new behaviour. (NFR-007)

#### Scenario: Client disconnects
- **GIVEN** a `GET /v1/msrc/kbs/4503327/supersedence` (`getKbSupersedence`) request is waiting on a database read
- **WHEN** the client closes the connection
- **THEN** `serve` writes no ERROR log line for that request
- **AND** no log line says the msrc database cannot be reached

### Requirement: MSRC reads hold a bounded number of connections
`serve` SHALL hold at most 4 PostgreSQL connections for the `msrc` source at once. A request that finds every connection busy SHALL wait for one until its client goes away, rather than fail. This is new behaviour. (NFR-005)

#### Scenario: Many concurrent lookups
- **GIVEN** a loaded `msrc` source
- **WHEN** 40 clients call `GET /v1/msrc/vulnerabilities/CVE-2024-38063` at the same time
- **THEN** every response is 200
- **AND** the serve role never holds more than 4 connections for the `msrc` source
