# msrc-source Specification

## Purpose

Defines the MSRC source: its single item and where its data comes from, how a load replaces the data, how `serve` reads it without writing, and how the MSRC endpoints answer, including when the source is disabled, before the first load and while the database is down.

## Requirements

### Requirement: MSRC item
The source `msrc` SHALL have one item, the whole feed, with no feed, family or release, enabled by `sources.msrc.enabled`, which defaults to true. `vulnfeed ingest msrc` and `vulnfeed ingest all` SHALL load it; `--feed`, `--family` and `--release` SHALL be usage errors for `msrc`. (FR-009, FR-010, BR-002)

#### Scenario: Ingest MSRC
- **GIVEN** the default configuration
- **WHEN** the user runs `vulnfeed ingest msrc`
- **THEN** the argument is accepted and the MSRC item loads

#### Scenario: Selection flag
- **WHEN** the user runs `vulnfeed ingest msrc --feed vulnerability`
- **THEN** standard error says source `msrc` does not use `--feed`
- **AND** the process exits with code 2

#### Scenario: Listed in source status
- **WHEN** a client calls `GET /v1/sources` (`listSources`)
- **THEN** the list holds one entry with source `msrc` and no `feed` or `release`

#### Scenario: Included in ingest all
- **WHEN** the user runs `vulnfeed ingest all`
- **THEN** the run includes `msrc`

### Requirement: MSRC data comes from one commit of the configured ref
Each MSRC load SHALL resolve `sources.msrc.ref` once to a windows-vuln-feed commit and fetch both the vulnerability file and the supersedence file at that commit. The item's recorded upstream version SHALL be that commit's full SHA. A ref that does not resolve SHALL fail the load. This is new behaviour. (FR-009, FR-011, CON-003, owner decisions O1 and O6)

#### Scenario: Default ref
- **GIVEN** `sources.msrc.ref` is not set
- **WHEN** `vulnfeed ingest msrc` succeeds
- **THEN** both files come from the commit `main` pointed to when the run resolved it
- **AND** `GET /v1/sources` shows that commit's 40-character SHA as the `msrc` entry's `upstreamVersion`

#### Scenario: Ref pinned to a commit
- **GIVEN** `sources.msrc.ref` is a commit SHA of windows-vuln-feed
- **WHEN** `vulnfeed ingest msrc` succeeds
- **THEN** the loaded data is the data at that commit, and its `upstreamVersion` is that SHA

#### Scenario: Unknown ref
- **GIVEN** `sources.msrc.ref` names no branch, tag or commit of windows-vuln-feed
- **WHEN** the user runs `vulnfeed ingest msrc`
- **THEN** the item is recorded `unavailable` with an error naming the ref
- **AND** the process exits with code 1

### Requirement: An MSRC load replaces all MSRC data at once
A successful MSRC load SHALL replace every MSRC vulnerability and supersedence row with the content of the fetched commit, atomically: a reader during the load SHALL see either all of the earlier data or all of the new data, never a mix and never an empty source. (FR-009, BR-004, 04-DOMAIN-MODEL.md `ingest msrc`)

#### Scenario: Reload
- **GIVEN** MSRC data loaded from commit A
- **WHEN** a load from commit B succeeds
- **THEN** the vulnerabilities and supersedence entries are exactly those of commit B

#### Scenario: Read during a load
- **GIVEN** MSRC data loaded from commit A, and a load from commit B in progress
- **WHEN** a client calls `getMsrcVulnerability` for a CVE in commit A
- **THEN** the response is 200 with commit A's record

### Requirement: An unchanged commit is not reloaded
When the resolved commit, the windows-vuln-feed code pin and the MSRC schema version all equal those the loaded data was stored with, the MSRC load SHALL record success without fetching the files or changing the MSRC rows. When any of the three differs, or was not recorded, the load SHALL fetch and replace the data. This is new behaviour. (NFR-003, owner decision on skipping unchanged data, `fix-api-data-edge-cases` O2)

#### Scenario: Same commit twice
- **GIVEN** MSRC data loaded from commit A, and the ref still resolves to A
- **WHEN** the user runs `vulnfeed ingest msrc` with the same binary
- **THEN** the item is recorded as succeeded with `upstreamVersion` A
- **AND** no file is downloaded and no MSRC row changes

#### Scenario: New code pin
- **GIVEN** MSRC data loaded from commit A by a binary built with one windows-vuln-feed code pin, and the ref still resolves to A
- **WHEN** a binary built with another code pin runs `vulnfeed ingest msrc`
- **THEN** both files are downloaded and the MSRC rows are replaced
- **AND** the item is recorded as succeeded with `upstreamVersion` A

#### Scenario: New schema version
- **GIVEN** MSRC data loaded from commit A at MSRC schema version N, and the ref still resolves to A
- **WHEN** a binary whose MSRC schema version is N+1 runs `vulnfeed ingest msrc`
- **THEN** both files are downloaded and the MSRC rows are replaced

#### Scenario: Data stored before the pin was recorded
- **GIVEN** MSRC data loaded from commit A by a binary that recorded only the commit, and the ref still resolves to A
- **WHEN** the user runs `vulnfeed ingest msrc` with a binary that records all three
- **THEN** both files are downloaded and the MSRC rows are replaced once, and a further run with the same binary skips

### Requirement: A failed MSRC load keeps the data
When the ref cannot be resolved, a file cannot be fetched, decoded or checked, or the rows cannot be written, the MSRC load SHALL fail as a whole: the earlier MSRC rows SHALL be unchanged, and the item SHALL be recorded `unavailable` with the error. (ADR-006, BR-004, NFR-006, TEST-011)

#### Scenario: Unreachable file
- **GIVEN** MSRC data loaded earlier, and the supersedence file now fails to download
- **WHEN** the user runs `vulnfeed ingest msrc`
- **THEN** every MSRC row is unchanged and the item is `unavailable` with the error
- **AND** the process exits with code 1 (TEST-011, MSRC case)

#### Scenario: Failure inside ingest all
- **GIVEN** the MSRC load fails and another source loads
- **WHEN** the user runs `vulnfeed ingest all`
- **THEN** the other source's items load and the process exits with code 3

### Requirement: MSRC input is checked before it is stored
MSRC files SHALL be treated as untrusted input. A file whose download or decompressed size passes its limit, that is not a JSON array of the expected records, or whose text PostgreSQL cannot store (such as a NUL character) SHALL fail the load. A record SHALL be stored only as decoded data, never executed or templated. (09-VALIDATION-PLAN.md trust boundaries, ADR-006)

#### Scenario: Malformed file
- **GIVEN** the vulnerability file at the resolved commit is not valid JSON
- **WHEN** the MSRC load runs
- **THEN** the load fails, the earlier rows are kept, and the error names the file

#### Scenario: Oversized file
- **GIVEN** a file whose decompressed size passes its limit
- **WHEN** the MSRC load runs
- **THEN** the load fails without storing any of it

### Requirement: Serve reads MSRC data without writing
Only `ingest` SHALL create or change the MSRC tables. `serve` SHALL read MSRC data through the read-only connection and SHALL neither create, migrate nor change anything in the `msrc` schema, whatever state it is in. (NFR-005, ADR-002, ADR-001)

#### Scenario: Reads succeed read-only
- **GIVEN** loaded MSRC data and `serve` connected as the read-only role
- **WHEN** a client calls `GET /v1/msrc/vulnerabilities/{cveId}`
- **THEN** the response is 200 and no write, DDL or migration is attempted (TEST-004, MSRC case)

#### Scenario: Empty schema
- **GIVEN** a prepared database where `ingest msrc` has never run
- **WHEN** `serve` starts
- **THEN** it starts normally and creates no table in `msrc`

### Requirement: Get an MSRC vulnerability
`GET /v1/msrc/vulnerabilities/{cveId}` (`getMsrcVulnerability`, tag `msrc`, unpaged) SHALL return 200 with the `MsrcVulnerability` of that CVE ID, or 404 problem+json when the loaded data has no record for it. (FR-009)

#### Scenario: Known CVE
- **GIVEN** loaded MSRC data with a record for `CVE-2024-38063`
- **WHEN** a client calls `GET /v1/msrc/vulnerabilities/CVE-2024-38063`
- **THEN** the response is 200 with `cveId` `CVE-2024-38063` and its products, each with its KBs (TEST-017, MSRC part)

#### Scenario: Unknown CVE
- **WHEN** a client calls `getMsrcVulnerability` for a well-formed CVE ID the data does not have
- **THEN** the response is 404 problem+json

### Requirement: MSRC records are returned as upstream states them
An `MsrcVulnerability` SHALL carry every field windows-vuln-feed stores for the vulnerability, its products, their score sets and KBs, its acknowledgments and its revisions, with values as upstream states them: scores and dates stay strings, and text, including HTML, is not changed. No value SHALL be merged with another source. This is new behaviour. (BR-001, ADR-003)

#### Scenario: Golden mapping
- **WHEN** a fixed upstream vulnerability record and a fixed supersedence entry are mapped
- **THEN** the JSON matches their golden files (TEST-008, MSRC case)

#### Scenario: Strings kept
- **GIVEN** a record whose product score set has base score `"9.8"` and whose revision date is `2024-09-10T07:00:00`
- **WHEN** a client calls `getMsrcVulnerability` for it
- **THEN** the response carries `"9.8"` and `"2024-09-10T07:00:00"` unchanged

### Requirement: Get KB supersedence
`GET /v1/msrc/kbs/{kbId}/supersedence` (`getKbSupersedence`, tag `msrc`, unpaged) SHALL return 200 with a `KbSupersedence`: the `kbId` and `supersededBy.kbIds`, every KB the supersedence data lists as superseding it, directly or through others. A KB with no supersedence entry SHALL be 404 problem+json whose detail says no supersedence is recorded. (FR-009, owner decisions O3 and O4)

#### Scenario: Superseded KB
- **GIVEN** supersedence data where `4503327` is superseded by `4507469`, `4511553` and `4512578`
- **WHEN** a client calls `GET /v1/msrc/kbs/4503327/supersedence`
- **THEN** the response is 200 with `kbId` `4503327` and those three KBs in `supersededBy.kbIds` (TEST-017, MSRC part)

#### Scenario: No entry
- **WHEN** a client calls `getKbSupersedence` for a well-formed KB ID with no supersedence entry
- **THEN** the response is 404 problem+json whose detail says no supersedence is recorded for that KB

### Requirement: MSRC ID formats
`cveId` SHALL match `CVE-`, a four-digit year, a hyphen and four or more digits, in upper case. `kbId` SHALL be 5 to 8 digits with no prefix. Any other value SHALL be rejected with 422 problem+json before any read. This is new behaviour. (FR-009, owner decision O5)

#### Scenario: Malformed CVE ID
- **WHEN** a client calls `GET /v1/msrc/vulnerabilities/ADV190017` or `GET /v1/msrc/vulnerabilities/cve-2024-38063`
- **THEN** the response is 422 problem+json

#### Scenario: Malformed KB ID
- **WHEN** a client calls `GET /v1/msrc/kbs/KB4503327/supersedence` or `GET /v1/msrc/kbs/123/supersedence`
- **THEN** the response is 422 problem+json

### Requirement: Disabled MSRC source looks empty
While `sources.msrc.enabled` is false, both MSRC endpoints SHALL answer 404 problem+json for every well-formed ID, even when rows remain from an earlier load, and the spec files SHALL be the same as with the source enabled. (BR-002)

#### Scenario: Disabled with old rows
- **GIVEN** MSRC data was loaded and `sources.msrc.enabled` is then false
- **WHEN** a client calls `getMsrcVulnerability` for a loaded CVE
- **THEN** the response is 404 problem+json (TEST-014, MSRC case)

#### Scenario: Contract unchanged
- **WHEN** `vulnfeed spec` runs with `sources.msrc.enabled` false
- **THEN** both spec files are identical to those written with the default configuration (TEST-014)

### Requirement: MSRC endpoints before the first load
While no MSRC load has ever succeeded, both MSRC endpoints SHALL answer as for an empty source, 404 problem+json, never a 5xx. (BR-002, FR-011)

#### Scenario: Never loaded
- **GIVEN** a prepared database where `ingest msrc` has never run
- **WHEN** a client calls `GET /v1/msrc/vulnerabilities/CVE-2024-38063` or `GET /v1/msrc/kbs/4503327/supersedence`
- **THEN** each response is 404 problem+json
- **AND** `GET /v1/sources` reports `msrc` as `never-loaded`

### Requirement: MSRC endpoints need the database
While the database cannot be reached, both MSRC endpoints SHALL return 503 problem+json naming no host, role or password, and `serve` SHALL keep running. Once the database answers again, they SHALL answer normally without a restart. This is new behaviour. (NFR-005, FR-009)

#### Scenario: Database down
- **GIVEN** `serve` is running and PostgreSQL is unreachable
- **WHEN** a client calls `GET /v1/msrc/vulnerabilities/CVE-2024-38063`
- **THEN** the response is 503 problem+json
- **AND** its body contains no host name, role name or password

#### Scenario: Database back
- **GIVEN** an MSRC request returned 503 because PostgreSQL was unreachable
- **WHEN** PostgreSQL answers again and a client repeats the request
- **THEN** the response is 200 or 404 as for a reachable database

### Requirement: MSRC endpoints answer 503 while the database is overloaded
While PostgreSQL refuses work for lack of resources (SQLSTATE class 53, such as "too many connections") or cancels a statement at the serve role's statement timeout, `getMsrcVulnerability` and `getKbSupersedence` SHALL answer 503 problem+json naming no host, role or password, as they do while it cannot be reached, never 500. This is new behaviour. (NFR-005, NFR-007)

#### Scenario: Too many connections
- **GIVEN** `serve` is running and PostgreSQL refuses the serve role's new connections with SQLSTATE 53300
- **WHEN** a client calls `GET /v1/msrc/vulnerabilities/CVE-2024-38063` (`getMsrcVulnerability`) and the read needs a new connection
- **THEN** the response is 503 problem+json
- **AND** its body contains no host name, role name or password

### Requirement: A cancelled MSRC request is not a read failure
When a client goes away before its MSRC read finishes, `serve` SHALL NOT log the read as failed at ERROR and SHALL NOT report the database as unreachable; it SHALL log the cancellation at DEBUG only. A context deadline SHALL never count as an unreachable database. This is new behaviour. (NFR-007)

#### Scenario: Client disconnects
- **GIVEN** a `GET /v1/msrc/kbs/4503327/supersedence` (`getKbSupersedence`) request is waiting on a database read
- **WHEN** the client closes the connection
- **THEN** `serve` writes no ERROR log line for that request
- **AND** no log line says the msrc database cannot be reached

### Requirement: MSRC reads hold a bounded number of connections
`serve` SHALL hold at most 4 PostgreSQL connections for the `msrc` source at once. A request that finds every connection busy SHALL wait for one until its client goes away, rather than fail. This is new behaviour. (NFR-005)

#### Scenario: Many concurrent lookups
- **GIVEN** a loaded `msrc` source
- **WHEN** 40 clients call `GET /v1/msrc/vulnerabilities/CVE-2024-38063` at the same time
- **THEN** every response is 200
- **AND** the serve role never holds more than 4 connections for the `msrc` source

### Requirement: An empty MSRC file fails the load
An MSRC load in which the vulnerability file or the supersedence file yields no record to store SHALL fail as a whole, keep the earlier MSRC rows and recorded commit, and be recorded `unavailable` with an error naming the file. This is new behaviour: an empty array would otherwise replace the source with nothing (following the owner's 2026-11-26 decision that empty loads fail). (BR-004, ADR-006, NFR-006)

#### Scenario: Empty vulnerability file
- **GIVEN** MSRC data loaded from commit A
- **WHEN** a load from commit B fetches a vulnerability file holding an empty array
- **THEN** the MSRC rows are those of commit A
- **AND** the item is recorded `unavailable` with an error naming the vulnerability file (TEST-011, MSRC case)

#### Scenario: Empty supersedence file
- **GIVEN** MSRC data loaded from commit A
- **WHEN** a load from commit B fetches a supersedence file in which no entry has a successor
- **THEN** the MSRC rows are those of commit A
- **AND** the item is recorded `unavailable` with an error naming the supersedence file

### Requirement: KB supersedence order
`getKbSupersedence` SHALL list each KB in `supersededBy.kbIds` once, in ascending numeric order, and SHALL never list the requested `kbId` itself. An entry whose only successor is the KB itself SHALL be answered as a KB with no supersedence entry. This order is new behaviour. (FR-009, `fix-api-data-edge-cases` O3, `add-msrc-module` O4)

#### Scenario: Numeric order
- **GIVEN** supersedence data where `4000001` is superseded by `5034441` and `890830`
- **WHEN** a client calls `GET /v1/msrc/kbs/4000001/supersedence`
- **THEN** the response is 200 with `supersededBy.kbIds` `["890830", "5034441"]`

#### Scenario: Cycle back to the KB
- **GIVEN** supersedence data where `4000001` is superseded by `4000002`, and `4000002` by `4000001`, so the stored successors of `4000001` include `4000001`
- **WHEN** a client calls `GET /v1/msrc/kbs/4000001/supersedence`
- **THEN** the response is 200 with `supersededBy.kbIds` `["4000002"]`

#### Scenario: Only itself
- **GIVEN** a supersedence entry for `4000009` whose only successor is `4000009`
- **WHEN** a client calls `GET /v1/msrc/kbs/4000009/supersedence`
- **THEN** the response is 404 problem+json whose detail says no supersedence is recorded for that KB

### Requirement: Each MSRC record has a size budget
Each record of an MSRC file, counted with the whitespace before it, SHALL be at most 16 MiB, beside each file's own size limits. A record or a whitespace run past the budget SHALL fail the load with an error that names the file, the record number and "record too large", and the earlier MSRC rows SHALL be unchanged. This is new behaviour. (ADR-006, BR-004, 09-VALIDATION-PLAN.md trust boundaries, `add-msrc-module` D3)

#### Scenario: One huge record
- **GIVEN** MSRC data loaded earlier, and a vulnerability file under every file limit whose second record is a 17 MiB string
- **WHEN** the MSRC load runs
- **THEN** the load fails with an error naming the vulnerability file, record 2 and "record too large"
- **AND** every MSRC row is unchanged and the item is `unavailable` (TEST-011, MSRC case)

#### Scenario: Long whitespace run
- **GIVEN** a supersedence file with 17 MiB of whitespace between two records
- **WHEN** the MSRC load runs
- **THEN** the load fails with "record too large" and the earlier rows are kept

#### Scenario: Records under the budget
- **GIVEN** files whose largest record is under 16 MiB
- **WHEN** the MSRC load runs
- **THEN** the budget fails nothing, and the load's memory stays bounded by one record plus a write batch, not by the file

### Requirement: MSRC redirects stay on GitHub over HTTPS
The MSRC fetch SHALL follow a redirect only to `https` on the host the request was sent to: the GitHub API host for the ref, the raw content host for the files. A redirect to any other scheme or host SHALL fail the load without sending a request to the redirect target, and the earlier MSRC rows SHALL be unchanged. This is new behaviour. (ADR-006, 09-VALIDATION-PLAN.md trust boundaries)

#### Scenario: Redirect to plain HTTP
- **GIVEN** the raw content host answers a file request with a redirect to an `http` URL
- **WHEN** the MSRC load runs
- **THEN** the load fails with an error saying the redirect was refused, no request reaches the `http` URL, and the earlier rows are kept

#### Scenario: Redirect to another host
- **GIVEN** the GitHub API answers the ref request with a redirect to `https://example.com/`
- **WHEN** the MSRC load runs
- **THEN** the load fails with the redirect refused, and no request reaches `example.com`

#### Scenario: Redirect on the same host
- **GIVEN** the GitHub API answers the ref request with a redirect to another `https` path on the API host
- **WHEN** the MSRC load runs
- **THEN** the redirect is followed and the ref resolves
