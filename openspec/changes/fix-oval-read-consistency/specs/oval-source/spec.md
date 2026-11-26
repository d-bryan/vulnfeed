## ADDED Requirements

### Requirement: OVAL reads see each root from one load
Each OVAL operation SHALL answer from one load of every root it reads: a reload that commits while a request is being answered is either wholly in the answer or not in it at all. No definition SHALL come back without the packages, advisory or references its load stored, and a page that returns a `nextCursor` SHALL hold `limit` items. This makes `02-REQUIREMENTS.md`'s "Readers see a root either old or new" true for OVAL. (FR-007, FR-008, ADR-005)

#### Scenario: Package page during a reload
- **GIVEN** a loaded release with more than one definition affecting a package
- **WHEN** a reload of that release commits while `GET /v1/oval/{family}/{release}/packages/{name}?limit=1` (`listOvalByPackage`) is being answered
- **THEN** the response is 200 with one definition and a `nextCursor`
- **AND** the definition equals the one the same request answers either before or after the reload, with all its affected packages, advisory and references

#### Scenario: CVE lookup during a reload
- **GIVEN** a loaded release with a definition whose advisory names a CVE
- **WHEN** a reload of that release commits while `GET /v1/oval/{family}/{release}/cves/{cveId}` (`listOvalByCve`) is being answered
- **THEN** the response is 200 and its `definitions` equal the answer of the same request either before or after the reload, each definition with all its affected packages and CVEs

#### Scenario: Advisory list built during a reload
- **GIVEN** a loaded release whose advisory list has not been built since its last load
- **WHEN** a reload of that release commits while the first `GET /v1/oval/{family}/{release}/advisories` (`listOvalAdvisories`, page size 25) builds the list
- **THEN** the response is 200 with the first page of the list of either the earlier load or the new one
- **AND** the next request after the reload answers from the new load

### Requirement: An OVAL load with a repeated definition ID fails
A release load SHALL fail before any write, with an error naming the family, the release and the repeated `definitionId`, when a root it would store holds two definitions with the same `definitionId`; the release SHALL keep its earlier definitions. This is new behaviour: upstream stores such a root, while `listOvalByPackage`'s cursors rely on `definitionId` being unique within a root. (ADR-005, ADR-006, BR-004, NFR-006)

#### Scenario: Repeated definition ID
- **GIVEN** a loaded `debian/12`
- **WHEN** the user runs `vulnfeed ingest oval --family debian --release 12` and the feed now holds two definitions with the same ID
- **THEN** the item is recorded `unavailable` with an error naming `debian`, `12` and that definition ID
- **AND** the `debian/12` definitions are those of the earlier load
- **AND** the process exits with code 1 (TEST-011, OVAL case)

#### Scenario: Same ID in two roots
- **GIVEN** a SUSE Enterprise Server 15 feed in which a definition ID appears in two service-pack roots, once in each
- **WHEN** `suse-enterprise-server/15` loads
- **THEN** the load succeeds, because each root holds the ID once

## MODIFIED Requirements

### Requirement: OVAL definitions by CVE
`GET /v1/oval/{family}/{release}/cves/{cveId}` (`listOvalByCve`, tag `oval`) SHALL return an `OvalDefinitions` object whose `definitions` hold every definition of that release whose advisory names the CVE, each once, ordered by `definitionId`. It is not paged; `arch` narrows packages as for `listOvalByPackage`. `cveId` SHALL match `^CVE-\d{4}-\d{4,}$`, else 422 before a read. The answer SHALL hold the definitions upstream's own lookup gives for that release, CVE and arch. (FR-007)

#### Scenario: Known CVE
- **GIVEN** a loaded `redhat/9` with a definition naming `CVE-2024-6387`
- **WHEN** a client calls `GET /v1/oval/redhat/9/cves/CVE-2024-6387`
- **THEN** the response is 200 with that definition, whose advisory lists `CVE-2024-6387`

#### Scenario: Malformed CVE ID
- **WHEN** a client calls `GET /v1/oval/redhat/9/cves/cve-2024-6387`
- **THEN** the response is 422 problem+json

#### Scenario: Unknown CVE
- **WHEN** a client asks a loaded, configured release for a CVE no definition names
- **THEN** the response is 200 with an empty `definitions` list

#### Scenario: Same as upstream
- **GIVEN** fixture loads of a release of every family
- **WHEN** `listOvalByCve` is called for every CVE each root names, with no arch and with each arch the root's packages carry
- **THEN** each answer equals upstream's own lookup for the same release, CVE and arch, deduplicated and ordered by `definitionId`
