## ADDED Requirements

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

## MODIFIED Requirements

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
