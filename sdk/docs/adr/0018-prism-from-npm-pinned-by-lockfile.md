# ADR-0018: Prism from npm, pinned by a lockfile

- Status: Accepted, amended by ADR-0020
- Date: 2026-11-30
- Amends: ADR-0008

## Context

ADR-0008 runs the contract tests against Prism, "pinned by digest", and SPEC-003 section 4.3 planned a compose file running the `stoplight/prism` 5.16.0 image. M0 confirmed Prism's behaviour on `vulnfeed`'s 3.1 contract with the npm package `@stoplight/prism-cli` 5.16.0 (released 2026-07-17). When `add-contract-testing` came to pin the image, Docker Hub had no `5.16.0` tag: the newest image is `5.15.10`, from 2026-04-20. Prism's npm releases and its images are no longer published together.

## Options

1. **Run the npm package**, pinned by an exact version in `test/prism/package.json` and a committed `package-lock.json`, installed with `npm ci` under the Node version `mise.toml` pins.
2. **Use the `5.15.10` image by digest**, keeping the container rule, with a Prism version M0 did not test on the 3.1 file.
3. **Build an image** from the npm package in this repo.

## Decision

Option 1 (`add-contract-testing`, 2026-11-30).

- `test/prism/package.json` depends on exactly `@stoplight/prism-cli` 5.16.0. The lockfile pins every transitive package by integrity hash, which is the same guarantee a digest gives an image.
- `tools/versions.env` records `PRISM_VERSION=5.16.0`; a repocheck test keeps it equal to `package.json`.
- `test/prism/with-mock.sh` starts the mock on `127.0.0.1:4010` from `spec/upstream/openapi.yaml`, runs the contract tests, and stops it on every exit path. There is no compose file for the contract layer.
- Node is already a toolchain of every SDK job (from `mise.toml`), so the contract job needs nothing new.

## Consequences

- The contract layer needs no container engine; the integration layer (ADR-0017) still does.
- Upgrading Prism changes `package.json`, `package-lock.json` and `tools/versions.env` together, and the Prism behaviour SPEC-003 section 4.3 lists is re-checked.
- If Prism publishes a matching image again, moving back to an image is a new ADR, not a silent swap.
