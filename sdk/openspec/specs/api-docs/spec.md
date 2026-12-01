# api-docs Specification

## Purpose

Defines the API reference generated in HTML and AsciiDoc from the derived spec, and the checks that keep it complete and buildable.

## Requirements

### Requirement: Two reference formats
`make docs` SHALL write the HTML reference to `docs/api/html/index.html` and the AsciiDoc reference to `docs/api/asciidoc/index.adoc` from `spec/derived/openapi-3.0.yaml`.

#### Scenario: Both formats written
- **WHEN** `make docs` is run
- **THEN** both entry files exist and describe the pinned server release

### Requirement: Complete endpoint coverage
Both references SHALL document every operation in `spec/upstream/openapi.yaml`, including `health` and `ready`.

#### Scenario: Probe endpoints documented
- **WHEN** `make docs` is run
- **THEN** both references contain `/healthz` and `/readyz`, even though no SDK exposes them

### Requirement: Handwritten sections included
The AsciiDoc reference SHALL include the handwritten sections Introduction, Sources and staleness, Paging, Errors, and OVAL families and releases.

#### Scenario: Rendered sections
- **WHEN** the AsciiDoc reference is rendered
- **THEN** the output contains all five section titles

### Requirement: Render warnings fail the build
`make docs` SHALL exit non-zero when rendering the AsciiDoc reference produces any warning.

#### Scenario: Missing include file
- **GIVEN** a handwritten include file was deleted
- **WHEN** `make docs` is run
- **THEN** it exits non-zero and prints the render warning

### Requirement: No broken internal links
`make docs` SHALL exit non-zero and print the link when the HTML reference or the rendered AsciiDoc reference contains an internal link to a missing anchor.

#### Scenario: Dangling anchor
- **GIVEN** the HTML reference links to an anchor that does not exist
- **WHEN** `make docs` is run
- **THEN** it exits non-zero and prints that link

#### Scenario: Dangling AsciiDoc cross-reference
- **GIVEN** `docs/api/asciidoc/index.adoc` contains a cross-reference such as `<<string>>` for which no section or anchor exists
- **WHEN** `make docs` is run
- **THEN** it exits non-zero and prints the link `#string` of the rendered AsciiDoc reference

#### Scenario: Primitive types are not cross-referenced
- **GIVEN** the derived spec has a property that is an array of strings and a property that is an inline string enum
- **WHEN** `make docs` is run
- **THEN** `docs/api/asciidoc/index.adoc` writes their types as plain text, `List of string` and `String`, and contains no cross-reference to `string` or `String`

### Requirement: Docs drift is checked
`make check` SHALL run `make docs` and fail when files under `docs/api/` differ from the commit.

#### Scenario: Stale reference
- **GIVEN** a commit that changed `spec/derived/` but not `docs/api/`
- **WHEN** `make check` is run
- **THEN** it fails and prints the diff
