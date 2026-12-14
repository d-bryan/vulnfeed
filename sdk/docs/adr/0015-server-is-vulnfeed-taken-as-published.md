# ADR-0015: The server is d-bryan/vulnfeed, taken as published

- Status: Superseded by ADR-0025
- Date: 2026-11-30
- Supersedes: ADR-0001

## Context

ADR-0001 made this a separate SDK repo pinned to releases of `d-bryan/vulnerability-feed`. That server has been replaced by `d-bryan/vulnfeed`, a rewrite with its own API: a single Go binary that embeds the vulsio dictionaries and serves CVE, CPE, OVAL and MSRC data from PostgreSQL. It is not a new version of the old server; its operations, tags, error model, paging and data loading all differ.

`vulnfeed` already has a GitHub remote, a `v0.1.0` release and container images, and its own contract rules (server capability `api-contract`): both spec files generated from the registered operations and golden-tested, frozen operation identity, unique schema names, `additionalProperties: true` on every object, nullable arrays, a generic page schema, and problem+json errors. Its release does not attach the spec files or a fixture dump.

The decisions recorded for the old server (D1 to D12, now in `docs/history/`) assumed that the server would change to meet this repo's rules.

## Options

**A. Take `vulnfeed`'s API as it is.** This repo's subset rules, scenarios and names are rewritten to match the published contract. Nothing waits on server API work.

**B. Keep this repo's rules and list server changes as prerequisites.** Plural tags, a `Problem` schema with typed slugs, cache headers, release assets. The SDKs stay closer to the original design, but the pipeline waits on a breaking `vulnfeed` release of a contract it just froze.

**C. Take the API shape, but require release assets and a fixture dump from the server.**

## Decision

Option A (owner, 2026-11-30). The separate-repo decision of ADR-0001 stands; the server and the repo name change.

- The server is `d-bryan/vulnfeed`. The SDK repo is `d-bryan/vulnfeed-sdk`.
- `make pin TAG=<tag>` requires the GitHub release `<tag>` to exist and reads `api/openapi.yaml` (OpenAPI 3.1, the contract) and `api/openapi-3.0.yaml` (OpenAPI 3.0.3, the generation input, ADR-0016) from the commit the tag points to.
- `spec/spec.lock` records the tag, its commit, the SHA-256 of both spec files, `info.version`, the digests of `ghcr.io/d-bryan/vulnfeed` and `ghcr.io/d-bryan/vulnfeed-ingest` for the tag, and the SHA-256 of the server's database role files `deploy/initdb/10-roles.sh` and `deploy/sql/roles.sql`, which `make pin` copies to `spec/upstream/roles/`. It records no fixture asset; integration data is built by this repo (ADR-0017).
- A pin whose `info.version` differs from the tag without its `v` is refused.
- Carried over from the old decision log: D7 (generate from the server's 3.0 file, ADR-0016), D8 (an SDK maps an undeclared problem+json status to the error model where its generator can) and D12 (the version check above). The other items concerned renaming parts of the old server, or headers and enums `vulnfeed` does not have, and are retired.

## Consequences

- The server's images are private on `ghcr.io` (owner decision, 2026-11-30), so `make pin` and `make fixtures` need a `podman login ghcr.io`; CI runs neither. M0 confirmed this decision's premises (`docs/m0-findings.md`).
- No server prerequisite blocks M0 to M6. `DEPENDENCIES.md` lists server work only as recommended: attaching both spec files to each release and adopting this repo's Spectral ruleset in the server's CI.
- The subset rules check what the SDKs depend on, worded so that `vulnfeed` v0.1.0 passes: tags `cve`, `cpe`, `oval`, `msrc`, `meta`; errors as `ErrorModel`; no cache header rule and no response example rule.
- Every SDK scenario names behaviour `vulnfeed` declares: `ErrorModel` statuses instead of problem-type slugs, `cursor` and `nextCursor` paging, the 50-ID batch, MSRC KB supersedence.
- `vulnfeed` handed two of its tests to this repo (its `docs/architecture/09-VALIDATION-PLAN.md`, owner, 2026-11-27): TEST-007, covered by capability `sdk-build-gates`, and TEST-020, covered by capability `contract-testing`.
- Requirements: capabilities `spec-pinning` and `spec-subset-rules` (change `add-spec-pinning`).
