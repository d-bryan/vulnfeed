# ADR-0009: API reference docs in HTML and AsciiDoc only

- Status: Accepted
- Date: 2026-11-20

## Context

openapi-generator's documentation generators are `asciidoc`, `cwiki`, `dynamic-html`, `html`, `html2`, `markdown` (beta), `openapi`, `openapi-yaml` and `plantuml` (beta).

## Decision

- **HTML:** `html2` (STABLE, "Generates a static HTML file"). The older `html` generator is not used.
- **AsciiDoc:** `asciidoc` (STABLE), with handwritten sections included through its `snippetDir` and `specDir` options rather than template overrides.
- Both are generated from the derived 3.0 file, the same input as the SDKs.
- Both document every endpoint, including `/healthz`, `/readyz` and `/metrics`. The operation filter that removes those from the SDKs (SPEC-002) does not apply to docs.
- Markdown, PlantUML and Confluence wiki output are out of scope.

Each SDK still generates its own Markdown docs (`apiDocs`, `modelDocs`), because those describe language methods, not the API.

## Consequences

- No beta generators in the docs pipeline.
- GitHub renders AsciiDoc in the repo. The HTML needs hosting to be viewed in a browser. Where it is hosted is an open decision in `DEPENDENCIES.md`.
