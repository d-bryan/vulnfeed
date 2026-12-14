# ADR-0027: release-please owns the version, the changelog and the release tags

- Status: Accepted, amended by monorepo [ADR-M008](../../../docs/decisions/ADR-M008-ci-and-release-model.md): the `sdk/go/vX.Y.Z` tag now comes from `release-sdk.yml`, started by the `sdk/v*` tag push; the root `release.yml` named below is gone
- Date: 2026-12-14
- Supersedes: ADR-0010 (the SDK's own versioning, changelog and release steps; its other decisions are restated below), ADR-0024 (the requirement lines move from `CHANGELOG.md` to the release pull request)
- Related: monorepo [ADR-M003](../../../docs/decisions/ADR-M003-tags-and-releases.md) (tags and release-please for every component), ADR-0017, ADR-0025

## Context

The SDK now releases from the monorepo `d-bryan/vulnfeed`, where every component releases with release-please in manifest mode (monorepo decision D1, ADR-M003). The root `release-please-config.json` gives the `sdk` package release type `simple` with `"version-file": "VERSION"`, and `.release-please-manifest.json` starts it at `0.1.4`. From the Conventional Commits that touched `sdk/` since the latest `sdk/v*` release, release-please keeps one release pull request open that sets `VERSION` and prepends an entry to `sdk/CHANGELOG.md`; merging it creates the tag `sdk/vX.Y.Z` and its GitHub Release. The root `release.yml` adds `sdk/go/vX.Y.Z` on the same commit for the Go module.

The SDK's own release tooling (ADR-0010, ADR-0024) does the same jobs:

- `make release-prep VERSION=x.y.z` wrote `VERSION`, renamed `## Unreleased` in `CHANGELOG.md` to the release heading and regenerated the SDKs, docs and compatibility table.
- `make changelog` (`sdktool changelog-tooling`) wrote the Requirements and Tooling lines into `CHANGELOG.md`, and `make spec-intake` an API changes block under `## Unreleased`.
- Workflow `release` and `make release-notes` created the GitHub Release of a tag the owner pushed, with its changelog section as the notes.
- `make bump-check` checked that `VERSION` grew as much as the changes since the latest tag require.

Two writers of `VERSION` and `CHANGELOG.md` cannot agree. release-please inserts its entry before the first heading that starts with a version (release-please 17.12.0, `updaters/changelog.js`), so an `## Unreleased` section would stay above every new release; its pull request rewrites `CHANGELOG.md` and `VERSION` on every update. And `VERSION` feeds generated output: each SDK's package version, its `SDK_VERSION` constant and user agent, and the README compatibility table. A release pull request that changes only `VERSION` and `CHANGELOG.md` fails `make generate-check` and `make release-files`.

## Options

1. **release-please writes `CHANGELOG.md`; the SDK's own lines go into the release pull request.** The commit log becomes the changelog. The lines release-please cannot know (API changes between the specs, requirement changes of the SDK-facing capabilities, tool and image changes) are printed by `make changelog` and posted on the release pull request. This is the default of the monorepo plan (MR-ROOT-041).
2. **release-please writes `CHANGELOG.md`, and the SDK tooling adds its blocks to release-please's entry.** One file with two writers: release-please rebuilds its pull request branch from `master` whenever `master` moves, so the blocks would be lost and re-added on every update, and a hand-written step would decide where in release-please's entry they go.
3. **Keep the SDK's release tooling with `sdk/v*` tags, and leave the SDK out of release-please.** The monorepo would have two release mechanisms, and the SDK's releases would not follow ADR-M003.

## Decision

Option 1.

- **release-please owns** `VERSION`, `CHANGELOG.md`, the tag `sdk/vX.Y.Z` and its GitHub Release. The root `release.yml` creates `sdk/go/vX.Y.Z` on the same commit through the GitHub API. The SDK has no release workflow of its own, and no CI step creates a tag or a release (`sdktool workflow-lint`). Merging the release pull request is the release; the owner merges it. Entries up to `0.1.4` keep their `## x.y.z - <date>` headings; release-please writes its own heading form above them.
- **`make changelog`** (`sdktool changelog`) prints, and writes to no file, what changed since the latest `sdk/v*` tag that the commit messages do not show: an `### API changes (server <now>, from <then>)` block from `oasdiff changelog` between the 3.1 spec at the tag and now (only when the spec changed), the `### Requirements` lines of ADR-0024 (unchanged rules: capabilities `sdk-generation`, `sdk-customization`, `sdk-scenarios` and `api-docs`; `<capability>: "<title>" added`, `changed` or `removed`) and the `### Tooling` lines (unchanged rules), then a line reminding the owner to run `make test-integration` locally before merging (ADR-0017). `make spec-intake` and `make pin` no longer write `CHANGELOG.md`; they still write the breaking change report to `build/breaking.txt`.
- **The release pull request** gets two things from a job of the root `release-please.yml` that runs whenever release-please opens or updates the SDK's pull request: `make release-pr` regenerates every SDK, the docs and the compatibility table from the `VERSION` release-please set (it refuses every lock but a clean workspace intake, as `release-prep` did), and the job commits the result to the pull request's branch; then `make -s changelog` is posted as the pull request's comment, edited in place on later updates. A comment rather than the description, because release-please rewrites the description on every update.
- **Still holds from ADR-0010:** nothing is published to a package registry; one version in `VERSION` covers all five SDKs and their package metadata; the compatibility table in `README.md` is generated by `make compat`; nobody writes changelog text by hand (release-please writes it from reviewed commit messages, and `make changelog` from reviewed files).
- **The version rules of ADR-0010 become a minimum.** release-please takes the bump from the commit types (`fix:` a patch, `feat:` a minor, a breaking change a major). `make bump-check` still runs on every branch, the release pull request included, and fails when that bump is smaller than the contract change since the latest tag requires (a breaking change: major, minor before 1.0; any other spec change: minor). Its message names the fix: a commit with the footer `Release-As: <version>`.
- **Retired:** `make release-prep`, `make release-notes`, `sdktool changelog-tooling`, `sdktool release-prep`, `sdktool release-notes` and workflow `release`. `make release-files` checks the compatibility table and `bump-check`, and no longer `CHANGELOG.md`.

## Consequences

- `CHANGELOG.md` and the GitHub Release list commits. The SDK-specific lines live in the release pull request's comment, which the release links to through its pull request.
- SDK work that should produce a release uses `feat(sdk):` or `fix(sdk):` commits (or a breaking marker); `build`, `ci`, `docs`, `chore`, `refactor` and `test` commits do not trigger one. A regenerated SDK committed as `chore:` after a contract change trips `bump-check` on the release pull request.
- The release pull request carries a commit made by CI. For CI to run on that commit, the job must push with a token that starts workflows (a GitHub App token or a fine-grained token, an owner step shared with the post-release bump pull requests of ADR-M003); with the default workflow token the pull request's checks stay on the commit before it.
- The `## Unreleased` section that the retired tooling left in `CHANGELOG.md` must go once, before the first release pull request; `make changelog` prints the same lines since `sdk/v0.1.4`.
- The release pull request comes from release-please's branch `release-please--branches--master--components--sdk`, which the branch flow rule of ADR-0023 (only `feature/<name>` and `dependabot/...` into `master`) does not name; the monorepo's root branch flow check has to accept it.
- Capabilities `changelog` and `release-versioning` change with this ADR; SPEC-005 sections 4.2 to 4.5 describe the tooling. ADR-0010 and ADR-0024 read `Superseded by ADR-0027`.
