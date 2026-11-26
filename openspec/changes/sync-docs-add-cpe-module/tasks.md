# Tasks

Documentation only, in this worktree. Each task is one commit, `sync-docs-add-cpe-module: <step> (<task>)`. The source for every figure is `openspec/changes/archive/2026-11-26-add-cpe-module/measurements.md` (design D2). These are doc edits, so there are no failing tests to write. Each task's check is a `grep` that shows the old text gone and the new text present. Nothing under `docs/` other than `docs/architecture/` is touched, and `machine-readable/*.json` is not edited.

## 1. ADRs (design D1, D4)

- [x] 1.1 `adr/ADR-005-cursor-pagination.md`:
  - **Status:** append "CPE module reads amended 2026-11-26, `add-cpe-module` O1".
  - **Decision:** a "CPE module lists" point: `listCpeVendorProducts` and `listCpes` page over cached sorted sets (the pair set, and per-pair CPE lists in an LRU of 128), sorted in Go in byte order, with `\x00`-joined cursor keys; the cache drops when `cpe.fetch_meta.LastFetchedAt` changes (`add-cpe-module` D6).
  - **Consequences, Positive:** the coupling to upstream tables covers three kinds of read. The third is the `cpe` module's narrow reads of `categorized_cpes`, filtered by `fetch_type` and matched with `=`, named from `models.CategorizedCpe` (`TestReadsMatchUpstream`, `TestCpeTableName`; O1).
  - **New risks:** `serve` holds 379 to 424 MB with every CPE cache built, mostly the 2,093,696 cached titles, within the owner's 512 MB budget (O6).
  - **Validation:** CPE lists 0.42 s first, about 1 ms warm (`listCpeVendorProducts`); 33 ms first for `listCpes` `linux/linux_kernel`.

  Check: `grep -n "categorized_cpes\|512 MB\|add-cpe-module" adr/ADR-005*` shows each item.
- [x] 1.2 `adr/ADR-001-embed-upstream-libraries.md`:
  - the linkname consequence: the `cpe` module linknames go-cpe's `db.newDB` (TEST-021 for `cpe`, `internal/source/cpe` `TestNewDBName`);
  - the direct-read consequence becomes three places, adding `categorized_cpes`: as the read-only role for `serve`'s narrow reads (`add-cpe-module` O1, D5), and as the ingest role for the commit check after each insert, since upstream ignores `Commit`'s result (D3, O5);
  - the risk line names `TestReadsMatchUpstream`, `TestCpeTableName`, `TestLoadDetectsUncommittedInsert` and `TestFieldCoverage`.

  Check: `grep -n "categorized_cpes\|TestLoadDetectsUncommittedInsert" adr/ADR-001*`.

## 2. Architecture and domain model (design D2, D4, D5)

- [x] 2.1 `06-ARCHITECTURE.md`, components and operations:
  - the `internal/source/cpe` row: "Store wrapping go-cpe `db.DB`; narrow reads of `categorized_cpes`; mapper; Huma ops; ingest glue with the commit check" (D1, D3, D5);
  - a **"CPE operations"** section after "CVE operations", from D6, D8 and D9:
    - `listCpes` matches vendor and product exactly; `%` and `_` are literal;
    - a pair with no CPE answers an empty page;
    - `searchCpes` uses Jaro over the cached titles of enabled feeds; `title` is 1 to 128 characters (O7), `limit` 1 to 50, default 50;
    - the order is score, then title, then `uri`;
    - disabled feeds are masked; a never-loaded schema answers empty; an unreachable database answers 503.

  Check: `grep -n "CPE operations\|1 to 128" 06-ARCHITECTURE.md`.
- [x] 2.2 `06-ARCHITECTURE.md`, pagination, reads, configuration and deployment:
  - **"Pagination (ADR-005)":** the page schemas gain `PageCpeVendorProduct` and `PageCpeEntry`; the Order bullet gains pairs and CPE entries (byte order, current before deprecated, `\x00`-joined keys); the cache bullet names the `cpe` module's cache; a "Measured" bullet for CPE (D2): list latencies, search 1.42 s first and at most 0.84 s warm, `serve` 379 to 424 MB against the 512 MB budget (O6).
  - **"Narrow reads":** a paragraph on the `cpe` module's reads of `categorized_cpes`, as the read-only role, and the ingest-role commit check, with their tests (D3, D5). Name the upstream `LIKE` finding as the reason the reads match with `=`.
  - **Configuration block:** `sources.cpe.stale_after` under `cpe`.
  - **"Local deployment":**
    - the Q-009 sentence becomes the settings file: `deploy/config.yaml`, mounted read-only at `/etc/vulnfeed/config.yaml` in `vulnfeed` and `ingest` with `--config`; `VULNFEED_CONFIG_FILE` names another; environment variables win (D13);
    - the services table notes the mount;
    - the `e2e.sh` paragraph adds the CPE `vuls` load and the settings-file checks (22 checks).

  Check: `grep -n "keep their defaults under compose\|Q-009" 06-ARCHITECTURE.md` shows only the answer.
- [x] 2.3 `04-DOMAIN-MODEL.md` (design D5):
  - `CpeVendorProduct`: the values are the WFN values upstream stores, special characters escaped with a backslash;
  - `CpeEntry`: `uri` (2.2), `formattedString` (2.3), `deprecated`. Remove "decided in phase 2" and cite O2;
  - `CpeMatch`: `title`, `score` (Jaro, above 0 and at most 1), `uri`, `formattedString`, `deprecated`;
  - add `CpeSearchResult`, `matches[]` ordered by score, then title, then `uri`, at most `limit`.

  Check: `grep -n "decided in phase 2" 04-DOMAIN-MODEL.md` is empty.

## 3. Requirements and quality attributes (design D2, D4)

- [ ] 3.1 `02-REQUIREMENTS.md`:
  - FR-006 acceptance: pairs and CPEs page 50 with cursors, exact match; search `title` 1 to 128 characters (O7), `limit` 1 to 50, default 50, `CpeSearchResult`;
  - NFR-003: the CPE figures (392 s, 4.79 GiB sampled peak, 913 MB, 8.68 GiB peak `/tmp`), citing `add-cpe-module` `measurements.md`;
  - "Concurrent ingest and serve": go-cpe deletes and inserts one fetch type in one transaction (`db/rdb.go:292-366` at v0.10.0) but ignores `Commit`'s result, which the load checks (D3);
  - A-005: held for the CPE feeds too (the `nvd` GHCR artifacts and the `vuls` file, read anonymously, 2026-11-25).

  Check: `grep -n "go-cpe, goval and MSRC are unverified" 02-REQUIREMENTS.md` is empty.
- [ ] 3.2 `03-QUALITY-ATTRIBUTES.md`: the open-measurement line drops CPE ("measured: see NFR-003"); the cache paragraph adds the CPE caches: 379 to 424 MB with every CPE cache built, within the 512 MB budget (O6). Check: `grep -n "for CPE and OVAL" 03-QUALITY-ATTRIBUTES.md` is empty.

## 4. Roadmap, validation, questions, index (design D2, D3)

- [ ] 4.1 `08-IMPLEMENTATION-ROADMAP.md`: an "Update 2026-11-26, `add-cpe-module`" note after the `speed-up-cpe-matching` one:
  - phase 2's CPE half is built: CPE ingest and FR-006;
  - Q-009 is answered (the settings file);
  - TEST-019 for CPE is measured, with O6 and O7;
  - the phase 2 gate items stay OVAL's, so no gate moves;
  - OVAL with S3 and the MSRC module are next.

  Check: the note is present.
- [ ] 4.2 `09-VALIDATION-PLAN.md`:
  - the intro adds `add-cpe-module`'s runs: `make test-integration`, `make e2e` (22 checks), and the measurement;
  - the CPE results: TEST-004 (`TestServeReadsReadOnly`), TEST-008 (CPE goldens, `TestFieldCoverage`), TEST-011 (`TestIngestCpeFeedFailsExit3`), TEST-012 (`TestServeCpeOperations` walks), TEST-014 (`TestServeCpeDisabledFeedWithOldRows`, `TestSpecIgnoresCpeConfig`), TEST-017 (the CPE part and the settings file), TEST-019 (the D2 figures), TEST-021 (pass for `cpe`);
  - "Claims that are not verified": drop CPE from the full-ingest line and go-cpe from the delete-then-insert line.

  Check: `grep -n "cpe. and .oval. come with their modules\|CPE, OVAL and MSRC wait" 09-VALIDATION-PLAN.md` is empty.
- [ ] 4.3 `10-OPEN-QUESTIONS.md`: Q-009 in the answered form (design D3), citing `add-cpe-module` D13. Check: its decision cell starts with "**Answered 2026-11-25**".
- [ ] 4.4 `README.md`: the status line says `add-cpe-module` is built and archived: phase 2's CPE half, Q-009 answered; OVAL with S3, and MSRC, next. The date becomes 2026-11-26. Check: `grep -n "Phases 2 and 3 are next" README.md` is empty.

## 5. Agent instructions (design D6)

- [ ] 5.1 `openspec/config.yaml`: the `serve` invariant in `context` adds that the `cpe` module reads go-cpe's `categorized_cpes` itself (serve's narrow reads and ingest's commit check), each pinned by a test. Check: `grep -n categorized_cpes openspec/config.yaml`, and `openspec validate --all --strict` passes.
- [ ] 5.2 `CLAUDE.md`: no edit. Check that each name it gives for the `cpe` module exists: `ls internal/source/cpe/{table,rows,load}.go`, and `grep -rn "func TestReadsMatchUpstream\|func TestCpeTableName\|func TestLoadDetectsUncommittedInsert\|func TestFieldCoverage" internal/source/cpe`. Record the result in the commit message; edit `CLAUDE.md` only if a name is wrong.

## 6. Final checks

- [ ] 6.1 Grep the edited files for stale text: "decided in phase 2", "keep their defaults under compose", "go-cpe, goval and MSRC are unverified", and "come with their modules" next to `cpe`. Then run lint (`go tool -modfile=tools/go.mod golangci-lint run`), `go test ./...`, `make hooks-test` and `openspec validate --all --strict`. Verify: all pass, and nothing outside the listed files changed (`git diff --stat master`).
