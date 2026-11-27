# Proposal

## Why

The owner wants `master` protected, with a `staging` branch between feature work and `master`: features merge into `staging` by pull request, every check runs there, and `staging` is promoted to `master` by pull request. The CI workflow (`.github/workflows/ci.yml`) triggers only on `master`, so `staging` would get no CI. It also lacks two checks this repository owns: the secret scan, which only `make check` runs, and TEST-006, the breaking-change diff, which `09-VALIDATION-PLAN.md` lists as "runs with the first push" but no job implements. The OpenSpec CLI pin in CI (2.1.1) lags the version in use (2.2.0). Nothing catches a secret or an unformatted file before it is committed.

Nothing has been pushed, so the workflow can be right before its first run. The owner configures GitHub (branches, rulesets, default branch) and pushes.

## What Changes

- **CI triggers**: pushes to `staging` and `master`, and pull requests into `staging`. A `staging` to `master` pull request is judged by the checks of `staging`'s push run on the same commit, which GitHub counts for required checks (owner decision O4).
- **New CI job `secret-scan`**: `make secret-scan` over the full history (`fetch-depth: 0`).
- **New CI job `breaking-change` (TEST-006)**: oasdiff, pinned as a Go tool, compares `api/openapi-3.0.yaml` with the target branch's copy (a pull request's base; `master` for a push to `staging`) and fails a breaking change that `info.version` did not mark with a major increase. Also `make api-breaking BASE=<ref>` locally. (Owner decision O3.)
- **OpenSpec CLI pin** in CI: 2.1.1 to 2.2.0.
- **Pre-commit rules**: a versioned git hook, `.githooks/pre-commit`, enabled once per clone with `make git-hooks`, which runs fast checks on staged changes: a gitleaks scan of the staged diff, a format check of staged Go files, and `go mod tidy -diff` when `go.mod` or `go.sum` is staged (owner decisions O1, O2).
- **`CONTRIBUTING.md`**: the branch flow, the required checks by name, and the GitHub settings the owner applies.
- **`CLAUDE.md`, `openspec/config.yaml`**: feature branches start from `staging`; `master` is protected and receives `staging` by pull request; the hook and the new targets.

## Design IDs

- CON-006 ("Default branch is `master`; CI triggers on it"): **changed**. `master` stays the release branch; CI also triggers on `staging`, and features no longer branch from `master`. The constraint's wording changes in the doc follow-up.
- TEST-006 (NFR-001): implemented.
- TEST-005 and the other CI jobs: unchanged, now also run on `staging`.
- New: the `staging` branch flow, the CI secret scan and the pre-commit hook.

## Roadmap

Phase 4, "Hardening and v0.1.0": the CI checks its gate requires ("All CI checks in `09-VALIDATION-PLAN.md` green"). TEST-007 and TEST-020 move with the SDK work to a separate repository next to this one (owner, 2026-11-27); this change leaves them to that repository.

## Out of scope

- GitHub configuration: creating `staging`, rulesets or branch protection, the default branch, merge methods. The owner does it; `CONTRIBUTING.md` lists the settings.
- Pushing, tagging, opening pull requests.
- TEST-007 and TEST-020 (SDK repository).
- Dependency bump automation (phase 4's "weekly upstream bump PRs").
- Running the full `make check` in the hook.

## OpenAPI

No change to `api/`. TEST-006 judges future changes.

## Capabilities

### New Capabilities

None. Repository tooling only; `.openspec.yaml` sets `skip_specs: true`.

### Modified Capabilities

None.

## Impact

`.github/workflows/ci.yml`; `Makefile`; new `.githooks/pre-commit`, `tools/oasdiff/go.mod`, `CONTRIBUTING.md`; `CLAUDE.md`; `openspec/config.yaml`. Doc follow-up (`sync-docs-add-staging-branch-flow`): CON-006 in `02-REQUIREMENTS.md`, TEST-006 and the "CI/CD" paragraph in `09-VALIDATION-PLAN.md`, the phase 4 row in `08-IMPLEMENTATION-ROADMAP.md` (TEST-007 and TEST-020 to the SDK repository).
