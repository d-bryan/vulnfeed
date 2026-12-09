# vulnfeed-charts: Helm charts, kind + Tilt, and local-first CI

> Parts of this design (the server chart, data loading, the copied role files, passwords) are replaced by 2026-12-09-sqlite-data-image-design.md.

Date: 2026-12-01 · Status: approved by the owner 2026-12-01; see "Changes after approval" at the end

## Intent

`vulnfeed-charts` is the source of truth for running vulnfeed on Kubernetes. It holds:

- a Helm chart for the **server** (`vulnfeed`): the API, the data load (ingest), and PostgreSQL;
- a Helm chart for the **client** (`vulnfeed-client`);
- the local cluster setup (kind + a Tiltfile) and development options for running the whole stack from sibling checkouts.

The SDK (`vulnfeed-sdk`) gets no chart. It is used only to check a running deployment.

CI proves the charts are correct (lint, render, schema-validate, unit-test, package). It does not create a cluster. Everything runs locally first: CI under `act` on Podman, and the deployment under kind + Tilt. GitHub runners come later, once both work locally.

## Goals

1. `make up` creates a kind cluster (Podman provider) and runs Tilt. This builds the three images from `../vulnfeed` and `../vulnfeed-client`, installs both charts, loads a small data set, and port-forwards the client to `127.0.0.1:3000` and the API to `127.0.0.1:18080`.
2. `make e2e` does the same non-interactively (`tilt ci`) and exits 0 only when the stack is up and the smoke checks pass.
3. `make check` runs every CI check locally. CI jobs only call `make` targets, and the two lists match.
4. `make ci`, `make ci-pr` and friends run the GitHub workflow under `act` on Podman, including a PR event the branch rule must reject.
5. The `feature` → `staging` → `master` flow is enforced by a CI check, not just convention.

## Non-goals

- Publishing charts or images to a chart repository or registry (no `index.yaml`, no OCI push). CI packages the `.tgz` files; since 2026-12-02 a pushed `vX.Y.Z` tag also attaches them to a GitHub Release (see "Changes after approval"). A GHCR OCI publish job comes when the move to GitHub runners happens.
- Installing into a cluster in CI (no kind-in-CI, no `ct install`). Deferred to GitHub runners.
- An umbrella chart, external or operator-managed PostgreSQL, Ingress, TLS, HA, metrics/monitoring.
- Loading only what's missing: the first load is all-or-nothing (see "Data: first load in the background, and refresh").
- Running the SDK's integration suite in-cluster. It needs a fixed fixture snapshot (~300 MB dumps, not in git) and two server instances.
- Pushing to GitHub, creating the remote, or applying rulesets. The owner does those.

## Anti-goals (would be a failure even if it works)

- The API reachable on a non-loopback host interface. It has no authentication (vulnfeed ADR-008, NFR-005).
- Any unpinned action, image, or tool: actions by 40-hex SHA, images by digest, no `latest`, no `*-latest` runners.
- CI that does something `make check` doesn't, or the reverse. (Since 2026-12-02 the only exceptions are release.yml's `release` job and the `package` job's artifact upload; see "Changes after approval".)
- Chart copies of upstream files that drift silently from upstream (`roles.sql`, `10-roles.sh`).
- Charts that only work under Tilt. Plain `helm install` with a values file must work too.
- The Tiltfile or `make` targets touching a kube context other than the local kind cluster, or containers/volumes of other projects.

## Constraints and facts the design rests on

- **Container engine:** `docker` on this machine is Podman (machine `default-machine`, rootful default connection). kind runs with `KIND_EXPERIMENTAL_PROVIDER=podman`. Installed: kind 0.33.0, Helm 4.3.2, kubectl 1.37, act 0.2.99, mise. Not installed: tilt, ctlptl, ct, helm-docs, kubeconform.
- **vulnfeed server** (`../vulnfeed`, Go):
  - The image has two targets from one Dockerfile: `serve` (distroless, UID 65532, port 8080) and `ingest` (debian-slim + git, UID 65532, entrypoint `vulnfeed ingest`).
  - Config precedence is defaults < `--config` YAML < `VULNFEED_*` env.
  - Must set `VULNFEED_SERVER_LISTEN=0.0.0.0:8080`; the default is loopback.
  - **Host check:** `serve` returns 421 for any `Host` not `localhost`, an IP literal, or listed in `VULNFEED_SERVER_ALLOWED_HOSTS` (exact names, no wildcards). This applies on every path, including `/healthz`.
  - Probes: `GET /healthz`, `GET /readyz` (503 if the DB ping fails). No metrics. JSON logs on stderr. 10 s drain on SIGTERM.
  - DSNs: `VULNFEED_DATABASE_SERVE_DSN` / `VULNFEED_DATABASE_INGEST_DSN`. libpq's `PGPASSWORD` is honoured.
- **PostgreSQL 18:**
  - Compose uses `postgres:18.7-trixie@sha256:c6993038…` (see `../vulnfeed/deploy/compose.yaml:16` for the full digest). Data lives under `/var/lib/postgresql`.
  - First-run role setup is `deploy/initdb/10-roles.sh`. It runs `psql -f /vulnfeed/sql/roles.sql`, and that path is hard-coded.
  - `roles.sql` reads `VULNFEED_INGEST_PASSWORD` and `VULNFEED_SERVE_PASSWORD` with `\getenv`.
  - Roles are only created on an empty data volume.
  - Passwords are embedded in DSN URLs upstream, so restrict them to letters, digits, `-` and `_`.
- **Ingest:**
  - Needs internet egress to ghcr.io, github.com, cvelistV5, and distro OVAL hosts. No API keys.
  - Peak memory is 5–8 GiB for big sources. It writes GiBs under `/tmp` (`XDG_CACHE_HOME=/tmp/cache`).
  - Exit codes: 0 ok, 1 nothing loaded or source busy, 2 bad config, 3 partial success.
  - A concurrent ingest of the same source exits at once.
- **vulnfeed-client** (`../vulnfeed-client`, React/Vite in `nginx-unprivileged`, UID 101, port 8080):
  - Same-origin `/v1/` calls are proxied by nginx to a **hard-coded** `http://vulnfeed:8080`.
  - nginx's `resolver` ignores resolv.conf search domains, so a short Service name does not resolve in-cluster.
  - A default server returns 421 unless `Host` is `localhost`, `127.0.0.1` or `[::1]`, so kubelet probes (Host = pod IP) fail today.
  - The proxy sends `Host: localhost` upstream, so client→server traffic passes the server's host check.
  - Only `NGINX_*` env vars are substituted into the template (`NGINX_ENVSUBST_FILTER`).
  - The client's `CLAUDE.md` requires keeping the resolver + variable `proxy_pass`, the Host allowlist, and the envsubst filter.
- **Published images:**
  - `ghcr.io/d-bryan/vulnfeed` and `vulnfeed-ingest` exist at `0.1.0` as multi-platform indexes (amd64 + arm64). They stay private until the owner makes the repositories public.
  - Their index digests were read from ghcr.io and are in the plan's Global Constraints. `../vulnfeed-sdk/spec/spec.lock` records the arm64 child manifests instead, so it is not a source for chart pins.
  - There is no published client image.
  - A host `podman login ghcr.io` does not reach the kind node: its containerd needs its own credentials (an `imagePullSecrets` entry).
- **Conventions carried over from the sibling repos:**
  - Pin everything.
  - `persist-credentials: false` on checkout.
  - Top-level `permissions: contents: read`.
  - Branch names reach shell steps only through `env:`.
  - Jobs only call `make`.
  - Conventional commits.
  - The owner pushes, tags and opens PRs; Claude does not.

## Approaches considered

- **A. Two independent charts, orchestrated by Tilt (chosen by the owner).** `charts/vulnfeed` (API + ingest + Postgres) and `charts/vulnfeed-client`. Tilt builds the images, installs both, and orders and port-forwards them.
  - Smallest working setup, mirrors the compose layout, and an umbrella can be added later without changes.
- **B. A plus an umbrella `vulnfeed-stack` chart.** One `helm install` for the whole stack.
  - Costs dependency rebuilds, nested values, and awkward image injection into subcharts under Tilt.
  - It only pays off once something outside this repo installs the stack, and publishing is out of scope.
- **C. A with Postgres from CloudNativePG or the Bitnami chart.**
  - Neither runs `roles.sql` the way the postgres image's initdb does, so role setup would need redoing.
  - CNPG adds an operator. Bitnami's free images were cut back in 2025, which clashes with digest pinning.

## Decisions made by the owner

1. Scope: client and server charts, local Kubernetes deployment config, and development options. The SDK is used only for verification.
2. CI only checks the charts. It creates no cluster.
3. No publishing for now.
4. Fix the client's nginx config upstream in `vulnfeed-client` first (Phase 0), rather than carrying a template copy in the chart.
5. Approach A.
6. First round of work: one feature branch per phase, merged into `staging` locally by Claude. Nothing is pushed by Claude.

## Design

### Phase 0 (prerequisite, in `vulnfeed-client`, its own branch/PR)

Make the nginx template read two `NGINX_*` variables. Their defaults must keep today's compose behaviour exactly.

- `NGINX_VULNFEED_UPSTREAM`: default `http://vulnfeed:8080`. It replaces the hard-coded value in `set $vulnfeed …;`, still through a variable with the `resolver`.
- `NGINX_SERVER_NAMES`: default `localhost 127.0.0.1 [::1]`. It is used in the allowed `server_name`. The 421 default server stays.

Set the defaults with `ENV` in the Dockerfile `web` stage, so the image works without them being set. Update the client's README/CLAUDE.md notes. Its `make check` and `make ci` must pass.

The exact variable names are the builder's to finalise in that repo. The chart uses whatever they end up as.

### Repository layout

```
charts/vulnfeed/            # server chart: serve Deployment, ingest Jobs, Postgres
charts/vulnfeed-client/     # client chart
kind/cluster.yaml           # single-node kind cluster, node image pinned by digest
Tiltfile
values/dev/                 # dev values used by Tilt and by CI render checks
values/ci/                  # minimal values (required fields only) for lint/render
.github/workflows/ci.yml
.github/act/*.json          # PR events for act
.actrc
mise.toml                   # pinned tools: helm, kind, tilt, kubeconform, act, helm-unittest, ...
Makefile
scripts/                    # small shell checks (branch-check, pin-check, parity, sync-check)
CONTRIBUTING.md             # branch flow + GitHub settings, as in vulnfeed
README.md
```

### `charts/vulnfeed` (server)

- **serve Deployment + Service** (ClusterIP, 8080):
  - Image defaults to the published `ghcr.io/d-bryan/vulnfeed` pinned by index digest, with an `imagePullSecrets` value (needed while the image is private). Tilt always overrides it with the local build.
  - Args: `--config=/etc/vulnfeed/config.yaml serve`. The config comes from a ConfigMap rendered from a `config:` values block.
  - Env: `VULNFEED_SERVER_LISTEN=0.0.0.0:8080`; `VULNFEED_SERVER_ALLOWED_HOSTS` defaulting to the Service's in-cluster names (`<svc>`, `<svc>.<ns>`, `<svc>.<ns>.svc`, `<svc>.<ns>.svc.cluster.local`) plus a values list; and `GOMEMLIMIT` from values.
  - DSN: a password-less DSN (`postgres://vulnfeed_serve@<pg-svc>:5432/vulnfeed?sslmode=disable`) plus `PGPASSWORD` from the Secret. This avoids URL-encoding passwords.
  - Liveness `/healthz`, readiness `/readyz`, both with `httpHeaders: Host: localhost`.
  - securityContext: `runAsNonRoot`, UID/GID 65532, `readOnlyRootFilesystem`, drop ALL, no privilege escalation, seccomp `RuntimeDefault`.
  - Resource requests/limits from values; the limit sits above `GOMEMLIMIT`.
- **PostgreSQL StatefulSet + headless/ClusterIP Service** (`postgresql.enabled: true` by default):
  - Image `postgres:18.7-trixie` pinned to the same digest as `../vulnfeed/deploy/compose.yaml`, with a PVC at `/var/lib/postgresql`: the chart's own `<fullname>-postgresql-data` claim (not `volumeClaimTemplates`), so it can grow; see "Changes after approval".
  - ConfigMap mounts `10-roles.sh` (mode 0755) at `/docker-entrypoint-initdb.d/` and `roles.sql` at `/vulnfeed/sql/`.
  - The three passwords come from a Secret, as env on the postgres container.
  - When `postgresql.enabled: false`, the DSN host comes from values and no Postgres objects render.
- **Secret / passwords:**
  - Supplied through values or `existingSecret`. Defaults fail rendering with a clear `required` message.
  - The chart does not generate random passwords. Tilt renders with `helm template`, where `lookup` returns nothing, so generated passwords would change on every deploy and stop matching the initialised database.
  - `values/dev/` carries fixed, obviously-dev passwords.
- **Upstream file copies:**
  - `charts/vulnfeed/files/roles.sql` and `10-roles.sh` are byte-for-byte copies of `../vulnfeed/deploy/sql/roles.sql` and `../vulnfeed/deploy/initdb/10-roles.sh`.
  - `make sync-check` diffs them against `../vulnfeed` when that checkout exists, and reports "skipped" otherwise (as in CI).
  - `make sync` refreshes them.
- **ingest Job** (`ingest.enabled`; Tilt enables it, the default is off):
  - One first-load Job per Helm revision (`<fullname>-ingest`, then `<fullname>-ingest-r<revision>`; see Data), with one init container per entry in `ingest.jobs` (name + args), run strictly in order. Each uses the `vulnfeed-ingest` image, the ingest DSN + `PGPASSWORD`, and an `emptyDir` at `/tmp` with a `sizeLimit`.
  - Resources from values, sized for a full load: a 6 GiB memory request, an 8 GiB `GOMEMLIMIT`, a 10 GiB `ephemeral-storage` request (owner decision, for growth; a full load peaked at about 10–11 GiB in `/tmp`), and a 16 GiB `/tmp` `sizeLimit`.
  - Placement: `ingest.nodeSelector` and `ingest.tolerations` (empty by default) and `ingest.affinity`. Empty `affinity` means a soft preference for a node without the release's serve pod. These apply to the first load and to every refresh.
  - `backoffLimit` low and `ttlSecondsAfterFinished` set.
  - Exit code 3 (partial) must not cause endless retries, and must be visible as a warning rather than a silent pass. The builder picks the mechanism (`podFailurePolicy` or a thin wrapper).
  - Job names must be safe to re-apply (Jobs are immutable).
  - The chart's default `ingest.jobs` loads everything: one entry, `all` (owner decision, 2026-12-01).
  - `values/dev/vulnfeed.yaml` lists the small set from the client README instead, with smaller resources, so `make up` and `make e2e` load in minutes:
    - `cve --feed paloalto`
    - `cve --feed mitre`
    - `oval --family debian --release 12`
    - `oval --family alpine --release 3.24`
    - `msrc`
    - `cpe --feed nvd`
  - `values/dev/ingest-all.yaml` puts the chart's full load back on top of the dev values, and documents the 5–8 GiB requirement.
  - Same-source concurrency: the ordered init containers mean two loads never overlap. The dev values' small set has two `cve` entries, and vulnfeed's per-source lock would make the second exit at once.

### Data: first load in the background, and refresh

Owner's intent:
- PostgreSQL and serve come up first, and the data loads in the background. Helm never waits on the load, whether `ingest.jobs` holds one source or all of them.
- A deployment that already holds data must not load it again: not on a restart, an upgrade, or a re-created Job.
- The data is refreshed every 14 days.
- What gets loaded stays `ingest.jobs`.

"Has data" means at least one row of `meta.source_status` with `last_success_at` set. vulnfeed writes that table as the ingest role, and records each item as it finishes. A missing table (a database never prepared) counts as no data.

**Helm:** Helm 4 treats a running Job as ready unless `--wait-for-jobs` is set. serve and PostgreSQL don't wait for data, so the outcomes are:
- `helm install` (Helm 4's default `hookOnly` wait) returns at once;
- `--wait` returns once PostgreSQL and serve are ready, typically within a few minutes;
- `--wait --wait-for-jobs` with a `--timeout` of 45m or more also waits for the whole load (about 35 minutes measured on 8 vCPUs; allow more on smaller machines).

- **First load (the first-load Job, skipped when data exists or a load is running):**
  - After `wait-for-postgresql`, a `check-loaded` init container (postgres image, `psql` as the ingest role) checks for data, and for a held vulnfeed advisory lock (namespace `0x76666564`, in `pg_locks`), which means another load is running. When it finds either, it writes a marker file to a shared `emptyDir`.
  - `ingest-run.sh` exits 0 at once when the marker exists, logging `skipped: <args> (data already loaded)`. So the Job always completes, and loads only on an empty database.
  - This also makes the Job safe to re-create: once the TTL removes it, the next `helm upgrade` or Tilt run re-creates it, and it skips.
  - Name: `<fullname>-ingest` at revision 1, which is always the case under Tilt, since `helm template` renders revision 1. From revision 2 on, it's `<fullname>-ingest-r<revision>`.
    - Each `helm upgrade` therefore creates a new Job rather than changing an immutable one, and that Job skips in seconds.
    - The Job carries `helm.sh/resource-policy: keep`, so Helm doesn't delete an earlier revision's Job on upgrade. A first load still running finishes, and the TTL removes old Jobs.
    - An upgrade during the first load creates a Job whose `check-loaded` sees the first load's lock and skips, so the two never load side by side. A small window remains with a list of loads: between two entries no lock is held for the few seconds the next container takes to start.
    - `keep` also leaves the Jobs behind on `helm uninstall`. A reinstall under the same release name within the TTL would adopt the old `<fullname>-ingest` Job (Helm adopts objects carrying its release annotations) and run no first load, or fail as immutable if the Job changed. The README says to delete them first.
  - All-or-nothing: data from any one load skips every entry. A source added to `ingest.jobs` later arrives with the next refresh.
- **serve doesn't wait.** It starts at once and becomes ready as soon as PostgreSQL answers; its `/readyz` only pings the database. During the first load, serve and the client answer with no data, then partial data, and `/v1/sources` shows which sources have loaded. (A `wait-for-data` gate was built in Task 3b and removed in Task 3c; see "Changes after approval".)
- **Refresh (`<fullname>-ingest-refresh` CronJob):**
  - Rendered when `ingest.enabled` and `ingest.refresh.enabled` (default true) are both true. Its pod is the same ordered pod as the first load (a shared template), with `wait-for-postgresql`, `ingest.jobs` and the exit-3 wrapper, but no `check-loaded`: a refresh always loads.
  - `schedule: "0 3 1,15 * *"` with `timeZone: Etc/UTC`, the closest cron gets to "every 14 days". Also `concurrencyPolicy: Forbid`, `startingDeadlineSeconds: 3600`, and history limits of 1 successful and 2 failed runs. Each is a value under `ingest.refresh`.
  - A CronJob creates a new Job per run, so changing `ingest.jobs` just updates the CronJob, and `helm upgrade` works.
  - If a refresh fires while the first load is still running, vulnfeed's per-source lock makes its first overlapping load exit 1, and that run fails. The next schedule runs normally. This is rare, and accepted.
  - Each run has `activeDeadlineSeconds: 21600` (6 hours; `ingest.refresh.activeDeadlineSeconds`). With `Forbid`, one hung run would otherwise block every later one.
  - It is also the recovery after a failed load: `kubectl create job --from=cronjob/<fullname>-ingest-refresh <name>` always loads. Re-running the first-load Job skips everything once any load has succeeded.
- **Staleness:** the chart's default `config` sets `stale_after: 432h` (18 days). vulnfeed's own default is 7 days, which would report the data as stale for half of every cycle. The schedule's gaps are 14 days, and 14 to 17 days from the 15th to the next 1st, so 18 days covers the longest gap plus a day for the run. (Approved as 360h, 15 days; corrected during Task 3b, since 15 days would show stale data for up to 2 days in every 30- or 31-day month.) The values comment ties the two together.

### `charts/vulnfeed-client`

- Deployment + Service (ClusterIP, 8080). The image is a value with no published default: Tilt supplies the local build, and plain `helm install` must set it.
- Env:
  - `NGINX_VULNFEED_UPSTREAM` defaults to `http://<server.serviceName>.<Release.Namespace>.svc.cluster.local:8080`, with `server.serviceName` and `server.url` values to override it.
  - `NGINX_SERVER_NAMES` defaults to `localhost 127.0.0.1 [::1]` plus a values list.
- Read-only root with an `emptyDir` at `/tmp`, UID 101, drop ALL, no privilege escalation.
- Probes: `httpGet /` with `Host: localhost`.

### Local cluster: kind + Tilt

- `kind/cluster.yaml`:
  - One node, cluster name `vulnfeed`, node image pinned by digest to the one kind 0.33 ships for its default Kubernetes version.
  - No `extraPortMappings`: access is through Tilt port-forwards on 127.0.0.1 only.
- `make up`: create the cluster if missing (`KIND_EXPERIMENTAL_PROVIDER=podman`), then `tilt up`.
- `make down`: `tilt down`, then delete the cluster.
- `make e2e`: create the cluster if missing, then `tilt ci` with a timeout.
- Tiltfile:
  - `allow_k8s_contexts('kind-vulnfeed')` only.
  - Builds `vulnfeed` (target `serve`) and `vulnfeed-ingest` (target `ingest`) from `../vulnfeed`, and the client from `../vulnfeed-client`. The paths are overridable through Tilt config args or env, and Tilt fails with a clear message if a checkout is missing.
  - Always builds from the sibling checkouts. There is no published-image mode while the GHCR images are private (see "Changes after approval").
  - Deploys both charts with `values/dev/`. Resource dependencies: postgres → serve → client; postgres → ingest; ingest and client → smoke. The smoke checks run only after the first load completes, so they see data.
  - The ingest Job is its own Tilt resource (`vulnfeed-ingest`). The refresh CronJob is one too, with a manual trigger that runs `kubectl create job --from=cronjob/vulnfeed-ingest-refresh` against `kind-vulnfeed`.
  - Port-forwards: client `127.0.0.1:3000` → 8080, API `127.0.0.1:18080` → 8080. These match the compose ports.
- **Smoke checks** (Tilt `local_resource`s, run after ingest; part of `tilt ci`):
  1. `../vulnfeed/examples/check-sources.sh` with `VULNFEED_URL=http://127.0.0.1:18080` (needs bash, curl, jq).
  2. The SDK's Go `kb-superseded` example (`../vulnfeed-sdk/examples/go/kb-superseded`) via `go run` with the same URL. It needs msrc data, which the default set includes.
  3. A client check: `curl -fsS http://127.0.0.1:3000/` and one proxied `/v1/` call through the client port. This proves the nginx → server path.
- **Image loading on Podman is the riskiest piece and is proven first.** Make Tilt's builds (Podman behind the `docker` CLI) reach the kind node, either with Tilt's built-in `kind load` path or a local registry (ctlptl). The builder picks whichever works and documents it.

### CI (`.github/workflows/ci.yml`)

> Since 2026-12-02 the jobs below live in chained reusable workflows (`build.yml`, `test.yml`, `package.yml`), with a `version` job and a tag-triggered `release.yml`; see "Changes after approval". The job contents below still hold.

- **Triggers:** `push: [staging, master]`, `pull_request: [staging, master]`. No `workflow_dispatch`. (Since 2026-12-02 a pushed `vX.Y.Z` tag runs release.yml.)
- **Run settings:**
  - Concurrency per ref; cancel in progress only for PRs.
  - Top-level `permissions: contents: read`.
  - `runs-on: ubuntu-24.04` on every job, with a `timeout-minutes`.
  - Tools come from `mise.toml` through `jdx/mise-action`, pinned by SHA (reuse the SHA the SDK uses).
- **Jobs.** Each job checks out (`persist-credentials: false`), installs tools, and calls exactly one `make` target:
  - `branch-flow` → `make branch-check`. `BASE_REF`/`HEAD_REF` reach the script through `env:` only. It fails when base is `master` and head isn't `staging`, and passes when base is empty (push or local run).
  - `lint` → `make lint`: `helm lint --strict` on both charts, with defaults and with `values/dev/`.
  - `render` → `make render-check`:
    - `helm template` for each chart × values set, piped to `kubeconform -strict` against the kind cluster's Kubernetes version.
    - Also asserts the anti-goals that can be checked statically: every image has a digest; no Service of type `NodePort`/`LoadBalancer` by default.
  - `unit` → `make unit`: chart unit tests (helm-unittest). Verify the plugin works with Helm 4; if it doesn't, fall back to scripted assertions on rendered output.
  - `package` → `make package`: `helm package` both charts into `dist/` (git-ignored). No upload.
  - `repo` → `make repo-check`:
    - `pin-check`: actions pinned to 40-hex SHAs, values images carrying digests, no `*-latest` runners, no `latest` tags.
    - `parity-check`: the CI job list matches `make check`.
    - `script-test` and `hooks-test`: the shell scripts' and Claude Code hooks' own tests.
    - `shell-lint`: `shellcheck` and `shfmt -d` on every tracked `.sh` except the upstream copy `10-roles.sh`.
- `make check` = `branch-check lint render-check unit package repo-check`, plus `sync-check` (local-only; skipped in CI because `../vulnfeed` isn't present).

### act (local CI)

- `.actrc`: `-P ubuntu-24.04=catthehacker/ubuntu:act-24.04-20261115` (same image as the client; dated tag).
- `.github/act/`:
  - `pr-staging.json` (feature → staging)
  - `pr-master.json` (staging → master)
  - `pr-master-bad.json` (feature → master; must fail `branch-flow`)
- Makefile targets:
  - `ci` (`act push`)
  - `ci-pr`
  - `ci-pr-master`
  - `ci-pr-master-bad` (succeeds only if act fails on `branch-flow`)
  - All of them go through the client's Podman socket discovery and `--container-daemon-socket=-` wrapper (`../vulnfeed-client/Makefile:14-30`).
- Documented caveats:
  - act runs the working tree, including uncommitted changes.
  - It ignores `branches` filters.
  - `mise-action` may need `GITHUB_TOKEN` for GitHub API rate limits; pass it via `-s GITHUB_TOKEN` from `gh auth token`, never committed.

### Branch flow and repo settings

- **Branches:** `staging` → `master` uses PRs with merge commits once on GitHub.
- **How this first round lands (owner decision 6):**
  - The first commit on `master` is this design doc + `.gitignore`; `staging` is created from it.
  - Each phase (1–6) gets a feature branch off `staging` (e.g. `feat/kind-tilt-spike`, `feat/server-chart`). When the phase's checks pass, Claude merges it into `staging` locally with a merge commit (`--no-ff`).
  - Claude never pushes, tags, creates the remote, or merges into `master`. The owner pushes `master` and `staging`, then promotes `staging` → `master` by PR.
  - Phase 0 is committed on a feature branch off `staging` in `vulnfeed-client`. The owner pushes it and opens the PR there; it is not merged locally.
- **CONTRIBUTING.md** documents this flow and the GitHub settings the owner applies by hand once pushed:
  - `staging` as the default branch.
  - Rulesets on `master` and `staging`: require a PR, block force pushes and deletions, and require the CI checks (since 2026-12-02 named `build / branch-flow`, `build / version`, `build / lint`, `build / render`, `test / unit`, `test / repo`, `package / package`), plus a tag ruleset for `v*`.
  - On `master`: merge commits only, "require up to date" off.
- Rerun `/init` once the repo has content, to generate CLAUDE.md. It should carry the "owner pushes; Claude doesn't" and pinning rules.

## Phases

0. `vulnfeed-client` nginx variables (separate repo and PR; must merge or be checked out locally before Phase 3 works end to end).
1. Prove kind on Podman + Tilt image loading with a throwaway pod. Pin the kind node image. Set up `mise.toml`.
2. Server chart, dev values, unit tests, render checks.
3. Client chart, unit tests, render checks.
4. Tiltfile, `make up/down/e2e`, ingest resources, smoke checks.
5. Workflow, the `make check` targets, act targets and events, the pin/parity/branch/sync scripts.
6. README, CONTRIBUTING.
7. *(Later, not in this design)* Push to GitHub, apply rulesets, run on GitHub runners. Then consider kind-in-CI and GHCR chart publishing, and, once the image repositories are public, a Tilt mode that uses the published images.

## Calls made by Claude (owner to check)

- **Local images and the digest rule.**
  - Images named `localhost/<name>:<tag>` are local builds that are never pulled from a registry. Tilt replaces them with its own build references.
  - `pin-check` and `render-check` exempt exactly the `localhost/` prefix. Every other image must carry `@sha256:`. This matches the siblings' practice: vulnfeed's compose uses `localhost/vulnfeed:local` alongside its pin rules.
  - `values/dev/` uses `localhost/vulnfeed:dev`, `localhost/vulnfeed-ingest:dev` and `localhost/vulnfeed-client:dev`. CI renders the same `values/dev/` files Tilt uses.
- **"Defaults" in lint and render.**
  - Lint and render run each chart with `values/ci/minimal-<chart>.yaml` (only the required values: passwords, client image) and with `values/dev/`.
  - The `required` failures are proven by unit tests (`failedTemplate` assertions), not by a lint run that is expected to fail.
  - The NodePort/LoadBalancer check runs against the minimal set.
- **Smoke check on the SDK example.** `kb-superseded` exits 0 even when a KB isn't found, so the smoke check also asserts on its output.
  - The builder picks a KB present in the msrc data.
  - Go is added to `mise.toml` (same version as `../vulnfeed/go.mod`'s toolchain) so `go run` works.
- **Ingest locking.** Rely on vulnfeed's own per-source lock (`internal/ingest/lock.go`), and avoid running duplicate same-source Jobs.

## Left to the builder

- Final `NGINX_*` variable names in Phase 0.
- The Tilt image-loading mechanism on Podman (`kind load` vs local registry).
- How ingest exit code 3 is surfaced (the plan settles on a wrapper script).
- Resource defaults (requests/limits, `GOMEMLIMIT`, emptyDir sizes, PVC size).
- **Settled (owner, 2026-12-02): PostgreSQL's persistent volume**, after a full `ingest all` run; see "Changes after approval".
- Exact kind node image and the matching kubeconform Kubernetes version.
- helm-unittest vs scripted assertions, depending on Helm 4 compatibility.
- Internal layout of templates and helpers; chart `values.schema.json` (encouraged).

## Changes after approval

- **CI split into chained workflows, a tag-triggered release, and finished-looking charts** (owner decisions, 2026-12-02; Tasks 9–11).
  - `build.yml`, `test.yml` and `package.yml` are reusable workflows (`workflow_call`). `ci.yml` chains them (`build → test → package`) on pushes and pull requests to `staging` and `master`; `release.yml` runs the same chain on a pushed `vX.Y.Z` tag, then a `release` job. Claude's call: reusable workflows rather than `workflow_run`, which runs in the default branch's context, doesn't report checks on the pull request, and doesn't run under act.
  - Each job still calls exactly one `make` target, and `make check` runs the same list as the `ci.yml` chain. Required checks become `build / branch-flow`, `build / version`, `build / lint`, `build / render`, `test / unit`, `test / repo` and `package / package`.
  - `release` (`make release`, the only job with `contents: write`): the tag must equal every chart's `version:` and the tagged commit must be on `master`; it packages the tagged commit (`make release` depends on `make package`) and creates a GitHub Release with the `.tgz` files and generated notes. Under act it is a dry run. The `package` job also keeps the `.tgz` files as a run artifact on GitHub; under act that upload is skipped, because act's artifact server binds a LAN address the Podman VM's containers can't use.
  - Flow practices (owner: "add any best practices"): `version-check` fails a pull request into `master` when a chart's files changed but its `version:` didn't go up; Dependabot keeps the action pins current (weekly, into `staging`); a pull request template carries the checklist.
  - Charts: a README per chart generated by helm-docs (`docs-check` in `repo-check` keeps it current), `NOTES.txt`, `helm test` pods (busybox, pinned by digest), and `Chart.yaml` `home`/`sources`/`maintainers`.

- **PostgreSQL's storage can grow** (owner decision, 2026-12-02, after a full `ingest all` run measured 12 GB of data and 15 GB on disk, 75% of the old 20Gi claim).
  - The chart owns the claim, `<fullname>-postgresql-data`, and the StatefulSet mounts it. A StatefulSet's `volumeClaimTemplates` can't be resized: KEP-4650 (kubernetes/enhancements#4650) is still alpha.
  - Raising `postgresql.storage` and running `helm upgrade` patches the claim; Kubernetes expands it in place when the StorageClass has `allowVolumeExpansion`, and refuses the upgrade otherwise. A claim can't shrink.
  - The claim carries `helm.sh/resource-policy: keep`, so `helm uninstall` leaves the data, as the StatefulSet's retained claims did before.
  - Default 30Gi (Claude's call): about twice the measured disk use, so a refresh fits before anyone grows it. StorageClass stays the cluster default; the values comment says to pick an expandable one. kind's `standard` class (local-path) neither enforces the size nor expands.

- **A first-load Job per Helm revision, a 10 GiB disk request, and placement values** (owner decisions, 2026-12-01; Task 3d).
  - The revision-suffixed name, with `resource-policy: keep`, makes plain `helm upgrade` work without deleting the Job by hand. It replaces the "delete the Job first" advice.
  - The owner considered a Helm `post-install`/`post-upgrade` hook Job and rejected it: Helm waits for hook Jobs to complete, so every install and upgrade would block for the whole load.
  - `ephemeral-storage: 10Gi` reserves node disk for `/tmp`.
  - `ingest.nodeSelector`, `tolerations` and `affinity` let the load be kept off serving nodes; the default prefers a node without serve.
  - After the final review (Claude's call): `check-loaded` also skips while a vulnfeed advisory lock is held, so an upgrade during the first load doesn't start a second load beside it; and the uninstall/reinstall cost of `keep` is documented.
- **The first load runs in the background, and the chart loads everything by default** (owner decision, 2026-12-01; Task 3c). The serve `wait-for-data` gate is removed.
  - Why: with the gate, `helm install --wait` failed when the first item took longer than the Deployment's 10-minute progress deadline. kstatus scores `ProgressDeadlineExceeded` as Failed, and Helm 4 stops on Failed whatever `--timeout` says.
  - The client also showed 502s instead of an empty UI while serve wasn't ready.
  - The client shows nothing without data either way, so the gate only added failure modes.
  - The chart's default `ingest.jobs` is now `all`. The dev values keep the small set.
- **`stale_after` default 432h (18 days) instead of the approved 360h**, and a 6-hour deadline on each refresh run (Task 3b). The owner approved 432h on 2026-12-01; the deadline is Claude's call. The schedule's longest gap is 17 days, so 360h would have reported refreshed data as stale for up to 2 days in most months. The deadline keeps a hung run from blocking later ones under `concurrencyPolicy: Forbid`.
- **First load skipped when data exists, serve gated on data, refresh every 14 days** (owner decision, 2026-12-01; see "Data: first load in the background, and refresh"). An ingest CronJob is no longer a non-goal. Approaches considered:
  - **Config-driven `ingest all`** (vulnfeed's `config:` switches pick the sources) instead of `ingest.jobs`. The owner kept `ingest.jobs`.
  - **The first load as init containers in serve's pod.** Rejected: the pod would hold the ingest credentials and keep ingest's 2–6 GiB memory reservation for its lifetime, and would need internet egress.
  - **Chosen (gate later removed, see the entry above):** keep the first-load Job, add a `check-loaded` skip to it, give serve a read-only `wait-for-data` init container, and add a refresh CronJob that shares the Job's pod template.
- **Tilt builds from the sibling checkouts only** (owner decision, 2026-12-01). The `images=published` option and its GHCR pull secret are dropped until the owner makes the image repositories public. The chart defaults still name the GHCR images, pinned by their index digests, which replace the arm64 child digests first copied from `spec.lock`.
- **Ingest runs as one ordered Job**, not one Job per entry: one init container per `ingest.jobs` entry. The default set loads two `cve` feeds, and vulnfeed refuses overlapping loads of a source (plan Task 3).
- **Shell linting** (owner decision): shellcheck 0.11.0 and shfmt 3.14.1 are pinned, and `shell-lint` and `hooks-test` are part of `repo-check` and so of CI (plan Task 6).
- **Explicit kube context.** The repo's Claude Code Bash guard (`.claude/hooks/bash-guard.sh`) refuses:
  - any `kubectl` command, or any helm command that reaches a cluster, that doesn't name `--context kind-vulnfeed` / `--kube-context kind-vulnfeed`;
  - kubectl, helm or kind combined with command substitution.

  Commands in the plan, the docs and the skills follow this.
