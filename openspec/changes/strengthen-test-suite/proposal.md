# Proposal

## Why

Of 315 spec scenarios, about 276 have a test that asserts their outcome ([full code review](../../../docs/reviews/2026-11-26-full-code-review.md), R8's coverage table). The remaining gaps include behaviour that the other hardening changes touch:
- "A busy source does not stop the others" has no test; the test named for it injects a failure instead (CR-020).
- The per-source `stale_after` wiring is never asserted, which affects eight `service-config` scenarios (CR-021).
- The linkname comments and TEST-021 claim that a changed upstream signature fails the build. It does not (CR-029).
- Several assertions cannot fail, or are too loose to catch the defect they name (CR-049).
- The docs-sync hook, which creates branches and worktrees, has no tests (CR-050).

`make check` also differs from CI, although `CLAUDE.md` says they are the same (CR-042).

## What Changes

- **CR-020:** hold one source's advisory lock from a second connection, run `ingest all`, and assert exit 3, that the other sources loaded, and the order.
- **CR-021:** assert each status item's `StaleAfter` in `modules_test.go`, and add a `Derive` case where a source threshold shorter than the global one makes an item stale.
- **CR-029:** a test that compares the signatures of every linknamed upstream function (`newDB` in `cve`, `cpe` and `oval`; `filterCveDetailByCpeURI`, `match`, `isSamePartVendorProduct`) with the pinned module source. Correct the comments.
- **CR-049:**
  - Check SQLSTATE 42501/25006 and the table's absence in `TestServeCannotWrite`.
  - Compare ACLs in `TestPrepareIdempotent`.
  - Remove the dead `Derive` assertion.
  - Assert record IDs, not counts.
  - Check problem+json on unrouted paths.
  - Replace the singleflight tests' sleeps with an "entered" counter.
- **CR-050:** table tests for `docs-sync-after-archive.sh` in a scratch repository, and the bash guard extended to pods and networks, with cases.
- **CR-051:**
  - CLI-level tests for an OVAL release the feed does not hold (`unavailable`, exit 1);
  - recovery tests for `/readyz` going from 503 back to 200;
  - recovery tests for `cve` and `cpe` reconnects, using the TCP-forwarder pattern `msrc` and `oval` already use.
- **CR-042 (local part):** `make check` adds `openspec validate --all --strict` (when the CLI is present) and `go mod tidy -diff`. CI's lint job adds `go mod tidy -diff` and `go mod verify`. `CLAUDE.md`'s "same as CI" line is reworded.
- **CR-056:** the field-coverage walker follows embedded structs of unexported types, and `TestOvalGolden` asserts one fixture per configured family.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. Tests, hooks and tooling only; `.openspec.yaml` sets `skip_specs: true`.

## Impact

- **Design IDs:** TEST-004, TEST-010, TEST-011, TEST-016, TEST-021; FR-011, FR-013, NFR-008; `09-VALIDATION-PLAN.md`, which has no TEST row for FR-013, NFR-007 or NFR-008.
- **Roadmap:** phase 4 ("Hardening and v0.1.0"), ahead of the final pre-push step. It moves toward "All CI checks green". The `docs/architecture/` updates (09: TEST-021 wording, TEST rows for the covered scenarios) go through `sync-docs-strengthen-test-suite`.
- **OpenAPI output:** none.
- **Code:** `*_test.go` across `cmd/vulnfeed`, `internal/{db,status,api,ingest}` and `internal/source/*`; `.claude/hooks/{bash-guard.sh,test/run.sh}`; `Makefile`; `.github/workflows/ci.yml`; `CLAUDE.md`.
- **Out of scope:**
  - The e2e and local-deployment gaps (`harden-e2e-checks`).
  - The test-budget fix (`fix-integration-test-budget`).
  - Coverage percentage reporting (not asked for by the design).
- **Owner decisions:** none expected.
- **Planning:** design and tasks are written when this change starts.
