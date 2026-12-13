# Proposal

## Why

Readers need an API reference that matches the SDKs exactly and explains what the `d-bryan/vulnfeed` spec cannot: source states and staleness, paging, the error model, and which OVAL releases are served. This change generates it in HTML and AsciiDoc from the same derived spec (ADR-0009). Milestone M5.

## What Changes

- Add `make docs`, writing `docs/api/html/` and `docs/api/asciidoc/` from `spec/derived/openapi-3.0.yaml`.
- Add five handwritten AsciiDoc sections under `docs/asciidoc/includes/` (SPEC-004 section 4.2).
- Add the render and link checks and the docs drift check to `make check`, and the CI `docs` job.

Out of scope: hosting the HTML (an open owner decision in `DEPENDENCIES.md`), and Markdown, PlantUML or wiki output.

## Capabilities

### New Capabilities
- `api-docs`: the generated HTML and AsciiDoc API reference.

### Modified Capabilities

None.

## Impact

New: `config/docs-html2.yaml`, `config/docs-asciidoc.yaml`, `docs/api/`, `docs/asciidoc/includes/`, `make docs`. Design references: SPEC-004 sections 4.1 to 4.3; ADR-0009.
