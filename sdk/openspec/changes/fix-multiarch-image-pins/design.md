# Design

## Context

See proposal.md (Why). A registry serves a multi-platform tag as an image index (`application/vnd.oci.image.index.v1+json` or `application/vnd.docker.distribution.manifest.list.v2+json`) that lists one manifest per platform. `docker run image@<index digest>` picks the manifest for the host. `docker run image@<manifest digest>` runs that one platform, whatever the host. On the amd64 runners that fails with `exec format error`.

On 2026-12-01 the Docker Hub registry API reported:

| Key | Pinned digest | Is | Tag's index digest |
|---|---|---|---|
| `OPENAPI_GENERATOR_DIGEST` | `sha256:7e9378b5…` | linux/arm64 manifest of `v7.25.0` | `sha256:2ab0a9680222de65dc9d3baf861aa02b99e1b80c211d8221ebf3ae8f8a102524` (amd64, arm64) |
| `OASDIFF_DIGEST` | `sha256:ea90f31b…` | linux/arm64 manifest of `v1.41.0` | `sha256:cb7cd2acde680a724c9d08c27bc687c83628c02c5869ead033b857935fb4e9f4` (amd64, arm64) |
| `ASCIIDOCTOR_DIGEST` | `sha256:0b75447c…` | the index of `1.108.1` (amd64, arm64) | same |
| `POSTGRES_DIGEST` | `sha256:c6993038…` | an index of an earlier build of `18.7-trixie` (8 platforms, amd64 and arm64 included) | `sha256:64c8b0d3…` today |

`POSTGRES_DIGEST` stays as it is. It is a multi-platform index, still pullable, and it is the server deployment's own pin (`add-integration-testing` D1). A newer build of the tag is not a reason to move it.

## Goals / Non-Goals

**Goals:**
- `generate` and `docs` run on the amd64 runners.
- A pin of a single platform's manifest, or of an index without amd64 or arm64, fails `make check` and CI with the key named.

**Non-Goals:**
- Checking that a digest still matches its tag (tags move, and digests are meant not to).
- The ghcr.io server images in `spec/spec.lock`.

## Decisions

### D1: Re-pin to the index digests of the same tags

`OPENAPI_GENERATOR_DIGEST=sha256:2ab0a968…` and `OASDIFF_DIGEST=sha256:cb7cd2ac…`. The tags stay the same, and the arm64 manifest the old digests named is part of each index, so arm64 machines run the same image as before. The generated SDKs and docs must not change: `make generate-check` and `make docs-check` show that on arm64 locally, and the `generate` and `docs` jobs show it on amd64.

### D2: `sdktool image-check` asks the registry

New package `tools/sdktool/internal/imagecheck`:
- **`Pins(env)`:** every `X_IMAGE` with an `X_DIGEST` in `tools/versions.env`, sorted by key.
- **`Client.Check(pin)`:** `GET /v2/<repository>/manifests/<digest>` with the index and manifest media types in `Accept`.
  - On a `401` it follows the registry's `WWW-Authenticate: Bearer realm=…,service=…,scope=…` challenge for an anonymous token and retries. That is how Docker Hub and ghcr.io work.
  - A response with `manifests` is an index; the check then requires `linux/amd64` and `linux/arm64` among its platforms.
  - Anything else is a single-platform manifest.
- **Registry host:** `docker.io` maps to `registry-1.docker.io`; any other registry is used as written. The base URL is a field, so tests point it at an `httptest` server.

`image-check [--env tools/versions.env]` prints one line per finding to stdout, for example `OPENAPI_GENERATOR_DIGEST: docker.io/openapitools/openapi-generator-cli:v7.25.0@sha256:7e93… is a single-platform manifest, not a multi-platform index`. It then fails with `sdktool image-check: tools/versions.env: 1 image pin(s) not multi-platform` (repo-tooling conventions). A registry or network error fails with the key and the error.

### D3: `make images-check` and the CI job `images`

`images-check` is the second entry of `CHECK_TARGETS`, after `branch-check`. The CI job `images` comes second in `ci.yml` and only sets up Go. It needs network access to the registries, which every CI job has, and so does `make check` locally. The check makes four anonymous manifest requests to Docker Hub per run, far below its pull rate limit (manifest requests by digest are not counted as pulls).

SPEC-005:
- section 4.1 says images are pinned by the digest of their multi-platform index, and how to read it (`docker buildx imagetools inspect <image:tag>`, the top-level `Digest`);
- section 4.2 gets an `image-check` row;
- section 4.5 gets an `images` row.

CLAUDE.md's "Pin everything" rule names the index digest.

## Risks / Trade-offs

- [`make check` now needs network access to Docker Hub] → It already does: `make generate` and `make docs` pull the images. A registry outage fails the check with the key and the error, not silently.
- [A registry that answers HEAD only, or another auth scheme] → Both pinned registries (Docker Hub, and ghcr.io if one is added) use the bearer token challenge. Another registry fails loudly and needs a change.
