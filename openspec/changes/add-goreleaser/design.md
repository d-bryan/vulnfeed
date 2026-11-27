# Design

## Context

- `GOOS={linux,windows,darwin} GOARCH={amd64,arm64} CGO_ENABLED=0 go build ./cmd/vulnfeed` exits 0 for all six (2026-11-27).
- goreleaser: module `github.com/goreleaser/goreleaser/v2`, latest v2.20.3 (2026-11-20), MIT, `package main` at the root, `go 1.27.4`. Config keys used below are in its docs at that tag (`www/content/customization/`): `builds/builders/go.md` (`main`, `binary`, `env`, `goos`, `goarch`, `flags`, `ldflags`, `mod_timestamp`), `package/archives.md` (`formats` since v2.6, `format_overrides`, `files` with `src`/`dst`, `name_template`), `package/checksum.md` (`name_template`, `algorithm: sha256`), `publish/snapshots.md` (`version_template`), `general/hooks.md` (`before.hooks`).
- `vulnfeed` has three subcommands (`serve`, `ingest`, `spec`), no version output. `internal/buildinfo.ModuleVersion` reads a module's version from `debug.ReadBuildInfo`.
- Since Go 1.24, `go build` sets the main module's version from the VCS tag or commit, with `+dirty` for a modified tree (Go 1.24 release notes, "Go command"), and records `vcs.revision`, `vcs.time` and `vcs.modified` in the build settings.

## Goals / Non-Goals

**Goals:** one command builds every target's archive and a checksum file locally; a binary reports its version.

**Non-Goals:** publishing; supporting `serve`/`ingest` on Windows or macOS in production.

## Decisions

### D1. Pin

`tools/goreleaser/go.mod` with `tool github.com/goreleaser/goreleaser/v2`, v2.20.3; run as `go tool -modfile=tools/goreleaser/go.mod goreleaser`. Its graph never touches the main module (as in `uniform-tool-modules`).

### D2. `.goreleaser.yml`

```yaml
version: 2
project_name: vulnfeed
before:
  hooks:
    - make licences            # untrack-spikes-generate-licences D2
builds:
  - id: vulnfeed
    main: ./cmd/vulnfeed
    binary: vulnfeed
    env: [CGO_ENABLED=0]
    goos: [linux, windows, darwin]
    goarch: [amd64, arm64]
    flags: [-trimpath]
    ldflags: [-s -w]           # replaces goreleaser's default -X flags, which name variables vulnfeed does not have
    mod_timestamp: "{{ .CommitTimestamp }}"
archives:
  - formats: [tar.gz]
    format_overrides:
      - goos: windows
        formats: [zip]
    files:
      - LICENSE
      - README.md
      - src: build/licences/**/*
        dst: licences
checksum:
  name_template: checksums.txt
  algorithm: sha256
snapshot:
  version_template: "{{ incpatch .Version }}-snapshot"
changelog:
  disable: true
```

`goreleaser check` validates it (task 2.2); any key the check rejects is fixed there and recorded. Recorded at apply: the check failed with "scm releases: no remote configured to list refs from", because goreleaser plans a GitHub release by default and the repository has no remote; `release: disable: true` (`customization/publish/scm/_index.md` at v2.20.3) keeps the build local, as the proposal's scope says, and a later publishing change removes it. The `ldflags` list replaces goreleaser's default, so the binary's version comes only from Go's own VCS stamping (D3), the same in a release archive and in `go build`.

### D3. `vulnfeed version` (owner decision O4)

A cobra subcommand in `cmd/vulnfeed/version.go`. It runs before configuration is loaded or a database is opened, and writes one JSON line to standard output:

```json
{"version":"v0.1.0","revision":"<sha>","modified":false,"go":"go1.27.4","upstreams":{"go-cve-dictionary":"v0.16.2","go-cpe-dictionary":"v0.10.0","goval-dictionary":"v0.15.3","windows-vuln-feed":"v0.0.0-…"}}
```

Values come from `debug.ReadBuildInfo`: `Main.Version`, the `vcs.revision` and `vcs.modified` settings, `GoVersion`, and `internal/buildinfo.ModuleVersion` for the upstreams. JSON, not text, because the `service-cli` requirement "Structured logs" forbids non-JSON output from any subcommand. The function that builds the object takes a `*debug.BuildInfo`, so a unit test covers a tagged build, a dirty build and missing VCS information without building binaries.

### D4. Make targets

`make release-snapshot`: `goreleaser release --snapshot --clean` (builds, archives and checksums into `dist/`, publishes nothing). `make release-check`: `goreleaser check`. `dist/` joins `.gitignore` (`build/` is ignored by `untrack-spikes-generate-licences`).

## Risks / Trade-offs

- [A snapshot on a dirty tree] → Go marks the version `+dirty` and `modified: true`; a release is cut from a clean tag.
- [goreleaser's module graph is large] → It is its own module (D1); only `make release-*` builds it.
- [Windows and macOS binaries are built but not exercised] → The README says Linux is the supported runtime; the others are for `spec` and inspection.

## Owner decisions

- O4 (2026-11-27): add `vulnfeed version`.

No ADR is touched; ADR-001 (one binary) holds.

## Open Questions

- None.
