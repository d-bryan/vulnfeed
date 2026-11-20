# SPEC-004: API reference docs (HTML and AsciiDoc)

Status: Draft for implementation
Related: ADR-0009, ADR-0011, SPEC-002

## 1. Purpose

Publish a full API reference in two formats, HTML and AsciiDoc, generated from the same derived spec as the SDKs, with handwritten sections for what the spec cannot say.

## 2. System names

| Name | What it is |
|---|---|
| the docs step | `make docs` |
| the HTML reference | `docs/api/html/`, written by the `html2` generator |
| the AsciiDoc reference | `docs/api/asciidoc/`, written by the `asciidoc` generator |

## 3. Requirements

| ID | Requirement | Verified by |
|---|---|---|
| DOC-001 | When `make docs` is run, the docs step shall generate the HTML reference from `spec/derived/openapi-3.0.yaml` with the `html2` generator. | CI `generate` job |
| DOC-002 | When `make docs` is run, the docs step shall generate the AsciiDoc reference from `spec/derived/openapi-3.0.yaml` with the `asciidoc` generator. | CI `generate` job |
| DOC-003 | The HTML reference shall document every operation in `spec/upstream/openapi.yaml`, including operations tagged `service`. | sdktool test `TestDocsCoverage` |
| DOC-004 | The AsciiDoc reference shall document every operation in `spec/upstream/openapi.yaml`, including operations tagged `service`. | sdktool test `TestDocsCoverage` |
| DOC-005 | The AsciiDoc reference shall include the four handwritten sections listed in section 4.2. | CI `docs` job renders and searches for each section title |
| DOC-006 | The AsciiDoc reference shall include the current `spec/derived/LOSS_REPORT.adoc`. | CI `docs` job |
| DOC-007 | When the docs step renders the AsciiDoc reference, the docs step shall exit non-zero on any asciidoctor warning. | CI `docs` job |
| DOC-008 | If the HTML reference contains an internal link to a missing anchor, then the docs step shall exit non-zero and print the link. | CI `docs` job |
| DOC-009 | The docs step shall produce byte identical output for identical inputs. | CI `generate` drift check |

## 4. Design

### 4.1 Generator settings

| Target | `additionalProperties` |
|---|---|
| `html2` | `appDescription` from the spec's `info.description`; `packageName` and `pythonPackageName` set to the SDK names in SPEC-002 section 4.5, in case the output shows snippets |
| `asciidoc` | `useMethodAndPath: true`, `useIntroduction: true`, `useTableTitles: true`, `headerAttributes: true`, `skipExamples: false`, `snippetDir` and `specDir` pointing at `docs/asciidoc/includes/` (layout confirmed in M0) |

Both inherit `config/common.yaml` (SPEC-002 section 4.4) but not `config/sdk-common.yaml`, so the operation filter does not apply.

### 4.2 Handwritten AsciiDoc sections

Files in `docs/asciidoc/includes/`, never generated:

| File | Section title | Content |
|---|---|---|
| `intro.adoc` | Introduction | What vulnfeed is, the four feeds, data sources and the attribution notes they require. |
| `generations-and-caching.adoc` | Generations and caching | Feed generations, `X-Feed-Generation`, `X-Cache`, `ETag` and `304` revalidation. |
| `update-channels.adoc` | Update channels | The Redis channels `vf:<feed>:events` and their event payload, as a public contract. |
| `conversion-loss.adoc` | What the 3.0 conversion loses | Includes `spec/derived/LOSS_REPORT.adoc`. |

If a section cannot be placed through `snippetDir` or `specDir`, record it as a candidate in the template override register (SPEC-002 section 4.8) before adding any override.

### 4.3 Checks

- AsciiDoc render: `asciidoctor` (pinned container) renders `docs/api/asciidoc/index.adoc` to a throwaway file with `--failure-level WARN`.
- HTML link check: sdktool or a pinned link checker, internal anchors only.

### 4.4 Hosting

GitHub renders the AsciiDoc reference in the repo. HTML hosting is an open owner decision (`DEPENDENCIES.md`). No hosting workflow until it is decided.

## 5. Open questions (M0)

- The include file names and folder layout the `asciidoc` generator expects with `useIntroduction: true`.
