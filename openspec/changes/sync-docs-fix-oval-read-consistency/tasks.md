# Tasks

Every task is one commit, and each message starts with `sync-docs-fix-oval-read-consistency:`. Only the files named below are edited. The frozen package snapshot, `machine-readable/` and the review report stay untouched. The owner waived the review stop between this planning and the edits for this run (`CLAUDE.md`, Workflow). Documentation only: no test is written, so each task's check is the one named below. Each edit inserts or appends; a sentence is rewritten only where the design names it as now wrong.

## 1. `06-ARCHITECTURE.md` (design D1 to D4)

- [x] 1.1 The `internal/source/oval` component row, the `listOvalByCve` bullet, the two "Every OVAL operation" sub-bullets and the OVAL cache bullet (design D1, D2). Verify:
  - the row keeps its column count: compare its unescaped `|` count with `git show master:docs/architecture/06-ARCHITECTURE.md` through a small Python script that reads stdin;
  - the `guard-empty-loads` D7 clause and the drift sentence are unchanged in `git diff`;
  - the field names written (`affectedPackages`, `references`, `cves`, `bugzillas`, `affectedResolutions`, `components`, `affectedCpes`) appear in `internal/source/oval/dto.go`.
- [x] 1.2 "Narrow reads", the `oval` paragraph: "three places", the package-pages snapshot, the CVE lookup bullet and the write paragraph (design D3). Verify:
  - `grep -n 'itself in two places' docs/architecture/06-ARCHITECTURE.md` finds nothing;
  - `cveDefinitions`, `deleteOrphanComponents` and `snapshot` exist in `internal/source/oval`, and every test named exists (`grep -rn 'func <name>(' internal cmd`);
  - the upstream lines cited (`db/rdb.go:254-258`, gorm `callbacks/delete.go:44-75`) match the module cache.
- [x] 1.3 "Serve's connection bounds" (Bound) and "Consistency" (design D4). Verify:
  - `grep -n "serve's reads open no transaction" docs/architecture/06-ARCHITECTURE.md` finds nothing, and "oval 8 (each against 12)" is still there;
  - the warning quoted matches `lists.go`;
  - the MSRC sentences and the two panic sub-bullets are unchanged in `git diff`, and the "Empty loads" bullet is untouched.

## 2. `02` and `04` (design D5, D6)

- [x] 2.1 `02-REQUIREMENTS.md`, "Concurrent ingest and serve": the rewritten OVAL reader sentence and the added sentence after the SUSE one. Verify that `git diff` touches only line 65 and that every test named exists.
- [x] 2.2 `04-DOMAIN-MODEL.md`: the `ingest oval` failure cell and the `OvalDefinition` row. Verify that each row keeps its column count (stdin script against `git show master:`) and that `git diff` touches only lines 46 and 72.

## 3. ADRs (design D7, D8)

- [x] 3.1 ADR-001: the package-pages amendment, the "OVAL CVE lookup" bullet, the dated write note, the risks and the validation line. Verify:
  - the Status line, the Decision and the earlier notes are unchanged in `git diff`;
  - the new note sits after the "Commit check" bullet and before the MSRC bullet;
  - every test named exists.
- [ ] 3.2 ADR-005: the Status line, the OVAL Advisories and Packages amendments, "six kinds of read" with its sixth sub-bullet, and the validation bullet. Verify:
  - the Status line ends with "; OVAL reads amended 2026-11-27, `fix-oval-read-consistency` O1)" and keeps every earlier entry;
  - `grep -n 'five kinds' docs/architecture/adr/ADR-005-cursor-pagination.md` finds nothing, and "Option 3's SQL is used in two places" is unchanged;
  - every test named exists.

## 4. `09` and `08` (design D9)

- [ ] 4.1 `09-VALIDATION-PLAN.md`: the header sentence, the TEST-011 case and the TEST-012 addition. Verify:
  - every test name written exists on `master` (`grep -rn 'func <name>(' internal cmd`);
  - the TEST-011 and TEST-012 rows keep their column counts;
  - the header's new sentence sits after the `harden-deployment-config` sentence and before the CI-typed one.
- [ ] 4.2 `08-IMPLEMENTATION-ROADMAP.md`: "Update 2026-11-27, `fix-oval-read-consistency`" after the `harden-deployment-config` note. Verify that `git diff` shows only added lines and that the closing estimates paragraph stays last.

## 5. `CLAUDE.md` and `openspec/config.yaml` (design D10, D11)

- [ ] 5.1 `CLAUDE.md`: the `internal/source/oval/` repo-map row, the `oval` invariants and the reliances and bump checklist. Verify:
  - the row keeps two columns (stdin script against `git show master:CLAUDE.md`);
  - `grep -n 'in two places' CLAUDE.md` finds nothing for `oval`, and `TestHTTPPathsMatchUpstream` is still in the checklist;
  - every test named exists;
  - `make hooks-test` passes.
- [ ] 5.2 `openspec/config.yaml`: the `oval` sentence of the first invariant. Verify:
  - the file still parses (`python3 -c 'import yaml,sys; yaml.safe_load(sys.stdin)'` reading it on stdin, or `openspec validate sync-docs-fix-oval-read-consistency --strict`);
  - `git diff` touches only that sentence's lines.

## 6. Final checks

- [ ] 6.1 Each verified by the command exiting 0:
  - `make check`;
  - `openspec validate sync-docs-fix-oval-read-consistency --strict`.

  Also verify that `git diff --stat master...HEAD` lists only the files named above and this change's directory, and that `git diff master...HEAD -- docs/vulnerability-feed-unified-vulnerability-api-design-package.md docs/architecture/machine-readable docs/reviews` is empty.

## Workflow follow-up

- Archive with `openspec archive sync-docs-fix-oval-read-consistency --yes`, then `openspec validate --specs --strict`. The archive hook skips `sync-docs-*` archives.
- The owner merges `sync-docs-fix-oval-read-consistency` into `master`.
