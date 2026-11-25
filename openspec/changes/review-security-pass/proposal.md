# Proposal

## Why

Nothing has been pushed yet, so the first push publishes the whole codebase at once. Before it, the code gets one deliberate review pass:
- correctness and security across everything built so far;
- an audit of dependencies, pins and secrets;
- a decision on the open findings from the per-change verifications.

Running it once at the end catches problems that only show across changes. Fixing them before the push keeps them out of the published history.

## What Changes

- **Code review** of the full diff since the repository's first commit, with the `/code-review` skill. The owner picks the level when this step starts: the skill's max and ultra levels are used only on explicit request.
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
- Fixes for whatever the review finds, each as its own commit. A finding that changes behaviour becomes a spec delta in this change, and `skip_specs` is removed if so.

## Capabilities

### New Capabilities

None expected.

### Modified Capabilities

None expected. If a finding changes specified behaviour, its delta is added here when it is known.

## Impact

- **Design IDs:** NFR-001 (contract stability), NFR-005 (secure default), NFR-007 (logs), ADR-008, CON-004 (licences, as far as the dependency audit reaches); every ADR the review touches.
- **Roadmap:** phase 4, the final pre-push step, after `harden-e2e-checks` and before the first push. Its `docs/architecture/` updates go through its own `sync-docs-review-security-pass` follow-up, which the archive hook scaffolds.
- **OpenAPI output:** none expected. A fix that changes the contract regenerates `api/` and states its SDK impact.
- **Code:** unknown until the review runs; probably `tools/` (scanner pins), `.github/workflows/ci.yml` (a scan job), and small fixes anywhere.
- **Out of scope:**
  - authentication (OOS-002);
  - hosted or multi-user deployment (OOS-006);
  - any upstream change: the project does not engage upstream.
- **Planning:** design and tasks are written when this step starts.
