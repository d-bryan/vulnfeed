# Serve vulnfeed 0.1.2 from a data image: Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `charts/vulnfeed` deploys vulnfeed 0.1.2 as a stateless serve Deployment that mounts the data image read-only as its `storage.dir`, with no PostgreSQL and no in-cluster ingest, and `make up` runs exactly those chart defaults on the owner's local images.

**Architecture:** serve's pod has an `image` volume (`data.image`) mounted at `/var/lib/vulnfeed` through `subPath: var/lib/vulnfeed`, read-only. New data is a new image reference, rolled out with `maxUnavailable: 0`. Tilt loads the owner's local `localhost/vulnfeed:0.1.2` and `localhost/vulnfeed-data:0.1.2` into kind with a tested script instead of building them.

**Tech Stack:** Helm 4.3.2, helm-unittest 1.3.0, kubeconform 0.8.0, kind 0.33.0 (node v1.37.0, containerd 2.3.4), Tilt 0.37.9, Podman, bash/POSIX sh, shellcheck/shfmt.

**Spec:** `docs/superpowers/specs/2026-12-09-sqlite-data-image-design.md` (approved 2026-12-09). Read it first; this plan argues from it.

## Global Constraints

- Branch `feat/sqlite-data-seed` (worktree `.claude/worktrees/sqlite-data-seed`). Never commit to `staging`/`master`, never push, tag or open PRs.
- Conventional commits with a body explaining why; end each message with the session's attribution lines.
- Every `kubectl` command names `--context kind-vulnfeed`; every cluster-reaching `helm` command names `--kube-context kind-vulnfeed`. No Bash call may mention kubectl, helm or kind together with `$(` or a backtick: put such commands in a script file, and commit messages in a file (`git commit -F`).
- Only touch the kind cluster `vulnfeed`. Never stop, prune or remove other projects' containers, images, volumes or clusters.
- Image defaults: `serve.image: localhost/vulnfeed:0.1.2`, `data.image: localhost/vulnfeed-data:0.1.2` (by tag: the labelled workaround in the spec's "Image references"). All other images keep `@sha256:` digests.
- `Chart.yaml`: `version: 0.2.0`, `appVersion: "0.1.2"`, `kubeVersion: ">=1.36.0-0"`.
- `config.stale_after: 432h` stays.
- serve: UID/GID 65532, read-only root filesystem, no capabilities, `RuntimeDefault` seccomp, probes with `Host: localhost` (unchanged).
- Access stays loopback-only: no NodePort, LoadBalancer, Ingress or `extraPortMappings`.
- CI parity: `CHECK_TARGETS` and the CI jobs keep the same list; `make check` = `CHECK_TARGETS` (losing `sync-check`).
- Run the narrowest checks while iterating; `make check` before each task's commit when the task touches anything it covers.

## Review Focus

1. A data image rebuilt under the **same tag** under Tilt: serve must restart and serve the new data, not keep the old pod (Task 5, `load-images.test.sh` "reloads a changed image and restarts serve").
2. `data.image` empty or unset: the render must fail with a message naming `data.image`, never deploy serve without data (Task 2, `serve_test.yaml` "fails without data.image").
3. A missing local image when running `make up`: Tilt's load step must fail naming the image and how to build it, not hang or load nothing (Task 5, `load-images.test.sh` "fails naming a missing image").
4. `data.path` set to an absolute path, `..`, or empty: must be rejected at render, because a bad `subPath` makes the pod fail at start with an opaque error (Task 2, schema test cases).
5. Images from a private registry: `imagePullSecrets` must reach the pod that holds the image volume, since the kubelet pulls it with the pod's secrets (Task 2, `serve_test.yaml` "passes imagePullSecrets").

---

### Task 1: Prove image volumes and image loading on kind (spike)

No repository code. It settles the spec's three risks and one detail Task 5 needs. Work files go under `.cache/spike/` (git-ignored).

**Files:**
- Modify: `docs/superpowers/specs/2026-12-09-sqlite-data-image-design.md` (append a "Spike results (2026-12-09)" section)

**Interfaces:**
- Produces for Task 5: **HOST_ID_CMD**, the host-side command whose output equals the node's `crictl inspecti` image ID for a loaded `localhost/<name>:0.1.2` index tag, and whether `kind load docker-image` skips an unchanged image by itself.

- [ ] **Step 1: Create the cluster**

Run: `make cluster`
Expected: `kind cluster vulnfeed already exists` or a new cluster; `kubectl --context kind-vulnfeed get nodes` shows one `Ready` node.

- [ ] **Step 2: Load the serve image twice**

Run (each a separate command): `KIND_EXPERIMENTAL_PROVIDER=podman kind load docker-image localhost/vulnfeed:0.1.2 --name vulnfeed`, then the same again.
Expected: the first loads. Record whether the second prints that the image is already present and skips.

- [ ] **Step 3: Find HOST_ID_CMD**

Run: `podman exec vulnfeed-control-plane crictl inspecti -o go-template --template '{{.status.id}}' localhost/vulnfeed:0.1.2` and compare it with `podman image inspect --format '{{.Id}}' localhost/vulnfeed:0.1.2` and with the ID of the host-platform child image (the `.manifests[]` entry for `linux/arm64` in `podman manifest inspect`, resolved to an ID through `podman images -a --digests`).
Expected: one host command's output equals the node's ID (modulo the `sha256:` prefix). Record it as HOST_ID_CMD.

- [ ] **Step 4: Mount an image volume with subPath, read-only, as UID 65532**

Write `.cache/spike/pod-small.yaml`: a Pod with container `docker.io/library/busybox:1.37.0@sha256:a7dbc319b1438115a207e11930dc4bb3e643dcb3ec0bdd694bb36cd8fad289ec`, `command: [ls, -l, /mnt]`, `securityContext` `runAsUser: 65532`, `runAsGroup: 65532`, `runAsNonRoot: true`, a volume `image: {reference: localhost/vulnfeed:0.1.2, pullPolicy: IfNotPresent}`, mounted at `/mnt` with `subPath: usr/local/bin`, `readOnly: true`.
Run: `kubectl --context kind-vulnfeed apply -f .cache/spike/pod-small.yaml`, wait for `Succeeded`, then `kubectl --context kind-vulnfeed logs <pod>`.
Expected: the log lists `vulnfeed`. **If the pod fails because of the image volume, stop the plan and report to the owner** (the spec's step one).

- [ ] **Step 5: Load the data image and time it**

Run: `time` (as a shell keyword in a script file under `.cache/spike/`, because of the guard) around `KIND_EXPERIMENTAL_PROVIDER=podman kind load docker-image localhost/vulnfeed-data:0.1.2 --name vulnfeed`; record the wall time and `podman machine ssh default-machine df -h /var` before and after.
Expected: it loads. If it takes more than 20 minutes or fails, try `podman save -o .cache/spike/data.tar localhost/vulnfeed-data:0.1.2` + `kind load image-archive` and record which works; Task 5 then uses that one.

- [ ] **Step 6: Mount the data image the way the chart will**

`.cache/spike/pod-data.yaml`: as Step 4, but `reference: localhost/vulnfeed-data:0.1.2`, `subPath: var/lib/vulnfeed`, mounted at `/var/lib/vulnfeed`, `command: [cat, /var/lib/vulnfeed/cve/nvd/CURRENT]`. Record the time from apply to `Succeeded`.
Expected: the log prints `20261208T161934Z-d060e3d3.sqlite`.

- [ ] **Step 7: Clean up and record**

Delete both spike pods (`kubectl --context kind-vulnfeed delete -f ...`). Keep the cluster and the loaded images. Append "Spike results (2026-12-09)" to the spec: Steps 2-6 outcomes, timings, HOST_ID_CMD, the loader command chosen.

- [ ] **Step 8: Commit**

`git add docs/superpowers/specs/2026-12-09-sqlite-data-image-design.md`; commit `docs(spec): record the image-volume and kind load spike`.

---

### Task 2: Rewrite `charts/vulnfeed` around the data image

**Files:**
- Delete: `charts/vulnfeed/templates/{postgresql-statefulset,postgresql-service,postgresql-pvc,postgresql-initdb-configmap,secret,ingest-job,ingest-refresh-cronjob,_ingest}.yaml|tpl`, `charts/vulnfeed/files/{roles.sql,10-roles.sh,data-state.sh,ingest-run.sh}`, `charts/vulnfeed/tests/{postgresql,secret,ingest,refresh}_test.yaml`, `scripts/tests/{data-state,ingest-run}.test.sh`
- Modify: `charts/vulnfeed/templates/serve-deployment.yaml`, `templates/_helpers.tpl` (drop `secretName`, `password`, `dbHost`, `sslmode`, `dsn`; keep `name`, `fullname`, `selectorLabels`, `labels`, `allowedHosts`; add `vulnfeed.dataImage`), `templates/configmap.yaml` (only `config.yaml`), `templates/NOTES.txt`, `templates/tests/test-readyz.yaml` (comment), `values.yaml`, `values.schema.json`, `Chart.yaml`, `values/ci/minimal-vulnfeed.yaml`, `values/dev/vulnfeed.yaml`
- Delete: `values/dev/ingest-all.yaml`
- Test: `charts/vulnfeed/tests/serve_test.yaml`, `notes_test.yaml`, `helm_test_test.yaml`

**Interfaces:**
- Produces (values, used by Tasks 4-6): `serve.{image,replicas,allowedHosts,gomemlimit,resources,progressDeadlineSeconds}`, `data.{image,pullPolicy,path}`, `config`, `imagePullSecrets`, `nameOverride`, `fullnameOverride`, `tests.image`. `auth`, `postgresql`, `ingest` no longer exist (schema `additionalProperties: false` rejects them).
- Produces: helper `vulnfeed.dataImage` → `.Values.data.image`, or `fail "data.image is required: the data image serve mounts as its storage.dir"`.
- Produces: the Deployment's volume `data` and objects `vulnfeed` (Deployment, Service) and `vulnfeed-config` (ConfigMap) for release `vulnfeed`. Nothing else renders except the `helm test` pod.

- [ ] **Step 1: Write the failing serve tests** in `tests/serve_test.yaml` (replace the DSN test; keep the config, listen, allowed-hosts, gomemlimit, probe and securityContext tests):

```yaml
  - it: mounts the data image read-only as storage.dir
    template: serve-deployment.yaml
    asserts:
      - contains:
          path: spec.template.spec.volumes
          content:
            name: data
            image: {reference: localhost/vulnfeed-data:0.1.2, pullPolicy: IfNotPresent}
      - contains:
          path: spec.template.spec.containers[0].volumeMounts
          content: {name: data, mountPath: /var/lib/vulnfeed, subPath: var/lib/vulnfeed, readOnly: true}
      - contains:
          path: spec.template.spec.containers[0].env
          content: {name: VULNFEED_STORAGE_DIR, value: /var/lib/vulnfeed}
  - it: has no database settings
    template: serve-deployment.yaml
    asserts:
      - notContains: {path: spec.template.spec.containers[0].env, content: {name: PGPASSWORD}, any: true}
      - notContains: {path: spec.template.spec.containers[0].env, content: {name: VULNFEED_DATABASE_SERVE_DSN}, any: true}
  - it: rolls out a new data image without dropping capacity
    template: serve-deployment.yaml
    asserts:
      - equal: {path: spec.strategy, value: {type: RollingUpdate, rollingUpdate: {maxUnavailable: 0, maxSurge: 1}}}
      - equal: {path: spec.progressDeadlineSeconds, value: 1800}
  - it: follows data.image, data.pullPolicy and data.path
    template: serve-deployment.yaml
    set: {data.image: "registry.example/vulnfeed-data@sha256:0000000000000000000000000000000000000000000000000000000000000000", data.pullPolicy: Always, data.path: srv/data}
    asserts:
      - contains:
          path: spec.template.spec.volumes
          content: {name: data, image: {reference: "registry.example/vulnfeed-data@sha256:0000000000000000000000000000000000000000000000000000000000000000", pullPolicy: Always}}
      - contains: {path: spec.template.spec.containers[0].volumeMounts, content: {name: data, mountPath: /var/lib/vulnfeed, subPath: srv/data, readOnly: true}}
  - it: fails without data.image
    template: serve-deployment.yaml
    set: {data.image: ""}
    asserts:
      - failedTemplate: {errorPattern: "data.image is required"}
  - it: passes imagePullSecrets to the pod that pulls the data image
    template: serve-deployment.yaml
    set: {imagePullSecrets: [{name: regcred}]}
    asserts:
      - equal: {path: spec.template.spec.imagePullSecrets, value: [{name: regcred}]}
  - it: rejects a data.path that leaves the image or is absolute
    template: serve-deployment.yaml
    set: {data.path: /var/lib/vulnfeed}
    asserts:
      - failedTemplate: {}
  - it: rejects a data.path with ..
    template: serve-deployment.yaml
    set: {data.path: ../etc}
    asserts:
      - failedTemplate: {}
  - it: rejects an empty data.path
    template: serve-deployment.yaml
    set: {data.path: ""}
    asserts:
      - failedTemplate: {}
```

The suite keeps `values: ../../../values/ci/minimal-vulnfeed.yaml`.

- [ ] **Step 2: Run them and see them fail**

Run: `helm unittest charts/vulnfeed -f 'tests/serve_test.yaml'`
Expected: FAIL (no `data` volume, DSN still present, strategy unset).

- [ ] **Step 3: Delete the PostgreSQL and ingest templates, files, tests and helpers** listed under Files, and `values/dev/ingest-all.yaml`.

- [ ] **Step 4: Implement serve-deployment.yaml** per the spec's "serve": the `data` image volume (`reference: {{ include "vulnfeed.dataImage" . }}`, `pullPolicy: {{ .Values.data.pullPolicy }}`), the read-only `subPath` mount, `VULNFEED_STORAGE_DIR`, `strategy` and `progressDeadlineSeconds: {{ .Values.serve.progressDeadlineSeconds }}`; remove the DSN and `PGPASSWORD`; replace the "serve never waits for data" comment with one saying the data is in the image and present when the pod starts.

- [ ] **Step 5: values.yaml, values.schema.json, Chart.yaml, CI/dev values**
  - `values.yaml`: the spec's "Values" block with helm-docs `# --` comments (why each default: tag workaround, `IfNotPresent`, 1800 s for a 12 GB pull, 432h as publishing cadence). Remove `auth`, `postgresql`, `ingest`.
  - `values.schema.json`: drop `auth`, `postgresql`, `ingest` and `definitions.password`; add `serve.progressDeadlineSeconds` (`integer`, `minimum: 1`) and `data` (`additionalProperties: false`; `image`: `string`; `pullPolicy`: `enum [Always, IfNotPresent, Never]`; `path`: `string`, `pattern: "^[A-Za-z0-9_.-]+(/[A-Za-z0-9_.-]+)*$"`, plus `not: {pattern: "(^|/)\\.\\.(/|$)"}` — Helm validates with Go's RE2, which has no lookahead, so `..` segments are excluded with `not`). `data.image` is not schema-`required` (the helper's message is clearer); update `definitions.image.description` to mention unpublished local images.
  - `Chart.yaml`: the Global Constraints values; description "The vulnfeed API (serve), reading its data from a versioned data image."; keywords add `sqlite`.
  - `values/ci/minimal-vulnfeed.yaml`: no required values remain; keep the file (lint and render-check expect it) with a comment saying the defaults render as they are and `{}`.
  - `values/dev/vulnfeed.yaml`: drop images, `ingest`, `auth`; a comment that the chart defaults are the dev images and Tilt loads them; `{}` if nothing else remains.

- [ ] **Step 6: Run the serve tests**

Run: `helm unittest charts/vulnfeed -f 'tests/serve_test.yaml'`
Expected: PASS.

- [ ] **Step 7: NOTES and helm test** — update `tests/notes_test.yaml` first:

```yaml
  - it: names the mounted data image and points at /v1/sources
    asserts:
      - matchRegexRaw: {pattern: "serves the data in localhost/vulnfeed-data:0\\.1\\.2"}
      - matchRegexRaw: {pattern: "/v1/sources"}
  - it: says nothing about PostgreSQL, ingest or kept claims
    asserts:
      - notMatchRegexRaw: {pattern: "(?i)postgres|ingest|persistentvolumeclaim"}
  - it: tells how to change the data
    asserts:
      - matchRegexRaw: {pattern: "--set data.image="}
```

Then rewrite `NOTES.txt`: version and release line, the loopback port-forward and curl (unchanged), "serves the data in <data.image>", "new data: `helm upgrade <release> ... --set data.image=<new image>` (rolls the pods); roll back with `helm rollback`", and `helm test`. Change `test-readyz.yaml`'s comment to "serve answers /readyz once it can read storage.dir" and update `helm_test_test.yaml` only if it asserts that comment.
Run: `helm unittest charts/vulnfeed`
Expected: all suites PASS.

- [ ] **Step 8: Lint, render, scripts, chart README**

Run: `make docs`, then `make lint render-check unit script-test docs-check`
Expected: all pass, and `charts/vulnfeed/README.md` is regenerated from the new values (Task 6 rewrites its prose). (`render-check` still ignores `reference:` until Task 4; `sync-check` fails until Task 3 — don't run `make check` here.)

- [ ] **Step 9: Commit** (one commit per logical change is fine: deletions, serve, values/schema, NOTES)

`git add -A charts/vulnfeed values scripts/tests`; commit `feat(chart)!: serve vulnfeed 0.1.2 from a read-only data image`, body: why (SQLite backend, data from the first install, production-like stateless serve) and what went (PostgreSQL, passwords, ingest Jobs).

---

### Task 3: Remove the copied-upstream-files tooling

**Files:**
- Delete: `scripts/sync-check.sh`, `scripts/tests/sync-check.test.sh`
- Modify: `Makefile` (remove `sync`, `sync-check`, the `check` prerequisite `sync-check`, the comment on `CHECK_TARGETS` about sync-check, the `SHELL_FILES` `filter-out`, the `shell-lint` help text's "(except the upstream 10-roles.sh)"), `.claude/hooks/shell-lint.sh` (remove the 10-roles.sh skip and its comment), `.claude/hooks/test/run.sh` (remove the 10-roles.sh case, lines ~150-164's roles parts), `.claude/skills/verify-charts/SKILL.md` (drop sync-check mentions), `scripts/tests/fixtures/parity/Makefile` only if `parity-check.test.sh` depends on `sync-check` there

**Interfaces:**
- Produces: `make check` = `$(CHECK_TARGETS)` exactly.

- [ ] **Step 1: Make the edits above.**
- [ ] **Step 2: Verify nothing still names them**

Run: `rg -n 'sync-check|make sync|10-roles|roles\.sql' --hidden -g '!.git' -g '!docs/superpowers/**'`
Expected: only README/CONTRIBUTING/CLAUDE.md hits (Task 6 rewrites those).

- [ ] **Step 3: Run the checks**

Run: `make check`
Expected: PASS (all of `CHECK_TARGETS`).

- [ ] **Step 4: Commit** `chore: drop make sync and the copied PostgreSQL role files' tooling`, body: vulnfeed 0.1.2 has no roles to copy.

---

### Task 4: render-check covers image-volume references

**Files:**
- Modify: `scripts/render-check.sh` (header comment and the image extraction), `scripts/pin-check.sh` (header comment only: the `localhost/` exception now reads "local images, Tilt-built or loaded, and chart defaults until published")
- Test: `scripts/tests/render-check.test.sh` (+ a fixture chart under `scripts/tests/fixtures/` following the file's existing fixture pattern)

**Interfaces:**
- Consumes: nothing new. Produces: render-check fails on an unpinned `reference:` of an `image` volume exactly as on an unpinned `image:`.

- [ ] **Step 1: Write the failing test** in `render-check.test.sh`, in its existing style: a fixture chart whose pod has `volumes: [{name: d, image: {reference: docker.io/library/busybox:1.37.0}}]` → expect exit 1 and output containing `unpinned image docker.io/library/busybox:1.37.0`; the same with `reference: localhost/x:1` → exit 0.
- [ ] **Step 2: Run it**: `bash scripts/tests/render-check.test.sh` → the new unpinned case FAILS (exit 0).
- [ ] **Step 3: Extract `reference:` values too**: extend the `sed -nE` extraction to also capture `reference:` lines (same quoting rules), so they go through the same digest-or-`localhost/` test.
- [ ] **Step 4: Run** `bash scripts/tests/render-check.test.sh` and `make render-check` → PASS.
- [ ] **Step 5: Commit** `ci(render-check): check image-volume references like container images`.

---

### Task 5: Tilt loads the local images; `--from-source` builds serve

**Files:**
- Create: `scripts/load-images.sh`, `scripts/tests/load-images.test.sh`
- Modify: `Tiltfile`, `scripts/tests/tiltfile.test.sh`, `Makefile` (the `TILT_ARGS` comment and `up` help text: `--from-source` replaces `--ingest-all`)

**Interfaces:**
- Consumes: Task 1's HOST_ID_CMD and loader choice; Task 2's chart defaults.
- Produces: `scripts/load-images.sh <cluster> <image>...` — for each image: exit 1 with `load-images: <image> not found in Podman: build the 0.1.2 images in the vulnfeed checkout` if missing; prints `present <image>` when the node's ID (`podman exec <cluster>-control-plane crictl inspecti -o go-template --template '{{.status.id}}' <image>`) equals HOST_ID_CMD's; otherwise loads it (Task 1's loader) and prints `loaded <image>`. If anything was loaded and `RESTART_DEPLOYMENT` is set and `kubectl --context "$KUBE_CONTEXT" get deployment/"$RESTART_DEPLOYMENT"` succeeds, runs `kubectl --context "$KUBE_CONTEXT" rollout restart deployment/"$RESTART_DEPLOYMENT"` and prints `restarted <deployment>`. Env: `KUBE_CONTEXT` (required when `RESTART_DEPLOYMENT` is set). `podman`, `kind`, `kubectl` are resolved from `PATH` (tests stub them).
- Produces (Tiltfile): resources `vulnfeed-images` (local_resource, cmd `scripts/load-images.sh vulnfeed localhost/vulnfeed:<tag> localhost/vulnfeed-data:<tag>` with env `KUBE_CONTEXT=kind-vulnfeed`, `RESTART_DEPLOYMENT=vulnfeed`), `vulnfeed` (depends on `vulnfeed-images`; objects `vulnfeed-config:configmap`; port-forward 18080→8080), `vulnfeed-client`, `smoke` (depends on `vulnfeed`, `vulnfeed-client`). Option `--from-source` (bool). Env `VULNFEED_IMAGE_TAG` (default `0.1.2`).

- [ ] **Step 1: Write `load-images.test.sh`** with stub `podman`, `kind`, `kubectl` scripts in a temp `PATH` dir that log their arguments to a file and answer from env-controlled fixtures. Cases (exact names):
  - `fails naming a missing image` → exit 1, stderr has `localhost/vulnfeed-data:0.1.2 not found in Podman`, no `kind` call.
  - `skips an image the node already has` → IDs equal → stdout `present localhost/vulnfeed:0.1.2`, no `kind load`, no `kubectl`.
  - `reloads a changed image and restarts serve` → IDs differ, deployment exists → one load call naming the image, then `kubectl --context kind-vulnfeed rollout restart deployment/vulnfeed`; stdout has `loaded` and `restarted vulnfeed`.
  - `loads without restarting when serve isn't deployed yet` → `kubectl get` fails → no `rollout restart`.
  - `restarts once for several loaded images`.
- [ ] **Step 2: Run** `bash scripts/tests/load-images.test.sh` → FAIL (script missing).
- [ ] **Step 3: Implement `scripts/load-images.sh`** (bash, `set -euo pipefail`, header comment in the repo's style; the guard forbids `$(` near kubectl/kind only in Bash *tool calls*, not inside scripts).
- [ ] **Step 4: Run** `bash scripts/tests/load-images.test.sh` → PASS; `make shell-lint` → PASS.
- [ ] **Step 5: Update `tiltfile.test.sh` first**: the resource list becomes `vulnfeed-images vulnfeed vulnfeed-client smoke`; assert `vulnfeed-postgresql`, `vulnfeed-ingest`, `vulnfeed-ingest-refresh`, `vulnfeed-ingest-refresh-now` are absent; add a case evaluating with `-- --from-source` (pass Tiltfile args after `--` to `tilt alpha tiltfile-result`) that asserts an image target for `localhost/vulnfeed` exists, and one without the flag asserting it doesn't (inspect `tilt alpha tiltfile-result` once to pick the JSON path; assert with `jq`). The stand-in vulnfeed `Dockerfile` keeps a `serve` stage. Keep the context-refusal, missing-checkout and `no_uncategorized` cases.
- [ ] **Step 6: Run** `bash scripts/tests/tiltfile.test.sh` → FAIL.
- [ ] **Step 7: Rewrite the Tiltfile** per the Interfaces and the spec's "Dev": drop the ingest `docker_build`, the PostgreSQL/ingest/refresh resources and `--ingest-all`; `docker_build('localhost/vulnfeed', VULNFEED_SRC, target='serve')` only under `--from-source`; keep the client build, the context guard, `checkout()` and the smoke resource; update the header comment (what `make up` runs, the option, the env var) with one line each on why Tilt loads instead of builds the data image.
- [ ] **Step 8: Run** `bash scripts/tests/tiltfile.test.sh` and `make check` → PASS.
- [ ] **Step 9: Commit** `feat(tilt): load the local 0.1.2 images into kind; --from-source builds serve`.

---

### Task 6: Documentation and repo rules

**Files:**
- Modify: `README.md` (sections "Run the stack", "Install with Helm", "Local cluster", "Data loading" → "Data: the data image", "How images reach kind on Podman", plus the intro), `CONTRIBUTING.md` (Checks: no sync-check; lines 66-71's copied-files and password rules go), `charts/vulnfeed/README.md.gotmpl` (then `make docs`), `CLAUDE.md`, `.claude/skills/bump-upstream/SKILL.md`, `docs/superpowers/specs/2026-12-01-vulnfeed-charts-design.md` (one line at the top)

**Interfaces:**
- Consumes: value names (Task 2), resource and option names (Task 5), spike timings (Task 1).

- [ ] **Step 1: README.md** — describe: the chart serves the data image read-only (no database, no load step); installing = load the two images into the nodes (`kind load docker-image localhost/vulnfeed:0.1.2 localhost/vulnfeed-data:0.1.2 --name <cluster>`; other clusters: push and set `serve.image`/`data.image`), then `helm install vulnfeed charts/vulnfeed --wait`; refreshing by hand (the spec's four steps), rollback, new tag per data build; `make up` / `make e2e` / `--from-source` / `VULNFEED_IMAGE_TAG`; Podman machine disk needs (12.3 GB image + the save/load transient, from Task 1); "From 0.1.x" (uninstall, delete `<release>-postgresql-data` and `<release>-ingest*` Jobs, install). Remove every PostgreSQL, password, ingest-Job and 35-minute statement.
- [ ] **Step 2: Chart README template** — "The chart runs" lists serve + the data image volume; Install shows loading the images and `helm install --wait`; notes on `kubeVersion` 1.36 and the tag workaround. Run `make docs`.
- [ ] **Step 3: CLAUDE.md** — line 5: server chart = "API reading a data image"; add the 2026-12-09 spec and this plan to "Read both"; pinning exception: "local images named `localhost/<name>:<tag>`: Tilt builds, images Tilt loads, and the chart's defaults until the images are published"; remove the "Copied upstream files" and "Passwords" rules; keep everything else.
- [ ] **Step 4: bump-upstream skill** — targets `serve.image` and `data.image` (no ingest, no postgres, no `make sync`); its GHCR digest steps apply once the images are published, and it notes that until then the defaults are local tags.
- [ ] **Step 5: Old spec** — first line after the title: `> Parts of this design (the server chart, data loading, the copied role files, passwords) are replaced by 2026-12-09-sqlite-data-image-design.md.`
- [ ] **Step 6: Check** `rg -n -i 'postgres|password|ingest job|first load|make sync|35 minutes' README.md CONTRIBUTING.md CLAUDE.md charts/vulnfeed` → only intended hits (e.g. "From 0.1.x"); `make check` → PASS.
- [ ] **Step 7: Commit** `docs: describe serving from the data image` (CLAUDE.md and skills may be a separate `docs:` commit).

---

### Task 7: Verify end to end

**Files:** none (results go into the final report; record anything surprising in the spec's spike section and commit it).

- [ ] **Step 1: Run the `verify-charts` skill**: `make check`, `make ci` (act), then `make e2e`.
Expected: all pass; in `make e2e` the smoke resource prints `ok` for check-sources, the SDK kb-superseded check, the client app and the `/v1/sources` proxy.
- [ ] **Step 2: Every item is served**: with `make up` running, `curl -s http://127.0.0.1:18080/v1/sources | jq '[.items[] | select(.enabled)] | length, ([.items[] | select(.enabled) | .status] | unique)'`
Expected: 28, and statuses only `ok`/`stale`.
- [ ] **Step 3: Rolling data change with plain Helm**, in a namespace Tilt doesn't manage:
  1. `podman tag localhost/vulnfeed-data:0.1.2 localhost/vulnfeed-data:0.1.2-b`; `scripts/load-images.sh vulnfeed localhost/vulnfeed-data:0.1.2-b`.
  2. `helm install roll charts/vulnfeed --kube-context kind-vulnfeed --namespace roll --create-namespace --wait`.
  3. In a second terminal: `kubectl --context kind-vulnfeed --namespace roll get pods -w`.
  4. `helm upgrade roll charts/vulnfeed --kube-context kind-vulnfeed --namespace roll --set data.image=localhost/vulnfeed-data:0.1.2-b --wait`.
Expected: the new pod is Ready before the old one terminates; `helm test roll --kube-context kind-vulnfeed --namespace roll` passes.
Then: `helm uninstall roll --kube-context kind-vulnfeed --namespace roll`, `kubectl --context kind-vulnfeed delete namespace roll`, `podman rmi localhost/vulnfeed-data:0.1.2-b` (removes only the tag).
- [ ] **Step 4: `make down`** when done, unless the owner wants the stack left up.
