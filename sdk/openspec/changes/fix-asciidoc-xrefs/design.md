# Design

## Context

See proposal.md (Why). The cross-references come from one line of the stock `asciidoc` template `model.mustache` of openapi-generator 7.25.0 (the image pinned in `tools/versions.env`), line 23, the type cell of a model property:

```
| {{#isModel}}<<{{ dataType }}>>{{/isModel}} {{^container}}{{^allowableValues}} {{^isModel}}{{ dataType }}{{/isModel}}{{/allowableValues}}{{#allowableValues}}{{^allowableValues.empty}}<<{{ dataType }}>>{{/allowableValues.empty}}{{/allowableValues}} {{/container}} {{#isContainer}} of <<{{complexType}}>>{{/isContainer}}
```

Two branches write a cross-reference whatever the target is: `{{#allowableValues}}` writes `<<{{dataType}}>>` for every enum property, and `{{#isContainer}}` writes `<<{{complexType}}>>` for every container. A section exists only for component schemas. The derived spec has no enum component today: its three enum properties (`status` of `HealthStatus`, `ReadyStatus` and `SourceStatus`) are inline, and its arrays hold strings or component references.

The current checks (SPEC-004 section 4.3): Asciidoctor renders with `--failure-level WARN`, but it logs an unresolved cross-reference only as INFO, and only with `-v`. `sdktool docs-check` runs the anchor check on `docs/api/html/index.html` only. In the rendered page `build/docs/asciidoc.html` each unresolved reference becomes `<a href="#string">[string]</a>`; that page has 177 internal links, and the 23 to `#string` and `#String` are its only dangling ones.

## Goals / Non-Goals

**Goals:**
- The rendered AsciiDoc reference has no internal link without a target, and `make docs` keeps it that way.
- The regenerated `docs/api/asciidoc/index.adoc` changes on exactly the 23 lines that carry the broken references.

**Non-Goals:**
- Cross-references written by `index.mustache` (parameter, body and return types) and `param.mustache`. They resolve today; the new check fails if a later spec makes one dangle, and that is the time to override them.
- Any change to the `html2` reference or its config.

## Decisions

### D1: Override `model.mustache`, changing only line 23

ADR-0007 puts template overrides last, so the earlier levels were tried first:

| Level | Why it cannot fix this |
|---|---|
| Server spec | The spec is correct: an array of strings and an inline enum are valid OpenAPI. Nothing to recommend. |
| Config options | None of the `asciidoc` generator's options (`config-help -g asciidoc` at 7.25.0: metadata, header, layout, sorting, example and include directory options) controls cross-references. |
| Mappings | `typeMappings` changes the type name written, not whether `<<>>` is written around it. |
| Normalizer | No rule turns a primitive into a model, and doing so would change the generated SDKs' contract if shared. |
| Supporting files | A supporting file adds output; it cannot change how a model table is written. |

Two non-generator alternatives were rejected: post-processing `index.adoc` with `sed` edits a generated file outside the generator (CLAUDE.md hard rule), and a handwritten include defining `[[string]]` and `[[String]]` anchors would invent a "string" section that does not describe anything.

The override copies `model.mustache` from the 7.25.0 image (`author template -g asciidoc`) to `templates/docs-asciidoc/model.mustache` and changes line 23 only:

- Enum branch: `<<{{dataType}}>>` when the property is a component reference (`ref` is set), `{{dataType}}` as plain text otherwise.
- Container branch: `<<{{complexType}}>>` when the items are a component reference (`items.ref` is set), `{{complexType}}` as plain text otherwise.

The test is "is a `$ref`" because every component schema gets a `[#Name]` section, and only components do. Found while applying: for the `asciidoc` generator at 7.25.0, `items.isModel` and `items.isPrimitiveType` are false for both `string` items and referenced model items (the generator declares no language primitives), while `items.ref` holds `#/components/schemas/<Name>` for exactly the referenced ones. A first attempt with `items.isModel` turned all 63 valid `List of <<Model>>` cross-references into plain text; the 23-line diff check in tasks.md caught it.

The `isModel` branch for a plain model reference is unchanged. `config/docs-asciidoc.yaml` gains `templateDir: templates/docs-asciidoc`, the same key the SDK configs use (`sdktool render-config` already passes it through). The directory is named after the config file, as `templates/<target>/` is for the SDKs.

SPEC-002 section 4.8 gets the register's first row: target `asciidoc`, path `templates/docs-asciidoc/model.mustache`, copied from openapi-generator 7.25.0, the reason above, and the requirement "No broken internal links" of `api-docs` with its tests.

### D2: Check the rendered AsciiDoc page, not the AsciiDoc source

`sdktool docs-check` already receives the rendered page (`--rendered build/docs/asciidoc.html`) for the section check. It runs the existing anchor check on that page too, and reports its findings against that file, the same way as for the HTML reference.

Alternatives:
- `asciidoctor -v --failure-level INFO`: fails on every INFO message, not just unresolved references, and its message names the AsciiDoc reference id, not the link.
- Parsing `<<id>>` and anchors in `index.adoc`: would reimplement Asciidoctor's id rules (`[#id]`, `[[id]]`, generated section ids). The rendered HTML is what readers follow, so it is the thing to check.

### D3: Tests

- `tools/sdktool/main_test.go`: `docs-check` given a clean HTML page and a rendered page with `href="#string"` and no such id exits 1, prints the link, and names the rendered file (scenario "Dangling AsciiDoc cross-reference"). The anchor function itself is already covered by `internal/docscheck`.
- `tools/sdktool/repocheck/docs_test.go`: the committed `docs/api/asciidoc/index.adoc` contains `List of string` and no `<<string>>` or `<<String>>` (scenario "Primitive types are not cross-referenced").
- `make docs` running `docs-check` on the real rendered page is the end-to-end check; `make docs-check` then catches a committed reference that differs from the regenerated one.

## Risks / Trade-offs

- [The override drifts from upstream on a generator upgrade] → The register row names the upstream version; ADR-0007 already requires reviewing the register before every upgrade, and the new link check fails if an upgraded template brings back dangling references.
- [A later spec adds a referenced enum component, which D1 links through `ref` without an example in today's spec] → Component enums get a section like any component schema, so the link resolves; if it does not, the link check fails `make docs`.
- [Plain `string` reads differently from the HTML reference] → The HTML reference already writes primitive types as plain text; the two formats now agree.
