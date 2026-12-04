# Ingest export to a host directory: design

- Date: 2026-12-04. Topic: `ingest-export`.
- Status: short design (a small change).
- Depends on: phase 4 of `2026-12-04-owned-sqlite-storage-design.md` (every source in `storage.dir`, PostgreSQL removed).

## Intent

Run `ingest all` in a container and leave the resulting SQLite data on the host filesystem, so it can be:

1. used for local development, for example by a host `vulnfeed serve` whose `storage.dir` is that directory;
2. mounted into the compose stack, so `serve` starts with data already loaded.

## Owner decisions taken

- **E1, timing** (2026-12-04): build it after phase 4. Before phase 4, cve, cpe and oval still live in PostgreSQL, so an export would hold only `msrc`.
- **E2, approach** (2026-12-04): a make target that runs the existing `ingest` image against a host directory. No new Containerfile.

## Goals

- `make export` fills a host directory with a complete `storage.dir` tree: each item's generations and `CURRENT`, plus `status/`.
- A later `make export` into the same directory refreshes it incrementally: msrc's skip-unchanged rule applies, and old generations are collected as in any ingest.
- The compose stack can mount that directory in place of the `vfdata` named volume, with one variable.

## Non-goals

- A separate Containerfile or export image (E2).
- Ingest during `podman build`. On macOS, Podman runs in remote mode, and `podman build --output` fails there ("'--output' option is not supported in remote mode", Podman 6.2.1, checked 2026-12-04).
- Publishing the data as an OCI artifact (the owned-SQLite spec's non-goal still holds).
- A single-file database. The export is the `storage.dir` tree, because `serve` reads that layout.

## Anti-goals

- The default compose stack changes behaviour: with the variable unset, it keeps the `vfdata` named volume exactly as today.
- `serve` loses `read_only: true`, `no-new-privileges`, `cap_drop: [ALL]` or its read-only data mount.
- Exported files a host user cannot read or delete without root.

## Approaches considered

| Approach | Trade-off | Outcome |
|---|---|---|
| 1. Ingest during the build (`RUN vulnfeed ingest all`, final `FROM scratch` stage, copied out) | Full reingest every time. A several-GiB layer kept in image storage beside the host copy. Needs a cache-busting arg. A partial run (exit 3) fails the build. `--output` unavailable on macOS Podman | Not chosen |
| 2. A separate Containerfile for an export image run with a host mount | Incremental, usable outside the repo. One more image to pin and maintain | Not chosen |
| **3. `make export` runs the existing `ingest` image with a host directory at `/var/lib/vulnfeed`** | Incremental, no new image. Needs the repo | **Chosen (E2)** |

## Design

- **Compose.** Both data mounts take their source from one variable:
  - `ingest`: `${VULNFEED_DATA:-vfdata}:/var/lib/vulnfeed`
  - `serve` (`vulnfeed`): `${VULNFEED_DATA:-vfdata}:/var/lib/vulnfeed:ro`

  Unset, it is the named volume, as today. Set to an absolute path, it is a bind mount. A relative path would resolve against `deploy/`, so the docs ask for an absolute one. `deploy/.env.example` documents the variable, commented out.
- **`make export`.** `DEST ?= ./data`, the host binary's default `storage.dir`, already ignored by `.gitignore`. The target:
  1. creates `$(DEST)` if it is missing;
  2. runs `VULNFEED_DATA=$(abspath $(DEST)) $(COMPOSE) run --rm ingest $(SYNC)`, so `SYNC` narrows it as it does for `make sync`;
  3. treats exit codes as `make sync` does: 0 passes, 3 warns that the run was partial, anything else fails. The exit-code handling is shared, not copied.

  It needs no running stack. After phase 4, `ingest` depends on no other service.
- **Using the export.**
  - **Local development:** `go run ./cmd/vulnfeed serve` from the repository root reads `./data` by default.
  - **Compose:** `VULNFEED_DATA=/abs/path make up`, or set it in `deploy/.env`.
- **Docs.** `deploy/README.md` gets a short "Export to a host directory" section covering:
  - the target;
  - the two ways to use the export;
  - the "local disk only" rule from the storage spec;
  - not running a host `ingest` and `make export` into the same directory at once. On macOS the container's flock and a host process's flock may not see each other across the VM share (UNVERIFIED).

## Left to the builder (verify; none changes what gets built)

- **Bind-mount ownership.** The image writes as UID 65532. The exported files must stay readable and deletable by the host user, and `serve` (UID 65532) must read them read-only. Verify, and add whatever flag each engine needs, on:
  - macOS Podman (virtiofs);
  - rootless Podman on Linux (likely `--userns=keep-id:uid=65532,gid=65532` or `:U`);
  - Docker (likely `--user`).

  If an engine needs an option that compose's short volume syntax can't express, the target passes it on `compose run`.
- **SELinux.** Whether the bind mount needs `:z` on SELinux hosts, and whether `:z` is harmless on the named-volume default.
- The exact README wording, and whether `make export` shares `sync`'s recipe through a variable or a helper script.

## Tests

- `make e2e` stays green with `VULNFEED_DATA` unset (the default path is unchanged).
- A check of the export path, run by hand and recorded in the plan:
  1. `make export SYNC=msrc DEST=<tmp>`, then check that the tree holds `msrc/msrc/CURRENT`, the named generation and `status/msrc.json`, and that the host user can read and remove them;
  2. `VULNFEED_DATA=<tmp> make up`, then check that `GET /v1/sources` shows msrc loaded and `GET /v1/msrc/vulnerabilities/{cveId}` answers from the exported data.
- A second `make export SYNC=msrc` into the same directory skips the unchanged load.

## `docs/architecture/` updates this change implies (the owner decides when)

- `06-ARCHITECTURE.md`, deployment section (the `make up`, `make down` and `make clean-all` list): add `make export` and the `VULNFEED_DATA` mount variable.

## Open questions

None.
