---
title: From public feeds to a browser in four repos
description: How the vulnfeed server, its generated SDKs, the React client and the Helm charts hand one contract down the line.
sidebar:
  order: 1
  label: Overview
---

vulnfeed is four repositories that pass one API contract down a line. A Go server loads public vulnerability data into SQLite files and serves it over REST, an SDK repo generates five clients from the server's OpenAPI file, a React app calls the server through one of those clients, and two Helm charts run the whole stack on a local Kubernetes cluster.

```mermaid
flowchart TB
  charts["vulnfeed‑charts<br/>Helm, kind, Tilt"] -.->|deploys the stack| run
  subgraph run["Running stack"]
    direction TB
    ingest["vulnfeed ingest"] --> files[("SQLite files<br/>storage.dir")] --> serve["vulnfeed serve"]
    client["vulnfeed‑client<br/>React"] -->|/v1| serve
  end
  feeds["Public feeds"] --> ingest
  spec["vulnfeed spec"] --> oas["OpenAPI 3.1 + 3.0.3"]
  oas -->|make pin| sdk["vulnfeed‑sdk<br/>5 SDKs"]
  sdk -->|pnpm sdk:pack| client
```

## The data path

Upstream feeds → `vulnfeed ingest` → one SQLite file per item under `storage.dir` → `vulnfeed serve` → JSON over `/v1`.

The server collects four kinds of data ([README](https://github.com/d-bryan/vulnfeed/blob/bb5683e4eb6188c646920223042456a925c2616e/README.md)):

- **CVE** records from eight feeds, including NVD, MITRE, Cisco and Palo Alto.
- **CPE** dictionaries (the naming scheme for products and versions) from NVD, vuls and JVN.
- **OVAL** advisories (which package versions fix which CVEs) for nine Linux distributions, 18 releases by default.
- **MSRC** data: Microsoft's security updates and which KB supersedes which.

It does this with the [vulsio](https://github.com/vulsio) dictionaries embedded as Go libraries, so the data is fetched and parsed by the same code the vuls scanner uses, while the API, the storage layout and the contract stay its own ([ADR-001](https://github.com/d-bryan/vulnfeed/blob/bb5683e4eb6188c646920223042456a925c2616e/docs/architecture/adr/ADR-001-embed-upstream-libraries.md)). `ingest` is the only command that reaches the network or writes, and it replaces an item's file whole, so a reader never sees half a load. `serve` opens the files read-only and needs no database server ([README](https://github.com/d-bryan/vulnfeed/blob/bb5683e4eb6188c646920223042456a925c2616e/README.md#how-it-works)). Data changes only when `ingest` runs; the server itself never refreshes on a timer.

## The contract path

`vulnfeed spec` → `api/openapi.yaml` (3.1) and `api/openapi-3.0.yaml` (3.0.3) → `make pin` in vulnfeed-sdk → openapi-generator 7.25.0 → five SDKs → `pnpm sdk:pack` → the React client.

The server writes both OpenAPI files from the same registered operations it serves, and commits them; its CI fails when either is stale ([ADR-004](https://github.com/d-bryan/vulnfeed/blob/bb5683e4eb6188c646920223042456a925c2616e/docs/architecture/adr/ADR-004-server-emits-openapi-3-0.md)). The SDK repo pins one server release and generates TypeScript (fetch), TypeScript (Angular), Go, Java and Python clients from the 3.0.3 file ([ADR-0016](https://github.com/d-bryan/vulnfeed-sdk/blob/10d962ec02571b9ec00f17fe3ae18c067e9d1046/docs/adr/0016-generate-from-the-servers-openapi-3-0-document.md)). The client vendors the fetch SDK as a packed tarball. How those pins line up, and what breaks when one moves alone, is on [the version contract](/vulnfeed-docs/system/contract/) page.

## The four repos

| Repo | What it is | Read more |
|---|---|---|
| `vulnfeed` | Go server: `ingest`, `serve`, `spec` and `version` in one binary | [Server](/vulnfeed-docs/system/server/) |
| `vulnfeed-sdk` | Five generated SDKs and the API reference, all from one pinned server tag | [SDKs](/vulnfeed-docs/system/sdk/) |
| `vulnfeed-client` | React 19 demo that shows every SDK call it makes | [Client](/vulnfeed-docs/system/client/) |
| `vulnfeed-charts` | Helm charts for server and client, plus a kind cluster on Podman driven by Tilt | [Charts](/vulnfeed-docs/system/charts/) |

At run time the repos lean on each other's files rather than copies. The server ships a compose file, the client's compose file includes it rather than copying it ([client README](https://github.com/d-bryan/vulnfeed-client/blob/a4a29c131e6871932bbfe35ddf0f383ed820fc58/README.md#run-it)), and the charts' Tilt stack builds the client image from its sibling checkout and loads the server's images ([charts README](https://github.com/d-bryan/vulnfeed-charts/blob/cd14886a51538d5e5ce0b6f299e875c5b80e2af8/README.md#run-the-stack)).

## What holds it together

- **Pins, not ranges.** The SDK records the server tag, its commit and the SHA-256 of both spec files ([ADR-0015](https://github.com/d-bryan/vulnfeed-sdk/blob/10d962ec02571b9ec00f17fe3ae18c067e9d1046/docs/adr/0015-server-is-vulnfeed-taken-as-published.md)). The charts name the serve and data images by tag, not digest, until they are published ([charts README](https://github.com/d-bryan/vulnfeed-charts/blob/cd14886a51538d5e5ce0b6f299e875c5b80e2af8/README.md#install-with-helm)).
- **One branch flow.** All four repos go feature branch → `staging` → `master`, and release tags are cut on `master` only ([branch flow](/vulnfeed-docs/system/branch-flow/)).
- **Design before code.** The server's [architecture docs and ADRs](https://github.com/d-bryan/vulnfeed/blob/bb5683e4eb6188c646920223042456a925c2616e/docs/architecture/README.md), and the SDK's [ADRs](https://github.com/d-bryan/vulnfeed-sdk/blob/10d962ec02571b9ec00f17fe3ae18c067e9d1046/docs/adr/README.md) and [specs](https://github.com/d-bryan/vulnfeed-sdk/blob/10d962ec02571b9ec00f17fe3ae18c067e9d1046/docs/specs/README.md), live in their repos on GitHub.
- **One end-to-end check.** The charts' `make e2e` brings the stack up in kind, then runs the server's `check-sources.sh`, the SDK's Go example and two requests through the client against it ([smoke.sh](https://github.com/d-bryan/vulnfeed-charts/blob/cd14886a51538d5e5ce0b6f299e875c5b80e2af8/scripts/smoke.sh)). It runs locally, not in CI.

For the server's feeds, routes, schemas, database tables and ingest config, see the [Server](/vulnfeed-docs/server/feeds/) section. For installing and calling the SDKs, see the [SDK](/vulnfeed-docs/sdk/overview/) section.

If you only read one more page, read [the version contract](/vulnfeed-docs/system/contract/). It is where the four repos actually depend on each other.
