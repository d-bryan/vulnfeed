# Tasks

Commit messages start with `sync-docs-bound-ingest-memory:`. These edits wait for the owner's review of this planning.

## 1. Docs

- [x] 1.1 Items 1 to 4 (`06`). Verify against `deploy/compose.yaml` (the `ingest` `GOMEMLIMIT` line and its default, no `mem_limit`), `internal/source/oval/glue_suse.go` and `load.go` (`insertRoots`), and `measurements.md`: every variable, default and figure named matches.
- [x] 1.2 Items 5 to 10 (`02`, `03`, `08`, `09`). Verify: each figure matches the archived `measurements.md`, and no living text in `docs/architecture/` still says `ingest` has no memory limit of any kind (dated notes excepted).
- [x] 1.3 Item 11 (`CLAUDE.md`). Verify: the repo-map cell and the compose invariant agree with `deploy/compose.yaml` and `deploy/README.md`.

## 2. Final checks

- [ ] 2.1 `make check` and `openspec validate --all --strict` pass.

## Workflow follow-up

- Archive this change.
