# Proposal

## Why

The AsciiDoc API reference has 23 cross-references with no target: `<<string>>` 20 times, from `List of <<string>>` on every array of strings, and `<<String>>` 3 times, from the inline `status` enums of `HealthStatus`, `ReadyStatus` and `SourceStatus`. Rendered, each is a link to `#string` or `#String` that goes nowhere. `make docs` passes because its link check reads only the HTML reference, and Asciidoctor reports an unresolved reference only at INFO level, below `--failure-level WARN`. Milestone M5 (docs), a follow-up found after M6.

## What Changes

- The AsciiDoc reference writes a cross-reference only when its target is a model section; a list of strings reads `List of string` and an inline enum reads `String`, as plain text.
- `make docs` fails, and prints each link, when the rendered AsciiDoc reference contains an internal link to a missing anchor, as it already does for the HTML reference.
- The first stock template override of the repo, `model.mustache` of the `asciidoc` generator, gets the first row of the template override register in SPEC-002 section 4.8.

Out of scope: the HTML reference (its links already resolve); the empty Contact link in the HTML footer, which comes from the server spec having no `info.contact` (recommended server work, not a template fix); external link checking; any change to the SDKs.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `api-docs`: the requirement "No broken internal links" covers the rendered AsciiDoc reference as well as the HTML reference.

## Impact

New: `templates/docs-asciidoc/model.mustache`. Changed: `config/docs-asciidoc.yaml` (`templateDir`), `sdktool docs-check`, `docs/api/asciidoc/index.adoc` (regenerated), SPEC-002 section 4.8, SPEC-004 sections 4.1 and 4.3, `docs/PROJECT_STRUCTURE.md`. Design references: SPEC-004 section 4.3, ADR-0007.
