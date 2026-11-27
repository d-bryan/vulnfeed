# Design

## Context

What was built (`git log --oneline --grep '^add-staging-branch-flow:'`):

| Commit | Task | What |
| --- | --- | --- |
| `4f3d058` | 1.1 | oasdiff v1.41.0 in `tools/oasdiff/go.mod` |
| `4b19a52` | 1.2 | `make api-breaking BASE=<ref>`: `oasdiff breaking --fail-on MISSING-VERSION-BUMP`; checked: no change against `HEAD`; a copy without `/healthz` fails unbumped and passes at 0.2.0; a base without the file passes |
| `d9b2aad` | 2.1 | `ci.yml`: push to `staging`/`master`, pull requests into `staging`, `workflow_dispatch`, a concurrency group; jobs `breaking-change` (skipped on pushes to `master`) and `secret-scan` (full history); OpenSpec 2.2.0 |
| `7311ec6`, `e8b708b` | 3.1, 3.2 | `.githooks/pre-commit` and `make git-hooks`; checked in a throwaway clone and on this repository's own commits |
| `331abcd` | 4.1 | `CONTRIBUTING.md` |
| `2ffa674` | 4.2 | `CLAUDE.md`, `openspec/config.yaml` |
| `77fc857` | 5.1 | lint, tests, `make check`, strict validation |

One design point carried into the docs: an intended break is marked by `info.version`'s major increase, and below 1.0.0 oasdiff counts the minor as the major (`add-staging-branch-flow` D3), laxer than the project's own rule until 1.0.0.

TEST-006's row says its first run "may flag" the `maxLength: 255` that `harden-serve-http` added. Comparisons start from the first pushed `master`, which already holds it, so it cannot be flagged.

## Goals / Non-Goals

**Goals:** the docs describe the branch flow, the CI triggers and jobs, TEST-006 as built, and where TEST-007 and TEST-020 now run.

**Non-Goals:** dated history (kept, as in earlier follow-ups); the SDK repository.

## Decisions

### D1. Items

| # | Place | Change | ID |
| --- | --- | --- | --- |
| 1 | `02` CON-006 | `master` is protected and receives only `staging` by pull request; branches start from `staging`; CI triggers on pull requests into `staging` and pushes to `staging` and `master` (changed 2026-11-27) | CON-006 |
| 2 | `02` NFR-001 measure | the breaking-change check runs on every pull request into `staging` and every push to `staging`, and a breaking change needs a major `info.version` increase (TEST-006); TEST-020 runs in the SDK repository | NFR-001, TEST-006, TEST-020 |
| 3 | `09` opening sentence | CI gates protect the contract on every pull request into `staging` and before every promotion to `master` | — |
| 4 | `09` run log, last sentence | this change's run; TEST-005 and TEST-006 first run in this repository's CI with the first push, TEST-007 and TEST-020 in the SDK repository | TEST-005 to 007, TEST-020 |
| 5 | `09` TEST-006 row | method: oasdiff v1.41.0 against the target branch; status implemented, with the local checks; the `maxLength` note corrected | TEST-006 |
| 6 | `09` TEST-007, TEST-020 rows | moved to the SDK repository (owner, 2026-11-27) | TEST-007, TEST-020 |
| 7 | `09` "CI/CD" | triggers and jobs as built; how `make check` differs from CI | — |
| 8 | `06` secret-scan bullet | CI's `secret-scan` job runs it with the full history | — |
| 9 | `08` phase 4 row | the SDK-build change and TEST-020 to the SDK repository; the first push brings the first run of TEST-005 and TEST-006 | phase 4 |
| 10 | `08` new dated note | what was built; owner decisions O1 to O4; the SDK move; gate unchanged | phase 4 |
| 11 | `docs/architecture/README.md` status | which CI checks run here and which in the SDK repository | — |
| 12 | `README.md` (`docs/architecture/`) "CON-006 default branch" in the ADR-coverage note | no change: still a non-architectural constraint | CON-006 |

## Risks / Trade-offs

- [The SDK repository does not exist yet] → The rows say where the tests go, not that they run; their status stays not-run.

## Owner decisions

None new. The SDK move is the owner's statement of 2026-11-27; O1 to O4 were taken in `add-staging-branch-flow`.

## Open Questions

- No Q- ID is touched.
- None new.
