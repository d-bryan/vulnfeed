# vulnfeed-charts on SQLite: serve reads a data image

Status: draft for the owner's review (2026-12-09). It replaces parts of
`2026-12-01-vulnfeed-charts-design.md`: the server chart, the data load and
refresh, the Tiltfile's data resources, the copied upstream files and the
password rules. Everything that document says about the client chart, CI, act,
the branch flow and pinning still holds unless this one says otherwise.

## Intent

vulnfeed dropped PostgreSQL in v0.1.1. All data is now SQLite files under one
directory, `storage.dir`, which `vulnfeed ingest` writes and `vulnfeed serve`
only reads. The SDKs and the client demo have moved over already; the charts
still deploy PostgreSQL, passwords and a 20-35 minute first load.

The owner has a full export of that directory (12.2 GB, 28 items) and has
built three multi-platform (`linux/amd64`, `linux/arm64`) images from vulnfeed
`7b6b2c1`, tagged 0.1.2 and kept local: `localhost/vulnfeed:0.1.2` (serve),
`localhost/vulnfeed-ingest:0.1.2` and `localhost/vulnfeed-data:0.1.2` (the
export). vulnfeed's Go code is unchanged since v0.1.1; 0.1.2 adds image labels
and the `data` build stage. Pushing to GHCR doesn't work yet (it needs a token
with other permissions, which the owner is not generating now), so this work
uses only the local images.

Why (owner): starting with the data is "the whole point of updating the
backend". Who it is for: both the owner's `make up` loop and someone running
`helm install`. And it should be the production-like design (owner,
2026-12-09): data shipped as a versioned, immutable artifact and rolled out
like code, with serve stateless.

## Goals

- `charts/vulnfeed` deploys vulnfeed 0.1.2 as a stateless serve Deployment
  that mounts the data image read-only as its `storage.dir`. No PostgreSQL, no
  Secret, no passwords, no volume claim, no in-cluster ingest.
- A new install with the chart's defaults serves all 28 items from its first
  ready pod. There is no load step.
- New data is a new data image: changing `data.image` rolls the Deployment
  with no downtime (new pods ready before old ones go), and rolling back is
  setting the previous image.
- `make up` / `make e2e` run the same chart defaults a `helm install` user
  gets, on the owner's local images.
- Docs, values comments, unit tests, scripts and CLAUDE.md describe this
  design only; PostgreSQL-era figures and rules are gone.

## Non-goals

- Building or publishing images, and the pipeline that refreshes the data
  (ingest, build a data image, publish, bump the chart). The images come from
  the vulnfeed repo; publishing is the owner's, later. This work documents the
  refresh steps by hand and nothing here depends on publishing.
- Any in-cluster ingest: no first-load Job, no refresh CronJob, no ingest
  image in the chart.
- A second mode with a volume claim seeded from the image and refreshed in
  place (the approach this one replaced; see Approaches).
- Changes to `charts/vulnfeed-client`: its image, env and probes don't change.
- An umbrella chart, Ingress, TLS, HPA, PodDisruptionBudget, metrics (as in
  the 2026-12-01 design).

## Anti-goals (a failure even if it works)

- Anything in the cluster writing vulnfeed's data.
- serve starting without its data (an empty or partial `storage.dir`).
- A data change that drops serving capacity while it rolls out.
- Anything from the 2026-12-01 anti-goals: the API off loopback, unpinned
  images/actions/tools (beyond the labelled `localhost/<name>:0.1.2`
  workaround in "Image references"), CI that differs from `make check`,
  charts that only work under Tilt, touching another kube context or another
  project's containers.

## Facts the design rests on

Checked 2026-12-09 against the vulnfeed checkout (`7b6b2c1`; `internal/` and
`cmd/` are the same as tag `v0.1.1`), the export, and the local images.

- **Storage layout** (`internal/store`): `<storage.dir>/<module>/<item>/`
  holds generation files `<UTC yyyymmddThhmmssZ>-<8 hex>.sqlite` and a
  `CURRENT` text file naming the live one; modules `cve`, `cpe`, `oval`,
  `msrc`. `status/<module>.json` feeds `GET /v1/sources`. vulnfeed reads
  nothing else under `storage.dir`, so extra files are harmless.
- **serve only reads**: it opens each generation `mode=ro&immutable=1`, takes
  no lock and writes no file, so a read-only `storage.dir` is enough
  (vulnfeed's compose file already mounts it `:ro`). It rejects a generation
  whose `meta.schema_version` differs from its own (`SchemaError`).
- **The export**: 28 items, 12,237 MB (CVE 8.1 GB, OVAL 3.2 GB, CPE 523 MB,
  MSRC 109 MB), every file a finished rollback-journal SQLite file,
  `schema_version` 1. Data as of 2026-12-08.
- **The data image** `localhost/vulnfeed-data:0.1.2` (vulnfeed `Dockerfile`,
  target `data`): an OCI index for `linux/amd64` and `linux/arm64`, each
  12.3 GB, on `busybox:1.38.0-glibc` (pinned by digest), one layer per item
  (largest about 3.07 GB). Data at `/var/lib/vulnfeed/...`, owned `0:0`,
  files `0644`, directories `0755`, plus `/var/lib/vulnfeed/SHA256SUMS`.
  Checked by running it as UID 65532: every file is readable.
- **The serve image** `localhost/vulnfeed:0.1.2`: an OCI index for the same
  two platforms, the `serve` target (distroless, UID 65532).
- **Image volumes** (`volumes[].image`): stable and on by default since
  Kubernetes 1.36. The kubelet resolves the reference at pod start (pull
  policy `Always`, `IfNotPresent` or `Never`; `IfNotPresent` for a non-latest
  tag), mounts the merged layers read-only, and supports `subPath` since
  1.33. A changed reference takes effect only in new pods.
- **kind**: kind 0.33.0, node `kindest/node:v1.37.0`, whose containerd is
  v2.3.4 (read from the node image). Image volumes need containerd support;
  as far as I know that arrived in containerd 2.1, but I haven't found a
  primary source stating the minimum. Proving it is step one of the build.
- **Local images into kind**: `kind load docker-image` exports with the
  engine's `save`. Checked: `podman save --format docker-archive` of the index
  tag `localhost/vulnfeed:0.1.2` writes the host-platform (arm64) image under
  the same tag. An index digest can't be used in kind: the archive holds one
  platform's manifest, not the index.
- **Local machine**: Podman machine `default-machine`, 8 vCPUs, 14.9 GiB,
  372 GiB disk.

## Approaches considered

- **Seed a volume claim from the data image, refresh in the cluster.** The
  data image (on busybox) runs as serve's init container and copies itself
  into a ReadWriteOnce claim once; a CronJob ingests into the same claim
  every 14 days. The owner first chose this (it keeps refresh in the
  cluster), then switched away: it is stateful, ties serve to one node
  (ReadWriteOnce, local disk only), needs `Recreate` (an outage per rollout),
  can't roll data back, and needs a seed script with per-module locks and
  markers to avoid rolling refreshed data back.
- **Mount the data image directly; refresh by publishing a new image
  (chosen, owner, 2026-12-09).** serve is stateless: replicas on any node,
  rolling updates, the digest is the data, rollback is the previous image, and
  nothing in the cluster writes data. It costs a pull of about 12 GB per node
  per data version (every ingest renames every generation file, so versions
  share no layers), Kubernetes 1.36+, and an out-of-cluster refresh. Until
  images can be published, refresh means rebuilding and loading by hand.
- **Image volume plus a busybox init container copying into a claim** (the
  first variant of seeding). Superseded with seeding.
- **A compressed archive** (gzip in an image, `oras` artifact, release
  assets). Measured: 4.8 GB with gzip, 4.5 GB with zstd. Rejected: registries
  already compress layers; it needs an unpack step and a tool image, and
  release assets cap at 2 GB per file.
- **A host directory in dev** (kind `extraMounts` of `vulnfeed/data`).
  Rejected: dev would not run what `helm install` users run.

## Decisions made by the owner (2026-12-09)

1. Pre-loaded data is for both the dev loop and `helm install` users.
2. The chart works with the data from the first install, by default.
3. The images are the owner's local multi-platform 0.1.2 builds; nothing is
   pushed and no token is generated for this work.
4. The production-like design: serve mounts the data image directly, and
   refresh moves out of the cluster. This supersedes the earlier decisions to
   keep refresh in the cluster and to seed a volume from an init container.

## Design

### The data image contract

Whatever `data.image` names must provide:

- `/var/lib/vulnfeed/`: a complete `storage.dir` tree as `make export`
  writes it (`<module>/<item>/<generation>.sqlite`, `<module>/<item>/CURRENT`,
  `status/<module>.json`). `SHA256SUMS` and other files are ignored.
- Every file readable by UID 65532.
- Built by the same vulnfeed version the chart's `appVersion` names, so every
  generation's `schema_version` matches serve's.
- `linux/amd64` + `linux/arm64`.

The busybox base is no longer needed (nothing runs from the data image); it
is harmless, and dropping it is the owner's call in vulnfeed.

Seen in vulnfeed, outside this repo's scope (owner's call):

- The `image` target passes `$(date ...)` and `$(git ...)` to
  `--build-arg`; make expands those to empty strings, so they need `$$`.
- `scripts/verify-export-data.sh` runs `VACUUM` on the export in place; a
  serve that has the same files open with `immutable=1` (the client's compose
  stack binds this directory) can read garbage while that runs.
- The images' `org.opencontainers.image.licenses="Apache-2.0"` label covers
  feed data whose terms differ by source; worth settling before publishing.

### Image references: local 0.1.2 tags (a labelled workaround)

The chart defaults name the owner's local images by tag:

```yaml
serve: { image: localhost/vulnfeed:0.1.2 }
data:  { image: localhost/vulnfeed-data:0.1.2 }
```

- **Why not digests:** the images aren't in a registry, and in kind they
  arrive through `podman save` / `kind load`, which keeps the tag but not the
  index digest. A `name@sha256:<index>` reference would not resolve.
- **Pull policy** `IfNotPresent` (the default for a non-latest tag), for both
  the container and the image volume: the node uses the loaded image and
  never tries to pull `localhost/...`.
- **This bends the pinning rule** ("images by `@sha256:` digest; the only
  exception is local builds named `localhost/<name>:<tag>`, which Tilt
  replaces"). The exception widens to: chart defaults may name the
  `localhost/<name>:<version>` images until they are published. CLAUDE.md,
  `pin-check` and its fixtures say so. The old GHCR v0.1.0 digests go (they
  are PostgreSQL builds).
- **A `helm install` user** loads the images into the cluster's nodes first.
  The README gives the kind command (`kind load docker-image ... --name
  <cluster>`) and, for any other cluster, "push them to a registry the nodes
  can reach and set `serve.image` and `data.image`".
- **The real fix, later and outside this work:** once the owner has
  published the images, the `bump-upstream` skill pins their index digests
  and the exception narrows back. With digests, a new data version is a new
  reference, so `helm upgrade` rolls the pods by itself.
- **A tag reused for different data** (a local rebuild) changes nothing in
  the Deployment, so no pod restarts. Under Tilt the load step restarts serve
  (see Dev); for plain Helm the README says to use a new tag per data build.

### `charts/vulnfeed`

**Removed:** the PostgreSQL StatefulSet, Service, PVC and initdb ConfigMap;
the Secret and `auth.*`; `postgresql.*`; the first-load Job and the refresh
CronJob (`ingest-job.yaml`, `ingest-refresh-cronjob.yaml`, `_ingest.tpl`);
all of `ingest.*`; `files/roles.sql`, `files/10-roles.sh`,
`files/data-state.sh`, `files/ingest-run.sh`; the helpers only those used
(`secretName`, `password`, `dbHost`, `sslmode`, `dsn`, `pgEnv`,
`ingestJobName`, `ingestPlacement`, `helperResources`).

**Kept, changed:** the serve Deployment and Service, the config ConfigMap
(`config.yaml` only), the `helm test` pod, NOTES, `values.schema.json`, the
chart README.

`Chart.yaml`: `version` 0.2.0 (values removed: breaking), `appVersion`
`0.1.2`, `kubeVersion: ">=1.36.0-0"` (image volumes), `description`: "The
vulnfeed API (serve), reading its data from a versioned data image."

#### Values (shape; exact names are the builder's)

```yaml
serve:
  image: localhost/vulnfeed:0.1.2
  replicas: 1
  allowedHosts: []
  gomemlimit: 1GiB
  resources: {...}                 # as today
  progressDeadlineSeconds: 1800

data:
  # Required: the data image, mounted read-only as storage.dir.
  image: localhost/vulnfeed-data:0.1.2
  pullPolicy: IfNotPresent
  # Where the tree sits inside the image.
  path: var/lib/vulnfeed

config:
  stale_after: 432h
```

`data.image` is required: an empty value fails the render with a message
naming the value (serve without data is an anti-goal).

#### serve

- A volume `data` of type `image` (`reference: data.image`,
  `pullPolicy: data.pullPolicy`), mounted at `/var/lib/vulnfeed` with
  `subPath: data.path`, `readOnly: true`. `VULNFEED_STORAGE_DIR=/var/lib/vulnfeed`.
  The `subPath` keeps the image's own root (busybox, `SHA256SUMS`) out of
  serve's view.
- The DSN and `PGPASSWORD` env go; `VULNFEED_SERVER_LISTEN`,
  `VULNFEED_SERVER_ALLOWED_HOSTS` and `GOMEMLIMIT` stay. Read-only root
  filesystem, UID 65532, no capabilities, as today.
- `strategy: RollingUpdate` with `maxUnavailable: 0`, `maxSurge: 1`: a new
  data version is served by a new pod that is ready (its image pulled, the
  files there) before an old one goes.
- `progressDeadlineSeconds` from values, default 1800. A new data version
  means a 12 GB pull on each node before the new pod starts; the default 600 s
  can pass on a slow link, and Helm 4 treats `ProgressDeadlineExceeded` as a
  failed release (the 2026-12-01 design hit this with its `wait-for-data`
  gate).
- Probes unchanged (`/healthz`, `/readyz`, `Host: localhost`). The pod
  template's checksum annotation covers `config`; `data.image` is in the
  template itself, so changing it rolls the pods.
- `replicas` stays 1 by default; with no claim there is nothing stopping more
  on any node. Each node pulls the data image once and every pod there shares
  it.

#### Staleness

`config.stale_after` stays 432h (18 days); its comment now ties it to how
often a new data image is published (14 days plus slack) instead of a
CronJob schedule. `GET /v1/sources` shows `stale` once the mounted data is
older than that: the signal that a data release is overdue. The 0.1.2 image's
data (2026-12-08) shows `stale` from 2026-12-26.

#### Refreshing the data (by hand, until there is a pipeline)

The README describes it:

1. In vulnfeed: `make export` into the export directory (incremental), then
   build the data image under a new tag.
2. Load it (`kind load docker-image ... --name <cluster>`) or push it.
3. `helm upgrade ... --set data.image=<new>`; the Deployment rolls.
4. Roll back with `helm rollback` or the previous `data.image`.

#### NOTES and `helm test`

NOTES name the mounted data image and point at `/v1/sources`. The `helm test`
pod is unchanged (busybox fetches `/readyz` through the Service); its "also
pings PostgreSQL" comment goes.

#### Upgrading from 0.1.x

No in-place upgrade (Claude's call): PostgreSQL data can't carry over, so an
upgrade keeps only the release name. The README's "From 0.1.x" section:
`helm uninstall`, delete what `resource-policy: keep` left
(`<fullname>-postgresql-data`, any `<fullname>-ingest*` Jobs), install 0.2.0.

### Dev: kind + Tilt

- **`make up` runs the chart defaults:** the two 0.1.2 images it names,
  loaded into the node, not built. The client is still built from its
  checkout (there is no client image to load). `values/dev/vulnfeed.yaml`
  no longer names images or ingest settings.
- A `local_resource` (Tilt runs a host command as a step in its resource
  graph) named `vulnfeed-images` checks `localhost/vulnfeed:0.1.2` and
  `localhost/vulnfeed-data:0.1.2` exist in Podman (failing with the missing
  name and "build the 0.1.2 images in the vulnfeed checkout"), then loads
  each with `kind load docker-image --name vulnfeed` unless the node already
  has the same image ID. It compares IDs, not names, so a rebuild under the
  same tag is loaded. When it reloads the data image it restarts serve
  (`kubectl --context kind-vulnfeed rollout restart deployment/vulnfeed`),
  since the Deployment didn't change. serve's `k8s_resource` depends on it.
  `VULNFEED_IMAGE_TAG` (default `0.1.2`) picks the tag.
- **Why load instead of `docker_build`:** Tilt would rebuild and reload the
  12 GB data image whenever its inputs changed, and those inputs live in
  another repo's git-ignored directory.
- **`--from-source`** (a Tiltfile option, replacing `--ingest-all`): Tilt
  builds serve from `VULNFEED_SRC` with `docker_build` and swaps it in for
  the loaded serve image. The data image is still loaded.
- **Removed:** the ingest image build, the first-load and refresh
  resources, the "refresh now" button, `values/dev/ingest-all.yaml`.
- The smoke check depends on serve and the client; its checks stay. With all
  28 items in the image, `check-sources.sh` passes: without `--strict` it
  fails only on `unavailable`, so `stale` data from the image counts as
  usable (checked in vulnfeed's `examples/check-sources.sh`).

### Checks, scripts and docs

- `make sync`, `sync-check`, `scripts/sync-check.sh`, its test and the
  CLAUDE.md copied-files rule go. `CHECK_TARGETS` and the CI jobs don't
  change; `check` loses `sync-check`.
- `scripts/tests/data-state.test.sh` and `ingest-run.test.sh` go.
- helm-unittest: `postgresql_test.yaml`, `secret_test.yaml`,
  `ingest_test.yaml` and `refresh_test.yaml` go; `serve_test.yaml`,
  `notes_test.yaml` and `helm_test_test.yaml` change. New tests: the image
  volume (reference, pull policy), the read-only `subPath` mount,
  `VULNFEED_STORAGE_DIR`, the rolling-update settings, the deadline, and the
  render failure for an empty `data.image`.
- `values/ci/minimal-vulnfeed.yaml` and `values/dev/vulnfeed.yaml` lose
  `auth` and `ingest`; `values.schema.json` loses `auth`, `postgresql` and
  `ingest` and gains `data`.
- `render-check` validates against Kubernetes 1.37 (already `KUBE_VERSION`),
  whose schema has image volumes.
- Hooks (`helm-lint.sh`, `shell-lint.sh`, their tests) and the Makefile's
  `SHELL_FILES` drop the upstream-file exclusions.
- Skills: `bump-upstream` drops postgres, the role files and the ingest image
  and gains the data image (its GHCR step stays for when images are
  published; nothing here runs it); `verify-charts` loses `sync-check`.
- README, CONTRIBUTING, the chart READMEs (`make docs`), NOTES and CLAUDE.md
  describe this design: the data image, loading local images, refreshing by
  publishing a new image, rollback, `kubeVersion` 1.36.
- The 2026-12-01 design gets a one-line note at the top pointing here.

### Verification

- `make check`, `make ci` (act) and `make e2e`, through the `verify-charts`
  skill.
- In `make e2e`: serve ready, `/v1/sources` listing all 28 items as served
  (`ok` or `stale`), the smoke checks passing.
- Once, by hand: tag the data image under a second tag, `helm upgrade` to it,
  and watch the new pod become ready before the old one terminates.

### To prove first (risks)

1. **Image volumes on this kind node:** a throwaway pod in the `vulnfeed`
   cluster that mounts a small loaded `localhost/` image as an image volume
   with a `subPath`, read-only, as UID 65532. If containerd 2.3.4 can't, stop
   and bring it back to the owner.
2. **Loading 12.3 GB:** how long `kind load docker-image` takes for the data
   image through the Podman provider, and its transient disk use. If it's too
   slow, fall back to `kind load image-archive` from a `podman save` file, or
   a local registry.
3. **First pod start:** how long the node takes to unpack and mount the data
   image's snapshot, to confirm the 1800 s deadline.

## Calls made by Claude (owner to check)

- **Chart defaults name `localhost/<name>:0.1.2` by tag**, not digest, until
  the images are published (labelled workaround; real fix: publish, then
  `bump-upstream`).
- **`data.image` is required**; there is no data-less mode.
- **`kubeVersion >=1.36`**.
- **RollingUpdate with `maxUnavailable: 0`, `progressDeadlineSeconds: 1800`,
  replicas 1.**
- **`subPath` mount** of `var/lib/vulnfeed`, so serve sees only the data.
- **`stale_after` stays 432h**, re-explained as the publishing cadence.
- **The ingest image leaves the chart** (it only matters for the
  out-of-cluster refresh).
- **`make up` loads, never builds, the data image**; `--from-source` builds
  serve only; a reloaded data image restarts serve.
- **Chart 0.2.0, appVersion 0.1.2**, install-only from 0.1.x.
- **No refresh pipeline in this work**: refreshing is documented by hand.

## Left to the builder

- Exact value names and comments, helper structure, log and NOTES wording.
- Whether `kind load` needs the archive fallback (risk 2).
- The order of tasks in the plan, keeping each commit small.

## Spike results (2026-12-09)

Run on a fresh `make cluster` (kind 0.33.0, node v1.37.0, containerd 2.3.4,
Podman machine with 8 vCPU, 14.9 GiB, 372 GiB disk).

- **Image volume with `subPath`, read-only, as UID 65532 works.** A busybox
  pod mounting `localhost/vulnfeed:0.1.2` with `subPath: usr/local/bin` at
  `/mnt` listed `vulnfeed`. Risk 1 is closed.
- **`kind load docker-image` skips an unchanged image by itself.** The second
  load of the serve image printed `found to be already present on all
  nodes`: kind compares the host image ID with the node's.
- **Image IDs match across Podman and the node.** For a multi-arch index tag,
  `podman image inspect --format '{{.Id}}' <image>` prints the ID the node
  reports from `crictl inspecti` as `{{.status.id}}`, without the `sha256:`
  prefix. `scripts/load-images.sh` compares the two itself, so whether
  anything was loaded doesn't depend on the wording of kind's log.
- **Loading the 12.3 GB data image took 123 s** with `kind load docker-image`
  (risk 2 closed; no archive fallback needed). kind saves the image to a
  temporary `images.tar` under the host's temp directory and imports that
  (the strings `images-tar` and `images.tar` are in the kind 0.33.0 binary),
  so the host needs about 12 GB free there during a load. The Podman
  machine's `/var` went from 53 GB to 75 GB used: the node keeps about 22 GB for the image (content plus the
  unpacked snapshot), on top of Podman's own copy.
- **The first pod with the data image started in 3 s** after a `kind load`,
  which unpacks on import. A pod mounting `localhost/vulnfeed-data:0.1.2`
  with `subPath: var/lib/vulnfeed` read `cve/nvd/CURRENT` =
  `20261208T161934Z-d060e3d3.sqlite`. Risk 3 is closed for kind. On a
  cluster that pulls from a registry, pulling 12.3 GB dominates instead,
  which is what the 1800 s `progressDeadlineSeconds` is for.
- **Loader chosen:** `kind load docker-image`.

Verification (Task 7, same day):

- `make e2e`: `vulnfeed-images` printed `present` for both images, the four
  smoke checks passed, and `/v1/sources` listed 28 enabled items, all `ok`.
- A rolling data change with plain Helm (release `roll`, `data.image` moved
  from `localhost/vulnfeed-data:0.1.2` to a second tag `0.1.2-b` of the same
  image): the new pod was Ready about 5 ms before the old one was marked for
  deletion, and `helm test` passed.
- Loading a second tag of an image the node already has: kind 0.33.0 tries
  `ctr images tag` on the node, which failed here, and falls back to loading
  the whole image again (about two minutes for the data image).
- `podman untag` and `podman rmi` on a tag of a multi-arch index resolve to
  the host-platform child and fail with `tag not known`; `podman manifest rm
  <tag>` removes just that tag when the index has another.
- **A same-tag rebuild restarts serve on a real node** (review follow-up). A
  throwaway serve tag `localhost/vulnfeed:m1check` (a label on top of 0.1.2)
  was installed in namespace `m1`, then rebuilt under the same tag with
  another label. `scripts/load-images.sh` with `RESTART_DEPLOYMENT` printed
  `loaded` and `restarted m1-vulnfeed`; the rollout finished with one new
  Running pod whose `status.containerStatuses[].imageID` changed
  (`…72dd8e4d` to `…fb6f9dcd`), and the node's ID for the tag became the
  rebuild's. (A pod's `imageID` is the repo digest kind's import gives the
  image, not Podman's image ID, so compare it before and after rather than
  with Podman.)
