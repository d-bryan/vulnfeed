# vulnfeed-charts

Helm charts for running vulnfeed (server and client) on Kubernetes, and a local
kind cluster on Podman to run them in.

| Path | What |
| --- | --- |
| `charts/vulnfeed` | The server: serve (the API), the ingest Jobs that load data, and PostgreSQL |
| `charts/vulnfeed-client` | The client: its nginx, proxying `/v1` to the server |
| `values/dev/`, `values/ci/` | Values for the local stack, and the minimal ones the checks render |
| `Tiltfile`, `kind/` | The local stack: a kind cluster on Podman, driven by Tilt |
| `scripts/` | The repo's checks and their tests, the smoke checks, act and Podman helpers |
| `.github/workflows/ci.yml` | CI: chart and script checks only |

The design is `docs/superpowers/specs/2026-12-01-vulnfeed-charts-design.md`;
`CONTRIBUTING.md` has the branch flow and the GitHub settings.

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
make check         # everything CI runs, plus sync-check
make lint          # helm lint --strict, minimal and dev values
make render-check  # kubeconform, digest pins, no NodePort/LoadBalancer
make unit          # helm-unittest
make package       # helm package both charts into dist/
make repo-check    # pin-check, parity-check, script-test, hooks-test, shell-lint
make sync-check    # copied role files still match the vulnfeed checkout
make sync          # refresh them from the checkout
```

`make check` runs `branch-check lint render-check unit package repo-check`
(`CHECK_TARGETS` in the Makefile), the same list the CI jobs call one each, and
`parity-check` fails if the two drift apart.

## CI

`.github/workflows/ci.yml` checks the charts and the scripts only: no
cluster, no image builds, nothing published. Its six jobs (`branch-flow`,
`lint`, `render`, `unit`, `package`, `repo`) each call one `make` target, the
`CHECK_TARGETS` list above. Run it locally with
[act](https://github.com/nektos/act) on Podman before any GitHub runner:

```sh
make ci                # as a push
make ci-pr             # as a pull request into staging
make ci-pr-master      # as a pull request from staging into master
make ci-pr-master-bad  # passes only if branch-flow refuses a feature branch into master
```

- act runs each job in the `catthehacker/ubuntu` runner image (`.actrc`) and
  reaches Podman through the same socket as Tilt.
- It runs the working tree, uncommitted changes included. From a git worktree
  it runs in a temporary clone instead, since a worktree's `.git` points
  outside what act copies into the jobs; the clone is removed afterwards.
- With `gh` logged in (or `GITHUB_TOKEN` exported), each target passes the
  token to act as the `GITHUB_TOKEN` secret, by name only, so mise's
  downloads aren't rate-limited.
- act ignores the workflow's `branches` filters: the event file decides what
  runs. `make ci-pr-master-bad` passes only when act fails *and* its log
  carries branch-check's own message, never on an unrelated failure.

## Run the stack

The vulnfeed, vulnfeed-client and vulnfeed-sdk checkouts must sit next to
this one. Tilt builds the server, ingest and client images from them.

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
- The dev values load a small data set, which takes minutes. The smoke checks
  run once the load is done. `make up TILT_ARGS=--ingest-all` loads
  everything instead (5–8 GiB of memory for the ingest pod).
- The Tilt UI's `vulnfeed-ingest-refresh-now` button runs a refresh at once
  instead of waiting for the schedule.
- When a change alters the first-load Job, Tilt deletes and re-creates it
  (Jobs are immutable), and it skips the load if the database already has
  data. An unchanged Job isn't run again.
- The siblings are found from git's common dir, so they resolve the same from
  a worktree. Override them with `VULNFEED_SRC`, `CLIENT_SRC` and `SDK_SRC`
  (or `VF_ROOT` for their parent directory). Tilt stops at load time, naming
  the variable, if one is missing.
- Tilt refuses any kube context other than `kind-vulnfeed`.

## Install with Helm

Tilt is the everyday way to run the stack. To install the charts with plain
Helm instead, into the same kind cluster:

```sh
make cluster
podman build -t localhost/vulnfeed:dev --target serve ../vulnfeed
podman build -t localhost/vulnfeed-ingest:dev --target ingest ../vulnfeed
podman build -t localhost/vulnfeed-client:dev ../vulnfeed-client
KIND_EXPERIMENTAL_PROVIDER=podman kind load docker-image --name vulnfeed \
  localhost/vulnfeed:dev localhost/vulnfeed-ingest:dev localhost/vulnfeed-client:dev

helm install vulnfeed charts/vulnfeed --kube-context kind-vulnfeed \
  -f values/dev/vulnfeed.yaml --wait --timeout 10m
helm install vulnfeed-client charts/vulnfeed-client --kube-context kind-vulnfeed \
  -f values/dev/vulnfeed-client.yaml --wait --timeout 5m

kubectl --context kind-vulnfeed port-forward svc/vulnfeed-client 3000:8080
```

- `values/dev/` points the charts at those `localhost/<name>:dev` images and
  sets fixed dev passwords. `--wait` returns once PostgreSQL, serve and the
  client are ready; the data loads in the background (see Data loading).
- Without `values/dev/`, the server chart's images are the GHCR builds,
  pinned by digest. Those repositories are private for now, so a cluster
  needs a pull secret for them:

  ```sh
  kubectl --context kind-vulnfeed create secret docker-registry ghcr \
    --docker-server=ghcr.io --docker-username=<user> --docker-password=<token>
  helm install vulnfeed charts/vulnfeed --kube-context kind-vulnfeed \
    --set 'imagePullSecrets[0].name=ghcr' \
    --set auth.postgresPassword=<pw> --set auth.ingestPassword=<pw> --set auth.servePassword=<pw>
  ```

  Passwords must match `^[A-Za-z0-9_-]+$`; the chart never generates them.

  There is no published client image yet: the client chart's `image` is
  required.
- `make down` deletes the cluster, releases included; `helm uninstall` alone
  leaves the first-load Jobs behind (see Uninstall below).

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
  the database already has data, or while another load holds vulnfeed's
  ingest lock, so re-creating it never loads twice. A full load takes about
  35 minutes and needs 5–8 GiB of memory.
- **serve and the client don't wait for it.** They come up as soon as
  PostgreSQL answers, and fill in as sources finish; `/v1/sources` shows what
  has loaded. So `helm install --wait` returns in minutes. Add
  `--wait-for-jobs` and a `--timeout` of 45m or more to wait for the load as
  well (about 35 minutes on 8 vCPUs; allow more on smaller machines).
- **If serve stays empty**, check the first-load pod: it requests 6 GiB of
  memory and 10 GiB of node disk (for `/tmp`, capped at 16 GiB), and on a
  node without that much free it stays `Pending`, which `--wait` doesn't
  report.
- **Upgrades:** each `helm upgrade` creates its own first-load Job
  (`vulnfeed-ingest-r<revision>`), so a changed Job never fails as immutable.
  It skips the load in seconds when the database has data, or when an
  earlier Job is still loading. Earlier Jobs are kept until their TTL removes
  them, so a first load that's still running finishes.
- **Uninstall:** those kept Jobs also outlive `helm uninstall` (until their
  24-hour TTL). Delete them before installing again under the same release
  name. Otherwise the new install adopts the old `vulnfeed-ingest` Job and
  runs no first load, or fails as immutable if the Job changed:

  ```sh
  kubectl --context kind-vulnfeed delete job -l app.kubernetes.io/instance=vulnfeed,app.kubernetes.io/component=ingest
  ```

- **Placement:** `ingest.nodeSelector`, `ingest.tolerations` and
  `ingest.affinity` place every load pod, the refresh's included. By default
  they prefer a node without serve; it's a soft preference, so a one-node
  cluster still schedules them.
- **Storage:** PostgreSQL's data is the chart's own claim,
  `vulnfeed-postgresql-data`, 30Gi by default. A full load is about 12 GB
  (15 GB on disk). To grow it, raise `postgresql.storage` and `helm upgrade`:
  the claim expands in place if its StorageClass allows volume expansion
  (`postgresql.storageClassName`; otherwise the upgrade is refused). It can't
  shrink, and `helm uninstall` keeps it; delete the claim to drop the data.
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

It needs three variables in Tilt's environment. `make up` and `make e2e` set
all three: `DOCKER_HOST` from `scripts/podman-socket.sh` unless you set it.

| Variable | Value | Why |
|---|---|---|
| `DOCKER_HOST` | `unix://<socket>` from `podman machine inspect <machine> --format '{{.ConnectionInfo.PodmanSocket.Path}}'` | Tilt talks to the Docker API, not the `docker` CLI, so it needs the machine's API socket. |
| `DOCKER_BUILDKIT` | `0` | Podman's API has no BuildKit session endpoint. With BuildKit on, builds fail with `failed to dial gRPC: unable to upgrade to h2c, received 404`. |
| `KIND_EXPERIMENTAL_PROVIDER` | `podman` | `kind load` must find the node container in Podman. |

Tilt also logs `[Docker Prune] … Not Found` on Podman. It's harmless: Podman
doesn't implement the build-cache prune endpoint.
