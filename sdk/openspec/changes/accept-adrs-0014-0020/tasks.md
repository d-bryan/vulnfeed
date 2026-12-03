# Tasks

## 1. Status lines

- [x] 1.1 Change the `- Status:` line of ADR-0014, 0015, 0016, 0017, 0019 and 0020 from `Proposed` to `Accepted`, and of ADR-0018 to `Accepted, amended by ADR-0020`; verify with `grep -h '^- Status:' docs/adr/00{14,15,16,17,18,19,20}-*.md` printing seven lines, all starting `- Status: Accepted`
- [x] 1.2 Change the status column of rows 0014 to 0020 in `docs/adr/README.md` the same way; verify with `grep -c 'Proposed' docs/adr/README.md` printing `0`

## 2. Checks

- [x] 2.1 `git diff --stat` names only the eight files listed in the proposal, 14 lines changed, and `git diff` shows no line changed other than a status line or status column
- [x] 2.2 `make openspec-check` and `make sdktool-check` pass (the CI jobs a docs-only change can affect)

## Workflow follow-up

- Run `/opsx:verify accept-adrs-0014-0020`, commit, push, and open a pull request against `staging`.
- Once CI is green, archive the change on this branch, adding its row to "Follow-up changes" in `docs/specs/README.md`.
- The owner approves before the branch is merged into `staging`, then promotes `staging` to `master` and fast-forwards `staging`.
