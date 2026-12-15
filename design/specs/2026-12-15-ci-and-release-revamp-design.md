# CI and release revamp: one version, one tag, one release

- Date: 2026-12-15
- Status: approved by the owner on 2026-12-15
- Components: `server/`, `sdk/`, `web/`, `deploy/`, `docs/`, root
- Replaces: ADR-M003 and ADR-M008 (new ADR-M009), SDK ADR-0027 and ADR-0017 (new SDK ADR-0028)

Each decision below is marked **Owner** (the owner asked for it or picked it) or **Call** (proposed here; approving this document accepts it).

## 1. Why

The owner asked to redo CI completely, remove release-please, and release images by the simplest process that works, without keeping anything because it already exists.

The checks are not the problem. The last full run on `master` took 219 seconds, and its slowest job 160. The release side is:

- 7 of the 15 workflows, about 630 lines, exist to release.
- A web or server image needs a release pull request, a tag, a job that polls for CI, the build, and a second pull request to pin the new digest in `deploy/`.
- Four version numbers move separately, so the release scripts spend most of their code working out which tag belongs to what and whether it is the newest.

Most of that follows from one decision, a version per component. This design changes that decision.

## 2. Goals, non-goals, anti-goals

**Goals (Owner)**

1. Lint, type check and unit test `sdk`, `server`, `web` and `deploy` on every pull request.
2. Integration tests from web to server and from each SDK to server.
3. Container images for the server and the web client, built from their Dockerfiles.
4. Charts for the server and the client, built from `deploy/`.
5. One GitHub Release with server, SDK, web and chart packages, SHA-256 checksums, `CHANGELOG.md` and release notes, in `tar.gz` and `zip`, in GoReleaser's style, without GoReleaser Pro.
6. release-please is gone.
7. The docs site is built last, after everything else has been built and integrated, and `make sync` stops causing trouble.

**Non-goals**

- Publishing to npm, PyPI or Maven Central.
- Image signing, SBOMs, Windows or macOS container images.
- Redesigning the docs site.
- Changing the server's API or its `info.version`, which stays the API's own version.

**Anti-goals.** The work has failed, even if it runs, when:

- a release needs more than one pull request and one command;
- a workflow needs a personal access token;
- a script has to work out which component a tag belongs to;
- a release can find a packaging or Dockerfile error that a pull request could have found.

## 3. Approaches

| | Approach | Trade-off |
|---|---|---|
| **A (picked by the owner)** | One version for the repository, one `vX.Y.Z` tag, free GoReleaser | Two workflows replace the whole release machinery. A web-only fix also gives the server a new version. |
| B | A version per component, packaged by our own scripts | Components release alone. Four release paths stay, and free GoReleaser cannot be used: it does not accept tags such as `server/v0.1.4`. |
| C | One version, packaged by extending `server/scripts/release-archives.sh` | Same flow as A with no new tool, but the packaging code is ours to maintain. |

## 4. The result

Four workflows instead of fifteen:

| Workflow | Starts on | Does |
|---|---|---|
| `ci.yml` | pull request, push to `master`, called by `release.yml`, by hand | every check, the integration tests, a trial packaging |
| `release.yml` | push of a `v*` tag | CI, images, GitHub Release, charts |
| `docs.yml` | called last by `ci.yml` and by `release.yml`, by hand | builds and checks the docs site; deploys it from `master` and after a release |
| `data-demo.yml` | by hand | the demo data image |

A release, from the owner's side:

```
make version VERSION=0.5.0      writes the version everywhere, drafts the changelog section
  edit CHANGELOG.md, open a pull request, merge it
make release                    checks, then pushes v0.5.0 and sdk/go/v0.5.0
```

## 5. CI (`ci.yml`)

**Every pull request runs everything (Call).** There is no path filter. With the slowest job under three minutes, the filter saves little and costs a script, its tests, and the risk that a pull request passes while the whole repository does not. `scripts/ci-paths.sh` and the `changes` job go.

All jobs run in parallel, except `ci-ok` and then `docs`, which come last. Each runs `make` targets, so a developer can run the same thing locally.

| Job | Checks |
|---|---|
| `repo` | secret scan over the whole history, pinned actions and images, one version per tool, one version per release (section 6), branch name, root script tests, shellcheck, actionlint, `goreleaser check` |
| `server` (lint, test, checks) | golangci-lint; unit tests with the race detector; generated spec and sqlc output are current, `go mod tidy`, breaking API changes need a major `info.version` |
| `sdk` (checks, five languages, docs) | as today: spec intake and generated code are current; build, type check, unit and contract tests per language; API references and version rules |
| `web` | type check, lint, unit tests, formatting, links, build |
| `deploy` | chart lint, rendered manifests against the Kubernetes schemas, chart unit tests, compose drift |
| `integration-sdk` | section 7 |
| `integration-web` | section 7, plus the existing nginx settings test; on a version pull request, the demo data check (section 8) |
| `package` | `make package`: everything a release packages, with nothing published (section 8) |
| `ci-ok` | fails if any job above failed, was cancelled or was skipped; the one required check, under its current name |
| `docs` | starts only after `ci-ok` passes; section 9 |

Details:

- The component workflows (`server.yml`, `sdk.yml`, `web.yml`, `deploy.yml`) become jobs of `ci.yml`.
- The image build jobs move into the two integration jobs, which build the images they test.
- A new push to a pull request cancels its older run. Runs on `master` and on tags are never cancelled.
- The token is `contents: read`. No CI job uses a secret, so pull requests from forks and Dependabot run the same checks.
- **Dropped (Call):** the `breaking-api` label and the required `!` commit (`scripts/contract-breaking.sh`). They fed release-please's version bump. oasdiff still fails a breaking change without a major `info.version`.

## 6. One version

**The root file `VERSION` is the version (Call).** It holds `X.Y.Z`. `make version VERSION=X.Y.Z` writes it and everything derived from it:

| Where | What |
|---|---|
| `sdk/VERSION`, then `generate`, `docs` and `compat` | the 20 or so generated SDK files that carry the version |
| `web/package.json` | `version` |
| `deploy/charts/*/Chart.yaml` | `version` and `appVersion`; the release-please markers go |
| `deploy/` and `server/deploy/` references to `vulnfeed`, `vulnfeed-ingest` and `vulnfeed-client` | the image tag: chart values, chart tests, README templates, both `compose.published.yaml` files |
| `CHANGELOG.md` | a new section, drafted from the commit subjects since the last release and grouped by type, for the owner to edit |

It leaves alone the demo data image reference and the local Tilt stack's `localhost/` tags. The server binary takes its version at build time, as now.

`scripts/version-check.sh` fails CI when any of these disagree, when `CHANGELOG.md` has no section for the version, and, on a tag, when the tag is not `v` plus `VERSION`.

**The first version is 0.4.0 (Call):** the charts are at 0.3.1, and `v0.1.0` to `v0.1.3` already exist as server tags. The change itself sets 0.4.0, and its changelog section is written by hand, because the history since `v0.1.3` includes the imported repositories.

**Images in git are named by tag, not digest (Call).** This is an exception to "pin everything" for the three images this repository publishes, and only at the current `VERSION`. A digest does not exist until the image is built, which is the only reason the second pull request exists. The released charts carry digests (section 8). Third-party images and the demo data image keep theirs. `render-check.sh` and `pin-check.sh` allow exactly this case and nothing wider.

**Two consequences in the SDK tooling:**

- *The lock file.* `spec/spec.lock` takes the server version from the newest server tag, and every SDK embeds it. With a shared tag, pushing `v0.4.0` would change what the intake writes, and the release's own CI would fail on drift. The intake must read the version from `VERSION` instead. The label is `v<VERSION>`, plus `+<short commit>` when the tag `v<VERSION>` exists and its spec differs. It is then the same before and after the tag is pushed. The lock also stops recording server image digests, which the integration tests no longer use. `make pin` for old releases is unchanged.
- *The version rules.* `bump-check` stays, because it catches an API change released as a patch. It compares with the newest `v*` tag from 0.4.0 on, and with `sdk/v0.1.4` until that tag exists. `changelog` and `release-pr` go.

## 7. Integration tests

**What exists.** All five SDKs have integration suites against a real server. They run only on the owner's machine, because they need a 7.5 GB local dataset. It is not in git, every rebuild of it differs, and it holds Palo Alto data that `server/DATA-SOURCES.md` says may not be redistributed. The web client has no test against a real server.

**The dataset (Call).** A small generator in `server/` writes a `storage.dir` from hand-written records, through each module's real load code:

- The `cve`, `cpe` and `oval` sources already accept replacement fetch steps (`WithFetchSteps`), and `msrc` accepts other base URLs (`WithBaseURLs`), so no feed is contacted and no production code changes.
- The records are invented, as the `msrctest` fixtures already are, so no feed's terms apply.
- The databases are built on each run and never committed, so they always match the current schema.
- It writes two directories, as today: a full one, and a partial one where OVAL was never loaded.
- It is a test tool. It is not part of the `vulnfeed` binary or of any image.

It must satisfy every scenario in `sdk/docs/requirements/sdk-scenarios.md`: for example one CVE present in two feeds, one CPE matched by four CVEs so that paging has two pages, a Debian package with definitions, and a KB with two successors.

**SDK to server.** `make -C sdk test-integration` builds the server image from this checkout, generates the dataset, starts `sdk/test/compose.yaml`, and runs the five suites and their examples. The suites keep reading every expected value from `expected.yaml`, which now describes the synthetic records and loses its snapshot hashes. The `fixtures` target, its snapshot code and the published-image path are removed.

**Web to server (new, Call).** `make -C web test-integration` builds the server and client images, starts the client's nginx in front of the server with the same dataset, and runs a separate vitest suite. It renders the real pages and sends their requests through nginx to the real server. It covers one success on each screen (sources, CVE lookup, batch, browse, advisories, CPE, OVAL, MSRC) and one "not found" answer. It also checks that nginx serves the built app and its assets.

This reuses the page tests' tools and adds no dependency. It proves the pages, the SDK client, the proxy and the server agree. It does not run the built bundle in a browser. Playwright would, at the cost of a new dependency and a browser download in CI; it can be added later on the same stack.

## 8. Release (`release.yml`)

A pushed `v*` tag starts five stages. Each needs the one before.

1. **`ci`** calls `ci.yml` on the tagged commit. The `repo` job also checks that the tag matches `VERSION` and that the commit is on `master`.
2. **`images`** builds and pushes to GHCR for `linux/amd64` and `linux/arm64`, tagged `X.Y.Z`:

   | Image | From |
   |---|---|
   | `vulnfeed` | `server/Dockerfile`, target `serve` |
   | `vulnfeed-ingest` | `server/Dockerfile`, target `ingest` |
   | `vulnfeed-client` | `web/Dockerfile` |

3. **`release`** runs GoReleaser, which creates the GitHub Release.
4. **`charts`** pushes both charts to `oci://ghcr.io/d-bryan/charts`.
5. **`docs`** builds and deploys the docs site (section 9), so the site never names a release that is not out yet.

**Assets of the GitHub Release:**

| Package | Files |
|---|---|
| Server | `vulnfeed_X.Y.Z_<os>_<arch>`: `tar.gz` for Linux and macOS, `zip` for Windows, each on amd64 and arm64, with the licence files |
| SDKs | `vulnfeed-sdk-<language>_X.Y.Z` in `tar.gz` and `zip`, one per language: the generated source, plus the wheel and sdist (Python), the jar (Java) or the built `dist/` (both TypeScript packages) |
| Web | `vulnfeed-client_X.Y.Z` in `tar.gz` and `zip`: the built site and the nginx template |
| Charts | `vulnfeed-X.Y.Z.tgz` and `vulnfeed-client-X.Y.Z.tgz`, the format Helm installs |
| Text | `checksums.txt` (SHA-256 of every file above), `CHANGELOG.md` (all releases), `release-notes.txt` (this release's section, also the release's description) |

Only the server has files per platform. The other packages are the same on every one.

**How it is built:**

- `.goreleaser.yaml` sits at the root. GoReleaser compiles the server and creates every archive. The SDK, web and chart files are built before it runs, into a git-ignored directory, because GoReleaser refuses a changed working tree.
- The charts are packaged from a copy, in which the three image references get the digests stage 2 pushed.
- `make package` runs the same steps as a GoReleaser snapshot, with nothing published and no digests. The `package` CI job and developers use it.
- GoReleaser is the one new tool. It is mature and widely used, and is pinned in the root `mise.toml`.
- Two tags point at a release commit (`v0.5.0` and `sdk/go/v0.5.0`), and free GoReleaser cannot ignore tags by prefix. The workflow therefore passes the current tag explicitly.
- The release notes come from `CHANGELOG.md`, so GoReleaser's own changelog is not used.
- `web/Dockerfile`'s build stage runs on the builder's own platform. Its output is static files, so emulating arm64 there only wastes time.

**`make release`** runs on the owner's machine. It refuses unless the checkout is a clean `master` equal to `origin/master`, `version-check` passes, the tag does not exist, and `ci-ok` passed on the commit. It then pushes `vX.Y.Z` and `sdk/go/vX.Y.Z` together. Go needs the second tag to resolve the module in `sdk/go/`. Pushing it here means no workflow creates tags, and the existing tag rules, which let only the owner create them, stay as they are. Agents never run it.

Two consequences for Go users:

- The Go SDK's version is public as soon as `make release` pushes its tag, before the release's own CI run, and Go's module proxy may keep it for good. The command requires a passing `ci-ok` on the same commit, so this matters only if publishing fails. The next patch version then supersedes it.
- `go install` of a server release by version stops working, because Go would need a `server/vX.Y.Z` tag. The README does not offer that route: the server is installed from the archives or the images. A third tag in `make release` would bring it back.

**Access.** Only the jobs that publish get write access (`packages` for images and charts, `contents` for the release), through the workflow's own token. `RELEASE_TOKEN` and the `release` environment go.

**When something fails:**

- In CI: no image, package or chart is published. Fix it and release the next patch version.
- In the docs stage: the release is already complete. Fix the site in a pull request.
- While publishing: re-run the failed jobs. Finished stages are not repeated, and GoReleaser replaces assets it had already uploaded.
- A bad release is never replaced. The next patch version fixes it. A tag is never moved.
- Between merging a version pull request and the release finishing, the compose files and charts on `master` name images that do not exist yet. Releases should follow the merge directly.

### The demo data image

**It stays a manual job with its own version (Owner).** A new one is needed only when the data schema changes or the data should be refreshed. Most releases keep the pinned image. The charts' comments change from "the same version as the server" to "the same data schema".

**It no longer needs a published release (Call).** Today `data-demo.yml` takes a release tag and exports with that release's published ingest image. After a schema change that would be a deadlock: the release needs new demo data, and the demo data needs the release. The job instead runs on `master`, builds the ingest image from that commit, and takes the version to publish as `vulnfeed-data:<version>-demo`.

**A version pull request checks the pair (Call).** The server refuses data whose schema version differs from its own, and the charts use the demo image by default. So while the tag `v<VERSION>` does not exist, which is the case on a version pull request, `integration-web` also starts the images it built with the pinned demo image and runs `server/examples/check-sources.sh` through the client. The check asks whether the server can read the data, not whether the data is fresh: `stale` and `never-loaded` pass, as they do in that script today, but the five items in the demo image must not be `never-loaded`. Ordinary pull requests skip it and its 1 GB download.

When the schema has changed, the owner runs `data-demo.yml` first and puts the new digest in the version pull request. The release is still one pull request and one command, plus that job.

## 9. The docs site runs last

**What was wrong with `make sync`.** The site's generated data used to be committed, and `make sync-check` failed CI when the copies differed from the repository. Any release tag or change to a file the site reads made them stale. That one check failed 6 of the last 8 failed CI runs (all on 2026-12-14), including the web and chart release pull requests, two Dependabot pull requests and `master` itself. ADR-M007 removed the committed copies and the check the same day, and the docs build has not failed since. Checked on 2026-12-15 at `cab38c55`: the sync, its 202 tests, the site build and the 11 site tests all pass.

**What is still wrong with it, fixed here (Call):**

- *It ignores uncommitted edits.* It reads every source from the last commit, not from the files on disk, and reports success. An edit to `server/deploy/config.yaml` followed by `make sync` leaves the old content in the site's data, with no message. The rule dates from when the output was committed. The sync now reads the checkout. In CI the two are the same.
- *Without `pnpm install` it stops with a Node stack trace.* It now says which command to run.
- *It expects one tag series per component.* It reads the one `vX.Y.Z` series instead.

It still fails when a page links to a file that no longer exists, which is a check worth having. The pages that describe CI and releases are updated with the third pull request.

**Order (Owner).** `docs` starts only after `ci-ok` has passed, so after every package has been built, tested and integrated:

```
repo, server, sdk, web, deploy, integration-sdk, integration-web, package
  -> ci-ok
       -> docs: sync, unit tests, build, site tests
            -> deploy, on master only
```

- The sync reads committed files: the API spec, the SDK metadata, the config and the schemas. It does not read build outputs. The order still matters, because the earlier jobs prove that those files match the code they were generated from.
- It runs on every pull request, so a change elsewhere that breaks a page shows there instead of the next day.
- Each push to `master` that passes deploys the site. The daily schedule goes, and with it the rule that GitHub stops it after 60 quiet days.
- On a tag, the copy of `docs` inside `ci.yml` is skipped, and the last stage of `release.yml` builds and deploys the site instead.

**It blocks nothing (Call).** Because it runs after `ci-ok`, the required check, a docs failure is visible but stops only the site's deploy. This keeps the owner's decision in ADR-M007, and keeps the docs from blocking releases again.

**Access.** Only the deploy job can write (`contents`, to push `gh-pages`), and it runs no repository code. GitHub refuses a called workflow that asks for more than its caller grants, so `release.yml` must grant that permission to the workflows it calls. Every other job narrows itself to read.

## 10. What is removed

- `release-please-config.json`, `.release-please-manifest.json`, and every mention in scripts, checks and current docs. History and old ADRs keep their wording.
- Workflows: `release-please`, `release-gate`, `images`, `release-server`, `release-sdk`, `release-web`, `release-charts`, `server`, `sdk`, `web`, `deploy`, `docs-pages`.
- Root scripts and their tests: `bump-images`, `open-bump-pr`, `release-gate`, `wait-ci-ok`, `sdk-go-tag`, `ci-paths`, `contract-breaking`.
- Component release code: `server/scripts/release-archives.sh`, `deploy/scripts/release.sh`, `deploy/scripts/version-check.sh`, `web/scripts/release-check.sh`, sdktool's `changelog` and `release-pr`, and the `release-<component>` make targets.
- `sdk/CHANGELOG.md` and `web/CHANGELOG.md` stop growing and point to the root `CHANGELOG.md`.

Checks that tie workflows to make targets (the SDK's CI parity test and workflow lint, `deploy/scripts/parity-check.sh`) are adjusted to the new `ci.yml`, not dropped.

## 11. What each component must update

Following the propagation matrix (ADR-M005):

| Component | Change |
|---|---|
| `server` | dataset generator, `data-demo.yml`'s ingest build, compose image tags, Makefile release targets |
| `sdk` | lock and version tooling, integration stack, requirements files (`changelog`, `release-versioning`, `ci-pipeline`, `integration-testing`, `spec-intake`, `spec-pinning`), ADR-0028 |
| `web` | integration suite, Dockerfile build platform |
| `deploy` | chart versions and image references, the two pin checks, compose files, chart READMEs |
| `docs` | the sync reads the checkout and one `v*` tag series, with a clear message when dependencies are missing; pages on CI and releases |
| root | ADR-M009 (supersedes M003 and M008, amends M005 and M007), `CLAUDE.md`, `CONTRIBUTING.md`, `Makefile`, `.github/act` events |

## 12. Order of work

Three pull requests, each leaving `master` working:

1. **Integration tests:** the dataset, the SDK suites on it, the web suite, as jobs in today's CI.
2. **CI:** one `ci.yml`, the docs site last, and the two `make sync` fixes.
3. **Version and release:** `VERSION`, GoReleaser, `release.yml`, then release-please and everything in section 10 removed.

The first task of the third is a local GoReleaser snapshot that proves the archives without binaries (SDKs, web) work in the free version. The documentation says so; nothing here has been run yet. If it does not hold, those archives are created by `make package` and attached as extra files, and the result is the same.

**Owner steps after the third merges:**

1. Close the open release pull requests (#25 server, #28 charts) and delete their branches.
2. Run `make release` for 0.4.0.
3. Once it succeeds, delete the `release` environment and revoke the token behind `RELEASE_TOKEN`.

Branch protection and the tag rules need no change.

## 13. Done when

- A pull request runs every check in section 5 in under 10 minutes, and breaking one SDK call, one proxy rule or one chart value fails it.
- `make package` on a clean checkout produces every file in section 8's table, and `checksums.txt` verifies.
- `v0.4.0` is released with two commands and one pull request, its images run on amd64 and arm64, and its charts install from GHCR with digests.
- An uncommitted change to a file the site reads shows up after `make -C docs sync`.
- `docs` starts after `ci-ok` on a pull request, and the site names 0.4.0 once that release is complete.
- `rg release-please` finds only history, old ADRs, and ADR-M009 and SDK ADR-0028 explaining the removal.

## 14. Left to the builder

- Where the generator lives in `server/` and its form, within the module boundary rules.
- The exact job split in `ci.yml`, if the time goal is better met another way.
- The layout inside the SDK and web archives, beyond what section 8 lists.
- How `make version` finds the files it rewrites, as long as `version-check` covers the same set.
