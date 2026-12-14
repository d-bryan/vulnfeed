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

The server collects four kinds of data ([README](https://github.com/d-bryan/vulnfeed/blob/fa4431c182375eb2b80b9959aa4e444ed4641c45/server/README.md)):

- **CVE** records from eight feeds, including NVD, MITRE, Cisco and Palo Alto.
- **CPE** dictionaries (the naming scheme for products and versions) from NVD, vuls and JVN.
- **OVAL** advisories (which package versions fix which CVEs) for nine Linux distributions, 18 releases by default.
- **MSRC** data: Microsoft's security updates and which KB supersedes which.

It does this with the [vulsio](https://github.com/vulsio) dictionaries embedded as Go libraries, so the data is fetched and parsed by the same code the vuls scanner uses, while the API, the storage layout and the contract stay its own ([ADR-001](https://github.com/d-bryan/vulnfeed/blob/fa4431c182375eb2b80b9959aa4e444ed4641c45/server/docs/architecture/adr/ADR-001-embed-upstream-libraries.md)). `ingest` is the only command that reaches the network or writes, and it replaces an item's file whole, so a reader never sees half a load. `serve` opens the files read-only and needs no database server ([README](https://github.com/d-bryan/vulnfeed/blob/fa4431c182375eb2b80b9959aa4e444ed4641c45/server/README.md#how-it-works)). Data changes only when `ingest` runs; the server itself never refreshes on a timer.

## The contract path

`vulnfeed spec` → `api/openapi.yaml` (3.1) and `api/openapi-3.0.yaml` (3.0.3) → `make pin` in vulnfeed-sdk → openapi-generator 7.25.0 → five SDKs → `pnpm sdk:pack` → the React client.

The server writes both OpenAPI files from the same registered operations it serves, and commits them; its CI fails when either is stale ([ADR-004](https://github.com/d-bryan/vulnfeed/blob/fa4431c182375eb2b80b9959aa4e444ed4641c45/server/docs/architecture/adr/ADR-004-server-emits-openapi-3-0.md)). The SDK repo pins one server release and generates TypeScript (fetch), TypeScript (Angular), Go, Java and Python clients from the 3.0.3 file ([ADR-0016](https://github.com/d-bryan/vulnfeed/blob/fa4431c182375eb2b80b9959aa4e444ed4641c45/sdk/docs/adr/0016-generate-from-the-servers-openapi-3-0-document.md)). The client vendors the fetch SDK as a packed tarball. How those pins line up, and what breaks when one moves alone, is on [the version contract](/vulnfeed/system/contract/) page.

## The four repos

| Repo | What it is | Read more |
|---|---|---|
| `vulnfeed` | Go server: `ingest`, `serve`, `spec` and `version` in one binary | [Server](/vulnfeed/system/server/) |
| `vulnfeed-sdk` | Five generated SDKs and the API reference, all from one pinned server tag | [SDKs](/vulnfeed/system/sdk/) |
| `vulnfeed-client` | React 19 demo that shows every SDK call it makes | [Client](/vulnfeed/system/client/) |
| `vulnfeed-charts` | Helm charts for server and client, plus a kind cluster on Podman driven by Tilt | [Charts](/vulnfeed/system/charts/) |

At run time the repos lean on each other's files rather than copies. The server ships a compose file, the client's compose file includes it rather than copying it ([compose README](https://github.com/d-bryan/vulnfeed/blob/fa4431c182375eb2b80b9959aa4e444ed4641c45/deploy/compose/README.md#from-source)), and the charts' Tilt stack builds the client image from `web/` and loads the server's images ([charts README](https://github.com/d-bryan/vulnfeed/blob/fa4431c182375eb2b80b9959aa4e444ed4641c45/deploy/README.md#run-the-stack)). Each repo also publishes what it builds: the server's and client's images and the demo data image on GHCR, and the charts as OCI charts, so every getting-started path can run without a clone.

## What holds it together

- **Pins, not ranges.** The SDK records the server tag, its commit and the SHA-256 of both spec files ([ADR-0015](https://github.com/d-bryan/vulnfeed/blob/fa4431c182375eb2b80b9959aa4e444ed4641c45/sdk/docs/adr/0015-server-is-vulnfeed-taken-as-published.md)). The charts default to the published server, client and demo data images, each pinned by its index digest; only the local Tilt stack runs images by tag ([charts README](https://github.com/d-bryan/vulnfeed/blob/fa4431c182375eb2b80b9959aa4e444ed4641c45/deploy/README.md#install-with-helm)).
- **One branch flow.** All four repos, and this site, merge `feature/<name>` branches into `master` with a merge commit, and release tags are cut on `master` only ([branch flow](/vulnfeed/system/branch-flow/)).
- **Design before code.** The server's [architecture docs and ADRs](https://github.com/d-bryan/vulnfeed/blob/fa4431c182375eb2b80b9959aa4e444ed4641c45/server/docs/architecture/README.md), and the SDK's [ADRs](https://github.com/d-bryan/vulnfeed/blob/fa4431c182375eb2b80b9959aa4e444ed4641c45/sdk/docs/adr/README.md) and [specs](https://github.com/d-bryan/vulnfeed/blob/fa4431c182375eb2b80b9959aa4e444ed4641c45/sdk/docs/specs/README.md), live in their repos on GitHub.
- **One end-to-end check.** The charts' `make e2e` brings the stack up in kind, then runs the server's `check-sources.sh`, the SDK's Go example and two requests through the client against it ([smoke.sh](https://github.com/d-bryan/vulnfeed/blob/fa4431c182375eb2b80b9959aa4e444ed4641c45/deploy/scripts/smoke.sh)). It runs locally, not in CI.

For the server's feeds, routes, schemas, database tables and ingest config, see the [Server](/vulnfeed/server/feeds/) section. For installing and calling the SDKs, see the [SDK](/vulnfeed/sdk/overview/) section.

If you only read one more page, read [the version contract](/vulnfeed/system/contract/). It is where the four repos actually depend on each other.
