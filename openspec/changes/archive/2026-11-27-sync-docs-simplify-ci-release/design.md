# Design

## Context

Built (`git log --oneline --grep '^simplify-ci-release:'`): 1.1 `make check` runs `api-breaking` (a stale committed spec fails the spec step, shown in a throwaway clone); 2.1 the cross-compiling build stage (e2e 41/41; both targets build for amd64 and arm64; the arm64 binary is aarch64, an amd64 build's x86-64); 3.1 `release.disable` templated on `GITHUB_ACTIONS`; 4.1 `ci.yml` and its follow-up, which publishes only for a pushed `v*` tag whose commit is on `master` (job `tag-on-master`), after an automated security review; 5.1 `CONTRIBUTING.md` (required checks, releases, the owner's tag ruleset and approval environment), `README.md`, `CLAUDE.md`; 6.1 lint, tests, `make check`, `make e2e` 41/41, strict validation.

## Decisions

### D1. Items

| # | Place | Change | ID |
| --- | --- | --- | --- |
| 1 | `09` "CI/CD" | the seven jobs plus `tag-on-master`; no database; publishing on tags on `master`; what runs only locally | TEST-005, TEST-006 |
| 2 | `09` TEST-006 row | events: every event; base `HEAD^1` for pushes to `master` and tags | TEST-006 |
| 3 | `09` TEST-018 row | `deploy/e2e.sh` runs locally (`make e2e`), not as a CI job | TEST-018 |
| 4 | `09` run log | one sentence | — |
| 5 | `06` goreleaser row | publishes from Actions on a tag; disabled locally | NFR-004 |
| 6 | `06` images | cross-compiling build stage; GHCR images on tags | NFR-004 |
| 7 | `06` licence item | the e2e licence check runs locally (Go on the host) | CON-004 |
| 8 | `02` NFR-001, CON-006 | TEST-006 events; tags publish | NFR-001, CON-006 |
| 9 | `08` phase 4 row and dated note | publishing on tags; checks moved; O1 to O5; the security follow-up | phase 4 |

## Owner decisions

None new.

## Open Questions

- None.
