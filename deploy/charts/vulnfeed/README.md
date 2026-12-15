# vulnfeed

![Type: application](https://img.shields.io/badge/Type-application-informational?style=flat-square) ![AppVersion: 0.4.0](https://img.shields.io/badge/AppVersion-0.4.0-informational?style=flat-square)

The vulnfeed API (serve), reading its data from a versioned data image.

The chart runs:

- **serve**, the API, behind a ClusterIP Service on port 8080. It has no
  authentication: reach it through a port-forward on loopback.
- **the data image** (`data.image`), mounted into serve read-only as its
  `storage.dir` through an image volume: vulnfeed's SQLite files, all there
  when serve starts. Nothing loads or writes data in the cluster; new data is
  a new image.

## Requirements

- Kubernetes 1.36 or later. Image volumes are stable from 1.36 (alpha in
  1.31, beta from 1.33, on by default from 1.35), and the chart's
  `kubeVersion` makes `helm install` refuse an older cluster.
- A container runtime on the nodes that supports image volumes; the chart
  mounts a `subPath` of one (`data.path`). CRI-O has supported image volumes
  since 1.31 and containerd since 2.1, and containerd recommends 2.3.0 or
  later for Kubernetes 1.36. Tested with containerd 2.3.4 (kind v0.33.0,
  Kubernetes 1.37.0); no other runtime or version has been tried.
- Helm can't see what the nodes' runtime supports, so on one without image
  volumes the install succeeds and serve's pod never becomes Ready.
  `kubectl describe pod` on it shows why; the install notes print the
  command.

## Install

The defaults are published on GHCR, and the nodes pull them anonymously:
serve (`ghcr.io/d-bryan/vulnfeed:0.4.0`, the chart's own version; the chart of a release adds the digest of its index) and
vulnfeed's demo data image (`ghcr.io/d-bryan/vulnfeed-data:0.1.3-demo`, pinned
by its index digest).

```sh
helm install vulnfeed charts/vulnfeed --wait --timeout 10m
helm test vulnfeed
```

- The demo data is five items: `cve/mitre`, `oval/debian-12`,
  `oval/alpine-3.24`, `msrc/msrc` and `cpe/nvd`, about 1.0 GB to pull and
  2.9 GB unpacked. Each feed keeps its own terms, listed in the image at
  `/usr/share/doc/vulnfeed/DATA-SOURCES.md`. Palo Alto's terms forbid
  redistribution, so its advisories aren't in it.
- For every source, build a full data image in `server/`
  (`make export`, then `make image-data`), push it to a registry the nodes
  can reach and set `data.image`; add `imagePullSecrets` for a private one
  (the kubelet pulls the data image with them). Each node pulls
  the multi-gigabyte data image before serve starts, so give `--wait` a
  `--timeout 30m` (Helm's default is 5m; the rollout's own deadline,
  `serve.progressDeadlineSeconds`, is 30 minutes).
- New data: `helm upgrade ... --reset-then-reuse-values --set
  data.image=<new image> --wait --timeout 30m` rolls serve with
  `maxUnavailable: 0`; `helm rollback` goes back. Use a new tag per data
  build: a reused tag changes nothing in the Deployment.
- `/v1/sources` marks data `stale` once it is older than
  `config.stale_after` (18 days).
- From 0.1.x there is no in-place upgrade: uninstall, delete the kept
  `<fullname>-postgresql-data` claim and `<fullname>-ingest*` Jobs, then
  install. `<fullname>` is the release name when it contains `vulnfeed`
  (release `vulnfeed` gives `vulnfeed-postgresql-data`), otherwise
  `<release>-vulnfeed`, or `fullnameOverride`.

The repository README covers the local kind + Tilt stack and publishing new
data in detail.

**Homepage:** <https://github.com/d-bryan/vulnfeed/tree/master/deploy>

## Maintainers

| Name | Email | Url |
| ---- | ------ | --- |
| Dylan Bryan |  | <https://github.com/d-bryan> |

## Source Code

* <https://github.com/d-bryan/vulnfeed/tree/master/deploy>
* <https://github.com/d-bryan/vulnfeed/tree/master/server>

## Requirements

Kubernetes: `>=1.36.0-0`

## Values

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| nameOverride | string | `""` | Overrides for the names of everything the chart creates. |
| fullnameOverride | string | `""` |  |
| imagePullSecrets | list | `[]` | Pull secrets for every pod. The kubelet also pulls the data image with them, so a private registry for data.image needs one here. |
| serve.image | string | `"ghcr.io/d-bryan/vulnfeed:0.4.0"` | The API: the image of this chart's version from GHCR, for linux/amd64 and linux/arm64, pulled anonymously. In git it is named by tag: a digest exists only once the release has built the image, and the packaged chart of a release carries it. Keep it at a version that reads the data schema of data.image. The local stack sets a localhost/ tag instead (values/dev/vulnfeed.yaml): `kind load` keeps the tag but not the index digest. |
| serve.replicas | int | `1` |  |
| serve.allowedHosts | list | `[]` | Extra Host names serve answers to, appended to the Service's in-cluster names. serve returns 421 for any other Host that isn't localhost or an IP. |
| serve.gomemlimit | string | `"1GiB"` | Go's soft memory limit. Keep resources.limits.memory above it. |
| serve.resources.requests.cpu | string | `"100m"` |  |
| serve.resources.requests.memory | string | `"256Mi"` |  |
| serve.resources.limits.memory | string | `"1536Mi"` |  |
| serve.progressDeadlineSeconds | int | `1800` | How long a rollout may take before Kubernetes marks it failed (ProgressDeadlineExceeded). A new data version means each node pulls a 12 GB image before the new pod starts, and Kubernetes' default of 600 s can pass on a slow link. `helm upgrade --wait` stops waiting at its own `--timeout` (default 5m), so give it at least as long: `--timeout 30m`. |
| data.image | string | `"ghcr.io/d-bryan/vulnfeed-data:0.1.3-demo@sha256:9350ebf009387b86d52a4901c2404d3a5c0b913acd397cbf1896ef1542df7f4f"` | Required. The data image serve mounts read-only as its storage.dir (an image volume): vulnfeed's SQLite files, with the same data schema as serve reads. The default is vulnfeed's 0.1.3 demo set from GHCR, pinned by its index digest: five items (cve/mitre, oval/debian-12, oval/alpine-3.24, msrc/msrc, cpe/nvd), about 1.0 GB to pull and 2.9 GB unpacked. Palo Alto isn't in it: its terms forbid redistribution. Each feed keeps its own terms, listed in the image at /usr/share/doc/vulnfeed/DATA-SOURCES.md. For every source, build a full data image in the vulnfeed checkout (`make export`, then `make image-data`) and set this to it (the README's "Data: the data image"). New data is a new reference: `helm upgrade --set data.image=...` rolls the pods, `helm rollback` goes back. Use a new tag per data build; a reused tag changes nothing in the Deployment, so nothing restarts. Image volumes need Kubernetes 1.36 or later (kubeVersion refuses older) and a node runtime that supports them, e.g. containerd 2.3 (see the chart's Requirements). |
| data.pullPolicy | string | `"IfNotPresent"` | Pull policy for the data image. IfNotPresent uses an image already on the node, e.g. one loaded with `kind load`. |
| data.path | string | `"var/lib/vulnfeed"` | Where the storage.dir tree sits inside the data image, relative to its root. Only this directory is mounted. |
| config | object | `{"stale_after":"432h"}` | vulnfeed's settings file, rendered verbatim as config.yaml and read by serve with --config. VULNFEED_* environment variables win over it. Your keys merge into this map; set a key to null to drop it. |
| config.stale_after | string | `"432h"` | vulnfeed's default is 7 days, which would mark the data stale for half of every publishing cycle. A new data image is published every 14 days; 18 days leaves room for a late one. /v1/sources shows `stale` once the mounted data is older than this: the sign a data release is overdue. |
| tests | object | `{"image":"docker.io/library/busybox:1.37.0@sha256:a7dbc319b1438115a207e11930dc4bb3e643dcb3ec0bdd694bb36cd8fad289ec"}` | `helm test <release>`: a pod that fetches serve's /readyz over its Service. |

----------------------------------------------
Autogenerated from chart metadata using [helm-docs v1.14.2](https://github.com/norwoodj/helm-docs/releases/v1.14.2)
