# pagination Specification

## Purpose

How every paged operation takes `limit` and `cursor`, answers one page of a fixed-order set, walks that set once, and keeps cursors usable while the data changes underneath. Each source's paged operations follow it.

## Requirements

### Requirement: Page size
Every paged operation SHALL have a page size, which is both the default and the maximum `limit`: 50 for lists of IDs and 25 for lists of full objects. A `limit` below 1 or above the page size SHALL be answered with 422 problem+json. (ADR-005)

#### Scenario: Default limit
- **WHEN** a client calls `GET /v1/cves/ids` without `limit` and more than 50 IDs exist
- **THEN** the response is 200 with exactly 50 items and a `nextCursor`

#### Scenario: Limit above the page size
- **WHEN** a client calls `GET /v1/cves/ids?limit=51`
- **THEN** the response is 422 problem+json naming the `limit` query parameter (TEST-012)

#### Scenario: Limit below one
- **WHEN** a client calls `GET /v1/cves/advisories/cisco?limit=0`
- **THEN** the response is 422 problem+json

### Requirement: Cursor
A paged response SHALL carry `nextCursor` when items remain after it, and omit it on the last page. A request whose `cursor` is a `nextCursor` SHALL return the items that follow the last item of the page that gave it. A cursor is an opaque string; one the operation cannot read SHALL be answered with 422 problem+json. (ADR-005)

#### Scenario: Last page
- **WHEN** a page holds the last item of the set
- **THEN** the response has no `nextCursor`

#### Scenario: Empty set
- **WHEN** a paged operation has no items to return
- **THEN** the response is 200 with no items and no `nextCursor`

#### Scenario: Malformed cursor
- **WHEN** a client calls `GET /v1/cves/ids?cursor=%%%`
- **THEN** the response is 422 problem+json naming the `cursor` query parameter

### Requirement: Full walk returns each item once
Following `nextCursor` from the first page to the last SHALL return every item of the set exactly once, in the operation's fixed order, while the data does not change. (FR-003, ADR-005)

#### Scenario: Cursor walk
- **GIVEN** a loaded source with more items than one page holds
- **WHEN** a client follows `nextCursor` from the first page of each paged operation until none is returned
- **THEN** each item of the set appears exactly once, in the operation's order (TEST-012)

### Requirement: Cursors survive a re-ingest
A cursor SHALL stay usable after the data behind its operation changes: the next request SHALL return the items that now follow the cursor's position in the fixed order, without an error. (ADR-005)

#### Scenario: Re-ingest during a walk
- **GIVEN** a client holds a `nextCursor` and the source is then re-ingested
- **WHEN** the client requests the next page with that cursor
- **THEN** the response is 200 with the items that follow the cursor's position in the new data

### Requirement: Lists follow the latest load
After an ingest changes a source's data, that source's paged operations SHALL reflect the change on the next request, without restarting `serve`. (ADR-005, NFR-008)

#### Scenario: New CVE after a load
- **GIVEN** `serve` has answered `GET /v1/cves/ids` once
- **WHEN** an ingest adds a CVE and a client walks `GET /v1/cves/ids` again
- **THEN** the walk includes the new CVE
