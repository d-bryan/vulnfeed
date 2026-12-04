# Tasks

Documentation only, in this worktree, which is based on `1fc6c36`. Each task is one commit, `sync-docs-add-oval-module: <step> (<task>)`.

Sources:
- every figure comes from `openspec/changes/archive/2026-11-26-add-oval-module/measurements.md` (design D4);
- every rule comes from that change's design (S3 D1, O1 to O10, D1 to D16) and its synced specs (`oval-source`, `service-config`, `service-cli`, `ingest-runs`, `local-deployment`).

These are doc edits, so there are no failing tests to write. Each task's check is a `grep` showing the old text gone and the new text present. Nothing under `docs/` other than `docs/architecture/` is touched, and `machine-readable/*.json` is not edited. Paths below are relative to `docs/architecture/` unless they say otherwise.

## 1. Evidence (design D10)

- [x] 1.1 Check ports 5432 and 8080 are free (`lsof -nP -iTCP:<port> -sTCP:LISTEN`), then run `make e2e` here, at the archived code (project `vulnfeed-e2e`). Record the result, the date and `1fc6c36` in the commit message of task 3.4.

  If any check fails, stop for the owner: a code fix belongs to a new change.

  Check: the run ends with every check passing, 38 in all (`grep -cE '^\s*check "' ../../deploy/e2e.sh` gives 38).

## 2. ADRs (design D1, D2, D3)

- [x] 2.1 `adr/ADR-007-pinned-upstream-and-config-release-scope.md`:
  - Status: `Accepted (owner, add-oval-module O5, 2026-11-26)`;
  - the windows-vuln-feed note loses "…the rest of this ADR, which stays Proposed" and keeps the rest.

  Check: `grep -n "Status" adr/ADR-007*` shows Accepted; `grep -n "stays Proposed" adr/ADR-007*` finds nothing.
- [x] 2.2 `adr/ADR-001-embed-upstream-libraries.md`:
  - **Consequences:** the dated amendment note, in archived design D4's wording (the non-modular `fetcher/fedora` and the `models/ubuntu` converter; `TestFedoraPortMatchesUpstream`, `TestUbuntuPortMatchesUpstream`; the decision is unchanged).
  - **Linkname sentence:** "The `cve` and `cpe` modules each linkname…" gains `oval` (TEST-021, `TestNewDBName`).
  - **Direct table reads:** the Debian advisory read (O4; `TestDebianAdvisoriesMatchUpstream`, `TestOvalTableNames`) and the paged package reads (O9; `TestPackagePagesMatchUpstream`, `TestReleaseRulesMatchUpstream`).
  - **Validation:** the bump check diffs `commands/fetch-*.go`, `fetcher/fedora` and `models/ubuntu`, and the list gains `TestOvalFieldCoverage`.

  Check: `grep -n "fetcher/fedora\|models/ubuntu\|TestPackagePagesMatchUpstream\|oval" adr/ADR-001*`.
- [x] 2.3 `adr/ADR-005-cursor-pagination.md`:
  - Status gains `amended 2026-11-26 (add-oval-module O9, O10)`; FR-007 joins the Requirement IDs;
  - an "OVAL" bullet: one cached advisory list per (family, release), stamped by `GetLastModified` with only that key dropped, an LRU of 64, Debian's list from a narrow read (O4); `listOvalByPackage` paged by `definitionId` over a per-request ID read, uncached (O9, D16);
  - "Option 3's SQL is now used for matching only, not for paging" gains the package pages' ID read;
  - the coupling list gains the two OVAL reads and their four tests;
  - risks gain O10's figures (111.4 MB live list data; about 640 MB container memory, recorded and not gated);
  - validation gains the OVAL TEST-012 cases (`TestServeOvalOperations`, `TestOvalPackagePages`, `TestPackagePagesMatchUpstream`).

  Check: `grep -n "add-oval-module\|FR-007\|definitionId\|111" adr/ADR-005*`.

## 3. `06-ARCHITECTURE.md` (design D1, D4, D7, D8, D10)

- [x] 3.1 Status, components, wiring and trust:
  - **Status line:** drop "ADR-007 remains Proposed until the owner signs it off" (D1).
  - **`internal/source/oval` row:**
    - holds: the family table, per-distro build steps, the ported non-modular Fedora fetcher (S3 D1) and Ubuntu converter (O8), the shared load with the empty-load check (D6), the linknamed read driver, the store with the configured-release check (D8), the Debian read and the paged package reads, the advisory cache, the mappers and the Huma ops;
    - depends on: goval v0.15.3 `db`, `fetcher/*` and `models/*`;
    - failure: per-release skip and flag; one transaction per root, so a SUSE release is several; port drift is caught by `TestFedoraPortMatchesUpstream`, `TestUbuntuPortMatchesUpstream` and `TestOvalFieldCoverage` (D8).
  - **`third_party` row:** `goval-dictionary/` with its LICENSE for the ports.
  - **Wiring:**
    - `newSources` returns `cve`, `cpe`, `oval`, `msrc`;
    - `moduleDeps{Ready, Sources, CVE, CPE, OVAL, MSRC, Logger}`; `serve` builds `oval.NewStore`;
    - `newServeHandler` closes the four stores with the pool.
  - **Trust boundaries:** after "Fetches use TLS.", the exception. Amazon Linux 2's extras catalog (`http://amazonlinux.default.amazonaws.com/2/extras-catalog.json`) is plain HTTP, with no HTTPS endpoint; an on-path attacker could hide extras topics or steer which `cdn.amazonlinux.com` paths are read, not the host or the TLS-fetched data. It is carried into phase 4's `review-security-pass` (archived D5, O6).

  Check: `grep -n "remains Proposed\|will go before\|three stores" 06-ARCHITECTURE.md` finds nothing; `grep -n "extras-catalog\|OVAL, MSRC\|four stores" 06-ARCHITECTURE.md` finds the new text.
- [x] 3.2 API, OVAL operations, pagination and performance:
  - **API table:** `listOvalByPackage` paged, 25 (O9).
  - **An "OVAL operations" section** after "MSRC operations" (archived D7, D8, D9, D11, D16; spec `oval-source`):
    - 404 problem+json for an unknown family or an unconfigured release, without reading (BR-003);
    - a SUSE release configured without a dot also serves `<rel>.<n>` (O1);
    - `arch` narrows packages for amazon, oracle and fedora only;
    - `cveId` must match `^CVE-\d{4}-\d{4,}$` (422), `{name}` is 1 to 256 characters, and `limit` is 1 to 25;
    - `listOvalByCve` answers an `OvalDefinitions` object;
    - before the first load: empty results; database unreachable: 503 naming no host, role or password; other read errors: 500 hiding the cause.
  - **Pagination:** the page schemas gain `PageOvalDefinition` and `PageOvalAdvisoryCves`; orders: `definitionId` in byte order, `advisoryId` in byte order with `cveIds` numeric; caches: the OVAL advisory cache as in ADR-005 (a stamp before 1970 means never loaded), and package pages uncached.
  - **Performance figures (D4):** worst package page 1.88 MB at 0.157 s warm; `listOvalByCve` at most 0.068 s warm; advisory lists 111.4 MB live data (about 640 MB container, not gated); a full `OES-release` walk takes 238.5 s.

  Check: `grep -n "OVAL operations\|PageOvalDefinition\|1.88 MB\|<rel>.<n>" 06-ARCHITECTURE.md`; the `listOvalByPackage` table row no longer says "no".
- [x] 3.3 Configuration, release matrix and upstream globals:
  - **Configuration:**
    - "`sources.cve` exist today; the other `sources` sections arrive with their modules" becomes "every source has its section" (D7);
    - the environment rule maps dots and hyphens to underscores, for example `VULNFEED_SOURCES_OVAL_SUSE_OPENSUSE_LEAP` (archived D12);
    - the oval block gains `stale_after` (commented, no default), the release rule `^[0-9]+(\.[0-9]+)?$`, and the YAML note: quote releases, because an unquoted `16.0` is a float and is rejected; integers are accepted. Environment lists are comma-separated, and emptying a family needs the file.
  - **Release matrix evidence:** the heading date becomes 2026-11-26.
    - Ubuntu: loads through the ported converter; goval's own loads no packages from Canonical's current feeds (O8).
    - Fedora: goval's fetcher fails on the retired Modular repository; the ported non-modular fetcher loads 45 and 44 (S3 D1).
    - SLES: 12 verified (S3). One root per service pack (15, 15.1 to 15.7; 12, 12.1 to 12.5), served under the configured `15` and `12` (O1).
    - AL2: "so it will show `stale`" becomes "it stays `ok` while it loads; staleness is age since the last success (Q-008)", plus the plain-HTTP catalog (O6).
    - Leap 15.6: past end of life (2026-04-30), its file frozen since 2026-06-25, kept in the defaults (O6).
  - **Upstream globals:**
    - "`cve` sets go-cve's in `internal/source/cve/version.go`" names `cpe` and `oval` (D7);
    - the `batch-size` sentence gains "OVAL measured at 25: 6 min 29 s" (D4).

  Check: `grep -n "arrive with their modules\|will show \`stale\`\|data unverified\|12 unverified" 06-ARCHITECTURE.md` finds nothing; `grep -n "OPENSUSE_LEAP\|ported converter\|15.7\|6 min 29 s" 06-ARCHITECTURE.md` finds the new text.
- [x] 3.4 Narrow reads, stores, local deployment, consistency and security:
  - **"Narrow reads":** an `oval` paragraph (D8):
    - the Debian advisory read (`debian_advisories.go`, because upstream's `dsa != ""` fails on PostgreSQL; `TestDebianAdvisoriesMatchUpstream`, `TestOvalTableNames`; O4);
    - the paged package reads (`pages.go`: matching IDs by `SELECT DISTINCT`, then one page through GORM with goval's preloads; `TestPackagePagesMatchUpstream`; the release rules and `filterByRedHatMajor` port held by `TestReleaseRulesMatchUpstream`; O9);
    - names come from `table.go`.
  - **Store paragraph:** the `oval` store opens lazily and follows the same 503 and retry rules (archived D7, D11).
  - **Local deployment:** "30 checks" becomes 38, with task 1.1's date and commit. An OVAL bullet lists `ingest oval --family alpine --release 3.24`, the three operations (the package one paged), `debian/11` → 404, and alpine 3.99 → exit 1 and `unavailable` (D10).
  - **Consistency:** OVAL replaces per root inside `InsertOval`'s transaction, with the commit checked. A SUSE release is several transactions, so a failure can leave some service packs new. The OVAL cache drops a key when its root's load time changes (archived D3, D9).
  - **Security:** the AL2 plain-HTTP exception, pointing to the trust-boundary text (3.1).

  Check: `grep -n "debian_advisories.go\|pages.go\|38 checks\|per root\|extras" 06-ARCHITECTURE.md`; `grep -n "30 checks" 06-ARCHITECTURE.md` finds nothing.

## 4. Domain model (design D2 context; archived D10, O3)

- [x] 4.1 `04-DOMAIN-MODEL.md`:
  - **OVAL context:** integrations gain the ported Fedora fetcher and Ubuntu converter.
  - **"Field lists marked TBD are settled when each mapper is written":** no TBD remains; reword it to say the lists are final for v0.1.0.
  - **`OvalDefinition`:** gains `debian` (Debian only), and "Package fields TBD" goes.
  - **New rows:**
    - `OvalAdvisory` {severity, cves[], bugzillas[], affectedResolutions[], affectedCpes[], affectedRepository, issued, updated};
    - `OvalCve` {cveId, cvss2, cvss3, cwe, impact, href, public};
    - `OvalBugzilla` {bugzillaId, url, title};
    - `OvalResolution` {state, components[]};
    - `OvalPackage` {name, version, arch, notFixedYet, modularityLabel};
    - `OvalReference` {source, refId, refUrl};
    - `OvalDebian` {dsa, moreInfo, date};
    - `OvalDefinitions` {definitions[]};
    - `OvalAdvisoryCves` {advisoryId, cveIds[]};
    - dates are RFC 3339, omitted when goval stores a placeholder.
  - **`Page[T]` examples:** `PageOvalDefinition`, `PageOvalAdvisoryCves`.
  - **`ingest oval` row:** one transaction per root (a SUSE release is several); a load storing no definitions for its release fails before any write; a part-failed SUSE release keeps its earlier service-pack roots (archived D3, D6).

  Check: `grep -n "TBD" 04-DOMAIN-MODEL.md` finds nothing for OVAL; `grep -n "OvalPackage\|notFixedYet\|per root" 04-DOMAIN-MODEL.md`.

## 5. Requirements and quality (design D4, D6, D7)

- [x] 5.1 `02-REQUIREMENTS.md`:
  - **FR-007 acceptance:** packages paged 25 by `definitionId`; CVE lookups unpaged as `OvalDefinitions`; unknown family or unconfigured release 404; SUSE service packs (O1); `arch` for amazon, oracle and fedora; 422 inputs; empty before the first load; 503. The status column stays Draft (D6).
  - **FR-008 acceptance:** items `OvalAdvisoryCves`, `advisoryId` byte order, Alpine an empty page, empty before the first load, 503.
  - **NFR-003 OVAL:** 6 min 29 s for 18 releases; 3,771 MB `oval` schema; 6.72 GiB sampled peak during SLES 15; `serve` advisory lists 111.4 MB.
  - **"Concurrent ingest and serve":** goval verified. `InsertOval` is one transaction per root with the commit checked; a SUSE release is several.
  - **A-003:** split by S3. SUSE held; Fedora refuted for goval's fetcher, then met through the ported fetcher (S3 D1).

  Check: `grep -n "goval is unverified\|TBD: requires measurement" 02-REQUIREMENTS.md` finds nothing for OVAL; `grep -n "definitionId\|3,771\|S3 D1" 02-REQUIREMENTS.md`.
- [x] 5.2 `03-QUALITY-ATTRIBUTES.md`:
  - the OVAL row gets the measured values (D4), and the unknowns list drops OVAL's full-ingest line;
  - the cache table gains the OVAL advisory lists (111.4 MB live);
  - the NFR-008 AL2 row says AL2 stays `ok` while it loads (O6; D7);
  - EXP-003 gets its result: SUSE passed; Fedora failed in goval's fetcher and passes through the port (S3, S3 D1).

  Check: `grep -n "OVAL: TBD\|shows \`stale\` for AL2" 03-QUALITY-ATTRIBUTES.md` finds nothing; `grep -n "6 min 29 s\|111.4" 03-QUALITY-ATTRIBUTES.md`.

  Corrected at apply: EXP-003's row is left as it is. The experiments table records hypotheses and methods, not outcomes, and EXP-001, EXP-002 and EXP-004 carry none either; S3's result is recorded in `02`'s A-003 (task 5.1) and `09`'s TEST-003 (task 6.2). The NFR-008 row was rewritten more generally than planned: its stimulus "AL2 data stops changing" could not be kept, because no status reacts to that (O6).
- [x] 5.3 `01-PROBLEM-STATEMENT.md`: A-003's row matches `02`'s new status (D7).

  Check: `grep -n "A-003" 01-PROBLEM-STATEMENT.md`.

  Corrected at apply (design D7): `01` has no A-003 row, only a claims ledger whose S1, S2 and S3 rows all still name their spike as the planned confirmation. Changing the S3 row alone would break that ledger, and `02`'s A-003 carries the outcome (task 5.1), so `01` is left unchanged. Check: `git diff 1fc6c36 -- docs/architecture/01-PROBLEM-STATEMENT.md` is empty.

## 6. Roadmap, validation, questions and README (design D1, D5, D7)

- [x] 6.1 `08-IMPLEMENTATION-ROADMAP.md`:
  - "**Next:** OVAL with spike S3 completes phase 2, then phase 4" is replaced (corrected at apply: kept, because it closes the dated `add-msrc-module` note and earlier notes keep their own "next" lines as history; the new note's "Next" supersedes it);
  - an "Update 2026-11-26, `add-oval-module`" note says phase 2's gate is met: all 18 releases loaded `ok`; TEST-011's OVAL case passes (`TestIngestOvalReleaseFailsExit3`; e2e alpine 3.99 `unavailable`); FR-007 and FR-008 are built; O8 to O10 were taken at apply. Phase 4 is next (`harden-e2e-checks`, `review-security-pass` with the AL2 exception) (D5).

  Check: `grep -n "add-oval-module\|phase 4" 08-IMPLEMENTATION-ROADMAP.md`.
- [x] 6.2 `09-VALIDATION-PLAN.md`:
  - **Intro:** `add-oval-module`'s runs, and `make e2e` at 38 checks with task 1.1's result.
  - **Per test:**
    - TEST-003: SUSE passed (S3); Fedora passes through the port; the full ingest loaded all six releases;
    - TEST-004: `TestServeReadsReadOnly` (oval);
    - TEST-008: `TestOvalGolden`, `TestOvalFieldCoverage`;
    - TEST-009: the per-distro build goldens (`glue_*_test.go`, Oracle's filter, the SUSE service-pack split), the Fedora fetch and the Ubuntu samples;
    - TEST-011: `TestIngestOvalReleaseFailsExit3` and e2e alpine 3.99;
    - TEST-012: `TestServeOvalOperations`, `TestOvalPackagePages`, `TestPackagePagesMatchUpstream`;
    - TEST-014: `TestSpecIgnoresOvalConfig`;
    - TEST-015: `TestOvalNotConfigured`, `TestServeOvalRemovedRelease`, e2e `debian/11` → 404 (D7);
    - TEST-017: the OVAL part;
    - TEST-019: the OVAL figures;
    - TEST-021: `TestNewDBName` (oval).
  - **Trust boundaries:** the AL2 plain-HTTP exception.
  - **"Claims that are not verified":** drop the SUSE/SLES 12/Fedora load line, the OVAL timing line, and goval from the delete-then-insert line.

  Check: `grep -n "waits for phase 2\|comes with its module\|30 checks" 09-VALIDATION-PLAN.md` finds nothing; `grep -n "TestSpecIgnoresOvalConfig\|TestOvalNotConfigured\|38" 09-VALIDATION-PLAN.md`.
- [x] 6.3 `10-OPEN-QUESTIONS.md`:
  - Q-001: `cve`, `cpe`, `oval` and `msrc` each have an optional `stale_after`; the AL2 sentence becomes "stays `ok` while it loads" (D7);
  - Q-006: answered by spike S3 and S3 D1 (2026-11-26), in the form other answered questions use;
  - Q-008: a dated note that Leap 15.6 and AL2 stay in the defaults and show `ok` while they load (O6); it stays open.

  Check: `grep -n "Q-006\|sources.oval.stale_after\|Leap 15.6" 10-OPEN-QUESTIONS.md`.
- [x] 6.4 `README.md`:
  - the Status line says phase 2's gate is met: `add-oval-module` built FR-007 and FR-008 (`listOvalByPackage` paged), and spike S3 ran; phase 4 is next. That replaces "OVAL with spike S3 (phase 2) is next";
  - the ADR-007 row reads Accepted (D1).

  Check: `grep -n "phase 4\|ADR-007" README.md`.

## 7. Outside `docs/architecture/` (design D9)

- [x] 7.1 `openspec/config.yaml`, `context`, the first `serve` invariant: add design D9's `oval` sentence. Then run `openspec validate --all --strict`.

  Check: `grep -n "oval" openspec/config.yaml`.
- [x] 7.2 `CLAUDE.md`:
  - the `internal/source/oval/` repo-map row gains `pages.go`;
  - the invariant's "reads goval's tables itself in one place" becomes two places (Debian advisories; the paged package reads), and its bump list gains `TestPackagePagesMatchUpstream` and `TestReleaseRulesMatchUpstream`;
  - "`cve` and `cpe` set it in their `version.go`" names `oval`.

  Check: `grep -n "pages.go\|in one place\|TestReleaseRulesMatchUpstream" CLAUDE.md` (no "in one place").

## 8. Final checks

- [x] 8.1 Stale-text sweep over `docs/architecture/`:
  - for `Package fields TBD`, `will show \`stale\``, `data unverified`, `12 unverified`, `goval is unverified`, `remains Proposed`, `will go before`, `30 checks`, `waits for phase 2` and `OVAL: TBD`, each must be gone or have a reason to stay.

  Then run, each on its own:
  - `go tool -modfile=tools/go.mod golangci-lint run` (unchanged code; it must still pass);
  - `go test ./...`;
  - `make hooks-test`, whose protected-paths hook must allow the `docs/architecture/` edits on this `sync-docs-*` branch;
  - `openspec validate --all --strict`.

  Record the results in the final commit message.

## Workflow follow-up

- After the owner reviews this planning, apply it (`/openspec-apply-change sync-docs-add-oval-module`), then archive it. A `sync-docs-*` archive starts no further follow-up.
- Merging `add-oval-module` and this branch into `master` is the owner's call. The msrc integration-test timeout (about 1,274 s alone under `-race` against `go test`'s 10-minute default, on master too) needs its own change.
