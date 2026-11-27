# Tasks

Doc edits only (design D3). Commit messages start with `sync-docs-add-readme-and-license:`. Each task's check: the edited text matches the code or the commit it cites, and `openspec validate --all --strict` still passes.

## 1. 06-ARCHITECTURE.md

- [x] 1.1 Items 1, 3 and 4: the layout-table row for `README.md` and `LICENSE`; the "Licences" item of "Local deployment"; the e2e count (41, 40 without a non-loopback address) and the sixth run record. Verify against `Dockerfile`, `.dockerignore` and `deploy/e2e.sh` (`grep -c 'check "'` is 41).
- [x] 1.2 Items 5 and 6: the "Licences are bundled" bullet, and the four "carried into `review-security-pass`" places with D2 wording. Verify: `grep -n review-security-pass docs/architecture/06-ARCHITECTURE.md` returns only text that says it was withdrawn.

## 2. 02-REQUIREMENTS.md, 09-VALIDATION-PLAN.md, ADR-001

- [x] 2.1 Item 7 (CON-004 note), items 9 and 10 (TEST-017 status, AL2 security note), item 11 (ADR-001 risks). Verify: no living text in these files names a withdrawn change as planned work.

## 3. 08-IMPLEMENTATION-ROADMAP.md

- [x] 3.1 Items 8.1 and 8.2 (phase 4 row and bullet) and 8.3 (the dated note, before the closing estimates paragraph). Verify: the row and bullet name `add-secret-scan`, and the note lists every withdrawn item from design D3.

## 4. CLAUDE.md

- [ ] 4.1 Item 12. Verify: every path named exists.

## 5. Final checks

- [ ] 5.1 `grep -rn -E 'harden-e2e-checks|review-security-pass' docs/architecture` shows only dated notes and text that says they were withdrawn; `make check` and `openspec validate --all --strict` pass.

## Workflow follow-up

- Archive this change; the hook skips `sync-docs-*` archives.
