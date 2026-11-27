# Proposal

## Why

`harden-serve-http` was archived on 2026-11-27 (commit `3f18518`). It fixed six findings of the full code review (CR-007, CR-017, CR-018, CR-024, CR-047, CR-048):
- `serve` has fixed idle, write and header limits, and a shutdown that overruns its budget, or is interrupted by a second signal, closes the remaining connections and exits 0;
- every request's `Host` is checked on every listener, `/healthz` and `/readyz` included: `localhost`, an IP literal and the names in the new `server.allowed_hosts` key pass, anything else is 421;
- `listCpes` path values are at most 255 characters, and a value with a NUL byte or invalid UTF-8 answers an empty page with no read; an unknown pair's empty list is no longer cached;
- `searchCpes` runs behind a two-slot gate, a wait that runs out is a 503 with `Retry-After: 1`, and the ranking stops when the request ends;
- `getCvesBatch` declares 400, 408, 413 and 415;
- the OpenAPI files gained those two additions, with `info.version` staying `0.1.0`.

`docs/architecture/` still describes the earlier behaviour. For example, 06's trust boundary 2 says exposure "is limited by the default bind address" alone, its "Configuration" block has no `allowed_hosts`, `getCvesBatch` is described as answering 422 only, 02's FR-006 sets no limit on the path values, and the compose e2e paragraph counts 38 checks. This follow-up brings the documentation in line with what was built.

## What Changes

Documentation, `CLAUDE.md` and one clause of `openspec/config.yaml` only. Each item names its design ID. The evidence:
- the archived change `openspec/changes/archive/2026-11-27-harden-serve-http/`: its design (D1 to D7, O1 to O5, Risks, the doc-update list and the "Apply notes"), its specs and its `tasks.md`;
- its commits (`git log --oneline --grep '^harden-serve-http:'`, tasks 1.1 to 9.1) and the archive commit `3f18518`;
- the code on `master`, checked by `grep` for every name written.

- **`06-ARCHITECTURE.md`:**
  - **Components table** (NFR-005, ADR-008):
    - **`cmd/vulnfeed`:** the server limits and the shutdown outcome;
    - **`internal/api`:** `CheckHost`;
    - **`internal/config`:** `server.allowed_hosts`;
    - **`internal/source/cpe`:** the search gate, the cancellation and the uncached empty pair list.
  - **Trust boundary 2:** the Host check and its rule (O1 c), including that it covers `/healthz` and `/readyz`.
  - **"CVE operations":** `getCvesBatch` declares 400, 408, 413 and 415 (O5).
  - **"CPE operations":** `listCpes` values at most 255 characters, NUL and invalid UTF-8 answer an empty page, an unknown pair is not cached; `searchCpes` at most 2 at a time, a busy 503 with `Retry-After`, and cancellation (O3, D4, D5).
  - **"Huma settings":** no change; `info.version` stays `0.1.0` (O4 b).
  - **"Configuration":** `server.allowed_hosts` in the YAML block and a sentence on how it is read (O1 c).
  - **"Serve's connection bounds":** a "Search gate" bullet with the relation to the 4-connection `cpe` pool (apply notes).
  - **"Local deployment":** the Host check under compose's `0.0.0.0` listener, and the e2e paragraph's check count and the new Host check (D3, task 4.4).
  - **"Security" and "Observability":** the server limits, the Host check, the shutdown behaviour, and the INFO line for a refused host.
- **ADR-008:** a dated implementation note in Consequences: the Host check is a mitigation added to the loopback default, and changes no bind default or other decision. The Status line is left as it is (see design, "ADR check").
- **ADR-005:** a dated note on the `cpe` module "Entries" bullet: an unknown pair's empty list is not kept in the LRU.
- **`02-REQUIREMENTS.md`:** FR-002, FR-006, FR-013 and NFR-005 rows gain the new rules, appended to their measure cells; the "Concurrent serve load" race bullet gains the search gate.
- **`04-DOMAIN-MODEL.md`:** the `CpeVendorProduct` row (the 255 limit) and the `serve` request row (421, the busy 503).
- **`09-VALIDATION-PLAN.md`:** a header sentence for `harden-serve-http`; TEST-005, TEST-006, TEST-017 and TEST-018 gain status text (the intended additive contract change, the e2e Host check).
- **`08-IMPLEMENTATION-ROADMAP.md`:** a dated note after `fix-api-data-edge-cases`'s.
- **`openspec/config.yaml`:** the "serve binds 127.0.0.1 by default" invariant gains the Host check (design D9).
- **`CLAUDE.md`:** the repo-map rows for `cmd/vulnfeed/`, `internal/api/…`, `internal/source/cpe/` and `deploy/`, and one clause in the loopback design invariant.
- **No change needed:**
  - **`01`, `03`, `05`, `07`, `10`, `README.md` and the diagrams:** nothing they state changed.
  - **NFR-001, BR-001, BR-002, BR-004, FR-001, FR-007, CON-003:** their text holds.
  - **The OpenAPI contract:** unchanged here; `info.version` stays `0.1.0`.
  - **ADR-001, 002, 003, 004, 006, 007:** unchanged (ADR-004 is checked, see design).
  - **The review report, the frozen package snapshot and `machine-readable/`:** never edited.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None: documentation only. `.openspec.yaml` sets `skip_specs: true`. The archive already synced the delta specs (`service-cli`, `api-contract`, `cpe-source`, `service-config`) into `openspec/specs/`.

## Impact

- **Design IDs:** NFR-005, FR-002, FR-006, FR-013, ADR-008 (dated note), ADR-005 (dated note), TEST-005, TEST-006, TEST-017, TEST-018; the phase 4 roadmap entry. NFR-001 and ADR-004 are checked and need no text change. No FR, NFR, BR, CON, A or Q status moves.
- **Roadmap:** phase 4 ("Hardening and v0.1.0"). It documents a finished change and moves no gate.
- **OpenAPI output:** none here. The archived change added `maxLength: 255` on two `listCpes` parameters and four declared responses on `getCvesBatch`, additive, with `info.version` staying `0.1.0`.
- **Files:**
  - `docs/architecture/02-REQUIREMENTS.md`, `04-DOMAIN-MODEL.md`, `06-ARCHITECTURE.md`, `08-IMPLEMENTATION-ROADMAP.md` and `09-VALIDATION-PLAN.md`;
  - `docs/architecture/adr/ADR-005-cursor-pagination.md` and `adr/ADR-008-no-auth-mvp-loopback-default.md`;
  - `CLAUDE.md` and `openspec/config.yaml`.

  Nothing in the frozen package snapshot or `machine-readable/`.
- **Out of scope:**
  - any code, `deploy/` or `api/`;
  - the sibling changes merged with it (`guard-empty-loads`, `fix-api-data-edge-cases`, `bound-serve-database-access`, `harden-deployment-config`, `fix-oval-read-consistency`): their effects are documented by their own follow-ups, or by none yet;
  - NUL and invalid UTF-8 on OVAL `{name}`/`arch` and CVE `cpe`, which the archived design lists as an open, deferred question and did not touch.
