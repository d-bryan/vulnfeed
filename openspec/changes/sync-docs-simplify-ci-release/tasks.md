# Tasks

Commit messages start with `sync-docs-simplify-ci-release:`.

## 1. Docs

- [x] 1.1 Items 1 to 4 (`09`). Verify against `.github/workflows/ci.yml`.
- [x] 1.2 Items 5 to 9 (`06`, `02`, `08`). Verify: no living text names the `integration`, `e2e` or `openspec` CI jobs or says goreleaser never publishes.

## 2. Final checks

- [ ] 2.1 `make check` and `openspec validate --all --strict` pass.

## Workflow follow-up

- Archive this change.
