# Tasks

Doc edits only (design D1). Commit messages start with `sync-docs-add-secret-scan:`.

## 1. 06-ARCHITECTURE.md

- [ ] 1.1 Item 1: the secret-scan bullet in "Security". Verify against the `Makefile` target and `.gitleaksignore`.

## 2. 08-IMPLEMENTATION-ROADMAP.md

- [ ] 2.1 Items 3 and 4: the phase 4 row and bullet, and the dated note. Verify: the row and bullet name `add-secret-scan` as done.

## 3. 09-VALIDATION-PLAN.md

- [ ] 3.1 Items 5 and 6: the two run-log sentences and the "CI/CD" paragraph. Verify against the archived commits' messages.

## 4. Final checks

- [ ] 4.1 `make check` and `openspec validate --all --strict` pass.

## Workflow follow-up

- Archive this change; the hook skips `sync-docs-*` archives.
