# Pin vulnfeed v0.1.1 and build the integration snapshot from SQLite data directories

Date: 2026-12-08
Status: Draft, for owner approval (builder check done)
Topic: `sqlite-snapshot-v0.1.1`

## 1. Intent

`d-bryan/vulnfeed` v0.1.1 (released 2026-12-08) replaced PostgreSQL with SQLite files the server owns. This repo is pinned to v0.1.0, and its pinning, snapshot and integration stack assume PostgreSQL: `make pin` copies the server's role files, `make fixtures` produces two `pg_dump` files, and the stack restores them into a PostgreSQL container that serve reads.

This work moves the repo to v0.1.1: the pin stops depending on database role files, the integration snapshot becomes two SQLite data directories that serve mounts read-only, and the snapshot can be built either by the pinned ingest image or by copying from an existing server export, such as the full ingest the owner ran on 2026-12-08 into `../vulnfeed/data`.

## 2. What changed in the server, and what did not

Read from `../vulnfeed` at tag `v0.1.1` (commit `5dc2f2bbad55a6c1becfbdd471c38343c5602da5`) and from GitHub on 2026-12-08. The builder re-reads them at implementation time.

| Area | v0.1.1 |
|---|---|
| Release | GitHub release `v0.1.1`, six binary archives and `checksums.txt`; no spec files, release notes empty |
| Images | `ghcr.io/d-bryan/vulnfeed:0.1.1` and `ghcr.io/d-bryan/vulnfeed-ingest:0.1.1`, multi-platform indexes (amd64, arm64) |
| API contract | Unchanged except `info.version` (`0.1.1`) and the `/readyz` description. Same operations, schemas, parameters and errors. The generated SDK models do not change |
| Role files | `deploy/initdb/10-roles.sh` and `deploy/sql/roles.sql` no longer exist |
| Storage | `storage.dir` (`VULNFEED_STORAGE_DIR`). Per item: `<dir>/<source>/<item>/CURRENT` names the live generation, `<dir>/<source>/<item>/<yyyymmddThhmmssZ>-<8hex>.sqlite` is an immutable generation with a `meta` row (`schema_version`, `code_version`, `upstream_version`, `records`). Per source: `<dir>/status/<source>.json`. Item names: `cve/nvd`, `cpe/nvd`, `oval/debian-12`, `msrc/msrc` |
| Serve | Opens generations with `mode=ro&immutable=1`; runs over a read-only mount. A generation with an unreadable file or another `schema_version` gives 503. A missing `storage.dir` counts as ready |
| Source status | `disabled` comes from the settings file; an enabled item with no status record is `never-loaded` (`internal/status/status.go` `Derive`); a missing status file is no records (`internal/status/files.go`) |
| Settings | Same scope keys as v0.1.0 (`sources.cve.<feed>`, `sources.cpe.<feed>`, `sources.oval.<family>` release lists, `sources.msrc.enabled` and `ref`). `database.*` settings and non-empty `VULNFEED_DATABASE_*` are refused with exit 2 |
| Export | `make export DEST=<dir>` in the server repo runs the locally built ingest image into a host directory. Its files record `code_version` `(devel)` |

HTTP behaviour that changed without a contract change, and that a new snapshot will show: NVD CPE now loads (rows that are not storable are skipped and counted, where the whole item failed before), some arrays whose order was unspecified now have a fixed order, and an unreadable generation answers 503 instead of 500.

## 3. Owner decisions (2026-12-08)

| Decision | Choice | Alternatives considered |
|---|---|---|
| Form of the snapshot | **Two plain data directories**, full and partial, mounted read-only into the two API instances | Two archive files: keeps one file and one hash per snapshot, but the stack unpacks them on every start |
| Where the snapshot's data comes from | **Both:** without `FROM`, `make fixtures` runs the pinned ingest image; with `FROM=<export dir>` it copies the enabled items from an existing server export | Copy from an export only: fast, but no reproducible path for someone without a server checkout. Pinned ingest only: clean provenance, but 13 minutes or more per rebuild and today's export unused |
| MSRC data commit | **Use the owner's export.** `sources.msrc.ref` in `test/fixtures/vulnfeed-config.yaml` moves from `be0cda9a1595f6a83bfaa57ca6efa47dbc52a506` (`vulsio/windows-vuln-feed` `main` on 2026-11-30) to `0b4ca38ef81b450fbe185f0d14604eb267c37b02` (its `main` on 2026-12-08, which the export loaded). `FROM` refuses MSRC data at another commit than the settings pin | Keep `be0cda9` and re-export MSRC at it. Allow the mismatch and only record it |

## 4. Goals, non-goals, anti-goals

**Goals**

- `make pin TAG=v0.1.1` succeeds in release mode, and the SDKs, docs and changelog are regenerated from v0.1.1.
- `make fixtures` builds the snapshot from the pinned ingest image, or from an export with `FROM`, with no PostgreSQL anywhere.
- `make test-integration` runs every scenario in all five SDKs and the five examples against the new snapshot, with `expected.yaml` refreshed from it.
- No PostgreSQL image, role file, dump or restore script remains in the repo outside history.

**Non-goals**

- Changing any SDK scenario, generated model or generator setting. The contract did not change.
- Changing `VERSION`. `bump-check` passes while `VERSION` equals the latest tag (`v0.1.0`), and `make release-prep` writes `VERSION`; bumping here would change the five SDKs' package versions before a release is prepared.
- Copying every item of an export. Only the items `test/fixtures/vulnfeed-config.yaml` enables are copied.
- Putting the snapshot in git or in CI. ADR-0017's local-only rule stays.
- A release commit or tag. The owner runs `make release-prep` and tags.
- Server changes. Anything the server should do goes into `DEPENDENCIES.md`.

**Anti-goals** (failure even if `make check` passes)

- A snapshot that silently mixes data from different builds or snapshots, or a test run against a snapshot `expected.yaml` does not describe.
- Writing into the server checkout or its export. `FROM` is read only.
- Hard links into the export: a later change to the export would change the snapshot unseen.
- A stack that reports ready on an empty mount (serve treats a missing `storage.dir` as ready).

## 5. Constraints

- `CLAUDE.md` hard rules: specs first, no generated-file edits, no hand edits to `spec/upstream/` or `spec/spec.lock`, pin everything, no ellipses, ASCII names, commits on the feature branch only.
- Requirements change in `docs/requirements/` before tests and code. ADR-0014 and ADR-0017 are Accepted; they are amended by a new ADR, with only their status lines marked.
- Commands work with rootless Podman and with Docker.
- History (`docs/history/`, `docs/m0-findings.md`, earlier design docs and plans) keeps its wording, including its PostgreSQL references.

## 6. Design

### 6.1 Pin

- `make pin` no longer reads, copies or hashes role files. `spec/upstream/roles/` is deleted; the `roles:` block leaves `spec/spec.lock` and the `Roles` field leaves `lock.Lock`. Lock verification checks the two spec files only.
- Everything else about the pin is unchanged: release lookup, both image digests, version check, subset rules, breaking change report, changelog entry, `make spec`.
- The pin itself is run with `make pin TAG=v0.1.1` (release mode, needs `podman login ghcr.io`), then `make generate` and `make docs` regenerate the outputs. The expected diff in generated code is the server version (spec version file, user agent, version constants) and the `/readyz` description where docs show it.
- `VERSION` stays `0.1.0` (non-goals). The minor bump the changed spec requires comes with the owner's `make release-prep`.

### 6.2 Snapshot layout

```
test/fixtures/
  data/
    full/        storage.dir of the full API instance
    partial/     storage.dir of the partial API instance
  snapshot.json  provenance and identity of both directories
  expected.yaml  committed, as today
  vulnfeed-config.yaml  committed, as today
```

`test/fixtures/data/` and `snapshot.json` are git-ignored. Each directory is a valid `storage.dir`: the enabled items' `CURRENT` files and current generations, plus `status/<source>.json` for each source present. The partial directory is the full one without the `oval/` items and without `status/oval.json`, so serve reports the enabled OVAL release `never-loaded` (section 2, Source status).

### 6.3 `make fixtures` (pinned ingest, no `FROM`)

1. The current preconditions stay: refuse an existing snapshot without `REBUILD=1`, verify the lock, require the settings file, require the ingest image entry (a local pin may lack one), check the `ghcr.io` login when an image must be pulled. All before any container starts.
2. Create an empty work directory under `build/fixtures/`. Run the pinned ingest image once per source, `cve`, `cpe`, `msrc`, `oval`, with `test/fixtures/vulnfeed-config.yaml` and the work directory bound as `storage.dir`. The ingest image runs as UID 65532; the builder makes the bind writable for rootless Podman and for Docker (the server's own `make export` notes say rootful Linux engines fail with `Permission denied` on a host-owned directory).
3. Check every enabled item through the pinned serve image (as today), on the work directory, mounted read-only.
4. Move the work directory into place as `data/full/`, derive `data/partial/` from it (6.5), write `snapshot.json` (6.6).

### 6.4 `make fixtures FROM=<dir>` (copy from an export)

1. The same preconditions, except that the ingest image is not needed. `FROM` must be a directory holding, for every item the settings file enables, a `CURRENT` file naming a generation that exists. A missing item stops the build before anything is copied and names every missing item.
2. Copy each enabled item's `CURRENT` file and current generation, and each enabled source's `status/<source>.json`, into a work directory. The copy is a copy-on-write clone where the filesystem supports it (APFS, Btrfs, XFS) and a plain copy otherwise; never a hard link (anti-goals). Older generations and items the settings disable are not copied. Status files are copied whole; serve ignores records of items the settings disable.
3. Read each copied generation's `meta` row and stop if its `schema_version` differs from the others of its source. Record `code_version`, `upstream_version` and `upstream_revision` per item.
4. When the settings file pins MSRC to a commit SHA (`sources.msrc.ref`), stop unless the copied MSRC generation's `upstream_revision` is that SHA, printing both. The fix is to move the pin in the settings file, or to export MSRC again at the pinned commit; `make fixtures` never edits the settings file. All checks in steps 1 to 4 run before anything is copied into place.
5. Export builds record `code_version` `(devel)` when the server was built from a checkout. That is accepted: `make fixtures` prints one line naming the code versions it copied and records them in `snapshot.json`. The check through the pinned serve image (next step) is what rejects a generation the pinned serve cannot read.
6. Steps 3 and 4 of 6.3: the check through the pinned serve image, which also rejects a generation the pinned serve cannot read, then partial, then `snapshot.json`.

Copying the 2026-12-08 export's enabled items is about 4 GB (`cve/nvd` 3.0 GB, `cpe/nvd` 528 MB, `oval/debian-12` 320 MB, `msrc/msrc` 112 MB, `cve/paloalto` 3 MB), and a clone on the same APFS volume takes no extra space.

### 6.5 Partial directory

Derived from the finished full directory in both paths: every item except those under `oval/`, every status file except `status/oval.json`. Same copy rule as 6.4. One ingest sequence, not two.

### 6.6 Identity and provenance

- A directory's identity is the SHA-256 of its manifest: every regular file under it, as `<relative path> <size>` lines sorted by path. Generation names are unique per load and their files never change, so a rebuild or a different export always gives a new identity, and checking it costs a directory walk instead of hashing 4 GB on every test run.
- `snapshot.json` records both identities, the path that built it (`ingest` with the ingest image reference, or `export` with the absolute `FROM` path), per item the generation name, `schema_version`, `code_version` and `upstream_version`, and the `listSources` answer of the full instance.
- `expected.yaml` keeps its `snapshot:` block with keys `full` and `partial` holding the two identities.

### 6.7 Integration stack

- `test/compose.yaml` loses the `postgres` service and every `depends_on` on it. Each API instance mounts its directory read-only at `/var/lib/vulnfeed` and sets `VULNFEED_STORAGE_DIR=/var/lib/vulnfeed`, with the settings file mounted as today. The hardening flags stay.
- `test/stack.sh` stops reading `POSTGRES_IMAGE` and `POSTGRES_DIGEST` and no longer prints that PostgreSQL restores the snapshot. The readiness wait and its 120 seconds stay.
- `make test-integration` keeps running `sdktool snapshot-check` first. It now compares the two directory identities with `expected.yaml` and fails when either directory is missing or empty. That check is what stops a stack from serving an empty mount, since serve calls a missing `storage.dir` ready.
- `test/postgres/` is deleted.

### 6.8 Repository cleanup

- `tools/versions.env` loses `POSTGRES_IMAGE` and `POSTGRES_DIGEST`; `make changelog` records the removal as a Tooling line. `images-check` and its tests stop listing the PostgreSQL image; the `--postgres` flag of `sdktool fixtures` goes, and `FROM` maps to a new `--from` flag.
- Handwritten docs that describe the server as storing data in PostgreSQL are corrected: `README.md` lede, `docs/asciidoc/includes/intro.adoc`, `tests/README.md` (snapshot, stack and measured times), `docs/PROJECT_STRUCTURE.md`, `DEPENDENCIES.md` (tool list, the M0 snapshot measurement left as history, a recommended server item for release notes).
- `docs/specs/SPEC-001` (pin) and `SPEC-003` sections 4.4 and 4.4a (snapshot and stack) describe the new design.

### 6.9 Requirements and decisions

- **New ADR-0022:** the integration snapshot is two SQLite data directories, built by the pinned ingest image or copied from an existing export, identified by a file manifest. It amends ADR-0017 (how the snapshot is built and identified; local-only and exact values stay) and ADR-0014 (a local pin no longer reads role files).
- **`docs/requirements/spec-pinning.md`:** remove "Pin copies the role files" and the role file hashes from "Pin records the release", "Local pin reads a local server checkout" and "Local pin records its source". Update the example tags where a scenario's premise is no longer true (the "Tag without a release" scenario names `v0.1.1`, which now has a release).
- **`docs/requirements/integration-testing.md`:** replace "Snapshot has a full and a partial database" (now directories, with a scenario for each path, a scenario for a missing export item, and one for the partial directory's contents), drop "Edited role file stops the build", replace "Fixture databases" with the two mounts, restate "Snapshot is built once" and "Snapshot mismatch stops the suite" for directories and identities, and reword the "Broken database connection" scenario of "Readiness timeout" as an instance whose data cannot be read. The `FROM` path gets a scenario for each refusal: a missing enabled item, a mixed `schema_version`, an MSRC commit other than the pin.
- No other capability changes. The scenarios in `sdk-scenarios.md` are untouched.

### 6.10 Order of work

1. Requirements and ADR-0022.
2. Pin without role files (tests first), then `make pin TAG=v0.1.1`, regenerate.
3. `sdktool fixtures` for both paths and `snapshot-check` (tests first, with a fake engine as today).
4. Stack, versions, docs cleanup.
5. Move `sources.msrc.ref` to `0b4ca38ef81b450fbe185f0d14604eb267c37b02`, then `make fixtures FROM=../vulnfeed/data`, then `make test-integration` per SDK, refreshing `expected.yaml` values and `snapshot:` together from the new snapshot.
6. `make check` passes and `git diff` is empty after regeneration.

The pinned-ingest path is covered by `sdktool` tests with a fake engine. A real run (13 minutes or more, network) is the owner's to start; the plan does not require one.

## 7. Left to the builder

- How the ingest bind is made writable on each engine (6.3 step 2), as long as both rootless Podman and Docker work.
- The meta-row and MSRC checks in 6.4 run on export copies only; the pinned-ingest path loads what the settings say by construction.
- How the clone is made (for example `cp -c` on macOS, `cp --reflink=auto` on Linux), as long as it is never a hard link.
- The exact field names in `snapshot.json`.
- How the meta row is read. The `sqlite3` CLI reads it (`file:<path>?mode=ro&immutable=1`); a pure-Go driver would be a new Go module dependency of `sdktool`, which needs the owner's approval.
- New `expected.yaml` values, where the new data no longer supports the current ones (for example, NVD CPE titles now ranking differently).

## 8. Calls made in writing this design (for the owner to check)

- Snapshot identity is a manifest of file paths and sizes, not a content hash (6.6).
- The partial directory is derived from the full one, not ingested separately (6.5).
- Clones, never hard links, when copying from an export (6.4).
- Export data built as `(devel)` is accepted and recorded (6.4 step 5).
- `VERSION` stays `0.1.0` until `make release-prep` (non-goals).
- The `expected.yaml` snapshot keys become `full` and `partial` (6.6).
- A real pinned-ingest run is not part of the plan's verification; the fake-engine tests cover that path (6.10).
