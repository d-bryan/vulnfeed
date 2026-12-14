## ADDED Requirements

### Requirement: CPE lists follow every committed insert
`listCpeVendorProducts`, `listCpes` and `searchCpes` SHALL reflect, on the next request, every change to the CPEs that an ingest committed, including a load that is recorded `unavailable` because a step after its insert failed. They SHALL never answer from CPEs that a committed insert has replaced. (FR-006, ADR-005, NFR-008)

#### Scenario: Insert committed, load failed
- **GIVEN** `serve` has answered `GET /v1/cpes/vendor-products` once
- **WHEN** a reload of `vuls` commits CPEs for a new pair and then fails before it records its fetch time, so the load is recorded `unavailable`
- **THEN** the next walk of `GET /v1/cpes/vendor-products` includes the new pair

#### Scenario: Successful load
- **GIVEN** `serve` has answered `GET /v1/cpes/vendor-products` once
- **WHEN** a reload of `vuls` that adds a new pair succeeds
- **THEN** the next walk of `GET /v1/cpes/vendor-products` includes the new pair
