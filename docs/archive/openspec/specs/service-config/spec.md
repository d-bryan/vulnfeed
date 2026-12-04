# service-config Specification

## Purpose

Defines how `vulnfeed` resolves its settings from built-in defaults, an optional YAML config file and environment variables, how it validates them, and which settings exist.

## Requirements

### Requirement: Settings resolve in a fixed order
Each setting SHALL take its value from, in rising precedence: the built-in default, the YAML config file, then the environment variable. A setting absent from every layer keeps its default. (06-ARCHITECTURE.md Configuration, ADR-008)

#### Scenario: Default only
- **WHEN** no config file is given and no `VULNFEED_` variable is set
- **THEN** `server.listen` resolves to `127.0.0.1:8080`

#### Scenario: File overrides default
- **WHEN** the config file sets `server.listen: 127.0.0.1:9090`
- **THEN** `server.listen` resolves to `127.0.0.1:9090`

#### Scenario: Environment overrides file
- **WHEN** the config file sets `server.listen: 127.0.0.1:9090` and `VULNFEED_SERVER_LISTEN=0.0.0.0:8080` is set
- **THEN** `server.listen` resolves to `0.0.0.0:8080`

### Requirement: Environment variable names
Each setting's environment variable SHALL be its dotted key in upper case, with dots and hyphens replaced by underscores and the prefix `VULNFEED_`. This is new behaviour; the design names no variables. (ADR-008)

#### Scenario: Listen address variable
- **WHEN** the setting is `server.listen`
- **THEN** its environment variable is `VULNFEED_SERVER_LISTEN`

#### Scenario: Key with a hyphen
- **WHEN** the setting is `sources.oval.suse.opensuse-leap`
- **THEN** its environment variable is `VULNFEED_SOURCES_OVAL_SUSE_OPENSUSE_LEAP`

### Requirement: Config file location
The config file SHALL be optional. A path given with the global `--config` flag SHALL be read; with no flag, no file is read. A given path that does not exist or does not parse as YAML SHALL be a usage error. This is new behaviour. (06-ARCHITECTURE.md Configuration)

#### Scenario: Missing file named on the command line
- **WHEN** the user runs `vulnfeed serve --config /nope.yaml` and the file does not exist
- **THEN** the error names `/nope.yaml`
- **AND** the process exits with code 2

#### Scenario: Unknown key
- **WHEN** the config file contains a key that no setting defines, such as `server.lisen`
- **THEN** the error names the unknown key
- **AND** the process exits with code 2

### Requirement: Listen address setting
The setting `server.listen` SHALL hold the address `serve` listens on, as `host:port`, with default `127.0.0.1:8080`. A value whose host is not an IP address or `localhost`, or whose port is not 1 to 65535, SHALL be rejected at startup. (ADR-008, NFR-005, A-006)

#### Scenario: Valid IPv6 loopback
- **WHEN** `server.listen` is `[::1]:8080`
- **THEN** the value is accepted

#### Scenario: Invalid port
- **WHEN** `server.listen` is `127.0.0.1:70000`
- **THEN** startup fails with an error naming `server.listen`
- **AND** the process exits with code 2

### Requirement: Spec ignores configuration
`vulnfeed spec` SHALL produce the same output whatever the configuration, so that the committed contract never depends on a user's settings. (FR-012, NFR-001, BR-002)

#### Scenario: Listen address does not leak into the spec
- **WHEN** `vulnfeed spec` runs with `VULNFEED_SERVER_LISTEN=0.0.0.0:9999`
- **THEN** both spec files are byte-identical to those written with no override

### Requirement: Database connection settings
The settings `database.ingest_dsn` and `database.serve_dsn` SHALL hold the PostgreSQL connection string (URL or keyword form) each command uses, with defaults `postgres://vulnfeed_ingest@127.0.0.1:5432/vulnfeed` and `postgres://vulnfeed_serve@127.0.0.1:5432/vulnfeed`. A value that does not parse, or that sets `search_path` itself, SHALL be rejected at startup. (ADR-002, NFR-005)

#### Scenario: Environment names
- **WHEN** the settings are `database.ingest_dsn` and `database.serve_dsn`
- **THEN** their environment variables are `VULNFEED_DATABASE_INGEST_DSN` and `VULNFEED_DATABASE_SERVE_DSN`

#### Scenario: Defaults
- **WHEN** neither setting is given
- **THEN** `serve` connects as `vulnfeed_serve` and `ingest` as `vulnfeed_ingest`, both to database `vulnfeed` on `127.0.0.1:5432`

#### Scenario: Invalid connection string
- **WHEN** `database.serve_dsn` is `postgres://[bad`
- **THEN** startup fails with an error naming `database.serve_dsn` and without any password
- **AND** the process exits with code 2

#### Scenario: search_path is set by vulnfeed only
- **WHEN** `database.ingest_dsn` contains `search_path=public`
- **THEN** startup fails with an error naming `database.ingest_dsn` and `search_path`

### Requirement: Serve role setting
The setting `database.serve_role` SHALL name the role that `ingest` grants read access to, default `vulnfeed_serve`, and SHALL be rejected unless it is a lower-case PostgreSQL identifier (`[a-z_][a-z0-9_]*`, at most 63 characters). (ADR-002, NFR-005)

#### Scenario: Invalid role name
- **WHEN** `database.serve_role` is `serve; drop`
- **THEN** startup fails with an error naming `database.serve_role`
- **AND** the process exits with code 2

### Requirement: Stale threshold setting
The setting `stale_after` SHALL hold the global stale threshold as a duration such as `168h`, with default `168h` (7 days), and SHALL be rejected at startup unless it parses as a duration greater than zero. Its environment variable is `VULNFEED_STALE_AFTER`. (NFR-008, Q-001 answered in `add-ingest-framework` design D5)

#### Scenario: Default
- **WHEN** `stale_after` is not given
- **THEN** it resolves to 168 hours

#### Scenario: Environment override
- **WHEN** `VULNFEED_STALE_AFTER=72h` is set
- **THEN** `stale_after` resolves to 72 hours

#### Scenario: Invalid duration
- **WHEN** `stale_after` is `0s` or `soon`
- **THEN** startup fails with an error naming `stale_after`
- **AND** the process exits with code 2

### Requirement: Ingest proxy setting
The setting `ingest.http_proxy` SHALL hold an optional proxy URL that ingest passes to the upstream libraries, default empty. A non-empty value SHALL be rejected at startup unless it is an absolute `http` or `https` URL with a host, and the error SHALL name the setting without repeating its value. Its environment variable is `VULNFEED_INGEST_HTTP_PROXY`. (NFR-007, spike S4 key table)

#### Scenario: Default
- **WHEN** `ingest.http_proxy` is not given
- **THEN** it resolves to empty and ingest uses no explicit proxy

#### Scenario: Invalid proxy hides credentials
- **WHEN** `ingest.http_proxy` is `ftp://user:secret@proxy`
- **THEN** startup fails with an error naming `ingest.http_proxy` and not containing `secret`
- **AND** the process exits with code 2

### Requirement: CVE feed switches
The settings `sources.cve.nvd`, `sources.cve.vulncheck`, `sources.cve.euvd`, `sources.cve.cisco`, `sources.cve.paloalto`, `sources.cve.mitre`, `sources.cve.fortinet` and `sources.cve.jvn` SHALL each enable or disable one CVE feed. Each SHALL default to true except `sources.cve.jvn`, which defaults to false. A value that is not a boolean SHALL be rejected at startup with an error naming the setting. (BR-002, FR-001, 06-ARCHITECTURE.md Configuration)

#### Scenario: Defaults
- **WHEN** no `sources.cve` setting is given
- **THEN** every CVE feed except `jvn` is enabled

#### Scenario: Environment override
- **WHEN** `VULNFEED_SOURCES_CVE_JVN=true` is set
- **THEN** `sources.cve.jvn` resolves to true

#### Scenario: Invalid switch
- **WHEN** `sources.cve.nvd` is `maybe`
- **THEN** startup fails with an error naming `sources.cve.nvd`
- **AND** the process exits with code 2

### Requirement: CVE stale threshold setting
The setting `sources.cve.stale_after` SHALL hold the CVE source's own stale threshold as a duration, with no default: when it is not given, CVE items use the global `stale_after`. A given value SHALL be rejected at startup unless it parses as a duration greater than zero. Its environment variable is `VULNFEED_SOURCES_CVE_STALE_AFTER`. (NFR-008, Q-001 answered in `add-ingest-framework` design D5)

#### Scenario: Not given
- **GIVEN** the global `stale_after` is `168h` and `sources.cve.stale_after` is not given
- **WHEN** a CVE feed last succeeded 8 days ago
- **THEN** `GET /v1/sources` reports it `stale`

#### Scenario: Given
- **GIVEN** `sources.cve.stale_after` is `720h`
- **WHEN** a CVE feed last succeeded 8 days ago
- **THEN** `GET /v1/sources` reports it `ok`

#### Scenario: Invalid duration
- **WHEN** `sources.cve.stale_after` is `0s`
- **THEN** startup fails with an error naming `sources.cve.stale_after`
- **AND** the process exits with code 2

### Requirement: CPE feed switches
The settings `sources.cpe.nvd`, `sources.cpe.vuls` and `sources.cpe.jvn` SHALL each enable or disable one CPE feed. `nvd` and `vuls` SHALL default to true and `jvn` to false. A value that is not a boolean SHALL be rejected at startup with an error naming the setting. (BR-002, FR-006, 06-ARCHITECTURE.md Configuration)

#### Scenario: Defaults
- **WHEN** no `sources.cpe` setting is given
- **THEN** `nvd` and `vuls` are enabled and `jvn` is disabled

#### Scenario: Environment override
- **WHEN** `VULNFEED_SOURCES_CPE_JVN=true` is set
- **THEN** `sources.cpe.jvn` resolves to true

#### Scenario: Invalid switch
- **WHEN** `sources.cpe.vuls` is `maybe`, in the config file or the environment
- **THEN** startup fails with an error naming `sources.cpe.vuls`
- **AND** the process exits with code 2

### Requirement: CPE stale threshold setting
The setting `sources.cpe.stale_after` SHALL hold the CPE source's own stale threshold as a duration, with no default: when it is not given, CPE items use the global `stale_after`. A given value SHALL be rejected at startup unless it parses as a duration greater than zero. Its environment variable is `VULNFEED_SOURCES_CPE_STALE_AFTER`. (NFR-008, Q-001 answered in `add-ingest-framework` design D5)

#### Scenario: Not given
- **GIVEN** the global `stale_after` is `168h` and `sources.cpe.stale_after` is not given
- **WHEN** a CPE feed last succeeded 8 days ago
- **THEN** `GET /v1/sources` reports it `stale`

#### Scenario: Given
- **GIVEN** `sources.cpe.stale_after` is `720h`
- **WHEN** a CPE feed last succeeded 8 days ago
- **THEN** `GET /v1/sources` reports it `ok`

#### Scenario: Invalid duration
- **WHEN** `sources.cpe.stale_after` is `0s`
- **THEN** startup fails with an error naming `sources.cpe.stale_after`
- **AND** the process exits with code 2

### Requirement: MSRC source switch
The setting `sources.msrc.enabled` SHALL enable or disable the MSRC source, default true. A value that is not a boolean SHALL be rejected at startup with an error naming the setting. Its environment variable is `VULNFEED_SOURCES_MSRC_ENABLED`. (BR-002, FR-009, 06-ARCHITECTURE.md Configuration)

#### Scenario: Default
- **WHEN** `sources.msrc.enabled` is not given
- **THEN** it resolves to true

#### Scenario: Environment override
- **WHEN** `VULNFEED_SOURCES_MSRC_ENABLED=false` is set
- **THEN** `sources.msrc.enabled` resolves to false

#### Scenario: Invalid switch
- **WHEN** `sources.msrc.enabled` is `maybe`
- **THEN** startup fails with an error naming `sources.msrc.enabled`
- **AND** the process exits with code 2

### Requirement: MSRC data ref setting
The setting `sources.msrc.ref` SHALL name the windows-vuln-feed branch, tag or commit SHA that MSRC data is fetched from, default `main`. A value that is empty, longer than 100 characters, starts with `-` or `/`, contains `..`, or holds a character other than a letter, digit, `.`, `_`, `-` or `/` SHALL be rejected at startup with an error naming the setting. Its environment variable is `VULNFEED_SOURCES_MSRC_REF`. This is new behaviour. (FR-009, CON-003, owner decision O1)

#### Scenario: Default
- **WHEN** `sources.msrc.ref` is not given
- **THEN** it resolves to `main`

#### Scenario: Commit pin
- **WHEN** `VULNFEED_SOURCES_MSRC_REF=eaf98924d2a791efbf172a16fdf88bf20919e413` is set
- **THEN** `sources.msrc.ref` resolves to that SHA

#### Scenario: Invalid ref
- **WHEN** `sources.msrc.ref` is `../main` or `main?x=1`
- **THEN** startup fails with an error naming `sources.msrc.ref`
- **AND** the process exits with code 2

### Requirement: MSRC stale threshold setting
The setting `sources.msrc.stale_after` SHALL hold the MSRC source's own stale threshold as a duration, with no default: when it is not given, the MSRC item uses the global `stale_after`. A given value SHALL be rejected at startup unless it parses as a duration greater than zero. Its environment variable is `VULNFEED_SOURCES_MSRC_STALE_AFTER`. (NFR-008, Q-001 answered in `add-ingest-framework` design D5)

#### Scenario: Not given
- **GIVEN** the global `stale_after` is `168h` and `sources.msrc.stale_after` is not given
- **WHEN** the MSRC item last succeeded 8 days ago
- **THEN** `GET /v1/sources` reports it `stale`

#### Scenario: Given
- **GIVEN** `sources.msrc.stale_after` is `48h`
- **WHEN** the MSRC item last succeeded 3 days ago
- **THEN** `GET /v1/sources` reports it `stale`

#### Scenario: Invalid duration
- **WHEN** `sources.msrc.stale_after` is `0s`
- **THEN** startup fails with an error naming `sources.msrc.stale_after`
- **AND** the process exits with code 2

### Requirement: OVAL release lists
`sources.oval` SHALL hold one release list per family: `debian`, `ubuntu`, `alpine`, `redhat`, `oracle`, `amazon`, `fedora`, and under `suse`, `suse-enterprise-server` and `opensuse-leap`, defaulting to the matrix in 06-ARCHITECTURE.md. Each release SHALL be a number or two dot-separated numbers, listed once; anything else, or an unknown family, SHALL be rejected at startup naming the setting. (CON-005, ADR-007, BR-003)

#### Scenario: Defaults
- **WHEN** no `sources.oval` setting is given
- **THEN** the lists resolve to debian `13`, `12`; ubuntu `24.04`, `22.04`; alpine `3.24`, `3.23`; redhat `9`, `8`; oracle `10`, `9`; amazon `2023`, `2`; fedora `45`, `44`; suse-enterprise-server `15`, `12`; opensuse-leap `16.0`, `15.6`

#### Scenario: Family turned off in the file
- **WHEN** the config file sets `sources.oval.fedora: []`
- **THEN** the fedora list is empty and the other lists keep their defaults

#### Scenario: Environment override
- **WHEN** `VULNFEED_SOURCES_OVAL_UBUNTU=24.04` is set
- **THEN** the ubuntu list is `24.04` alone

#### Scenario: SUSE list from the environment
- **WHEN** `VULNFEED_SOURCES_OVAL_SUSE_SUSE_ENTERPRISE_SERVER=15` is set
- **THEN** the suse-enterprise-server list is `15` alone

#### Scenario: Invalid release
- **WHEN** `sources.oval.debian` lists `bookworm` or `../12`
- **THEN** startup fails with an error naming `sources.oval.debian`
- **AND** the process exits with code 2

#### Scenario: Repeated release
- **WHEN** `sources.oval.alpine` lists `3.24` twice
- **THEN** startup fails with an error naming `sources.oval.alpine`
- **AND** the process exits with code 2

#### Scenario: Unknown family
- **WHEN** the config file sets `sources.oval.gentoo: ["1"]`
- **THEN** startup fails with an error naming the unknown setting
- **AND** the process exits with code 2

### Requirement: OVAL stale threshold setting
The setting `sources.oval.stale_after` SHALL hold the OVAL source's own stale threshold as a duration, with no default: when it is not given, every OVAL item uses the global `stale_after`. A given value SHALL be rejected at startup unless it parses as a duration greater than zero. Its environment variable is `VULNFEED_SOURCES_OVAL_STALE_AFTER`. (NFR-008, Q-001 answered in `add-ingest-framework` design D5)

#### Scenario: Not given
- **GIVEN** the global `stale_after` is `168h` and `sources.oval.stale_after` is not given
- **WHEN** an OVAL item last succeeded 8 days ago
- **THEN** `GET /v1/sources` reports it `stale`

#### Scenario: Given
- **GIVEN** `sources.oval.stale_after` is `48h`
- **WHEN** an OVAL item last succeeded 3 days ago
- **THEN** `GET /v1/sources` reports it `stale`

#### Scenario: Invalid duration
- **WHEN** `sources.oval.stale_after` is `-1h`
- **THEN** startup fails with an error naming `sources.oval.stale_after`
- **AND** the process exits with code 2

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

### Requirement: Allowed host names setting
The setting `server.allowed_hosts` SHALL hold the extra host names `serve` accepts in a request's `Host`, beyond `localhost` and IP addresses, which are always accepted. Its default is empty; from the environment (`VULNFEED_SERVER_ALLOWED_HOSTS`) it is comma-separated. An entry that is not a DNS host name, such as one with a port, a scheme, a wildcard or an IP address, SHALL be rejected at startup. This is new behaviour. (ADR-008, NFR-005)

#### Scenario: Default
- **WHEN** no config file or environment variable sets `server.allowed_hosts`
- **THEN** it resolves to an empty list

#### Scenario: From the environment
- **WHEN** `VULNFEED_SERVER_ALLOWED_HOSTS=vulnfeed.lan,api.home.arpa` is set
- **THEN** `server.allowed_hosts` resolves to `vulnfeed.lan` and `api.home.arpa`

#### Scenario: Entry with a port
- **WHEN** `server.allowed_hosts` lists `vulnfeed.lan:8080`
- **THEN** startup fails with an error naming `server.allowed_hosts`
- **AND** the process exits with code 2

#### Scenario: Wildcard entry
- **WHEN** `server.allowed_hosts` lists `*`
- **THEN** startup fails with an error naming `server.allowed_hosts`
- **AND** the process exits with code 2

#### Scenario: Spec ignores it
- **WHEN** `vulnfeed spec` runs with `VULNFEED_SERVER_ALLOWED_HOSTS=vulnfeed.lan`
- **THEN** both spec files are byte-identical to those written with no override

### Requirement: The ingest proxy covers every fetch
When `ingest.http_proxy` is set, every HTTP request `ingest` sends to a feed host SHALL go through that proxy: each upstream library's downloads, the GHCR artifact downloads included, and the MSRC fetch. No feed request SHALL go around it. This corrects the go-cpe NVD feed, which went direct. (NFR-007, CON-007, 06-ARCHITECTURE.md Database setup, `http-proxy` row)

#### Scenario: GHCR fetch through the proxy
- **GIVEN** `ingest.http_proxy` is `http://proxy.internal:3128`
- **WHEN** the user runs `vulnfeed ingest cpe --feed nvd`
- **THEN** the requests to `ghcr.io` go through the proxy

#### Scenario: Proxy-only network
- **GIVEN** a host whose only outbound route is the proxy named by `ingest.http_proxy`
- **WHEN** the user runs `vulnfeed ingest cpe`
- **THEN** no item fails because a request bypassed the proxy

### Requirement: Amazon Linux 1 is refused
`sources.oval.amazon` SHALL NOT list release `1`: goval reads its mirror list, mirrors, `repomd.xml` and updateinfo over plain HTTP, so an on-path attacker could choose the advisory data. Listing it SHALL be rejected at startup with an error naming `sources.oval.amazon` and the reason, and the process SHALL exit with code 2. This is new behaviour. (CON-005, BR-003, ADR-007, `add-oval-module` D5)

#### Scenario: Amazon Linux 1 in the file
- **WHEN** the config file sets `sources.oval.amazon: ["2023", "1"]`
- **THEN** startup fails with an error naming `sources.oval.amazon` and saying release `1` is fetched over plain HTTP
- **AND** the process exits with code 2

#### Scenario: Amazon Linux 1 from the environment
- **WHEN** `VULNFEED_SOURCES_OVAL_AMAZON=1` is set
- **THEN** startup fails with an error naming `sources.oval.amazon`
- **AND** the process exits with code 2

#### Scenario: Other Amazon releases
- **WHEN** `sources.oval.amazon` lists `2023` and `2`
- **THEN** startup succeeds with that list
