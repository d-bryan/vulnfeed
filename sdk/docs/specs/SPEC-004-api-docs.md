# SPEC-004: API reference docs (HTML and AsciiDoc)

Status: Design reference
Related: ADR-0009, ADR-0021, SPEC-002

## 1. Purpose

Publish a full API reference in two formats, HTML and AsciiDoc, generated from the same derived spec as the SDKs, with handwritten sections for what the spec cannot say.

## 2. Capabilities

| Capability | Created by change | Requirements |
|---|---|---|
| `api-docs` | `add-api-docs` | `docs/requirements/api-docs.md` |

## 3. Requirements

Requirements live in `docs/requirements/`, not in this file (ADR-0021). This file holds the durable design that the requirements and the design docs in `docs/superpowers/specs/` refer to.

## 4. Design

### 4.1 Generator settings

| Target | `additionalProperties` |
|---|---|
| `html2` | `infoEmail: ""`, which keeps the generator's own address out of the page (`vulnfeed` has no `info.contact`); `packageName` and `pythonPackageName` set to the SDK names in SPEC-002 section 4.5, in case the output shows snippets. `appDescription` is not set: without `info.description` openapi-generator 7.25.0 writes its placeholder whatever the setting says (found in M5; recommended server work in `DEPENDENCIES.md`) |
| `asciidoc` | `useMethodAndPath: true`, `useIntroduction: true`, `useTableTitles: true`, `headerAttributes: true`, `skipExamples: false`, `infoEmail: ""`, `snippetDir` and `specDir` set to `/local/docs/asciidoc/includes/`, the path inside the generator container (layout confirmed in M0). Outside `additionalProperties`, `templateDir: codegen/templates/docs-asciidoc` holds one template override, `model.mustache`, which cross-references a property type only when it is a component schema (SPEC-002 section 4.8) |

Both inherit `codegen/config/common.yaml` (SPEC-002 section 4.4) but not `codegen/config/sdk-common.yaml`, so the operation filter does not apply and `health` and `ready` are documented: `sdktool render-config docs-html2` and `docs-asciidoc` merge two layers, not three.

### 4.2 Handwritten AsciiDoc sections

Files in `docs/asciidoc/includes/`, never generated:

| File | Section title | Content |
|---|---|---|
| `intro.adoc` | Introduction | What `vulnfeed` is (`d-bryan/vulnfeed`), its four sources (CVE, CPE, OVAL, MSRC), the upstream feeds behind them and the attribution notes they require. |
| `sources-and-staleness.adoc` | Sources and staleness | `listSources` and its states (`ok`, `stale`, `unavailable`, `never-loaded`, `disabled`); data changes only when the operator runs `ingest`; a disabled CVE or CPE feed answers empty (or `null`) arrays and empty pages, not errors, while a disabled OVAL family has no configured release and answers `404`. |
| `paging.adoc` | Paging | `limit` and `cursor`, following `nextCursor` until it is absent, and the per-operation limits. |
| `errors.adoc` | Errors | `ErrorModel` on `application/problem+json`: `422` for validation with `errors[]`, `404` for unknown IDs, families and releases, `503` while the server cannot read its published data (an unreadable data file, or one in a schema the build does not read; ADR-0022). |
| `oval-releases.adoc` | OVAL families and releases | Which family and release values are valid, that only configured releases are served (`404` otherwise), and that version comparison is left to the client. |

The generator has one global include hook, `{specDir}intro.adoc` (written only when the file exists at generation time; otherwise it leaves a "markup not found" comment), plus per-operation `spec.adoc`, `implementation.adoc`, `http-request.adoc` and `http-response.adoc` hooks under `{specDir}` or `{snippetDir}` and the path and method (M0). `intro.adoc` therefore holds the introduction and includes the other four files with relative `include::` lines; no template override is needed. It has no heading of its own: the generator writes `== Introduction` (`useIntroduction`) and includes the file below it.

`specDir` and `snippetDir` are written into `index.adoc` as document attributes holding the path the generator saw, which inside the generator container is not the path from `docs/api/asciidoc/`. The render check therefore sets them on the command line (`asciidoctor -a specDir=../../asciidoc/includes/ -a snippetDir=../../asciidoc/includes/`), which takes precedence over the document's values.

### 4.3 Checks

- AsciiDoc render: `asciidoctor` (`docker.io/asciidoctor/docker-asciidoctor:1.108.1`, pinned by digest in `tools/versions.env`) renders `docs/api/asciidoc/index.adoc` to `build/docs/asciidoc.html` with `--failure-level WARN`; a missing include fails it. The generator's hook for `intro.adoc` is optional, so a missing introduction raises no warning; the section check below catches it.
- `sdktool docs-check`: every internal link of `docs/api/html/index.html` and of the rendered `build/docs/asciidoc.html` has its anchor, and the rendered AsciiDoc has the five section titles (ignoring section numbers). The rendered page is checked rather than `index.adoc` because Asciidoctor reports an unresolved `<<id>>` only at INFO level with `-v`, below `--failure-level WARN`, and renders it as a link to `#id`.
- `make docs-check` (in `make check`, CI job `sdk-docs`): `make docs`, then `sdktool drift docs/api`. `tools/sdktool/repocheck/docs_test.go` checks that both references document `/healthz`, `/readyz` and the pinned release, and that the AsciiDoc reference writes primitive types such as `List of string` without a cross-reference.

### 4.4 Hosting

GitHub renders the AsciiDoc reference in the repo. HTML hosting is an open owner decision (`DEPENDENCIES.md`). No hosting workflow until it is decided.

## 5. Answers from M0

- Include layout: section 4.2 (`docs/m0-findings.md` section 8).
