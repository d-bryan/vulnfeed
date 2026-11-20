# Spec Delta

## Purpose

Defines the client behaviour every generated SDK must show against the fixture server. Each scenario title is implemented once in every SDK, matched by its title.

## ADDED Requirements

### Requirement: Feed listing
Each SDK SHALL return every feed with its active generation when the caller lists feeds.

#### Scenario: All four feeds listed
- **GIVEN** the full fixture server
- **WHEN** the caller lists feeds
- **THEN** the SDK returns `cve`, `cpe`, `oval` and `windows`, each with a generation

### Requirement: CVE lookup
Each SDK SHALL look up a CVE by ID in one call, returning its NVD, OVAL and Windows parts, or a typed `Problem` when the lookup fails.

#### Scenario: Known CVE has all parts
- **GIVEN** the known CVE from `expected.yaml`
- **WHEN** the caller looks it up
- **THEN** the SDK returns its NVD, OVAL and Windows parts with the expected values

#### Scenario: Include limits the parts returned
- **GIVEN** the known CVE
- **WHEN** the caller looks it up with `include=nvd`
- **THEN** the SDK returns the NVD part and no OVAL or Windows part

#### Scenario: Unknown CVE ID is not found
- **GIVEN** a well formed CVE ID that no feed contains
- **WHEN** the caller looks it up
- **THEN** the SDK raises a typed `Problem` with type `not-found`

#### Scenario: Malformed CVE ID is rejected
- **GIVEN** the CVE ID `CVE-12`
- **WHEN** the caller looks it up
- **THEN** the SDK raises a typed `Problem` with type `invalid-parameter` and at least one entry in `invalid_params`

### Requirement: CVE batch lookup
Each SDK SHALL return found CVEs and missing IDs separately from one batch request of up to 200 IDs.

#### Scenario: Batch with a missing ID
- **GIVEN** the known CVE and one unknown CVE ID
- **WHEN** the caller requests both in one batch
- **THEN** the SDK returns the known CVE in `items` and the unknown ID in `missing`

#### Scenario: Batch over the limit
- **GIVEN** 201 CVE IDs
- **WHEN** the caller requests them in one batch
- **THEN** the SDK raises a typed `Problem` with type `batch-too-large`

### Requirement: CVE listing by product
Each SDK SHALL let the caller page through CVEs for a vendor and product by following the `next` cursor.

#### Scenario: Paging with a small limit
- **GIVEN** the known product with more than two CVEs
- **WHEN** the caller lists with `limit=2` and follows `next` until it is null
- **THEN** every expected CVE is returned exactly once

### Requirement: CPE search
Each SDK SHALL return CPE dictionary entries ranked by title similarity for a search query.

#### Scenario: Title search finds the known CPE
- **GIVEN** the known title query from `expected.yaml`
- **WHEN** the caller searches CPEs
- **THEN** the first result is the known CPE

### Requirement: CVEs for a CPE
Each SDK SHALL return the CVEs that affect a given CPE name.

#### Scenario: Known CPE lists its CVEs
- **GIVEN** the known CPE name
- **WHEN** the caller requests its CVEs
- **THEN** the SDK returns the expected CVE IDs

### Requirement: OVAL package query
Each SDK SHALL return the OVAL definitions affecting a package in a configured distribution release, with an `affected` flag when a version is given.

#### Scenario: Version marks affected definitions
- **GIVEN** the known package and version from `expected.yaml`
- **WHEN** the caller queries that package with the version
- **THEN** each definition carries the expected `affected` value

#### Scenario: Unconfigured release is unknown
- **GIVEN** a distribution release that is not configured on the server
- **WHEN** the caller queries a package in it
- **THEN** the SDK raises a typed `Problem` with type `unknown-release`

### Requirement: Windows KB lookup
Each SDK SHALL accept a KB number with or without the `KB` prefix and return the KB's fixes and its transitive replacements.

#### Scenario: KB prefix is optional
- **GIVEN** the known KB
- **WHEN** the caller requests it as `KB<n>` and as `<n>`
- **THEN** both results are identical

#### Scenario: Transitive replacements in order
- **GIVEN** the known KB with a replacement chain
- **WHEN** the caller requests its replacements
- **THEN** the SDK returns the expected KBs with their depths, nearest first

### Requirement: Response metadata
Each SDK SHALL expose response headers and status codes through its raw response method.

#### Scenario: Second identical request is a cache hit
- **GIVEN** the full fixture server with Redis running
- **WHEN** the caller makes the same request twice through the raw response method
- **THEN** both responses carry `X-Feed-Generation` and the second carries `X-Cache: hit`

#### Scenario: Revalidation returns not modified
- **GIVEN** a first response with an `ETag`
- **WHEN** the caller repeats the request with that value in `If-None-Match`
- **THEN** the SDK reports status `304`

### Requirement: Unloaded feed
Each SDK SHALL surface requests to a feed that has no published data as a typed `Problem` with type `feed-not-loaded`.

#### Scenario: OVAL request while OVAL is not loaded
- **GIVEN** the partial fixture server, where the `oval` feed is not loaded
- **WHEN** the caller queries an OVAL endpoint
- **THEN** the SDK raises a typed `Problem` with type `feed-not-loaded`
