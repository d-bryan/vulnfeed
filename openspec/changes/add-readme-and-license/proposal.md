# Proposal

## Why

The repository is about to go public as a portfolio project, but its root has neither a `README.md` nor a `LICENSE`. A visitor sees a bare file list with no explanation, and code with no licence is "all rights reserved" by default, so nobody may reuse it. Phase 4 of `08-IMPLEMENTATION-ROADMAP.md` already lists "README" among its items; the project licence is new.

## What Changes

- **`LICENSE` at the repository root.** The project's own licence. The licence itself is an owner decision, raised in design. The licences of the four upstreams stay where they are, in `third_party/` (CON-004).
- **Both images carry the project licence** at `/usr/share/doc/vulnfeed/LICENSE`, beside the upstream licences under `/usr/share/doc/vulnfeed/third_party/`. This is new behaviour (a delta to `local-deployment`).
- **`deploy/e2e.sh` checks the licence files in both images**: the project `LICENSE` and the four upstream `LICENSE` files, each compared with the repository's copy. Today no check covers the upstream half (scenario "Licence texts in both images"); the check reads files from a created container, so it works on the distroless `serve` image, which has no shell.
- **`README.md` at the repository root**, written for someone who has never seen the project:
  - what vulnfeed is and what it serves (the four sources, one REST API, the OpenAPI output that feeds the SDKs);
  - an architecture sketch: one binary, `serve`/`ingest`/`spec`, one PostgreSQL schema per source, read-only `serve`;
  - a quick start with `podman compose` (or `docker compose`) from `deploy/`, the first ingest and a few `curl` calls, each command checked against the current compose file and API;
  - the security posture in brief: loopback by default, no authentication (OOS-002, ADR-008), hardened containers;
  - how to build and test (`make` targets);
  - where the design lives (`docs/architecture/`, the ADRs, `openspec/`) and how the project was built (spec-driven, with OpenSpec);
  - licence and third-party notices.
- The README links to `deploy/README.md` for deployment detail instead of repeating it.

No change to code paths, configuration or the API.

## Design IDs

- Touches CON-004 (upstream licences; unchanged, now joined by the project's own) and NFR-004 (single binary, compose deployment; the quick start documents it).
- Cites OOS-002 and ADR-008 in the README's security section.
- New behaviour: the project licence in the repository and in both images.

## Roadmap

Phase 4, "Hardening and v0.1.0": the row's "README" item. It moves phase 4 toward its gate, the first push and v0.1.0.

## Out of scope

- CI: the workflow's first run, badges, and anything that needs a remote. The README carries no CI badge until CI has run.
- The secret scan of the git history (its own change, `add-secret-scan`).
- Per-file licence headers (SPDX lines) in the Go sources, unless the owner asks for them in design.
- Changes to `CLAUDE.md`, `.claude/`, `docs/` or the SDK repository. Whether `CLAUDE.md` and `.claude/` are published is the owner's call at push time.
- Hosted deployment instructions (OOS-006).

## OpenAPI

No change to `api/openapi.yaml` or `api/openapi-3.0.yaml`; no `info.version` bump.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `local-deployment`: a new requirement that both images carry the project licence; the existing "Images carry the upstream licences" requirement is unchanged.

## Impact

- New files: `LICENSE`, `README.md`.
- `Dockerfile`: one `COPY` per image stage.
- `deploy/e2e.sh`: one check over both images.
- `docs/architecture/` updates for the `sync-docs-add-readme-and-license` follow-up: the repository layout table in `06-ARCHITECTURE.md` (root `LICENSE` and `README.md`), the "Licences are bundled" security bullet, CON-004's note in `02-REQUIREMENTS.md`, and the phase 4 row in `08-IMPLEMENTATION-ROADMAP.md`.
