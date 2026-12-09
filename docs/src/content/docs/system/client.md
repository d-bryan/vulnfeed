---
title: A React app that shows its own SDK calls
description: What vulnfeed-client does, and the five design choices behind it, each with what it cost.
sidebar:
  order: 6
  label: Client
---

`vulnfeed-client` is a React demo whose real subject is the generated TypeScript SDK. It calls all 14 operations the SDK exposes, each on a screen of its own, and every screen shows which SDK method it called and what came back ([README](https://github.com/d-bryan/vulnfeed-client/blob/a4a29c131e6871932bbfe35ddf0f383ed820fc58/README.md)).

It is React 19, TypeScript, Material UI, TanStack Query and React Router, built with Vite, and it runs locally only. A plain vulnerability browser would hide the SDK, so every screen shows the call it made ([README](https://github.com/d-bryan/vulnfeed-client/blob/a4a29c131e6871932bbfe35ddf0f383ed820fc58/README.md#what-it-shows)).

```mermaid
flowchart TB
  browser["Browser"] -->|same origin| nginx["nginx<br/>app + /v1 proxy"]
  nginx -->|"Host: localhost"| serve["vulnfeed serve"]
  serve --> pg[("PostgreSQL")]
```

## Five choices and what they cost

### 1. Every request goes through the SDK, and says so

No screen calls the API with a hand-written `fetch`: every call goes through the SDK. An SDK middleware records each call, and every screen shows it as code followed by the request it made, for example `GET /v1/cves/CVE-2023-38545 → 200 · 41 ms`. A Raw JSON toggle shows the typed model the SDK returned, and the footer prints the SDK's contract constants ([README](https://github.com/d-bryan/vulnfeed-client/blob/a4a29c131e6871932bbfe35ddf0f383ed820fc58/README.md#what-it-shows)).

The cost is one more thing to wire: the middleware cannot see which SDK method made a request, so each query hook passes its own label into the call record.

### 2. TanStack Query and React Router, not plain hooks

Loading, error and caching state for 14 operations, written by hand, is more code and more room for inconsistency in something meant to be read. TanStack Query's `useInfiniteQuery` maps directly onto vulnfeed's cursor paging: **Load more** passes `nextCursor` back until none comes back. React Router puts every input in the URL, so a screenshot or a link lands on one view, and IDs link across screens: CPE → its CVEs → CVE detail → OVAL fix → MSRC KB ([README](https://github.com/d-bryan/vulnfeed-client/blob/a4a29c131e6871932bbfe35ddf0f383ed820fc58/README.md#what-it-shows)).

The cost is two dependencies. Tables stay plain MUI with a **Load more** button rather than MUI X DataGrid, whose numbered pages fit cursor paging poorly.

### 3. The SDK vendored as a tarball

The SDK is on no registry, so the client commits a `pnpm pack` tarball in `vendor/`. The container build then needs nothing outside the repo, and it works with any builder, including Podman's ([README](https://github.com/d-bryan/vulnfeed-client/blob/a4a29c131e6871932bbfe35ddf0f383ed820fc58/README.md#develop)).

The cost is a manual step: after the SDK changes, `pnpm sdk:pack` rebuilds the tarball, and someone commits it. The [version contract](/vulnfeed-docs/system/contract/) page covers what happens if nobody does.

### 4. One origin, with the server's Host check kept intact

The server has no CORS, so whatever serves the app also proxies `/v1` to the server: nginx in the container, Vite in dev mode. nginx answers only `localhost`, `127.0.0.1` and `[::1]`, and returns 421 to anything else, which keeps the server's protection against DNS rebinding ([README](https://github.com/d-bryan/vulnfeed-client/blob/a4a29c131e6871932bbfe35ddf0f383ed820fc58/README.md#run-it)).

The cost is configuration for other deployments: two `NGINX_*` variables set the upstream and the allowed names, which is how the Helm chart points it at the server in Kubernetes.

### 5. Include the server's compose file, never copy it

The client's `compose.yaml` includes vulnfeed's own `deploy/compose.yaml` and adds one `client` service, so the hardening and the ingest service are exactly the server's ([README](https://github.com/d-bryan/vulnfeed-client/blob/a4a29c131e6871932bbfe35ddf0f383ed820fc58/README.md#run-it)).

The cost is a second file, `compose.vulnfeed.yaml`, merged over the included one to rename containers and move the API to `127.0.0.1:18080`, so this stack runs next to the server's own without a clash.

## Data and checks

The README lists six loads that light up every screen and every cross-link; a full export downloads more than 3 GB and takes about 20 minutes ([README](https://github.com/d-bryan/vulnfeed-client/blob/a4a29c131e6871932bbfe35ddf0f383ed820fc58/README.md#load-the-data)). CI runs the same `make` targets a developer runs, and `make check` runs every one of them locally ([README](https://github.com/d-bryan/vulnfeed-client/blob/a4a29c131e6871932bbfe35ddf0f383ed820fc58/README.md#develop)). The browser check against a running server stays manual, because CI cannot run the stack.

## Read more

- [Client README](https://github.com/d-bryan/vulnfeed-client/blob/a4a29c131e6871932bbfe35ddf0f383ed820fc58/README.md), with every screen, how to run it and how to load the data.
- [The v0.1.1 design](https://github.com/d-bryan/vulnfeed-client/blob/a4a29c131e6871932bbfe35ddf0f383ed820fc58/docs/superpowers/specs/2026-12-09-vulnfeed-v0.1.1-design.md), the move to the SQLite server.
