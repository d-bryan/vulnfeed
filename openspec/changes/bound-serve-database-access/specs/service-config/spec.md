# Spec Delta

## ADDED Requirements

### Requirement: Connection attempts time out by default
Every connection `serve` makes, and every per-source connection `ingest` makes, SHALL give up after 5 seconds when neither the connection string nor the `PGCONNECT_TIMEOUT` environment variable sets `connect_timeout`. A `connect_timeout` the operator sets SHALL be kept. This is new behaviour. (NFR-005, FR-013)

#### Scenario: Host that never answers
- **GIVEN** `database.serve_dsn` names a host that accepts TCP connections but never answers
- **WHEN** a client calls a source endpoint such as `GET /v1/cves/CVE-2024-3400` (`getCve`)
- **THEN** the response is 503 problem+json within about 5 seconds, naming no host, role or password

#### Scenario: Operator's own timeout
- **WHEN** `database.serve_dsn` contains `connect_timeout=15`
- **THEN** connection attempts give up after 15 seconds, not 5

#### Scenario: Other requests do not queue behind a stalled connect
- **GIVEN** a CVE request is waiting on a connection attempt to a host that never answers
- **WHEN** a second client calls `GET /v1/cves/CVE-2024-3400` and goes away after 1 second
- **THEN** `serve` stops waiting for that second request when its client goes away
