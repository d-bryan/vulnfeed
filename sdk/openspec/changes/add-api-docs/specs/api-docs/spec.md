# Spec Delta

## Purpose

Defines the API reference generated in HTML and AsciiDoc from the derived spec, and the checks that keep it complete and buildable.

## ADDED Requirements

### Requirement: Two reference formats
`make docs` SHALL write the HTML reference to `docs/api/html/index.html` and the AsciiDoc reference to `docs/api/asciidoc/index.adoc` from `spec/derived/openapi-3.0.yaml`.

#### Scenario: Both formats written
- **WHEN** `make docs` is run
- **THEN** both entry files exist and describe the pinned server release

### Requirement: Complete endpoint coverage
Both references SHALL document every operation in `spec/upstream/openapi.yaml`, including the operations tagged `service`.

#### Scenario: Metrics endpoint documented
- **WHEN** `make docs` is run
- **THEN** both references contain `/metrics`, even though no SDK exposes it

### Requirement: Handwritten sections included
The AsciiDoc reference SHALL include the handwritten sections Introduction, Generations and caching, Update channels, and What the 3.0 conversion loses.

#### Scenario: Rendered sections
- **WHEN** the AsciiDoc reference is rendered
- **THEN** the output contains all four section titles

### Requirement: Current loss report included
The AsciiDoc reference SHALL include the current `spec/derived/LOSS_REPORT.adoc`.

#### Scenario: New loss after a pin
- **GIVEN** a new pin adds one entry to the loss report
- **WHEN** `make docs` is run
- **THEN** the rendered AsciiDoc reference shows that entry

### Requirement: Render warnings fail the build
`make docs` SHALL exit non-zero when rendering the AsciiDoc reference produces any warning.

#### Scenario: Missing include file
- **GIVEN** a handwritten include file was deleted
- **WHEN** `make docs` is run
- **THEN** it exits non-zero and prints the render warning

### Requirement: No broken internal links
`make docs` SHALL exit non-zero and print the link when the HTML reference contains an internal link to a missing anchor.

#### Scenario: Dangling anchor
- **GIVEN** the HTML reference links to an anchor that does not exist
- **WHEN** `make docs` is run
- **THEN** it exits non-zero and prints that link

### Requirement: Docs drift is checked
`make check` SHALL run `make docs` and fail when files under `docs/api/` differ from the commit.

#### Scenario: Stale reference
- **GIVEN** a commit that changed `spec/derived/` but not `docs/api/`
- **WHEN** `make check` is run
- **THEN** it fails and prints the diff
