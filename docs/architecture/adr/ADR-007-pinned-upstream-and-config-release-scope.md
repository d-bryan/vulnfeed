# ADR-007: Pinned upstream versions; release scope in config

- Status: Proposed
- Date: 2026-11-24
- Requirement IDs: CON-003, CON-005, NFR-001, BR-003
- Supersedes: none

## Context

All three dictionaries are pre-1.0 [explicit, from code]. Release support varies [explicit, checked 2026-11-24]:
- Ubuntu 26.04: not in goval's version switch.
- SLES 16: published under a name goval doesn't build.
- RHEL 10: no OVAL file published.

windows-vuln-feed has no tags.

## Decision drivers

- Upstream bumps must be safe.
- Adding a release should need no code change.

## Options considered

1. Pin versions in `go.mod`; a weekly automated bump PR; the release matrix in config.
2. Track upstream `master`.
3. Hardcode the release lists.

## Decision and rationale

Option 1:
- **Pins:** go-cve-dictionary v0.16.2, go-cpe-dictionary v0.10.0, goval-dictionary v0.15.3, and windows-vuln-feed at a specific commit.
- **Bump PRs:** must pass the golden tests, the spec diff and the SDK compile gate.
- **Releases:** listed in config.

## Consequences

- Positive: reproducible builds; supporting a new release is config plus, at most, a version bump.
- Negative: weekly PR noise.
- New risks: if upstream winds down, pins go stale (Q-005).

## Validation and reversal trigger

- The first bump PR passes CI without manual fixes.
- Revisit if upstream is archived; the fallback is reading `vuls-data-raw-*` directly.
