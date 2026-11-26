# Proposal

## Why

The compose deployment and the images are secure by default in the ways the design names: loopback, required passwords, distroless nonroot serve, and digest pins. A few container-level and licence items are still open ([full code review](../../../docs/reviews/2026-11-26-full-code-review.md)):
- The containers run without `no-new-privileges`, `cap_drop` or a read-only root filesystem (CR-039).
- The role passwords pass through psql's argv, and on the README's route for running against an existing PostgreSQL, a re-run can write them to the server log (CR-040).
- CI jobs have no timeout (CR-042).
- The copied goval code lacks per-file Apache-2.0 notices, and the images ship no licence text (CR-045; CON-004).
- Nothing enforces the CPE cache budget at runtime (CR-055), and the default DSNs fall back to `sslmode=prefer` (CR-057).

## What Changes

- **CR-039:** both compose services get `security_opt: no-new-privileges:true` and `cap_drop: [ALL]`; `vulnfeed` (serve) gets `read_only: true`, and ingest optionally a `mem_limit`.
- **CR-040:** `roles.sql` reads the passwords with psql's `\getenv` instead of `-v` arguments, and guards each role with an existence check, so a re-run is a no-op instead of a logged error.
- **CR-042 (CI part):** every CI job gets `timeout-minutes`.
- **CR-045:**
  - Each `glue_*.go` file and `pages.go` gets the Apache-2.0 notice.
  - `pages.go` is listed in `third_party/goval-dictionary/README.md`.
  - Both images carry `third_party/` and the licence texts CON-004 requires.

  This also delivers phase 4's "bundled LICENSE and NOTICE" item.
- **CR-055:** the serve image or compose sets `GOMEMLIMIT` from the measured budgets, and one measurement of an LRU full of the largest CPE pairs is recorded.
- **CR-057:** a `deploy/README.md` note recommends `sslmode=verify-full` for a database on another host.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `local-deployment`: container privileges, a read-only serve root filesystem, role setup without passwords in argv and safe to re-run, licence texts in the images.

## Impact

- **Design IDs:** NFR-003, NFR-004, NFR-005, CON-004, ADR-008; `add-cve-module` D15 (the ingest container's exposure, reduced); `add-cpe-module` O6 (the 512 MB budget); TEST-017, TEST-018.
- **Roadmap:** phase 4 ("Hardening and v0.1.0"). It covers its "bundled LICENSE and NOTICE" item and comes ahead of the final pre-push step; `harden-e2e-checks` then asserts the new container settings. The `docs/architecture/` updates (06 "Local deployment") go through `sync-docs-harden-deployment-config`.
- **OpenAPI output:** none.
- **Code:** `deploy/{compose.yaml,sql/roles.sql,initdb/10-roles.sh,README.md}`, `Dockerfile`, `.github/workflows/ci.yml`, `internal/source/oval/{glue_*.go,pages.go}` (headers only), `third_party/goval-dictionary/README.md`.
- **Out of scope:**
  - TLS deployment, poolers and hosted operation (OOS-006).
  - Authentication (OOS-002).
  - The pin audit and the secret scan (`review-security-pass`).
- **Owner decisions:** none expected. The `GOMEMLIMIT` value follows the measurement, and design states it.
- **Planning:** specs, design and tasks are written when this change starts.
