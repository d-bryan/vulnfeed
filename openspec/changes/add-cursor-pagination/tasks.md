# Tasks

Each task is one commit, `add-cursor-pagination: <step>`, written as spec scenario, then failing test, then code. Unit tests run with `go test ./...`. Integration tests (`//go:build integration`) run with `make test-integration`, through testcontainers on Podman (CLAUDE.md, "Local environment"), against the existing CVE fixtures of `internal/source/cve/load_integration_test.go`.

## 1. Pagination helper (`internal/api`, spec `pagination`; D2)

- [x] 1.1 Write failing tests in `internal/api/page_test.go` for the generic page helper over a sorted slice:
  - a first page of `limit` items with a `nextCursor`;
  - no `nextCursor` on the last page, and an empty set gives no items and no cursor;
  - a cursor resumes strictly after its key, including a key no longer in the set;
  - a cursor that is not base64url, or whose key the parser rejects, gives a 422 error at `query.cursor`.

  Verify: `go test ./internal/api -run Page` fails on the missing helper.
- [x] 1.2 Implement the helper (`base64.RawURLEncoding` cursor, binary search on the key) and a shared `limit` input pattern (`minimum`, `maximum` and `default` tags). Verify: the 1.1 tests pass; `go test ./internal/api` passes.

## 2. Linknamed CPE helpers (`internal/source/cve`; D4)

- [x] 2.1 Write failing unit tests in `driver_test.go`:
  - `TestCandidatesLinkname`: `candidates` with a malformed URI returns upstream's `naming.UnbindURI` error before touching the connection;
  - `TestFilterByCpeLinkname`: `filterByCpe` on a hand-built `models.CveDetail` with one matching and one non-matching NVD record keeps only the matching one.

  Verify: they fail to build without the declarations.
- [x] 2.2 Add the two `//go:linkname` declarations next to `newDB`, with doc comments naming the upstream symbols and v0.16.2. Verify: the 2.1 tests pass, and `golangci-lint run` passes on `driver.go`. **If the method link cannot be made to work, stop and go back to the owner** (design D4, O3 fallback).

## 3. Masked CVE ID reads (D3)

- [x] 3.1 Write a failing integration test, `TestFeedIDReadsMatchUpstream`:
  - with every feed loaded from the fixtures, the union of the eight narrow reads equals upstream `GetCveIDs()` as a set;
  - with `cisco` disabled, an ID only in `cisco` is absent;
  - run as the read-only role, the reads create no table or row (as `TestServeEmptySchemaCreatesNothing`).

  Verify: `make test-integration` fails on the missing reads.
- [x] 3.2 Implement table and column names from upstream model types through `gorm.io/gorm/schema.Parse`, the lazily opened `pgxpool`, and the per-feed `SELECT DISTINCT` reads with `pgx.Identifier` quoting. Make `gorm.io/gorm` a direct dependency in `go.mod` (no version change). Verify: 3.1 passes; `go mod tidy` leaves `go.mod` with no other change.

## 4. List cache and invalidation (D1, D8)

- [x] 4.1 Write failing unit tests with a fake driver:
  - a second request with the same `LastFetchedAt` does not rebuild;
  - a changed `LastFetchedAt` drops every entry;
  - concurrent first requests build once (singleflight);
  - `42P01` gives an empty result and caches nothing;
  - an unreachable database gives `ErrUnavailable` and caches nothing;
  - the per-CPE LRU evicts past 128 entries;
  - each build logs one `info` line with entry, count and duration.

  Verify: `go test ./internal/source/cve -run Lists` fails.
- [x] 4.2 Implement `lists` in the `cve` store with `golang.org/x/sync/singleflight` and the stamp check. Verify: the 4.1 tests pass.

## 5. `listCveIds` without `cpe` (spec `cve-source` "List CVE IDs"; `pagination`)

- [x] 5.1 Write failing API tests with a fake `Reader`:
  - default `limit` 50 with a `nextCursor`;
  - `limit=51` and `limit=0` are 422 naming `limit`;
  - a malformed cursor is 422 naming `cursor`;
  - `CVE-2024-9999` before `CVE-2024-10000`;
  - `GET /v1/cves/ids` reaches `listCveIds`, not `getCve` (route precedence);
  - a nil reader gives 503.

  Verify: they fail.
- [x] 5.2 Implement `Store.ListIDs` (D3 set, numeric order) and the `listCveIds` operation. Verify: 5.1 passes. An integration test on the fixtures shows an ID only in a disabled feed absent (TEST-014's list case).

## 6. CPE lists (spec `cve-source` "List CVE IDs by CPE", "List CVEs by CPE"; D4)

- [x] 6.1 Write failing tests:
  - a `cpe` that `naming.UnbindURI` rejects is 422 naming `cpe` on both operations;
  - a missing `cpe` on `listCvesByCpe` is 422;
  - on the fixtures, the IDs of `listCvesByCpe`'s pages equal `listCveIds?cpe=`'s, in the same order;
  - a detail keeps only its matching NVD record;
  - a match only in a disabled feed is absent.

  Verify: they fail.
- [x] 6.2 Implement the per-CPE list (candidates, `Get` at concurrency 8, mask, filter, keep rule), `Store.ListByCpe`, the `cpe` parameter on `listCveIds`, and `listCvesByCpe`. Verify: 6.1 passes.

## 7. Advisory mappings (spec `cve-source` "List advisory mappings"; D5)

- [x] 7.1 Write failing tests:
  - each of `euvd`, `fortinet`, `paloalto` and `cisco` pages `AdvisoryCves` ordered by `advisoryId`, with sorted, deduplicated `cveIds`;
  - `jvn`, with `jvn` enabled or not, and `redhat` are 404;
  - a disabled `cisco` is an empty page with no `nextCursor`.

  Verify: they fail.
- [x] 7.2 Add the `AdvisoryCves` DTO, `Store.ListAdvisories` and `listCveAdvisories`. Verify: 7.1 passes.

## 8. Lifecycle (spec `cve-source`, modified requirements; D7)

- [x] 8.1 Extend the integration tests:
  - on a never-loaded schema, `GET /v1/cves/ids`, `/v1/cves/by-cpe?cpe=cpe:/a:paloaltonetworks:pan-os` and `/v1/cves/advisories/cisco` are 200 with no items and no `nextCursor`;
  - with PostgreSQL stopped, they are 503 with no host, role or password in the body;
  - after a restart they answer again. *Apply note:* a restarted test container comes back on another port, so this is shown at unit level, as `add-cve-module` did: `TestOpenRetries` (the driver reopens) and `TestListsErrorsNotCached` (a failed list build is not kept).

  Verify: `make test-integration` passes.

## 9. Contract (D6)

- [x] 9.1 Regenerate `api/` with `go run ./cmd/vulnfeed spec`. Check that both files gain `listCveIds`, `listCvesByCpe` and `listCveAdvisories` (tag `cve`) and the schemas `PageString`, `PageCveDetail`, `PageAdvisoryCves` and `AdvisoryCves`, each with `additionalProperties: true`. Check that `info.version` stays `0.1.0` and nothing else changes. Verify: the `api-contract` tests and `git diff --stat api/` show only the additions; commit `api/`.

## 10. Cursor walk (TEST-012; spec `pagination`)

- [x] 10.1 Write the integration test `TestCursorWalk`. On the fixtures, a walk of `listCveIds`, of `listCveIds?cpe=` and `listCvesByCpe` for one fixture CPE, and of `listCveAdvisories` for each loaded advisory feed, at `limit=1` and at the default, returns each item exactly once in order. Verify: `make test-integration` passes.
- [x] 10.2 Add the cases "Cursors survive a re-ingest" and "Lists follow the latest load": take a `nextCursor`, re-load a feed with one more CVE, continue the walk without error, and see the new CVE in a fresh walk with no `serve` restart. Verify: `make test-integration` passes.

## 11. Measurement (TEST-019; D10)

- [ ] 11.1 On a fresh `vulnfeed-local` stack (check ports 5432 and 8080 first), run a full default `ingest cve`. Then measure what D10 lists and write `openspec/changes/add-cursor-pagination/measurements.md`, ending with whether ADR-005's reversal trigger is met. Verify: the file has every D10 figure, and the stack is removed with `down -v`.

## 12. Final checks

- [ ] 12.1 `go tool -modfile=tools/go.mod golangci-lint run`, `go test ./...`, `make test-integration`, `make e2e`, `openspec validate --all --strict`, and `go run ./cmd/vulnfeed spec` leaving `api/` with no diff. Verify: all pass; `make check` passes.
- [ ] 12.2 Confirm that design D9 still lists every doc update, adding what apply changed. Verify: D9 matches the commits (`git log --oneline --grep '^add-cursor-pagination:'`).

## Workflow follow-up

- Archive the change after the owner's review. The archive hook then scaffolds `sync-docs-add-cursor-pagination` for the D9 doc updates.
