# vulnfeed

![Version: 0.1.0](https://img.shields.io/badge/Version-0.1.0-informational?style=flat-square) ![Type: application](https://img.shields.io/badge/Type-application-informational?style=flat-square) ![AppVersion: 0.1.0](https://img.shields.io/badge/AppVersion-0.1.0-informational?style=flat-square)

The vulnfeed API (serve), its data load (ingest) and PostgreSQL.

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

Kubernetes: `>=1.30.0-0`

## Values

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| nameOverride | string | `""` | Overrides for the names of everything the chart creates. |
| fullnameOverride | string | `""` |  |
| imagePullSecrets | list | `[]` | Pull secrets for every pod. The GHCR images are private for now. |
| serve.image | string | `"ghcr.io/d-bryan/vulnfeed@sha256:04fe7ab299f790022f845706e1f4459d9c093004388f9c81a6e945a0528c3cc1"` | The API. Pinned by its multi-platform index digest (0.1.0). Tilt replaces it with a local build. |
| serve.replicas | int | `1` |  |
| serve.allowedHosts | list | `[]` | Extra Host names serve answers to, appended to the Service's in-cluster names. serve returns 421 for any other Host that isn't localhost or an IP. |
| serve.gomemlimit | string | `"1GiB"` | Go's soft memory limit. Keep resources.limits.memory above it. |
| serve.resources.requests.cpu | string | `"100m"` |  |
| serve.resources.requests.memory | string | `"256Mi"` |  |
| serve.resources.limits.memory | string | `"1536Mi"` |  |
| ingest.enabled | bool | `false` | Loading data. With enabled, the chart renders:   - the first load, a Job (`<fullname>-ingest`, see below for upgrades). It     waits for PostgreSQL, skips everything when the database already has     data or another load holds vulnfeed's ingest lock, and otherwise     runs one init container per entry in jobs, strictly one after another,     so two loads of the same source never overlap (vulnfeed refuses that);   - the refresh, a CronJob (`<fullname>-ingest-refresh`, see refresh below)     that runs the same entries on a schedule and always loads. Both run in the background: serve and PostgreSQL don't wait for them, so `helm install --wait` returns in minutes whatever jobs holds. To wait for the load too, add `--wait-for-jobs` and a `--timeout` of 45m or more. Jobs are immutable, so each `helm upgrade` creates its own first-load Job (`<fullname>-ingest-r<revision>`); it skips the load in seconds once the database has data, or while an earlier one is still loading. Earlier ones are kept (helm.sh/resource-policy: keep) until their TTL removes them, even past `helm uninstall`: delete them before installing the same release name again, or the install adopts the old Job and doesn't load. |
| ingest.image | string | `"ghcr.io/d-bryan/vulnfeed-ingest@sha256:4736c2f1f0ca00556c6165128f79ac55d1e3c2c5a33df941f2d764ffc405a492"` | Pinned by its multi-platform index digest (0.1.0). Tilt replaces it with a local build. |
| ingest.jobs | list | `[{"args":["all"],"name":"all"}]` | Each entry runs `vulnfeed ingest <args>`; name must be a DNS label. The default loads every source vulnfeed's config enables (`ingest all`). vulnfeed's measurements (deploy/tests/README.md, 8 vCPUs): about 35 minutes, a 7.65 GiB process peak (9.5 GiB counting page cache) under GOMEMLIMIT=8GiB, about 11 GiB under /tmp, and about 12 GB in the database. values/dev/vulnfeed.yaml lists a small set instead. |
| ingest.gomemlimit | string | `"8GiB"` | Go's soft memory limit (vulnfeed's compose default). Above it ingest slows down rather than failing. |
| ingest.resources | object | `{"requests":{"cpu":"1","ephemeral-storage":"10Gi","memory":"6Gi"}}` | No memory limit by default, as in vulnfeed's compose file: a hard limit near the measured peaks turns feed growth into an OOM kill. Size the node instead: the request reserves most of what a full load uses. ephemeral-storage reserves node disk for /tmp (a full load peaked at about 10-11 GiB there); tmpSizeLimit below caps it, leaving room to grow. |
| ingest.tmpSizeLimit | string | `"16Gi"` | Downloads and unpacked feeds go to an emptyDir at /tmp, shared by the entries in turn. |
| ingest.nodeSelector | object | `{}` | Where load pods (the first load and every refresh) run, e.g. `{workload: batch}`. A large load is best kept off the nodes that serve traffic. |
| ingest.tolerations | list | `[]` | Tolerations for the load pods, e.g. `[{key: batch, operator: Exists, effect: NoSchedule}]`. |
| ingest.affinity | object | `{}` | Affinity for the load pods. Empty: prefer a node without this release's serve pod (soft, so a one-node cluster still schedules it). Anything set here replaces that. |
| ingest.backoffLimit | int | `0` | A failed load is not retried. Recover with a refresh run, which always loads: `kubectl create job --from=cronjob/<fullname>-ingest-refresh <name>`. (Re-running the first-load Job skips everything once any load succeeded.) |
| ingest.ttlSecondsAfterFinished | int | `86400` |  |
| ingest.refresh.enabled | bool | `true` |  |
| ingest.refresh.schedule | string | `"0 3 1,15 * *"` | The 1st and 15th at 03:00: cron can't say "every 14 days", and this is the closest. The gaps are 14 days, and 14 to 17 from the 15th to the next 1st; config.stale_after (432h, 18 days) sits above the longest. Change both together. |
| ingest.refresh.timeZone | string | `"Etc/UTC"` |  |
| ingest.refresh.startingDeadlineSeconds | int | `3600` | A run missed by more than this (cluster down) is skipped, not run late. |
| ingest.refresh.activeDeadlineSeconds | int | `21600` | A run still going after this is stopped and marked failed. A full `ingest all` takes about 35 minutes. |
| ingest.refresh.successfulJobsHistoryLimit | int | `1` |  |
| ingest.refresh.failedJobsHistoryLimit | int | `2` |  |
| config | object | `{"stale_after":"432h"}` | vulnfeed's settings file, rendered verbatim as config.yaml and read by serve (and ingest) with --config. VULNFEED_* environment variables win over it. Your keys merge into this map; set a key to null to drop it. |
| config.stale_after | string | `"432h"` | vulnfeed's default is 7 days, which would report the data as stale for half of every refresh cycle. 18 days covers the longest gap between ingest.refresh.schedule's runs (the 15th to the next 1st: up to 17 days) plus a day for the run itself. |
| auth.existingSecret | string | `""` | Name of an existing Secret with the keys postgres-password, ingest-password and serve-password. When set, the passwords below are ignored and no Secret is rendered. |
| auth.postgresPassword | string | `""` | Each password must match ^[A-Za-z0-9_-]+$. The chart never generates them. |
| auth.ingestPassword | string | `""` |  |
| auth.servePassword | string | `""` |  |
| postgresql.enabled | bool | `true` | false: use an external PostgreSQL at postgresql.host. Its roles must already exist (see files/roles.sql). |
| postgresql.image | string | `"docker.io/library/postgres:18.7-trixie@sha256:c699303802144847d238196173655dbbecf7a96aeca1565f2b02eb671a1f0b6b"` |  |
| postgresql.storage | string | `"30Gi"` | The data claim (`<fullname>-postgresql-data`). A full load measured 12 GB of data, 15 GB on disk with WAL; a refresh rewrites much of it before autovacuum catches up. To grow it, raise this and `helm upgrade`: the claim expands in place when its StorageClass has allowVolumeExpansion (otherwise the upgrade is refused). It can't shrink, and helm uninstall keeps it. |
| postgresql.storageClassName | string | `""` | StorageClass for the data claim; empty uses the cluster default. Pick one with allowVolumeExpansion: true so the claim can grow. |
| postgresql.host | string | `""` |  |
| postgresql.port | int | `5432` |  |
| postgresql.database | string | `"vulnfeed"` |  |
| postgresql.sslmode | string | `""` | libpq sslmode for serve's and ingest's connections. Empty: "disable" for the chart's own PostgreSQL (in-cluster, no TLS), "require" for an external host. verify-full also needs the server's CA on the client side, which this chart does not mount. |
| postgresql.resources.requests.cpu | string | `"100m"` |  |
| postgresql.resources.requests.memory | string | `"256Mi"` |  |
| postgresql.resources.limits.memory | string | `"2Gi"` |  |
| tests | object | `{"image":"docker.io/library/busybox:1.37.0@sha256:a7dbc319b1438115a207e11930dc4bb3e643dcb3ec0bdd694bb36cd8fad289ec"}` | `helm test <release>`: a pod that fetches serve's /readyz over its Service, which also pings PostgreSQL. |

----------------------------------------------
Autogenerated from chart metadata using [helm-docs v1.14.2](https://github.com/norwoodj/helm-docs/releases/v1.14.2)
