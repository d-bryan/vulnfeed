# Proposal

## Why

The owner wants CI to check and publish, and never set up a database (2026-11-27). Today `.github/workflows/ci.yml` runs eight jobs, two of which start PostgreSQL (`integration` through testcontainers, `e2e` through compose), and publishes nothing. The owner asked for: lint, then the unit tests; the API contract diff (TEST-005), the breaking-change check (TEST-006) and the secret scan, since none needs a live database; and, on releases, the container images and a goreleaser release published to GitHub. (The plan grew in two steps: lint added back, owner decision O4; then the three database-free checks, O5.)

## What Changes

- **`ci.yml` runs seven jobs, none with a database or service container**:
  - `lint`: golangci-lint at the version pinned in `tools/golangci-lint/go.mod` (O4).
  - `test`: after `lint`, `go test -race ./...`. Every testcontainers test is behind the `integration` build tag (checked 2026-11-27), so the unit tests need no database or container engine.
  - `spec` (TEST-005): `go run ./cmd/vulnfeed spec`, then `git diff --exit-code api/`; `spec` writes the contract without a database (`service-cli`, "Spec writes the contract without a database").
  - `breaking-change` (TEST-006): oasdiff on two YAML files (`make api-breaking`), now on every event, including pushes to `master` and tags (O5).
  - `secret-scan`: gitleaks over the full history (`make secret-scan`).
  - `images`: on a version tag (`v*`) only, after every check, builds the `serve` and `ingest` images for `linux/amd64` and `linux/arm64` and pushes them to GHCR as `ghcr.io/<owner>/vulnfeed` and `ghcr.io/<owner>/vulnfeed-ingest`, tagged with the version (`0.1.0`) and its minor (`0.1`), never `latest` (O1, O2).
  - `release`: on a version tag only, after every check, runs the pinned goreleaser, which creates the GitHub release with the six archives and `checksums.txt` (O1).
- **Removed from CI**: `integration` and `e2e` (both start PostgreSQL), `openspec`, and the old `lint` job's extra steps (`go mod tidy -diff`, `go mod verify`, the Claude Code hook tests). They stay local (O3): `make check` runs the hook tests, tidiness and OpenSpec validation, and gains `make api-breaking` so TEST-006 also runs locally; `make test-integration` and `make e2e` stay manual. The pre-commit hook is unchanged.
- **`Dockerfile`**: the build stage runs on the build platform and cross-compiles for each target, so a multi-arch build runs only the `ingest` stage's package install under emulation.
- **`.goreleaser.yml`**: `release.disable` becomes a template, true locally (no remote) and false in GitHub Actions.
- **`CONTRIBUTING.md`, `CLAUDE.md`**: the required checks are `lint`, `test`, `spec`, `breaking-change` and `secret-scan`; releases come from tags.

## Design IDs

- TEST-005, TEST-006 (NFR-001): stay CI checks, now also on tags; the `api-contract` requirement "Committed spec is current" is modified (staging flow, tags, `make check`).
- CON-006: the branch flow stays.
- Phase 4's gate ("All CI checks in `09-VALIDATION-PLAN.md` green; tag v0.1.0"): the CI checks are the five above; the tag now publishes the images and the release.
- New: published images (GHCR) and GitHub releases.

## Out of scope

- Signing, SBOMs and provenance beyond `build-push-action`'s default.
- Pushing, tagging, creating `staging` or GitHub settings (owner).

## OpenAPI

No change.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `api-contract`: "Committed spec is current" names the staging-flow events, tags and `make check`.

## Impact

`.github/workflows/ci.yml`, `Dockerfile`, `.goreleaser.yml`, `Makefile` (`check` gains `api-breaking`), `CONTRIBUTING.md`, `CLAUDE.md`, `README.md`. Doc follow-up: the "CI/CD" paragraph and TEST-006's events in `09-VALIDATION-PLAN.md`, NFR-001's measure in `02-REQUIREMENTS.md`, the phase 4 row in `08-IMPLEMENTATION-ROADMAP.md`, `06-ARCHITECTURE.md` (images and releases).
