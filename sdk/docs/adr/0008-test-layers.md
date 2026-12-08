# ADR-0008: Two test layers: contract tests against Prism, integration tests against a fixture stack

- Status: Accepted, amended by ADR-0013, ADR-0017, ADR-0018 and ADR-0021
- Date: 2026-11-20

## Context

Generated SDKs can compile and still be wrong: wrong parameter encoding, missed headers, untyped errors, responses that do not parse. Two different questions need answers:

1. Does each SDK send requests and parse responses the way the contract says? (Contract)
2. Does each SDK work against the real server with known data? (Integration)

A mock server answers the first, cheaply. It cannot answer the second, because it returns example or invented data and cannot show server behaviour such as pagination, `304` on `If-None-Match`, cache headers or `503 feed-not-loaded`.

## Decision

- **Contract layer.** Prism (pinned; from npm by lockfile since ADR-0018) serves the original 3.1 `spec/upstream/openapi.yaml`. Each SDK calls every operation it exposes with valid inputs and must parse the response. Run on every pull request.
- **Integration layer.** `test/compose.yaml` runs the pinned server image against PostgreSQL restored from the pinned `fixtures.dump`, plus Redis. A second API instance points at a database where one feed is not loaded. Each SDK runs every scenario in `test/scenarios.yaml`. Run on every pull request.
- **Shared scenario list.** `test/scenarios.yaml` lists scenario IDs. Expected values come from `test/fixtures/expected.yaml`, so no language hardcodes them. `make scenarios-check` fails if any SDK is missing a scenario.
- **Examples are tests.** Each `examples/<lang>/kb-superseded` program runs in the integration job as scenario `example.kb-superseded`.

Tests against real upstream vulnerability data stay in the server repo's weekly smoke test, not here.

## Consequences

- The server must publish `fixtures.dump` and its image on each release (`DEPENDENCIES.md`).
- Adding a scenario means five implementations. That cost is intended: the five SDKs stay at the same level of coverage.
