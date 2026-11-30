# spec-subset-rules Specification

## Purpose

Defines the rules the pinned `d-bryan/vulnfeed` OpenAPI 3.1 document must meet before this repo accepts it, so that generation produces usable SDKs.

## Requirements

### Requirement: One tag per operation
The subset rules SHALL report an error for each operation that does not have exactly one tag from `cve`, `cpe`, `oval`, `msrc` and `meta`.

#### Scenario: Untagged operation
- **GIVEN** an operation with no tags
- **WHEN** the subset rules run
- **THEN** an error names the operation's JSON Pointer

#### Scenario: Unknown tag
- **GIVEN** an operation tagged `misc`
- **WHEN** the subset rules run
- **THEN** an error names the operation and the tag

### Requirement: Stable operation identifiers
The subset rules SHALL report an error for each operation whose `operationId` is missing, duplicated or does not match `^[a-z][a-zA-Z0-9]*$`. This is lower camel case, such as `getCve` and `listOvalByPackage`; consecutive capitals for acronyms are allowed.

#### Scenario: Missing operationId
- **GIVEN** an operation without an `operationId`
- **WHEN** the subset rules run
- **THEN** an error names the operation

#### Scenario: Duplicate operationId
- **GIVEN** two operations with `operationId` `getCve`
- **WHEN** the subset rules run
- **THEN** an error names both operations

#### Scenario: Snake case operationId
- **GIVEN** an operation with `operationId` `get_cve`
- **WHEN** the subset rules run
- **THEN** an error names the operation and the `operationId`

#### Scenario: Acronym in operationId
- **GIVEN** an operation with `operationId` `getCVEList`
- **WHEN** the subset rules run
- **THEN** no operation identifier error is reported for it

### Requirement: Named schemas only
The subset rules SHALL report an error for each request body or response schema that is an inline object instead of a `$ref` to `components/schemas`.

#### Scenario: Inline response object
- **GIVEN** a `200` response whose schema is an inline object
- **WHEN** the subset rules run
- **THEN** an error names the response's JSON Pointer

### Requirement: Named enums only
The subset rules SHALL report an error for each `enum` declared outside `components/schemas`.

#### Scenario: Inline enum parameter
- **GIVEN** a query parameter with an inline `enum`
- **WHEN** the subset rules run
- **THEN** an error names the parameter

### Requirement: Camel case path parameters
The subset rules SHALL report an error for each path parameter whose name is not lower camel case.

#### Scenario: Upper case suffix
- **GIVEN** a path parameter named `cveID`
- **WHEN** the subset rules run
- **THEN** an error names the parameter and suggests `cveId`

### Requirement: Problem responses for errors
The subset rules SHALL report an error for each 4xx, 5xx or `default` response that does not use media type `application/problem+json` with the schema `#/components/schemas/ErrorModel`.

#### Scenario: Plain JSON error
- **GIVEN** a `404` response with media type `application/json`
- **WHEN** the subset rules run
- **THEN** an error names the response

### Requirement: Nullable values use type lists
The subset rules SHALL report an error for each `oneOf` or `anyOf` that contains a `type: 'null'` member.

#### Scenario: Null in oneOf
- **GIVEN** a schema `oneOf: [$ref: Cve, {type: 'null'}]`
- **WHEN** the subset rules run
- **THEN** an error names the schema and suggests a type list with `null`

### Requirement: Supported keywords only
The subset rules SHALL report an error for each use of a keyword on the disallowed list in SPEC-001 section 4.2.

#### Scenario: Conditional schema
- **GIVEN** a schema that uses `if` and `then`
- **WHEN** the subset rules run
- **THEN** an error names the schema and the keyword
