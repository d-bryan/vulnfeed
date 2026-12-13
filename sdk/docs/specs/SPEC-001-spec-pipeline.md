# SPEC-001: Spec pipeline (pin, check, derive)

Status: Design reference
Related: ADR-0002, ADR-0005, ADR-0021, ADR-0014, ADR-0015, ADR-0016, ADR-0025

## 1. Purpose

Turn the server's spec, taken from the server beside the SDK in the monorepo (workspace intake) or from one tagged `d-bryan/vulnfeed` release, into the inputs every other step uses: an exact copy of the server's OpenAPI 3.1 document (for contract tests and the changelog), an exact copy of the server's OpenAPI 3.0.3 document (for SDK and doc generation), and the checks that both are fit for generation.

## 2. Capabilities

| Capability | Created by change | Requirements |
|---|---|---|
| `spec-pinning` | `add-spec-pinning` | `docs/requirements/spec-pinning.md` |
| `spec-subset-rules` | `add-spec-pinning` | `docs/requirements/spec-subset-rules.md` |
| `spec-intake` | `add-spec-intake` | `docs/requirements/spec-intake.md` |

## 3. Requirements

Requirements live in `docs/requirements/`, not in this file (ADR-0021). This file holds the durable design that the requirements and the design docs in `docs/superpowers/specs/` refer to.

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
images:
  serve:
    name: ghcr.io/d-bryan/vulnfeed
    digest: "sha256:<64 hex>"
  ingest:
    name: ghcr.io/d-bryan/vulnfeed-ingest
    digest: "sha256:<64 hex>"
pinned_at: "2026-11-30"
```

- `openapi` and `openapi30` are the server's `openapi.yaml` and `openapi-3.0.yaml`, stored byte for byte under `spec/upstream/`: from `../server/api/` for a workspace intake, from `api/` at the tagged commit for a release pin. The pin takes the server's API directory as a parameter (`sdktool pin --workspace <dir>`; a release pin reads `api/`).
- The two spec files are the only server files a pin reads (ADR-0022). Until `vulnfeed` v0.1.1 the lock also held the server's PostgreSQL role files under `spec/upstream/roles/`; v0.1.1 has none, and an accepted pin removes a `spec/upstream/roles/` an earlier pin left.
- `make pin` refuses a spec whose `info.version` differs from the tag without its `v`.
- There is no fixture entry. Integration data is built by this repo (ADR-0017).
- Tool versions are not in this file. They live in `tools/versions.env` (SPEC-005 section 4.1).

#### Workspace intake (MR-SDK-020)

`make spec-intake` (`sdktool pin --workspace ../server/api`, add `FROM_HEAD=1` for `--from-head`) reads the server beside the SDK in the same checkout and writes a lock with `source: workspace`:

```yaml
server:
  repo: d-bryan/vulnfeed
  source: workspace
  tag: v0.1.3+0a3515d
  version: "v0.1.3"
  commit: "<40 hex>"
openapi:
  path: spec/upstream/openapi.yaml
  sha256: "<64 hex>"
  info_version: "0.1.1"
openapi30:
  path: spec/upstream/openapi-3.0.yaml
  sha256: "<64 hex>"
images:
  serve:
    name: ghcr.io/d-bryan/vulnfeed
    digest: "sha256:<64 hex>"
  ingest:
    name: ghcr.io/d-bryan/vulnfeed-ingest
    digest: "sha256:<64 hex>"
pinned_at: "2026-12-13"
```

- `commit` is the last commit that changed either spec file: `git log -1 --format=%H HEAD -- ../server/api/openapi.yaml ../server/api/openapi-3.0.yaml`. It is not `HEAD`, because a committed lock cannot hold the SHA of the commit that contains it; with `HEAD`, every commit would make the next intake rewrite the lock and every `SERVER_TAG` (DEV-32, the analogue of the docs sync's DEV-10). `pinned_at` is that commit's date (`git show -s --format=%cs`), so an intake of an unchanged spec rewrites the lock byte for byte.
- `dirty: true` (left out when false) is written when `git status --porcelain` lists either file; the files are then read from the working tree. With `--from-head` they are read with `git show HEAD:<file>` and the lock is never dirty.
- `version` is the highest server release tag merged into `HEAD`: `server/vX.Y.Z` once the server releases from the monorepo, else its legacy unprefixed `vX.Y.Z` tags, which `git tag --merged HEAD --list 'server/v*' 'v*'` lists. Other components' tags (`sdk/v*`, `web/v*`, `charts/v*`) never match. A checkout without tags (a shallow CI clone) fails with a message to fetch them.
- `tag` is what every SDK reports as `SERVER_TAG` (MR-SDK-023): `version` when the spec files at its tag are the files at `commit` (compared by blob ID), else `<version>+<first 7 characters of commit>`, with `-dirty` added for a dirty intake. Until the server's first `server/v*` release, the legacy tag `v0.1.3` holds `api/` at the top, not `server/api/`, so `tag` reads `v0.1.3+<commit>`.
- The spec's `info.version` is recorded and not compared with `version`: the server's spec says `0.1.1` while its latest release is `v0.1.3`.
- `images` are the index digests of `ghcr.io/d-bryan/vulnfeed:<version>` and `ghcr.io/d-bryan/vulnfeed-ingest:<version>`, found as for a release pin. They are kept from the previous lock while its server version (`version`, or `tag` of a release pin) equals the new `version`, so the registry is needed only when the server version moves.
- An unchanged spec adds no API changes block to `CHANGELOG.md` (oasdiff prints only "No changes detected"), so a repeated intake changes nothing.
- After a new server release tag whose spec files are the workspace's, the next intake changes `tag` to the release; until then the lock names the previous release plus the commit.
- `make check` with `CI=true` (`sdktool lock source`) and `make release-prep` accept only a workspace lock without `dirty`; they refuse `source: release` and `source: local` (ADR-0025, amending ADR-0014).

Pin implementation notes:

- The release must exist: `gh release view <tag> -R d-bryan/vulnfeed`.
- The commit: `gh api repos/d-bryan/vulnfeed/commits/<tag> --jq .sha`.
- The files, at the tagged commit: `gh api -H 'Accept: application/vnd.github.raw' repos/d-bryan/vulnfeed/contents/<path>?ref=<tag>`. The release does not attach the spec files; if a later release does (`DEPENDENCIES.md`, recommended), `make pin` may read the assets instead and check them against the release's `checksums.txt`.
- The image digests: `skopeo inspect` or `$(ENGINE) manifest inspect` on `ghcr.io/d-bryan/vulnfeed:<version>` and `ghcr.io/d-bryan/vulnfeed-ingest:<version>`, where `<version>` is the tag without its `v`. The lock records each image's multi-platform index digest: Podman reports the pulled platform's manifest as `.Digest`, so the index is the repository digest whose `manifest inspect` lists the same manifests as the tag. Both packages are public (since 2026-12-10; private from 2026-11-30 until then), so this needs no login. When the registry refuses an anonymous pull, as for a fork whose images are private, `make pin` stops and prints `podman login ghcr.io` with a token that can read them as the fix. CI never runs `make pin`.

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
