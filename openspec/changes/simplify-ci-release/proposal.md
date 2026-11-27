# Proposal

## Why

The owner wants CI to do four things only (2026-11-27): lint, then run the unit tests, build the container images and publish them to GitHub, and run goreleaser and publish its release to GitHub. (Lint was added back after the first plan, owner decision O4.) CI must not set up a database. Today `.github/workflows/ci.yml` runs eight jobs, two of which start PostgreSQL (`integration` through testcontainers, `e2e` through compose), and publishes nothing.

## What Changes

- **`ci.yml` keeps four jobs**:
  - `lint`: golangci-lint at the version pinned in `tools/golangci-lint/go.mod`, first on every event (owner decision O4).
  - `test`: after `lint`, `go test -race ./...`. The unit tests need no database: every testcontainers test is behind the `integration` build tag (checked 2026-11-27). Runs on pull requests into `staging` and on pushes to `staging` and `master`, as today.
  - `images`: on a version tag (`v*`) only, after `test`, builds the `serve` and `ingest` images from the `Dockerfile` for `linux/amd64` and `linux/arm64` and pushes them to GHCR as `ghcr.io/<owner>/vulnfeed` and `ghcr.io/<owner>/vulnfeed-ingest`, tagged with the version (`0.1.0`) and its minor (`0.1`), never `latest` (owner decisions O1, O2).
  - `release`: on a version tag only, after `test`, runs the pinned goreleaser, which creates the GitHub release with the six archives and `checksums.txt` (O1).
- **Removed from CI**: `integration`, `e2e`, `spec` (TEST-005), `breaking-change` (TEST-006), `secret-scan`, `openspec`, and the extra steps the old `lint` job carried (`go mod tidy -diff`, `go mod verify`, the Claude Code hook tests). They stay local (owner decision O3): `make check` already runs the hook tests, the spec diff, tidiness, OpenSpec validation and the secret scan, and gains `make api-breaking` (TEST-006). Integration and e2e stay `make test-integration` and `make e2e`. The pre-commit hook is unchanged.
- **`Dockerfile`**: the build stage runs on the build platform and cross-compiles for each target platform, so a multi-arch build runs only the `ingest` stage's package install under emulation.
- **`.goreleaser.yml`**: `release.disable` becomes a template, true locally (no remote) and false in GitHub Actions.
- **`CONTRIBUTING.md`, `CLAUDE.md`**: the required checks are `lint` and `test`; releases come from tags.

## Design IDs

- TEST-005 and TEST-006 (NFR-001): **changed**, from CI to local checks (`make check`). The `api-contract` requirement "Committed spec is current" is modified.
- CON-006: the branch flow stays; its CI now runs only `lint` and `test` on branches.
- Phase 4's gate ("All CI checks in `09-VALIDATION-PLAN.md` green; tag v0.1.0"): its CI part shrinks to `lint` and `test`; the tag now publishes the images and the release.
- New: published images (GHCR) and GitHub releases.

## Out of scope

- Signing, SBOMs and provenance beyond `build-push-action`'s default.
- Pushing, tagging, creating `staging` or GitHub settings (owner).
- Running the dropped checks anywhere but locally.

## OpenAPI

No change.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `api-contract`: "Committed spec is current" is enforced by `make check`, not CI.

## Impact

`.github/workflows/ci.yml`, `Dockerfile`, `.goreleaser.yml`, `Makefile` (`check` gains `api-breaking`), `CONTRIBUTING.md`, `CLAUDE.md`, `README.md`. Doc follow-up: TEST-005/006 and the "CI/CD" paragraph in `09-VALIDATION-PLAN.md`, CON-006 and NFR-001's measure in `02-REQUIREMENTS.md`, the phase 4 row and gate wording in `08-IMPLEMENTATION-ROADMAP.md`, `06-ARCHITECTURE.md` (images and releases).
