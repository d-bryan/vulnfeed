# SPEC-001: Spec pipeline (pin, convert, validate, report)

Status: Draft for implementation
Related: ADR-0001, ADR-0002, ADR-0003, ADR-0005, ADR-0011

## 1. Purpose

Turn one tagged server release into the inputs every other step uses: an exact copy of the server's OpenAPI 3.1 document (for contract tests and the changelog), an OpenAPI 3.0.3 version (for SDK and doc generation), and a report of what the conversion lost.

## 2. System names

| Name | What it is |
|---|---|
| the pin command | `make pin TAG=<server tag>` |
| the fixtures command | `make fixtures` |
| the subset ruleset | `spec/rules/.spectral.yaml`, run by Spectral against the upstream spec |
| the spec pipeline | `make spec` |
| sdktool | `tools/sdktool`, the repo's Go helper (SPEC-005) |

## 3. Requirements

### 3.1 Pinning a server release

| ID | Requirement | Verified by |
|---|---|---|
| SP-001 | When `make pin` is run with a server tag, the pin command shall download `openapi.yaml` from that tag's GitHub release of `d-bryan/vulnerability-feed`. | Manual run in M1; CI `spec` job on pinned state |
| SP-002 | When `make pin` is run with a server tag, the pin command shall resolve the digest of `ghcr.io/d-bryan/vulnerability-feed:<tag>`. | Manual run in M1 |
| SP-003 | When the downloaded `openapi.yaml` passes the subset ruleset, the pin command shall write the server tag, the SHA-256 of `openapi.yaml`, the SHA-256 of the release's `fixtures.dump`, the spec's `info.version` and the image digest to `spec/spec.lock` in the format of section 4.1. | sdktool test `TestLockWrite`; Inspection of `spec/spec.lock` |
| SP-004 | If the downloaded `openapi.yaml` breaks a rule of the subset ruleset, then the pin command shall exit non-zero without changing any committed file. | Pin test with a fixture spec that breaks one rule |
| SP-005 | If the downloaded `openapi.yaml` breaks a rule of the subset ruleset, then the pin command shall print the ID and JSON Pointer of each broken rule. | Same test as SP-004 |
| SP-006 | While a previous `spec/upstream/openapi.yaml` exists, when the pin command accepts a new spec, the pin command shall write the result of `oasdiff breaking <old> <new> --fail-on ERR` to `build/breaking.txt`. | Pin test with two fixture specs |
| SP-007 | While a previous `spec/upstream/openapi.yaml` exists, when the pin command accepts a new spec, the pin command shall add the output of `oasdiff changelog <old> <new> -f markdown` under `## Unreleased` in `CHANGELOG.md`. | Pin test with two fixture specs |
| SP-008 | When the pin command has written `spec/spec.lock`, the pin command shall copy the new spec to `spec/upstream/openapi.yaml` and run the spec pipeline. | Manual run in M1 |
| SP-009 | When `make fixtures` is run, the fixtures command shall download `fixtures.dump` for the tag in `spec/spec.lock` to `test/fixtures/fixtures.dump`. | CI `integration` job |
| SP-010 | If the SHA-256 of the downloaded `fixtures.dump` differs from `spec/spec.lock`, then the fixtures command shall delete the file and exit non-zero. | sdktool test `TestFixtureHashMismatch` |

### 3.2 Subset ruleset

These requirements keep the server spec within what the converter and the generators handle (design reasons in section 4.2).

| ID | Requirement | Verified by |
|---|---|---|
| SP-020 | The subset ruleset shall report an error for each operation that does not have exactly one tag from `cves`, `cpes`, `oval`, `windows`, `feeds`, `service`. | Ruleset test fixture `tags.yaml` |
| SP-021 | The subset ruleset shall report an error for each operation without an `operationId`. | Ruleset test fixture `operation-ids.yaml` |
| SP-022 | The subset ruleset shall report an error for each `operationId` that is not unique or not lower camel case. | Ruleset test fixture `operation-ids.yaml` |
| SP-023 | The subset ruleset shall report an error for each request body or response schema that is an inline object instead of a `$ref` to `components/schemas`. | Ruleset test fixture `inline-schemas.yaml` |
| SP-024 | The subset ruleset shall report an error for each inline `enum` outside `components/schemas`. | Ruleset test fixture `inline-enums.yaml` |
| SP-025 | The subset ruleset shall report an error for each path parameter name that is not lower camel case. | Ruleset test fixture `path-params.yaml` |
| SP-026 | The subset ruleset shall report an error for each 4xx or 5xx response that does not use `application/problem+json` with `$ref: '#/components/schemas/Problem'`. | Ruleset test fixture `problem.yaml` |
| SP-027 | The subset ruleset shall report an error for each 2xx or 304 response that does not declare the headers `ETag`, `X-Cache` and `X-Feed-Generation`. | Ruleset test fixture `headers.yaml` |
| SP-028 | The subset ruleset shall report an error for each `oneOf` or `anyOf` that contains `{type: 'null'}`. | Ruleset test fixture `null-in-oneof.yaml` |
| SP-029 | The subset ruleset shall report an error for each use of a keyword in the disallowed list of section 4.2. | Ruleset test fixture `disallowed.yaml` |
| SP-030 | The subset ruleset shall report an error for each response without an example. | Ruleset test fixture `examples.yaml` |

### 3.3 Conversion and validation

| ID | Requirement | Verified by |
|---|---|---|
| SP-040 | When `make spec` is run, the spec pipeline shall verify the SHA-256 of `spec/upstream/openapi.yaml` against `spec/spec.lock`. | sdktool test `TestLockVerify` |
| SP-041 | If the SHA-256 of `spec/upstream/openapi.yaml` differs from `spec/spec.lock`, then the spec pipeline shall exit non-zero before conversion and print both hashes. | sdktool test `TestLockVerify` |
| SP-042 | When the hash check passes, the spec pipeline shall convert `spec/upstream/openapi.yaml` to OpenAPI 3.0.3 by applying every rule in section 4.3. | Golden tests per rule (SP-052); CI `spec` job |
| SP-043 | When conversion finishes, the spec pipeline shall validate the output with the `spectral:oas` ruleset. | CI `spec` job |
| SP-044 | If validation of the converted output reports an error, then the spec pipeline shall exit non-zero without writing to `spec/derived/`. | Pipeline test with a converter stub that emits invalid output |
| SP-045 | If the converted output contains a construct from the residual list in section 4.4, then the spec pipeline shall exit non-zero and print the JSON Pointer of each occurrence. | sdktool test `TestCheck30` |
| SP-046 | When every check passes, the spec pipeline shall write `spec/derived/openapi-3.0.yaml` starting with the header in section 4.5. | Inspection; CI `spec` drift check |
| SP-047 | When the spec pipeline writes `spec/derived/openapi-3.0.yaml`, the spec pipeline shall write `spec/derived/LOSS_REPORT.md` and `spec/derived/LOSS_REPORT.adoc` listing every lossy change of section 4.3 by JSON Pointer, sorted by pointer. | sdktool golden test `TestLossReport` |
| SP-048 | When a conversion produces no lossy change, the spec pipeline shall write loss reports that state that no information was lost. | sdktool golden test `TestLossReportEmpty` |
| SP-049 | The spec pipeline shall produce byte identical output for identical inputs. | CI `spec` drift check |
| SP-050 | The spec pipeline shall run the converter selected in `tools/versions.env` without callers naming the converter. | Inspection of `Makefile` |
| SP-051 | Where the own converter is selected (ADR-0003), sdktool shall apply each rule of section 4.3. | Golden tests (SP-052) |
| SP-052 | Where the own converter is selected, sdktool shall have one golden test for each rule of section 4.3. | `go test` in `tools/sdktool` |

## 4. Design

### 4.1 `spec/spec.lock`

```yaml
server:
  repo: d-bryan/vulnerability-feed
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

### 4.2 Subset ruleset

Spectral, extending `spectral:oas`, with one custom rule per requirement SP-020 to SP-030. Each rule has a fixture spec under `spec/rules/testdata/` that breaks it exactly once, and a test asserting the rule fires once.

| Requirement | Why |
|---|---|
| SP-020 | Tags become API classes. Untagged operations land in a `DefaultApi`. `service` holds `/healthz`, `/readyz`, `/metrics`. |
| SP-021, SP-022 | operationIds become method names in every SDK. |
| SP-023 | Inline schemas get generated names such as `getCve_200_response`. |
| SP-024 | Named enum types in every SDK. |
| SP-025 | `cveID` becomes `cve_i_d` in some generators. URLs do not change when a parameter is renamed. |
| SP-026 | Typed errors in every SDK. |
| SP-027 | Header scenarios and docs depend on declared headers. |
| SP-028 | Breaks `typescript-fetch` and complicates conversion. Use type arrays instead. |
| SP-029 | Disallowed keywords: `$defs`, `if`, `then`, `else`, `prefixItems`, `unevaluatedProperties`, `dependentSchemas`, `dependentRequired`, `contentEncoding`, `contentMediaType`, `webhooks`, `components/pathItems`, and `$ref` siblings other than `description` and `summary`. |
| SP-030 | Prism serves static examples to the contract suite. |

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

`make spec` runs: hash check (SP-040), convert to `build/openapi-3.0.raw.yaml` (SP-042), validate (SP-043), residual check (SP-045), write derived file with header (SP-046), write loss reports (SP-047). Any failure stops the run before `spec/derived/` changes.

## 5. Open questions

- Does openapi-down-convert 0.14.2 apply C1 to C9 correctly on the real server spec? (M0, decides ADR-0003)
