# Implementation Roadmap: vulnerability-feed

Five sequential phases, each gated (diagram: `diagrams/roadmap.mmd`). Phase 0 retires the riskiest assumptions before any module work. CVE goes first because it exercises pagination, mapping and SDK generation together.

| Phase | Outcome | Dependencies | Acceptance gate | Risks | Rollback |
|---|---|---|---|---|---|
| 0. Skeleton and spikes | Repo on `master`; Huma app with `serve`, `ingest`, `spec`; compose with Postgres; CI spec diff; spikes S1, S2, S4 | none | S1, S2, S4 pass or their fallbacks are chosen; both spec files generated, with the spec diff passing locally (`make check`) | S1 fails (A-001) | Fallback: one database per source (ADR-002) |
| 1. CVE module end to end | Ingest framework: per-source lock, skip-and-flag (ADR-006), status table and `/v1/sources` (delivered first, by `add-ingest-framework`); ingest for seven feeds (JVN off); mappers with golden tests; FR-001 to FR-005; pagination cache; CVE rows in `/v1/sources` | Phase 0 | Full ingest time and disk measured (NFR-003); cursor-walk test passes | Memory for the cached sorted set (ADR-005) | Switch hot endpoints to keyset SQL |
| 2. CPE and OVAL modules | CPE ingest and FR-006; goval glue ported per distro (18 releases across 9 distro streams); FR-007, FR-008; spike S3 | Phase 1 | Every configured release loads or shows `unavailable`; missing-URL test passes | Copied glue drifts from upstream; SUSE or Fedora don't load | Drop the failing release from config; record it in OOS |
| 3. MSRC module | Own tables and loader for vulnerability and supersedence JSON at the pinned commit; FR-009; SQL keyset pagination | Phase 0 | MSRC endpoints in the spec; golden tests pass | windows-vuln-feed format change | Re-pin the previous commit |
| 4. Hardening and v0.1.0 | The SDK-build change (the TEST-007 job); final pre-push step: `harden-e2e-checks`, then `review-security-pass`, then the first push, which brings the first CI run of TEST-005, TEST-006, TEST-007 and TEST-020; `/readyz` schema-version check; README; bundled LICENSE and NOTICE; SDK repo switched to the committed `openapi-3.0.yaml`; weekly upstream bump PRs on | Phases 1 to 3 | All CI checks in `09-VALIDATION-PLAN.md` green; tag v0.1.0 | none new | Revert the tag |

Phase 0 gate status (2026-11-24): S1 passed, S2 passed, and S4 is resolved (the property holds; the mechanism is chosen, and TEST-004 passes once the skeleton implements it). No fallback was needed. What remains for the gate is the skeleton itself, with both spec files generated in CI.

Update 2026-11-25: `add-service-foundation` delivered the skeleton without a database: the binary with `serve`, `ingest` and `spec`, the Huma API, the committed spec files, and the CI workflow with the spec diff. Two gate items remain: the first CI run on `master` (TEST-005) and compose with Postgres (`add-local-deployment`).

Update 2026-11-25, later:
- `add-local-deployment` delivered compose with Postgres, which closes that gate item (TEST-018 passes). The first CI run on `master` (TEST-005) is the one item left; it runs after the owner's first push.
- `add-ingest-framework` delivered the ingest framework ahead of the CVE module: skip-and-flag (ADR-006) moved from phase 2 to phase 1, together with the status table, `/v1/sources` and the per-source lock. Stale detection by age shipped with it, so it left phase 4.
- Phase 4 ends with a final pre-push step: `harden-e2e-checks`, then `review-security-pass`, then the first push.

Update 2026-11-25, `add-cve-module`:
- Phase 1 has the CVE module without its paged endpoints:
  - ingest for seven feeds (JVN off);
  - mappers with golden tests and a field-coverage test;
  - `getCve` and `getCvesBatch` (FR-001, FR-002);
  - CVE rows in `/v1/sources`;
  - the read-only linknamed driver.
- **Gate item "Full ingest time and disk measured" is done for CVE:** about 21 min, 7.1 GiB, 6.3 GiB peak memory (TEST-019, NFR-003).
- **Remaining for the phase 1 gate:**
  - `add-cursor-pagination`: FR-003 to FR-005, the cursor-walk test TEST-012, and the ADR-005 sign-off using `add-cve-module` `measurements.md`;
  - then the SDK-build change (TEST-007).
- The compose deployment gained a separate ingest image with `git`, because the upstream fetchers unpack GHCR feeds with it (CON-007). `review-security-pass` in phase 4 takes up the accepted residual risk of running `git` on tag-fetched artifacts.
- **Phase 2 risk:** go-cpe v0.10.0 also needs the ingest image's `git`.

There are no effort or schedule estimates: team capacity and target dates were not given. Phase 3 depends only on phase 0 and can run in parallel with phases 1 and 2.
