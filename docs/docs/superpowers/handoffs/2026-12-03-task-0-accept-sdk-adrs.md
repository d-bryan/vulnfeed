# Task 0 handoff: accept SDK ADR-0014 to 0020

Run this in a **Claude session started in `~/dev/claude/lab/vf/vulnfeed-sdk`**, not in `vulnfeed-docs`, because
the docs repo's guard hook blocks edits to the source repos. Paste everything under "Prompt" into that session.

Why: the vulnfeed-docs site lists SDK ADR-0015, 0016 and 0019 as key decisions. All seven of ADR-0014 to 0020
still say `Proposed`, though the code already implements them. The owner approved marking them `Accepted`
(2026-12-03).

---

## Prompt

Mark SDK ADR-0014 to 0020 as Accepted. This is a status-line-only documentation change; it changes no code
or behaviour. Follow this repo's `CLAUDE.md` (OpenSpec, ADR-0013, and the branch flow, ADR-0019).

**Scope: exactly 14 lines in 8 files.**

1. Change the `- Status:` line in each ADR below, and nothing else in its body. Accepted ADR bodies are never
   edited, so only the status line changes.

   | File | From | To |
   |---|---|---|
   | `docs/adr/0014-local-pin-mode-for-development.md` | `- Status: Proposed` | `- Status: Accepted` |
   | `docs/adr/0015-server-is-vulnfeed-taken-as-published.md` | `- Status: Proposed` | `- Status: Accepted` |
   | `docs/adr/0016-generate-from-the-servers-openapi-3-0-document.md` | `- Status: Proposed` | `- Status: Accepted` |
   | `docs/adr/0017-sdk-built-ingest-snapshot-and-local-integration-tests.md` | `- Status: Proposed` | `- Status: Accepted` |
   | `docs/adr/0018-prism-from-npm-pinned-by-lockfile.md` | `- Status: Proposed` | `- Status: Accepted, amended by ADR-0020` (matches its README row and the repo's way of recording amendments, as in ADR-0002) |
   | `docs/adr/0019-staging-branch-before-master.md` | `- Status: Proposed` | `- Status: Accepted` |
   | `docs/adr/0020-pnpm-instead-of-npm.md` | `- Status: Proposed` | `- Status: Accepted` |

2. In `docs/adr/README.md`, change the status column of rows 0014 to 0020 (lines 20 to 26) the same way:
   - `Proposed` becomes `Accepted`;
   - row 0018 becomes `Accepted, amended by ADR-0020`.

**Do not touch these.** They record history and must keep saying "Proposed":
- `docs/history/DECISIONS_NEEDED.md`
- `docs/superpowers/specs/2026-11-30-retarget-to-vulnfeed-design.md`
- `docs/superpowers/plans/2026-11-30-retarget-to-vulnfeed.md`
- `openspec/config.yaml`
- anything under `openspec/changes/archive/`

**Process:**
1. Make a worktree on a new branch from `origin/staging`.
2. Start a small OpenSpec change with `/opsx:propose accept-adrs-0014-0020`. Its rationale: all seven ADRs
   describe behaviour already implemented and released (`SERVER_TAG` pin, generation from the server's
   OpenAPI 3.0.3 document, the SDK-built ingest snapshot, Prism and pnpm, and the staging-to-master flow
   enforced by CI job `branch-flow`). The status lines only catch up with that. No requirements change.
3. Apply the edits above.
4. Verify:
   ```bash
   grep -h '^- Status:' docs/adr/00{14,15,16,17,18,19,20}-*.md   # 7 lines, all starting "- Status: Accepted"
   grep -c 'Proposed' docs/adr/README.md                         # 0
   git diff --stat                                               # only the 8 files above
   ```
   Then run the repo's usual checks for a docs-only change, as `CLAUDE.md` and CI define them.
5. `/opsx:verify`, commit with a conventional message, push the branch, and open a PR against `staging`.
   Archive the change inside the PR once CI is green, as `CLAUDE.md` describes.
6. **Stop there.** The owner approves and merges into `staging`, promotes `staging` to `master`, then
   fast-forwards `staging`.

---

## After promotion (back in vulnfeed-docs)

When `origin/master` of `vulnfeed-sdk` has the change, tell the vulnfeed-docs session. Task 11 of
`docs/superpowers/plans/2026-12-03-vulnfeed-docs-site.md` re-syncs the reference docs and checks that no SDK ADR
still shows a `Proposed` badge. To check it yourself first:

```bash
git -C ~/dev/claude/lab/vf/vulnfeed-sdk fetch origin master
git -C ~/dev/claude/lab/vf/vulnfeed-sdk show origin/master:docs/adr/README.md | grep -c Proposed   # 0
```
