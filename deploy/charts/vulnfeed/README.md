# vulnfeed

![Version: 0.2.0](https://img.shields.io/badge/Version-0.2.0-informational?style=flat-square) ![Type: application](https://img.shields.io/badge/Type-application-informational?style=flat-square) ![AppVersion: 0.1.2](https://img.shields.io/badge/AppVersion-0.1.2-informational?style=flat-square)

The vulnfeed API (serve), reading its data from a versioned data image.

The chart runs:

- **serve**, the API, behind a ClusterIP Service on port 8080. It has no
  authentication: reach it through a port-forward on loopback.
- **PostgreSQL** (unless `postgresql.enabled=false` with `postgresql.host`),
  initialised with vulnfeed's three roles, on a claim that can grow.
- **ingest**, when `ingest.enabled`: a first-load Job in the background, and a
  refresh CronJob on the 1st and 15th.

## Install

Passwords have no defaults and must match `^[A-Za-z0-9_-]+$`; the chart never
generates them.

```sh
helm install vulnfeed charts/vulnfeed \
  --set auth.postgresPassword=<pw> --set auth.ingestPassword=<pw> --set auth.servePassword=<pw> \
  --set ingest.enabled=true --wait
helm test vulnfeed
```

- `--wait` returns once PostgreSQL and serve are ready, in minutes; the data
  loads in the background. Add `--wait-for-jobs --timeout 45m` to wait for
  the first load too (about 35 minutes for everything).
- The image defaults are the GHCR builds, pinned by digest. Those repositories
  are private for now: add a pull secret through `imagePullSecrets`.
- PostgreSQL's data claim (`<release>-postgresql-data`) can grow: raise
  `postgresql.storage` and `helm upgrade`, on a StorageClass with
  `allowVolumeExpansion`. `helm uninstall` keeps it, and the first-load Jobs
  until their TTL. Installing again over a kept claim skips initdb, so use
  the same `auth.*` passwords, or delete the claim to start empty.

The repository README covers the local kind + Tilt stack and the data load in
detail.

**Homepage:** <https://github.com/d-bryan/vulnfeed-charts>

## Maintainers

| Name | Email | Url |
| ---- | ------ | --- |
| Dylan Bryan |  | <https://github.com/d-bryan> |

## Source Code

* <https://github.com/d-bryan/vulnfeed-charts>
* <https://github.com/d-bryan/vulnfeed>

## Requirements

Kubernetes: `>=1.36.0-0`

## Values

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| nameOverride | string | `""` | Overrides for the names of everything the chart creates. |
| fullnameOverride | string | `""` |  |
| imagePullSecrets | list | `[]` | Pull secrets for every pod. The kubelet also pulls the data image with them, so a private registry for data.image needs one here. |
| serve.image | string | `"localhost/vulnfeed:0.1.2"` | The API, 0.1.2. A local tag, not a digest, until the images are published: `kind load` keeps the tag but not the multi-platform index digest. Pulled IfNotPresent (the default for a non-latest tag), so the node uses the loaded image. |
| serve.replicas | int | `1` |  |
| serve.allowedHosts | list | `[]` | Extra Host names serve answers to, appended to the Service's in-cluster names. serve returns 421 for any other Host that isn't localhost or an IP. |
| serve.gomemlimit | string | `"1GiB"` | Go's soft memory limit. Keep resources.limits.memory above it. |
| serve.resources.requests.cpu | string | `"100m"` |  |
| serve.resources.requests.memory | string | `"256Mi"` |  |
| serve.resources.limits.memory | string | `"1536Mi"` |  |
| serve.progressDeadlineSeconds | int | `1800` | How long a rollout may take before it fails. A new data version means each node pulls a 12 GB image before the new pod starts; Kubernetes' default of 600 s can pass on a slow link, and Helm 4 fails the release on ProgressDeadlineExceeded. |
| data.image | string | `"localhost/vulnfeed-data:0.1.2"` | Required. The data image serve mounts read-only as its storage.dir (an image volume): vulnfeed's SQLite files, built by the same vulnfeed version as serve. New data is a new reference: `helm upgrade --set data.image=...` rolls the pods, `helm rollback` goes back. Use a new tag per data build; a reused tag changes nothing in the Deployment, so nothing restarts. A local tag until published, like serve.image. |
| data.pullPolicy | string | `"IfNotPresent"` | Pull policy for the data image. IfNotPresent uses an image already on the node, e.g. one loaded with `kind load`. |
| data.path | string | `"var/lib/vulnfeed"` | Where the storage.dir tree sits inside the data image, relative to its root. Only this directory is mounted. |
| config | object | `{"stale_after":"432h"}` | vulnfeed's settings file, rendered verbatim as config.yaml and read by serve with --config. VULNFEED_* environment variables win over it. Your keys merge into this map; set a key to null to drop it. |
| config.stale_after | string | `"432h"` | vulnfeed's default is 7 days, which would mark the data stale for half of every publishing cycle. A new data image is published every 14 days; 18 days leaves room for a late one. /v1/sources shows `stale` once the mounted data is older than this: the sign a data release is overdue. |
| tests | object | `{"image":"docker.io/library/busybox:1.37.0@sha256:a7dbc319b1438115a207e11930dc4bb3e643dcb3ec0bdd694bb36cd8fad289ec"}` | `helm test <release>`: a pod that fetches serve's /readyz over its Service. |

----------------------------------------------
Autogenerated from chart metadata using [helm-docs v1.14.2](https://github.com/norwoodj/helm-docs/releases/v1.14.2)
