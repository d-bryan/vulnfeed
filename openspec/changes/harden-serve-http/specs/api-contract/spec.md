# Spec Delta

## ADDED Requirements

### Requirement: Requests for unknown host names are refused
`serve` SHALL answer a request whose `Host` names neither `localhost`, an IP address, nor a name listed in `server.allowed_hosts` with 421 problem+json, before any route runs, whatever the listen address. Names compare case-insensitively and any port is accepted. This keeps a DNS-rebinding page from reading the API. This is new behaviour. (ADR-008, NFR-005)

#### Scenario: Rebound host name
- **GIVEN** `serve` listens on `127.0.0.1:8080` and `server.allowed_hosts` is unset
- **WHEN** a client sends `GET /v1/sources` with `Host: attacker.example:8080`
- **THEN** the response is 421 problem+json
- **AND** no source is read

#### Scenario: Loopback names and addresses
- **GIVEN** `serve` listens on `127.0.0.1:8080`
- **WHEN** a client sends `GET /healthz` with `Host` set to `localhost:8080`, `LOCALHOST`, `127.0.0.1:8080` or `[::1]:8080`
- **THEN** each response is 200

#### Scenario: Every listen address is checked
- **GIVEN** `serve` listens on `0.0.0.0:8080`, as it does inside the compose container
- **WHEN** a client sends `GET /healthz` with `Host: attacker.example`
- **THEN** the response is 421 problem+json
- **AND** the same request with `Host: 192.0.2.10:8080` answers 200

#### Scenario: Configured host name
- **GIVEN** `server.allowed_hosts` lists `vulnfeed.lan`
- **WHEN** a client sends `GET /healthz` with `Host: vulnfeed.lan:8080`
- **THEN** the response is 200

#### Scenario: Contract unchanged
- **WHEN** `vulnfeed spec` runs
- **THEN** no operation declares a 421 response, and both spec files are the same whatever `server.allowed_hosts` holds

### Requirement: Body-reading operations declare the framework's body errors
An operation that takes a request body SHALL declare, besides its own error responses, 400 for a body that is not valid JSON or is missing, 408 for a body not received within the framework's 5-second read limit, 413 for a body above its 1 MiB limit and 415 for a `Content-Type` it cannot decode, all as problem+json. Today that is `getCvesBatch` (`POST /v1/cves/batch`). This is new behaviour. (FR-002, NFR-001)

#### Scenario: Declared responses
- **WHEN** the spec is generated
- **THEN** `getCvesBatch` declares 400, 408, 413, 415, 422, 500 and 503, each referencing the shared problem schema, in both spec files (TEST-005)

#### Scenario: Malformed JSON
- **WHEN** a client posts `{"cveIds": [` to `POST /v1/cves/batch`
- **THEN** the response is 400 problem+json

#### Scenario: Body too large
- **WHEN** a client posts a body larger than 1 MiB to `POST /v1/cves/batch`
- **THEN** the response is 413 problem+json

#### Scenario: Unsupported content type
- **WHEN** a client posts a body with `Content-Type: text/plain` to `POST /v1/cves/batch`
- **THEN** the response is 415 problem+json

#### Scenario: Body sent too slowly
- **WHEN** a client sends the headers of `POST /v1/cves/batch` and does not finish the body within 5 seconds
- **THEN** the response is 408 problem+json
