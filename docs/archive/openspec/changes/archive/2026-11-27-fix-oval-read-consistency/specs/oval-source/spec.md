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

### Requirement: An OVAL release load replaces that release's definitions
Loading an OVAL release SHALL replace that release's definitions with the upstream feed's current content and leave every other release unchanged. A release that fails to fetch or load SHALL keep its earlier definitions and be recorded `unavailable`, and the run SHALL continue with the next release. A SUSE release's service packs are each replaced on their own. A successful load SHALL leave no stored row whose parent row is gone. (FR-010, ADR-006, BR-004, NFR-006)

#### Scenario: Reload
- **GIVEN** `alpine/3.24` was loaded before
- **WHEN** `vulnfeed ingest oval --family alpine --release 3.24` succeeds
- **THEN** the `alpine/3.24` definitions match the feed's current content
- **AND** the `alpine/3.23` definitions are unchanged

#### Scenario: Missing URL
- **GIVEN** a loaded release whose feed URL now answers 404
- **WHEN** the user runs `vulnfeed ingest oval`
- **THEN** that release's definitions are unchanged and its status is `unavailable` with the error
- **AND** the other releases load
- **AND** the process exits with code 3 (TEST-011, OVAL case; phase 2 gate)

#### Scenario: Insert fails part way
- **GIVEN** a loaded `debian/12`
- **WHEN** a reload of it fails after some of its new definitions were written
- **THEN** its definitions are those of the earlier load
- **AND** its status is `unavailable` with the error

#### Scenario: SUSE service pack fails part way
- **GIVEN** a loaded `suse-enterprise-server/15`
- **WHEN** a reload stores service packs 15 to 15.3 and then fails on 15.4
- **THEN** 15 to 15.3 hold the new definitions and 15.4 to 15.7 the earlier ones
- **AND** the item's status is `unavailable` with the error

#### Scenario: Reload leaves no orphan rows
- **GIVEN** a loaded `redhat/9` whose definitions carry resolutions with components
- **WHEN** `vulnfeed ingest oval --family redhat --release 9` succeeds again
- **THEN** no stored row of the oval schema points at a parent row that is gone, components included (CR-014)
- **AND** every `listOvalByPackage` and `listOvalByCve` answer for `redhat/9` holds the same definitions, with the same components, as before the reload
