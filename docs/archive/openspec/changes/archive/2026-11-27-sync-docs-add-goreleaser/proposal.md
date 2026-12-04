# Proposal

## Why

`add-goreleaser` was archived on 2026-11-27 (commit `8324dd5`). It added `vulnfeed version` (one JSON line from build info; owner decision O4), goreleaser v2.20.3 pinned in `tools/goreleaser/go.mod`, a `.goreleaser.yml` that builds CGO-off archives for Linux, Windows and macOS on amd64 and arm64 with a SHA-256 `checksums.txt`, and `make release-check` / `make release-snapshot`. At apply, `release: disable: true` was added because goreleaser plans a GitHub release by default and there is no remote.

`docs/architecture/` lists three CLI commands in `06-ARCHITECTURE.md` and `04-DOMAIN-MODEL.md`, and does not mention release archives.

## What Changes

- **`06-ARCHITECTURE.md`**: the `cmd/vulnfeed` row (four commands), and a layout row for `.goreleaser.yml` and its `dist/` output.
- **`04-DOMAIN-MODEL.md`**: a `version` row in "Commands, events, invariants".
- **`08-IMPLEMENTATION-ROADMAP.md`**: a dated note (phase 4: the v0.1.0 tag now gets archives).
- **`09-VALIDATION-PLAN.md`**: a run-log sentence.
- **No change**: phase 0's mentions of `serve`, `ingest`, `spec` (history).

## Design IDs

NFR-004 (single binary, now also as archives), NFR-007 (`version` writes JSON), ADR-001 (one binary; holds), roadmap phase 4.

## Out of scope

Dated notes keep their wording.

## OpenAPI

No change.

## Capabilities

### New Capabilities

None (`skip_specs: true`).

### Modified Capabilities

None.

## Impact

`docs/architecture/04-DOMAIN-MODEL.md`, `06-ARCHITECTURE.md`, `08-IMPLEMENTATION-ROADMAP.md`, `09-VALIDATION-PLAN.md`.
