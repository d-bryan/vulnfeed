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
| `html2` | `appDescription` set explicitly in `config/docs-html2.yaml` (`vulnfeed` has no `info.description`, so the generator would fall back to its placeholder); `packageName` and `pythonPackageName` set to the SDK names in SPEC-002 section 4.5, in case the output shows snippets |
| `asciidoc` | `useMethodAndPath: true`, `useIntroduction: true`, `useTableTitles: true`, `headerAttributes: true`, `skipExamples: false`, `snippetDir` and `specDir` pointing at `docs/asciidoc/includes/` (layout confirmed in M0) |

Both inherit `config/common.yaml` (SPEC-002 section 4.4) but not `config/sdk-common.yaml`, so the operation filter does not apply and `health` and `ready` are documented.

### 4.2 Handwritten AsciiDoc sections

Files in `docs/asciidoc/includes/`, never generated:

| File | Section title | Content |
|---|---|---|
| `intro.adoc` | Introduction | What `vulnfeed` is (`d-bryan/vulnfeed`), its four sources (CVE, CPE, OVAL, MSRC), the upstream feeds behind them and the attribution notes they require. |
| `sources-and-staleness.adoc` | Sources and staleness | `listSources` and its states (`ok`, `stale`, `unavailable`, `never-loaded`, `disabled`); data changes only when the operator runs `ingest`; a disabled CVE or CPE feed answers empty (or `null`) arrays and empty pages, not errors, while a disabled OVAL family has no configured release and answers `404`. |
| `paging.adoc` | Paging | `limit` and `cursor`, following `nextCursor` until it is absent, and the per-operation limits. |
| `errors.adoc` | Errors | `ErrorModel` on `application/problem+json`: `422` for validation with `errors[]`, `404` for unknown IDs, families and releases, `503` while the database is unreachable. |
| `oval-releases.adoc` | OVAL families and releases | Which family and release values are valid, that only configured releases are served (`404` otherwise), and that version comparison is left to the client. |

The generator has one global include hook, `{specDir}intro.adoc` (written only when the file exists at generation time; otherwise it leaves a "markup not found" comment), plus per-operation `spec.adoc`, `implementation.adoc`, `http-request.adoc` and `http-response.adoc` hooks under `{specDir}` or `{snippetDir}` and the path and method (M0). `intro.adoc` therefore holds the introduction and includes the other four files with relative `include::` lines; no template override is needed.

`specDir` and `snippetDir` are written into `index.adoc` as document attributes holding the path the generator saw, which inside the generator container is not the path from `docs/api/asciidoc/`. The render check therefore sets them on the command line (`asciidoctor -a specDir=../../asciidoc/includes/ -a snippetDir=../../asciidoc/includes/`), which takes precedence over the document's values.

### 4.3 Checks

- AsciiDoc render: `asciidoctor` (pinned container) renders `docs/api/asciidoc/index.adoc` to a throwaway file with `--failure-level WARN`.
- HTML link check: sdktool or a pinned link checker, internal anchors only.

### 4.4 Hosting

GitHub renders the AsciiDoc reference in the repo. HTML hosting is an open owner decision (`DEPENDENCIES.md`). No hosting workflow until it is decided.

## 5. Answers from M0

- Include layout: section 4.2 (`docs/m0-findings.md` section 8).
