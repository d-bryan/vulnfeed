# sdk-scenarios Specification

## Purpose

Defines the client behaviour every generated SDK must show against the local `vulnfeed` fixture server. Each scenario title is implemented once in every SDK, matched by its title. "The SDK raises a typed `ErrorModel` with `status` N" means the caller obtains the HTTP status N and the body as the SDK's `ErrorModel`, directly or through the SDK's typed error access (capability `sdk-generation`).

## Requirements

### Requirement: Source listing
Each SDK SHALL return the status of every configured source, feed and release when the caller lists sources.

#### Scenario: Every configured source is listed
- **GIVEN** the full fixture server
- **WHEN** the caller lists sources
- **THEN** every source and feed that `test/fixtures/vulnfeed-config.yaml` enables is listed with `status` `ok`
- **AND** every feed it disables is listed with `status` `disabled`

### Requirement: CVE lookup
Each SDK SHALL look up a CVE by ID in one call, returning one array of records per CVE feed, or a typed `ErrorModel` when the lookup fails.

#### Scenario: Known CVE has records from its feeds
- **GIVEN** the known CVE from `expected.yaml`
- **WHEN** the caller looks it up
- **THEN** the SDK returns non-empty arrays for the feeds `expected.yaml` names for it and empty or null arrays for the feeds `vulnfeed-config.yaml` disables

#### Scenario: Unknown CVE ID is not found
- **GIVEN** a well formed CVE ID that no feed contains
- **WHEN** the caller looks it up
- **THEN** the SDK raises a typed `ErrorModel` with `status` `404`

#### Scenario: Malformed CVE ID is rejected
- **GIVEN** the CVE ID `CVE-12`
- **WHEN** the caller looks it up
- **THEN** the SDK raises a typed `ErrorModel` with `status` `422` and at least one entry in `errors`, or the SDK's own validation error where its generator checks the `cveId` pattern before sending

### Requirement: CVE batch lookup
Each SDK SHALL return the known CVEs among the IDs of one batch request of up to 50 IDs.

#### Scenario: Batch leaves out unknown IDs
- **GIVEN** the known CVE and one well formed CVE ID that no feed contains
- **WHEN** the caller requests both in one batch
- **THEN** the SDK returns exactly one entry in `cves`, for the known CVE

#### Scenario: Batch over the limit
- **GIVEN** 51 well formed CVE IDs
- **WHEN** the caller requests them in one batch
- **THEN** the SDK raises a typed `ErrorModel` with `status` `422`, or the SDK's own validation error where its generator checks `maxItems` before sending

### Requirement: CVE ID paging
Each SDK SHALL let the caller page through the CVE IDs that match a CPE by following `nextCursor` until it is absent.

#### Scenario: Paging with a small limit
- **GIVEN** the known CPE from `expected.yaml`, which matches more than two CVEs
- **WHEN** the caller lists CVE IDs for it with `limit=2` and follows `nextCursor` until it is absent
- **THEN** every expected CVE ID is returned exactly once

### Requirement: CPE search
Each SDK SHALL return CPE dictionary entries ranked by title similarity for a search query.

#### Scenario: Title search finds the known CPE
- **GIVEN** the known title query from `expected.yaml`, which is the known CPE's full product title
- **WHEN** the caller searches CPEs
- **THEN** the first entry of `matches` is the known CPE

### Requirement: CVEs for a CPE
Each SDK SHALL return the details of the CVEs that match a given CPE.

#### Scenario: Known CPE lists its CVEs
- **GIVEN** the known CPE from `expected.yaml`
- **WHEN** the caller requests the CVEs matching it and follows `nextCursor` until it is absent
- **THEN** the SDK returns details whose `cveId` values are the expected CVE IDs

### Requirement: OVAL package query
Each SDK SHALL return the OVAL definitions of a configured distribution release that name a package.

#### Scenario: Known package lists its definitions
- **GIVEN** the known OVAL family, release and package from `expected.yaml`
- **WHEN** the caller queries that package and follows `nextCursor` until it is absent
- **THEN** the SDK returns definitions whose `definitionId` values are the expected ones

#### Scenario: Unconfigured release is not found
- **GIVEN** a release of the known family that `vulnfeed-config.yaml` does not configure
- **WHEN** the caller queries a package in it
- **THEN** the SDK raises a typed `ErrorModel` with `status` `404`

### Requirement: KB supersedence
Each SDK SHALL return every KB that supersedes a given KB, directly or through others.

#### Scenario: Superseding KBs in ascending order
- **GIVEN** the known KB from `expected.yaml`
- **WHEN** the caller requests its supersedence
- **THEN** the SDK returns the expected `kbIds`, in ascending numeric order

#### Scenario: KB prefix is rejected
- **GIVEN** the known KB written as `KB<n>`
- **WHEN** the caller requests its supersedence
- **THEN** the SDK raises a typed `ErrorModel` with `status` `422`, or the SDK's own validation error where its generator checks the `kbId` pattern before sending

#### Scenario: Current KB has no supersedence
- **GIVEN** the current KB from `expected.yaml`, which nothing supersedes
- **WHEN** the caller requests its supersedence
- **THEN** the SDK raises a typed `ErrorModel` with `status` `404`

### Requirement: MSRC vulnerability lookup
Each SDK SHALL return Microsoft's record of a CVE with the products it affects and the KBs that fix each product.

#### Scenario: Known CVE lists fixing KBs
- **GIVEN** the known MSRC CVE from `expected.yaml`
- **WHEN** the caller looks it up
- **THEN** `products` contains the expected product, whose `kbs` contains an entry with the expected `article`

### Requirement: Raw response access
Each SDK SHALL expose the HTTP status code and response headers of a call through its raw response method.

#### Scenario: Raw response exposes status and content type
- **GIVEN** the full fixture server
- **WHEN** the caller lists sources through the raw response method
- **THEN** the SDK reports status `200` and a `Content-Type` header whose media type is `application/json`

### Requirement: Source not loaded
Each SDK SHALL let the caller see that a source has never been loaded, and receive empty results from it rather than an error.

#### Scenario: Partial server reports OVAL never loaded
- **GIVEN** the partial fixture server, where OVAL was never ingested
- **WHEN** the caller lists sources
- **THEN** the OVAL release `vulnfeed-config.yaml` enables is listed with `status` `never-loaded`

#### Scenario: OVAL query before load is empty
- **GIVEN** the partial fixture server
- **WHEN** the caller queries the known OVAL package
- **THEN** the SDK returns a page whose `items` is empty or null and which has no `nextCursor`
