# ADR-M003: Slash-prefixed tags, release-please, legacy tags kept

- Status: Superseded by ADR-M009 (one version and one tag `vX.Y.Z` for the whole repository, and no release-please). Its tag names stay the tags of the releases before 0.4.0
- Date: 2026-12-14
- Supersedes, for the SDK: SDK ADR-0010's generated versioning and changelog, and SDK ADR-0024's changelog tooling (the SDK's own superseding ADR records the details)
- Amended by: ADR-M008 (each release starts from its tag push, after `release-gate.yml` sees `ci-ok` on the tagged commit; `release.yml` is gone; the bump pull request opens only for the newest release, and an image's `X.Y` tag moves only for the newest release of that minor)

## Context

Four components release on their own: the server (images `vulnfeed`, `vulnfeed-ingest`, `vulnfeed-data` and binary archives), the SDK (versions only; no package publishing), the web client (image `vulnfeed-client`) and the charts (`oci://ghcr.io/d-bryan/charts/{vulnfeed,vulnfeed-client}`). Before the monorepo (ADR-M001) each had its own repository, its own `vX.Y.Z` tags and its own release scripts. In one repository, `v0.1.4` could belong to any of them.

Go adds a constraint: the module proxy maps a module in a subdirectory to tags with that directory as a prefix, `server/vX.Y.Z` for the module at `server/`, `sdk/go/vX.Y.Z` for the module at `sdk/go/`. A tag such as `server-v0.1.4` cannot be resolved for the module.

## Options

**Tag form.** (a) `<component>/vX.Y.Z`, which Go understands; (b) release-please's default `<component>-vX.Y.Z`, which Go does not.

**Release tooling.** (a) release-please in manifest mode: one release pull request per component, versions and changelogs from Conventional Commits, tags created on merge; (b) each component keeps its own scripts, adapted to prefixed tags.

**Server archives.** (a) GoReleaser OSS with the prefix stripped; (b) GoReleaser Pro's `monorepo.tag_prefix`; (c) a script that builds the same archives.

**Chart version.** (a) release-please sets `version:` in both `Chart.yaml` files in the charts release pull request; (b) every pull request that changes a chart raises `version:` itself, and the charts are tagged when a new version reaches `master`.

## Decision

- **Tags are `<component>/vX.Y.Z`:** `server/v*`, `sdk/v*`, `web/v*`, `charts/v*`, plus `sdk/go/v*` on the same commit as each `sdk/v*` for the Go SDK module. release-please is configured with `"tag-separator": "/"` and `"include-v-in-tag": true`; the `deploy/` package has component `charts`, so its tags stay `charts/v*`.
- **release-please in manifest mode** (`release-please-config.json`, `.release-please-manifest.json`), one pull request per component (`separate-pull-requests`). The manifest was seeded with each component's last version: server `0.1.3`, SDK `0.1.4`, web `0.1.0`, charts `0.3.1`. `bootstrap-sha` bounds the commits release-please reads, so the imported history never reaches a changelog.
- **Release jobs** run from release-please's outputs, not from tag pushes (tags created with the workflow token do not start other workflows): `release-please.yml` calls `release.yml`, which runs the reusable release workflow of each component that publishes something (`release-server.yml`, `release-web.yml`, `release-charts.yml`), creates the `sdk/go/v*` tag (the SDK publishes no package), and, after a server or web image release, runs `scripts/bump-images.sh` to open the pin bump pull request. Every release ends with a docs sync commit, because the docs list the release tags. On the SDK's release pull request, `release-please.yml` also commits the regeneration that the new `VERSION` causes and posts the SDK's changelog lines as a comment (SDK ADR-0027).
- **Server archives are built by a script** (option (c)). A spike showed GoReleaser OSS rejects `server/v0.1.99` as a version and, outside snapshot mode, requires a tag named exactly like the stripped version on `HEAD`. Pro was not bought. The script keeps the archive layout: `tar.gz`, `zip` for Windows, `LICENSE`, `README.md`, `licences/`, `checksums.txt` with SHA-256, and the `<next patch>-snapshot` naming for snapshots.
- **release-please owns the chart version** (option (a)). Both `Chart.yaml` `version:` lines carry a `# x-release-please-version` marker and are listed as `generic` extra files of the `deploy` package; the `yaml` updater would also work but re-dumps the file and drops its quoting. `deploy/scripts/version-check.sh` checks that both charts share one version and that it equals the manifest's `deploy` version. `scripts/bump-images.sh` updates digests, `appVersion`, compose and Tilt defaults, not `version:`, and commits as `fix(charts): ...` so the next charts release pull request carries the bump. A server bump also updates `server/deploy/compose.published.yaml`, so the server package sets `"exclude-paths": ["server/deploy"]`: otherwise each bump would count as a server change, cut another server release and open another bump, without end. No published server artifact contains `server/deploy/`, so its changes alone never need a server release.
- **Legacy tags stay.** The server's `v0.1.0` to `v0.1.3` are kept as they were (they belong to the server's pre-monorepo module path and its published releases). The imported tags were renamed during the import: `sdk/v0.1.0` to `sdk/v0.1.4`, `web/v0.1.0`, `charts/v0.1.0` to `charts/v0.3.0`. Tooling that looks for the latest server release accepts both `server/v*` and the legacy `v*`; a legacy tag never counts as a monorepo release.
- **SDK changelog:** release-please writes `sdk/CHANGELOG.md`. The SDK-specific "Requirements" lines (SDK ADR-0024) move into the release pull request's description.

## Consequences

- Each component releases on its own schedule, and no two components' tags can collide.
- A release needs only a merge of the release pull request. Tag rulesets must cover `server/v*`, `sdk/v*`, `sdk/go/v*`, `web/v*` and `charts/v*` and let the release workflow's identity create them; the bump pull requests need a GitHub App token or a fine-grained token, because pull requests opened with the default workflow token do not start CI.
- Commits must stay Conventional Commits with a scope that maps to a path; merge commits are ignored by release-please.
- The first monorepo releases are `server/v0.1.4`, `sdk/v0.1.5`, `web/v0.1.1` and `charts/v0.3.2` for patch-level changes (`0.3.1` was set during the migration and never published); a `feat:` commit on a `0.x` version raises the minor version. A breaking change (`!`) on `0.x` raises the major version (to `1.0.0`), except for the SDK, whose package sets `"bump-minor-pre-major": true` (owner, 2026-12-14): there it raises the minor, as SDK ADR-0010's "minor before 1.0" rule had it.
- Releases follow the order in ADR-M005: a server or web release opens a bump pull request in `deploy/`; merging it leads to a charts release.
