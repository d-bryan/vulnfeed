# Proposal

## Why

Without publishing, a reader still needs to know which SDK version matches which server release, what changed, and that the version number tells the truth about breaking changes. This change makes all three generated and checked (ADR-0010). Milestone M6, the last.

## What Changes

- Add `make bump-check`, enforcing the version rules against the latest tag.
- Add `make changelog` for tooling changes, and `make release-prep VERSION=x.y.z` to prepare a release commit. Release preparation refuses a local pin (ADR-0014), so every release is built from a GitHub release of `d-bryan/vulnfeed`, and prints a reminder to run the local integration suite, which CI does not run (ADR-0017).
- Add `make compat`, generating the README compatibility table.
- Add the CI `release-files` job and the related drift checks to `make check`.

Out of scope: publishing packages and creating tags. The owner tags the release commit by hand.

## Capabilities

### New Capabilities
- `release-versioning`: the rules that tie the version number to the size of a change.
- `changelog`: generated changelog entries and release preparation.
- `compatibility-table`: the generated table mapping SDK versions to server releases and runtimes.

### Modified Capabilities

None.

## Impact

New: `sdktool bump-check`, `sdktool changelog-tooling`, `sdktool compat`, `make bump-check`, `make changelog`, `make release-prep`, `make compat`. Design references: SPEC-005 sections 4.3 and 4.4; ADR-0010; ADR-0014.
