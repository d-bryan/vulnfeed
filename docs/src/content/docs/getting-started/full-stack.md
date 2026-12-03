---
title: Run the whole stack on a local cluster
description: Three make targets bring up a kind cluster on Podman, build all the images with Tilt, load a small data set and run the end-to-end check.
sidebar:
  order: 3
  label: Full stack
---

The full stack is `make up`, `make e2e` and `make down` in vulnfeed-charts. It creates a kind cluster on Podman, has Tilt build the server, ingest and client images from your sibling checkouts, installs both Helm charts and runs the smoke checks. Nothing in this path runs in CI. It is the one end-to-end check of all four repos together, and it runs on your machine.

This is the largest path. It is for anyone who wants to see the four repos work together on Kubernetes. For less, [the server path](/vulnfeed-docs/getting-started/server/) and [the client path](/vulnfeed-docs/getting-started/client/) need no cluster.

## Prerequisites

- A running Podman machine. This path expects `docker` to be Podman, with a rootful default connection. It is built around Podman: Tilt talks to the machine's API socket and kind runs on Podman.
- [mise](https://mise.jdx.dev/). Every tool version is pinned in `mise.toml` (kind, Tilt, Helm, kubectl and the rest). The Makefile puts those versions first on its PATH, so `make` uses them even without `mise activate`.
- All four repos in one directory. Tilt builds the server, ingest and client images from the sibling checkouts, and it stops at load time, naming the variable, if one is missing.

```sh
git clone https://github.com/d-bryan/vulnfeed.git
git clone https://github.com/d-bryan/vulnfeed-sdk.git
git clone https://github.com/d-bryan/vulnfeed-client.git
git clone https://github.com/d-bryan/vulnfeed-charts.git
```

The siblings are found from git's common dir, so the same layout works from a worktree. `VULNFEED_SRC`, `CLIENT_SRC` and `SDK_SRC` override where each one is, and `VF_ROOT` sets their parent directory. Run everything below from the `vulnfeed-charts` directory.

## 1. Install the pinned tools

```sh
make tools      # mise install, plus the pinned helm-unittest plugin
```

Sanity check: `make help` lists the targets. Helm plugins go into `.cache/helm` in the repo, not into your own Helm directories.

## 2. Bring the stack up

Pick one of the next two. `make up` is for poking around, and `make e2e` is for the single yes or no.

```sh
make up     # create the kind cluster if needed, then tilt up (UI on http://localhost:10350)
```

Or, for the non-interactive run:

```sh
make e2e    # the same, non-interactive (tilt ci); exits 0 once the smoke checks pass
```

Both create the cluster if it is not there, and both set the three variables that make Tilt work on Podman. Tilt builds through Podman's Docker-compatible API, then loads each image into the node with `kind load`, so no local registry is needed.

The dev values load a small data set, which takes minutes. The smoke checks run once the load is done. `make up TILT_ARGS=--ingest-all` loads everything instead. That needs 5 to 8 GiB of memory for the ingest pod and takes about 35 minutes on 8 vCPUs, so it is not where to start.

Sanity check with `make up`: the Tilt UI on `http://localhost:10350` shows each resource going green, and the app and the API appear at these addresses.

| What | Where |
| --- | --- |
| Client | `http://127.0.0.1:3000` |
| API | `http://127.0.0.1:18080` |

Both are Tilt port-forwards on loopback only. The API has no authentication. The client path uses the same two ports, so stop that stack before starting this one.

Sanity check with `make e2e`: the command exits 0. It waits up to 45 minutes before it gives up. What it runs is described on [the charts page](/vulnfeed-docs/system/charts/), and it runs the server's `check-sources.sh`, the SDK's Go example and two requests through the client against the live cluster.

## 3. Tear it down

```sh
make down   # tilt down, then delete the cluster
```

`make up` holds the terminal until you press Ctrl-C, so run `make down` from a second terminal or after you stop it. `make down` deletes the cluster, releases included.

## When it breaks

- **`no container socket`.** The Podman machine is not running. Start it with `podman machine start`, or set `DOCKER_HOST`.
- **Image builds fail with `failed to dial gRPC: unable to upgrade to h2c, received 404`.** BuildKit is on. Podman's API has no BuildKit session endpoint, and `make up` and `make e2e` set `DOCKER_BUILDKIT=0` for you, so this shows up when you run Tilt by hand.
- **Tilt refuses to start.** It accepts only the `kind-vulnfeed` kube context. kind switches to it when it creates the cluster, and every command in the repo names the context explicitly.
- **`[Docker Prune] ... Not Found` in the Tilt log.** Harmless. Podman does not implement the build-cache prune endpoint.
- **The API stays empty.** The first-load pod asks for 6 GiB of memory and 10 GiB of node disk. On a node without that much free it stays `Pending`, and `--wait` does not report it. `/v1/sources` shows what has loaded.

## Where to go next

The commands here come from [the charts README](https://github.com/d-bryan/vulnfeed-charts/blob/4de5a3ab0792135097d306f2347765bb6bf4d078/README.md#run-the-stack) and its [Makefile](https://github.com/d-bryan/vulnfeed-charts/blob/4de5a3ab0792135097d306f2347765bb6bf4d078/Makefile). The README also covers installing the charts with plain Helm, the kind cluster, data loading and the chart checks. For why the charts build from sibling checkouts and pin images by digest, read [the charts page](/vulnfeed-docs/system/charts/).
