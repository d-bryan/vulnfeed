# Proposal

## Why

The README shows single `curl` calls, and the OpenAPI files list every operation. Neither shows how to *use* the API for a task: following `nextCursor`, batching IDs, reading several sources about one CVE, or turning an answer into a pass or fail a script can act on. A small `examples/` directory of runnable scripts fills that gap for someone evaluating or self-hosting vulnfeed. The scripts also serve as API documentation that `make e2e` keeps honest. The SDK repository already plans one SDK example per language (`kb-superseded`), so these stay language-neutral and do not repeat it.

## What Changes

- **New `examples/` directory** with five bash + curl + jq scripts (owner decision D1). Each answers one question and returns an exit code a CI job or cron entry can act on:
  - `check-sources.sh`: is the data fit to use right now? (`ready`, `listSources`)
  - `cve-card.sh`: everything vulnfeed knows about one CVE, across all four sources (`getCve`, `getMsrcVulnerability`, `listOvalByCve`)
  - `cpe-exposure.sh`: which CVEs match a list of CPEs? (`listCveIds` with `cpe`, cursor paging; `getCvesBatch` in chunks of 50; `searchCpes`)
  - `oval-package-fix.sh`: which advisories name a package on a distro release, and which version fixes each? (`listOvalByPackage`, cursor paging)
  - `kb-coverage.sh`: do given Windows KBs, directly or through supersedence, include the fix for a CVE? (`getMsrcVulnerability`, `getKbSupersedence`)
- **`examples/lib.sh`**, sourced by every script: the base URL (`VULNFEED_URL`, default `http://127.0.0.1:8080`), RFC 9457 error output, cursor paging and path encoding.
- **`examples/README.md`**: prerequisites, the ingests each example needs, sample output and the exit-code convention.
- **`deploy/e2e.sh` runs every example** against the data it already loads: cve `paloalto`, cpe `vuls`, oval `alpine 3.24` and `msrc` (owner decision D2). As elsewhere in e2e, inputs come from the loaded rows.
- **`README.md`** links to `examples/`; **`CLAUDE.md`**'s repo map gains a row for it.
- The examples stay lookups (owner decision D3, OOS-001). `oval-package-fix.sh` lists fixed versions and leaves comparison to the reader. `kb-coverage.sh` checks KB numbers the user gives. Neither reads the host's installed packages or updates.

No change to code paths, configuration, images or the API.

## Design IDs

- Touches NFR-004 (the compose deployment the examples run against) and TEST-017 (the e2e run that now also runs them).
- Uses FR-001, FR-002, FR-004, FR-006, FR-007, FR-009, FR-011 (`/v1/sources`) and FR-013 (`/readyz`) only as a client; changes none.
- Bounded by OOS-001 (host scanning and matching installed packages; design D3), OOS-003 (no merged cross-source view in the API: `cve-card.sh` merges on the client side only) and OOS-004 (SDKs and their examples live in the SDK repository).
- New: the `examples/` directory and its scripts.

## Roadmap

Phase 4 of `08-IMPLEMENTATION-ROADMAP.md`, alongside the README. It moves no gate.

## Out of scope

- Scanning a host or an SBOM end to end (OOS-001; vuls does this).
- Examples in Go, Python or other languages, and examples that use the generated SDKs (OOS-004).
- A merged cross-source endpoint (OOS-003).
- Running the examples in CI. CI never starts a database (`simplify-ci-release`), so they run only in local `make e2e`.
- A pinned shell linter. Syntax is checked with `bash -n` only.
- Changes to `docs/`. The doc updates are listed under Impact for the `sync-docs-add-examples` follow-up.

## OpenAPI

No change to `api/openapi.yaml` or `api/openapi-3.0.yaml`; no `info.version` bump.

## Capabilities

### New Capabilities

- `api-examples`: the runnable client examples in `examples/`: the shared conventions (base URL, exit codes, error output, paging) and what each example answers. `make e2e` checks them against loaded data.

### Modified Capabilities

None.

## Impact

- New files: `examples/README.md`, `examples/lib.sh`, `examples/check-sources.sh`, `examples/cve-card.sh`, `examples/cpe-exposure.sh`, `examples/oval-package-fix.sh`, `examples/kb-coverage.sh`.
- `deploy/e2e.sh`: one new section after the MSRC part.
- `README.md`: an "Examples" pointer after the API table. `CLAUDE.md`: one repo-map row.
- New run-time tools: none. bash, curl and jq are already what `deploy/e2e.sh` needs.
- `docs/architecture/` updates for the `sync-docs-add-examples` follow-up:
  - `06-ARCHITECTURE.md`'s code layout gains `examples/`;
  - `09-VALIDATION-PLAN.md`'s TEST-017 row records that the e2e run also runs the examples, with the new check count;
  - `08-IMPLEMENTATION-ROADMAP.md` gets a phase 4 note.
