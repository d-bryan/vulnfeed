---
title: A React app that shows its own SDK calls
description: What vulnfeed-client does, and the five design choices behind it, each with what it cost.
sidebar:
  order: 6
  label: Client
---

`vulnfeed-client` is a React demo whose real subject is the generated TypeScript SDK. It calls all 14 operations the SDK exposes, each on a screen of its own, and every screen shows which SDK method it called and what came back ([README](https://github.com/d-bryan/vulnfeed-client/blob/bcea6eb076560b82a65c5947797c841b9c934113/README.md)).

It is React 19, TypeScript, Material UI, TanStack Query and React Router, built with Vite, and it runs locally only. A plain vulnerability browser would hide the SDK, so the design rule was that the SDK is the star ([design](/vulnfeed-docs/reference/client/2026-12-01-vulnfeed-client-design/)).

```mermaid
flowchart TB
  browser["Browser"] -->|same origin| nginx["nginx<br/>app + /v1 proxy"]
  nginx -->|"Host: localhost"| serve["vulnfeed serve"]
  serve --> pg[("PostgreSQL")]
```

## Five choices and what they cost

### 1. Every request goes through the SDK, and says so

Calling the API with a hand-written `fetch` anywhere would make the demo a failure even if it worked, so the design lists it as an anti-goal. An SDK middleware records each call, and every screen shows it as code followed by the request it made, for example `GET /v1/cves/CVE-2023-38545 → 200 · 41 ms`. A Raw JSON toggle shows the typed model the SDK returned, and the footer prints the SDK's contract constants ([design](/vulnfeed-docs/reference/client/2026-12-01-vulnfeed-client-design/)).

The cost is one more thing to wire: the middleware cannot see which SDK method made a request, so each query hook passes its own label into the call record.

### 2. TanStack Query and React Router, not plain hooks

Loading, error and caching state for 14 operations, written by hand, is more code and more room for inconsistency in something meant to be read. TanStack Query's `useInfiniteQuery` maps directly onto vulnfeed's cursor paging: **Load more** passes `nextCursor` back until none comes back. React Router puts every input in the URL, so a screenshot or a link lands on one view, and IDs link across screens: CPE → its CVEs → CVE detail → OVAL fix → MSRC KB. Next.js was ruled out because server-side calls would hide the SDK on the server, which defeats the point ([design](/vulnfeed-docs/reference/client/2026-12-01-vulnfeed-client-design/)).

The cost is two dependencies. Tables stay plain MUI with a **Load more** button rather than MUI X DataGrid, whose numbered pages fit cursor paging poorly.

### 3. The SDK vendored as a tarball

The SDK is on no registry. The first build linked it from a sibling checkout through a second build context, and Podman's classic builder cannot take a second build context. So the client commits a `pnpm pack` tarball in `vendor/`, and the container build needs nothing outside the repo ([design, changes since approval](/vulnfeed-docs/reference/client/2026-12-01-vulnfeed-client-design/#changes-since-approval)).

The cost is a manual step: after the SDK changes, `pnpm sdk:pack` rebuilds the tarball, and someone commits it. The [version contract](/vulnfeed-docs/system/contract/) page covers what happens if nobody does.

### 4. One origin, with the server's Host check kept intact

The server has no CORS, so whatever serves the app also proxies `/v1` to the server: nginx in the container, Vite in dev mode. The first nginx config rewrote every `Host` to `localhost`, which let a DNS-rebinding page read the API through port 3000 and bypass the server's own check. nginx now answers only `localhost`, `127.0.0.1` and `[::1]`, and returns 421 to anything else ([design, changes since approval](/vulnfeed-docs/reference/client/2026-12-01-vulnfeed-client-design/#changes-since-approval)).

The cost is configuration for other deployments: two `NGINX_*` variables set the upstream and the allowed names, which is how the Helm chart points it at the server in Kubernetes.

### 5. Include the server's compose file, never copy it

The client's `compose.yaml` includes vulnfeed's own `deploy/compose.yaml` and adds one `client` service, so the database roles, init scripts and hardening never drift from the server repo. Copying the services was rejected for exactly that drift, and pulling the published images was rejected because they are private ([design](/vulnfeed-docs/reference/client/2026-12-01-vulnfeed-client-design/)).

The cost is a second file, `compose.vulnfeed.yaml`, merged over the included one to rename containers and move the API to `127.0.0.1:18080`, so this stack runs next to the server's own without a clash.

## Data and checks

The README lists six ingests that light up every screen and every cross-link; the largest, MITRE's CVE records, is about 210 MB and takes about 9 minutes on a laptop ([README](https://github.com/d-bryan/vulnfeed-client/blob/bcea6eb076560b82a65c5947797c841b9c934113/README.md#load-the-data)). CI runs one job, `check`, which runs typecheck, oxlint, Vitest, Prettier and the production build through the same `make` targets a developer runs ([CI design](/vulnfeed-docs/reference/client/2026-12-01-ci-staging-flow-design/)). The browser check against a running server stays manual, because CI cannot run the stack.

## Read more

- [Client design](/vulnfeed-docs/reference/client/2026-12-01-vulnfeed-client-design/), including every change made during the build and why.
- [CI and staging flow design](/vulnfeed-docs/reference/client/2026-12-01-ci-staging-flow-design/).
