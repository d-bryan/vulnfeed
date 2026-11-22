# SPEC-001: Spec pipeline (pin, convert, validate, report)

Status: Design reference
Related: ADR-0001, ADR-0002, ADR-0003, ADR-0005, ADR-0013, ADR-0014

## 1. Purpose

Turn one tagged server release into the inputs every other step uses: an exact copy of the server's OpenAPI 3.1 document (for contract tests and the changelog), an OpenAPI 3.0.3 version (for SDK and doc generation), and a report of what the conversion lost.

## 2. Capabilities

| Capability | Created by change | Requirements |
|---|---|---|
| `spec-pinning` | `add-spec-pinning` | `openspec/changes/add-spec-pinning/specs/spec-pinning/spec.md`, then `openspec/specs/spec-pinning/spec.md` once archived |
| `spec-subset-rules` | `add-spec-pinning` | `openspec/changes/add-spec-pinning/specs/spec-subset-rules/spec.md`, then `openspec/specs/spec-subset-rules/spec.md` once archived |
| `spec-conversion` | `add-spec-conversion` | `openspec/changes/add-spec-conversion/specs/spec-conversion/spec.md`, then `openspec/specs/spec-conversion/spec.md` once archived |

## 3. Requirements

Requirements live in OpenSpec, not in this file (ADR-0013). This file holds the durable design the changes and their `design.md` files refer to.

## 4. Design

### 4.1 `spec/spec.lock`

```yaml
server:
  repo: d-bryan/vulnerability-feed
  source: release
  tag: v0.1.0
openapi:
  path: spec/upstream/openapi.yaml
  sha256: "<64 hex>"
  info_version: "0.1.0"
fixtures:
  asset: fixtures.dump
  sha256: "<64 hex>"
image:
  name: ghcr.io/d-bryan/vulnerability-feed
  digest: "sha256:<64 hex>"
pinned_at: "2026-11-20"
```

Tool versions and image digests are not in this file. They live in `tools/versions.env` (SPEC-005 section 4.1). `fixtures.dump` is not committed; `test/fixtures/fixtures.dump` is in `.gitignore`.

Pin implementation notes: release assets come from `gh release download <tag> -R d-bryan/vulnerability-feed -p openapi.yaml -p fixtures.dump`; the image digest from `skopeo inspect` or `$(ENGINE) manifest inspect`.

#### Local pin (ADR-0014, development only)

`make pin TAG=<tag> SERVER_REPO=<path>` writes a lock with `source: local`:

```yaml
server:
  repo: d-bryan/vulnerability-feed
  source: local
  tag: v0.3.0
  commit: "<40 hex>"
openapi:
  path: spec/upstream/openapi.yaml
  sha256: "<64 hex>"
  info_version: "0.3.0"
image:
  name: localhost/vulnfeed:dev
  id: "sha256:<64 hex>"
pinned_at: "2026-11-22"
```

- There is no `fixtures` entry; `make fixtures` refuses a local lock until `DECISIONS_NEEDED.md` D3 is decided.
- `image` holds a local image ID (`id`), not a registry `digest`, and is left out when the container engine has no image named by `SERVER_IMAGE` (default `localhost/vulnfeed:dev`, the tag the server's `make image` builds).
- The local path is not recorded.
- Implementation notes: `git -C <path> rev-parse <tag>^{commit}` for the commit, `git -C <path> show <tag>:api/openapi.yaml` for the file, `$(ENGINE) image inspect --format '{{.Id}}' <image>` for the image ID.
- `make check` with `CI=true` and `make release-prep` refuse a lock with `source: local`.

### 4.2 Subset ruleset

Spectral, extending `spectral:oas`, with one custom rule per requirement of capability `spec-subset-rules`. Each rule has a fixture spec under `spec/rules/testdata/` that breaks it exactly once, and a test asserting the rule fires once.

| Rule (requirement in `spec-subset-rules`) | Why |
|---|---|
| One tag per operation | Tags become API classes. Untagged operations land in a `DefaultApi`. `service` holds `/healthz`, `/readyz`, `/metrics`. |
| Stable operation identifiers | operationIds become method names in every SDK. Acronyms are allowed (`getCVE`, `listCVEsOfCPE`) because the server's operationIds are frozen in that form; M0 checks that each generator turns them into idiomatic names (`get_cve`, `GetCVE`). |
| Named schemas only | Inline schemas get generated names such as `getCve_200_response`. |
| Named enums only | Named enum types in every SDK. |
| Camel case path parameters | `cveID` becomes `cve_i_d` in some generators. URLs do not change when a parameter is renamed. |
| Problem responses for errors | Typed errors in every SDK. |
| Declared cache headers | Header scenarios and docs depend on declared headers. |
| Nullable values use type lists | Breaks `typescript-fetch` and complicates conversion. Use type arrays instead. |
| Supported keywords only | Disallowed keywords: `$defs`, `if`, `then`, `else`, `prefixItems`, `unevaluatedProperties`, `dependentSchemas`, `dependentRequired`, `contentEncoding`, `contentMediaType`, `webhooks`, `components/pathItems`, and `$ref` siblings other than `description` and `summary`. |
| Examples on every response | Prism serves static examples to the contract suite. Only responses with a body are checked; a `304` has none. |

The server repo should run the same ruleset in its own CI (`DEPENDENCIES.md`).

### 4.3 Conversion rules (3.1 to 3.0.3)

| Rule | 3.1 | 3.0.3 | Lossy |
|---|---|---|---|
| C1 | `openapi: 3.1.x` | `openapi: 3.0.3` | No |
| C2 | `type: [T, 'null']` | `type: T` plus `nullable: true` | No |
| C3 | `const: v` | `enum: [v]` | No |
| C4 | Numeric `exclusiveMinimum: n` | `minimum: n`, `exclusiveMinimum: true` | No |
| C5 | Numeric `exclusiveMaximum: n` | `maximum: n`, `exclusiveMaximum: true` | No |
| C6 | Schema `examples: [a, b]` | `example: a` | Yes, later examples dropped |
| C7 | `$ref` with `description` or `summary` siblings | `$ref` alone | Yes |
| C8 | `info.license.identifier` | removed, `name` and `url` kept | Yes |
| C9 | `info.summary` | removed | Yes |

ADR-0003 decides which tool applies them: openapi-down-convert 0.14.2 by default, `sdktool convert` as the fallback.

### 4.4 Residual list

The converted output must not contain: `openapi: 3.1`, a type array, `const`, a schema level `examples` array, or a numeric `exclusiveMinimum` or `exclusiveMaximum`. Implemented as `sdktool check30`.

### 4.5 Derived file header

```yaml
# Generated by `make spec` from spec/upstream/openapi.yaml
# Server release <tag>, sha256 <hex>. Do not edit.
```

### 4.6 Loss report format

One table, grouped by rule (C6 to C9), rows sorted by JSON Pointer:

```
| Pointer | Rule | Lost |
|---|---|---|
| /components/schemas/CveDetail/properties/nvd | C7 | description "NVD part of the combined view" |
```

The `.adoc` version holds the same rows in AsciiDoc table syntax and is included by the AsciiDoc docs (SPEC-004).

### 4.7 Pipeline order

`make spec` runs: hash check, convert to `build/openapi-3.0.raw.yaml`, validate, residual check, write the derived file with its header, write the loss reports. Any failure stops the run before `spec/derived/` changes.

## 5. Open questions

- Does openapi-down-convert 0.14.2 apply C1 to C9 correctly on the real server spec? (M0, decides ADR-0003)
