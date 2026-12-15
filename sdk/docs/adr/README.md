# Architecture Decision Records

Each ADR records one decision, the options considered, and the consequences. ADRs are not edited after acceptance. A changed decision gets a new ADR that supersedes the old one, and the old one's status changes to `Superseded by ADR-NNNN`.

| ADR | Decision | Status |
|---|---|---|
| [0001](0001-separate-repo-pinned-to-a-server-release.md) | Separate SDK repo, pinned to one server release | Superseded by ADR-0015 and ADR-0025 |
| [0002](0002-generate-from-a-converted-openapi-3-0-document.md) | Generate from an OpenAPI 3.0 document converted down from the 3.1 source | Accepted, amended by ADR-0016 |
| [0003](0003-converter-choice.md) | Converter: openapi-down-convert pinned, own converter as fallback | Superseded by ADR-0016 |
| [0004](0004-pinned-generator-in-a-container.md) | openapi-generator 7.25.0, run from its container image pinned by digest | Accepted |
| [0005](0005-commit-generated-output-with-drift-checks.md) | Commit generated output, and fail CI on drift | Accepted, amended by ADR-0016 |
| [0006](0006-language-targets.md) | Five SDK targets | Accepted |
| [0007](0007-customization-order-of-preference.md) | Customization order of preference | Accepted |
| [0008](0008-test-layers.md) | Two test layers: contract tests against Prism, integration tests against a fixture stack | Accepted, amended by ADR-0013, ADR-0017 and ADR-0021 |
| [0009](0009-documentation-outputs.md) | API reference docs in HTML and AsciiDoc only | Accepted |
| [0010](0010-no-publishing-versioning-and-changelog.md) | No package publishing; generated versioning, changelog and compatibility table | Superseded by ADR-0027 |
| [0011](0011-requirements-in-ears.md) | Write spec requirements in EARS | Superseded by ADR-0013 |
| [0012](0012-openspec-for-requirements-and-changes.md) | OpenSpec holds the requirements of record and drives each change | Superseded by ADR-0013 |
| [0013](0013-openspec-native-requirements.md) | OpenSpec native requirements, with the milestone plan written as changes | Superseded by ADR-0021 |
| [0014](0014-local-pin-mode-for-development.md) | Local pin mode for development, amending ADR-0015 | Accepted, amended by ADR-0022 and ADR-0025 |
| [0015](0015-server-is-vulnfeed-taken-as-published.md) | The server is `d-bryan/vulnfeed`, taken as published | Superseded by ADR-0025 |
| [0016](0016-generate-from-the-servers-openapi-3-0-document.md) | Generate from the server's published OpenAPI 3.0.3 document | Accepted |
| [0017](0017-sdk-built-ingest-snapshot-and-local-integration-tests.md) | Integration data from an SDK-built ingest snapshot, integration tests run locally | Superseded by ADR-0028 |
| [0018](0018-prism-from-npm-pinned-by-lockfile.md) | Prism from npm, pinned by a lockfile, amending ADR-0008 | Accepted, amended by ADR-0020 |
| [0019](0019-staging-branch-before-master.md) | Feature branches merge into `staging`; only `staging` is promoted to `master` | Superseded by ADR-0023 |
| [0020](0020-pnpm-instead-of-npm.md) | pnpm instead of npm: a root workspace for the generated TypeScript SDKs, standalone lockfiles elsewhere, amending ADR-0018 | Accepted, amended by ADR-0021 and ADR-0026 |
| [0021](0021-superpowers-workflow-with-plain-requirement-docs.md) | The superpowers workflow, with requirements as plain documents in `docs/requirements/` | Accepted, amended by ADR-0023 |
| [0022](0022-sqlite-data-directory-snapshots.md) | Integration snapshot as SQLite data directories, from the pinned ingest image or a server export, amending ADR-0014 and ADR-0017 | Superseded by ADR-0028 |
| [0023](0023-feature-branches-merge-into-master.md) | `feature/<name>` branches merge straight into `master`, superseding ADR-0019 and amending ADR-0021 | Accepted |
| [0024](0024-changelog-lists-requirement-changes.md) | The changelog lists requirement changes of the SDK-facing capabilities, amending ADR-0010 | Superseded by ADR-0027 |
| [0025](0025-monorepo-in-tree-spec-intake.md) | In-tree spec intake from `../server/api/` in the monorepo; CI accepts only the workspace source, superseding ADR-0001 and ADR-0015 and amending ADR-0014 | Accepted, amended by ADR-0028 |
| [0026](0026-monorepo-pnpm-workspace.md) | One pnpm workspace and lockfile at the monorepo root for the SDK tooling, both generated TypeScript SDKs, web and docs, amending ADR-0020 | Accepted |
| [0027](0027-release-please-owns-versions-changelog-and-tags.md) | release-please owns `VERSION`, `CHANGELOG.md` and the `sdk/v*` tags and releases; the SDK's API, requirement and tooling lines go into the release pull request, superseding ADR-0010 and ADR-0024 | Accepted, amended by ADR-M008 |
| [0028](0028-one-version-and-synthetic-integration-data.md) | Integration tests on data generated from this checkout, and (when its pull request lands) one version for the monorepo, superseding ADR-0017 and ADR-0022, and ADR-0027 at that point | Accepted |

New ADRs use the next number and the same headings: Context, Options (when there were real alternatives), Decision, Consequences.
