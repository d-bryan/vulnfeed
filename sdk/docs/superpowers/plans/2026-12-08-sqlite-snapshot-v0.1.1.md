# Pin vulnfeed v0.1.1 and SQLite snapshots Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Pin `d-bryan/vulnfeed` v0.1.1 and replace the PostgreSQL integration snapshot with two SQLite data directories, built by the pinned ingest image or copied from a server export.

**Architecture:** `sdktool pin` stops reading role files. `sdktool fixtures` writes `test/fixtures/data/full/` (ingest runs into a bind-mounted `storage.dir`, or a clone of the enabled items of `--from <export>`), checks it through the pinned serve image, derives `data/partial/` without OVAL, and records manifest identities in `snapshot.json`. `sdktool snapshot-check` compares those identities with `expected.yaml`; `test/compose.yaml` mounts the two directories read-only into the two API instances.

**Tech Stack:** Go 1.27 (`tools/sdktool`, `gopkg.in/yaml.v3`, standard library), the host `sqlite3` CLI (export path only), Podman or Docker, Make, bash.

**Spec:** `docs/superpowers/specs/2026-12-08-sqlite-snapshot-v0.1.1-design.md`

## Global Constraints

- Work on branch `sqlite-snapshot-v0.1.1`; commits only, never push. Commit subjects start `sqlite-snapshot-v0.1.1: ` and end with the session's attribution lines.
- No edits to generated paths (`docs/PROJECT_STRUCTURE.md` lists them), `spec/upstream/`, `spec/spec.lock` or `spec/derived/` except through `make pin`, `make spec`, `make generate`, `make docs`, `make compat`, `make changelog`.
- `VERSION` stays `0.1.0`.
- No new Go module dependency in `tools/sdktool`.
- No ellipses in prose, comments or commit messages; ASCII file names.
- History keeps its wording: `docs/history/`, `docs/m0-findings.md`, earlier design docs and plans are not edited.
- Container commands work with rootless Podman and with Docker (`ENGINE`).
- `FROM` is read only: nothing under it is written, and copies are clones or plain copies, never hard links.
- Item paths under a data directory: `cve/<feed>`, `cpe/<feed>`, `oval/<family>-<release>` (SUSE: `oval/<sub-family>-<release>`, for example `oval/suse-enterprise-server-15`), `msrc/msrc`. Status files: `status/<source>.json`.
- Directory identity: SHA-256 (hex) of the manifest, one `<slash-separated relative path> <size in bytes>\n` line per regular file, sorted by path.
- MSRC pin moves to `0b4ca38ef81b450fbe185f0d14604eb267c37b02` (Task 10 only).

## Review Focus

1. A relative `FROM` (`make fixtures FROM=../vulnfeed/data`): resolved against the repository root, and `snapshot.json` records the absolute path. Test in Task 7.
2. An export holding older generations and items the settings disable: only enabled items' `CURRENT` and current generation are copied. Test in Task 7.
3. A previous build interrupted with Ctrl-C left `build/fixtures/`: the next build removes it before starting and still succeeds. Test in Task 6.
4. A copy or ingest failure part way through: no `test/fixtures/data/` and no `snapshot.json` remain, and `build/fixtures/` is removed. Test in Task 7 (copy) and Task 6 (ingest).
5. An `expected.yaml` still carrying the old `snapshot: fixtures:` key: `snapshot-check` fails naming `snapshot: full`, not a confusing hash mismatch. Test in Task 5.

---

### Task 1: Requirements and ADR-0022

**Files:**
- Modify: `docs/requirements/spec-pinning.md`
- Modify: `docs/requirements/integration-testing.md`
- Create: `docs/adr/0022-sqlite-data-directory-snapshots.md`
- Modify: `docs/adr/README.md`, `docs/adr/0014-local-pin-mode-for-development.md` (status line only), `docs/adr/0017-sdk-built-ingest-snapshot-and-local-integration-tests.md` (status line only)

**Interfaces:**
- Produces: the requirement and scenario titles every later test cites in a `// Scenario: <title>` comment.

- [ ] **Step 1: Edit `spec-pinning.md`**

  - "Pin records the release": drop "the SHA-256 of the role files copied to `spec/upstream/roles/`," from the requirement and "both role file hashes" from the scenario.
  - Replace "Pin copies the role files" with:

    ```
    ### Requirement: Pin keeps only the spec files
    `make pin` SHALL read no server file other than `api/openapi.yaml` and `api/openapi-3.0.yaml`, and when a pin is accepted it SHALL remove `spec/upstream/roles/` if an earlier pin left it.

    #### Scenario: Tag without role files
    - **GIVEN** the tagged commit has no `deploy/initdb/10-roles.sh` and no `deploy/sql/roles.sql`
    - **WHEN** `make pin` is run for that tag
    - **THEN** the pin is accepted and `spec/spec.lock` has no `roles` entry

    #### Scenario: Role files of an earlier pin
    - **GIVEN** `spec/upstream/roles/` exists from an earlier pin
    - **WHEN** `make pin TAG=v0.1.1` is accepted
    - **THEN** `spec/upstream/roles/` no longer exists
    ```
  - "Local pin reads a local server checkout": the requirement reads only `api/openapi.yaml` and `api/openapi-3.0.yaml`.
  - "Local pin records its source": drop "and of both role files" and "both role file hashes".
  - Scenario "Tag without a release": the tag becomes `v0.1.2`.

- [ ] **Step 2: Edit `integration-testing.md`**

  Purpose: "the local integration snapshot is built from the pinned `vulnfeed` images or from a server export". Replace or reword these requirements; keep the others unchanged.

  ```
  ### Requirement: Snapshot has a full and a partial data directory
  `make fixtures` SHALL build `test/fixtures/data/full/` from the items `test/fixtures/vulnfeed-config.yaml` enables, by running the ingest image recorded in `spec/spec.lock` for `cve`, `cpe`, `msrc` and `oval`, or, when `FROM=<dir>` is given, by copying those items from the server export in `<dir>`; and then `test/fixtures/data/partial/`, the full directory without its OVAL items and without `status/oval.json`.

  #### Scenario: First build from the ingest image
  - **GIVEN** no directory exists under `test/fixtures/data/`
  - **WHEN** `make fixtures` is run
  - **THEN** both directories exist
  - **AND** the git-ignored `test/fixtures/snapshot.json` holds both directory identities, the ingest image reference and the full instance's `listSources` answer

  #### Scenario: First build from an export
  - **GIVEN** no directory exists under `test/fixtures/data/` and `<dir>` holds every enabled item
  - **WHEN** `make fixtures FROM=<dir>` is run
  - **THEN** `test/fixtures/data/full/` holds each enabled item's `CURRENT` file and current generation and each enabled source's status file, and nothing else
  - **AND** `snapshot.json` records the absolute export path and, per item, the generation name, `schema_version`, `code_version`, `upstream_version` and `upstream_revision`
  - **AND** no file under `<dir>` changed

  #### Scenario: Partial directory
  - **WHEN** `make fixtures` has built the snapshot
  - **THEN** `test/fixtures/data/partial/` holds every file of `test/fixtures/data/full/` except those under `oval/` and `status/oval.json`

  (Keep "Local pin without an ingest image", with WHEN "`make fixtures` is run without `FROM`", and "No registry login for a private image".)

  ### Requirement: Export copies are checked first
  When `FROM` is given, `make fixtures` SHALL exit non-zero before writing under `test/fixtures/data/`, printing every problem, if the export lacks an enabled item's `CURRENT` file or the generation it names, if the generations of one source carry different `schema_version` values, if the `sqlite3` command is missing, or if the settings pin `sources.msrc.ref` to a commit SHA that differs from the MSRC generation's `upstream_revision`.

  #### Scenario: Missing item
  - **GIVEN** the export has no `oval/debian-12/CURRENT`
  - **WHEN** `make fixtures FROM=<dir>` is run
  - **THEN** it exits non-zero, names `oval/debian-12`, and no directory exists under `test/fixtures/data/`

  #### Scenario: Mixed schema versions
  - **GIVEN** the export's `cve/nvd` generation has `schema_version` 1 and its `cve/paloalto` generation has 2
  - **WHEN** `make fixtures FROM=<dir>` is run
  - **THEN** it exits non-zero and names both items with their versions

  #### Scenario: MSRC commit other than the pin
  - **GIVEN** the settings pin `sources.msrc.ref` to `be0cda9a1595f6a83bfaa57ca6efa47dbc52a506` and the export's MSRC generation has `upstream_revision` `0b4ca38ef81b450fbe185f0d14604eb267c37b02`
  - **WHEN** `make fixtures FROM=<dir>` is run
  - **THEN** it exits non-zero and prints both SHAs

  ### Requirement: Failed build keeps no snapshot
  If any item `test/fixtures/vulnfeed-config.yaml` enables is not `ok` when the build checks it through the pinned serve image, or any ingest run or copy fails, `make fixtures` SHALL exit non-zero, print the cause, and keep no directory under `test/fixtures/data/` and no `snapshot.json`.
  (Scenario "Upstream download failed": THEN "no directory exists under `test/fixtures/data/`".)

  ### Requirement: Snapshot is built once
  When either data directory already exists, `make fixtures` SHALL change no file and exit non-zero unless `REBUILD=1` is given.
  (Scenarios as today with "both data directories" for "both dumps".)

  ### Requirement: Fixture data directories
  The integration stack SHALL mount `test/fixtures/data/full/` read-only as the `storage.dir` of the full API instance and `test/fixtures/data/partial/` read-only as that of the partial API instance.
  (Scenario "Partial database" renamed "Partial data", same text.)

  ### Requirement: Ingest and serve share one settings file
  The snapshot build and both API instances of the integration stack SHALL read the same settings file, `test/fixtures/vulnfeed-config.yaml`.

  ### Requirement: Snapshot mismatch stops the suite
  If the identity of either local data directory differs from its identity under `snapshot:` (keys `full` and `partial`) in `test/fixtures/expected.yaml`, or either directory is missing or empty, `make test-integration` SHALL exit non-zero before starting the stack. A directory's identity is the SHA-256 of its manifest: one `<relative path> <size>` line per regular file, sorted by path.
  (Scenarios as today, with "identities" for "hashes"; "No snapshot yet" GIVEN "no data directory exists, or one is empty".)
  ```

  Remove "Edited role file stops the build". In "Readiness timeout", the scenario "Broken database connection" becomes "Unreadable data" with GIVEN "the partial API cannot read a generation in its data directory".

- [ ] **Step 3: Write ADR-0022 and the status lines**

  `docs/adr/0022-sqlite-data-directory-snapshots.md`, headings Context, Options, Decision, Consequences, Status `Accepted`, Date 2026-12-08, "Amends: ADR-0014, ADR-0017". Content: section 2 and section 3 of the spec (v0.1.1 storage, the three owner decisions with their alternatives), the manifest identity, `FROM` read only and never hard-linked, `(devel)` builds accepted and recorded, local-only and exact values unchanged. ADR-0014 and ADR-0017 status lines become `Accepted, amended by ADR-0022`; `docs/adr/README.md` gets row 0022 and the two amended statuses.

- [ ] **Step 4: Verify**

  Run: `rg -n 'roles|\.dump|PostgreSQL|database' docs/requirements/spec-pinning.md docs/requirements/integration-testing.md`
  Expected: no output.

- [ ] **Step 5: Commit** `sqlite-snapshot-v0.1.1: requirements and ADR-0022 for SQLite snapshots and v0.1.1`

---

### Task 2: Pin without role files

**Files:**
- Modify: `tools/sdktool/internal/lock/lock.go`, `tools/sdktool/internal/lock/lock_test.go`
- Modify: `tools/sdktool/internal/pin/pin.go`, `tools/sdktool/internal/pin/pin_test.go`
- Modify: `tools/sdktool/internal/fixtures/fixtures_test.go` (the `repo` helper and `TestEditedRoleFileStopsBeforeAnyContainer` only, so the package compiles)

**Interfaces:**
- Produces: `lock.Lock` without `Roles` (fields `Server`, `OpenAPI`, `OpenAPI30`, `Images`, `PinnedAt`); `lock.Verify(root string) error` checks the two spec files only.

- [ ] **Step 1: Write the failing tests**

  - `pin_test.go`: the `server` fake no longer serves `deploy/initdb/10-roles.sh` or `deploy/sql/roles.sql` (a request for either fails the fake). Delete `TestMissingRoleFileChangesNothing`. Add:
    - `// Scenario: Tag without role files` `TestPinReadsOnlySpecFiles`: an accepted release pin; `spec/spec.lock` contains no `roles:` line.
    - `// Scenario: Role files of an earlier pin` `TestPinRemovesEarlierRoleFiles`: write `spec/upstream/roles/roles.sql` before the pin; after it, `spec/upstream/roles` does not exist.
    - In `TestVersionMismatchChangesNothing`, pre-create `spec/upstream/roles/roles.sql` too and assert it still exists afterwards (a refused pin removes nothing).
  - `lock_test.go`: `TestReleaseLockRoundTripsInSpecOrder` expects no `roles` block; `TestVerifyNamesAnEditedFileAndBothHashes` edits `spec/upstream/openapi-3.0.yaml`.
  - `fixtures_test.go`: drop `Roles` from `repo`, delete `TestEditedRoleFileStopsBeforeAnyContainer`.

- [ ] **Step 2: Run to see them fail**

  Run: `cd tools/sdktool && go test ./internal/pin/ ./internal/lock/`
  Expected: FAIL: the fake refuses the role file reads, and the lock still marshals `roles`.

- [ ] **Step 3: Implement**

  Remove `Roles` and its type from `lock.go` and from `Verify`. In `pin.go`, `pinned` keeps only the two spec files; `commitStage` removes `spec/upstream/roles` (`os.RemoveAll`) after moving the staged files and before writing the lock. Update the package comments that mention role files.

- [ ] **Step 4: Run**

  Run: `make sdktool-check`
  Expected: PASS (vet, golangci-lint, every test).

- [ ] **Step 5: Commit** `sqlite-snapshot-v0.1.1: pin reads only the spec files`

---

### Task 3: Pin v0.1.1 and regenerate

**Files:** generated and pinned outputs only (`spec/`, `sdks/`, `docs/api/`, `README.md` compatibility table, `CHANGELOG.md`).

- [ ] **Step 1: Pin**

  Run: `make pin TAG=v0.1.1` (needs `podman login ghcr.io`; check first with `podman login --get-login ghcr.io`).
  Expected: exit 0; `spec/spec.lock` has `tag: v0.1.1`, commit `5dc2f2bbad55a6c1becfbdd471c38343c5602da5`, `info_version: "0.1.1"`, both image digests, no `roles`; `spec/upstream/roles/` gone; `build/breaking.txt` lists no breaking change; `CHANGELOG.md` gains `### API changes (server v0.1.1, from v0.1.0)` under `## Unreleased`.

- [ ] **Step 2: Regenerate**

  Run: `make generate && make build && make docs && make compat && make changelog`
  Expected: all exit 0. `git diff --stat sdks docs/api` shows only version strings (`0.1.0` to `0.1.1` in server version constants, user agent and spec version files) and the `/readyz` description where the docs show it. Anything else is a finding: stop and use superpowers:systematic-debugging.

- [ ] **Step 3: Verify**

  Run: `make spec-check generate-check test-contract`
  Expected: PASS.

- [ ] **Step 4: Commit** `sqlite-snapshot-v0.1.1: pin vulnfeed v0.1.1 and regenerate`

---

### Task 4: Settings items and directory manifest

**Files:**
- Create: `tools/sdktool/internal/fixtures/settings.go`, `settings_test.go`
- Create: `tools/sdktool/internal/fixtures/manifest.go`, `manifest_test.go`

**Interfaces:**
- Produces:
  - `type Item struct{ Source, Name string }` with `func (i Item) Path() string` (`"cve/nvd"`, `"oval/debian-12"`, `"msrc/msrc"`).
  - `type Config struct{ Items []Item; MSRCRef string }`; `func ReadSettings(path string) (Config, error)`: items in source order `cve`, `cpe`, `oval`, `msrc`, then the settings file's order.
  - `func Manifest(dir string) (string, error)`: the identity in Global Constraints; error when `dir` is missing or holds no regular file.

- [ ] **Step 1: Write the failing tests**

  - `TestReadSettingsOfTheFixtureFile`: on a copy of today's `test/fixtures/vulnfeed-config.yaml`, `Items` paths are exactly `cve/nvd`, `cve/paloalto`, `cpe/nvd`, `oval/debian-12`, `msrc/msrc` and `MSRCRef` is `be0cda9a1595f6a83bfaa57ca6efa47dbc52a506`.
  - `TestReadSettingsSuseSubFamilies`: `suse: {suse-enterprise-server: ["15", "12"], opensuse-leap: ["16.0"]}` gives `oval/suse-enterprise-server-15`, `oval/suse-enterprise-server-12`, `oval/opensuse-leap-16.0`.
  - `TestReadSettingsMsrcDisabled`: `msrc: {enabled: false}` gives no `msrc/msrc`.
  - `TestManifestIsPathAndSizeSorted`: files `b/x` ("12") and `a` ("1") give `sha256("a 1\nb/x 2\n")`.
  - `TestManifestChangesWithAGenerationName`: renaming a file changes the identity.
  - `TestManifestOfMissingOrEmptyDirIsAnError`.

- [ ] **Step 2: Run** `cd tools/sdktool && go test ./internal/fixtures/ -run 'Settings|Manifest'`. Expected: FAIL, undefined names.

- [ ] **Step 3: Implement** both files. `ReadSettings` decodes `sources` with `yaml.v3` into `cve`/`cpe` `map[string]bool`, `oval` `map[string]yaml.Node` (a sequence is releases, a mapping is sub-families), `msrc` `{enabled bool, ref string}`. Keep file order by decoding mappings as `yaml.Node`. `Manifest` uses `filepath.WalkDir`, skips non-regular entries.

- [ ] **Step 4: Run** the same command. Expected: PASS.

- [ ] **Step 5: Commit** `sqlite-snapshot-v0.1.1: settings items and directory manifest`

---

### Task 5: snapshot-check on data directories

**Files:**
- Modify: `tools/sdktool/internal/snapshot/snapshot.go`, `snapshot_test.go`
- Modify: `tools/sdktool/internal/fixtures/fixtures.go` (constants only)

**Interfaces:**
- Consumes: `fixtures.Manifest`.
- Produces: constants in `fixtures`: `DataDir = "test/fixtures/data"`, `FullDir = "test/fixtures/data/full"`, `PartialDir = "test/fixtures/data/partial"`; `Snapshot` stays `"snapshot.json"` under `Dir`. `snapshot.Check(root string) error` keyed `full` and `partial`.

- [ ] **Step 1: Write the failing tests** (rewrite `snapshot_test.go`; `repo` writes one file in each directory and an `expected.yaml` with both manifests)
  - `// Scenario: Matching snapshot` passes.
  - `// Scenario: No snapshot yet` missing directory, and an empty `data/partial/`: error contains `make fixtures`.
  - `// Scenario: Snapshot rebuilt since expected values were written`: renaming a file in `data/full/` fails with both identities, `expected.yaml` and `snapshot:`, and not the partial identity.
  - `TestOldSnapshotKeyNamesTheNewKey`: `expected.yaml` with only `snapshot: {fixtures: x, partial: y}` fails with `snapshot: full`.

- [ ] **Step 2: Run** `cd tools/sdktool && go test ./internal/snapshot/`. Expected: FAIL.

- [ ] **Step 3: Implement** `Check` over the two directories with `fixtures.Manifest`; the missing-key message is `has no snapshot: full identity` (or `partial`).

- [ ] **Step 4: Run** the same. Expected: PASS.

- [ ] **Step 5: Commit** `sqlite-snapshot-v0.1.1: snapshot-check compares data directory identities`

---

### Task 6: `make fixtures` with the pinned ingest image, no PostgreSQL

**Files:**
- Modify: `tools/sdktool/internal/fixtures/fixtures.go` (rewrite the build), `fixtures_test.go` (rewrite)
- Create: `tools/sdktool/internal/fixtures/copy.go`, `copy_test.go`
- Modify: `tools/sdktool/main.go` (`fixturesCmd`), `Makefile` (`fixtures` target), `tools/versions.env` (drop `POSTGRES_IMAGE`, `POSTGRES_DIGEST`)

**Interfaces:**
- Consumes: `ReadSettings`, `Item.Path`, `Manifest`, `FullDir`, `PartialDir`, `lock.Read`, `lock.Verify`, `images.Ensure`.
- Produces:
  - `type Options struct { Root, Engine, From string; Rebuild bool; Out io.Writer; Sleep func(time.Duration); Get func(url string) (int, []byte, error); Copy func(src, dst string) error }`. `Copy` defaults to `cloneFile`.
  - `func cloneFile(src, dst string) error`: `cp -c` on darwin, `cp --reflink=auto` on linux, falling back to a plain copy (mode 0644) when that fails or on other systems; never a hard link.
  - `func derivePartial(full, partial string, copy func(src, dst string) error) error`.
  - `func copyTree(src, dst string, keep func(rel string) bool, copy func(src, dst string) error) error`, used by `derivePartial` and by Task 7.
  - `snapshot.json` shape: `{"full", "partial", "builtBy": "ingest"|"export", "image"?, "from"?, "items": [{"item", "generation", "schemaVersion"?, "codeVersion"?, "upstreamVersion"?, "upstreamRevision"?}], "sources"}`.

- [ ] **Step 1: Write the failing tests** (rewrite `fixtures_test.go`; keep the `runner` fake; `repo` writes a release lock, the settings file with the five fixture items, no PostgreSQL files; add an `effect func(line string)` field to `rule`, run when the rule matches, so a `podman run --rm --name vulnfeed-sdk-fixtures-ingest-<src>` rule writes a `CURRENT` file, a generation and `status/<src>.json` for that source's items into `build/fixtures/full/`)
  - `// Scenario: First build from the ingest image` `TestIngestBuildRunsStepsInOrder`: calls in order ingest `cve`, `cpe`, `msrc`, `oval`, then `--name vulnfeed-sdk-fixtures-serve`; no `network create`, no PostgreSQL image, no `pg_`. Each ingest call contains `/var/lib/vulnfeed` without `:ro`, `-e VULNFEED_STORAGE_DIR=/var/lib/vulnfeed`, `--userns=keep-id:uid=65532,gid=65532` (engine `podman`) and `ingest --config=/etc/vulnfeed/config.yaml <src>`; the serve call mounts `/var/lib/vulnfeed:ro`. Afterwards `data/full/` and `data/partial/` exist, `snapshot.json` has `builtBy` `ingest`, `image` the ingest reference, `full` equal to `Manifest(data/full)`, one item record per enabled item with its generation name, and `sources`.
  - `TestDockerIngestRunsAsTheCaller`: engine `docker` gives `--user <uid>:<gid>` and `-e HOME=/tmp` instead of `--userns`.
  - `// Scenario: Partial directory` `TestDerivePartialDropsOval`: from a tree with `cve/nvd/CURRENT`, `oval/debian-12/CURRENT`, `status/cve.json`, `status/oval.json`, the partial holds `cve/nvd/CURRENT` and `status/cve.json` only.
  - `// Scenario: Existing snapshot`, `// Scenario: Deliberate rebuild`, `// Scenario: Local pin without an ingest image`, `// Scenario: No registry login for a private image`: as today, on `data/full/` instead of dumps; the rebuild leaves `expected.yaml` unchanged.
  - `// Scenario: Upstream download failed`: an `unavailable` item leaves no `test/fixtures/data/`, no `snapshot.json`, no `build/fixtures/`.
  - `TestFailedIngestKeepsNothing`: the `cpe` ingest fails; no OVAL ingest runs; nothing under `test/fixtures/data/`; `build/fixtures/` removed; containers removed (`cleanedUp`).
  - `TestStaleWorkDirIsReplaced` (Review Focus 3): a leftover `build/fixtures/full/cve/nvd/old.sqlite` is gone after a successful build and absent from `data/full/`.
  - `copy_test.go`: `TestCloneFileCopiesContent` (content and size equal, and `os.SameFile` is false on the result, so it is not a hard link).

- [ ] **Step 2: Run** `cd tools/sdktool && go test ./internal/fixtures/`. Expected: FAIL.

- [ ] **Step 3: Implement**

  Work directory `build/fixtures/` (removed at start and on every exit path) holding `full/` and `partial/`. Order: preconditions (existing snapshot, `lock.Verify`, settings file, image refs, `images.Ensure` for ingest and serve), remove the old snapshot when `Rebuild`, ingest the four sources into `build/fixtures/full`, serve check on it (today's `checkSources` without network or DSN, plus the read-only mount and `VULNFEED_STORAGE_DIR`), `derivePartial`, read each enabled item's `CURRENT` for the item records, rename both into `FullDir` and `PartialDir`, write `snapshot.json`. `cleanup` removes the serve and ingest containers only. `fixturesCmd`: synopsis `fixtures [--engine <engine>] [--from <dir>] [--rebuild]`, no `--postgres`. Makefile: `$(SDKTOOL) fixtures --engine $(ENGINE)$(if $(FROM), --from "$(FROM)")$(if $(filter 1,$(REBUILD)), --rebuild)` and its help line mentions `FROM=<export dir>`. Until Task 7, a non-empty `From` returns `cli.Fail(sub, "--from", "not implemented")`.

- [ ] **Step 4: Run** `make sdktool-check images-check`. Expected: PASS.

- [ ] **Step 5: Commit** `sqlite-snapshot-v0.1.1: fixtures ingest into a data directory without PostgreSQL`

---

### Task 7: `make fixtures FROM=<export>`

**Files:**
- Create: `tools/sdktool/internal/fixtures/export.go`, `export_test.go`
- Modify: `tools/sdktool/internal/fixtures/fixtures.go` (dispatch on `From`)

**Interfaces:**
- Consumes: `ReadSettings`, `copyTree`, `derivePartial`, the serve check and snapshot writing from Task 6.
- Produces: `type meta struct{ SchemaVersion int; CodeVersion, UpstreamVersion, UpstreamRevision string }`; `func readMeta(r run.Runner, path string) (meta, error)` runs `sqlite3 -json "file:<abs path>?mode=ro&immutable=1" "select schema_version, code_version, upstream_version, upstream_revision from meta"` and decodes the one-row array.

- [ ] **Step 1: Write the failing tests** (an `export(t)` helper builds a temp export with the five fixture items, one generation each, an older extra generation in `cve/nvd`, a disabled item `cve/mitre`, and `status/{cve,cpe,oval,msrc}.json`; the runner answers `sqlite3 -version` and each `sqlite3 -json` call with a meta row, MSRC's `upstream_revision` equal to the settings' ref)
  - `// Scenario: First build from an export` `TestExportBuildCopiesOnlyEnabledItems` (Review Focus 2): `data/full/` holds the five `CURRENT` files, five current generations and four status files and nothing else (no older generation, no `cve/mitre`); no ingest container runs; the serve check runs; `snapshot.json` has `builtBy` `export`, `from` the absolute export path and per-item meta; a manifest of the export taken before equals one taken after.
  - `TestRelativeFromIsRecordedAbsolute` (Review Focus 1): `From: "../export"` relative to `Root` succeeds and records the absolute path.
  - `// Scenario: Missing item`: no `oval/debian-12/CURRENT`; error names `oval/debian-12`; no `sqlite3 -json` call, no container, nothing under `test/fixtures/data/`.
  - `TestCurrentNamesAMissingGeneration`: error names the item and the generation.
  - `// Scenario: Mixed schema versions`: error names `cve/nvd` with 1 and `cve/paloalto` with 2.
  - `// Scenario: MSRC commit other than the pin`: error contains both SHAs; nothing copied.
  - `TestMissingSqlite3IsNamed`: `sqlite3 -version` fails; error names `sqlite3`.
  - `TestDevelBuildsAreAcceptedAndPrinted`: `code_version` `(devel)` succeeds and `Out` has a line naming `(devel)`.
  - `TestCopyFailureKeepsNothing` (Review Focus 4): `Copy` fails on its third call; error returned; no `test/fixtures/data/`, no `snapshot.json`, no `build/fixtures/`.
  - `// Scenario: Local pin without an ingest image` complement `TestExportNeedsNoIngestImage`: a local lock with only a serve image succeeds with `From`.

- [ ] **Step 2: Run** `cd tools/sdktool && go test ./internal/fixtures/ -run 'Export|From|Missing|Mixed|MSRC|Sqlite|Devel|Copy'`. Expected: FAIL.

- [ ] **Step 3: Implement** in this order: resolve `From` against `Root`, require it to be a directory, `sqlite3 -version`, for every enabled item read `CURRENT` and stat the generation (collect every problem), `readMeta` per generation, group `schema_version` by source, MSRC check when `MSRCRef` matches `^[0-9a-f]{40}$`, print code versions; only then `copyTree` the items and status files into `build/fixtures/full`, then the shared steps from Task 6. `images.Ensure` runs for the serve image only.

- [ ] **Step 4: Run** `make sdktool-check`. Expected: PASS.

- [ ] **Step 5: Commit** `sqlite-snapshot-v0.1.1: fixtures copy the enabled items of a server export`

---

### Task 8: Integration stack on data directories

**Files:**
- Modify: `test/compose.yaml`, `test/stack.sh`, `.gitignore` (`test/fixtures/*.dump` becomes `test/fixtures/data/`)
- Delete: `test/postgres/`
- Modify: `tools/sdktool/repocheck/stack_test.go`

- [ ] **Step 1: Write the failing tests** in `stack_test.go`
  - `composeServices` requires exactly `api` and `api-partial`.
  - `// Scenario: Partial data` `TestComposeMountsTheDataDirectoriesReadOnly`: `api` has volume `./fixtures/data/full:/var/lib/vulnfeed:ro`, `api-partial` `./fixtures/data/partial:/var/lib/vulnfeed:ro`, both `VULNFEED_STORAGE_DIR: /var/lib/vulnfeed`, no `VULNFEED_DATABASE_*` key, no `depends_on`; `fixtures.FullDir` and `fixtures.PartialDir` are the paths the volumes name.
  - `TestComposeSharesTheFixtureSettingsAndDatabases` becomes `TestComposeSharesTheFixtureSettings` without the DSN and init script checks.
  - `TestStackStartsThePinnedServeImage`: `test/stack.sh` contains no `POSTGRES`.

- [ ] **Step 2: Run** `cd tools/sdktool && go test ./repocheck/ -run 'Compose|Stack'`. Expected: FAIL.

- [ ] **Step 3: Implement** the compose and script changes (spec 6.7): no `postgres` service; the start line reads `stack: starting <image> on the local snapshot`; the summary prints readiness time only. Remove `test/postgres/` with `git rm -r`.

- [ ] **Step 4: Run** `make sdktool-check`. Expected: PASS.

- [ ] **Step 5: Commit** `sqlite-snapshot-v0.1.1: integration stack mounts the data directories`

---

### Task 9: Design docs and handwritten docs

**Files:**
- Modify: `docs/specs/SPEC-001-spec-pipeline.md` (pin and lock format), `docs/specs/SPEC-003-testing.md` (sections 4.4, 4.4a, 4.5)
- Modify: `README.md` (lede), `docs/asciidoc/includes/intro.adoc`, `tests/README.md`, `docs/PROJECT_STRUCTURE.md`, `DEPENDENCIES.md`, `CLAUDE.md` (the `make fixtures` and `make pin` rows only)

- [ ] **Step 1: Edit**
  - Lede and intro: the server collects the data "into SQLite files it manages" instead of "into PostgreSQL".
  - SPEC-001: lock format without `roles`, pin reads two files. SPEC-003: the snapshot layout of spec 6.2, both build paths, identity, the stack without PostgreSQL.
  - `tests/README.md`: the snapshot and stack paragraphs for both paths; drop the PostgreSQL restore timing (Task 10 adds the new measurement).
  - `PROJECT_STRUCTURE.md`: `test/fixtures/data/` (ignored), no `test/postgres/`, no `spec/upstream/roles/`.
  - `DEPENDENCIES.md`: "Last reviewed: 2026-12-08 (vulnfeed v0.1.1)"; drop the PostgreSQL image line; Local prerequisites gain `sqlite3` (for `make fixtures FROM=`; macOS ships it, Debian package `sqlite3`); recommended server work gains "release notes for each release, naming storage changes such as v0.1.1's move to SQLite".
  - `CLAUDE.md`: `make fixtures` row: "Build the local integration snapshot (ADR-0017, ADR-0022) with the pinned ingest image, or `FROM=<export dir>` to copy from a server export; `REBUILD=1` replaces one".

- [ ] **Step 2: Run** `make docs changelog && make docs-check release-files`. Expected: PASS; `CHANGELOG.md` Unreleased Tooling gains `PostgreSQL removed`.

- [ ] **Step 3: Verify** `rg -n -i 'postgres' --glob '!docs/history/**' --glob '!docs/m0-findings.md' --glob '!docs/superpowers/**' --glob '!sdks/**' --glob '!CHANGELOG.md' --glob '!docs/adr/**'`. Expected: no line except `tools/sdktool/internal/release/changelog.go` (the Tooling name map) and `imagecheck_test.go` (a parser sample).

- [ ] **Step 4: Commit** `sqlite-snapshot-v0.1.1: docs describe SQLite snapshots and vulnfeed v0.1.1`

---

### Task 10: Snapshot from the owner's export and refreshed expected values

**Files:**
- Modify: `test/fixtures/vulnfeed-config.yaml` (`sources.msrc.ref`), `test/fixtures/expected.yaml`, `tests/README.md` (measured times)

- [ ] **Step 1: Move the MSRC pin** to `0b4ca38ef81b450fbe185f0d14604eb267c37b02`, with the comment naming `vulsio/windows-vuln-feed` `main` on 2026-12-08.

- [ ] **Step 2: Build**
  Run: `time make fixtures FROM=/Users/dylan/dev/claude/lab/vf/vulnfeed/data`
  Expected: exit 0, one `(devel)` line, `test/fixtures/data/full` about 4 GB as reported by `du -sh`, `snapshot.json` written. A failure here is a finding: superpowers:systematic-debugging.

- [ ] **Step 3: Write the identities** from `snapshot.json` into `expected.yaml` under `snapshot:` as `full` and `partial`; update the header comment (directories, `make fixtures REBUILD=1`).

- [ ] **Step 4: Run** `make test-integration LANG=go`.
  Expected: the stack starts without PostgreSQL. For each failing scenario, query the running data with `test/stack.sh sh -c 'curl -s "$VULNFEED_URL/<path>"'` and correct only the value in `expected.yaml` the new data no longer supports, in the same file; never change a test. Repeat until PASS.

- [ ] **Step 5: Run** `make test-integration` (all five SDKs and examples). Expected: PASS.

- [ ] **Step 6: Record** in `tests/README.md` the measured `make fixtures FROM=` time and directory sizes and the stack's readiness time.

- [ ] **Step 7: Commit** `sqlite-snapshot-v0.1.1: snapshot from the 2026-12-08 export; expected values refreshed`

---

### Task 11: Verification

- [ ] **Step 1:** superpowers:requesting-code-review on the branch diff from `staging`, then superpowers:receiving-code-review.
- [ ] **Step 2:** `make check` (with `CI` unset). Expected: PASS.
- [ ] **Step 3:** `make generate docs compat changelog && git status --porcelain`. Expected: empty.
- [ ] **Step 4:** superpowers:finishing-a-development-branch, choosing to keep the branch: commits stay on `sqlite-snapshot-v0.1.1`; the owner pushes and opens the pull request against `staging`.
