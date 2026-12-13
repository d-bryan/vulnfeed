# Spec Delta

## ADDED Requirements

### Requirement: Pair path value limits
`listCpes` SHALL accept `vendor` and `product` of at most 255 characters each, the stored columns' width, and SHALL reject a longer value with 422 problem+json before anything is read; both spec files SHALL carry the limit. A value holding a NUL character or bytes that are not valid UTF-8 SHALL answer 200 with an empty page without reading, since no stored CPE can hold it. A pair with no CPE SHALL leave nothing cached. This is new behaviour. (FR-006, NFR-005)

#### Scenario: Value too long
- **WHEN** a client calls `GET /v1/cpes/<256 characters>/go`
- **THEN** the response is 422 problem+json naming `path.vendor`

#### Scenario: Longest accepted value
- **WHEN** a client calls `listCpes` with a `product` of exactly 255 characters
- **THEN** the response is 200

#### Scenario: Limit in the contract
- **WHEN** the spec is generated
- **THEN** the `vendor` and `product` path parameters of `listCpes` declare `maxLength: 255` in both spec files (TEST-005)

#### Scenario: NUL in a path value
- **WHEN** a client calls `GET /v1/cpes/a%00b/c`
- **THEN** the response is 200 with no items and no `nextCursor`
- **AND** no database read is made and no ERROR line is logged

#### Scenario: Invalid UTF-8 in a path value
- **WHEN** a client calls `GET /v1/cpes/golang/%FF`
- **THEN** the response is 200 with no items and no `nextCursor`
- **AND** no database read is made

#### Scenario: Unknown pairs are not cached
- **GIVEN** a loaded `cpe` schema
- **WHEN** a client lists a pair with no CPE, twice
- **THEN** both answers are empty pages
- **AND** no list is kept for that pair after either request

### Requirement: Search runs within a concurrency bound
At most 2 `searchCpes` requests SHALL rank titles at once. A request that cannot start within 2 seconds SHALL answer 503 problem+json with a `Retry-After` header, and a request whose client has gone SHALL stop ranking. This is new behaviour. (FR-006, NFR-005, `add-cpe-module` O7)

#### Scenario: Bound reached
- **GIVEN** 2 searches are ranking titles
- **WHEN** a third search cannot start within 2 seconds
- **THEN** it answers 503 problem+json with `Retry-After: 1`
- **AND** its body says the search is busy, naming no host, role or password

#### Scenario: Slot frees in time
- **GIVEN** 2 searches are ranking titles
- **WHEN** a third search arrives and one of the two finishes within 2 seconds
- **THEN** the third search answers 200

#### Scenario: Client goes away
- **GIVEN** a search is ranking titles
- **WHEN** its client disconnects
- **THEN** the ranking stops before scanning every title, and its slot is freed

#### Scenario: Contract unchanged
- **WHEN** the spec is generated
- **THEN** `searchCpes` declares the same responses as before: 422, 500 and 503
