# Proposal

## Why

The `add-local-deployment` verification left four scenarios of the `local-deployment` capability without an automated check. Each behaviour works today: three were checked by hand, and one was never exercised. Nothing would notice a regression. The worst case is silent data loss: PostgreSQL 18 moved its data directory, so a volume mounted at the old path would lose the database on the next container recreate, while `deploy/e2e.sh`, which always starts from an empty volume, kept passing.

This change belongs to the final pre-push hardening step, run before the repository is first pushed.

## What Changes

Extend `deploy/e2e.sh` (and so the CI `e2e` job) with four checks, one per uncovered scenario of `openspec/specs/local-deployment/spec.md`:

- **Existing volume** ("First run creates the roles", scenario "Existing volume"):
  - write a marker table as the ingest role, run `compose down` without `-v`, run `compose up`;
  - check that the marker survives and that the role script did not run a second time.
- **Missing password** ("Passwords are required, never defaulted"): `compose config` with an empty env file must fail, naming each password variable.
- **Image user** ("Minimal, pinned image"): the built image's configured user must be a non-root user (`nonroot` / 65532).
- **Publish address changed on purpose** ("API published on loopback by default"):
  - a second run with `VULNFEED_PUBLISH_ADDR=0.0.0.0` must make the API reachable on the host's network address;
  - the default run must keep refusing it.
  - Optional; the owner decides in design whether the extra compose cycle is worth its CI time.

Added from the [2026-11-26 full code review](../../../docs/reviews/2026-11-26-full-code-review.md):

- **Vacuous checks made real** (CR-019). Four of today's TEST-018 checks can pass when the thing they probe is missing:
  - The "serve holds no ingest credentials" check must first assert that `serve_id` is non-empty and that the serve DSN variable *is* present.
  - The "no PostgreSQL host port" check must fail when `compose port` itself errors.
  - The default-publish-address check must require curl's "connection refused" (exit 7), not any failure, and must fail rather than SKIP when no host address is found.
  - The "serve image has no git / no shell" checks are each paired with a positive run of the same image (`--entrypoint /vulnfeed version`).
- **No upstream data in shell code** (CR-041): the OVAL package name read from the database is passed to `bash -c` as an argument (`"$1"`), as the CPE checks already do.
- **Two more uncovered scenarios** (CR-052):
  - **Entry point:** the image's own entry point is exercised once without compose's `command` override.
  - **Default file:** one run without `VULNFEED_CONFIG_FILE` shows that the default `./config.yaml` is mounted and read.
- **Container settings:** once `harden-deployment-config` lands, assert its settings (`no-new-privileges`, dropped capabilities, read-only serve root filesystem) on the running containers.

No new behaviour: every check asserts a scenario that is already specified, or a setting another hardening change specifies.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The change adds verification for existing `local-deployment` scenarios only; `.openspec.yaml` sets `skip_specs: true`.

## Impact

- **Design IDs:** NFR-004, NFR-005, ADR-008, TEST-017 and TEST-018; scenarios of the `local-deployment` capability.
- **Roadmap:** phase 4 ("Hardening and v0.1.0"), its final pre-push step. Order within that step: this change, then `review-security-pass`, then the first push. Its `docs/architecture/` updates go through its own `sync-docs-harden-e2e-checks` follow-up, which the archive hook scaffolds.
- **OpenAPI output:** none.
- **Code:** `deploy/e2e.sh`; possibly `.github/workflows/ci.yml` if the publish-address run becomes its own job; `Makefile` only if a target changes.
- **Depends on:** `harden-deployment-config` for the container-settings checks; the other hardening changes from the 2026-11-26 review come before this step.
- **Out of scope:**
  - the always-on "no authentication" warning under compose (an owner decision carried by `review-security-pass`);
  - TLS, poolers and hosted deployment (OOS-006);
  - authentication (OOS-002).
- **Planning:** design and tasks are written when this step starts, so they match the code as it is then.
