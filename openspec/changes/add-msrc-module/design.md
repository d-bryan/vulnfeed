# Design

## Context

See `proposal.md` (Why, What Changes) for motivation and scope, and `specs/` for the required behaviour. This section covers only the state that shapes the approach.

- **Upstream, windows-vuln-feed (MIT).** Read with `gh api` at `eaf98924d2a791efbf172a16fdf88bf20919e413` (2026-11-25). Re-checked on 2026-11-26: that commit is still upstream's HEAD, both `model` files are unchanged since `d496fd7d1c19`, and proxy.golang.org still answers 200 for the pinned version's `.info`.
  - **Types:** `pkg/vulnerability/model/types.go` defines `Vulnerability`, `Product`, `ScoreSet`, `KB`, `Acknowledgment` and `Revision`. `pkg/supercedence/model/types.go` defines `Supercedence` and `Supersededby`. Neither file has changed since `d496fd7d1c19` (2023-01-12), and neither imports anything but `fmt`. There is no top-level `model` package, despite 06-ARCHITECTURE.md:31.
  - **Writer:** `pkg/cmd/root.go:64,79` writes each file as one gzipped JSON array, sorted by CVE ID and by KB ID (`root.go:50`, `:75-77`).
  - **Supersedence entries:** the build keeps only `KBID` and `Supersededby.KBIDs` (`pkg/supercedence/builder/builder.go:49-55`). Successors are the transitive closure (`builder.go:66-70`). An entry exists only when it has successors.
  - **Publishing:** `.github/workflows/update.yml` runs daily (`:4`) and pushes each file to `main` (`:45`, `:296`).
  - **The data at that commit:**
    - 40,496 vulnerabilities (10,501,511 bytes gzipped, 244 MB as JSON), of which 574 have no CVE ID;
    - 8,086 supersedence entries (397,068 bytes gzipped, 5.2 MB as JSON), with at most 847 successors each and 484,963 in all;
    - scores and dates are strings, and KB `Article` values include non-numbers such as `Release Notes`.
  - **Module:** `go 1.23`, no tags. proxy.golang.org serves `v0.0.0-20261125090156-eaf98924d2a7` (`.info` returns 200, and the `.zip` is 11,058,549 bytes, `dist/` included). The proxy timed out on the older commit `adc140d46bbd` (404 "fetch timed out"). The repository is 7.6 GB.
- **Fetch endpoints, checked anonymously on 2026-11-25:**
  - `GET https://api.github.com/repos/vulsio/windows-vuln-feed/commits/{ref}` with `Accept: application/vnd.github.sha` answers a bare 40-character SHA (200), or 422 for an unknown ref. Its rate limit is `x-ratelimit-limit: 60`, per IP, on resource `core`.
  - `https://raw.githubusercontent.com/vulsio/windows-vuln-feed/{sha}/dist/...` answers 200 (`cache-control: max-age=300`), or 404 for an unknown SHA.
  - The earlier vulnerability-feed project read the same files from `main` (`../vulnerability-feed/DEPENDENCIES.md:14,53`).
- **Our seams:**
  - `ingest.Source` (`internal/ingest/source.go`). `ingest.Run` (`internal/ingest/run.go`) reads `src.UpstreamVersion()` once, before the loads, and passes it to `status.RecordSuccess` and `status.RecordFailure`. Both overwrite `upstream_version` (`internal/status/store.go:30-59`).
  - `cmd/vulnfeed/modules.go`: `newSources`, `moduleDeps`, `modules`.
  - `serve`'s pools connect lazily: `pgxpool.NewWithConfig` returns no connection error, and `MinConns` defaults to 0 (pgx v5.13.0).
  - The error helpers `isUndefinedTable` and `isUnreachable` are unexported, in two identical copies: `internal/source/cve/store.go:234-262` and `internal/source/cpe/store.go:162-190` (bodies compared at the rebase).
  - Each module also keeps its own `ErrUnavailable`, `unavailable()` and `readError()` (`internal/source/cve/api.go:123`, `internal/source/cpe/api.go:137`). They differ only in the source name in their messages, and `add-cpe-module` copies them rather than sharing them.
  - `ingest.http_proxy` is `config.Ingest.HTTPProxy` (`internal/config/config.go`).
  - depguard already has a `source-msrc` rule (`.golangci.yml`).
- **Compose (Q-009):** `deploy/config.yaml` (`add-cpe-module` design D13, on `master`) has every setting commented out, with one block per source (`#  cve:`, `#  cpe:`). Compose mounts `${VULNFEED_CONFIG_FILE:-./config.yaml}` read-only into both services and passes `--config`. This change depends on that and adds no environment pass-through.

## Goals / Non-Goals

**Goals:**
- Fresh MSRC data by default, with the data commit visible in `/v1/sources` and a one-setting rollback.
- An atomic replace, so readers never see a half-loaded or empty source.
- Treat both files as untrusted. Memory is bounded by streaming, not by the file size.
- Follow the CVE module's patterns where they apply: DTO rules, golden and coverage tests, lazy read store, 404, 422 and 503 rules, wiring.

**Non-Goals:**
- List endpoints or paging (O2).
- Queries across records, such as CVEs by KB or by product.
- Reusing upstream's fetchers or builders. Those build the files from Microsoft sources; we only read the published result.
- Retries. A failed load is skipped and flagged, and the next run tries again (ADR-006).

## Decisions

### Owner decisions taken (2026-11-25)

| ID | Question | Options | Chosen |
|---|---|---|---|
| O1 | Which commit the data comes from | (a) code pinned in `go.mod`; data at `sources.msrc.ref` (default `main`), resolved once per run to a SHA and recorded; a SHA in `ref` is the rollback. (b) Data commit compiled in and bumped weekly. (c) Always `main`, no setting | **(a).** The owner signs off ADR-007's windows-vuln-feed pin read as a code pin, and CON-003 is reworded (doc updates, D16). Whether ADR-007 as a whole becomes Accepted, OVAL release scope included, is not decided here |
| O2 | Paging for MSRC | None; or a list endpoint plus a new FR | **None.** The doc updates drop "MSRC paginates in SQL" (06:137) and "SQL keyset pagination" (08, phase 3) |
| O3 | `KbSupersedence` shape | (a) 04:49, with fields that are never filled; (b) `kbId` plus `supersededBy.kbIds` | **(b).** The other fields can be added later as an additive change |
| O4 | A KB with no supersedence entry | (a) 404; (b) 200 with empty `kbIds` when the vulnerability file names the KB | **(a).** The 404 detail says no supersedence is recorded |
| O5 | Path parameter formats | `cveId` CVE-only or also `ADV`/`CAN`; `kbId` digits only or with a `KB` prefix | **As recommended:** `cveId` `^CVE-\d{4}-\d{4,}$`; `kbId` 5 to 8 digits |
| O6 | `upstreamVersion` for `msrc` | (a) the module pseudo-version; (b) the data SHA, through an optional `internal/ingest` hook | **(b).** The hook is additive: `cve` and the fake source need no behaviour change (D7) |
| O7 | Storage layout | One row per record holding the upstream JSON, plus a supersedence table with a `text[]` of successors; or normalized tables | **One row per record** (D4) |
| O8 | Skip a reload when the resolved SHA equals the loaded one | Yes; no | **Yes** (D6) |

Correction from the owner on the same day: `info.version` stays `0.1.0` until the v0.1.0 tag (`add-service-foundation` design D6), whatever `add-cpe-module` does. `add-cpe-module` kept it at `0.1.0`.

No other decision came up while writing this design. D1 to D15 below follow from the owner decisions, from 04 and 06, or from the CVE module's conventions.

### Rebase review (2026-11-26)

After `add-cpe-module` and `sync-docs-add-cpe-module` merged, this change was rebased onto `master` 8dad650. `make check` passes. O1 to O8 were checked again against `master` and upstream:

| ID | Still holds? | Evidence |
|---|---|---|
| O1 | Yes | Upstream still publishes daily to `main`; the pin `eaf98924d2a7` is HEAD and served by the proxy; ADR-007 is still Proposed, so the sign-off remains a doc note |
| O2 | Yes | ADR-005:42 and 06:137 still say "MSRC paginates in SQL"; the cpe docs follow-up did not touch them |
| O3, O4 | Yes | `model` and `builder.go` unchanged; 04:49 still lists the never-filled fields |
| O5 | Yes | No `cpe` change touches CVE or KB ID formats |
| O6 | Yes | `ingest.Run` still reads `UpstreamVersion()` once (`run.go:84`), and `RecordFailure` still overwrites `upstream_version`; `cpe` added no version hook |
| O7, O8 | Yes | `cpe` added no shared storage or reload pattern that applies to two single-key lookups |

No decision changed and no new one came up. The rebase settled one conditional: `add-cpe-module` copied the two PostgreSQL helpers instead of sharing them, so D9 removes both copies. The rest was wording: rebase steps now done, and doc line numbers shifted by the cpe docs follow-up.

### D1. Module layout and roles

`internal/source/msrc` owns all of it:

| File | Holds | DB role |
|---|---|---|
| `source.go` | `Source`: one item, the switch, `StaleAfter`, `UpstreamVersion`, `ApplyUpstreamSettings` (a no-op: no upstream globals), `LoadedVersion` (D7). `UpstreamVersion` is the code pin from build info. `ingest.Run` records it only when a successful load reports no data commit, which `msrc` always reports (D7) | none |
| `fetch.go` | Resolving the ref and downloading the files (D2) | none (network only) |
| `decode.go` | Streaming decode and checks (D3) | none |
| `migrate.go` | Our migrations (D5) | ingest DSN, `search_path=msrc` |
| `load.go` | `Load`: migrate, resolve, skip if unchanged, download, replace (D6) | ingest DSN, `search_path=msrc` |
| `store.go` | The read side (D8) | serve DSN, `search_path=msrc`, read-only |
| `dto.go`, `map.go` | DTOs and mappers (D10) | none |
| `api.go` | `Register(reader, logger) api.Module`: `getMsrcVulnerability`, `getKbSupersedence` | none |
| `msrctest/` | A fake windows-vuln-feed for tests only. It answers the commits API and serves gzipped files by commit, for this package's tests and `cmd/vulnfeed`'s (added during apply, like `ingest/ingesttest`) | none |

The upstream import is `github.com/vulsio/windows-vuln-feed` `v0.0.0-20261125090156-eaf98924d2a7`. Only its two `model` packages are used, and only in this module. The pin is a commit proxy.golang.org serves (Context).

### D2. Fetching (O1)

- **Resolve:** `GET https://api.github.com/repos/vulsio/windows-vuln-feed/commits/{ref}` with `Accept: application/vnd.github.sha`, the ref path-escaped. Anything but 200 with exactly 40 lower-case hex characters fails the load, naming the ref and the HTTP status. One call per run, against a limit of 60 per hour (Context).
- **Download:** the two files from `raw.githubusercontent.com` at that SHA, each into a temporary file:
  - `dist/vulnerability/vulnerability.json.gz`;
  - `dist/supercedence/supercedence.json.gz`.

  Downloading both before the transaction opens means a network failure never holds a transaction, and both files come from one commit. The temporary directory is created under `os.TempDir()`, which is `/tmp` in the ingest image, and removed when `Load` returns.
- **Client:** our own `net/http` client:
  - TLS with the default roots;
  - `ingest.http_proxy` through `http.ProxyURL` when it is set, and `http.ProxyFromEnvironment` otherwise, as the upstream fetchers do with an empty setting;
  - a 5-minute timeout per request, plus the run's context.
  - The URLs are constants. Tests replace the two base URLs with an `httptest` server through an option, as `cve.WithLoadSteps` does.
- **Limits:**
  - 64 MiB compressed per file, more than 6 times today's 10.5 MB;
  - 1 GiB decompressed per file, more than 4 times today's 244 MB;
  - enforced while downloading with `io.LimitReader` plus one byte, and while decompressing by a reader that fails one byte past the limit. Passing a limit is an error, never a truncation.
  - These values are design choices, not settings.

### D3. Decoding and checks (spec "MSRC input is checked before it is stored")

- `encoding/json.Decoder` over `gzip.Reader`, one array element at a time:
  - the first token must be `[`;
  - each element decodes into `model.Vulnerability` or `model.Supercedence`;
  - then `]`, and nothing after it.
- **Checks per record:**
  - `CVEID` and `KBID` must be non-empty;
  - every string in the record must be free of U+0000, which PostgreSQL `jsonb` and `text` reject (SQLSTATE 22P05; `../vulnerability-feed/DEPENDENCIES.md:80`);
  - a supersedence successor must be non-empty.

  A failed check fails the load and names the file and the record's ID. Invalid UTF-8 never reaches PostgreSQL, because Go's decoder replaces it with U+FFFD.
- **Supersedence entries:** an entry with no successors is skipped. Upstream writes none, and it carries no supersedence (O4).
- **Duplicates:** a repeated CVE ID or KB ID fails the load through the primary key. Upstream's builders key their maps by these IDs (`pkg/vulnerability/builder/builder.go`; `builder.go:49`), so a duplicate means the format changed.
- **Memory:** bounded by one record plus a COPY batch, not by the file.

### D4. Tables (O7)

```sql
CREATE TABLE msrc.schema_migrations (version int PRIMARY KEY, applied_at timestamptz NOT NULL);
CREATE TABLE msrc.vulnerabilities  (cve_id text PRIMARY KEY, record jsonb NOT NULL);
CREATE TABLE msrc.kb_supersedence  (kb_id  text PRIMARY KEY, superseded_by text[] NOT NULL);
CREATE TABLE msrc.load_meta        (singleton bool PRIMARY KEY DEFAULT true CHECK (singleton),
                                    commit_sha text NOT NULL, loaded_at timestamptz NOT NULL);
```

- **What `record` holds:** `json.Marshal` of the decoded `model.Vulnerability`, which is upstream's shape. The mapper runs when `serve` reads it, as the CVE module maps upstream rows, so a mapper fix needs no re-ingest.
- **Why not normalized tables:** both endpoints are single-key lookups. Normalized tables would add about 860,000 product and KB rows per load for no query that needs them.
- **Every record is stored,** the 574 `ADV`, `CAN` and malformed IDs included (O5). A future pattern change then needs no re-ingest.
- **`kb_id` and `superseded_by`** keep upstream's order: successors are sorted (`root.go:75-77`).

### D5. Migrations, run by ingest only

- `migrate.go` holds an ordered list of SQL steps; version 1 is D4.
- `Load` applies the pending steps in one transaction before anything else. It runs as the ingest role on the `search_path=msrc` DSN, so the tables land in `msrc` only (ADR-002), and after `db.Prepare`, so the default privileges give `serve` `SELECT` (spec database-setup).
- The source's advisory lock, held by `ingest.Run` for the whole run, keeps two migrations apart.
- A database at a higher version than the binary knows fails the load, naming both versions. `internal/db.Prepare` is not changed, so `internal/db` stays free of module tables.
- **Alternatives rejected:**
  - a migration library: a new dependency for four tables;
  - migrating in `Prepare`: `internal/db` would then know module tables.

### D6. The load and its transaction (spec "An MSRC load replaces all MSRC data at once", O8)

`Load(ctx, sourceDSN, item)` runs these steps in order:
1. Migrate (D5).
2. Resolve the ref (D2).
3. Read `load_meta.commit_sha`. If it equals the resolved SHA, set the loaded version and return success, without downloading (O8).
4. Download both files (D2).
5. In one transaction:
   - `DELETE FROM vulnerabilities`;
   - `DELETE FROM kb_supersedence`;
   - two `CopyFrom`s fed by `pgx.CopyFromFunc` from the streaming decoders (pgx v5.13.0 `copy_from.go:70`), which check each record as it streams (D3);
   - upsert `load_meta`;
   - commit.

   Any error rolls back, and the old rows stay (ADR-006). That includes a failed check, a size limit passed while decompressing, or a duplicate key.

- **Why the checks run during the copy, not before it:** the files are decoded once, not twice (244 MB of JSON today). A record that fails a check aborts the copy, and the rollback discards everything copied before it, so nothing unchecked is ever committed (spec "MSRC input is checked before it is stored"). Settled during apply and recorded at verify.
6. Set the loaded version (D7).

- **Why `DELETE`, not `TRUNCATE`:** `TRUNCATE` takes `ACCESS EXCLUSIVE` and would block `serve`'s reads until commit, and it is not MVCC-safe. With `DELETE`, a reader under READ COMMITTED sees the old rows until the commit and the new rows after it. This is the pattern go-cve uses (02:65), and it answers the "MSRC unverified" note there.
- **Dead rows:** each changed load leaves about 48,600 dead rows for autovacuum, which is small because there is one row per record (D4).
- **Alternative rejected:** staging tables plus a rename swap. It is more code, still takes a brief `ACCESS EXCLUSIVE`, and the earlier project hit cached-plan errors across swaps (`../vulnerability-feed/DEPENDENCIES.md:23`).

### D7. Recording the data commit (O6)

- **New optional interface** in `internal/ingest/source.go`:

  ```go
  // LoadedVersioner is implemented by a Source whose loads report the
  // upstream version they loaded, such as a data commit (add-msrc-module O6).
  type LoadedVersioner interface {
      // LoadedVersion is the version the last successful Load of it loaded.
      LoadedVersion(it Item) string
  }
  ```
- **`ingest.Run` on success:** when `src` implements the interface and `LoadedVersion` is non-empty, it records that version. Otherwise it records `src.UpstreamVersion()`, as now.
- **`ingest.Run` on failure:** for an implementer it passes an empty version. `status.RecordFailure` then keeps the stored `upstream_version`, because the old data is still what is served:

  ```sql
  upstream_version = CASE WHEN EXCLUDED.upstream_version = ''
                          THEN source_status.upstream_version
                          ELSE EXCLUDED.upstream_version END
  ```

  `cve` never passes an empty version (its fallback is `unknown`), so its records are unchanged. On a first-ever failure the version is empty, and `/v1/sources` omits it ("where known").
- **Unchanged:** `ingesttest`'s fake and `select_test.go`'s stub do not implement the interface, so they behave as before. New unit tests use a fake that does.
- **Alternatives rejected:**
  - `Load` returning the version: it would change the `Source` interface and every implementer;
  - resolving the ref inside `UpstreamVersion()`: network access with no context and no error, before the item is selected.

### D8. The read side

- `store.go` opens a `pgxpool` on `db.SourceDSN(cfg.Database.ServeDSN, "msrc")`, lazily, so `serve` starts while PostgreSQL is down. It runs two queries:

  ```sql
  SELECT record        FROM vulnerabilities  WHERE cve_id = $1
  SELECT superseded_by FROM kb_supersedence  WHERE kb_id  = $1
  ```
- **Answers:**

  | Condition | Answer |
  |---|---|
  | `sources.msrc.enabled` is false | 404, without reading |
  | No row | 404 |
  | Undefined table (`42P01`, never migrated) | 404 |
  | PostgreSQL unreachable | 503, naming no host, role or password |
  | Any other error | 500, the cause logged but not returned |

  A stored `record` that fails to decode is a 500 and is logged.
- **Error mapping:** `msrc` keeps its own `ErrUnavailable` ("the MSRC database is unavailable"), `unavailable()` and `readError()`, worded for MSRC. This follows `cve` and `cpe`, whose copies differ only in the source name (Context).
- **404 details:** "no MSRC vulnerability recorded for CVE-…", and "no supersedence recorded for KB …" (O4).
- **Switch:** read once at `serve` start, as `cve` reads its switches.

### D9. Shared PostgreSQL error helpers

- `isUndefinedTable` and `isUnreachable` move to `internal/db` as `db.IsUndefinedTable` and `db.IsUnreachable`. `cve`, `cpe` and `msrc` call them. A copy in `msrc` would make three copies to keep in step.
- `add-cpe-module` copied them unchanged into `internal/source/cpe/store.go` (Context), so both copies are deleted:
  - `cpe`'s unit case in `store_test.go` moves to `internal/db`;
  - the call in `cpe`'s `rows_integration_test.go` switches to `db.IsUndefinedTable`.
- The move is behaviour-neutral. The existing `cve` and `cpe` tests, unit and integration, cover it.
- Only these two helpers move. The source-named `ErrUnavailable`/`readError` stay per module (D8).

### D10. DTOs and mapping (ADR-003, BR-001)

- **Names**, unique across the API (checked against `api/openapi.yaml`):
  - `MsrcVulnerability`: `cveId`, `title`, `description`, `faqs[]`, `tag`, `cna`, `exploitStatus`, `mitigation`, `workaround`, `products[]`, `url`, `acknowledgments[]`, `revisions[]`.
  - `MsrcProduct`: `productId`, `name`, `impact`, `severity`, `scoreSet`, `kbs[]`.
  - `MsrcScoreSet`: `baseScore`, `temporalScore`, `vector`.
  - `MsrcKb`: `article`, `restartRequired`, `subType`, `fixedBuild`, `articleUrl`, `downloadUrl`.
  - `MsrcAcknowledgment`: `name`, `url`.
  - `MsrcRevision`: `number`, `date`, `description`.
  - `KbSupersedence`: `kbId`, `supersededBy` (`KbSupersededBy`: `kbIds[]`).
- **Values as upstream states them:**
  - Strings stay strings: scores (`"9.8"`), dates (two forms upstream, with and without `Z`), `exploitStatus` (`Publicly Disclosed:No;Exploited:No;…`).
  - HTML stays: the field docs say descriptions, FAQs and acknowledgment names may hold HTML, which clients must not render unsanitized.
  - Empty strings are omitted, and lists may be `null`, as in the CVE DTOs.
  - Order is upstream's.
- **`kbIds`** is documented as every superseding KB, direct or transitive.
- **Field-coverage test** (ADR-003 mitigation): it walks `model.Vulnerability` and `model.Supercedence`. `Supercedence.UpdateID`, `Product` and `Supersededby.UpdateIDs` are on the omitted list, with the reason "upstream's build never writes them (`builder.go:49-55`); O3".

### D11. Golden tests (TEST-008)

- Hand-built fixture structs, as in the CVE module, set every mapped field. They cover:
  - a product without `ScoreSet`;
  - a non-numeric KB `Article`;
  - both revision date forms;
  - a `null` product list;
  - a supersedence chain with a transitive successor.
- `testdata/msrc-vulnerability.golden.json` and `testdata/kb-supersedence.golden.json`.
- No excerpt of real data is committed. Upstream's MIT licence covers its code, not Microsoft's data (`../vulnerability-feed/test/testdata/windows/SOURCE.md`, "Terms").

### D12. Configuration

- `config.Sources` gains `MSRC MSRCSource`, with three fields:
  - `Enabled bool`, default true, a strict boolean (`add-cve-module` D11);
  - `Ref string`, default `main`;
  - `StaleAfter time.Duration`, unset by default.
- `Ref` is checked against `^[A-Za-z0-9._/-]{1,100}$`, must not start with `-` or `/`, and must not contain `..`. That accepts branch names, tags and SHAs, and rejects anything that could change the URL (spec service-config).
- Environment variables bind as for `sources.cve`.
- `deploy/config.yaml` gets a commented `#  msrc:` block after `cpe`'s, in the same form: `enabled: true`, `ref: main` (with a comment that a SHA pins the data), and `stale_after: 168h` with the "unset: the global stale_after" comment (task 1.2).

### D13. Wiring in `cmd/vulnfeed`

- **`newSources`:** appends `msrc.NewSource(cfg.Sources.MSRC, cfg.Ingest.HTTPProxy)` after `cve` and `cpe`. When `oval` arrives it goes before `msrc`, matching `db.SourceSchemas`.
- **`moduleDeps`:** gains `MSRC msrc.Reader`, and `modules` adds `msrc.Register(d.MSRC, logger)`. `serve` builds the store from the serve DSN and closes it with the pool. `spec` passes the zero value, which registers the same operations with no database (FR-012, TEST-014).

### D14. End-to-end check (TEST-017, MSRC part)

`deploy/e2e.sh` gains:
- `compose run --rm ingest msrc`;
- `/v1/sources` shows `msrc` as `ok` with a 40-character `upstreamVersion`;
- one CVE ID (`cve_id LIKE 'CVE-%'`) and one KB ID taken from the loaded tables through `psql` in the `postgres` container, and both operations answer 200 for them;
- a well-formed unknown ID answers 404 on each operation.

The default configuration enables `msrc`, so the mounted config file needs no change. The run needs GitHub reachable anonymously (A-005, CON-007).

### D15. Measurement (TEST-019, NFR-003)

One full `ingest msrc` by hand on local compose, recorded in `measurements.md` in this change:
- time to resolve, download and load;
- `pg_total_relation_size` of the `msrc` tables;
- the ingest container's peak memory;
- the time of a second, unchanged run (O8);
- `getMsrcVulnerability` latency for a CVE with many products.

### D16. Doc updates this change implies

These are for `sync-docs-add-msrc-module`; no `docs/` edit happens here.

- **02-REQUIREMENTS.md:**
  - FR-009 acceptance: 404 rules and O4's detail, 422 formats (O5), disabled source, before the first load, 503.
  - CON-003: "windows-vuln-feed's code at a pinned commit (pseudo-version in `go.mod`); its data fetched at `sources.msrc.ref`, default `main`, and recorded per load" (O1).
  - The concurrency note: MSRC is verified as one transaction (D6).
  - A-005: add `api.github.com` and `raw.githubusercontent.com`.
  - NFR-003: MSRC figures.
- **04-DOMAIN-MODEL.md:**
  - MSRC row: the two `model` packages; data at the configured ref.
  - DTO rows: `MsrcVulnerability` in full and the new `Msrc*` DTOs; `KbSupersedence` per O3.
  - `ingest msrc` row: input is `sources.msrc.ref` resolved to a commit; unchanged commits are skipped.
  - `SourceStatus.upstreamVersion`: the data commit for `msrc` (O6). The field's OpenAPI description now says so: "the data commit for msrc, the upstream library version for other sources" (task 3.2; description only, no schema change).
- **06-ARCHITECTURE.md:**
  - Components row `internal/source/msrc`: the packages, own tables and migrations run by ingest.
  - API notes for the MSRC operations.
  - Remove "MSRC paginates in SQL" (:137, O2).
  - Config block: `enabled`, `ref: main`, `stale_after`.
  - Trust boundary 1: "windows-vuln-feed is pinned by commit" becomes "code pinned by commit; the data commit is recorded with each load".
  - Wiring: `newSources` order, and the `MSRC` field.
  - The `LoadedVersioner` hook.
  - The MSRC load checks records while copying, inside the transaction (D6).
  - Ingest log lines label an item with no feed, family or release by its source name.
- **08-IMPLEMENTATION-ROADMAP.md:**
  - Phase 3 row: drop "SQL keyset pagination" (O2); the rollback becomes "set `sources.msrc.ref` to the previous data commit" (O1).
  - A progress update.
- **09-VALIDATION-PLAN.md:**
  - Statuses of TEST-004, TEST-008, TEST-011, TEST-014, TEST-016, TEST-017 and TEST-019 (MSRC parts).
  - The trust-boundary line on pinning (as for 06).
  - Remove MSRC from "delete-then-insert ... not verified".
- **ADR-005:** the MSRC bullet becomes "no paged MSRC endpoint (`add-msrc-module` O2)".
- **ADR-007:** a note that the owner signed off the windows-vuln-feed pin as a code pin, with data at a configured ref (O1). Its Status line stays Proposed.
- **CLAUDE.md** (not under `docs/`, so it is updated in this change, task 8.1): a repo-map row for `internal/source/msrc`, and a note that `msrc` has no upstream globals (`ApplyUpstreamSettings` is a no-op) and no linkname.

### ADR check

| ADR | Status | This design |
|---|---|---|
| ADR-001 embed upstream libraries | Accepted | Imports upstream's model packages as a library. No upstream driver, so no linkname and no `MigrateDB` |
| ADR-002 schema per source | Accepted | `search_path=msrc` for both roles (D1, D5) |
| ADR-003 own versioned DTOs | Accepted | D10, D11; upstream types stay inside the module |
| ADR-004 server emits 3.0 | Accepted | Additive operations and schemas only |
| ADR-005 cursor pagination | Accepted | No MSRC paging (O2); its MSRC bullet is a doc update |
| ADR-006 skip and flag | Accepted | Whole-feed failure keeps the rows (D6) |
| ADR-007 pinned upstream, config release scope | Proposed | Code pinned in `go.mod`; data ref signed off by the owner (O1); not otherwise relied on |
| ADR-008 no auth, loopback default | Accepted | Unchanged |

No conflict, so no superseding ADR is needed.

### Sources for versions, names and keys

| Item | Source |
|---|---|
| `github.com/vulsio/windows-vuln-feed` `v0.0.0-20261125090156-eaf98924d2a7` | proxy.golang.org `.info` and `.zip`, 2026-11-25 |
| Model types and fields | `pkg/vulnerability/model/types.go`, `pkg/supercedence/model/types.go` at `eaf98924d2a7` |
| `dist/` paths and file shape | `pkg/cmd/root.go:64,79` at `eaf98924d2a7`; files downloaded and read 2026-11-25 |
| GitHub commits API with `application/vnd.github.sha`; 422 on unknown ref; limit 60 | `curl` against `api.github.com`, 2026-11-25 |
| `raw.githubusercontent.com` 200 by SHA and branch, 404 on unknown SHA | `curl`, 2026-11-25 |
| `pgx.CopyFromFunc`, lazy `pgxpool` | pgx v5.13.0 (`go.mod`), `copy_from.go:70`, `pgxpool/pool.go` |
| Huma v2.41.0 | `go.mod` |
| PostgreSQL rejects U+0000 in `jsonb` and `text` | `../vulnerability-feed/DEPENDENCIES.md:80`, observed on PostgreSQL 18 |
| `VULNFEED_SOURCES_MSRC_*` names | the existing binding rule (spec service-config, "Environment variable names") |

## Risks / Trade-offs

- **[A format change reaches us without a bump PR, because data follows `main`]** → The decoder is strict about framing and IDs (D3). A failure keeps the old data and flags `unavailable`. Rollback is `sources.msrc.ref` set to the last good SHA. Unknown JSON fields are ignored, since upstream adds fields only when its types change; the coverage test catches type changes at the next bump.
- **[Anonymous GitHub API limit, 60 per hour per IP]** → One call per run. When it is exhausted the load is `unavailable`, and the next run retries.
- **[proxy.golang.org cannot fetch older commits of the 7.6 GB repository]** → Pin a commit the proxy serves, which in practice is a recent `main`. The model types are identical across every commit since 2023.
- **[`raw.githubusercontent.com` caches branches for 5 minutes]** → We fetch by SHA, never by branch.
- **[Unchanged-commit skip hides a manual table edit]** → Only `ingest` writes. Clearing `load_meta` forces a reload; `deploy/README.md` documents that.
- **[Microsoft data terms are unclear; MIT covers upstream code]** → The data is fetched by the user at ingest, never redistributed in images or test fixtures (D11).
- **[The 574 records without a CVE ID cannot be reached]** → Owner decision O5. They are stored, so a looser pattern later needs no re-ingest.
- **[The module zip carries 11 MB of `dist/` data into the module cache]** → A build-time cost only. The binary includes only the two type packages.

## Migration Plan

- **Deploy:** nothing to migrate. Schema `msrc` exists (`db.Prepare`), and the first `ingest msrc` creates the tables (D5).
- **Rollback of data:** set `sources.msrc.ref` to an earlier SHA and re-ingest.
- **Rollback of code:** revert the change. The `msrc` tables stay and are inert, and the status row stays (spec source-status, "Status history is never erased").
- **Merge:** rebased on `add-cpe-module` (2026-11-26). Regenerate `api/` with `spec` in task 7.3. `info.version` stays `0.1.0`.

## Open Questions

- **Q-001:** touched. MSRC gets its own optional `stale_after`; a value can be set once phase 3 shows the cadence (upstream publishes daily).
- **Q-005:** related, not answered. windows-vuln-feed's CI still publishes daily (`update.yml:4`), unlike the go-cve and goval CI Q-005 asks about. If it stops, the result is Q-008's case.
- **Q-008:** touched, not answered. An upstream that stops committing keeps `msrc` `ok`, because each run succeeds on the same commit. The recorded commit SHA makes the freeze visible in `/v1/sources`. Q-008's file-timestamp trigger would make it `stale`; it stays open.
- **Q-009:** answered (mounted config file, `add-cpe-module` D13). This change depends on it.
- **New, deferrable:** none.
