# Spec Delta

## ADDED Requirements

### Requirement: Compose reads settings from a mounted config file
Compose SHALL mount one YAML config file read-only into the `serve` and `ingest` services and pass it to both with `--config`, so both read the same settings, `sources.*` included. Its host path SHALL be `VULNFEED_CONFIG_FILE`, defaulting to a committed file that changes no setting. Environment variables compose sets SHALL still override it. This is new behaviour. (Q-009, NFR-004)

#### Scenario: Default file
- **GIVEN** `VULNFEED_CONFIG_FILE` is not set
- **WHEN** compose is up
- **THEN** `GET /v1/sources` reports the default feed switches (for example `cve`/`jvn` and `cpe`/`jvn` `disabled`)

#### Scenario: Serve honours the file
- **GIVEN** `VULNFEED_CONFIG_FILE` names a file setting `sources.cve.cisco: false` and `sources.cpe.jvn: true`
- **WHEN** compose is up
- **THEN** `GET /v1/sources` reports `cve`/`cisco` `disabled` and `cpe`/`jvn` `never-loaded` (TEST-017)

#### Scenario: Ingest honours the file
- **GIVEN** the same file
- **WHEN** the user runs `compose run --rm ingest cve --feed cisco`
- **THEN** standard error says `cisco` is disabled in configuration, naming `sources.cve.cisco`
- **AND** the command exits with code 2

#### Scenario: Environment still wins
- **GIVEN** the file sets `server.listen: 127.0.0.1:9090`
- **WHEN** compose is up
- **THEN** `serve` still listens on `0.0.0.0:8080` inside the container and the API answers on the published address

## MODIFIED Requirements

### Requirement: Ingest runs through compose in its own image
`compose run --rm ingest <source>` SHALL run `ingest` in the `ingest` image, in a one-shot service that `up` does not start, connected as the ingest role. Only that service SHALL receive the ingest role's credentials; the long-running `serve` service receives only the serve connection string. (FR-010, NFR-004, NFR-005)

#### Scenario: Ingest loads a GHCR feed
- **WHEN** the user runs `compose run --rm ingest cve --feed paloalto` with network access
- **THEN** the command exits 0
- **AND** `GET /v1/cves/{cveId}` returns 200 for a CVE that feed loaded (TEST-017, CVE part)

#### Scenario: Ingest loads a CPE feed
- **WHEN** the user runs `compose run --rm ingest cpe --feed vuls` with network access
- **THEN** the command exits 0
- **AND** `listCpeVendorProducts`, `listCpes` and `searchCpes` return 200 with data that feed loaded (TEST-017, CPE part)

#### Scenario: Serve holds no write credentials
- **WHEN** compose is up
- **THEN** the `serve` container's environment contains the serve connection string and no ingest connection string or ingest password
