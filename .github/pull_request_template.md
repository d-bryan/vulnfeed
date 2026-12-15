## What and why

<!-- One or two lines: what changes, and why. Name the component(s): server, sdk, web, deploy, docs. -->

## Checks

- [ ] The checks of every component this touches, and of those downstream of it, pass: `mise run check`, or the component's own (the table in [CONTRIBUTING.md](../CONTRIBUTING.md#checks)).
- [ ] Commits are Conventional Commits with a scope; moves (`git mv`) and content changes are separate commits.
- [ ] The branch is `feature/<name>` and merges with a merge commit.
- [ ] An API change (route, DTO, parameter, error shape) also regenerates the spec and the SDKs, in this pull request; a breaking one raises `info.version` (`make -C server api-breaking`).
- [ ] README, CONTRIBUTING and generated docs match the change (for the charts: `make -C deploy docs`).
- [ ] A change to the charts, `deploy/values/dev/` or the Tiltfile: `make -C deploy e2e` passes.
- [ ] A change to a workflow or a Makefile: it runs under act where it can (`make -C deploy ci`, `make -C web ci`), and `actionlint` is clean.
- [ ] No hand edit of the version, a chart `version:` or `appVersion`, or the tag of the three published images: `make version VERSION=X.Y.Z` writes them, in a version pull request ([CONTRIBUTING.md](../CONTRIBUTING.md#releases)).
