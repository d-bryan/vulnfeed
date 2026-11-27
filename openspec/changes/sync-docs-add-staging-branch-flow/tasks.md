# Tasks

Doc edits only (design D1). Commit messages start with `sync-docs-add-staging-branch-flow:`.

## 1. Requirements and validation plan

- [ ] 1.1 Items 1 and 2 (`02`). Verify against `.github/workflows/ci.yml` and `CONTRIBUTING.md`.
- [ ] 1.2 Items 3 to 7 (`09`). Verify against `ci.yml`, the `Makefile` and the archived commits.

## 2. Architecture, roadmap, README

- [ ] 2.1 Items 8 to 11. Verify: no living text says CI triggers only on `master`, that CI does not run the secret scan, or that TEST-007 or TEST-020 runs in this repository.

## 3. Final checks

- [ ] 3.1 `make check` and `openspec validate --all --strict` pass.

## Workflow follow-up

- Archive this change; the hook skips `sync-docs-*` archives.
