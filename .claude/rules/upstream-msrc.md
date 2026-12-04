---
paths:
  - "internal/source/msrc/**"
  - "go.mod"
---

# The `msrc` module and windows-vuln-feed

Loaded when you touch `internal/source/msrc/` or `go.mod`.

## Layout

The MSRC source module (windows-vuln-feed code pinned in `go.mod`; only its two `model` packages are imported). It is the first module on `storage.dir` (owned-sqlite-storage, phase 1): an `ingest.FileSource` with one item and `LoadedVersion` (`source.go`, `load.go`). Data comes from `sources.msrc.ref` (default `main`), which one GitHub API call resolves to a commit; both files are fetched at that commit with size caps and redirects kept on the first request's scheme and host (`fetch.go`). It has a streaming decoder with record checks and a 16 MiB per-record budget (`decode.go`).

- **Write side.** `LoadFile` writes one SQLite generation per load into `<storage.dir>/msrc/msrc/` through `store.Build`, then ingest publishes it. The schema is `sql/schema.sql` (two `STRICT`, `WITHOUT ROWID` tables, `vulnerability` and `kb_supersedence`), with queries in `sql/query.sql` and the sqlc output in `sqlitedb/` (`make sqlc`, checked by `make sqlc-check`). A record is `store.Compress(json.Marshal(v))`; `superseded_by` is a JSON array in upstream order.
- **Skip rule.** `LoadFile` returns `ingest.ErrUnchanged`, downloading nothing, when the published generation's `meta` matches: `upstream_revision` is the data commit, `upstream_version` the windows-vuln-feed code pin and `schema_version` is `storeSchemaVersion` (`sqlite.go`). A pin of `buildinfo.Unknown` never matches. A file with no record fails the load.
- **Read side.** `store.go` is a `store.Reader` over the published generation: two single-key lookups, mapped by `map.go` (`kbIds` in numeric order, never the KB) and served by `getMsrcVulnerability`/`getKbSupersedence` (`api.go`). Nothing published reads as not found (404), and a generation that cannot be read answers 503 with `ErrUnavailable`, whose text still says "database" so the API answers as it did on PostgreSQL. A disabled msrc answers 404 without reading and is always ready.
- **No PostgreSQL.** There is no schema, no table, no migration and no connection. A `msrc` schema in an older deployed database is never read, written or dropped; `db.SourceSchemas` no longer lists it.
- `msrctest/` is a fake upstream. `testdata/parity/` holds the 34 byte-parity goldens recorded from the PostgreSQL implementation; keep them passing.

## Rules

- No upstream driver, so no linkname, no `OpenDB` and no `MigrateDB`. The module owns its SQLite schema; only `ingest` writes it, and `serve` opens a generation read-only and immutable.
- Its pin is code only: data follows `sources.msrc.ref`, and `/v1/sources` records the loaded data commit (`add-msrc-module` O1, O6).
- A change to `sql/schema.sql` bumps `storeSchemaVersion`, so the skip rule reloads and a `serve` on the old generation answers 503 until it does.
- It reads no upstream globals, so its `ApplyUpstreamSettings` is a no-op.

## On a windows-vuln-feed bump, or a schema change

- `TestMsrcFieldCoverage` fails when the `model` types gain or lose a field.
- The next `ingest msrc` reloads even when the commit is unchanged, because the generation's `meta` records the code pin and the schema version beside the commit (`fix-api-data-edge-cases` D5, O2).
- `deploy/tests/compare.sh <old-git-ref> msrc` compares the working tree's answers with an older build's, byte for byte, on real data (`deploy/tests/README.md`).
