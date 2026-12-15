# vulnfeed-charts

[![ci](https://github.com/d-bryan/vulnfeed/actions/workflows/ci.yml/badge.svg?branch=master)](https://github.com/d-bryan/vulnfeed/actions/workflows/ci.yml?query=branch%3Amaster)
[![release](https://img.shields.io/github/v/release/d-bryan/vulnfeed?filter=charts%2F*&sort=semver)](https://github.com/d-bryan/vulnfeed/releases?q=charts%2F)
[![license](https://img.shields.io/github/license/d-bryan/vulnfeed)](LICENSE)

Helm charts for running vulnfeed (server and client) on Kubernetes, and a local
kind cluster on Podman to run them in. The server's data ships as an immutable
OCI image that serve mounts read-only (an image volume), so there is no
PersistentVolumeClaim and no ingest Job, and going back to older data is a
`helm rollback` to the previous image reference. Rollouts use
`maxUnavailable: 0`, every image and action is pinned by digest, and CI runs
locally under act on Podman before it runs on GitHub.

The [docs site](https://d-bryan.github.io/vulnfeed/) covers how these charts
fit with the rest of the repository: the [server](../server), the
[SDKs](../sdk), the [web client](../web) and the docs.

| Path | What |
| --- | --- |
| `charts/vulnfeed` | The server: serve (the API), reading its data from a data image mounted read-only |
| `charts/vulnfeed-client` | The client: its nginx, proxying `/v1` to the server |
| `values/dev/`, `values/ci/` | Values for the local stack, and the minimal ones the checks render |
| `kind/`, and the `Tiltfile` at the repository root | The local stack: a kind cluster on Podman, driven by Tilt (`make -C deploy up` works from anywhere) |
| `compose/` | The full stack with Compose, from published images or built from source ([README](compose/README.md)) |
| `scripts/` | The repo's checks and their tests, the smoke checks, act and Podman helpers |
| `../.github/workflows/` (`deploy*.yml`, `release-charts.yml`) | CI: the `build → test → package` chain the root `ci.yml` calls, and the charts' release |

The design is `docs/superpowers/specs/2026-12-01-vulnfeed-charts-design.md`,
with the server chart and its data replaced by
`docs/superpowers/specs/2026-12-09-sqlite-data-image-design.md`;
`CONTRIBUTING.md` has the branch flow and the GitHub settings.

## Quick install

On a Kubernetes 1.36 or later cluster whose container runtime supports image
volumes (see Install with Helm), with network access to `ghcr.io`:

```sh
git clone https://github.com/d-bryan/vulnfeed.git && cd vulnfeed/deploy
helm install vulnfeed charts/vulnfeed --wait --timeout 10m
helm install vulnfeed-client charts/vulnfeed-client --wait
kubectl port-forward svc/vulnfeed-client 3000:8080   # http://127.0.0.1:3000
```

Every default is a published image, pinned by digest and pulled anonymously,
so no values are needed. The data is vulnfeed's demo set, five feeds in a
1.0 GB image (see Data: the data image). On a fresh kind node (Kubernetes
v1.37.0 on a Podman machine, Apple silicon) the server install took 45 s, 41 s
of it pulling the data image, and the client install took 5 s.

From 0.3.0 each release is also on GHCR as an OCI chart, so the clone is
optional:

```sh
helm install vulnfeed oci://ghcr.io/d-bryan/charts/vulnfeed --version 0.3.0 --wait --timeout 10m
helm install vulnfeed-client oci://ghcr.io/d-bryan/charts/vulnfeed-client --version 0.3.0 --wait
```

## Prerequisites

For the checks and the local stack:

- Podman, with a running machine on macOS. kind's Podman provider runs
  rootful or rootless; rootless needs cgroup v2 with controller delegation
  on the Linux host (kind's [rootless guide](https://kind.sigs.k8s.io/docs/user/rootless/)).
  This stack is run on a macOS Podman machine whose default connection is
  rootful; rootless is untested here.
- [mise](https://mise.jdx.dev/). Every tool version is pinned in `mise.toml`.
  The Makefile puts those pinned versions first on its PATH, so `make` uses
  them even without `mise activate`.
- To run the stack: the vulnfeed images `localhost/vulnfeed:0.1.3` and
  `localhost/vulnfeed-data:0.1.3` in Podman, built in `server/`
  (see Run the stack), about 25 GB free on the Podman machine's disk for the node's copy of the
  data image, and about 12 GB free in the host's temp directory while it
  loads (see Data: the data image).

```sh
mise trust      # trust this checkout's mise.toml, once per clone
make tools      # mise install, plus the pinned helm-unittest plugin
make help       # list the targets
```

Helm plugins go into `.cache/helm` in the repo (git-ignored), not your own Helm
directories. helm-unittest is installed from its release tarball after a
SHA-256 check against the hash in its signed provenance file.

## Chart checks

```sh
make check          # everything CI runs
make lint           # helm lint --strict, minimal and dev values
make render-check   # kubeconform, digest pins, no NodePort/LoadBalancer
make unit           # helm-unittest
make package        # helm package both charts into dist/
make repo-check     # pin-check, parity-check, script-test, hooks-test, shell-lint, docs-check
make version-check  # the charts share one version, the manifest's (release-please owns it)
make docs           # regenerate the chart READMEs (helm-docs)
```

`make check` runs `version-check lint render-check unit package repo-check
compose-drift` (`CHECK_TARGETS` in the Makefile). CI's one job runs `make
tools check`, and `parity-check` fails if a workflow's `run:` stops being one
`make` call or `check` stops running that list. The branch rule (only
`feature/<name>` branches merge into `master`) is repository-wide: a step of
the root `ci.yml`'s `repo-checks` job.

Each chart has its own README (`charts/*/README.md`, generated by helm-docs
from the values comments), install notes (`NOTES.txt`) and a `helm test` pod:

```sh
helm test vulnfeed --kube-context kind-vulnfeed
helm test vulnfeed-client --kube-context kind-vulnfeed
```

## CI

The workflows check the charts and the scripts: no cluster, no image builds.
They live in the repository root's `.github/workflows/`: `deploy.yml` is a
reusable workflow with one job, `make tools check`, that the root `ci.yml`
calls on a pull request when something under `deploy/` (or what it depends
on) changed, and on every push to `master`. When release-please's charts
release pull request is merged, the `charts/vX.Y.Z` tag push starts
`release-charts.yml`: once `ci-ok` has passed on the tagged `master` commit,
it pushes the packaged charts to GHCR as OCI artifacts and attaches them to
the GitHub Release release-please created for the tag. CONTRIBUTING has
the jobs, the required checks and how to release. Run them locally with
[act](https://github.com/nektos/act) on Podman before any GitHub runner:

```sh
make ci                # the charts' CI (deploy.yml)
make ci-pr-master-bad  # passes only if the root ci.yml's repo-checks job refuses staging into master
make ci-release        # make release for charts/v<chart version>, as a dry run (no act)
```

- act runs from the repository root, in each job's `catthehacker/ubuntu`
  runner image (the root `.actrc`), and reaches Podman through the same
  socket as Tilt. act's artifact server isn't reachable from the Podman VM's
  containers, so act runs without one; no charts job uploads an artifact.
- The jobs run in `linux/amd64` containers, like GitHub's `ubuntu-24.04`
  runners; without that flag act reuses whichever variant of the runner image
  is already cached. On Apple silicon the Podman machine runs amd64 through
  Rosetta, so create it with Rosetta on (`machine.rosetta = true` in
  `containers.conf`, read only when the machine is created). Under qemu
  emulation instead, helm-docs 1.14.2 (built with Go 1.22) crashes with
  SIGSEGV in `docs-check`. `ACT_CONTAINER_ARCH=linux/arm64` runs the host's
  own architecture on a machine without Rosetta.
- It runs the working tree, uncommitted changes included. From a git worktree
  it runs in a temporary clone instead, since a worktree's `.git` points
  outside what act copies into the jobs; the clone is removed afterwards.
- With `gh` logged in (or `GITHUB_TOKEN` exported), each target passes the
  token to act as the `GITHUB_TOKEN` secret, by name only, so mise's
  downloads aren't rate-limited.
- act ignores the workflows' `branches` and `tags` filters, so each target
  names its workflow (`-W`). `make ci-pr-master-bad` passes only when act
  fails *and* its log carries branch-check's own message, never on an
  unrelated failure. `release-charts.yml` is only callable, so act has no
  event to start it: `make ci-release` runs `make release` itself as a dry
  run, which prints the `helm push` and `gh release upload` commands it would
  run and checks the tag against the current branch, since the work isn't on
  `master` yet.

## Run the stack

Run it from this repository: `server/`, `web/` and `sdk/` are the directories
next to this one. Tilt builds the client image from the repository root
with `web/Dockerfile`; serve and its data
come from the local vulnfeed images (built in `server/`), which Tilt loads
into the node.

```sh
make up     # create the kind cluster if needed, then tilt up (UI on http://localhost:10350)
make e2e    # the same, non-interactive (tilt ci); exits 0 once the smoke checks pass
make down   # tilt down, then delete the cluster
```

| What           | Where                     |
| -------------- | ------------------------- |
| Client         | http://127.0.0.1:3000     |
| API            | http://127.0.0.1:18080    |

- Both are Tilt port-forwards on loopback only; the API has no
  authentication.
- `make up` runs the charts with `values/dev/`, not their published
  defaults: serve from `localhost/vulnfeed:0.1.3`, reading every source from
  `localhost/vulnfeed-data:0.1.3`. `kind load` keeps an image's tag but not
  its multi-platform index digest, so the local stack stays on local tags.
  There is no load step: the data is there
  when serve starts, and the smoke checks run as soon as serve and the client
  are up.
- The `vulnfeed-images` step (`scripts/load-images.sh`) loads both images
  into the node with `kind load`, skipping any the node already has with the
  same image ID. The first load of the 12 GB data image takes about two
  minutes; after that it's skipped.
- After rebuilding an image under the same tag, re-run `vulnfeed-images` from
  the Tilt UI (or restart `make up`): it sees the new image ID, loads it and
  restarts serve, since the Deployment itself didn't change.
- `make up TILT_ARGS=--from-source` builds serve from `server/`
  instead of loading its image; the data image is still loaded.
- `VULNFEED_IMAGE_TAG` picks the tag of both images (default `0.1.3`).
- Build both images with the server's own targets. `image-data` packs the
  export in `server/data/`, so run `make -C ../server export` first (every
  enabled source; it takes a while):

  ```sh
  make -C ../server image image-data IMAGE_TAG=0.1.3
  ```

  `make image` builds `localhost/vulnfeed:<tag>` and
  `localhost/vulnfeed-ingest:<tag>`, `make image-data` builds
  `localhost/vulnfeed-data:<tag>`, and each replaces only its own tags. With
  an export already there, both took 1 min 39 s on an Apple silicon Mac.
- A missing image stops `vulnfeed-images` before anything loads, with its
  name and the make target that builds it.
- `server/`, `web/` and `sdk/` are found from git's top level
  (`git rev-parse --show-toplevel`), so they resolve the same from a
  worktree, which is a full tree of its own. Override them with
  `VULNFEED_SRC`, `CLIENT_SRC` and `SDK_SRC` (or `REPO_ROOT` for the
  repository root, which moves all three). The client image always builds
  with the repository root as its context, so `CLIENT_SRC` only picks the
  directory of the Dockerfile and its `.dockerignore`. Tilt stops at load time, naming the variable, if one is
  missing.
- Tilt refuses any kube context other than `kind-vulnfeed`.

## Install with Helm

Tilt is the everyday way to run the stack. To install the charts with plain
Helm instead, into the same kind cluster:

```sh
make cluster

helm install vulnfeed charts/vulnfeed --kube-context kind-vulnfeed --wait --timeout 10m
helm install vulnfeed-client charts/vulnfeed-client --kube-context kind-vulnfeed \
  --wait --timeout 5m

kubectl --context kind-vulnfeed port-forward svc/vulnfeed-client 3000:8080
```

- Every default is published on GHCR, pinned by its multi-platform index
  digest and pulled anonymously: serve (`ghcr.io/d-bryan/vulnfeed:0.1.3`),
  the client (`ghcr.io/d-bryan/vulnfeed-client:0.1.0`) and vulnfeed's demo
  data image (`ghcr.io/d-bryan/vulnfeed-data:0.1.3-demo`). Nothing needs
  `kind load`.
- `--wait` returns once serve is ready, with all its data: the node pulls
  the demo data image (about 1.0 GB) before serve starts.
- The demo data is a small set (see Data: the data image). For every
  source, build a full data image, push it to a registry the nodes can reach
  and set `data.image` (and `imagePullSecrets` for a private registry: the
  kubelet pulls the data image with the pod's pull secrets).
- The server chart needs Kubernetes 1.36 or later, where image volumes are
  stable (beta from 1.33, on by default from 1.35); its `kubeVersion` makes
  `helm install` refuse an older cluster. The nodes' container runtime must
  support image volumes too: CRI-O since 1.31, containerd since 2.1, and
  containerd recommends 2.3.0 or later for Kubernetes 1.36. kind v0.33.0's
  containerd 2.3.4 works; nothing else has been tried. Helm can't see the
  runtime, so on one without image volumes the install succeeds and serve's
  pod never becomes Ready (`--wait` times out); `kubectl describe pod` on it
  shows why, and the install notes print that command.
- `helm uninstall` leaves nothing behind: the release has no claims and no
  Jobs.

### Without image volumes

The chart has no fallback for a runtime without image volumes, by design. One
could be added: an init container that copies `data.path` out of the data
image into an `emptyDir` (or a Job that fills a PersistentVolumeClaim), with
serve reading that copy. The cost is a full copy per pod before serve starts
(2.9 GB for the demo data, about 12 GB for full data), node disk for that
copy, and a second way of loading data to test and keep in step. It's a
design decision, not built.

### From 0.1.x

0.2.0 has no PostgreSQL, so there is nothing to upgrade in place. Uninstall,
delete what 0.1.x kept on purpose, then install 0.2.0:

```sh
helm uninstall vulnfeed --kube-context kind-vulnfeed
kubectl --context kind-vulnfeed delete pvc vulnfeed-postgresql-data
kubectl --context kind-vulnfeed delete job -l app.kubernetes.io/instance=vulnfeed,app.kubernetes.io/component=ingest
helm install vulnfeed charts/vulnfeed --kube-context kind-vulnfeed --wait --timeout 10m
```

## Local cluster

```sh
make cluster          # create the kind cluster "vulnfeed" (no-op if it exists)
make cluster-delete   # delete it
```

- The cluster has one node, pinned by digest in `kind/cluster.yaml`
  (Kubernetes v1.37.0, kind v0.33.0's default image).
- Every kind call uses `KIND_EXPERIMENTAL_PROVIDER=podman`; the Makefile
  exports it.
- kind switches your current kube context to `kind-vulnfeed` when it creates
  the cluster. Commands in this repo name the context explicitly
  (`--context kind-vulnfeed`) rather than relying on that.
- There are no `extraPortMappings`. The only published port is kind's
  Kubernetes API server, on `127.0.0.1` (a random port); workloads are
  reached only through Tilt port-forwards on `127.0.0.1`.

## Data: the data image

serve reads vulnfeed's SQLite files from `data.image`, an image volume
mounted read-only at `/var/lib/vulnfeed` (its `storage.dir`). The data image
holds the whole `storage.dir` tree under `var/lib/vulnfeed/` (`data.path`),
built by the same vulnfeed version as serve. Nothing in the cluster writes
it, and nothing loads data: new data is a new image.

The default is vulnfeed's demo data image,
`ghcr.io/d-bryan/vulnfeed-data:0.1.3-demo`, pinned by digest. It holds five
items (`cve/mitre`, `oval/debian-12`, `oval/alpine-3.24`, `msrc/msrc` and
`cpe/nvd`), about 1.0 GB to pull and 2.9 GB unpacked: enough to try the API
and the client without a sync. Palo Alto's terms forbid redistribution, so
its advisories aren't in it, and the client's CVE > Advisories screen comes
back empty. Each feed keeps its own terms, listed in the image at
`/usr/share/doc/vulnfeed/DATA-SOURCES.md`; the server's
[demo data image notes](https://github.com/d-bryan/vulnfeed/blob/master/deploy/README.md#demo-data-image)
say how it is built.

A full data image, with every enabled source, is about 12 GB and is built
in `server/` from an export (the steps below). The local stack
(`make up`) runs one, `localhost/vulnfeed-data:0.1.3`.

- **Staleness:** `config.stale_after` is 18 days. A data image is meant to be
  published every 14 days; once the mounted data is older than 18 days,
  `/v1/sources` reports it `stale`: the sign a data release is overdue.
- **Rollout:** a new `data.image` rolls serve with `maxUnavailable: 0`, so
  the new pod (image pulled, files there) is ready before the old one goes.
  On a cluster that pulls from a registry each node pulls the image first,
  about 12 GB for full data; `serve.progressDeadlineSeconds` (1800) allows
  for it, and `helm upgrade --wait` needs a `--timeout` as long (Helm's
  default is 5m).
- **Disk:** a node keeps the data image's content and its unpacked snapshot.
  In the kind node, loading `localhost/vulnfeed-data:0.1.2` used about 22 GB
  of the Podman machine's disk, on top of Podman's own copy. `make down`
  frees it.

To build and publish full data by hand (until there is a pipeline):

1. In `server/`, update the export and build the data image
   under a **new tag**:

   ```sh
   make export                       # every enabled source into data/
   make image-data IMAGE_TAG=<new>   # localhost/vulnfeed-data:<new>
   ```

2. Load it into the nodes, or push it:

   ```sh
   KIND_EXPERIMENTAL_PROVIDER=podman kind load docker-image localhost/vulnfeed-data:<new> --name vulnfeed
   ```

3. Roll it out, and roll back the same way:

   ```sh
   helm upgrade vulnfeed charts/vulnfeed --kube-context kind-vulnfeed \
     --reset-then-reuse-values --set data.image=localhost/vulnfeed-data:<new> \
     --wait --timeout 30m
   helm rollback vulnfeed --kube-context kind-vulnfeed
   ```

A new tag per data build matters: the same tag with new content changes
nothing in the Deployment, so `helm upgrade` restarts nothing. (Under Tilt,
`vulnfeed-images` handles that case by restarting serve.)

## How images reach kind on Podman

Tilt's built-in kind support works on Podman without a local registry. Tilt
builds through Podman's Docker-compatible API, then loads each image into the
node with `kind load` (it logs `Loading image to KIND`). No ctlptl and no
registry container are needed.

The images Tilt doesn't build (serve's and the data image) go the same way,
through `scripts/load-images.sh` in the `vulnfeed-images` step: it compares
Podman's image ID with the node's (`crictl inspecti`) and runs `kind load
docker-image` only when they differ. `kind load` saves the image to a
temporary tar under the host's temp directory and imports that into the
node, so a data image load needs about 12 GB free there while it runs.

It needs three variables in Tilt's environment. `make up` and `make e2e` set
all three: `DOCKER_HOST` from `scripts/podman-socket.sh` unless you set it.

| Variable | Value | Why |
|---|---|---|
| `DOCKER_HOST` | `unix://<socket>` from `podman machine inspect <machine> --format '{{.ConnectionInfo.PodmanSocket.Path}}'` | Tilt talks to the Docker API, not the `docker` CLI, so it needs the machine's API socket. |
| `DOCKER_BUILDKIT` | `0` | Podman's API has no BuildKit session endpoint. With BuildKit on, builds fail with `failed to dial gRPC: unable to upgrade to h2c, received 404`. |
| `KIND_EXPERIMENTAL_PROVIDER` | `podman` | `kind load` must find the node container in Podman (the `vulnfeed-images` step sets it too). |

Tilt also logs `[Docker Prune] … Not Found` on Podman. It's harmless: Podman
doesn't implement the build-cache prune endpoint.

## How this was built

I set the design and the gates before any code: the specs in
[`docs/superpowers/specs/`](docs/superpowers/specs/) (the charts, kind, Tilt
and local-first CI, approved on 2026-12-01; the switch to a data image after
vulnfeed moved to SQLite, approved on 2026-12-09) and the checks every change
had to pass. Coding agents (Claude Code) wrote the implementation, one task at
a time, from the plans in [`docs/superpowers/plans/`](docs/superpowers/plans/).
The gate is `make check` (helm lint, kubeconform, digest pins, helm-unittest,
packaging, the script and hook tests), the CI chain under act, and for
anything that changes what runs, `make e2e`: a kind cluster, Tilt and the
smoke checks against the real server, client and SDK. [`CLAUDE.md`](CLAUDE.md)
holds the instructions the agents work from, and [`.claude/`](.claude/) holds
the hooks (a Bash guard that keeps them to the `vulnfeed` kind cluster, plus
pin, lint and shell checks on every edit) and two skills, one for that gate
and one for re-pinning to a new vulnfeed release. The commit history is the
agents' task-level record, about 110 commits between 2026-12-01 and
2026-12-10.

## License

Copyright 2026 Dylan Bryan. Licensed under the [Apache License, Version 2.0](LICENSE).
