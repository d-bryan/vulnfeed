---
title: Five SDKs generated from one pinned spec
description: What the SDK component does, and the five design choices behind it, each with what it cost.
sidebar:
  order: 5
  label: SDKs
---

`sdk/` holds five client SDKs and two formats of API reference, all generated from the server's spec in this repository, pinned by hash. The SDK folders hold only generated code plus each one's `.openapi-generator-ignore` ([ADR-0005](https://github.com/d-bryan/vulnfeed/blob/4d98a804a23d5812ded8f43cc01c317780928c18/sdk/docs/adr/0005-commit-generated-output-with-drift-checks.md)). A handwritten part of the output is a few sections the AsciiDoc reference pulls in: sources and staleness, paging, errors, and OVAL releases. Nothing is published to a package registry ([README](https://github.com/d-bryan/vulnfeed/blob/4d98a804a23d5812ded8f43cc01c317780928c18/sdk/README.md#api-reference)).

```mermaid
flowchart TB
  rel["server/api/<br/>3.1 + 3.0.3"] -->|make spec-intake| up["spec/upstream/<br/>3.1 + 3.0.3"]
  up -->|make spec| derived["spec/derived/openapi‑3.0.yaml"]
  derived -->|"make generate<br/>openapi‑generator 7.25.0"| sdks["sdk/*: 5 SDKs"]
  derived -->|make docs| docs["HTML + AsciiDoc"]
  up -.->|"Prism mock, CI"| contract["contract tests"]
```

Each SDK ships the same small example, which asks whether a Microsoft KB has been superseded and prints the newest KB that replaces it. Read the five side by side to compare them.

## Five choices and what they cost

### 1. Take the server's API as it is published

The SDK was first planned as its own repository, against an older server that would change to meet the SDK's rules. When `vulnfeed` replaced it, with its own contract already frozen at v0.1.0, I had three options: take the API as published, list server changes as prerequisites, or take the shape but demand release assets and a fixture dump. I took it as published, so nothing here waits on server work ([ADR-0015](https://github.com/d-bryan/vulnfeed/blob/4d98a804a23d5812ded8f43cc01c317780928c18/sdk/docs/adr/0015-server-is-vulnfeed-taken-as-published.md)).

The cost is that the SDK's own rules, scenarios and names were rewritten to match the server. The spec intake and the data snapshot below also pull the server's images from `ghcr.io`. Those are public, so neither needs a registry login, and only a fork with private images needs `podman login ghcr.io` ([README](https://github.com/d-bryan/vulnfeed/blob/4d98a804a23d5812ded8f43cc01c317780928c18/sdk/README.md#testing)). CI reruns the intake on every spec or SDK change (the `contract` workflow), and it never runs the data snapshot.

### 2. Generate from the server's 3.0.3 file, test against 3.1

openapi-generator lists OpenAPI 3.1 support as beta, and it shows: `typescript-fetch` maps a `type: 'null'` inside `oneOf` to a model it never generates, so the output does not compile ([ADR-0002](https://github.com/d-bryan/vulnfeed/blob/4d98a804a23d5812ded8f43cc01c317780928c18/sdk/docs/adr/0002-generate-from-a-converted-openapi-3-0-document.md)). The plan was to convert 3.1 down to 3.0 here. Once the server wrote its own 3.0.3 file, the converter, its nine rules and its loss report all went away ([ADR-0016](https://github.com/d-bryan/vulnfeed/blob/4d98a804a23d5812ded8f43cc01c317780928c18/sdk/docs/adr/0016-generate-from-the-servers-openapi-3-0-document.md)).

Generation runs on 3.0.3; the contract tests still run against the 3.1 file, so meaning lost between the two shows up as a failing test. The cost is that nothing lists what 3.1 says and 3.0 cannot any more. A parity check covers the parts generation depends on: paths, methods, operations, tags, parameters and schema names.

### 3. A pinned generator, and generated code committed

The generator runs as the `openapi-generator-cli` 7.25.0 image, pinned by digest, so no developer needs a JVM to generate ([ADR-0004](https://github.com/d-bryan/vulnfeed/blob/4d98a804a23d5812ded8f43cc01c317780928c18/sdk/docs/adr/0004-pinned-generator-in-a-container.md)). Every generated file is committed, and CI regenerates everything from a clean checkout and fails on any diff ([ADR-0005](https://github.com/d-bryan/vulnfeed/blob/4d98a804a23d5812ded8f43cc01c317780928c18/sdk/docs/adr/0005-commit-generated-output-with-drift-checks.md)).

The cost is large pull requests whenever the spec changes, which is also the point: a reviewer sees exactly what a spec change or a generator upgrade does to each SDK. When generated code is wrong, the fix goes in the first place that can make it, from the server spec through generator options down to template overrides, which come last because they break quietly on upgrades ([ADR-0007](https://github.com/d-bryan/vulnfeed/blob/4d98a804a23d5812ded8f43cc01c317780928c18/sdk/docs/adr/0007-customization-order-of-preference.md)).

### 4. Five targets, each with a reason

| Target | Why |
|---|---|
| TypeScript (fetch) | No runtime dependencies; browsers and Node |
| TypeScript (Angular) | A different idiom (observables, dependency injection); axios was too close to fetch |
| Go | The server's language |
| Java (`native`, Jackson) | The JDK's own HTTP client, so no third-party HTTP library |
| Python | The default upstream generator |

C# and PowerShell would suit the Windows audience of the MSRC data, but each adds a full set of configs, scenarios and CI jobs, so they wait ([ADR-0006](https://github.com/d-bryan/vulnfeed/blob/4d98a804a23d5812ded8f43cc01c317780928c18/sdk/docs/adr/0006-language-targets.md)). The cost of five is that every test scenario is written five times, and `make scenarios-check` fails if any SDK is missing one.

### 5. Contract tests in CI, integration tests on my machine

CI runs each SDK against a Prism mock of the 3.1 contract, pinned at 5.16.0 through a lockfile ([ADR-0018](https://github.com/d-bryan/vulnfeed/blob/4d98a804a23d5812ded8f43cc01c317780928c18/sdk/docs/adr/0018-prism-from-npm-pinned-by-lockfile.md)). A mock answers "does the SDK send and parse what the contract says". It cannot answer "does it work against the real server with real data" ([ADR-0008](https://github.com/d-bryan/vulnfeed/blob/4d98a804a23d5812ded8f43cc01c317780928c18/sdk/docs/adr/0008-test-layers.md)).

For that, `make fixtures` writes two SQLite data directories, a full one and a partial one without OVAL, and `make test-integration` runs every scenario in every SDK against the pinned `serve` image, with each directory mounted read-only. The full directory comes from the pinned ingest image, which takes 13 minutes or more, or with `FROM=<dir>` from a copy of a server export, which takes seconds. A snapshot's identity is a hash of its file list, recorded next to the tests' expected values, so a run on any other snapshot stops before the first test ([ADR-0022](https://github.com/d-bryan/vulnfeed/blob/4d98a804a23d5812ded8f43cc01c317780928c18/sdk/docs/adr/0022-sqlite-data-directory-snapshots.md)). I kept all of this local: the server has no fixture dump and no offline mode, and its NVD CPE feed alone peaked at about 8.7 GiB of memory ([ADR-0017](https://github.com/d-bryan/vulnfeed/blob/4d98a804a23d5812ded8f43cc01c317780928c18/sdk/docs/adr/0017-sdk-built-ingest-snapshot-and-local-integration-tests.md)). The cost is plain: CI never runs the SDKs against a real server. That evidence comes from my local runs before a release.

## Release rules

One version covers all five SDKs. A breaking API change needs a major bump (a minor one before 1.0), any other API change a minor, and tooling alone a patch. release-please takes the bump from the commit types, and `make bump-check` fails the release pull request when that bump is smaller than the contract change requires. release-please owns the version, `CHANGELOG.md` and the tags: it keeps one release pull request open that sets `VERSION` and writes the changelog entry, a job on that pull request runs `make release-pr` to regenerate the SDKs, and `make changelog` posts what the commits do not show (API changes, requirement changes, tooling) as a comment on it. Merging that pull request tags `sdk/vX.Y.Z`, creates its GitHub Release and, through the root release workflow, tags `sdk/go/vX.Y.Z` on the same commit for the Go module. Nothing is published to a package registry ([README](https://github.com/d-bryan/vulnfeed/blob/4d98a804a23d5812ded8f43cc01c317780928c18/sdk/README.md#releases), [ADR-0027](https://github.com/d-bryan/vulnfeed/blob/4d98a804a23d5812ded8f43cc01c317780928c18/sdk/docs/adr/0027-release-please-owns-versions-changelog-and-tags.md)). The compatibility table is generated from the pinned inputs, so it cannot drift.

## Read more

- [All 27 SDK ADRs on GitHub](https://github.com/d-bryan/vulnfeed/blob/4d98a804a23d5812ded8f43cc01c317780928c18/sdk/docs/adr/README.md), with their status and what superseded what.
- [The five specs on GitHub](https://github.com/d-bryan/vulnfeed/blob/4d98a804a23d5812ded8f43cc01c317780928c18/sdk/docs/specs/README.md): the spec pipeline, generation, testing, API docs, and release tooling and CI.
- [The requirements on GitHub](https://github.com/d-bryan/vulnfeed/blob/4d98a804a23d5812ded8f43cc01c317780928c18/sdk/docs/requirements/README.md): one file per capability in `docs/requirements/`, each requirement a `SHALL` sentence with its scenarios.
- [Early change history](https://github.com/d-bryan/vulnfeed/tree/4d98a804a23d5812ded8f43cc01c317780928c18/sdk/docs/history/openspec/changes): every OpenSpec change made until 2026-12-08, archived with its proposal, design and tasks.
