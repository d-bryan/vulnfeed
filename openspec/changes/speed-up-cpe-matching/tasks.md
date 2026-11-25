# Tasks

Each task is one commit, `speed-up-cpe-matching: <step>`, written as failing test, then code. Integration tests run with `make test-integration` (testcontainers on Podman).

## 1. Measure first (design D1)

- [x] 1.1 Write failing tests in `driver_test.go`:
  - `TestMatchRowLinkname`: `matchRow("cpe:/o:linux:linux_kernel:6.1", <CpeBase for linux_kernel with versionEndExcluding 6.2>)` is a rough match, and a different product is no match;
  - `TestSamePVPLinkname`: same and different part, vendor and product.

  Verify: they fail to build.
- [x] 1.2 Add the `//go:linkname` declarations `matchRow` (`db.match`) and `samePVP` (`db.isSamePartVendorProduct`), with doc comments naming v0.16.2, and `BenchmarkMatchRow`. Verify: the 1.1 tests pass; `go test -bench MatchRow -run '^$' ./internal/source/cve` reports a per-call time.
- [x] 1.3 On a fresh `vulnfeed-local` stack (check ports 5432 and 8080 first) with a full default `ingest cve`, as the read-only role:
  - count the CPE rows per child table for `linux_kernel` and `pan-os`;
  - time the six joined `SELECT`s;
  - project the first request (query time + rows × 1.2's per-call time).

  Write the figures to `measurements.md`. Keep the stack up for 4.3. Verify: the file states the projection against the 11.4 s gate. **If the projection is above the gate, stop and go back to the owner.**

## 2. Equivalence oracle (design D4)

- [x] 2.1 Write the failing integration test `TestCpeRowsMatchPerCVEPath`. Its fixtures cover:
  - NVD, Fortinet, Palo Alto and Cisco alone;
  - VulnCheck alone and with an NVD row;
  - JVN alone and with a Cisco row;
  - an NVD row failing on version next to a VulnCheck row that would match;
  - NVD disabled making a VulnCheck row count;
  - a versioned and an unversioned request.

  For each, the new row-based list equals the list built through `eachMatch`. Verify: it fails to build without the row path.

## 3. Row-based CPE lists (design D2, D3)

- [x] 3.1 Implement the CPE-row reads: names from upstream's models through `gorm.io/gorm/schema`, one query per enabled CPE-bearing feed on the read-only pool, rows scanned into `models.CpeBase`, the never-migrated and unreachable cases as in `ids.go`. Verify: 2.1 compiles, and a unit test of the generated SQL names all six child tables and their foreign keys.
- [x] 3.2 Implement the per-CVE decision (D3) and switch `cpeIDs` to the row path; `CpeDetails` keeps `eachMatch`. Verify: `TestCpeRowsMatchPerCVEPath`, `TestCpeListsOnFixtures` and `TestCursorWalk` pass; `go test ./...` passes.

- [x] 3.3 Only CVE IDs in CPE lists (design D7, owner decision O2, added at apply). First a failing integration test, `TestCpeListsKeepOnlyCveIDs`: a Palo Alto row and a Cisco row whose `cve_id` is an advisory ID (`PAN-SA-…`, `cisco-sa-…`), matching the CPE next to a CVE that also matches; `ListIDs` lists the CVE only, and a cursor walk at `limit=1` reaches the end. Then make `cpeRowIDs` skip non-`CVE-` IDs. Verify: the test passes, and so do `TestCpeRowsMatchPerCVEPath`, `TestCpeListsOnFixtures` and `go test ./...`.

## 4. Measure after and tidy (design D5)

- [x] 4.1 Remove the `candidates` linkname and its test if nothing uses it any more. Verify: `golangci-lint run` reports no unused code; `go test ./...` passes.
- [x] 4.2 Rebuild `serve` (`make image`), recreate it on the 1.3 stack, and measure the first and warm requests for `linux_kernel` and `pan-os` and `serve`'s memory. Check that the ID sets equal the counts from `add-cursor-pagination` (22,230 and 330). Add the figures to `measurements.md`, then remove the stack with `down -v`. Verify: the file has before and after figures, and the counts match. After 3.3, `pan-os` is 299: the 330 less its 31 advisory IDs, walked to the end.

## 5. Final checks

- [ ] 5.1 Run lint, `go test ./...`, `make test-integration`, `make e2e`, `openspec validate --all --strict`, and `spec` with no diff in `api/`. Verify: all pass.
- [x] 5.2 Update design D6 with what apply changed. Verify: D6 matches the commits.

## Workflow follow-up

- Archive the change after the owner's review. The archive hook then scaffolds `sync-docs-speed-up-cpe-matching`, which applies the ADR-005 amendment.
