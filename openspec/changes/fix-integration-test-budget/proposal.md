# Proposal

## Why

`make test-integration` cannot pass today, so neither can the CI `integration` job that the first push will run. One MSRC subtest, `TestLoadFailureKeepsRows/oversized_file`, feeds 1 GiB of whitespace through the decoder:
- under `-race`, which both `make test-integration` and CI use, it runs into the 10-minute default timeout;
- the timeout panic skips `t.Cleanup`;
- Ryuk is disabled on Podman;
- so every PostgreSQL test container alive at that moment is leaked.

The 2026-11-26 baseline left two such containers behind. Every later hardening change runs this suite, so the fix comes first ([full code review](../../../docs/reviews/2026-11-26-full-code-review.md), CR-011 and CR-028).

## What Changes

- **CR-011, the oversized-file subtest:** make the MSRC decompressed-size cap injectable (a field that defaults to the 1 GiB constant), and run the subtest with a cap of about 1 MiB.
  - It still exercises the same rollback path, now in milliseconds with or without `-race`.
  - The 1 GiB value stays covered by the unit test `TestDownloadLimits`.
  - Add an explicit `-timeout` to `make test-integration` and to the CI `integration` job as a backstop.
- **CR-028, the container leak:** register the container's cleanup in `dbtest.Start` before checking the start error, because testcontainers returns a container together with a wait-strategy error. Also bound the start with a context timeout.

Root cause, from the review: Go 1.27's `encoding/json` runs on `jsontext`, which keeps a whole whitespace run in its buffer. Under `-race`, every refill's self-copy of that buffer is instrumented, which makes the run quadratic. No product behaviour changes; the production per-record bound is `harden-ingest-fetch` (CR-010).

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. This changes tests and the test harness only; `.openspec.yaml` sets `skip_specs: true`.

## Impact

- **Design IDs:** TEST-005 to TEST-020 (the integration suite that runs in CI); `09-VALIDATION-PLAN.md` already records this subtest's 1,274 s as "a test-budget defect for its own change".
- **Roadmap:** phase 4 ("Hardening and v0.1.0"). It moves toward the gate "All CI checks in `09-VALIDATION-PLAN.md` green", and comes first among the phase 4 hardening changes, because every other change runs the integration suite. Its `docs/architecture/` updates (the 09 note) go through its `sync-docs-fix-integration-test-budget` follow-up.
- **OpenAPI output:** none.
- **Code:** `internal/source/msrc/{fetch.go,load_integration_test.go}`, `internal/db/dbtest/dbtest.go`, `Makefile`, `.github/workflows/ci.yml`.
- **Out of scope:** the production per-record memory bound (CR-010, `harden-ingest-fetch`) and the other test-gap findings (`strengthen-test-suite`).
- **Owner decisions:** none expected.
- **Planning:** design and tasks are written when this change starts.
