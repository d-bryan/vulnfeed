---
title: A React app that shows its own SDK calls
description: What the client (web/) does, and the five design choices behind it, each with what it cost.
sidebar:
  order: 6
  label: Client
---

`vulnfeed-client`, in `web/`, is a React demo whose real subject is the generated TypeScript SDK. It calls all 14 operations the SDK exposes, each on a screen of its own, and every screen shows which SDK method it called and what came back ([README](https://github.com/d-bryan/vulnfeed/blob/ba2037bbc97733d4e2866ef3a5ebcefd51f91f96/web/README.md)).

It is React 19, TypeScript, Material UI, TanStack Query and React Router, built with Vite, and it runs locally only. A plain vulnerability browser would hide the SDK, so every screen shows the call it made ([README](https://github.com/d-bryan/vulnfeed/blob/ba2037bbc97733d4e2866ef3a5ebcefd51f91f96/web/README.md#what-it-shows)).

```mermaid
flowchart TB
  browser["Browser"] -->|same origin| nginx["nginx<br/>app + /v1 proxy"]
  nginx -->|"Host: localhost"| serve["vulnfeed serve"]
  serve --> data[("vulnfeed export<br/>VULNFEED_DATA, read‑only")]
```

## Five choices and what they cost

### 1. Every request goes through the SDK, and says so

No screen calls the API with a hand-written `fetch`: every call goes through the SDK. An SDK middleware records each call, and every screen shows it as code followed by the request it made, for example `GET /v1/cves/CVE-2023-38545 → 200 · 41 ms`. A Raw JSON toggle shows the typed model the SDK returned, and the footer prints the SDK's contract constants ([README](https://github.com/d-bryan/vulnfeed/blob/ba2037bbc97733d4e2866ef3a5ebcefd51f91f96/web/README.md#what-it-shows)).

The cost is one more thing to wire: the middleware cannot see which SDK method made a request, so each query hook passes its own label into the call record.

### 2. TanStack Query and React Router, not plain hooks

I didn't want to write loading, error and caching state by hand for 14 operations: in a demo people read, that is more code and more places for the screens to disagree. TanStack Query's `useInfiniteQuery` maps directly onto vulnfeed's cursor paging, where **Load more** passes `nextCursor` back until none comes back, and React Router puts every input in the URL, so a screenshot or a link lands on one view and IDs link across screens ([README](https://github.com/d-bryan/vulnfeed/blob/ba2037bbc97733d4e2866ef3a5ebcefd51f91f96/web/README.md#what-it-shows)). A reader can follow one CVE from CPE → its CVEs → CVE detail → OVAL fix → MSRC KB.

The cost is two dependencies. Tables stay plain MUI with a **Load more** button rather than MUI X DataGrid, whose numbered pages fit cursor paging poorly.

### 3. The SDK linked as a workspace package

The SDK is on no registry, so the client depends on it as a pnpm workspace package, `workspace:*`, which links `node_modules/@d-bryan/vulnfeed-sdk-fetch` to `sdk/typescript-fetch` in the same repository. Nothing is vendored or packed, and the container build, which runs from the repository root, needs nothing outside the repo ([README](https://github.com/d-bryan/vulnfeed/blob/ba2037bbc97733d4e2866ef3a5ebcefd51f91f96/web/README.md#develop)).

The cost is a build step: the link points at the SDK's `dist/`, so after the SDK changes or regenerates, `pnpm --filter @d-bryan/vulnfeed-sdk-fetch run build` rebuilds it. The [version contract](/vulnfeed/system/contract/) page covers how the SDK's pins reach the client.

### 4. One origin, with the server's Host check kept intact

The server has no CORS, so whatever serves the app also proxies `/v1` to the server: nginx in the container, Vite in dev mode. nginx answers only `localhost`, `127.0.0.1` and `[::1]`, and returns 421 to anything else, which keeps the server's protection against DNS rebinding ([README](https://github.com/d-bryan/vulnfeed/blob/ba2037bbc97733d4e2866ef3a5ebcefd51f91f96/web/README.md#container)).

The cost is configuration for other deployments: two `NGINX_*` variables set the upstream and the allowed names, which is how the Helm chart points it at the server in Kubernetes.

### 5. Include the server's compose file, never copy it

The stack's `deploy/compose/compose.yaml` includes vulnfeed's own `server/deploy/compose.yaml` and adds one `client` service, so the hardening and the ingest service are exactly the server's. The stack runs no database and has no data volume of its own: `serve` reads a vulnfeed export from the host directory in `VULNFEED_DATA`, bound read-only, so `podman compose down` never touches the data ([README](https://github.com/d-bryan/vulnfeed/blob/ba2037bbc97733d4e2866ef3a5ebcefd51f91f96/deploy/compose/README.md#from-source)).

The cost is a second file, `deploy/compose/compose.vulnfeed.yaml`, merged over the included one to rename containers, move the API to `127.0.0.1:18080` and swap the server's data volume for that read-only bind, so this stack runs next to the server's own without a clash ([compose.vulnfeed.yaml](https://github.com/d-bryan/vulnfeed/blob/ba2037bbc97733d4e2866ef3a5ebcefd51f91f96/deploy/compose/compose.vulnfeed.yaml)). `VULNFEED_DATA` is required and has to be an absolute path: without it compose stops and names it, rather than starting on an empty volume.

That stack builds from source. To run with nothing cloned or built, `compose.published.yaml` runs the published client image, `ghcr.io/d-bryan/vulnfeed-client` 0.1.0, beside the server's 0.1.3 images, all pinned by digest, and keeps the same container names and loopback ports. It stores data in its own volume, and its `demo` profile fills that volume from vulnfeed's demo data image ([README](https://github.com/d-bryan/vulnfeed/blob/ba2037bbc97733d4e2866ef3a5ebcefd51f91f96/deploy/compose/README.md#from-published-images)). A `web/vX.Y.Z` tag, which release-please creates when its release pull request merges, builds that image for `linux/amd64` and `linux/arm64` and publishes it with a GitHub Release ([CONTRIBUTING](https://github.com/d-bryan/vulnfeed/blob/ba2037bbc97733d4e2866ef3a5ebcefd51f91f96/web/CONTRIBUTING.md#releases)).

## Data and checks

The data is loaded outside the stack, with vulnfeed's own Makefile: `make -C server export` writes every source into `server/data`, which downloads more than 3 GB and takes about 20 minutes. Six scoped loads (`SYNC=` with one feed, release or source each) are the minimum that lights up every screen and every cross-link ([README](https://github.com/d-bryan/vulnfeed/blob/ba2037bbc97733d4e2866ef3a5ebcefd51f91f96/deploy/compose/README.md#load-the-data)). The README records the source build working on 2026-12-11 with Podman 6.2.1 on macOS and with rootful and rootless Podman 6.2.1 on Fedora CoreOS 45 with SELinux enforcing, where `make export` maps the writer to your user and labels the directory; Docker on Linux is not tested ([README](https://github.com/d-bryan/vulnfeed/blob/ba2037bbc97733d4e2866ef3a5ebcefd51f91f96/deploy/compose/README.md#from-source)). CI runs the same `make` targets a developer runs, and `make check` runs every one of them locally ([README](https://github.com/d-bryan/vulnfeed/blob/ba2037bbc97733d4e2866ef3a5ebcefd51f91f96/web/README.md#develop)). The browser check against a running server stays manual, because CI cannot run the stack.

## Read more

- [Client README](https://github.com/d-bryan/vulnfeed/blob/ba2037bbc97733d4e2866ef3a5ebcefd51f91f96/web/README.md), with every screen and how to develop it, and the [compose README](https://github.com/d-bryan/vulnfeed/blob/ba2037bbc97733d4e2866ef3a5ebcefd51f91f96/deploy/compose/README.md), with how to run it and how to load the data.
- [Loading the data](https://github.com/d-bryan/vulnfeed/blob/ba2037bbc97733d4e2866ef3a5ebcefd51f91f96/deploy/compose/README.md#load-the-data), how the client runs on a vulnfeed export.
