---
title: Run the whole stack on a local cluster
description: Install the published Helm charts on a kind cluster on Podman, or build everything from source with Tilt and run the end-to-end check.
sidebar:
  order: 3
  label: Full stack
---

The full stack runs the server and the client on Kubernetes, from the charts in `deploy/`. There are two ways in. The published charts install on a kind cluster in about a minute, with every image pulled from GHCR and vulnfeed's demo data set mounted as an image. The source build has Tilt build and load the images from the `server/`, `web/` and `sdk/` directories, install both charts and run the smoke checks: that is the one end-to-end check of the server, the client, the SDK and the charts together, and it runs on your machine, never in CI.

There is no load step either way. The server reads its data from a data image, mounted read-only, so the data is there when it starts.

This is the largest path. It is for anyone who wants to see the components work together on Kubernetes. For less, [the server path](/vulnfeed/getting-started/server/) and [the client path](/vulnfeed/getting-started/client/) need no cluster.

## Prerequisites

- A running Podman machine. I built and tested this path on a macOS machine whose default connection is rootful. kind runs on Podman, and Tilt talks to the machine's API socket.
- [mise](https://mise.jdx.dev/). Every tool version is pinned in `mise.toml` (kind, Tilt, Helm, kubectl and the rest). The Makefile puts those versions first on its PATH, so `make` uses them even without `mise activate`.
- Kubernetes 1.36 or later with a container runtime that supports image volumes, because the server mounts its data as one. The kind node in this repo runs Kubernetes v1.37.0 with containerd 2.3.4, which supports it, so the local cluster has what it needs.

Clone the repository, then install the pinned tools from its `deploy/` directory:

```sh
git clone https://github.com/d-bryan/vulnfeed.git
cd vulnfeed/deploy
```

```sh
mise trust      # trust this checkout's mise.toml, once per clone
make tools      # mise install, plus the pinned helm-unittest plugin
make help       # list the targets
```

Sanity check: `make help` lists the targets. Helm plugins go into `.cache/helm` in the repo, not into your own Helm directories.

## From the published charts

Every default is published on GHCR, pinned by its multi-platform index digest and pulled anonymously: the server (`ghcr.io/d-bryan/vulnfeed:0.1.3`), the client (`ghcr.io/d-bryan/vulnfeed-client:0.1.0`) and vulnfeed's demo data image (`ghcr.io/d-bryan/vulnfeed-data:0.1.3-demo`). No values are needed, and nothing is built or loaded into the node.

### 1. Create the cluster and install

```sh
make cluster

helm install vulnfeed charts/vulnfeed --kube-context kind-vulnfeed --wait --timeout 10m
helm install vulnfeed-client charts/vulnfeed-client --kube-context kind-vulnfeed \
  --wait --timeout 5m

kubectl --context kind-vulnfeed port-forward svc/vulnfeed-client 3000:8080
```

Then open `http://127.0.0.1:3000`.

`--wait` returns once the server is ready with all its data, which means after the node pulls the demo data image (about 1.0 GB). On a fresh kind node, Kubernetes v1.37.0 on a Podman machine on Apple silicon, the charts README records 45 s for the server install, 41 s of it pulling the data image, and 5 s for the client ([charts README](https://github.com/d-bryan/vulnfeed/blob/245786022bd8d6b025c4993a03341fc21ea544a1/deploy/README.md#quick-install)).

The charts are also published to GHCR as OCI charts from 0.3.0, so the clone is only needed for `make cluster` and the pinned tools; run every command on this page from `deploy/`, unless it says otherwise. kind switches your current kube context to `kind-vulnfeed` when it creates the cluster, and these two lines install into the current context:

```sh
helm install vulnfeed oci://ghcr.io/d-bryan/charts/vulnfeed --version 0.3.0 --wait --timeout 10m
helm install vulnfeed-client oci://ghcr.io/d-bryan/charts/vulnfeed-client --version 0.3.0 --wait
```

Sanity check: **Sources** in the app shows the five demo items as `ok`. The demo set has no Palo Alto data, whose terms forbid redistribution, so **CVE → Advisories** comes back empty.

### 2. Tear it down

```sh
make cluster-delete   # delete it
```

`helm uninstall` would leave nothing behind either, since the release has no claims and no Jobs.

## From source with Tilt

This way builds the client image from `web/`, runs the server and the data from images you build from `server/`, and finishes with the smoke checks. It needs nothing beyond the clone you made above: Tilt runs the smoke checks from `server/` and `sdk/`, and it stops at load time, naming the variable, if one is missing.

The Tiltfile is at the repository root and finds the components from there (`git rev-parse --show-toplevel`, or `REPO_ROOT` when set), so the same layout works from a worktree. `VULNFEED_SRC`, `CLIENT_SRC` and `SDK_SRC` default to `server`, `web` and `sdk` under that root, and override where each one is.

It also needs about 25 GB free on the Podman machine's disk, for the node's copy of a full data image, and about 12 GB free in the host's temp directory while that image loads.

### 1. Build the server and data images

The stack runs `localhost/vulnfeed:0.1.3` and `localhost/vulnfeed-data:0.1.3`. The data image is built from `server/data`, and it needs a full export there: `make -C server export` with every default item, then [`server/scripts/verify-export-data.sh`](https://github.com/d-bryan/vulnfeed/blob/245786022bd8d6b025c4993a03341fc21ea544a1/server/scripts/verify-export-data.sh), both run from the repository root.

```sh
cd ..    # the repository root, if you are still in deploy/
make -C server export
server/scripts/verify-export-data.sh
```

The full export downloads more than 3 GB and takes about 20 minutes, and the NVD CPE feed unpacks about 8.7 GiB into the ingest container's `/tmp`, so the Podman machine needs room for it ([deploy README](https://github.com/d-bryan/vulnfeed/blob/245786022bd8d6b025c4993a03341fc21ea544a1/server/deploy/README.md)). `make export` does not write the `SHA256SUMS` file the image copies in. The script does: it compacts each SQLite file, checks every `CURRENT` pointer, then writes `data/SHA256SUMS`. It needs the `sqlite3` and `sha256sum` commands on the host.

Then build both images with vulnfeed's own targets, from the repository root:

```sh
make -C server image image-data IMAGE_TAG=0.1.3
```

`make image` builds `localhost/vulnfeed:<tag>` and `localhost/vulnfeed-ingest:<tag>`, `make image-data` builds `localhost/vulnfeed-data:<tag>`, and each replaces only its own tags. With an export already there, both took 1 min 39 s on an Apple silicon Mac ([charts README](https://github.com/d-bryan/vulnfeed/blob/245786022bd8d6b025c4993a03341fc21ea544a1/deploy/README.md#run-the-stack)).

### 2. Bring the stack up

Run everything below from the `deploy/` directory (`make -C deploy <target>` from the repository root does the same, and so does `mise run stack:up` at the root). Pick one of the next two. `make up` is for poking around, and `make e2e` is for the single yes or no.

```sh
make up     # create the kind cluster if needed, then tilt up (UI on http://localhost:10350)
```

Or, for the non-interactive run:

```sh
make e2e    # the same, non-interactive (tilt ci); exits 0 once the smoke checks pass
```

Both create the cluster if it is not there, and both set the three variables that make Tilt work on Podman. Tilt builds the client image through Podman's Docker-compatible API, then loads it into the node with `kind load`, so no local registry is needed.

Both run the charts with the dev values, not their published defaults: the server and its data come from the two images you built, and the `vulnfeed-images` step loads them into the node. `kind load` keeps an image's tag but not its multi-platform index digest, which is why the local stack stays on local tags. The step skips any image the node already has with the same image ID. The first load of the 12 GB data image takes about two minutes, and later runs skip it. Nothing is ingested: the smoke checks run as soon as the server and the client are up.

`make up TILT_ARGS=--from-source` builds the server image from `server/` instead of loading it. The data image is still loaded. `VULNFEED_IMAGE_TAG` picks the tag of both images (default `0.1.3`).

Sanity check with `make up`: the Tilt UI on `http://localhost:10350` shows `vulnfeed-images` going green first, then the server and the client, and the app and the API appear at these addresses.

| What | Where |
| --- | --- |
| Client | `http://127.0.0.1:3000` |
| API | `http://127.0.0.1:18080` |

Both are Tilt port-forwards on loopback only. The API has no authentication. The client path uses the same two ports, so stop that stack before starting this one.

Sanity check with `make e2e`: the command exits 0. It waits up to 45 minutes before it gives up. What it runs is described on [the charts page](/vulnfeed/system/charts/), and it runs the server's `check-sources.sh`, the SDK's Go example and two requests through the client against the live cluster.

### 3. Tear it down

```sh
make down   # tilt down, then delete the cluster
```

`make up` holds the terminal until you press Ctrl-C, so run `make down` from a second terminal or after you stop it. `make down` deletes the cluster, releases included, and that frees the disk the node's copy of the data image used.

## When it breaks

- **`no container socket`.** The Podman machine is not running. Start it with `podman machine start`, or set `DOCKER_HOST`.
- **Image builds fail with `failed to dial gRPC: unable to upgrade to h2c, received 404`.** BuildKit is on. Podman's API has no BuildKit session endpoint, and `make up` and `make e2e` set `DOCKER_BUILDKIT=0` for you, so this shows up when you run Tilt by hand.
- **Tilt refuses to start.** It accepts only the `kind-vulnfeed` kube context. kind switches to it when it creates the cluster, and every command in the repo names the context explicitly.
- **`[Docker Prune] ... Not Found` in the Tilt log.** Harmless. Podman does not implement the build-cache prune endpoint.
- **`vulnfeed-images` stops and names an image.** That image is missing from Podman. It prints the make target that builds it, and it stops before anything loads. Run that target in `server/` (or with `make -C server ...` from the repository root).
- **The load runs out of disk.** The data image needs about 12 GB free in the host's temp directory while `kind load` runs, and about 25 GB on the Podman machine. `make down` frees the node's copy.
- **A rebuilt image changes nothing.** The same tag with new content changes nothing in the Deployment. Re-run `vulnfeed-images` from the Tilt UI, or restart `make up`: it sees the new image ID, loads it and restarts the server.
- **On another cluster the server pod never becomes ready.** Image volumes need Kubernetes 1.36 or later and a runtime that supports them: CRI-O since 1.31, containerd since 2.1. Helm cannot see the runtime, so on one without image volumes the chart installs, the pod never becomes ready and `--wait` times out. `kubectl describe pod` on it shows why ([chart requirements](https://github.com/d-bryan/vulnfeed/blob/245786022bd8d6b025c4993a03341fc21ea544a1/deploy/charts/vulnfeed/README.md#requirements)).

## Where to go next

The commands here come from [the charts README](https://github.com/d-bryan/vulnfeed/blob/245786022bd8d6b025c4993a03341fc21ea544a1/deploy/README.md#install-with-helm) and its [Makefile](https://github.com/d-bryan/vulnfeed/blob/245786022bd8d6b025c4993a03341fc21ea544a1/deploy/Makefile). The README also covers the kind cluster, the data image, [running without image volumes](https://github.com/d-bryan/vulnfeed/blob/245786022bd8d6b025c4993a03341fc21ea544a1/deploy/README.md#without-image-volumes) and the chart checks. For why the data is an image and how the charts are checked, read [the charts page](/vulnfeed/system/charts/).
