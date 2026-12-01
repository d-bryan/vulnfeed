# Tasks

## 1. No ignored file is tracked

- [ ] 1.1 Add `TestNoIgnoredFileIsTracked` to `tools/sdktool/repocheck/gitignore_test.go` (scenarios "Committed bytecode", "Clean index"): `git ls-files -ci --exclude-standard` prints nothing, else the test names each file; verify it fails naming both `.pyc` files with `cd tools/sdktool && go test -run TestNoIgnoredFile ./repocheck`
- [ ] 1.2 Remove the two `.pyc` files from git (`git rm --cached`) and the duplicate fixture lines from `.gitignore`; verify with the same command passing and `git check-ignore` still matching `test/fixtures/fixtures.dump`

## 2. Documents describe the current state

- [ ] 2.1 Update CLAUDE.md "Working with OpenSpec" and the OpenSpec-files rule; verify with `grep -n -E 'nine planned|already exist|commands' CLAUDE.md` printing nothing about planned changes or `/opsx` command files
- [ ] 2.2 Update `docs/PROJECT_STRUCTURE.md` (tree, generated-paths table); verify with `grep -n -E 'commands/opsx|nine planned' docs/PROJECT_STRUCTURE.md` printing nothing and `grep -n agents/skills docs/PROJECT_STRUCTURE.md` printing the new lines
- [ ] 2.3 Update `docs/specs/README.md` ("Milestone changes", "Follow-up changes" with every change archived since M6 and this one); verify every directory under `openspec/changes/archive/` dated 2026-12-01 is named in it
- [ ] 2.4 Update README ("Status", "In CI" pointing at SPEC-005 section 4.5, the diagram's `make docs`) and `DEPENDENCIES.md` (pinned tools ticked, review date); verify with `grep -n -E 'Status: planned|fill in .* at M1' README.md DEPENDENCIES.md` printing nothing

## 3. Integration checks

- [ ] 3.1 `openspec validate fix-drift-review-medium-docs --strict` and `openspec validate --all --strict` pass
- [ ] 3.2 `make check` passes, and `git status --porcelain` shows no change after it

## Workflow follow-up

- Run `/opsx:verify fix-drift-review-medium-docs`, then archive the change on this branch.
- The owner approves before the branch is merged into `staging`.
