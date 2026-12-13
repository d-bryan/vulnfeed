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

#### Scenario: Ingest loads an OVAL release
- **WHEN** the user runs `compose run --rm ingest oval --family alpine --release 3.24` with network access
- **THEN** the command exits 0
- **AND** `listOvalByPackage`, `listOvalByCve` and `listOvalAdvisories` return 200 for that release, the first two with definitions that load stored (TEST-017, OVAL part)

#### Scenario: Serve holds no write credentials
- **WHEN** compose is up
- **THEN** the `serve` container's environment contains the serve connection string and no ingest connection string or ingest password
