---
title: Two Helm charts and a kind cluster on Podman
description: What the deploy component does, and the five design choices behind it, each with what it cost.
sidebar:
  order: 7
  label: Charts
---

`deploy/` runs the server and the client on Kubernetes. It holds a Helm chart for the server (`serve`, reading its SQLite files from a data image mounted read-only), a chart for the client, and a local kind cluster on Podman that Tilt drives from the other components in this repository ([README](https://github.com/d-bryan/vulnfeed/blob/0340af4377fc94580cde020df272fe497a964b28/deploy/README.md)).

```mermaid
flowchart TB
  tilt["Tilt<br/>kind on Podman"] -->|deploys| client["vulnfeed‑client<br/>nginx"]
  tilt -->|deploys| serve["vulnfeed serve"]
  client -->|/v1| serve
  serve --> data[("data image<br/>read-only")]
  pf["port‑forwards<br/>127.0.0.1 only"] -.-> client
  pf -.-> serve
```

`make up` creates the cluster if needed and starts Tilt, which builds the client image, loads the server's two local images (`localhost/vulnfeed:0.1.3` and `localhost/vulnfeed-data:0.1.3`) into the node, installs both charts and forwards the client to `127.0.0.1:3000` and the API to `127.0.0.1:18080`. There is no load step: the data is there when `serve` starts. `make e2e` does the same without the UI and exits 0 only when the smoke checks pass ([README](https://github.com/d-bryan/vulnfeed/blob/0340af4377fc94580cde020df272fe497a964b28/deploy/README.md#run-the-stack)).

The charts' own defaults are the published images instead, pinned by digest: the server 0.1.3, the client 0.1.0 and vulnfeed's demo data image. So a plain `helm install` on any cluster that meets the requirements below needs no values and nothing built, and from 0.3.0 both charts are on GHCR as OCI charts, `oci://ghcr.io/d-bryan/charts/vulnfeed` and `oci://ghcr.io/d-bryan/charts/vulnfeed-client` ([README](https://github.com/d-bryan/vulnfeed/blob/0340af4377fc94580cde020df272fe497a964b28/deploy/README.md#quick-install)).

## Five choices and what they cost

### 1. Two independent charts, not an umbrella

I picked two independent charts, one for the server and one for the client, that Tilt installs in order, the client after the server ([Tiltfile](https://github.com/d-bryan/vulnfeed/blob/0340af4377fc94580cde020df272fe497a964b28/Tiltfile)). Both also install with plain Helm, and the client chart finds the server through the server chart's Service by name, so the two only have to share a namespace ([values.yaml](https://github.com/d-bryan/vulnfeed/blob/0340af4377fc94580cde020df272fe497a964b28/deploy/charts/vulnfeed-client/values.yaml)).

The cost is two installs instead of one, and an order a plain Helm user keeps by hand ([README](https://github.com/d-bryan/vulnfeed/blob/0340af4377fc94580cde020df272fe497a964b28/deploy/README.md#install-with-helm)).

### 2. The data is an image, mounted read-only

`serve` reads vulnfeed's SQLite files from `data.image`, mounted as a Kubernetes image volume at `/var/lib/vulnfeed`, its `storage.dir`. The data image holds the whole `storage.dir` tree, built by the same vulnfeed version as `serve`. Nothing in the cluster writes it and nothing loads data, so `serve` is stateless ([README](https://github.com/d-bryan/vulnfeed/blob/0340af4377fc94580cde020df272fe497a964b28/deploy/README.md#data-the-data-image)). The release has no claims and no Jobs, and `helm uninstall` leaves nothing behind ([README](https://github.com/d-bryan/vulnfeed/blob/0340af4377fc94580cde020df272fe497a964b28/deploy/README.md#install-with-helm)).

The default is vulnfeed's demo data image: five items (the MITRE CVE records, Debian 12 and Alpine 3.24 OVAL, MSRC and the NVD CPE dictionary), about 1.0 GB to pull and 2.9 GB unpacked, enough to try the API and the client without a sync. Palo Alto's terms forbid redistribution, so its advisories are not in it, and each feed's terms ship inside the image. A full data image with every source is about 12 GB and is built from an export in the vulnfeed checkout ([README](https://github.com/d-bryan/vulnfeed/blob/0340af4377fc94580cde020df272fe497a964b28/deploy/README.md#data-the-data-image)).

The cost is the platform and the disk. The chart needs Kubernetes 1.36 or later, where image volumes are stable, and its `kubeVersion` makes `helm install` refuse an older cluster. The nodes' runtime has to support image volumes too: CRI-O has since 1.31 and containerd since 2.1, and kind's containerd 2.3.4 is the only one tested. Helm cannot see the runtime, so on one without image volumes the chart installs but the pod never becomes ready ([chart requirements](https://github.com/d-bryan/vulnfeed/blob/0340af4377fc94580cde020df272fe497a964b28/deploy/charts/vulnfeed/README.md#requirements)). The chart has no fallback for that case by design: an init container copying the data into an `emptyDir` would cost a full copy per pod and a second loading path to test ([README](https://github.com/d-bryan/vulnfeed/blob/0340af4377fc94580cde020df272fe497a964b28/deploy/README.md#without-image-volumes)). In the kind node, loading the 12 GB full data image used about 22 GB of the Podman machine's disk, on top of Podman's own copy ([README](https://github.com/d-bryan/vulnfeed/blob/0340af4377fc94580cde020df272fe497a964b28/deploy/README.md#data-the-data-image)).

### 3. New data is a new tag, rolled out before the old pod goes

A data release is a new image tag, and `helm upgrade --set data.image=<new>` rolls `serve`; `helm rollback` goes back the same way. The plan is a new data image every 14 days, so `stale_after` is 18 days, and once the mounted data is older than that `/v1/sources` reports it `stale`, the sign a release is overdue. The rollout uses `maxUnavailable: 0`, so the new pod has its image pulled and its files in place before the old one goes, and `progressDeadlineSeconds` is 1800, because on a cluster that pulls from a registry every node pulls the 12 GB image first ([README](https://github.com/d-bryan/vulnfeed/blob/0340af4377fc94580cde020df272fe497a964b28/deploy/README.md#data-the-data-image), [values.yaml](https://github.com/d-bryan/vulnfeed/blob/0340af4377fc94580cde020df272fe497a964b28/deploy/charts/vulnfeed/values.yaml)).

The cost: refreshing is by hand until there is a pipeline (export in the vulnfeed checkout, build the image under a new tag, load or push it, upgrade), and `helm upgrade --wait` needs a `--timeout` as long as that deadline, since Helm's default is 5 minutes. A rebuilt image under the same tag changes nothing in the Deployment, so nothing restarts. Under Tilt, the load step catches that case and restarts `serve` itself ([README](https://github.com/d-bryan/vulnfeed/blob/0340af4377fc94580cde020df272fe497a964b28/deploy/README.md#data-the-data-image)).

### 4. Pin everything, expose nothing

Every image carries a digest, every action a 40-character commit SHA, and every tool a version in `mise.toml`; `pin-check` fails anything else. Only local images named `localhost/<name>:<tag>` are exempt: Tilt's builds and the images Tilt loads. The charts' defaults are the published images, pinned by index digest. The API has no authentication, so no NodePort, LoadBalancer, Ingress or kind port mapping is allowed, and the stack is reached only through Tilt port-forwards on loopback ([CONTRIBUTING](https://github.com/d-bryan/vulnfeed/blob/0340af4377fc94580cde020df272fe497a964b28/deploy/CONTRIBUTING.md)).

The cost is upkeep: Dependabot opens a weekly pull request into `master` to keep the action pins current, and the root `branch-flow` job accepts its `dependabot/...` branch.

### 5. CI checks the charts, never a cluster

CI lints, renders against the cluster's Kubernetes version with kubeconform, unit-tests with helm-unittest and packages both charts. Each job calls exactly one `make` target, and `parity-check` fails if the workflows and `make check` drift apart. Everything runs locally first, under act on Podman, before any GitHub runner. A `charts/vX.Y.Z` tag, which release-please creates when its charts release pull request merges, packages the charts, pushes both to GHCR as OCI charts and attaches them to a GitHub Release ([README](https://github.com/d-bryan/vulnfeed/blob/0340af4377fc94580cde020df272fe497a964b28/deploy/README.md#ci)).

The cost is that CI never installs the charts. That evidence comes from `make e2e`, which runs the server's `check-sources.sh`, the SDK's Go example and two requests through the client against the stack in kind ([smoke.sh](https://github.com/d-bryan/vulnfeed/blob/0340af4377fc94580cde020df272fe497a964b28/deploy/scripts/smoke.sh)).

## Podman, without a registry

The riskiest piece was getting images built on Podman into the kind node, and it was proven first. Tilt's built-in kind support works without a local registry: it builds through Podman's Docker-compatible API and loads each image with `kind load`. It needs `DOCKER_BUILDKIT=0`, because Podman's API has no BuildKit session endpoint. The two vulnfeed images go the same way through `scripts/load-images.sh`, which skips an image the node already has with the same ID. The first load of the data image takes about two minutes and needs about 12 GB free in the host's temp directory while it runs ([README](https://github.com/d-bryan/vulnfeed/blob/0340af4377fc94580cde020df272fe497a964b28/deploy/README.md#run-the-stack), [README](https://github.com/d-bryan/vulnfeed/blob/0340af4377fc94580cde020df272fe497a964b28/deploy/README.md#how-images-reach-kind-on-podman)).

## Read more

- [Charts README](https://github.com/d-bryan/vulnfeed/blob/0340af4377fc94580cde020df272fe497a964b28/deploy/README.md), with the checks, the local stack and the data image.
- [The data image](https://github.com/d-bryan/vulnfeed/blob/0340af4377fc94580cde020df272fe497a964b28/deploy/README.md#data-the-data-image), how `serve` reads its data from an image and how new data rolls out.
