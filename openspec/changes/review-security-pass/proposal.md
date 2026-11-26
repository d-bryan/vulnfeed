# Proposal

## Why

Nothing has been pushed yet, so the first push publishes the whole codebase at once. Before it, the code gets one deliberate review pass:
- correctness and security across everything built so far;
- an audit of dependencies, pins and secrets;
- a decision on the open findings from the per-change verifications.

Running it once at the end catches problems that only show across changes. Fixing them before the push keeps them out of the published history.

## What Changes

- **Code review:**
  - The full review of 2026-11-26 ([report](../../../docs/reviews/2026-11-26-full-code-review.md), 57 findings over `master` @ `d2caf74`) covers the code, structure and design up to phase 3. Its findings are split into the hardening changes that come before this step.
  - This step confirms that each finding is fixed, recorded as "no action", or deferred with a reason, and reviews the diff of those hardening changes.
  - Whether a second whole-codebase `/code-review` pass is still wanted is an owner decision taken when this step starts. If so, the owner picks the level: the skill's max and ultra levels are used only on explicit request.
- **Security review** with the `/security-review` skill, covering:
  - the trust boundaries in `06-ARCHITECTURE.md`;
  - SQL built in code (`internal/db.Prepare`);
  - secret handling in configuration, logs and compose;
  - container privileges;
  - the CI workflow's permissions and triggers.
- **Dependency vulnerability scan** with `govulncheck` against the module graph, the vulsio upstreams included once they are imported. Pinned through a dedicated module file, as with golangci-lint (`add-service-foundation` design D12); the version is checked then.
- **Pin audit:** every image digest, GitHub Action SHA, Go module and tool version is still pinned, current enough, and recorded where `CLAUDE.md` says. Nothing uses `latest`.
- **Secret scan** of the full git history for credentials committed by mistake. The tool and its pin are chosen in design.
- **Open verification findings**, each decided and either fixed or recorded:
  - the "no authentication" warning that fires on every compose start (`add-local-deployment` verification, warning 1). Needs an owner decision: pass the effective publish address to `serve`, or document the warning as expected under compose;
  - the `service-cli` spec wording for usage errors (plain text, not JSON log lines) and the stale design text for D9's loopback check (`add-service-foundation` verification, suggestions 1 and 2).
- **Residual risks to record** from the 2026-11-26 review, after the hardening changes have run:
  - the accepted exceptions, re-checked with the new mitigations in place: the GHCR filter driver (`add-cve-module` D15, now with tar-path and git-environment hardening) and Amazon Linux plain HTTP (`add-oval-module` D5, widened by CR-043);
  - the HTTPS vendor feeds that goval and go-cve read whole into memory with no size cap (out of scope for `harden-ingest-fetch`).
- Fixes for whatever the review finds, each as its own commit. A finding that changes behaviour becomes a spec delta in this change, and `skip_specs` is removed if so.

## Capabilities

### New Capabilities

None expected.

### Modified Capabilities

None expected. If a finding changes specified behaviour, its delta is added here when it is known.

## Impact

- **Design IDs:** NFR-001 (contract stability), NFR-005 (secure default), NFR-007 (logs), ADR-008, CON-004 (licences, as far as the dependency audit reaches); every ADR the review touches.
- **Roadmap:** phase 4, the final pre-push step, after the hardening changes from the 2026-11-26 review and `harden-e2e-checks`, and before the first push. Its `docs/architecture/` updates go through its own `sync-docs-review-security-pass` follow-up, which the archive hook scaffolds.
- **OpenAPI output:** none expected. A fix that changes the contract regenerates `api/` and states its SDK impact.
- **Code:** unknown until the review runs; probably `tools/` (scanner pins), `.github/workflows/ci.yml` (a scan job), and small fixes anywhere.
- **Out of scope:**
  - authentication (OOS-002);
  - hosted or multi-user deployment (OOS-006);
  - any upstream change: the project does not engage upstream.
- **Planning:** design and tasks are written when this step starts.
