# spec-pinning

## Purpose

Defines how the server's spec is taken as the single input for every generated output, from the server beside the SDK in the monorepo (workspace intake, MR-SDK-020) or from one tagged `d-bryan/vulnfeed` release, and what the lock records about its spec files, its version and its source. A release pin also records the server's images; a workspace intake records none.

## Requirements

### Requirement: Workspace intake reads the server beside the SDK
`make spec-intake` SHALL read `openapi.yaml` and `openapi-3.0.yaml` from `../server/api/`, the server's API directory in the same checkout as the SDK, and the version from `../VERSION`, each from the working tree, or as committed at `HEAD` when `FROM_HEAD=1` is set; it SHALL apply the subset rules of a release pin, write the breaking change comparison of a release pin, call no registry, and then run `make spec` and exit with its result. It SHALL NOT compare the spec's `info.version` with the server version (MR-SDK-020).

#### Scenario: Workspace intake runs the spec pipeline
- **GIVEN** the server's spec files under `../server/api/` pass the subset rules
- **WHEN** `make spec-intake` is run
- **THEN** both files under `spec/upstream/` are byte identical to the server's files
- **AND** `make spec` runs and its exit code is the exit code of `make spec-intake`

#### Scenario: Intake from HEAD ignores uncommitted edits
- **GIVEN** `../server/api/openapi-3.0.yaml` has uncommitted edits
- **WHEN** `make spec-intake FROM_HEAD=1` is run
- **THEN** the pinned file is the version committed at `HEAD`, not the working copy

### Requirement: Workspace intake records its source
When the spec files of the workspace are accepted, `make spec-intake` SHALL write `spec/spec.lock` with source `workspace`; as `commit`, the last commit that changed either spec file (not `HEAD`: a committed lock cannot name the commit that holds it); as `version`, `v` and the content of `../VERSION`; as `tag`, that version, plus `+` and the first seven characters of `commit` when the tag `v<VERSION>` exists and the spec files at it are not the files at `commit`; `dirty: true` and a tag ending in `-dirty` (with `+` and the first seven characters of `commit` before it, when the tag has none) when the working tree files differ from `commit`; as `pinned_at`, the date of `commit`; the SHA-256, path and `info.version` of a release pin; and no `images`. It SHALL fail naming `../VERSION` when that file is missing or does not hold `X.Y.Z`. When the previous lock is a workspace lock, the breaking change comparison and the API changes SHALL be taken against the spec at that lock's commit; a dirty intake SHALL add no API changes entry.

#### Scenario: Workspace intake records its source
- **GIVEN** `../VERSION` holds `0.5.0` and the tag `v0.5.0` does not exist
- **WHEN** `make spec-intake` finishes
- **THEN** `spec/spec.lock` holds source `workspace`, version `v0.5.0`, tag `v0.5.0`, both spec hashes and the `info.version`, and no `images`

#### Scenario: Workspace intake records the last commit that changed the spec
- **GIVEN** the last commit that changed `../server/api/openapi.yaml` or `../server/api/openapi-3.0.yaml` is not `HEAD`
- **WHEN** `make spec-intake` finishes
- **THEN** `spec/spec.lock` records that commit, not `HEAD`

#### Scenario: Released server spec
- **GIVEN** `../VERSION` holds `0.5.0`, the tag `v0.5.0` exists, and its spec files are the files of the last commit that changed them
- **WHEN** `make spec-intake` finishes
- **THEN** `spec/spec.lock` records tag `v0.5.0`, the same bytes as before the tag existed

#### Scenario: Spec changed after the release tag
- **GIVEN** `../VERSION` holds `0.5.0`, the tag `v0.5.0` exists, and a later commit changed the spec files
- **WHEN** `make spec-intake` finishes
- **THEN** `spec/spec.lock` records tag `v0.5.0+<short commit>`

#### Scenario: Version file is not a version
- **GIVEN** `../VERSION` is missing, or holds `v0.5.0` or `0.5`
- **WHEN** `make spec-intake` is run
- **THEN** it exits non-zero naming `../VERSION` and changes no committed file

#### Scenario: Uncommitted server edits are marked dirty
- **GIVEN** `../server/api/openapi-3.0.yaml` has uncommitted edits
- **WHEN** `make spec-intake` finishes
- **THEN** the pinned file is the working copy and `spec/spec.lock` records `dirty: true` and a tag ending in `-dirty`

#### Scenario: Repeated intake of an unchanged spec
- **GIVEN** a workspace intake was committed and only files outside `../server/api/` changed since
- **WHEN** `make spec-intake` is run again
- **THEN** no committed file changes

#### Scenario: Changed server spec
- **GIVEN** a commit changed `../server/api/openapi.yaml` after the last intake
- **WHEN** `make spec-intake` is run
- **THEN** `spec/spec.lock` records the new commit, and `CHANGELOG.md` is unchanged

#### Scenario: Dirty intake, then the committed spec
- **GIVEN** `make spec-intake` ran on an uncommitted edit of `../server/api/openapi.yaml`, and the edit was then committed
- **WHEN** `make spec-intake` is run again
- **THEN** the breaking change report is taken against the spec at the commit of the lock before the dirty run, and `spec/spec.lock` records a tag without `-dirty`

#### Scenario: Spec change merged without fast-forward
- **GIVEN** a branch commit changed `../server/api/openapi.yaml` and was merged with `--no-ff` onto a line that did not
- **WHEN** `make spec-intake` is run after the merge
- **THEN** `spec/spec.lock` records the branch commit, and no committed file changes from the intake made on the branch

### Requirement: Pin reads the release's spec files
`make pin TAG=<tag>`, kept only to rebuild an SDK from an old server release (ADR-0025), SHALL require the GitHub release `<tag>` of `d-bryan/vulnfeed` to exist and read `api/openapi.yaml` and `api/openapi-3.0.yaml` from the commit that tag points to. CI refuses the lock it writes; `make spec-intake` is the intake.

#### Scenario: Existing release tag
- **GIVEN** release `v0.1.0` of `d-bryan/vulnfeed` exists
- **WHEN** `make pin TAG=v0.1.0` is run
- **THEN** both spec files are read at the tagged commit
- **AND** `api/openapi.yaml` is checked against the subset rules

#### Scenario: Unknown release tag
- **GIVEN** no release `v9.9.9` exists
- **WHEN** `make pin TAG=v9.9.9` is run
- **THEN** it exits non-zero, names the tag and changes no committed file

#### Scenario: Tag without a release
- **GIVEN** the tag `v0.1.2` exists in `d-bryan/vulnfeed` but has no GitHub release
- **WHEN** `make pin TAG=v0.1.2` is run
- **THEN** it exits non-zero, prints that the tag has no release and changes no committed file

### Requirement: Pin records the release
When the spec files of a release are accepted, `make pin` SHALL write `spec/spec.lock` with source `release`, the server tag, its commit SHA, the SHA-256 and path of both spec files, the spec's `info.version`, and the digests of `ghcr.io/d-bryan/vulnfeed` and `ghcr.io/d-bryan/vulnfeed-ingest` for that tag. Where the tag resolves to a multi-platform index, the recorded digest SHALL be the index's, never the manifest of the platform the container engine pulled.

#### Scenario: Accepted spec
- **GIVEN** the spec for `v0.1.0` passes the subset rules
- **WHEN** `make pin TAG=v0.1.0` finishes
- **THEN** `spec/spec.lock` holds source `release`, the tag, the commit SHA, both spec hashes, the `info.version` and both image digests
- **AND** `spec/upstream/openapi.yaml` and `spec/upstream/openapi-3.0.yaml` are byte identical to the files at the tagged commit

#### Scenario: Multi-platform image
- **GIVEN** the tag's images are multi-platform indexes and the container engine pulls the manifest of its own platform
- **WHEN** `make pin` is run for that tag
- **THEN** `spec/spec.lock` records the digest of each index, so the pin resolves to the right image on every platform the index offers

#### Scenario: Image missing for the tag
- **GIVEN** `ghcr.io/d-bryan/vulnfeed-ingest` has no image for the tag's version
- **WHEN** `make pin` is run for that tag
- **THEN** it exits non-zero, names the image and the version, and changes no committed file

#### Scenario: Public images need no login
- **GIVEN** the container engine has no login for `ghcr.io`, where the server's images are public
- **WHEN** `make pin TAG=v0.1.1` is run
- **THEN** both images are pulled anonymously and their digests recorded

#### Scenario: Registry refuses an anonymous pull
- **GIVEN** the container engine has no login for `ghcr.io` and the registry refuses an anonymous pull, as it does for a fork whose images are private
- **WHEN** `make pin TAG=v0.1.0` is run
- **THEN** it exits non-zero, names `ghcr.io`, says the registry refused the pull, prints `podman login ghcr.io` as the fix for private images, and changes no committed file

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

### Requirement: Pin refuses a version mismatch
If the `info.version` of `api/openapi.yaml` differs from the tag without its leading `v`, `make pin` SHALL exit non-zero, print both values and change no committed file.

#### Scenario: Spec version behind the tag
- **GIVEN** tag `v0.2.0` whose `api/openapi.yaml` declares `info.version` `0.1.0`
- **WHEN** `make pin TAG=v0.2.0` is run
- **THEN** it exits non-zero and prints `v0.2.0` and `0.1.0`
- **AND** `spec/spec.lock` is unchanged

#### Scenario: Matching version
- **GIVEN** tag `v0.1.0` whose `api/openapi.yaml` declares `info.version` `0.1.0`
- **WHEN** `make pin TAG=v0.1.0` is run
- **THEN** the version check passes

### Requirement: CI accepts only a workspace intake
When the environment variable `CI` is `true`, `make check` SHALL exit non-zero, printing the source and the tag, if `spec/spec.lock` records a source other than `workspace` (`release` or `local`), or records `dirty: true` (ADR-0025, amending ADR-0014).

#### Scenario: Workspace lock in CI
- **GIVEN** `spec/spec.lock` records source `workspace` without `dirty`
- **WHEN** `make check` runs with `CI=true`
- **THEN** the source check passes

#### Scenario: Release or local lock in CI
- **GIVEN** `spec/spec.lock` records source `release` or `local`
- **WHEN** `make check` runs with `CI=true`
- **THEN** it exits non-zero and prints the source, the tag, and that only a workspace intake is accepted

#### Scenario: Dirty workspace lock in CI
- **GIVEN** `spec/spec.lock` records source `workspace` and `dirty: true`
- **WHEN** `make check` runs with `CI=true`
- **THEN** it exits non-zero and prints that the intake is dirty

#### Scenario: Any lock on a development machine
- **GIVEN** `spec/spec.lock` records any source
- **WHEN** `make check` runs with `CI` unset
- **THEN** the source check passes

### Requirement: Rejected spec changes nothing
If the pinned `api/openapi.yaml` breaks any subset rule, `make pin` SHALL exit non-zero, print each broken rule with its JSON Pointer, and leave every committed file unchanged.

#### Scenario: Operation without a tag
- **GIVEN** the release spec has an operation with no tag
- **WHEN** `make pin` is run for that release
- **THEN** it exits non-zero and prints the rule and the operation's JSON Pointer
- **AND** `spec/spec.lock` and both files under `spec/upstream/` are unchanged

#### Scenario: Warnings alone do not reject
- **GIVEN** the release spec breaks no subset rule but triggers a `spectral:oas` finding of severity `warn`
- **WHEN** `make pin` is run for that release
- **THEN** it prints the warning and accepts the spec

### Requirement: Pin reports breaking changes
When a previous `spec/upstream/openapi.yaml` exists, `make pin` SHALL write the breaking change comparison between the old and the new spec to `build/breaking.txt`.

#### Scenario: Removed endpoint
- **GIVEN** the pinned spec has an endpoint that the new release removes
- **WHEN** `make pin` is run for the new release
- **THEN** `build/breaking.txt` lists the removed endpoint as a breaking change

#### Scenario: First pin
- **GIVEN** no `spec/upstream/openapi.yaml` exists
- **WHEN** `make pin` is run
- **THEN** no breaking change comparison is written

### Requirement: Pin leaves the changelog alone
`make pin` and `make spec-intake` SHALL NOT write `CHANGELOG.md`, which is the repository's root file (ADR-0028).

#### Scenario: New endpoint
- **GIVEN** the new spec adds an endpoint
- **WHEN** `make pin` or `make spec-intake` is run
- **THEN** `CHANGELOG.md` is unchanged and `build/breaking.txt` holds the breaking change report

### Requirement: A lock without images is valid
`make spec`, `make lock-source` and `make compat` SHALL accept a `spec/spec.lock` that has no `images` entry, as a workspace intake writes it; only `make pin` records images.

#### Scenario: Workspace lock without images
- **GIVEN** `spec/spec.lock` has source `workspace` and no `images`
- **WHEN** `make spec`, `make lock-source CI=true` and `make compat` are run
- **THEN** each exits zero

### Requirement: Pin runs the spec pipeline
After writing `spec/spec.lock`, `make pin` SHALL run `make spec` and exit with its result.

#### Scenario: Pipeline after pin
- **GIVEN** `make pin` accepted a new spec
- **WHEN** it has written `spec/spec.lock`
- **THEN** `make spec` runs and its exit code is the exit code of `make pin`
