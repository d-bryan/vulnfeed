# Tasks

Commit messages start with `sync-docs-add-examples:`.

## 1. Docs

- [x] 1.1 Items 1 to 3 (`06`). Verify: the `examples/` row names all five scripts and `lib.sh`; no living sentence still says `deploy/e2e.sh` holds 41 checks.
- [x] 1.2 Items 4 to 6 (`09`, `08`). Verify against a full `make e2e` log: 68 checks, 27 of them `examples:`.
- [x] 1.3 Item 8: correct the count in the archived `openspec/changes/archive/2026-11-27-add-examples/tasks.md` 7.3. Verify: `openspec validate --all --strict` still passes.

## 2. Final checks

- [ ] 2.1 `make check` and `openspec validate --all --strict` pass.

## Workflow follow-up

- Archive this change.
