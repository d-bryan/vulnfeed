# Design

## Context

See proposal.md for why. SPEC-004 sections 4.1 to 4.3 fix the generator settings, the five handwritten sections and the checks; M0 (`docs/m0-findings.md` section 8) confirmed the AsciiDoc include layout: one global hook, `{specDir}intro.adoc`, which can include the other four files, so no template override is needed. What this change builds on:

- `sdktool render-config` renders `config/common.yaml`, `config/sdk-common.yaml` and `config/sdk-<target>.yaml` for the five SDK targets. The operation filter lives in `sdk-common.yaml`.
- `make generate` runs the pinned generator container over `spec/derived/openapi-3.0.yaml`; `sdktool drift` compares a folder with the commit.
- `tools/versions.env` pins every image by digest.

## Goals / Non-Goals

**Goals:**

- Both references from one `make docs`, reproducible, committed, and drift-checked like the SDKs (ADR-0005).
- Checks that fail on a render warning or a dangling internal link, with the offending text printed.

**Non-Goals:**

- Hosting the HTML (open owner decision, `DEPENDENCIES.md`).
- Styling or templates beyond the generators' defaults.

## Decisions

### D1. Docs targets in `render-config`

`render-config docs-html2` and `render-config docs-asciidoc` merge `config/common.yaml` and `config/docs-<format>.yaml` only, never `sdk-common.yaml`, so the operation filter does not apply and `health` and `ready` are documented (SPEC-004 section 4.1). The SDK targets are unchanged.

### D2. `make docs`

For each format, `make docs` renders the config, empties `docs/api/<format>/` except its `.openapi-generator-ignore`, and runs the pinned generator with `-o /local/docs/api/<format>`. AsciiDoc generation gets `specDir` and `snippetDir` set to `/local/docs/asciidoc/includes/` in `config/docs-asciidoc.yaml`, so the generator finds `intro.adoc` at generation time and writes the `include::` hook. The generator also writes these container paths into `index.adoc` as attributes; the render check overrides them on the command line (SPEC-004 section 4.2), and readers rendering the file elsewhere do the same. Generation output that is not documentation (`.openapi-generator/FILES` and `VERSION` stay, as for the SDKs) is otherwise left as the generator writes it.

### D3. Render check

`make docs` then runs the pinned `asciidoctor` image (`docker.io/asciidoctor/docker-asciidoctor:1.108.1` by digest, released 2026-10-26) on `docs/api/asciidoc/index.adoc` with `--failure-level WARN`, `-a specDir=../../asciidoc/includes/ -a snippetDir=../../asciidoc/includes/`, writing `build/docs/asciidoc.html`. A warning, such as a missing include, makes it exit non-zero and asciidoctor prints it.

### D4. `sdktool docs-check`

A Go subcommand, so no further tool needs pinning, run by `make docs` after the render:

- every `href="#x"` in `docs/api/html/index.html` has an element with `id="x"` or `name="x"`; each missing anchor is printed with the link;
- `build/docs/asciidoc.html` contains the five section titles of SPEC-004 section 4.2.

Endpoint coverage (both references contain `/healthz` and `/readyz` and the pinned release) is a `repocheck` test on the committed `docs/api/`, like the SDK checks.

### D5. The handwritten sections

`docs/asciidoc/includes/intro.adoc` holds the introduction (the four sources, their feeds, the embedded libraries and their licences as `d-bryan/vulnfeed`'s README states them, and NVD's notice that the product uses NVD data but is not endorsed by the NVD) and includes the other four with relative `include::` lines. Facts come from the pinned spec: the five source states of `SourceStatus.status`, the per-operation `limit` maxima (50 for `searchCpes`, `listCpeVendorProducts`, `listCpes` and `listCveIds`; 25 for `listCveAdvisories`, `listCvesByCpe`, `listOvalAdvisories` and `listOvalByPackage`), the error statuses, and the OVAL families of the `family` parameter; the default releases come from the server's `deploy/config.yaml` at the pinned commit.

### D6. Make and CI

`CHECK_TARGETS` gains `docs-check` (`make docs`, then `sdktool drift docs/api`), last, matching the order of the CI jobs. CI gains job `docs` running `make docs-check` with `actions/setup-go` (the generator and asciidoctor run in containers, as in job `generate`).

## Risks / Trade-offs

- [The container paths in `index.adoc` make a plain `asciidoctor index.adoc` miss the includes] → documented in `docs/api/asciidoc/README` through SPEC-004 4.2 and in the repository README, with the command line to use; GitHub's renderer does not process includes at all, so readers there see the generated operation pages without the handwritten sections.
- [html2's output embeds generator scripts and styles] → committed as generated output and drift-checked; nothing is loaded from the network at view time beyond what html2 itself writes.
