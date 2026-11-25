# Spec Delta

## ADDED Requirements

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
