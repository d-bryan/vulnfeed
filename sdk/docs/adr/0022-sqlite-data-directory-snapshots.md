# ADR-0022: Integration snapshot as SQLite data directories, from the pinned ingest image or a server export

- Status: Superseded by ADR-0028
- Date: 2026-12-08
- Amends: ADR-0014 (a local pin no longer reads role files), ADR-0017 (how the snapshot is built and identified)

## Context

`d-bryan/vulnfeed` v0.1.1 replaced PostgreSQL with SQLite files the server owns. Ingest writes a `storage.dir`: per item (`cve/nvd`, `cpe/nvd`, `oval/debian-12`, `msrc/msrc`) a `CURRENT` file naming the live generation and immutable `<yyyymmddThhmmssZ>-<8hex>.sqlite` generations, each with a `meta` row (`schema_version`, `code_version`, `upstream_version`, `upstream_revision`), and per source a `status/<source>.json`. Serve opens the generations read-only and runs over a read-only mount. The role files `deploy/initdb/10-roles.sh` and `deploy/sql/roles.sql` are gone. The HTTP contract is unchanged apart from `info.version` and the `/readyz` description.

ADR-0017 built the snapshot as two `pg_dump` files of a PostgreSQL database loaded by the pinned ingest image, restored them into a PostgreSQL container in the stack, and identified them by their SHA-256. ADR-0014 had a local pin read the role files too. None of that fits v0.1.1. The server also gained `make export`, which writes a full ingest into a host directory; the owner ran one on 2026-12-08.

## Options

The form of the snapshot:

1. **Two plain data directories**, full and partial, mounted read-only into the two API instances.
2. **Two archive files**: one file and one hash per snapshot, as before, but the stack unpacks them on every start.

Where its data comes from:

- (a) **Copy from an export only**: fast, no network or registry login, but no reproducible path for someone without a server checkout.
- (b) **Pinned ingest only**: provenance is the pinned release, but 13 minutes or more per rebuild and an existing export goes unused.
- (c) **Both**: pinned ingest by default, a copy from an export with `FROM=<dir>`.

## Decision

Options 1 and (c) (owner, 2026-12-08).

- `make fixtures` writes `test/fixtures/data/full/`, either by running the pinned ingest image for `cve`, `cpe`, `msrc` and `oval` with `test/fixtures/vulnfeed-config.yaml`, or, with `FROM=<dir>`, by copying the enabled items' `CURRENT` files and current generations and the enabled sources' status files from the export. It checks the result through the pinned serve image, then derives `test/fixtures/data/partial/` as the full directory without its OVAL items and `status/oval.json`; serve reports an enabled item without a status record as `never-loaded`.
- `FROM` is read only. Copies are copy-on-write clones where the filesystem supports them and plain copies otherwise, never hard links, so a later change to the export cannot change the snapshot.
- Before copying, `FROM` refuses an export that lacks an enabled item, mixes `schema_version` values within a source, or holds MSRC data at a commit other than `sources.msrc.ref` in the settings file. Generations built from a server checkout record `code_version` `(devel)`; that is accepted and recorded in `snapshot.json`, and the serve check rejects data the pinned serve cannot read.
- A directory's identity is the SHA-256 of its manifest, one `<relative path> <size>` line per regular file, sorted by path. Generation names are unique per load and their files never change, so a rebuild or another export gives a new identity without hashing gigabytes on each test run. `expected.yaml` records the two identities under `snapshot:` as `full` and `partial`.
- `make pin` reads only the two spec files, in both release and local mode, and removes a `spec/upstream/roles/` an earlier pin left.

Unchanged from ADR-0017: the snapshot and `snapshot.json` stay on the developer's machine, git-ignored; `REBUILD=1` is needed to replace one; integration tests run locally only, with exact values; CI builds no snapshot.

## Consequences

- No PostgreSQL image, role file, dump or restore script remains in the repository; the stack starts in seconds.
- With an export at hand, a snapshot takes seconds and almost no disk space on a copy-on-write filesystem; without one, the pinned ingest path still works from the release images alone.
- A snapshot copied from an export is only as reproducible as that export. `snapshot.json` records which path built it and the build of every copied item.
- Copying from an export needs the `sqlite3` command on the developer's machine.
- Requirements: capabilities `integration-testing` and `spec-pinning` (design `2026-12-08-sqlite-snapshot-v0.1.1`).
