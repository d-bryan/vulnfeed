# local-deployment Specification

## Purpose

Defines the one-command local deployment: the `vulnfeed` container image and the compose file that runs it next to PostgreSQL, what is published to the host and where, how secrets are supplied, and the first-run role setup.

## Requirements

### Requirement: One command starts the API and PostgreSQL
`podman compose -f deploy/compose.yaml up` (or `docker compose`) SHALL start PostgreSQL 18.7 and `vulnfeed serve`, with no manual database setup beyond supplying the passwords. (NFR-004, TEST-017)

#### Scenario: Compose up
- **GIVEN** the passwords are set in `deploy/.env`
- **WHEN** the user runs compose `up` on an empty volume
- **THEN** `GET http://127.0.0.1:8080/healthz` returns 200
- **AND** `GET http://127.0.0.1:8080/readyz` returns 200 once PostgreSQL accepts connections

### Requirement: API published on loopback by default
Compose SHALL publish the API port on the host address `VULNFEED_PUBLISH_ADDR`, default `127.0.0.1`, and the host port `VULNFEED_PUBLISH_PORT`, default `8080`. (ADR-008, NFR-005, TEST-018)

#### Scenario: Default publish address
- **WHEN** compose runs with neither variable set
- **THEN** the API is reachable at `127.0.0.1:8080` on the host
- **AND** a connection to port 8080 on the host's network address is refused

#### Scenario: Publish address changed on purpose
- **WHEN** compose runs with `VULNFEED_PUBLISH_ADDR=0.0.0.0`
- **THEN** the API is published on every host interface
- **AND** `serve` logs the warning that the API has no authentication

### Requirement: PostgreSQL is not published
Compose SHALL NOT publish the PostgreSQL port to the host. Only containers on the compose network reach it. (NFR-005)

#### Scenario: No database port on the host
- **WHEN** compose is up
- **THEN** no host port maps to the PostgreSQL container

### Requirement: Passwords are required, never defaulted
Compose SHALL refuse to start when the PostgreSQL superuser, ingest or serve password is unset or empty, and the repository SHALL contain no password, only `deploy/.env.example` naming the variables. (NFR-005)

#### Scenario: Missing password
- **WHEN** compose `up` runs without `VULNFEED_SERVE_PASSWORD`
- **THEN** compose fails before starting any container, naming `VULNFEED_SERVE_PASSWORD`

### Requirement: First run creates the roles
On an empty data volume, the PostgreSQL container SHALL create the database `vulnfeed`, the role `vulnfeed_ingest` with `CONNECT` and `CREATE` on it, and the role `vulnfeed_serve` with `CONNECT`, `default_transaction_read_only = on`, a connection limit of 50 and `statement_timeout = 60s`, so that `serve` can never take the connections `ingest` or an administrator needs. Users with their own PostgreSQL SHALL find the same statements documented. (NFR-004, NFR-005, spike S4 role recipe)

#### Scenario: Roles after first start
- **WHEN** compose starts on an empty volume
- **THEN** both roles exist with those privileges and settings

#### Scenario: Existing volume
- **WHEN** compose starts on a volume that was initialised before
- **THEN** the init script does not run again and the data is kept

#### Scenario: Serve role limits
- **WHEN** compose has started on an empty volume
- **THEN** `pg_roles.rolconnlimit` for `vulnfeed_serve` is 50 and `vulnfeed_ingest` has no limit
- **AND** in a session of `vulnfeed_serve`, `pg_settings` reports `statement_timeout` as 60000 milliseconds

#### Scenario: Ingest connects while serve is at its limit
- **GIVEN** `vulnfeed_serve` holds 50 connections
- **WHEN** `vulnfeed_ingest` connects
- **THEN** the connection succeeds
- **AND** a 51st `vulnfeed_serve` connection is refused with SQLSTATE 53300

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

### Requirement: Minimal, pinned image
The `serve` image SHALL contain the binary, CA certificates and nothing else needed at run time. The `ingest` image SHALL add only `git`, which the embedded upstreams run to unpack GHCR feeds. Both SHALL be built from one Dockerfile and the same source, run as a non-root user, and use base images and packages pinned to exact versions, images by digest. (CON-007, CLAUDE.md pinning rule; add-cve-module design D15)

#### Scenario: Image user
- **WHEN** the image runs
- **THEN** the process runs as a non-root user

#### Scenario: Entry point
- **WHEN** the `serve` image runs with no command
- **THEN** it runs `vulnfeed serve`

#### Scenario: Git only where ingest needs it
- **WHEN** the two images are inspected
- **THEN** the `ingest` image can run `git`
- **AND** the `serve` image contains no `git` and no shell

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
The `serve` and `ingest` images SHALL each carry, under `/usr/share/doc/vulnfeed/third_party/`, the licence files of every module linked into the `vulnfeed` binary except the project's own, generated at image build time from the module graph `go.mod` pins, one directory per module path. Nothing under that directory SHALL come from a file committed to the repository. This is new behaviour. (CON-004; review CR-045)

#### Scenario: Licence texts in both images
- **WHEN** the files of either image are listed
- **THEN** `/usr/share/doc/vulnfeed/third_party/` holds a licence file for each of `github.com/vulsio/go-cve-dictionary`, `github.com/vulsio/go-cpe-dictionary`, `github.com/vulsio/goval-dictionary` and `github.com/vulsio/windows-vuln-feed`
- **AND** each matches the licence file of that module at the version `go.mod` pins

#### Scenario: Every linked module is covered
- **WHEN** the module list of the binary in either image is compared with the directories under `/usr/share/doc/vulnfeed/third_party/`
- **THEN** every linked module other than `github.com/d-bryan/vulnfeed` has a licence file there

#### Scenario: Serve image stays minimal
- **WHEN** the `serve` image is inspected
- **THEN** it still contains no `git` and no shell

### Requirement: Images carry the project licence
The `serve` and `ingest` images SHALL each carry the repository's own `LICENSE`, unchanged, at `/usr/share/doc/vulnfeed/LICENSE`, beside the generated licences under `/usr/share/doc/vulnfeed/third_party/`. This is new behaviour. (CON-004)

#### Scenario: Project licence in both images
- **WHEN** the file `/usr/share/doc/vulnfeed/LICENSE` is read from a container created from either image
- **THEN** it is byte-for-byte equal to the repository's root `LICENSE`

#### Scenario: Upstream licences still beside it
- **WHEN** the files under `/usr/share/doc/vulnfeed/third_party/` are read from a container created from either image
- **THEN** the four upstream modules' licence files are there, each equal to the module's file at the pinned version in the Go module cache

#### Scenario: Read without a shell
- **WHEN** the check reads the licence files from the `serve` image
- **THEN** it copies them out of a created, never-started container, so the image still needs no shell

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
