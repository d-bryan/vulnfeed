# ADR-0005: Commit generated output, and fail CI on drift

- Status: Accepted, amended by ADR-0016
- Date: 2026-11-20

## Context

Generated output can be committed or produced only in CI.

- Go modules must be committed to be importable.
- Reviewers should see what a spec change or a generator upgrade does to each SDK.
- Uncommitted output hides breakage until someone builds it.

## Decision

Commit every generated file:

- `spec/derived/openapi-3.0.yaml`, `spec/derived/LOSS_REPORT.md`, `spec/derived/LOSS_REPORT.adoc`
- `sdks/<target>/` (whole folders)
- `docs/api/html/`, `docs/api/asciidoc/`
- The compatibility table section of `README.md`

CI regenerates all of them from a clean checkout and fails if `git diff --exit-code` reports any change.

Generated folders contain only generated output plus their `.openapi-generator-ignore`. Handwritten code (tests, examples) lives outside them (`tests/`, `examples/`), so regeneration can replace a whole folder and the ignore files stay simple.

## Consequences

- Pull requests that change the spec are large, but every change is visible.
- A hand edit to generated output always fails CI.
- Generation must give the same output on every run. Any nondeterminism found in M0 or later is a bug to fix (sorting, pinned versions), not a reason to skip the check.
