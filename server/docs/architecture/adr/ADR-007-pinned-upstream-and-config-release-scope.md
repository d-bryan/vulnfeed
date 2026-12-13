# ADR-007: Pinned upstream versions; release scope in config

- Status: Accepted (owner, `add-oval-module` O5, 2026-11-26). `add-oval-module` builds the release scope in configuration; the weekly bump PRs stay phase 4.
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
  - *Note, 2026-11-25 (owner, `add-msrc-module` O1):* the windows-vuln-feed pin is a code pin, the pseudo-version `v0.0.0-20261125090156-eaf98924d2a7` in `go.mod`. Code and data share one repository, and upstream commits new data to `main` every day. MSRC data therefore comes from `sources.msrc.ref` (default `main`). Each run resolves the ref once to a commit, and `/v1/sources` records that commit as `upstreamVersion`. Setting the ref to a commit SHA pins the data; that is also the rollback.
- **Bump PRs:** must pass the golden tests, the spec diff and the SDK compile gate.
- **Releases:** listed in config.
  - *Note, 2026-11-27 (owner, `harden-ingest-fetch` O4 a, D9):* configuration refuses one value, Amazon Linux `1`, at load (exit 2), because goval reads its mirror list over plain HTTP and then the mirrors that list names, so an on-path attacker could choose the advisory data. Releases stay configuration, and adding one still needs no code change; the refusal is a trust-boundary rule, as the release format already is. The decision is unchanged.

## Consequences

- Positive: reproducible builds; supporting a new release is config plus, at most, a version bump.
- Negative: weekly PR noise.
- New risks: if upstream winds down, pins go stale (Q-005). The windows-vuln-feed code pin can stay old while its data stays fresh. The two `model` packages it supplies have not changed since 2023-01-12 (`d496fd7d1c19`), and `TestMsrcFieldCoverage` fails at the next bump if they gain or lose a field (`add-msrc-module` D10).

## Validation and reversal trigger

- The first bump PR passes CI without manual fixes.
- Revisit if upstream is archived; the fallback is reading `vuls-data-raw-*` directly.
