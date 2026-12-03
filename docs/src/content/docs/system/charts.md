---
title: Two Helm charts and a kind cluster on Podman
description: What vulnfeed-charts does, and the five design choices behind it, each with what it cost.
sidebar:
  order: 7
  label: Charts
---

`vulnfeed-charts` runs the server and the client on Kubernetes. It holds a Helm chart for the server (the API, the ingest Jobs that load data, and PostgreSQL), a chart for the client, and a local kind cluster on Podman that Tilt drives from sibling checkouts of the other repos ([README](https://github.com/d-bryan/vulnfeed-charts/blob/4de5a3ab0792135097d306f2347765bb6bf4d078/README.md)).

```mermaid
flowchart TB
  tilt["Tilt<br/>kind on Podman"] -->|deploys| client["vulnfeed‑client<br/>nginx"]
  tilt -->|deploys| serve["vulnfeed serve"]
  client -->|/v1| serve
  serve --> pg[("PostgreSQL 18")]
  job["ingest Jobs<br/>first load, refresh"] --> pg
  pf["port‑forwards<br/>127.0.0.1 only"] -.-> client
  pf -.-> serve
```

`make up` creates the cluster if needed and starts Tilt, which builds the three images, installs both charts, loads a small data set and forwards the client to `127.0.0.1:3000` and the API to `127.0.0.1:18080`. `make e2e` does the same without the UI and exits 0 only when the smoke checks pass.

## Five choices and what they cost

### 1. Two independent charts, not an umbrella

I picked two charts that Tilt installs and orders, which mirrors the compose layout. An umbrella chart would give one `helm install` for the whole stack, but it costs dependency rebuilds, nested values and awkward image injection under Tilt, and it only pays off once something outside this repo installs the stack. PostgreSQL from CloudNativePG or the Bitnami chart was the other option, but neither runs the server's `roles.sql` the way the postgres image's initdb does ([design](/vulnfeed-docs/reference/charts/2026-12-01-vulnfeed-charts-design/#approaches-considered)).

The cost is two installs instead of one, and copies of the server's two role files. Those are byte copies, and `make sync-check` diffs them against the server checkout.

### 2. Data loads in the background, and only once

A full load takes about 35 minutes on 8 vCPUs. The first version made `serve` wait for data, and `helm install --wait` then failed whenever the first item took longer than the Deployment's 10-minute progress deadline. I removed the gate: `serve` and the client come up as soon as PostgreSQL answers and fill in as sources finish, and `/v1/sources` shows what has loaded ([design, changes after approval](/vulnfeed-docs/reference/charts/2026-12-01-vulnfeed-charts-design/#changes-after-approval)).

A first-load Job skips everything when the database already has data or another load holds the server's lock, so re-creating it never loads twice. A CronJob refreshes at 03:00 UTC on the 1st and 15th, the closest cron gets to every 14 days, and the server's `stale_after` is set to 18 days to cover the longest gap ([design](/vulnfeed-docs/reference/charts/2026-12-01-vulnfeed-charts-design/#data-first-load-in-the-background-and-refresh)).

The cost: while a first load runs, which is about 35 minutes for everything, the client answers with no data, then partial data. A failed load is not retried until the next refresh, or until someone starts one by hand.

### 3. The chart owns the database claim, so it can grow

A full `ingest all` measured 12 GB of data and 15 GB on disk. A StatefulSet's `volumeClaimTemplates` cannot be resized, so the chart creates its own claim, 30Gi by default, and raising `postgresql.storage` expands it in place when the StorageClass allows it ([values.yaml](https://github.com/d-bryan/vulnfeed-charts/blob/4de5a3ab0792135097d306f2347765bb6bf4d078/charts/vulnfeed/values.yaml)).

The cost is what `helm uninstall` leaves behind: the claim survives with the data, and a new install under the same name adopts it, so it must reuse the same three passwords. The chart never generates passwords, because Tilt renders with `helm template`, where generated values would change on every deploy and stop matching the database ([design](/vulnfeed-docs/reference/charts/2026-12-01-vulnfeed-charts-design/#chartsvulnfeed-server)).

### 4. Pin everything, expose nothing

Every image carries a digest, every action a 40-character commit SHA, and every tool a version in `mise.toml`; `pin-check` fails anything else. Only local builds named `localhost/<name>:<tag>` are exempt. The API has no authentication, so no NodePort, LoadBalancer, Ingress or kind port mapping is allowed, and the stack is reached only through Tilt port-forwards on loopback ([CONTRIBUTING](https://github.com/d-bryan/vulnfeed-charts/blob/4de5a3ab0792135097d306f2347765bb6bf4d078/CONTRIBUTING.md)).

The cost is upkeep: Dependabot opens a weekly pull request into `staging` to keep the action pins current.

### 5. CI checks the charts, never a cluster

CI lints, renders against the cluster's Kubernetes version with kubeconform, unit-tests with helm-unittest and packages both charts. Each job calls exactly one `make` target, and `parity-check` fails if the workflows and `make check` drift apart. Everything runs locally first, under act on Podman, before any GitHub runner ([README](https://github.com/d-bryan/vulnfeed-charts/blob/4de5a3ab0792135097d306f2347765bb6bf4d078/README.md#ci)).

The cost is that CI never installs the charts. That evidence comes from `make e2e`, which runs the server's `check-sources.sh`, the SDK's Go example and two requests through the client against the stack in kind ([smoke.sh](https://github.com/d-bryan/vulnfeed-charts/blob/4de5a3ab0792135097d306f2347765bb6bf4d078/scripts/smoke.sh)).

## Podman, without a registry

The riskiest piece was getting images built on Podman into the kind node, and it was proven first. Tilt's built-in kind support works without a local registry: it builds through Podman's Docker-compatible API and loads each image with `kind load`. It needs `DOCKER_BUILDKIT=0`, because Podman's API has no BuildKit session endpoint ([README](https://github.com/d-bryan/vulnfeed-charts/blob/4de5a3ab0792135097d306f2347765bb6bf4d078/README.md#how-images-reach-kind-on-podman)).

## Read more

- [Charts design](/vulnfeed-docs/reference/charts/2026-12-01-vulnfeed-charts-design/), including every change after approval and why.
- [Server chart values](https://github.com/d-bryan/vulnfeed-charts/blob/4de5a3ab0792135097d306f2347765bb6bf4d078/charts/vulnfeed/values.yaml), with the measurements behind each default.
