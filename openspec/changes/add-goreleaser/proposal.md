# Proposal

## Why

There is no way to build release binaries: the only artifacts are the two container images. The owner wants a `.goreleaser.yml` that builds `vulnfeed` locally for Linux, Windows and macOS with SHA-256 checksums (2026-11-27). A downloaded binary also cannot say which release it is: `vulnfeed` has no version command.

`vulnfeed` cross-compiles with CGO off for `linux`, `windows` and `darwin` on `amd64` and `arm64` (all six built on 2026-11-27).

## What Changes

- **goreleaser v2.20.3**, pinned as `tools/goreleaser/go.mod`, following the per-tool layout.
- **`.goreleaser.yml`** (config version 2): one build of `./cmd/vulnfeed` with CGO off, `-trimpath` and `-s -w`, for `linux`, `windows` and `darwin` on `amd64` and `arm64`; reproducible timestamps from the commit; `tar.gz` archives (`zip` on Windows) holding the binary, `LICENSE`, `README.md` and the generated third-party licences; a `checksums.txt` of SHA-256 sums; a snapshot version for untagged builds.
- **`make release-snapshot`**: `goreleaser release --snapshot --clean`, which builds, archives and checksums into `dist/` and publishes nothing. `dist/` is git-ignored. `make release-check` runs `goreleaser check`.
- **`vulnfeed version`** (owner decision O4): one JSON object with the module version and VCS revision the Go toolchain stamps at build time, the modified flag, the Go version and the four upstream versions. No `-ldflags -X` is needed: Go stamps the main module's version from the git tag.

## Design IDs

- NFR-004 (single binary): release archives are another way to ship it.
- NFR-007 (structured logs): `version` writes JSON, as every subcommand's output must be.
- `service-cli`: "One binary with three subcommands" modified (a fourth); "Version reports the build" added.
- New: release archives and checksums.

## Roadmap

Phase 4, "Hardening and v0.1.0": the tag v0.1.0 its gate names gets binaries.

## Out of scope

- Publishing: GitHub releases, a CI release job, signing, SBOMs, packages (deb, rpm, Homebrew), container images through goreleaser (the `Dockerfile` stays).
- Running on Windows or macOS beyond building: compose and the e2e checks stay Linux; `ingest` needs `git` on the host.

## Dependencies

Applies after `untrack-spikes-generate-licences`, whose `make licences` the archives include.

## OpenAPI

No change.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `service-cli`: the `version` subcommand.

## Impact

New `.goreleaser.yml`, `tools/goreleaser/`, `cmd/vulnfeed/version.go` and its test; `Makefile`; `.gitignore`; `README.md` (a release-build section); `CLAUDE.md`. Doc follow-up: the CLI's commands in `06-ARCHITECTURE.md`, the phase 4 row.
