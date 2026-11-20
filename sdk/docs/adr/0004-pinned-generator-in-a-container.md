# ADR-0004: openapi-generator 7.25.0, run from its container image pinned by digest

- Status: Accepted
- Date: 2026-11-20

## Context

openapi-generator needs a JVM. It is distributed as a jar, an npm wrapper, Maven and Gradle plugins, and the official `openapitools/openapi-generator-cli` image.

On 2026-11-20 the latest stable release is 7.25.0 (2026-08-24). The next version, 7.26.0, is described upstream as a minor release with breaking changes.

## Decision

- Use `openapitools/openapi-generator-cli` version 7.25.0, pinned by image digest in `tools/versions.env`.
- Run it through `$(ENGINE)` (`podman` by default, `docker` in CI), mounting the repo at `/local`.
- Upgrades are a deliberate change: bump the version and digest, regenerate, review the diff, and record the tooling change in the changelog (SPEC-005).

## Consequences

- No JVM install on the developer machine for generation. Java is still needed to build and test the Java SDK.
- Every generated file is reproducible from the pinned image, which the drift check relies on (ADR-0005).
- Moving to 7.26.0 or later needs its own review, because of the breaking changes upstream announced.
