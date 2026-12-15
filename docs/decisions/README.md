# Monorepo decisions

Decisions that span components. Each ADR records one decision, the options considered and the consequences. ADRs are not edited after acceptance: a changed decision gets a new ADR that supersedes the old one, and the old one's status changes to `Superseded by ADR-Mnnn`. Component decisions stay in each component (for example `sdk/docs/adr/`).

Each file is named `ADR-Mnnn-<slug>.md` and starts with a `# ADR-Mnnn: Title` line, followed by its Status and Date lines.

| ADR | Decision | Status |
|---|---|---|
| [M001](ADR-M001-monorepo.md) | One monorepo for the five vulnfeed repositories, full history imported | Accepted |
| [M002](ADR-M002-no-bazel.md) | No Bazel; mise monorepo tasks and each language's own tools | Accepted |
| [M003](ADR-M003-tags-and-releases.md) | Slash-prefixed tags, release-please, legacy tags kept | Accepted, amended by M008 |
| [M004](ADR-M004-no-go-workspace.md) | No committed Go workspace | Accepted |
| [M005](ADR-M005-propagation-matrix.md) | The propagation matrix and the contract workflow | Accepted, amended by M008 and M009 |
| [M006](ADR-M006-root-makefile.md) | A root Makefile that delegates to the component Makefiles, beside the mise tasks (amends M002) | Accepted |
| [M007](ADR-M007-docs-decoupled.md) | The docs site generates its data at build time and blocks no other component or release (amends M003, M005, M006) | Accepted, amended by M008 and M009 |
| [M008](ADR-M008-ci-and-release-model.md) | The full suite once per master commit, pull requests check what they change, each release starts from its tag after master's `ci-ok`, docs daily (amends M003, M005, M007) | Superseded by M009; its release part stays in force until `release.yml` exists |
| [M009](ADR-M009-one-version-one-release.md) | Every check on every run with the docs site last; one version, one tag and one release (supersedes M003 and M008, amends M005 and M007) | Accepted; its release part takes effect with `release.yml` |
