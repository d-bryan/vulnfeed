---
title: One server contract pins everything downstream
description: How a vulnfeed release reaches the SDKs, the client and the charts, and what breaks when one pin moves alone.
sidebar:
  order: 2
  label: The version contract
---

Every component downstream of the server is tied to one API contract, version 0.1.1 of the server's OpenAPI files, and the repository records that in places a reader can check. The charts run the server's 0.1.3 images, a later release that leaves that API as it was. Nothing floats: no version ranges between the components, no `latest` tags, and each pin moves only when someone moves it on purpose.

## The chain

```mermaid
flowchart TB
  tag["server/api<br/>two spec files"]
  lock["sdk spec.lock<br/>version, commit, hashes"]
  sdks["5 SDKs<br/>SERVER_TAG, SPEC_SHA256"]
  client["web<br/>workspace link to<br/>sdk/typescript-fetch"]
  chart["chart values.yaml<br/>0.1.3 images by digest"]
  tag -->|make spec-intake| lock --> sdks -->|"workspace:*"| client
  tag -->|"0.1.3 images, same API"| chart
```

1. **The server spec.** `vulnfeed spec` writes the 3.1 contract and its 3.0.3 copy from the operations the server registers. Both are committed, and CI fails when either is stale. A second job, `breaking-change`, fails a breaking change to the 3.0.3 file unless `info.version` gets a major bump (the minor, below 1.0.0) ([CONTRIBUTING](https://github.com/d-bryan/vulnfeed/blob/master/server/CONTRIBUTING.md)).
2. **The SDK intake.** `make -C sdk spec-intake` reads the two spec files from `server/api/` in the same checkout, never from a release or a download, and records what it read in `sdk/spec/spec.lock` ([ADR-0025](https://github.com/d-bryan/vulnfeed/blob/master/sdk/docs/adr/0025-monorepo-in-tree-spec-intake.md)). At the commit linked here the lock records server version `v0.1.3`, the tag `v0.1.3+0a3515d`, the commit that last changed the spec files (`0a3515d`), the SHA-256 of both files, `info.version` 0.1.1, and the digests of the server's `serve` and `ingest` images, pinned on 2026-12-13 ([spec.lock](https://github.com/d-bryan/vulnfeed/blob/master/sdk/spec/spec.lock)). The `+0a3515d` says the spec is not exactly a release's: the server's last release is v0.1.3, and the legacy `v0.1.3` tag predates the `server/` layout, so it never counts as a match. The first `server/v*` release whose spec matches gives a plain `vX.Y.Z`. The old check that `info.version` equals the tag no longer applies to an intake, because the spec says 0.1.1 at v0.1.3. A second intake on a committed tree changes nothing, so the lock and the generated constants can sit in one commit with the spec they describe.
3. **The SDK constants.** Every SDK exposes `SERVER_TAG`, `SPEC_SHA256` (the hash of the 3.0.3 file), `SDK_VERSION` and `GENERATOR_VERSION`, so code can ask which contract it was built against ([README](https://github.com/d-bryan/vulnfeed/blob/master/sdk/README.md#contract-version)). `SERVER_TAG` reads `v0.1.3+0a3515d`, a string rather than strict semver. All five SDKs share one version, 0.1.4, generated against API 0.1.1 with openapi-generator 7.25.0 ([compatibility table](https://github.com/d-bryan/vulnfeed/blob/master/sdk/README.md#compatibility), [ADR-0004](https://github.com/d-bryan/vulnfeed/blob/master/sdk/docs/adr/0004-pinned-generator-in-a-container.md)).
4. **The client's link to the SDK.** The SDKs are not on any registry. The client depends on `@d-bryan/vulnfeed-sdk-fetch` as `workspace:*`, so pnpm links it to `sdk/typescript-fetch` in the same repository, and nothing is vendored or packed ([package.json](https://github.com/d-bryan/vulnfeed/blob/master/web/package.json)). The client therefore carries the SDK's `SERVER_TAG`, `v0.1.3+0a3515d`, and runs against vulnfeed v0.1.1 or later. The app's footer prints the four constants, so a screenshot shows which contract it ran against ([README](https://github.com/d-bryan/vulnfeed/blob/master/web/README.md)).
5. **The chart's images.** The server chart's defaults are the published `ghcr.io/d-bryan/vulnfeed:0.1.3` and vulnfeed's demo data image, `vulnfeed-data:0.1.3-demo`, each pinned by its multi-platform index digest ([values.yaml](https://github.com/d-bryan/vulnfeed/blob/master/deploy/charts/vulnfeed/values.yaml)). The local stack still names `localhost/vulnfeed:0.1.3` and `localhost/vulnfeed-data:0.1.3` by tag, because `kind load` keeps the tag but not the index digest. The data image is the `data` stage of the server's [Dockerfile](https://github.com/d-bryan/vulnfeed/blob/master/server/Dockerfile), and the 0.1.3 API is still `info.version` 0.1.1 ([openapi-3.0.yaml](https://github.com/d-bryan/vulnfeed/blob/master/server/api/openapi-3.0.yaml)), so the chart's `appVersion` of 0.1.3 and the SDK's lock (server version v0.1.3, API 0.1.1) describe the same contract ([Chart.yaml](https://github.com/d-bryan/vulnfeed/blob/master/deploy/charts/vulnfeed/Chart.yaml)).

## What breaks when one moves alone

**The server changes its API without a new tag.** The SDK takes it in when someone runs `make -C sdk spec-intake`, which reads the files in the working tree, not a tag; until then it generates from its copy in `sdk/spec/upstream/`. A pull request that changes `server/api/` or `sdk/` runs the intake again in the `contract` workflow (`sdk-regen`) and fails when the committed lock, derived spec or SDKs differ from what it produces. The server's own `breaking-change` job is the guard on the other side, since a breaking change cannot land on `master` without its version bump.

**The server changes its spec and the SDK stays put.** The SDKs keep talking to the old contract. Added fields still decode, because every object schema in both spec files sets `additionalProperties: true`. That keyword is there on purpose: without it the generated Go SDK rejects any field it does not know ([ADR-004](https://github.com/d-bryan/vulnfeed/blob/master/server/docs/architecture/adr/ADR-004-server-emits-openapi-3-0.md)). A breaking change is another matter, and the version rule in step 1 exists so that one always comes with a bump the SDK's next intake will see.

**The SDK is regenerated and the client is not rebuilt.** Nothing is repacked: the client links the SDK's source folder, so a rebuild of the client picks the regenerated SDK up. A client build or image made before the regeneration keeps the old constants, and its footer prints the old `SPEC_SHA256`, which is the quickest way to spot it.

**Someone edits generated SDK code by hand.** CI regenerates every SDK from a clean checkout and fails on any diff ([ADR-0005](https://github.com/d-bryan/vulnfeed/blob/master/sdk/docs/adr/0005-commit-generated-output-with-drift-checks.md)). The fix belongs in the server spec, the generator config or a template, in that order ([ADR-0007](https://github.com/d-bryan/vulnfeed/blob/master/sdk/docs/adr/0007-customization-order-of-preference.md)).

**The intake records an unreleased spec, or a dirty tree.** The first is normal now: the lock's tag reads `vX.Y.Z+<short commit>`. A dirty intake, one run while the spec files have uncommitted changes, marks the lock `dirty` and its tag `-dirty`. CI refuses a lock that is dirty or not from the workspace (`make lock-source CI=true`), and so does `make release-pr`, which regenerates the SDKs on the release pull request ([ADR-0027](https://github.com/d-bryan/vulnfeed/blob/master/sdk/docs/adr/0027-release-please-owns-versions-changelog-and-tags.md)). `make pin TAG=vX.Y.Z` still exists, only to rebuild an SDK from an old server release, and CI refuses its lock as well ([ADR-0025](https://github.com/d-bryan/vulnfeed/blob/master/sdk/docs/adr/0025-monorepo-in-tree-spec-intake.md)).

**The chart's image moves.** The cluster then runs a server whose contract the SDK has not pinned. Nothing in CI catches this across components yet. The published defaults are pinned by digest, so a default only changes with a chart release, but the local stack runs tags, and a tag is weaker than a digest: an image rebuilt under the same tag leaves the chart unchanged, so `helm upgrade` restarts nothing, and which build runs depends on what each node has loaded ([charts README](https://github.com/d-bryan/vulnfeed/blob/master/deploy/README.md#data-the-data-image)). The closest check is `make -C deploy e2e`, which runs the SDK's Go example against the deployed server ([smoke.sh](https://github.com/d-bryan/vulnfeed/blob/master/deploy/scripts/smoke.sh)), and it runs locally.

## The open gap

The weak link is the last one. Each component checks its own side of a pin, and the `contract` workflow reruns the SDK intake and fails when `sdk/spec/upstream/` or the lock differs from `server/api/`. But no CI job compares the chart's image pins with the contract: they move only through the bump pull request that opens after a server or web release (`scripts/bump-images.sh`), so between a release and that merge they can lag. The obvious next step is one check that reads `spec.lock`, the spec files and the chart, and fails when they disagree. It has to compare API versions, not release numbers: today the chart runs 0.1.3 while the lock names server version v0.1.3 and both carry API 0.1.1.
