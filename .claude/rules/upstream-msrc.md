---
paths:
  - "internal/source/msrc/**"
  - "go.mod"
---

# The `msrc` module and windows-vuln-feed

Loaded when you touch `internal/source/msrc/` or `go.mod`.

## Layout

The MSRC source module (windows-vuln-feed code pinned in `go.mod`; only its two `model` packages are imported): `ingest.Source` with one item and `LoadedVersion` (`source.go`). Data comes from `sources.msrc.ref` (default `main`), which one GitHub API call resolves to a commit; both files are fetched at that commit with size caps and redirects kept on the first request's scheme and host (`fetch.go`). It has a streaming decoder with record checks and a 16 MiB per-record budget (`decode.go`), its own tables and migrations, run by `ingest` only (`migrate.go`), and a one-transaction DELETE plus COPY replace that skips a load only when the commit, the code pin and the schema version all match (`load.go`; migration 2 in `migrate.go`) and fails on a file with no record. Also a read-only store (`store.go`), DTOs and mapper (`kbIds` in numeric order, never the KB: `map.go`), and `getMsrcVulnerability`/`getKbSupersedence` (`api.go`). `msrctest/` is a fake upstream.

## Rules

- No upstream driver, so no linkname and no `MigrateDB`. The module owns its tables and migrations, which only `ingest` applies; `serve` only reads them.
- Its pin is code only: data follows `sources.msrc.ref`, and `/v1/sources` records the loaded data commit (`add-msrc-module` O1, O6).
- It reads no upstream globals, so its `ApplyUpstreamSettings` is a no-op.

## On a windows-vuln-feed bump, or a new MSRC migration

- `TestMsrcFieldCoverage` fails when the `model` types gain or lose a field.
- The next `ingest msrc` reloads even when the commit is unchanged, because `load_meta` records the code pin and the schema version beside the commit (`fix-api-data-edge-cases` D5, O2).
