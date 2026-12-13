---
title: One server contract pins everything downstream
description: How a vulnfeed release reaches the SDKs, the client and the charts, and what breaks when one pin moves alone.
sidebar:
  order: 2
  label: The version contract
---

Every piece downstream of the server is pinned to one API contract, `vulnfeed` v0.1.1, and each repo records that pin in a place a reader can check. The charts run the server's 0.1.3 images, a later release that leaves that API as it was. Nothing floats: no version ranges between the repos, no `latest` tags, and each pin moves only when someone moves it on purpose.

## The chain

```mermaid
flowchart TB
  tag["vulnfeed v0.1.1<br/>two spec files"]
  lock["sdk spec.lock<br/>tag, commit, hashes"]
  sdks["5 SDKs<br/>SERVER_TAG, SPEC_SHA256"]
  tgz["client vendor/<br/>sdk‑fetch‑0.1.4.tgz"]
  chart["chart values.yaml<br/>0.1.3 images by digest"]
  tag -->|make pin| lock --> sdks -->|pnpm sdk:pack| tgz
  tag -->|"0.1.3 images, same API"| chart
```

1. **The server tag.** `vulnfeed spec` writes the 3.1 contract and its 3.0.3 copy from the operations the server registers. Both are committed, and CI fails when either is stale. A second job, `breaking-change`, fails a breaking change to the 3.0.3 file unless `info.version` gets a major bump (the minor, below 1.0.0) ([CONTRIBUTING](https://github.com/d-bryan/vulnfeed/blob/1c430a10c4ace64474ac90b512fef7efec606239/server/CONTRIBUTING.md)).
2. **The SDK pin.** `make pin TAG=v0.1.1` requires the GitHub release to exist and reads only the two spec files, from the commit the tag points to. A pin whose `info.version` differs from the tag is refused ([ADR-0015](https://github.com/d-bryan/vulnfeed/blob/1c430a10c4ace64474ac90b512fef7efec606239/sdk/docs/adr/0015-server-is-vulnfeed-taken-as-published.md), [ADR-0022](https://github.com/d-bryan/vulnfeed/blob/1c430a10c4ace64474ac90b512fef7efec606239/sdk/docs/adr/0022-sqlite-data-directory-snapshots.md)). At the SDK commit linked here, `spec/spec.lock` records tag `v0.1.1` at server commit `5dc2f2b`, the SHA-256 of both spec files, `info.version` 0.1.1, and the digests of the server's `serve` and `ingest` images, re-pinned on 2026-12-11 ([spec.lock](https://github.com/d-bryan/vulnfeed/blob/1c430a10c4ace64474ac90b512fef7efec606239/sdk/spec/spec.lock)). The server has released v0.1.2 and v0.1.3 since, both with `info.version` 0.1.1, so the SDK stays on v0.1.1: the contract is the same file, and a pin of v0.1.3 would be refused because its `info.version` differs from the tag.
3. **The SDK constants.** Every SDK exposes `SERVER_TAG`, `SPEC_SHA256` (the hash of the 3.0.3 file), `SDK_VERSION` and `GENERATOR_VERSION`, so code can ask which contract it was built against ([README](https://github.com/d-bryan/vulnfeed/blob/1c430a10c4ace64474ac90b512fef7efec606239/sdk/README.md#contract-version)). All five SDKs share one version, 0.1.4, generated against API 0.1.1 with openapi-generator 7.25.0 ([compatibility table](https://github.com/d-bryan/vulnfeed/blob/1c430a10c4ace64474ac90b512fef7efec606239/sdk/README.md#compatibility), [ADR-0004](https://github.com/d-bryan/vulnfeed/blob/1c430a10c4ace64474ac90b512fef7efec606239/sdk/docs/adr/0004-pinned-generator-in-a-container.md)).
4. **The client's tarball.** The SDKs are not on any registry, so the client vendors `@d-bryan/vulnfeed-sdk-fetch` as a `pnpm pack` tarball in `vendor/`, and `package.json` depends on that file. `pnpm sdk:pack` rebuilds it from a sibling SDK checkout ([package.json](https://github.com/d-bryan/vulnfeed/blob/1c430a10c4ace64474ac90b512fef7efec606239/web/package.json)). The tarball, `d-bryan-vulnfeed-sdk-fetch-0.1.4.tgz`, carries `SERVER_TAG` v0.1.1, and the client runs against vulnfeed v0.1.1 or later. The app's footer prints the four constants, so a screenshot shows which contract it ran against ([README](https://github.com/d-bryan/vulnfeed/blob/1c430a10c4ace64474ac90b512fef7efec606239/web/README.md)).
5. **The chart's images.** The server chart's defaults are the published `ghcr.io/d-bryan/vulnfeed:0.1.3` and vulnfeed's demo data image, `vulnfeed-data:0.1.3-demo`, each pinned by its multi-platform index digest ([values.yaml](https://github.com/d-bryan/vulnfeed/blob/1c430a10c4ace64474ac90b512fef7efec606239/deploy/charts/vulnfeed/values.yaml)). The local stack still names `localhost/vulnfeed:0.1.3` and `localhost/vulnfeed-data:0.1.3` by tag, because `kind load` keeps the tag but not the index digest. The data image is the `data` stage of the server's [Dockerfile](https://github.com/d-bryan/vulnfeed/blob/1c430a10c4ace64474ac90b512fef7efec606239/server/Dockerfile), and the 0.1.3 API is still `info.version` 0.1.1 ([openapi-3.0.yaml](https://github.com/d-bryan/vulnfeed/blob/1c430a10c4ace64474ac90b512fef7efec606239/server/api/openapi-3.0.yaml)), so the chart's `appVersion` of 0.1.3 and the SDK's pin of v0.1.1 describe the same contract ([Chart.yaml](https://github.com/d-bryan/vulnfeed/blob/1c430a10c4ace64474ac90b512fef7efec606239/deploy/charts/vulnfeed/Chart.yaml)).

## What breaks when one moves alone

**The server changes its API without a new tag.** Nothing downstream sees it: `make pin` reads the files at the tag, not at `master`. The server's own `breaking-change` job is the guard here, since a breaking change cannot land on `master` without its version bump.

**The server tags a new release and the SDK stays put.** The SDKs keep talking to the old contract. Added fields still decode, because every object schema in both spec files sets `additionalProperties: true`. That keyword is there on purpose: without it the generated Go SDK rejects any field it does not know ([ADR-004](https://github.com/d-bryan/vulnfeed/blob/1c430a10c4ace64474ac90b512fef7efec606239/server/docs/architecture/adr/ADR-004-server-emits-openapi-3-0.md)). A breaking change is another matter, and the version rule in step 1 exists so that one always comes with a bump the SDK's next pin will see.

**The SDK is regenerated and the client is not repacked.** The client keeps the old tarball until someone runs `pnpm sdk:pack` and commits the result. The footer still prints the old `SPEC_SHA256`, which is the quickest way to spot it.

**Someone edits generated SDK code by hand.** CI regenerates every SDK from a clean checkout and fails on any diff ([ADR-0005](https://github.com/d-bryan/vulnfeed/blob/1c430a10c4ace64474ac90b512fef7efec606239/sdk/docs/adr/0005-commit-generated-output-with-drift-checks.md)). The fix belongs in the server spec, the generator config or a template, in that order ([ADR-0007](https://github.com/d-bryan/vulnfeed/blob/1c430a10c4ace64474ac90b512fef7efec606239/sdk/docs/adr/0007-customization-order-of-preference.md)).

**The SDK pins an unreleased server tag.** That is allowed for local work: `make pin TAG=<tag> SERVER_REPO=../vulnfeed` reads a local checkout and marks the lock `source: local`. CI fails on a local lock, and `make release-prep` refuses one ([ADR-0014](https://github.com/d-bryan/vulnfeed/blob/1c430a10c4ace64474ac90b512fef7efec606239/sdk/docs/adr/0014-local-pin-mode-for-development.md)).

**The chart's image moves.** The cluster then runs a server whose contract the SDK has not pinned. Nothing in CI catches this across repos. The published defaults are pinned by digest, so a default only changes with a chart release, but the local stack runs tags, and a tag is weaker than a digest: an image rebuilt under the same tag leaves the chart unchanged, so `helm upgrade` restarts nothing, and which build runs depends on what each node has loaded ([charts README](https://github.com/d-bryan/vulnfeed/blob/1c430a10c4ace64474ac90b512fef7efec606239/deploy/README.md#data-the-data-image)). The closest check is the charts' `make e2e`, which runs the SDK's Go example against the deployed server ([smoke.sh](https://github.com/d-bryan/vulnfeed/blob/1c430a10c4ace64474ac90b512fef7efec606239/deploy/scripts/smoke.sh)), and it runs locally.

## The open gap

The weak link is the last one. Each repo checks its own side of a pin, but no CI job compares pins across repos, so a server release means moving the SDK pin, the client's tarball and the chart's image tags in turn, by hand. The obvious next step is one check that reads `spec.lock`, the client's tarball and the chart, and fails when they disagree. It has to compare API versions, not release numbers: today the chart runs 0.1.3 while the SDK pins v0.1.1, and both carry API 0.1.1.
