# SPEC-004: API reference docs (HTML and AsciiDoc)

Status: Design reference
Related: ADR-0009, ADR-0013, SPEC-002

## 1. Purpose

Publish a full API reference in two formats, HTML and AsciiDoc, generated from the same derived spec as the SDKs, with handwritten sections for what the spec cannot say.

## 2. Capabilities

| Capability | Created by change | Requirements |
|---|---|---|
| `api-docs` | `add-api-docs` | `openspec/changes/add-api-docs/specs/api-docs/spec.md`, then `openspec/specs/api-docs/spec.md` once archived |

## 3. Requirements

Requirements live in OpenSpec, not in this file (ADR-0013). This file holds the durable design the changes and their `design.md` files refer to.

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
