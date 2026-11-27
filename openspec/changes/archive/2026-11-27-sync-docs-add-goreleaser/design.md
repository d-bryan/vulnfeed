# Design

## Context

Built (`git log --oneline --grep '^add-goreleaser:'`): 1.1 failing tests; 1.2 `version.go` and `buildinfo.ModuleVersionIn` (the built binary printed a `+dirty` pseudo-version, the revision and four upstreams, confirming Go's VCS stamping); 2.1 goreleaser pinned (its module's `go` line is 1.27.4, goreleaser's minimum); 2.2 `.goreleaser.yml` and the targets: `release-check` passed after `release: disable: true` (recorded in the archived design D2), `release-snapshot` wrote four `tar.gz`, two `zip` and `checksums.txt` in 21 s, all checksums OK, each archive with the binary, `LICENSE`, `README.md` and 134 licence files; 3.1 README, `CLAUDE.md`, `tools/README.md`; 4.1 lint, tests, `make check`, strict validation.

## Decisions

### D1. Items

| # | Place | Change | ID |
| --- | --- | --- | --- |
| 1 | `06` `cmd/vulnfeed` row | `serve`, `ingest`, `spec`, `version` | NFR-004, NFR-007 |
| 2 | `06` layout table | row for `.goreleaser.yml` / `dist/` | NFR-004 |
| 3 | `04` commands table | `version` row | NFR-007 |
| 4 | `08` dated note | what was built; O4; `release: disable`; no gate moves | phase 4 |
| 5 | `09` run log | one sentence | — |
| 6 | phase 0 mentions of three commands | no change (history) | — |

## Owner decisions

None new (O4 was taken in `add-goreleaser`).

## Open Questions

- None.
