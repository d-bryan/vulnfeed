# ADR-M008: CI runs the full suite once per master commit, and each release starts from its tag, amending ADR-M003, ADR-M005 and ADR-M007

- Status: Superseded by ADR-M009 (the release part stays in force until `.github/workflows/release.yml` exists)
- Date: 2026-12-14
- Amends: ADR-M003 (release jobs start from the tag push, not from release-please's outputs; `release.yml` is gone; an image's `X.Y` tag moves only for the newest release of that minor), ADR-M005 (`contract.yml` and `branch-flow.yml` are gone, the path table loses its contract column and its docs column narrows, `ci-ok` is the one required check, the secret scan runs on every change), ADR-M007 (the site deploys on a daily schedule or by hand, not after each release-please run, and no master suite builds it), and the SDK's [ADR-0027](../../sdk/docs/adr/0027-release-please-owns-versions-changelog-and-tags.md) (`release-sdk.yml`, not `release.yml`, creates `sdk/go/vX.Y.Z`)

## Context

During the migration CI grew to 18 workflows and 66 jobs. One day of runs after cutover showed:

- A full run was 48 jobs, p50 351 s to `ci-ok`. `contract.yml` was the critical path of every full run, and it ran server, SDK and web work again: each SDK language was built three times.
- The full suite ran on the pull request and again on the push to `master`. One `master` commit got no CI at all, because a newer push cancelled its pending run.
- A release was five workflows deep and ran the suites again. The web 0.1.1 release took three attempts and 1 h 47 min.
- Defects: the path step ran `ci-paths.sh | tee` without `pipefail`, so CI failed open; the charts release pull request could never pass, because helm-docs' chart-version badge was not regenerated; `RELEASE_TOKEN` stayed in `.git/config` while generators ran; `sdk.yml`'s jobs had no timeouts; `docs.yml` installed whatever mise was newest; no Dockerfile was built before a release.

GitHub's merge queue would let the full suite run once per merge, but it is available only for repositories owned by an organization, and `d-bryan` is a user account.

## Decision

The owner's model (2026-12-14):

1. **Per-module releases.** The server, SDK, web client and charts each release on their own, from their own release-please tag (ADR-M003). The tag push starts that component's `release-<component>.yml`. `RELEASE_TOKEN`, a user token, creates the tags, so their pushes start workflows; a tag made with the workflow token would start none. A dispatch from `master` with the tag runs a release again.
2. **Image-only rebuilds.** `images.yml`, dispatched from `master` with an existing `server/vX.Y.Z` or `web/vX.Y.Z` tag, builds and pushes that release's images. It touches no archive, chart or GitHub Release. Only a tag whose commit has a passing `master` `ci-ok` can be rebuilt. `release-server.yml` and `release-web.yml` call the same workflow.
3. **Docs come last.** `docs-pages.yml` builds and deploys the site from `master` once a day (`17 5 * * *`) or by hand. No release and no master suite runs it or waits for it; `ci.yml` checks the site only when its own inputs change (`docs/`, the root pnpm files, the root `mise.toml`, `docs.yml`, `docs-pages.yml`).
4. **Pull requests check what they change.** `ci.yml` runs `repo-checks` on every pull request (the branch check, the toolchain and pin checks, every `scripts/*.test.sh`, shellcheck, actionlint over every workflow, and the gitleaks scan over the whole history), and the component workflows that `scripts/ci-paths.sh` maps the changed paths to. Each component workflow carries its integration checks: the server image built and `version` run in serve and ingest (`server.yml`'s `image`), web's nginx image test (`web.yml`'s `image`), and the SDK contract tests against Prism (`sdk.yml`'s `sdks`). There are no server integration tests in CI; `make test-integration` and `make e2e` stay local.
5. **The full suite once per master commit.** Each push to `master` runs every component (`ci-paths.sh --all`, docs excepted) in its own concurrency group, `ci-<sha>`, which is never cancelled. A pull request's group is `ci-<number>`, where a new push cancels the run it supersedes. No release runs a suite again.
6. **Releases are gated on master's `ci-ok`.** Every release workflow, and `images.yml`, starts with `release-gate.yml`: `scripts/release-gate.sh` checks the tag (format, on `master`, the manifest and the package or chart versions agree; a dispatch must run from `master`, which stops a release dispatched from a branch by mistake; it is read from the dispatched ref, so it does not stop a deliberate one, and the tag ruleset is what limits who can release), then `scripts/wait-ci-ok.sh` waits for the `ci-ok` check run of GitHub Actions on the tagged commit. `ci-ok` stays the one required check.

**The gate waits in a job rather than with `workflow_run`.** release-please runs on the same push as `ci.yml`, so its tag is usually pushed while that commit's CI is still running. A `workflow_run` trigger on `ci` would start for every completed CI run, pull requests included, and would have to find which release tags point at the run's commit; a dispatch to repeat a release would need a second path. A gate job that polls the check-runs API starts from the tag (or the dispatch), waits up to 45 minutes and needs only `checks: read`. The cost is a runner held while it waits, and a release whose CI took longer than that must be dispatched again once `ci-ok` has passed.

**The rebuild guard.** `release-gate.sh` reports whether the tag is the highest of its component on `master` (`latest`) and the highest of its `X.Y` (`latest_in_minor`). `images.yml` pushes `X.Y.Z` always, `X.Y` only when `latest_in_minor` is true, and never `latest`. It opens the pull request that pins the images in `deploy/` (`scripts/bump-images.sh`, then `scripts/open-bump-pr.sh`) only when `latest` is true, and its bump job runs `release-gate.sh` again first, against `master`'s tags at that moment: of two close releases, the older one's bump is skipped once the newer one is tagged. So rebuilding an older tag never moves `X.Y` or the `deploy/` pins back. The bump job skips `make -C deploy check`: the bump pull request's own `ci-ok` runs it.

**Deleted:** `contract.yml` (its spec drift and breaking checks are `server.yml`'s `checks` and `history`, its SDK regeneration and builds are `sdk.yml`'s `checks` and `sdks`, its web build is `web.yml`), `branch-flow.yml` (a step of `repo-checks`), `deploy-build.yml`, `deploy-test.yml` and `deploy-package.yml` (`deploy.yml`'s one job, `make tools check`), and `release.yml` (each component's release starts from its own tag). **Added:** `release-gate.yml`, `images.yml`, `release-sdk.yml`.

## Consequences

- A full run builds each SDK language once, and the slowest component, not a chain of workflows, sets the time to `ci-ok`.
- A pull request no longer proves the full suite passes: master does, once per merge. A merge that breaks a component outside the pull request's paths fails on `master`, and its release waits until a fix lands and passes.
- A label change starts no run. A breaking API change needs the `breaking-api` label: add it, then re-run the failed `server / history` job, which reads the labels live.
- The required checks are `ci-ok` alone; the ruleset's `branch-flow / branch-flow` entry must be removed when this lands (owner step).
- Tag pushes starting releases rests on `RELEASE_TOKEN` being a user token. If a tag push ever starts nothing, the release can be dispatched with the tag; the fallback is for `release-please.yml` to call the release workflows again. Replacing the token with a GitHub App token is a follow-up.
- `latest_in_minor` is decided when the gate runs, before the `ci-ok` wait and the build, and nothing checks it again before the push. If a newer patch of the same `X.Y` is tagged while an older one's images build, the older build can still push `X.Y` after the newer one. Dispatching `images.yml` with the newer tag puts `X.Y` back.
- A change elsewhere that breaks the docs build shows up in the next daily build and stops only the Pages deploy (as in ADR-M007).
- GitHub disables the `docs-pages.yml` schedule after 60 days without repository activity; re-enable it with `gh workflow enable docs-pages.yml -R d-bryan/vulnfeed`, or dispatch it by hand.
- Only tags released after this change can be rebuilt with `images.yml`: the gate needs a passing `master` `ci-ok` on the tag's commit. `web/v0.1.0` has no `ci-ok` check run, `web/v0.1.1`'s failed, and the older `v0.1.x` tags fail the format check.
