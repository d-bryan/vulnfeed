# Spec Delta

## ADDED Requirements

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
