# Implementation Roadmap: vulnerability-feed

Five sequential phases, each gated (diagram: `diagrams/roadmap.mmd`). Phase 0 retires the riskiest assumptions before any module work. CVE goes first because it exercises pagination, mapping and SDK generation together.

| Phase | Outcome | Dependencies | Acceptance gate | Risks | Rollback |
|---|---|---|---|---|---|
| 0. Skeleton and validation | Repo on `master`; Huma app with `serve`, `ingest`, `spec`; compose with Postgres; CI spec diff; TEST-001, TEST-002, TEST-004 | none | TEST-001, TEST-002 and TEST-004 pass or their fallbacks are chosen; both spec files generated, with the spec diff passing locally (`make check`) | TEST-001 fails (A-001) | Fallback: one database per source (ADR-002) |
| 1. CVE module end to end | Ingest framework: per-source lock, skip-and-flag (ADR-006), status table and `/v1/sources` (delivered first, by `add-ingest-framework`); ingest for seven feeds (JVN off); mappers with golden tests; FR-001 to FR-005; pagination cache; CVE rows in `/v1/sources` | Phase 0 | Full ingest time and disk measured (NFR-003); cursor-walk test passes | Memory for the cached sorted set (ADR-005) | Switch hot endpoints to keyset SQL |
| 2. CPE and OVAL modules | CPE ingest and FR-006; goval glue ported per distro (18 releases across 9 distro streams); FR-007, FR-008; TEST-003 | Phase 1 | Every configured release loads or shows `unavailable`; missing-URL test passes | Copied glue drifts from upstream; SUSE or Fedora don't load | Drop the failing release from config; record it in OOS |
| 3. MSRC module | Own tables and loader for vulnerability and supersedence JSON at the commit `sources.msrc.ref` resolves to; FR-009 | Phase 0 | MSRC endpoints in the spec; golden tests pass | windows-vuln-feed format change | Set `sources.msrc.ref` to the previous data commit |
| 4. Hardening and v0.1.0 | The SDK-build change (TEST-007) and TEST-020, in the SDK repository next to this one (owner, 2026-11-27); the `staging` branch flow with TEST-006 and the secret scan in CI (done, `add-staging-branch-flow`, 2026-11-27); final pre-push step: `add-secret-scan` (done, 2026-11-27), then the first push, which brings the first CI run of TEST-005 and TEST-006; CI without a database, publishing images and the GitHub release on `v*` tags (done, `simplify-ci-release`, 2026-11-27); `/readyz` schema-version check; README (done, `add-readme-and-license`, 2026-11-27); client examples in `examples/` (done, `add-examples`, 2026-11-27); `make up` and `make sync` for the local stack (done, `add-make-up-sync`, 2026-11-27); `ingest`'s soft memory limit, so a full sync fits 12 GiB (done, `bound-ingest-memory`, 2026-11-28); bundled LICENSE and NOTICE (done, `harden-deployment-config`, 2026-11-27; the project's own LICENSE, `add-readme-and-license`, 2026-11-27; generated for every linked module, `untrack-spikes-generate-licences`, 2026-11-27); SDK repo switched to the committed `openapi-3.0.yaml`; weekly upstream bump PRs on | Phases 1 to 3 | All CI checks in `09-VALIDATION-PLAN.md` green; tag v0.1.0 | none new | Revert the tag |

Phase 0 gate status (2026-11-24): TEST-001 passed, TEST-002 passed, and TEST-004 is resolved (the property holds; the mechanism is chosen, and TEST-004 passes once the skeleton implements it). No fallback was needed. What remains for the gate is the skeleton itself, with both spec files generated in CI.

Update 2026-11-25: `add-service-foundation` delivered the skeleton without a database: the binary with `serve`, `ingest` and `spec`, the Huma API, the committed spec files, and the CI workflow with the spec diff. Two gate items remain: the first CI run on `master` (TEST-005) and compose with Postgres (`add-local-deployment`).

Update 2026-11-25, later:
- `add-local-deployment` delivered compose with Postgres, which closes that gate item (TEST-018 passes). The first CI run on `master` (TEST-005) is the one item left; it runs after the owner's first push.
- `add-ingest-framework` delivered the ingest framework ahead of the CVE module: skip-and-flag (ADR-006) moved from phase 2 to phase 1, together with the status table, `/v1/sources` and the per-source lock. Stale detection by age shipped with it, so it left phase 4.
- Phase 4 ends with a final pre-push step: `add-secret-scan` (done, 2026-11-27), then the first push. (Until 2026-11-27 the step was `harden-e2e-checks`, then `review-security-pass`; the owner withdrew both. See the update for `add-readme-and-license`.)

Update 2026-11-25, `add-cve-module`:
- Phase 1 has the CVE module without its paged endpoints:
  - ingest for seven feeds (JVN off);
  - mappers with golden tests and a field-coverage test;
  - `getCve` and `getCvesBatch` (FR-001, FR-002);
  - CVE rows in `/v1/sources`;
  - the read-only linknamed driver.
- **Gate item "Full ingest time and disk measured" is done for CVE:** about 21 min, 7.1 GiB, 6.3 GiB peak memory (TEST-019, NFR-003).
- **Remaining for the phase 1 gate:** `add-cursor-pagination`: FR-003 to FR-005, the cursor-walk test TEST-012, and the ADR-005 sign-off using `add-cve-module` `measurements.md`.
- The compose deployment gained a separate ingest image with `git`, because the upstream fetchers unpack GHCR feeds with it (CON-007). `review-security-pass` in phase 4 takes up the accepted residual risk of running `git` on tag-fetched artifacts.
- **Phase 2 risk:** go-cpe v0.10.0 also needs the ingest image's `git`.

Update 2026-11-25, `sync-docs-defer-ci-gates`:
- The owner decided to finish the app locally first and run every CI-typed check after it. TEST-005 (spec diff), TEST-006 (breaking-change diff), TEST-007 (SDK compile) and TEST-020 (additive fields) first run in CI with the first push in phase 4. That push was already phase 4's last step, and its gate already requires all CI checks green.
- **Phase 0 is done.** Its gate now asks for the spec diff to pass locally (`make check`), so the first CI run on `master` (TEST-005), which the earlier notes call the one item left, moves to phase 4.
- **Phase 1 no longer waits on the SDKs.** "First SDK build" and "five SDKs compile" moved to phase 4. The SDK-build change, which writes the TEST-007 job, comes there before `harden-e2e-checks`.
- **Accepted risk:** an SDK that fails to compile (TEST-002 compiled only Go, TypeScript fetch and Python) first shows at the first push, after phases 2 and 3 have added their endpoints. The v0.1.0 tag still waits for it, and TEST-007 can be run locally at any time.

Update 2026-11-25, `add-cursor-pagination`:
- **The phase 1 gate is met.** The cursor-walk test passes (TEST-012), and the full ingest was measured earlier (TEST-019); the SDK compile moved to phase 4 (`sync-docs-defer-ci-gates`). `listCveIds`, `listCvesByCpe` and `listCveAdvisories` (FR-003 to FR-005) are built, and ADR-005 is accepted.
- **The phase 1 risk "Memory for the cached sorted set" is measured:** about 148 MB in `serve` with every CVE list cached (`add-cursor-pagination` `measurements.md`). The reversal trigger is not met on memory.
- **First-page latency for large CPE lists** (114 s for `cpe:/o:linux:linux_kernel`) is Q-010. `speed-up-cpe-matching` follows in phase 1 with SQL over the CPE rows; it moves no gate.
- Phases 2 and 3 are next.

Update 2026-11-25, `speed-up-cpe-matching`:
- **Q-010 is answered.** CPE lists are built from the CPE rows (ADR-005, amended). The first request for `cpe:/o:linux:linux_kernel` takes 0.42 s, and versioned requests under 1 s (`speed-up-cpe-matching` `measurements.md`).
- **Fixed on the way:** CPE lists no longer include advisory IDs that upstream stores in place of CVE IDs. Before the fix, a walk of `pan-os` stopped with 422 (FR-004).
- **No gate moves.** Phase 1 is complete; phases 2 and 3 are next.

Update 2026-11-26, `add-cpe-module`:
- **Phase 2's CPE half is built.** CPE ingest for `nvd`, `vuls` and `jvn` (off by default) and FR-006 (`listCpeVendorProducts`, `listCpes`, `searchCpes`), with the read-only linknamed driver and the `cpe` module's own reads of `categorized_cpes` (ADR-005, amended). The load also checks that each insert committed, since go-cpe ignores the result (`add-cpe-module` D3).
- **Q-009 is answered.** Compose mounts one settings file into `serve` and `ingest` (`deploy/config.yaml`, `VULNFEED_CONFIG_FILE`), so later modules need no compose edit.
- **TEST-019 for CPE is measured:** 392 s, 913 MB and a 4.79 GiB peak. Two gates failed on 2,093,696 titles, and the owner answered them: a 512 MB budget for the CPE caches (O6) and a 128-character search `title` (O7) (`add-cpe-module` `measurements.md`).
- **No gate moves.** Phase 2's gate items are OVAL's: every configured release loads or shows `unavailable`, and the missing-URL test. OVAL with TEST-003 is next in phase 2. The MSRC module (phase 3) is planned as `add-msrc-module` and builds on the settings file.

Update 2026-11-26, `add-msrc-module`:
- **Phase 3's gate is met.** Both MSRC operations, `getMsrcVulnerability` and `getKbSupersedence`, are in `api/openapi.yaml` and `api/openapi-3.0.yaml`, and the golden tests pass (`TestGoldenMsrcVulnerability`, `TestGoldenKbSupersedence`; TEST-008).
- **FR-009 is built.** Neither operation is paged, so phase 3 has no SQL keyset pagination (O2). By default MSRC data follows windows-vuln-feed's `main`. Each run resolves it once to a commit, which `/v1/sources` records, and an unchanged commit is not reloaded (O1, O6, O8), with the same code pin and schema version (`fix-api-data-edge-cases` O2). The rollback is `sources.msrc.ref` set to an earlier commit, with no release needed.
- **TEST-019 for MSRC is measured:** 3.1 s, 80 MB and a 30.8 MB peak (`add-msrc-module` `measurements.md`).
- **Shared pieces came with it:** `ingest.LoadedVersioner`, which lets a source record the data revision it loaded, and the `internal/db` error checks that every module now shares.
- **Next:** OVAL with TEST-003 completes phase 2, then phase 4.

Update 2026-11-26, `add-oval-module`:
- **Phase 2's gate is met.** Every configured release loads or shows `unavailable`: all 18 default releases loaded `ok` in the measured full ingest (`add-oval-module` `measurements.md`). The missing-URL test passes: `TestIngestOvalReleaseFailsExit3` (a release at a 404 URL is `unavailable`, its rows kept, exit 3), and `make e2e`'s alpine `3.99`, a real 404, exits 1 and shows `unavailable` (TEST-011). With it, phases 1 to 3 are complete.
- **FR-007 and FR-008 are built:** `listOvalByPackage` (paged, 25 per page, O9), `listOvalByCve` and `listOvalAdvisories`, serving configured releases only (BR-003), SUSE service packs under their release (O1). ADR-007 is accepted (O5).
- **TEST-003 is closed.** SUSE loaded through goval; Fedora loads through a port of goval's non-modular fetcher (owner, 2026-11-26; ADR-001). Apply found and ported one more piece: goval's Ubuntu converter, which recognised none of Canonical's current status phrases (O8).
- **TEST-019 for OVAL is measured:** 6 min 29 s, 3,771 MB and a 6.72 GiB peak. Two serve gates failed on the first run and the owner answered them: page `listOvalByPackage` (O9; 215.6 MB unpaged, 1.88 MB per page since) and gate the advisory caches on their live data (O10; 111.4 MB).
- **Next:** phase 4, `harden-e2e-checks` and `review-security-pass`. The security pass carries two accepted exceptions: the GHCR filter-driver risk (`add-cve-module` D15) and Amazon Linux 2's plain-HTTP extras catalog (`add-oval-module` D5, O6).

Update 2026-11-26, phase 4 starts (full code review, `fix-integration-test-budget`):
- **Phase 4 began with a full code review** of `master` at `d2caf74` (`docs/reviews/2026-11-26-full-code-review.md`). It recorded 57 findings: 2 high, 20 medium, 30 low and 5 info. No accepted ADR is contradicted.
- **Its findings are split into eleven changes** that run before the final pre-push step:
  - `fix-integration-test-budget`;
  - `lift-shared-module-code`;
  - `harden-ingest-runs`;
  - `guard-empty-loads`;
  - `bound-serve-database-access`;
  - `harden-serve-http`;
  - `harden-ingest-fetch`;
  - `fix-oval-read-consistency`;
  - `fix-api-data-edge-cases`;
  - `harden-deployment-config`;
  - `strengthen-test-suite`.
- **The final pre-push step is unchanged.** `harden-e2e-checks` gained the review's e2e findings, and `review-security-pass` now cites the review for its code-review part. They remain that step, in that order.
- **Order set by the owner:** `fix-integration-test-budget` first, then `lift-shared-module-code` before `bound-serve-database-access`.
- **`fix-integration-test-budget` is done.** A full `make test-integration` passes again, in 55 s with an explicit `-timeout 15m`. Its MSRC oversized-file case no longer exceeds the 10-minute default (review CR-011; `09-VALIDATION-PLAN.md`).
- **Overlap with the phase 4 row:**
  - `harden-deployment-config` covers the row's "bundled LICENSE and NOTICE" (CR-045, CON-004).
  - The SDK-build change (TEST-007), the `/readyz` schema-version check and the README are not among the review's changes and remain to be proposed.
- **No gate moves.**

Update 2026-11-26, `lift-shared-module-code`:
- **The code the source modules shared is lifted** (review CR-022, CR-025, CR-026, CR-046). It now lives outside `internal/source`, in packages that import no upstream and no module:
  - `internal/buildinfo`, `internal/cache` and `internal/cveid`;
  - `ReadError`, `Unavailable` and `Mount` in `internal/api`;
  - the lazy store handles in `internal/db`.

  This reverses `add-cpe-module` D16 ("copy, not lift") at the owner's decision. `serve` mounts the modules from one table, which `spec` also builds from.
- **The boundaries are enforced in full** (ADR-003, TEST-010): only modules import upstream packages. archtest, depguard and a widened forbidigo viper ban check it. No OpenAPI change.
- **Next:** `bound-serve-database-access`, which the owner ordered after this change so its fixes land once, in the shared handles.
- **No gate moves.**

Update 2026-11-26, `harden-ingest-runs`:
- **The run-edge findings are fixed** (review CR-001, CR-004 ingest half, CR-005, CR-006, CR-023, CR-027, CR-054; ADR-006, FR-010, NFR-006):
  - a source with no configured item has nothing to ingest;
  - a panic in a load is that item's failure;
  - a source whose run stops is counted, and `ingest all` goes on;
  - an outcome that cannot be recorded fails only its item;
  - the lock connection survives `idle_session_timeout`;
  - concurrent preparations are serialized.
- **The owner's decisions:** `lastError` names no database location, while logs keep it (O1). A failure keeps the stored upstream version, for every source (O2).
- **CR-006 and CR-027 were reproduced** by their tests before the fix (`09-VALIDATION-PLAN.md`, TEST-016). No OpenAPI change.
- **No gate moves.**

Update 2026-11-27, `bound-serve-database-access`:
- **The serve-side database findings are fixed** (review CR-003, CR-004 serve half, CR-032, CR-033; NFR-005, NFR-006, NFR-007):
  - a default `connect_timeout` of 5 s;
  - drivers open outside their store's lock;
  - at most 8 upstream calls per store and 4 connections per serve pgx pool, so `serve` holds at most 44 (until `owned-sqlite-storage` removed PostgreSQL on 2026-12-05; see that update below);
  - the serve role has `CONNECTION LIMIT 50` and `statement_timeout` 60 s;
  - overload answers 503 and a cancelled request 499;
  - a CVE worker panic fails only its request;
  - a missing table after the first load is a 500, not an empty list.
- **The owner's decisions:** the values (O1); no new configuration keys (O2); a statement timeout answers 503 (O3); a cancelled request 499 (O4).
- **CR-032 was reproduced** for `cve` and `cpe` by its tests before the fix. No OpenAPI change.
- **No gate moves.**

Update 2026-11-27, `guard-empty-loads`:
- **The empty-load findings are fixed** (review CR-002, CR-013, CR-030, CR-035; ADR-006, BR-004, NFR-006):
  - a fetch that yields nothing no longer replaces a CPE feed or a CVE iterator or slice feed (`vulncheck`, `euvd`, `cisco`, `paloalto`, `fortinet`);
  - `nvd`, `mitre` and `jvn` download inside upstream's transaction, so they are checked after the load: the status is truthful, the rows are not kept;
  - a CPE insert that stores fewer rows than were fetched is reported with both counts;
  - an OVAL release with no affected package fails before any write, and unrecognised Ubuntu phrases are counted;
  - an empty MSRC file fails inside the load's transaction;
  - the record of the four go-cve inserts that do not roll back on an error is corrected (CR-030).
- **The owner's decisions:** a package floor with a counted warning for OVAL (O1); a truthful status only for `nvd`, `mitre` and `jvn` (O2); MSRC included (O3).
- **No OpenAPI change.** `make e2e` was not run.
- **No gate moves.**

Update 2026-11-27, `fix-api-data-edge-cases`:
- **The API data edge cases are fixed** (review CR-015, CR-016, CR-031, CR-034, CR-036, CR-037; FR-003, FR-005, FR-009, FR-011, ADR-005):
  - every CVE list holds well-formed CVE IDs only, and an advisory with no CVE is left out of `listCveAdvisories`;
  - `GET /v1/sources` answers 200 on a fresh deployment and logs the read errors it reports;
  - the CPE list cache follows every committed insert, because its stamp includes `MAX(categorized_cpes.id)`, and no cache moves back to a stamp it has replaced;
  - the MSRC load skips only when the commit, the code pin and the schema version all match (migration 2);
  - `kbIds` come in numeric order, each once, and never the KB itself.
- **The owner's decisions:** drop CVE-less advisories (O1); extend the MSRC skip rule (O2); sort `kbIds` numerically (O3); add `MAX(id)` to the CPE stamp, amending ADR-005 and ADR-001 without superseding them (O4). `info.version` stays `0.1.0`.
- **The first run of `ingest msrc` after the upgrade reloads once** (3.1 s).
- **OpenAPI description text changed only.** `make e2e` was not run.
- **No gate moves.**

Update 2026-11-27, `harden-serve-http`:
- **The HTTP-layer findings are fixed** (review CR-007, CR-017, CR-018, CR-024, CR-047, CR-048; NFR-005, FR-002, FR-006, ADR-008):
  - `serve` has fixed limits: idle 120 s, write 60 s and a 64 KiB header block;
  - a shutdown that overruns its 10 s budget, or a second SIGINT or SIGTERM, closes the remaining connections and exits 0;
  - every request's `Host` is checked on every listener, `/healthz` and `/readyz` included: `localhost`, an IP literal and the names in the new `server.allowed_hosts` key pass, anything else is 421;
  - `listCpes` path values are at most 255 characters, a NUL byte or invalid UTF-8 answers an empty page, and an unknown pair's empty list is not cached;
  - `searchCpes` runs at most 2 at a time, answers 503 with `Retry-After: 1` after a 2 s wait for a slot, and stops ranking when its request ends;
  - `getCvesBatch` declares 400, 408, 413 and 415.
- **The owner's decisions:** the Host check rule and `server.allowed_hosts` (O1 c); an overrun and a second signal both exit 0 (O2); the fixed values (O3); `info.version` stays `0.1.0` (O4 b); `getCvesBatch` declares 408 and 415 as well (O5).
- **An operator who reaches `serve` by a DNS name lists it in `server.allowed_hosts`**, and a probe uses an IP literal or a listed name.
- **The OpenAPI changes are additive** (`maxLength: 255` on two parameters, four declared responses), and TEST-006 may flag the first when it first runs. `make e2e` passed (38 checks reported).
- **No gate moves.**

Update 2026-11-27, `harden-deployment-config`:
- **The deployment findings are fixed** (review CR-039, CR-040, CR-042 CI part, CR-045, CR-055, CR-057; NFR-003, NFR-005, CON-004):
  - both vulnfeed compose services run with `no-new-privileges` and `cap_drop: [ALL]`, and `serve` with a read-only root filesystem; `ingest` has no memory limit;
  - the role script reads both passwords from the environment, creates only missing roles so a re-run is safe, and keeps its own statements out of the server log;
  - `serve` gets `GOMEMLIMIT` 1GiB from compose, and the CPE caches were measured with the 128 largest pair lists built (TEST-019);
  - every CI job has `timeout-minutes` (`lint` 20, `test` 20, `integration` 30, `e2e` 45, `spec` 15, `openspec` 10), bounds on a hung job that first run with the first push;
  - the licences of the four upstreams are in `third_party/` and in both images, and each copied goval file carries an Apache-2.0 notice, which delivers phase 4's "bundled LICENSE and NOTICE" item (CR-045, CON-004);
  - `deploy/README.md` recommends `sslmode=verify-full` for a database on another host (CR-057).
- **The owner's decisions:** no `mem_limit` for `ingest` (O1 a); `GOMEMLIMIT` 1GiB (O2 a); the session's logging settings in the role script (O3 a). At apply, on 2026-11-27: the CPE memory result was accepted, with the 512 MB budget and the limit kept (this change's O6; the container peaks at 504 to 528 MB during a search while the live heap is 169 to 177 MB); the capability check reads the container's effective and bounding capabilities, because Podman reports `HostConfig.CapDrop` as its default list; and `log_transaction_sample_rate = 0` was added to the role script.
- **A user of their own PostgreSQL** now passes the role passwords through the environment (`deploy/README.md`).
- **Next:** `harden-e2e-checks` is to assert the container settings (on the container's capabilities, not `HostConfig.CapDrop`), `GOMEMLIMIT` and the licence files on running containers.
- **Two questions are the owner's before v0.1.0** and are not open questions yet: whether the images should carry the licences of the other linked Go modules, and which licence this project is released under.
- **No OpenAPI change.** `make e2e` passed (38 checks, the address check skipped).
- **No gate moves.**

Update 2026-11-27, `fix-oval-read-consistency`:
- **The OVAL read-consistency findings are fixed** (review CR-012, CR-014, CR-044; FR-007, FR-008, ADR-001, ADR-005, NFR-006):
  - a package page and a CVE lookup read in one read-only REPEATABLE READ snapshot, so a reload never shows half a root;
  - `listOvalByCve` reads goval's tables itself instead of calling `GetByCveID`, held equal to goval by a test, and runs on the oval read pool;
  - an advisory list is kept only under a stamp unchanged across its build, and a second change during one request answers 503;
  - a load fails before any write when one root repeats a definition ID, which keeps `listOvalByPackage`'s cursor key unique;
  - each load deletes the `components` rows a reload left behind.
- **The owner's decisions:** our own snapshot read for `listOvalByCve` and a stamp check for the advisory builds (O1 a); delete the orphan components, after `TestReloadOrphans` confirmed 4 per reload of the Red Hat fixture (O2 A). Both amend ADR-001's bounded couplings, and O1 also ADR-005's, without superseding either.
- **No OpenAPI change.** `make e2e` was not run.
- **No gate moves.**

Update 2026-11-27, `harden-ingest-fetch`:
- **The ingest-fetch findings are fixed** (review CR-008, CR-009, CR-010, CR-038, CR-043, CR-053; NFR-006, CON-007, ADR-006, ADR-007):
  - `ingest` replaces Go's default HTTP transport at start with a bounded clone (a 2-minute idle deadline, 60 s for response headers), so a stalled fetch fails its item and the run and its source lock move on; this resolves `add-oval-module` D3's known limit, goval fetches with no timeout;
  - `ingest.http_proxy` goes on that transport and upstream's `http-proxy` key is empty, so the proxy reaches every fetch, go-cpe's GHCR fetch included;
  - `TestHTTPPathsMatchUpstream` in `cve`, `cpe` and `oval` fails a bump that changes or adds an upstream HTTP client path;
  - archive entries must have local names (`tarinsecurepath=0`, `zipinsecurepath=0`), and a full real `ingest cve` and `ingest cpe` showed every default artifact loads with it;
  - `ingest` sets the ingest image's git environment itself, so `add-cve-module` D15's mitigations also apply on the host route;
  - each MSRC record has a 16 MiB budget, which makes `add-msrc-module` D3's memory claim true, and MSRC redirects stay on the first request's scheme and host;
  - Amazon Linux `1` is refused at configuration load.
- **The owner's decisions:** one bounded transport for every fetch, with `http-proxy` empty and the bump guard (O1 b); 2 minutes idle and 60 s for headers, as constants (O2 a); a 16 MiB record budget, after the largest raw record measured 245,372 bytes (O3 a); Amazon `1` refused, and AL2's uncapped plain-HTTP catalog added to `add-oval-module` D5's exception record (O4 a). At apply, on 2026-11-27: the full real ingest runs on a new, reusable compose project, `vulnfeed-test` (`deploy/tests/`, `make full-ingest`), an owner-approved scope addition (task 4.3).
- **TEST-019 has new CVE and CPE figures** from that run: `cve` 1,315 s, 6.53 GiB `memory.peak`, 10.17 GiB under `/tmp`; `cpe` 393 s, 8.71 GiB, 8.66 GiB (`09-VALIDATION-PLAN.md`).
- **`review-security-pass` takes up the residuals** the change records: trickle feeds, body-size caps on the HTTPS vendor feeds, a lazy fetch by a tampered artifact, and a host git too old for the git environment. It still carries the two accepted exceptions, AL2's now with the uncapped catalog.
- **No OpenAPI change.** `make e2e` passed (39 checks).
- **No gate moves.**

Update 2026-11-27, `strengthen-test-suite`:
- **The test-suite findings are fixed** (review CR-020, CR-021, CR-029, CR-042 local part, CR-049, CR-050, CR-051, CR-056; ADR-001, FR-010, FR-013, NFR-008), in tests and tooling only:
  - each module that links upstream code checks every linkname's signature against the pinned upstream source (`TestLinknameSignatures`, through the new shared test helper `internal/linkcheck`); before, a changed signature still linked and failed only at run time;
  - `ingest all` with a busy source, an OVAL release the feed does not hold, the per-source `stale_after` wiring and a shorter source threshold are tested at the level the scenarios name;
  - the `cve` and `cpe` stores and `/readyz` are shown recovering after an outage, through one TCP forwarder in `internal/db/dbtest` that replaced the `msrc` and `oval` copies;
  - assertions that could not fail now check the refusal's SQLSTATE, the ACLs `Prepare` keeps, the CPE record kept, problem+json on framework routes, and the shared list build (with `testing/synctest`);
  - the field walkers see unexported embedded structs, and the OVAL DTO goldens cover all nine families;
  - the docs-sync hook has table tests, and the bash guard covers pods and networks;
  - `make check` runs `go mod tidy -diff` and OpenSpec validation, and CI's lint job `go mod tidy -diff` and `go mod verify`.
- **The owner's decisions:** `make check` validates the specs and each planning-complete change while CI keeps `openspec validate --all --strict` (O1 B; re-confirmed on 2026-11-27 after `--all --strict` began passing); `testing/synctest` proves the shared build (O2 B). At apply, on 2026-11-27: the bash guard checks each command and each named resource, after three security-review rounds (task 7.2), and refuses harmless text that quotes a destructive command, an accepted side effect; its residual limits are recorded in `CLAUDE.md`.
- **No new test exposed a defect**, so nothing was handed to another change.
- **All eleven review changes are done.** What remains of phase 4 is the final pre-push step, `harden-e2e-checks` then `review-security-pass`, and the row's other items (the SDK-build change, the `/readyz` schema-version check, the README, the SDK repo switch, weekly bump PRs).
- **No OpenAPI change.** `make e2e` was not run; no task needed it.
- **No gate moves.**

Update 2026-11-27, `add-readme-and-license`:
- **The README and the project's licence are done** (the phase 4 row's "README"; CON-004; NFR-004):
  - the root `LICENSE` is the Apache License 2.0, unmodified from apache.org (owner decision D1), and both images carry it at `/usr/share/doc/vulnfeed/LICENSE` (new `local-deployment` requirement "Images carry the project licence");
  - `deploy/e2e.sh` reads the project and upstream licences out of a created container of each image and compares them with the repository's copies; it holds 41 checks, 40 without a non-loopback address (TEST-017);
  - the root `README.md` gives an overview, an architecture diagram, a quick start, the API table, the security posture, the `make` targets and links to this design, with no account of how it was built (owner decision D6). Every quick-start command ran as written.
- **The pre-push step changed.** The owner withdrew `harden-e2e-checks` and `review-security-pass` on 2026-11-27 (commit `38af918`), before either was planned past its proposal. The step is now `add-secret-scan` (planned, not applied: gitleaks v8.30.1, a full-history scan with each finding triaged, `make secret-scan` run by `make check`), then the first push. The earlier updates above that name the two changes keep their wording, as a record of the plan on their dates.
- **Unassigned since the withdrawal:**
  - from `harden-e2e-checks`: e2e checks for an existing volume, a missing password, the image user and a publish address changed on purpose; the vacuous checks (review CR-019); the OVAL package name passed to `bash -c` as an argument (CR-041); the image's own entry point and the default settings file (CR-052); the container settings asserted on running containers;
  - from `review-security-pass`: confirming that every finding of the 2026-11-26 review is fixed, recorded or deferred; a `/security-review` pass; `govulncheck`; a pin audit; the "no authentication" warning under compose and the `service-cli` usage-error wording; and re-checking the accepted risks, which stay accepted with no review assigned (the GHCR filter driver and promisor remote, a host git too old for the git environment, Amazon Linux 2's plain-HTTP and uncapped catalog, the uncapped HTTPS vendor feeds, trickle feeds).
- **No OpenAPI change.**
- **No gate moves.**

Update 2026-11-27, `add-secret-scan`:
- **The history is scanned for secrets before the first push** (`06-ARCHITECTURE.md`, "Security"):
  - gitleaks v8.30.1 is pinned in its own `tools/gitleaks/go.mod` (owner decision D1; D2), and `make secret-scan` runs it over every commit of every ref, redacted, with the report outside the repository (D3);
  - the first full-history scan found nothing: 923 commits with content (of 955 reachable; the others add no lines), about 7 MB. `.gitleaksignore` holds the triage rule and no entries (D4); a throwaway clone with a made-up token showed that a new secret still fails the scan;
  - `make check` runs it, in about 0.3 s (owner decision D5), and `make help` now lists `check`. CI does not run it yet.
- **What remains of the pre-push step is the first push.**
- **Found during apply, not assigned:** `TestLazyDriverOpenPanics` (`internal/db`) fails in any checkout whose path contains `secret`. It asserts the log never contains the test DSN's password, `secret`, and the recovered panic's stack trace carries file paths. The code is right; the worktree was moved to a path without the word.
- **No OpenAPI change.**
- **No gate moves.**

Update 2026-11-27, `add-staging-branch-flow`:
- **`master` is protected; `staging` comes before it** (CON-006 changed; owner, 2026-11-27): branches start from `staging` and merge into it by pull request, and `staging` is promoted to `master` by pull request with a merge commit. CI runs on pull requests into `staging` and on pushes to `staging` and `master`; a promotion reuses `staging`'s push-run checks on the same commit (owner decision O4). `CONTRIBUTING.md` lists the GitHub settings the owner applies.
- **CI gained two jobs:** `breaking-change` implements TEST-006 with oasdiff v1.41.0, which fails a breaking change without a major `info.version` increase (O3), and `secret-scan` runs the history scan, which until now only `make check` ran. The OpenSpec CLI in CI moved to 2.2.0.
- **Pre-commit rules:** `.githooks/pre-commit`, enabled per clone by `make git-hooks`, scans the staged diff for secrets and checks Go format and `go mod` tidiness (O1, O2).
- **TEST-007 and TEST-020 moved to the SDK repository** next to this one (owner, 2026-11-27), with the SDK-build change; they count toward the phase 4 gate there.
- **No OpenAPI change.** `make e2e` was not run; the CI `e2e` job's first Docker run is with the first push.
- **No gate moves.**

Update 2026-11-27, `uniform-tool-modules`:
- **Every tool is pinned as `tools/<name>/go.mod`**: golangci-lint moved from the bare `tools/go.mod` to `tools/golangci-lint/go.mod` with the same module graph, beside gopls, gitleaks and oasdiff; `tools/README.md` gives the rule.
- **The tools stay out of the main `go.mod`** (owner decision O1). The owner asked for a `tool (...)` block there; a test on a scratch copy showed that the tools do not build in one graph (gopls v0.24.0 breaks on golangci-lint's `golang.org/x/tools` v0.52.0, gitleaks on its `charmbracelet` libraries) and that a tool there changes modules compiled into the binary (oasdiff alone moved four).
- **No OpenAPI change.** `make e2e` was not run; nothing it covers changed.
- **No gate moves.**

Update 2026-11-27, `untrack-spikes-generate-licences`:
- **Only the result file of each of TEST-001 to TEST-004 stays in version control** (owner decision O2): their code is ignored and untracked, so every result this design cites still resolves. The `evidence/` files those results name are now local only. (The result files went on 2026-12-10; see that update.)
- **Licences are generated, for every linked module** (O3; CON-004): `make licences` runs the pinned go-licenses v2.0.1 over `./cmd/vulnfeed`, the image build runs it, and both images carry 70 modules' licences under `/usr/share/doc/vulnfeed/third_party/`. The committed `third_party/` and `TestThirdPartyLicences` are gone. log15's licence is the Apache-2.0 short notice, which go-licenses cannot classify: it is left out of the classifier and copied as is (O5, at apply).
- **The goval ports keep their Apache-2.0 notices**; `TestCopiedFilesCarryNotice` holds the list of copied files.
- **`make e2e` checks the generated licences** against the module cache and the image binary's module list: red first (39 of 41), then 41/41. Lint, tests, integration tests, `make check` and strict validation passed.
- **No OpenAPI change.**
- **No gate moves.**

Update 2026-11-27, `add-goreleaser`:
- **Release archives are built locally** (NFR-004): goreleaser v2.20.3, pinned in `tools/goreleaser/go.mod`, builds `vulnfeed` with CGO off for Linux, Windows and macOS on amd64 and arm64; `make release-snapshot` wrote four `tar.gz` and two `zip` archives, each with the binary, `LICENSE`, `README.md` and 134 licence files, and a SHA-256 `checksums.txt` that verified. Nothing is published: `release: disable: true`, added at apply because goreleaser plans a GitHub release by default and there is no remote. The v0.1.0 tag in this phase's gate now gets binaries.
- **`vulnfeed version`** (owner decision O4; NFR-007): one JSON line with the version Go stamps from git, the revision, the modified flag, the Go version and the four upstream versions; the binary has four subcommands.
- **No OpenAPI change.** `make e2e` was not run; the images are unchanged.
- **No gate moves.**

Update 2026-11-27, `simplify-ci-release`:
- **CI starts no database** (owner, 2026-11-27): `lint`, then `test` (unit tests), and `spec` (TEST-005), `breaking-change` (TEST-006, now on every event, with the previous `master` commit as the base for pushes to `master` and tags) and `secret-scan` (owner decisions O4, O5). `integration`, `e2e` and `openspec` left CI for `make test-integration`, `make e2e` and `make check`, which gained `api-breaking` (O3).
- **A pushed `v*` tag on `master` publishes** (O1, O2): the `serve` and `ingest` images for `linux/amd64` and `linux/arm64` to GHCR, tagged with the version and its minor, never `latest`, and goreleaser's GitHub release; the build stage now cross-compiles. An automated security review at apply added the `tag-on-master` job and limited publishing to pushed tags; a tag ruleset and an approval environment are listed for the owner in `CONTRIBUTING.md`.
- **The phase gate's CI checks** are these five; TEST-007 and TEST-020 run in the SDK repository. The v0.1.0 tag now publishes images and binaries.
- **No OpenAPI change.** `make e2e` passed (41), and both images built locally for amd64 and arm64.
- **No gate moves.**

Update 2026-11-27, `add-examples`:
- **Client examples** (new; not in the original phase 4 list): five bash + curl + jq scripts in `examples/`, which check whether the data is usable, summarise one CVE across the four sources, match an inventory of CPEs, list a package's fixed versions on a release, and check KB coverage through supersedence. Owner decisions: D1 bash + curl + jq, D2 run in `make e2e`, D3 lookups only (OOS-001).
- **TEST-017's e2e run** also runs every example: 27 more checks, 68 in all, all passed.
- **No OpenAPI change.** No code path, configuration or image changed.
- **No gate moves.**

Update 2026-11-27, `add-make-up-sync`:
- **`make` entry points for the local stack** (new; not in the original phase 4 list). `make up` rebuilds the images and starts `vulnfeed-local`, loading no data. `make sync` runs the full synchronization from the feeds (`ingest all`, or `SYNC=<source>`). `make down` keeps the data; `make clean-all` deletes it.
- **Owner decisions:**
  - O1: a partial sync (exit 3) warns and passes; exits 1 and 2 fail;
  - O2: an OpenSpec change that also covers the owner's own targets, with `deploy/config.yaml` left as it is;
  - O3: `make up` does not sync.
- **No OpenAPI change.** `make e2e` passed (68), and 21 real-run checks on a throwaway project covered every target.
- **No gate moves.**

Update 2026-11-28, `bound-ingest-memory`:
- **`ingest` memory bounded** (new; not in the original phase 4 list). The owner's first full `make sync`, on 2026-11-27, was killed for memory at 10.4 GiB on the 12 GiB machine during the SLES 15 load, which skips skip and flag (ADR-006). Compose now gives `ingest` Go's soft `GOMEMLIMIT` (`VULNFEED_INGEST_GOMEMLIMIT`, default 8GiB), still with no hard limit (`harden-deployment-config` O1). The SUSE build drops each raw file once parsed, and every OVAL load drops each root once stored.
- **Owner decisions:**
  - O1: a soft limit plus the code trims, not documentation alone or one process per source;
  - O2: default `8GiB`;
  - O3: only the SUSE build drops its raw files.
- **TEST-019 measured again** (16 GiB machine): `ingest oval` 4.90 GiB `anon` peak (6.84 GiB before); a full `ingest all` exits 0 at 7.65 GiB. TEST-017 checks the new default.
- **Also:** `fix-config-sample` restored the all-commented `deploy/config.yaml`, which the owner's 2026-11-27 edit had made active, failing two `internal/config` tests; no behaviour changed.
- **No OpenAPI change.** `make e2e` passed (68).
- **No gate moves.**

Update 2026-12-04 to 2026-12-05, `owned-sqlite-storage` (ADR-009; `docs/superpowers/specs/2026-12-04-owned-sqlite-storage-design.md` and its plans):
- **PostgreSQL is replaced by owned SQLite files** (owner decisions O1 to O5, 2026-12-04). Each source writes one SQLite generation per item and load under `storage.dir`; `serve` reads them read-only and immutable; no upstream `db` package, linkname or upstream table is used. ADR-009 supersedes ADR-002 and amends ADR-001 and ADR-005. It was built in phases, with the API unchanged in each: the only `make spec` diff was the `/readyz` description in phase 4, with `info.version` 0.1.0 to 0.1.1 (O5).
- **Phases 0 and 1, the framework and `msrc`** (2026-12-04): `internal/store` (generations, `CURRENT`, the file lock), `tools/sqlc`, `storage.dir` and the `vfdata` volume; `ingest`'s lock and status move to files for every source; `msrc` moves into `msrc/msrc`. Evidence: 34 parity goldens, and `deploy/tests/compare.sh 960d501 msrc`, 0 of 4,000 requests differing. As built, the status files are one per source, and `msrc`'s `meta` holds the code pin in `upstream_version` and the data commit in `upstream_revision`.
- **Phase 2, `oval`** (2026-12-04 to 2026-12-05): every family and release, with the OVAL-format families' source records stored. A release with all its roots is published whole, so a SUSE reload failing on one root keeps every root's earlier load (O4). Evidence: 13 parity files (419 requests), and `compare.sh d10a3f3 oval`, 0 of 12,892 differing.
- **Phase 3, `cpe`** (2026-12-05): the three feeds. A row with a NUL byte or invalid UTF-8 is skipped and counted, never stored (owner decision, 2026-12-05), which lets `nvd` load past the one `hucommerce` CPE that PostgreSQL refused. Evidence: 5 parity files (624 requests), and `compare.sh 64b8220 cpe`, 0 of 6 differing (`vuls` only; `nvd` failed on both sides then).
- **Phase 4, `cve`, then PostgreSQL removed** (2026-12-05): the eight feeds, NVD source records, and go-cve's CPE matching ported with hash tests. PostgreSQL left the configuration (a `database.*` setting is refused at load, owner decision D1), compose, e2e, `internal/db` and the role script, and the driver became `modernc.org/sqlite` v1.63.0 (D2). Evidence: 6 parity scenarios (1,104 requests); `compare.sh dc6c406 cve`, 1 of 2,816 differing, `mitre` drift between the two ingests and not counted; and `msrc`, `oval` and `cpe` compared again against `dc6c406`: 0 of 4,000, 0 of 12,157, and 4 of 6, all four from the skip-and-count decision.
- **TEST-019 measured again** (8 vCPUs, 14.9 GiB; `deploy/tests/README.md`): `ingest cve` 476 s against a target of under 11 min; `ingest all` 1,158 s with a 5.70 GiB `anon` peak; `storage.dir` 11,986 MiB against 12,071 MiB; `getCve` p95 3.57 ms and `listOvalByPackage` p95 7.57 ms against 10 ms. `serve`'s memory missed its target of under 195 MB (294 MB after the CVE lists and both latency runs), and the owner accepted it on 2026-12-05 (NFR-003).
- **Phase 4's `/readyz` schema-version check is done:** `/readyz` is 200 when `storage.dir` is readable and every enabled item's published schema is one this build reads (FR-013).
- **No longer apply:** the bound of 44 connections (the `bound-serve-database-access` update above) and phase 0's fallback of one database per source (ADR-002).
- **No gate moves.**

Update 2026-12-10, wave 2 image and export targets (SRV-06, SRV-10):
- **`make image` replaces only its own tags** (SRV-06): `IMAGE_TAG` (default `local`) names the tag; `clean-image` removes only `localhost/vulnfeed{,-ingest}:$(IMAGE_TAG)`; `image-data` builds `localhost/vulnfeed-data:$(IMAGE_TAG)` from an export in `DEST`; `image-version` takes the tag from the latest git tag. `image-targets-test` checks all four with a stub engine, in `make check`.
- **`make export` works on Linux** (SRV-10): `ingest`'s compose user and data mount options come from `VULNFEED_UID`, `VULNFEED_GID` and `VULNFEED_DATA_MOUNT_OPTS`, which `make export` sets under a rootful engine or with SELinux enforcing; under rootless Podman it adds `deploy/compose.rootless.yaml`. `export-test` checks it with a stub engine, in `make check`.
- **`make e2e` holds 82 checks**, all passed at `eee1034`.
- **No OpenAPI change.**
- **No gate moves.**

Update 2026-12-10, the design brought up to date (owner, SRV-15):
- **ADR-009 records the SQLite storage** decided on 2026-12-04, supersedes ADR-002, and amends ADR-001 and ADR-005. `01-PROBLEM-STATEMENT.md` to `09-VALIDATION-PLAN.md`, `diagrams/container.mmd` and `diagrams/ingest-flow.mmd` now describe the storage as built and the wave 2 image targets. The frozen snapshot in `docs/` and `machine-readable/` are unchanged.
- **No OpenAPI change.**
- **No gate moves.**

Update 2026-12-10, branch flow (owner):
- **`staging` is retired** (CON-006 changed; owner, 2026-12-10): `feature/<name>` branches start from `master` and merge back by pull request with a merge commit. CI runs on pull requests into `master` and on pushes to `master` and `v*` tags; `breaking-change` compares a push to `master` with the previous `master` commit. The 2026-11-27 `add-staging-branch-flow` update above records the flow this replaces.
- **No OpenAPI change.**
- **No gate moves.**

Update 2026-12-10, up-front validation records removed (owner):
- **The result files of TEST-001 to TEST-004, and of the 2026-12-04 storage comparison, are no longer in the repository**; git history keeps them. `09-VALIDATION-PLAN.md` now states what each of TEST-001 to TEST-004 showed, and the decisions taken on them are cited where they were adopted: ADR-001 (the linknamed `newDB`, the Fedora port), ADR-002 (the status schema), ADR-004 (`additionalProperties: true`, nullable arrays), CON-002 (PostgreSQL 18.7) and the upstream-globals table in `06-ARCHITECTURE.md` (`batch-size`, `config.Revision`).
- **No OpenAPI change.**
- **No gate moves.**

There are no effort or schedule estimates: team capacity and target dates were not given. Phase 3 depends only on phase 0 and can run in parallel with phases 1 and 2.
