# ADR-0001: Separate SDK repo, pinned to one server release

- Status: Superseded by ADR-0015 and ADR-0025
- Date: 2026-11-20

## Context

`d-bryan/vulnerability-feed` serves an HTTP API described by `api/openapi.yaml` (OpenAPI 3.1). This repo produces client SDKs and API reference docs from that document.

The SDKs could live in the server repo (`sdk/` folder) or in their own repo.

## Options

**A. `sdk/` folder in the server repo.** A spec change and its SDK update land in one commit. The server module and its CI grow a JVM, Node, Python and Java toolchain that the server does not need.

**B. Separate repo that consumes a tagged server release.** The server stays unaware of its clients. The SDK repo shows contract versioning: which server release each SDK was built from, and what changed between releases.

## Decision

Option B. The repo is `d-bryan/vulnerability-feed-sdk`.

The SDK repo consumes three assets from one tagged server release, all recorded in `spec/spec.lock`:

| Asset | Pinned by |
|---|---|
| `openapi.yaml` (OpenAPI 3.1) | Server tag plus SHA-256 |
| `fixtures.dump` (PostgreSQL dump of the server's fixture data) | Server tag plus SHA-256 |
| Server container image `ghcr.io/d-bryan/vulnerability-feed` | Image digest |

`make pin TAG=<server tag>` is the only way these change (SPEC-001).

## Consequences

- The server repo must publish these assets on each release. That work is listed as a prerequisite in `DEPENDENCIES.md`.
- Every SDK change can be traced to a server tag, which drives the compatibility table and the changelog (SPEC-005).
- Server changes reach the SDKs only when someone runs `make pin`. That delay is intended.
