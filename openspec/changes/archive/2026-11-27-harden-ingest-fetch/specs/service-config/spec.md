# Spec Delta

## ADDED Requirements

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
