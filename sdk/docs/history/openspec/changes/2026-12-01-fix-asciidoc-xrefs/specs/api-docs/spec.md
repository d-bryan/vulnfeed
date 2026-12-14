# Spec Delta

## MODIFIED Requirements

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
