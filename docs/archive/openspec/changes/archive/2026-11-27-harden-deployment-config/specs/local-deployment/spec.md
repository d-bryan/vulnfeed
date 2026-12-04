# Spec Delta

## ADDED Requirements

### Requirement: Vulnfeed containers run without extra privileges
Compose SHALL run the `vulnfeed` (serve) and `ingest` services with `no-new-privileges` set and every Linux capability dropped. Both services SHALL still do their work: `serve` answers on its published port, and `ingest` fetches and loads feeds, running `git` where the upstream fetchers need it. The `postgres` service is not covered. This is new behaviour. (NFR-005; review CR-039)

#### Scenario: Serve container settings
- **WHEN** compose is up
- **THEN** the `vulnfeed` container is configured with `no-new-privileges`
- **AND** the container has no effective and no bounding Linux capabilities (the engine may list the dropped ones as `ALL` or spelled out)

#### Scenario: Ingest container settings
- **WHEN** the user runs `compose run --rm ingest <source>`
- **THEN** the `ingest` container is configured with `no-new-privileges`
- **AND** the container has no effective and no bounding Linux capabilities (the engine may list the dropped ones as `ALL` or spelled out)

#### Scenario: Both services still work
- **GIVEN** the containers run with these settings
- **WHEN** compose is up and the user runs `compose run --rm ingest cve --feed paloalto` with network access
- **THEN** `GET http://127.0.0.1:8080/readyz` returns 200
- **AND** the ingest command exits 0 and `GET /v1/cves/{cveId}` returns 200 for a CVE it loaded (TEST-017)

### Requirement: Serve has a read-only root filesystem
Compose SHALL create the `vulnfeed` (serve) container with a read-only root filesystem. `serve` writes no file, so it SHALL start and answer with that setting. The `ingest` container keeps a writable filesystem, because the upstream fetchers unpack feeds under its temporary directory. This is new behaviour. (NFR-005; review CR-039)

#### Scenario: Read-only serve root filesystem
- **WHEN** compose is up
- **THEN** the `vulnfeed` container is configured with a read-only root filesystem
- **AND** `GET http://127.0.0.1:8080/healthz` and `GET http://127.0.0.1:8080/readyz` return 200 (TEST-017)

### Requirement: Serve has a soft memory limit
Compose SHALL set the Go runtime's soft memory limit, `GOMEMLIMIT`, in the `vulnfeed` (serve) container to `VULNFEED_SERVE_GOMEMLIMIT`, default `1GiB`, derived from the measured `serve` cache budgets. The `ingest` container gets no such limit. This is new behaviour. (NFR-003; `add-cpe-module` O6; review CR-055)

#### Scenario: Default memory limit
- **GIVEN** `VULNFEED_SERVE_GOMEMLIMIT` is not set
- **WHEN** compose is up
- **THEN** the `vulnfeed` container's environment holds `GOMEMLIMIT=1GiB`

#### Scenario: Memory limit changed on purpose
- **GIVEN** `deploy/.env` sets `VULNFEED_SERVE_GOMEMLIMIT=2GiB`
- **WHEN** compose is up
- **THEN** the `vulnfeed` container's environment holds `GOMEMLIMIT=2GiB`

### Requirement: Images carry the upstream licences
The `serve` and `ingest` images SHALL each carry the licence texts of the four embedded upstreams, go-cve-dictionary, go-cpe-dictionary and goval-dictionary (Apache-2.0) and windows-vuln-feed (MIT), copied unchanged at their pinned versions, with the repository's `third_party/` notes, under `/usr/share/doc/vulnfeed/third_party/`. This is new behaviour. (CON-004; review CR-045)

#### Scenario: Licence texts in both images
- **WHEN** the files of either image are listed
- **THEN** `/usr/share/doc/vulnfeed/third_party/` holds `go-cve-dictionary/LICENSE`, `go-cpe-dictionary/LICENSE`, `goval-dictionary/LICENSE` and `windows-vuln-feed/LICENSE`
- **AND** each matches the upstream file at the version `go.mod` pins

#### Scenario: Serve image stays minimal
- **WHEN** the `serve` image is inspected
- **THEN** it still contains no `git` and no shell

### Requirement: Role passwords stay off the command line
The role script SHALL read the ingest and serve role passwords from the environment variables `VULNFEED_INGEST_PASSWORD` and `VULNFEED_SERVE_PASSWORD` of the process that runs it. Neither the compose first-run hook nor the documented command for an existing PostgreSQL SHALL pass a password as a command-line argument. This is new behaviour. (NFR-005; review CR-040)

#### Scenario: Compose first run
- **WHEN** compose starts on an empty volume
- **THEN** the first-run hook runs the role script with no password among its arguments
- **AND** `vulnfeed_ingest` and `vulnfeed_serve` log in with the passwords from `deploy/.env`

#### Scenario: Password variable unset
- **GIVEN** `VULNFEED_SERVE_PASSWORD` is not set in the script's environment
- **WHEN** a superuser runs the role script
- **THEN** it exits non-zero with a message naming `VULNFEED_SERVE_PASSWORD`, not a password
- **AND** it creates no role

### Requirement: Role script is safe to re-run
Running the role script against a database where the roles already exist SHALL succeed. It SHALL leave each existing role's password unchanged and send neither password to the server, and SHALL still apply the database grants and the serve role's `default_transaction_read_only = on`. A role that is missing SHALL be created. This is new behaviour. (NFR-004, NFR-005; review CR-040)

#### Scenario: Re-run on existing roles
- **GIVEN** both roles exist
- **WHEN** a superuser runs the role script again with different passwords in the environment
- **THEN** it exits 0
- **AND** both roles still log in with their original passwords
- **AND** the server log holds no error from the script and neither password

#### Scenario: One role missing
- **GIVEN** `vulnfeed_ingest` exists and `vulnfeed_serve` does not
- **WHEN** a superuser runs the role script
- **THEN** it exits 0 and creates `vulnfeed_serve` with `CONNECT` and `default_transaction_read_only = on`
- **AND** `vulnfeed_ingest` keeps its password
