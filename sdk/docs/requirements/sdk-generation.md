# sdk-generation

## Purpose

Defines how the five client SDKs are generated from the derived OpenAPI 3.0 spec and what every generated SDK contains.

## Requirements

### Requirement: Generate every SDK
`make generate` SHALL write the five SDK targets listed in SPEC-002 section 4.1 to `<target>/` from `spec/derived/openapi-3.0.yaml`.

#### Scenario: All targets
- **GIVEN** `spec/derived/openapi-3.0.yaml` exists
- **WHEN** `make generate` is run
- **THEN** each of `typescript-fetch/`, `typescript-angular/`, `go/`, `java/` and `python/` is regenerated

### Requirement: Generate one SDK
`make generate LANG=<target>` SHALL regenerate only `<target>/`.

#### Scenario: Only Go
- **GIVEN** all SDK folders exist
- **WHEN** `make generate LANG=go` is run
- **THEN** only files under `go/` can change

#### Scenario: Unknown target
- **GIVEN** no target named `rust`
- **WHEN** `make generate LANG=rust` is run
- **THEN** it exits non-zero and lists the valid targets

### Requirement: Stale files are removed
Before generating a target, `make generate` SHALL remove every file in its output folder except `.openapi-generator-ignore`, so files the spec no longer produces disappear.

#### Scenario: Removed model
- **GIVEN** `go/` contains a model file for a schema that the spec no longer defines
- **WHEN** `make generate LANG=go` is run
- **THEN** that file no longer exists

### Requirement: Generation failures name the target
If the generator fails for a target, `make generate` SHALL exit non-zero and name that target.

#### Scenario: Invalid target config
- **GIVEN** `codegen/config/sdk-java.yaml` sets an unknown library
- **WHEN** `make generate` is run
- **THEN** it exits non-zero and the output names `java`

### Requirement: Operations grouped by tag
Each generated SDK SHALL expose one API class or module for each of the tags `cve`, `cpe`, `oval`, `msrc` and `meta`.

#### Scenario: MSRC operations
- **GIVEN** the spec has the operations `getKbSupersedence` and `getMsrcVulnerability` tagged `msrc`
- **WHEN** the SDKs are generated
- **THEN** each SDK has an MSRC API class or module holding exactly those two operations

#### Scenario: Meta operations
- **GIVEN** the spec has the operation `listSources` tagged `meta`
- **WHEN** the SDKs are generated
- **THEN** each SDK has a meta API class or module that holds `listSources`

### Requirement: Package version follows VERSION
Each generated SDK SHALL declare the value of `VERSION` as its package version.

#### Scenario: Version 0.1.0
- **GIVEN** `VERSION` contains `0.1.0`
- **WHEN** the SDKs are generated
- **THEN** each `package.json`, `java/pom.xml` and `python/pyproject.toml` declares `0.1.0`
- **AND** the Go SDK's generated `README.md` states `0.1.0`

### Requirement: No foreign CI files
Each generated SDK folder SHALL contain no CI configuration file and no `git_push.sh`.

#### Scenario: Generator default files
- **GIVEN** a generator that writes `.travis.yml` and `git_push.sh` by default
- **WHEN** that SDK is generated
- **THEN** neither file exists in its folder

### Requirement: No generated test stubs
Each generated SDK folder SHALL contain no generated test stubs.

#### Scenario: Python SDK
- **WHEN** the Python SDK is generated
- **THEN** `python/` contains no generated test module

### Requirement: Generated API documentation
Each generated SDK whose generator writes Markdown documentation SHALL include it for its API classes and models; an SDK whose generator writes none is listed in the SDKs section of `README.md` with that reason.

#### Scenario: Model docs
- **WHEN** the SDKs are generated
- **THEN** the `typescript-fetch`, `go`, `java` and `python` folders each contain `docs/ErrorModel.md`

#### Scenario: Generator without Markdown docs
- **GIVEN** the `typescript-angular` generator writes no Markdown documentation
- **WHEN** the SDKs section of `README.md` is read
- **THEN** it lists `typescript-angular` with that reason and points to the API reference of capability `api-docs`

### Requirement: Java SDK uses the JDK HTTP client
The Java SDK SHALL send requests with the JDK's own HTTP client, with no third party HTTP client library among its dependencies.

#### Scenario: HTTP dependencies
- **WHEN** the Java SDK is generated
- **THEN** `java/pom.xml` lists no OkHttp or Apache HttpClient dependency

### Requirement: TypeScript SDKs are ES modules
Both TypeScript SDKs SHALL build to ES modules whose relative imports carry `.js` extensions.

#### Scenario: Built output
- **WHEN** the fetch SDK is built
- **THEN** its output uses `import` statements with `.js` extensions on relative paths

### Requirement: Typed error access
Each generated SDK SHALL offer one documented way to obtain, from any failed call whose response is `application/problem+json`, the HTTP status and the body as the SDK's `ErrorModel`, including for a status the operation does not declare.

#### Scenario: Declared not found
- **GIVEN** a call to `getCve` answered `404` with an `ErrorModel` body
- **WHEN** the caller handles the failure in the SDK's documented way
- **THEN** it obtains status `404` and an `ErrorModel` whose `title` and `detail` hold the body's values

#### Scenario: Undeclared status
- **GIVEN** a call to `getCve` answered `418`, a status the operation does not declare, with an `ErrorModel` body
- **WHEN** the caller handles the failure in the SDK's documented way
- **THEN** it obtains status `418` and an `ErrorModel` with the body's `title`

#### Scenario: Body that is not a problem
- **GIVEN** a call answered `502` with a plain text body
- **WHEN** the caller handles the failure in the SDK's documented way
- **THEN** it obtains status `502` and no `ErrorModel`, without a second error being raised

### Requirement: Go module path
The Go SDK's `go.mod` SHALL declare the module `github.com/d-bryan/vulnfeed-sdk/sdks/go`.

#### Scenario: Module line after generation
- **WHEN** the Go SDK is generated
- **THEN** the first line of `go/go.mod` is `module github.com/d-bryan/vulnfeed-sdk/sdks/go`
- **AND** no file under `go/` contains `GIT_USER_ID` or `GIT_REPO_ID`

### Requirement: Reproducible SDKs
`make generate` SHALL produce byte identical SDK folders for identical inputs.

#### Scenario: Regeneration from a clean checkout
- **GIVEN** a clean checkout
- **WHEN** `make generate` is run
- **THEN** `git diff` reports no change under the five SDK directories

### Requirement: SDK drift is checked
`make check` SHALL run `make generate` and fail when files under the five SDK directories (`typescript-fetch/`, `typescript-angular/`, `go/`, `java/`, `python/`) differ from the commit.

#### Scenario: Hand edited SDK file
- **GIVEN** a commit that edits a file under `go/` by hand
- **WHEN** `make check` is run
- **THEN** it fails and prints the diff
