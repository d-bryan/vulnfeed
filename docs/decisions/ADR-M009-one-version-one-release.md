# ADR-M009: Every check on every run with the docs site last, and one version with one release, superseding ADR-M003 and ADR-M008

- Status: Accepted. The CI part is in force with this ADR. The release part takes effect with the pull request that adds `.github/workflows/release.yml`; until that file exists, releases follow ADR-M003 and ADR-M008.
- Date: 2026-12-15
- Supersedes: ADR-M008 (its CI part now, its release part when the release part of this ADR takes effect) and ADR-M003 (when the release part takes effect)
- Amends: ADR-M005 (the path table and the `changes` job are gone: every check runs on every change, and a breaking API change needs no label; the propagation matrix stands), ADR-M007 (when the site is built and deployed, and what its link check reads; the site still generates its data at build time and blocks nothing)
- Related: the SDK's [ADR-0028](../../sdk/docs/adr/0028-one-version-and-synthetic-integration-data.md) (the SDK's side of the one version, and the integration data), the design in `design/specs/2026-12-15-ci-and-release-revamp-design.md`

## Context

ADR-M008 cut the migration's CI to one run per `master` commit and a path filter for pull requests. What it left:

- A pull request ran only the checks that a path table mapped its files to, so it could pass while the repository did not. A full run on `master` on 2026-12-15 took 219 seconds, its slowest job 160. The filter saved little, and cost a script, its tests and a table in an ADR.
- Seven of the fifteen workflows, about 630 lines, existed to release. A server or web image needed a release pull request, a tag, a job that polled for CI, the build, and a second pull request to pin the new digest in `deploy/`.
- Four version numbers moved separately, so the release scripts spent most of their code on working out which tag belonged to what and whether it was the newest. That follows from one decision in ADR-M003, a version per component.
- The docs site was built from `master` once a day, so a change elsewhere that broke a page showed the next day, and GitHub stops a schedule after 60 days without activity.

## Options

**What a pull request checks.** (a) What its paths map to (ADR-M005, ADR-M008); (b) everything.

**Versions and releases.** (a) One version for the repository, one `vX.Y.Z` tag, packaged with free GoReleaser. A web-only fix also gives the server a new version. (b) A version per component, packaged by our own scripts. Four release paths stay, and free GoReleaser does not accept tags such as `server/v0.1.4`. (c) One version, packaged by extending `server/scripts/release-archives.sh`. The same flow as (a) with no new tool, and the packaging code is ours to maintain.

**When the docs site is built.** (a) Daily from `master` (ADR-M008); (b) after every other check, on every run, deployed from `master`.

## Decision

Everything on every pull request, one version with GoReleaser, and the docs site last (owner, 2026-12-15).

### CI

1. **One workflow, `ci.yml`, holds every check.** It runs on every pull request into `master`, every push to `master`, by hand, and when another workflow calls it. The component workflows are jobs of it. No job has a path condition. All jobs run in parallel, except `ci-ok` and then `docs`.
2. **The checks are `make` targets, scripts and pinned tools**, so a developer runs the same thing locally. The two integration jobs build the images they test: `integration-sdk` the server's serve and ingest images, `integration-web` the server's and the client's.
3. **`ci-ok` is the one required check.** It needs every job except `docs`, always runs, and passes only when each of them succeeded. A job that failed, was cancelled or was skipped fails it.
4. **Concurrency.** A new push to a pull request cancels its older run. Every other run is alone in its group, `ci-<run id>`, so runs on `master` and on tags are never cancelled.
5. **The token is read-only** (`contents: read`), and no check uses a secret (there is no personal access token), so pull requests from forks and from Dependabot run the same checks. One job declares more: `docs` grants `contents: write` to `docs.yml`, for its deploy job.
6. **The `breaking-api` label and the required `!` commit are gone**, with `scripts/contract-breaking.sh`. oasdiff still fails a breaking change without a major `info.version` increase (`make -C server api-breaking`).

### The docs site

1. **`docs.yml` is called last.** `docs` in `ci.yml` needs `ci-ok`, so the site is built only after everything else has been built, tested and integrated. The sync reads source files, not build outputs; the order matters because the earlier jobs prove that those files match the code they were generated from.
2. **It is built and checked on every pull request whose checks pass**, so a change elsewhere that breaks a page shows there.
3. **Each push to `master` that passes deploys it**, and so does a manual run of `docs.yml` from `master`. There is no schedule.
4. **On a tag, `ci.yml` skips `docs`.** Once the release part is in effect, the release workflow builds and deploys the site as its last stage, so the release's own docs deploy comes after its packages are out.
5. **It blocks nothing** (ADR-M007). It runs after the required check, so a docs failure is visible and stops only the site's deploy.
6. **Only the deploy job can write**, to push `gh-pages`. It has no checkout and runs no repository code. GitHub refuses a called workflow whose nested jobs ask for more than the caller grants, also when they are skipped, so a workflow that calls `ci.yml` or `docs.yml` must grant `contents: write` to that call.
7. **The sync reads the checkout, not a commit.** ADR-M007 has the link check read the commit the sync reads. The sync, its link check included, now reads the files on disk: a file counts when git tracks it, or when it is untracked and not ignored. A link to a path that is not in the checkout fails the docs build. In CI the checkout and the commit are the same.

### One version and one release

This section is the release part: it takes effect with the pull request that adds `release.yml`.

1. **The root file `VERSION` holds the version of everything**: server, SDKs, web client and charts. `make version VERSION=X.Y.Z` writes it and everything derived from it, and drafts the `CHANGELOG.md` section. `scripts/version-check.sh` fails CI when any of these disagree, and on a tag that is not `v` plus `VERSION`. The first version is 0.4.0.
2. **A release is one pull request and one command.** `make release`, on the owner's machine, checks that the checkout is a clean `master` equal to `origin/master` and that `ci-ok` passed on the commit, then pushes `vX.Y.Z` and `sdk/go/vX.Y.Z` together. Go resolves the module in `sdk/go/` from the second. No workflow creates a tag.
3. **The `v*` tag starts `release.yml`**, whose stages each need the one before: `ci.yml` on the tagged commit; the images, pushed to GHCR for `linux/amd64` and `linux/arm64` as `X.Y.Z`; the GitHub Release with every package, built by GoReleaser; the charts; the docs site.
4. **Images in git are named by tag, not digest.** This is an exception to "pin everything" for the three images this repository publishes, and only at the current `VERSION`: a digest does not exist until the image is built, which was the only reason for the second pull request. The released charts carry digests. Third-party images and the demo data image keep theirs.
5. **`make package` builds what a release packages, with nothing published**, and a job of `ci.yml`, `package`, runs it on every pull request, so a release cannot find a packaging error that a pull request could have found.
6. **The demo data image keeps its own version** and its manual job. A new one is needed only when the data schema changes or the data should be refreshed, and a version pull request checks that the server can read the pinned one.
7. **Only the jobs that publish get write access**, through the workflow's own token. No workflow needs a personal access token.
8. **A published version is never replaced, and a tag is never moved.** The next patch version fixes a bad release.

release-please, its configuration, the per-component release workflows and their scripts, and the per-component changelogs end with this part.

## Consequences

- A commit with a green `ci-ok` has passed every check that `ci-ok` covers, for the whole repository, whichever files it changes. A docs typo runs every job, which costs runner minutes and no waiting beyond the slowest job.
- A check that breaks on `master` for an outside reason, such as a registry that is down, blocks every pull request until it is fixed or re-run.
- A new job must be added to `ci-ok`'s `needs`. A test holds the two together (`sdk/tools/sdktool/repocheck/workflow_shape_test.go`).
- The job names changed. The ruleset of `master` requires `ci-ok` alone, so it needs no change.
- Deploys of the docs site queue in one concurrency group, `docs-pages`. GitHub runs one job of a group at a time, keeps one waiting, and cancels a waiting one when a newer one arrives. It takes them in the order in which each started to wait, which it does not guarantee, and never by commit. So when an older commit's checks finish after a newer commit's, the older site is deployed last, until the next deploy. Running `docs.yml` by hand from `master` puts the newest one back.
- A web-only fix gives every component a new version, and between the merge of a version pull request and the end of its release, the compose files and charts on `master` name images that do not exist yet. Both come with the release part.
- The Go SDK's version is public as soon as `make release` pushes its tag, before the release's own CI run, and Go's module proxy may keep it for good. The command requires a passing `ci-ok` on the same commit, so this matters only if publishing fails. This too comes with the release part.
