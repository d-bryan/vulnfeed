# vulnfeed-charts

Helm charts for running vulnfeed (server and client) on Kubernetes, and a local
kind cluster on Podman to run them in.

> Work in progress. The charts, Tiltfile and CI land in later phases; see
> `docs/superpowers/plans/2026-12-01-vulnfeed-charts.md`.

## Prerequisites

- A running Podman machine. On this setup `docker` is Podman, and the
  machine's default connection is rootful.
- [mise](https://mise.jdx.dev/). Every tool version is pinned in `mise.toml`.
  The Makefile puts those pinned versions first on its PATH, so `make` uses
  them even without `mise activate`.

```sh
make tools      # mise install, plus the pinned helm-unittest plugin
make help       # list the targets
```

Helm plugins go into `.cache/helm` in the repo (git-ignored), not your own Helm
directories. helm-unittest is installed from its release tarball after a
SHA-256 check against the hash in its signed provenance file.

## Chart checks

```sh
make lint          # helm lint --strict, minimal and dev values
make render-check  # kubeconform, digest pins, no NodePort/LoadBalancer
make unit          # helm-unittest
make script-test   # tests for the shell scripts (scripts/tests/)
make sync-check    # copied role files still match the vulnfeed checkout
make sync          # refresh them from the checkout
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

## Data loading

With `ingest.enabled` (on in `values/dev/`), the server chart loads data
itself, in the background:

- **First load:** a Job that waits for PostgreSQL, then loads every source
  (`ingest all`, the chart's default `ingest.jobs`). It skips everything when
  the database already has data, so re-creating it never loads twice. A full
  load takes about 35 minutes and needs 5–8 GiB of memory.
- **serve and the client don't wait for it.** They come up as soon as
  PostgreSQL answers, and fill in as sources finish; `/v1/sources` shows what
  has loaded. So `helm install --wait` returns in minutes. Add
  `--wait-for-jobs` and a `--timeout` of 45m or more to wait for the load as
  well (about 35 minutes on 8 vCPUs; allow more on smaller machines).
- **If serve stays empty**, check the first-load pod: it requests 6 GiB of
  memory, and on a node without that much free it stays `Pending`, which
  `--wait` doesn't report.
- **Refresh:** a CronJob reloads at 03:00 UTC on the 1st and 15th
  (`ingest.refresh`). vulnfeed's `stale_after` is set to 18 days to match.

`values/dev/vulnfeed.yaml` loads a small set instead, so `make up` takes
minutes; layer `values/dev/ingest-all.yaml` on top for everything.

A failed load isn't retried. To recover without waiting for the schedule, run
a refresh by hand. It always loads, whereas re-running the first-load Job
skips everything once any load has succeeded:

```sh
kubectl --context kind-vulnfeed create job --from=cronjob/vulnfeed-ingest-refresh vulnfeed-ingest-refresh-manual
```

## How images reach kind on Podman

Tilt's built-in kind support works on Podman without a local registry. Tilt
builds through Podman's Docker-compatible API, then loads each image into the
node with `kind load` (it logs `Loading image to KIND`). No ctlptl and no
registry container are needed.

It needs three variables in Tilt's environment:

| Variable | Value | Why |
|---|---|---|
| `DOCKER_HOST` | `unix://<socket>` from `podman machine inspect <machine> --format '{{.ConnectionInfo.PodmanSocket.Path}}'` | Tilt talks to the Docker API, not the `docker` CLI, so it needs the machine's API socket. |
| `DOCKER_BUILDKIT` | `0` | Podman's API has no BuildKit session endpoint. With BuildKit on, builds fail with `failed to dial gRPC: unable to upgrade to h2c, received 404`. |
| `KIND_EXPERIMENTAL_PROVIDER` | `podman` | `kind load` must find the node container in Podman. |

Tilt also logs `[Docker Prune] … Not Found` on Podman. It's harmless: Podman
doesn't implement the build-cache prune endpoint.
