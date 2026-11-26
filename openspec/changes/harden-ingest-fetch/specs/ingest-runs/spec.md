# Spec Delta

## ADDED Requirements

### Requirement: A stalled fetch fails its item
Every network fetch `ingest` makes for an item, through any upstream library or its own code, with or without `ingest.http_proxy`, SHALL fail when a connection carries no data for 2 minutes, or when a response's headers do not arrive within 60 seconds of the request. The item SHALL then be skipped and flagged like any failed item, and the source's hold SHALL end when the run ends. This is new behaviour. (NFR-006, ADR-006, BR-004, TEST-011, TEST-016)

#### Scenario: Server stops sending mid-body
- **GIVEN** an item whose feed server sends the response headers and part of the body, then stops sending without closing the connection
- **WHEN** the user runs `vulnfeed ingest <source>`
- **THEN** the item fails about 2 minutes after the last data arrived, and is recorded `unavailable` with an error that names a timeout
- **AND** the rows the item held before the run are unchanged, and the next item is loaded

#### Scenario: Server never answers
- **GIVEN** an item whose feed server accepts the connection and the request but never sends response headers
- **WHEN** the user runs `vulnfeed ingest <source>`
- **THEN** each request fails 60 seconds after it was sent, and the item is recorded `unavailable` once the upstream library stops retrying

#### Scenario: Stall through the proxy
- **GIVEN** `ingest.http_proxy` is set, and the proxy stops relaying an item's response part way
- **WHEN** the user runs `vulnfeed ingest <source>`
- **THEN** the item fails and is recorded `unavailable` as in "Server stops sending mid-body"

#### Scenario: Hold released after a stalled fetch
- **GIVEN** a run of source `s` whose only item stalled and failed
- **WHEN** that run has ended and the user runs `vulnfeed ingest s` again
- **THEN** the second run proceeds instead of reporting `s` busy (TEST-016)

#### Scenario: Slow but steady transfer
- **GIVEN** an item whose feed server sends some data at least once a minute until the body is complete
- **WHEN** the user runs `vulnfeed ingest <source>`
- **THEN** the fetch is not failed by these limits

### Requirement: Archive entries stay inside their directory
When `ingest` reads a tar or zip archive from a feed, an entry whose name is absolute or leaves the archive's directory (such as `../x`) SHALL fail the item before that entry is written anywhere. This holds for every archive any upstream library reads, in the container and on a host. This is new behaviour. (CON-007, ADR-006, `add-cve-module` D15)

#### Scenario: Traversal entry in a GHCR layer
- **GIVEN** a GHCR feed artifact whose layer holds an entry named `../evil`
- **WHEN** the user runs `vulnfeed ingest cve --feed paloalto`
- **THEN** the item is recorded `unavailable` with an error naming an insecure file path
- **AND** no file is created outside the fetch's temporary directory, and the feed's earlier rows are unchanged

#### Scenario: Real artifacts still load
- **GIVEN** the GHCR artifacts and GitHub archives the default feeds read
- **WHEN** the user runs a full `vulnfeed ingest cve` and `vulnfeed ingest cpe`
- **THEN** no item fails on an insecure file path

### Requirement: Git runs without system, global or artifact hooks
Before any item loads, `ingest` SHALL set in its own environment the git settings the ingest image sets: ignore the system and global git configuration and the system attributes file, and force `core.fsmonitor=false` and `core.hooksPath=/dev/null` over any repository's own configuration. Every `git` process an upstream fetcher starts SHALL inherit them, on a host as in the container. `serve` and `spec` SHALL set none of them. This is new behaviour. (CON-007, NFR-004, `add-cve-module` D15)

#### Scenario: Host binary run
- **GIVEN** `vulnfeed` runs on a host whose user has a global git configuration that sets `core.hooksPath`
- **WHEN** an ingest run starts a `git` process through an upstream fetcher
- **THEN** that process ignores the user's global and the system configuration, and runs no fsmonitor command and no hook from the unpacked repository

#### Scenario: Serve leaves git settings unset
- **WHEN** `vulnfeed serve` has started, or `vulnfeed spec` has run
- **THEN** none of these git settings is set in the process environment by vulnfeed

### Requirement: The default HTTP transport is set by ingest only
At the start of an ingest run, before any item loads, `ingest` SHALL apply `ingest.http_proxy` and the limits of "A stalled fetch fails its item" to the process's default HTTP transport, which every upstream fetcher uses when `http-proxy` is empty. `serve` and `spec` SHALL leave the default transport as Go provides it. This is new behaviour. (ADR-001, NFR-006, NFR-007)

#### Scenario: Transport in place before the first item
- **WHEN** an ingest run loads its first item
- **THEN** the default HTTP transport carries `ingest.http_proxy` and the fetch limits

#### Scenario: Serve leaves the transport alone
- **WHEN** `vulnfeed serve` has started, or `vulnfeed spec` has run
- **THEN** the default HTTP transport is Go's own

## MODIFIED Requirements

### Requirement: Upstream library settings are set by ingest only
At the start of an ingest run, before any item loads, `ingest` SHALL set every global setting the embedded upstream libraries read: `batch-size` 25, `threads` the number of CPUs, `wait` 0, `full` false, `without-jvncert` false, `no-details` false, `log-json` true and `http-proxy` empty (the proxy reaches the upstreams through the default HTTP transport instead). `serve` and `spec` SHALL set none of them. (ADR-001, NFR-007, spike S4 decision D2)

#### Scenario: Settings in place before the first item
- **WHEN** an ingest run loads its first item
- **THEN** every listed setting holds its listed value

#### Scenario: Serve leaves them unset
- **WHEN** `vulnfeed serve` has started
- **THEN** none of the listed settings is set
