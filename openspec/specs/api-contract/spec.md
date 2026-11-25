# api-contract Specification

## Purpose

Defines the OpenAPI contract that the SDK repo generates from: the two committed spec files, their equality with what `serve` publishes, and the conventions every operation and schema follows so the contract stays stable and SDK-friendly.

## Requirements

### Requirement: Two spec versions from one API
The system SHALL describe its API as OpenAPI 3.1 in `openapi.yaml` and as OpenAPI 3.0.3 in `openapi-3.0.yaml`, both generated from the same registered operations. Neither file SHALL be edited by hand. (FR-012, ADR-004)

#### Scenario: Versions in the files
- **WHEN** `vulnfeed spec` has run
- **THEN** `api/openapi.yaml` declares `openapi: 3.1.0`
- **AND** `api/openapi-3.0.yaml` declares `openapi: 3.0.3`
- **AND** both list the same paths and operation IDs

### Requirement: Served spec equals the committed spec
`serve` SHALL publish the contract at `GET /openapi.yaml` and `GET /openapi-3.0.yaml`, byte-identical to the files `vulnfeed spec` writes from the same build. (FR-012)

#### Scenario: 3.1 file
- **WHEN** a client requests `GET /openapi.yaml` from a running `serve`
- **THEN** the response is 200
- **AND** the body is byte-identical to `api/openapi.yaml` written by the same binary

#### Scenario: 3.0.3 file
- **WHEN** a client requests `GET /openapi-3.0.yaml`
- **THEN** the response is 200
- **AND** the body is byte-identical to `api/openapi-3.0.yaml` written by the same binary

### Requirement: Committed spec is current
The repository SHALL commit both spec files, and CI on every pull request to `master` SHALL regenerate them and fail on any difference. (NFR-001, CON-006)

#### Scenario: Stale committed spec
- **WHEN** a pull request changes an operation but not the committed spec files
- **THEN** the CI spec-diff job fails and names the differing file (TEST-005)

### Requirement: Operation identity
Every operation SHALL have an explicit, unique `operationId` in lower camel case and exactly one tag. (ADR-004, 06-ARCHITECTURE.md API surface)

#### Scenario: Health operation
- **WHEN** the spec is generated
- **THEN** `GET /healthz` has `operationId: health` and the single tag `meta`

#### Scenario: Missing operation ID is rejected
- **WHEN** an operation is registered without an explicit `operationId` or without a tag
- **THEN** `vulnfeed spec` fails with an error naming the method and path
- **AND** writes no file

### Requirement: Schema names are unique
Every named schema SHALL be unique across the API. Two distinct response or request types that would get the same schema name SHALL make `vulnfeed spec` and `serve` fail at startup rather than reuse or rename a schema. (ADR-003)

#### Scenario: Name collision
- **WHEN** two different types named `Reference` are registered by two operations
- **THEN** `vulnfeed spec` fails with an error naming `Reference`

### Requirement: Object schemas allow additional properties
Every object schema in both spec files SHALL declare `additionalProperties: true`, so that an SDK generated from an older spec accepts response fields added later. (ADR-004, NFR-001, spike S2 decision D1)

#### Scenario: Every component object is open
- **WHEN** the spec is generated
- **THEN** every schema under `components.schemas` with `type: object` has `additionalProperties: true` in both files

### Requirement: Arrays are nullable
Every array schema SHALL be nullable: `nullable: true` in 3.0.3 and a type list that includes `"null"` in 3.1. An empty or absent list MAY be sent as `null`. (ADR-004, spike S2 decision D2)

#### Scenario: Page items
- **WHEN** an operation returns a page type
- **THEN** its `items` property is required and nullable in both files

### Requirement: Generic page schema
A paged response SHALL use one generic page shape with a required `items` array and an optional string `nextCursor`, and its schema SHALL be named `Page` followed by the item type's name, such as `PageString` or `PageCve`. (ADR-005, spike S2)

#### Scenario: Page of strings
- **WHEN** an operation returns a page of strings
- **THEN** its 200 response references the component `PageString`
- **AND** `PageString` has `items` (required) and `nextCursor` (optional, string)

### Requirement: Clean response bodies
Responses SHALL carry no `$schema` property and no `Link` header describing the schema. (ADR-004)

#### Scenario: Health response
- **WHEN** a client calls `GET /healthz`
- **THEN** the JSON body has no `$schema` property
- **AND** the response has no `Link` header

### Requirement: Errors are problem+json
Every error response SHALL use media type `application/problem+json` (RFC 9457) and reference one shared, named problem schema in both spec files. (06-ARCHITECTURE.md, FR-001)

#### Scenario: Unknown path
- **WHEN** a client requests `GET /v1/does-not-exist`
- **THEN** the response is 404 with `Content-Type: application/problem+json`
- **AND** the body has `status: 404` and a `title`

#### Scenario: Shared error schema
- **WHEN** the spec is generated
- **THEN** each operation's error response references the same problem schema under `components.schemas`

### Requirement: Contract version
`info.version` SHALL be a semantic version, changed only by a deliberate edit committed together with the regenerated spec. (NFR-001, ADR-004)

#### Scenario: Version is semver
- **WHEN** the spec is generated
- **THEN** `info.version` matches `MAJOR.MINOR.PATCH` with an optional pre-release suffix

### Requirement: Only contract routes are served
Apart from the API operations, `serve` SHALL serve only the four OpenAPI documents (`/openapi.yaml`, `/openapi-3.0.yaml` and their `.json` forms). Framework documentation and schema routes SHALL return 404. This is new behaviour. (ADR-004, ADR-008)

#### Scenario: Docs UI is off
- **WHEN** a client requests `GET /docs` or `GET /schemas/HealthStatus.json`
- **THEN** the response is 404 problem+json

### Requirement: Default server URL
Both spec files SHALL list one server, `http://127.0.0.1:8080`, the default listen address, so generated SDKs default to it. This is new behaviour; the configured listen address does not change it. (ADR-008, A-006, spike S2 finding 7)

#### Scenario: Servers entry
- **WHEN** the spec is generated
- **THEN** `servers` holds exactly one entry with `url: http://127.0.0.1:8080`
