# SPEC-001: Spec pipeline (pin, check, derive)

Status: Design reference
Related: ADR-0002, ADR-0005, ADR-0013, ADR-0014, ADR-0015, ADR-0016

## 1. Purpose

Turn one tagged `d-bryan/vulnfeed` release into the inputs every other step uses: an exact copy of the server's OpenAPI 3.1 document (for contract tests and the changelog), an exact copy of the server's OpenAPI 3.0.3 document (for SDK and doc generation), and the checks that both are fit for generation.

## 2. Capabilities

| Capability | Created by change | Requirements |
|---|---|---|
| `spec-pinning` | `add-spec-pinning` | `openspec/changes/add-spec-pinning/specs/spec-pinning/spec.md`, then `openspec/specs/spec-pinning/spec.md` once archived |
| `spec-subset-rules` | `add-spec-pinning` | `openspec/changes/add-spec-pinning/specs/spec-subset-rules/spec.md`, then `openspec/specs/spec-subset-rules/spec.md` once archived |
| `spec-intake` | `add-spec-intake` | `openspec/changes/add-spec-intake/specs/spec-intake/spec.md`, then `openspec/specs/spec-intake/spec.md` once archived |

## 3. Requirements

Requirements live in OpenSpec, not in this file (ADR-0013). This file holds the durable design the changes and their `design.md` files refer to.

## 4. Design

### 4.1 `spec/spec.lock`

```yaml
server:
  repo: d-bryan/vulnfeed
  source: release
  tag: v0.1.0
  commit: "<40 hex>"
openapi:
  path: spec/upstream/openapi.yaml
  sha256: "<64 hex>"
  info_version: "0.1.0"
openapi30:
  path: spec/upstream/openapi-3.0.yaml
  sha256: "<64 hex>"
roles:
  script:
    path: spec/upstream/roles/10-roles.sh
    sha256: "<64 hex>"
  sql:
    path: spec/upstream/roles/roles.sql
    sha256: "<64 hex>"
images:
  serve:
    name: ghcr.io/d-bryan/vulnfeed
    digest: "sha256:<64 hex>"
  ingest:
    name: ghcr.io/d-bryan/vulnfeed-ingest
    digest: "sha256:<64 hex>"
pinned_at: "2026-11-30"
```

- `openapi` and `openapi30` are the server's `api/openapi.yaml` and `api/openapi-3.0.yaml` at the tagged commit, stored byte for byte under `spec/upstream/`.
- `roles` holds the server's database role setup at the same commit, stored byte for byte under `spec/upstream/roles/`: `deploy/initdb/10-roles.sh`, a wrapper that needs `VULNFEED_INGEST_PASSWORD` and `VULNFEED_SERVE_PASSWORD` and runs `roles.sql` with `psql`, and `deploy/sql/roles.sql`, the role definitions, which grant on the database named by the `psql` variable `DBNAME`. The integration snapshot and stack use both (ADR-0017, SPEC-003 sections 4.4 and 4.4a), so neither needs the server repo after the pin, and a local pin needs no second read of `SERVER_REPO`.
- `make pin` refuses a spec whose `info.version` differs from the tag without its `v`.
- There is no fixture entry. Integration data is built by this repo (ADR-0017).
- Tool versions and the PostgreSQL image digest are not in this file. They live in `tools/versions.env` (SPEC-005 section 4.1).

Pin implementation notes:

- The release must exist: `gh release view <tag> -R d-bryan/vulnfeed`.
- The commit: `gh api repos/d-bryan/vulnfeed/commits/<tag> --jq .sha`.
- The files, at the tagged commit: `gh api -H 'Accept: application/vnd.github.raw' repos/d-bryan/vulnfeed/contents/<path>?ref=<tag>`. The release does not attach the spec files; if a later release does (`DEPENDENCIES.md`, recommended), `make pin` may read the assets instead and check them against the release's `checksums.txt`.
- The image digests: `skopeo inspect` or `$(ENGINE) manifest inspect` on `ghcr.io/d-bryan/vulnfeed:<version>` and `ghcr.io/d-bryan/vulnfeed-ingest:<version>`, where `<version>` is the tag without its `v`. Both packages are private (owner decision, 2026-11-30), so this needs a `podman login ghcr.io` with a token that can read them; without it `make pin` stops and prints that command. CI never runs `make pin`.

#### Local pin (ADR-0014, development only)

`make pin TAG=<tag> SERVER_REPO=<path>` writes a lock with `source: local`:

```yaml
server:
  repo: d-bryan/vulnfeed
  source: local
  tag: v0.2.0
  commit: "<40 hex>"
openapi:
  path: spec/upstream/openapi.yaml
  sha256: "<64 hex>"
  info_version: "0.2.0"
openapi30:
  path: spec/upstream/openapi-3.0.yaml
  sha256: "<64 hex>"
roles:
  script:
    path: spec/upstream/roles/10-roles.sh
    sha256: "<64 hex>"
  sql:
    path: spec/upstream/roles/roles.sql
    sha256: "<64 hex>"
images:
  serve:
    name: localhost/vulnfeed:local
    id: "sha256:<64 hex>"
  ingest:
    name: localhost/vulnfeed-ingest:local
    id: "sha256:<64 hex>"
pinned_at: "2026-11-30"
```

- Each image holds a local image ID (`id`), not a registry `digest`. An image is left out when the container engine has no image named by `SERVER_IMAGE` (default `localhost/vulnfeed:local`) or `SERVER_INGEST_IMAGE` (default `localhost/vulnfeed-ingest:local`), the tags the server's `make image` builds.
- The local path is not recorded.
- Implementation notes: `git -C <path> rev-parse <tag>^{commit}` for the commit, `git -C <path> show <tag>:<file>` for each of the four files, `$(ENGINE) image inspect --format '{{.Id}}' <image>` for each image ID.
- `make check` with `CI=true` and `make release-prep` refuse a lock with `source: local`.

### 4.2 Subset ruleset

Spectral, extending `spectral:oas`, run on `spec/upstream/openapi.yaml`, with one custom rule per requirement of capability `spec-subset-rules`. Each rule has a fixture spec under `spec/rules/testdata/` that breaks it exactly once, and a test asserting the rule fires once. The rules check what the SDKs depend on, worded so that `vulnfeed` v0.1.0 passes (ADR-0015).

| Rule (requirement in `spec-subset-rules`) | Why |
|---|---|
| One tag per operation (`vf-one-tag`) | Tags become API classes. Untagged operations land in a `DefaultApi`. The tags are `cve`, `cpe`, `oval`, `msrc` and `meta`; `meta` holds `health`, `ready` and `listSources`. |
| Stable operation identifiers (`vf-operation-id`) | operationIds become method names in every SDK. `vulnfeed` freezes them in lower camel case (`getCve`, `listOvalByPackage`); acronyms stay allowed. M0 checks the generated method names. |
| Named schemas only (`vf-named-schemas`) | Inline schemas get generated names such as `getCve_200_response`. |
| Named enums only (`vf-named-enums`) | Enums declared outside `components/schemas` get generated names per operation. |
| Camel case path parameters (`vf-camel-path-params`) | `cveID` becomes `cve_i_d` in some generators. URLs do not change when a parameter is renamed. |
| Problem responses for errors (`vf-problem-responses`) | Typed errors in every SDK. Every 4xx, 5xx and `default` response uses `application/problem+json` with `#/components/schemas/ErrorModel`. |
| Nullable values use type lists (`vf-nullable-type-lists`) | A `oneOf` or `anyOf` with a `null` member breaks `typescript-fetch`. Use type lists instead. |
| Supported keywords only (`vf-supported-keywords`) | Disallowed keywords: `$defs`, `if`, `then`, `else`, `prefixItems`, `unevaluatedProperties`, `dependentSchemas`, `dependentRequired`, `contentEncoding`, `contentMediaType`, `webhooks`, `components/pathItems`, and `$ref` siblings other than `description` and `summary`. |

`make pin` rejects a spec only on findings of severity `error`, which every custom rule above uses. Four `spectral:oas` rules that `vulnfeed` v0.1.0 does not meet, and that no SDK depends on, are turned off in `spec/rules/.spectral.yaml`: `openapi-tags` and `operation-tag-defined` (there is no top-level `tags` list; the one-tag rule above covers what the SDKs need), `info-description` and `info-contact`. Remaining `spectral:oas` warnings are printed and do not reject the pin.

The server repo should run the same ruleset in its own CI (`DEPENDENCIES.md`, recommended).

### 4.3 Parity check

`sdktool parity` compares `spec/upstream/openapi.yaml` and `spec/upstream/openapi-3.0.yaml` and fails when they differ in any of:

- the set of paths, and the methods under each path;
- each operation's `operationId`, tags, and parameters (name, location, required);
- each operation's response status codes;
- the set of component schema names.

Each difference is printed with the JSON Pointer of the item in the file that has it. Schema bodies are not compared: the server's conversion legitimately rewrites them (type lists to `nullable`, `examples` to `example`).

### 4.4 Residual list

The 3.0 file must not contain: `openapi: 3.1`, a type array, `const`, a schema level `examples` array, or a numeric `exclusiveMinimum` or `exclusiveMaximum`. Implemented as `sdktool check30`.

### 4.5 Derived file header

```yaml
# Generated by `make spec` from spec/upstream/openapi-3.0.yaml
# Server d-bryan/vulnfeed <tag>, sha256 <hex>. Do not edit.
```

### 4.6 Loss report

Removed by ADR-0016. The server converts its own contract; nothing is converted here.

### 4.7 Pipeline order

`make spec` runs:

1. Hash check of `spec/upstream/openapi.yaml` and `spec/upstream/openapi-3.0.yaml` against `spec/spec.lock`.
2. OpenAPI 3.0 validation of `spec/upstream/openapi-3.0.yaml`.
3. Residual check (section 4.4).
4. Parity check (section 4.3).
5. Write `spec/derived/openapi-3.0.yaml`: the upstream 3.0 file with the header of section 4.5 prepended, otherwise byte identical.

Any failure stops the run before `spec/derived/` changes.

## 5. Answers from M0

- Prism 5.16.0 builds usable mock bodies from `vulnfeed`'s schema-level `examples`; no response-level examples are needed (SPEC-003 section 4.3, `docs/m0-findings.md` section 8).
- `vulnfeed` `v0.1.0` passes the parity and residual checks (sections 4.3 and 4.4) with no finding.
