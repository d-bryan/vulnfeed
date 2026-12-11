---
title: Run the whole stack on a local cluster
description: Three make targets bring up a kind cluster on Podman, load the server and data images with Tilt, build the client and run the end-to-end check.
sidebar:
  order: 3
  label: Full stack
---

The full stack is `make up`, `make e2e` and `make down` in vulnfeed-charts. It creates a kind cluster on Podman, has Tilt load the server image and the data image you built in the vulnfeed checkout, builds the client image from its checkout, installs both Helm charts and runs the smoke checks. Nothing in this path runs in CI. It is the one end-to-end check of all four repos together, and it runs on your machine.

There is no load step. The server reads its data from the data image, mounted read-only, so the data is there when it starts.

This is the largest path. It is for anyone who wants to see the four repos work together on Kubernetes. For less, [the server path](/vulnfeed-docs/getting-started/server/) and [the client path](/vulnfeed-docs/getting-started/client/) need no cluster.

## Prerequisites

- A running Podman machine. I built and tested this path with `docker` pointing at Podman and a rootful default connection. Tilt talks to the machine's API socket, and kind runs on Podman.
- About 25 GB free on the Podman machine's disk, for the node's copy of the data image, and about 12 GB free in the host's temp directory while that image loads.
- [mise](https://mise.jdx.dev/). Every tool version is pinned in `mise.toml` (kind, Tilt, Helm, kubectl and the rest). The Makefile puts those versions first on its PATH, so `make` uses them even without `mise activate`.
- All four repos in one directory. Tilt builds the client image from its sibling checkout and runs the smoke checks from the server's and the SDK's, and it stops at load time, naming the variable, if one is missing.
- Kubernetes 1.36 or later, because the server mounts its data as an image volume. The kind node in this repo runs Kubernetes v1.37.0 with containerd 2.3.4, which supports it, so the local stack has what it needs.

```sh
git clone https://github.com/d-bryan/vulnfeed.git
git clone https://github.com/d-bryan/vulnfeed-sdk.git
git clone https://github.com/d-bryan/vulnfeed-client.git
git clone https://github.com/d-bryan/vulnfeed-charts.git
```

The siblings are found from git's common dir, so the same layout works from a worktree. `VULNFEED_SRC`, `CLIENT_SRC` and `SDK_SRC` override where each one is, and `VF_ROOT` sets their parent directory.

The stack also needs the two vulnfeed images, `localhost/vulnfeed:0.1.2` and `localhost/vulnfeed-data:0.1.2`, in Podman. Build them in the `vulnfeed` checkout, with `0.1.2` as the tag. The data image is built from the checkout's `data/` directory, and it needs a full export there: `make export` with every default item, then [`scripts/verify-export-data.sh`](https://github.com/d-bryan/vulnfeed/blob/4e8bc7d7e7e620e12bebbae5dc438c5bca67b50a/scripts/verify-export-data.sh), both run from the `vulnfeed` checkout.

```sh
make export
scripts/verify-export-data.sh
```

The full export downloads more than 3 GB and takes about 20 minutes, and the NVD CPE feed unpacks about 8.7 GiB into the ingest container's `/tmp`, so the Podman machine needs room for it ([deploy README](https://github.com/d-bryan/vulnfeed/blob/4e8bc7d7e7e620e12bebbae5dc438c5bca67b50a/deploy/README.md)). `make export` does not write the `SHA256SUMS` file the image copies in. The script does: it compacts each SQLite file, checks every `CURRENT` pointer, then writes `data/SHA256SUMS`. It needs the `sqlite3` and `sha256sum` commands on the host.

Then build the two images, from the same checkout:

```sh
podman build --target serve -t localhost/vulnfeed:<tag> .
podman build --target data -t localhost/vulnfeed-data:<tag> -f Dockerfile ./data
```

Don't use vulnfeed's `make image` for this. It first removes every image whose name contains `vulnfeed`, the ones this stack uses included, and it tags its builds `:local`.

Run everything below from the `vulnfeed-charts` directory.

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

Both create the cluster if it is not there, and both set the three variables that make Tilt work on Podman. Tilt builds the client image through Podman's Docker-compatible API, then loads it into the node with `kind load`, so no local registry is needed.

The server and its data come from the two images you built, and the `vulnfeed-images` step loads them into the node. It skips any image the node already has with the same image ID. The first load of the 12 GB data image takes about two minutes, and later runs skip it. The chart's defaults name both images, so nothing is ingested: the smoke checks run as soon as the server and the client are up.

`make up TILT_ARGS=--from-source` builds the server image from the vulnfeed checkout instead of loading it. The data image is still loaded.

Sanity check with `make up`: the Tilt UI on `http://localhost:10350` shows `vulnfeed-images` going green first, then the server and the client, and the app and the API appear at these addresses.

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

`make up` holds the terminal until you press Ctrl-C, so run `make down` from a second terminal or after you stop it. `make down` deletes the cluster, releases included, and that frees the disk the node's copy of the data image used.

## When it breaks

- **`no container socket`.** The Podman machine is not running. Start it with `podman machine start`, or set `DOCKER_HOST`.
- **Image builds fail with `failed to dial gRPC: unable to upgrade to h2c, received 404`.** BuildKit is on. Podman's API has no BuildKit session endpoint, and `make up` and `make e2e` set `DOCKER_BUILDKIT=0` for you, so this shows up when you run Tilt by hand.
- **Tilt refuses to start.** It accepts only the `kind-vulnfeed` kube context. kind switches to it when it creates the cluster, and every command in the repo names the context explicitly.
- **`[Docker Prune] ... Not Found` in the Tilt log.** Harmless. Podman does not implement the build-cache prune endpoint.
- **`vulnfeed-images` stops and names an image.** That image is missing from Podman. It prints the command that builds just that one, and it stops before anything loads. Run it in the vulnfeed checkout, using the two `podman build` commands above.
- **The load runs out of disk.** The data image needs about 12 GB free in the host's temp directory while `kind load` runs, and about 25 GB on the Podman machine. `make down` frees the node's copy.
- **A rebuilt image changes nothing.** The same tag with new content changes nothing in the Deployment. Re-run `vulnfeed-images` from the Tilt UI, or restart `make up`: it sees the new image ID, loads it and restarts the server.
- **On another cluster the server pod never starts.** Image volumes need Kubernetes 1.36 or later and a runtime that supports them. On a runtime without that support the chart installs, but the pod stays down and `--wait` times out.

## Where to go next

The commands here come from [the charts README](https://github.com/d-bryan/vulnfeed-charts/blob/a9c50de10821a94ff9493cf4449071abb3b96d8c/README.md#run-the-stack) and its [Makefile](https://github.com/d-bryan/vulnfeed-charts/blob/a9c50de10821a94ff9493cf4449071abb3b96d8c/Makefile). The README also covers installing the charts with plain Helm, the kind cluster, the data image and the chart checks. For why the data is an image and the charts build from sibling checkouts, read [the charts page](/vulnfeed-docs/system/charts/).
