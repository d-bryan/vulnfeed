# Monorepo decisions

Decisions that span components. Each ADR records one decision, the options considered and the consequences. ADRs are not edited after acceptance: a changed decision gets a new ADR that supersedes the old one, and the old one's status changes to `Superseded by ADR-Mnnn`. Component decisions stay in each component (for example `sdk/docs/adr/`).

Each file starts with a `# ADR-Mnnn: Title` line (the docs site takes the page title from it). Do not link to a heading with an `#anchor` from an ADR, neither in another ADR (`[x](ADR-M005-propagation-matrix.md#decision)`) nor in the same one (`[x](#decision)`): the docs site renders the ADRs through a loader, its links validator cannot see their heading ids, and the docs build fails on every such link. Link the whole page and name the section in the text.

| ADR | Decision | Status |
|---|---|---|
| [M001](ADR-M001-monorepo.md) | One monorepo for the five vulnfeed repositories, full history imported | Accepted |
| [M002](ADR-M002-no-bazel.md) | No Bazel; mise monorepo tasks and each language's own tools | Accepted |
| [M003](ADR-M003-tags-and-releases.md) | Slash-prefixed tags, release-please, legacy tags kept | Accepted |
| [M004](ADR-M004-no-go-workspace.md) | No committed Go workspace | Accepted |
| [M005](ADR-M005-propagation-matrix.md) | The propagation matrix and the contract workflow | Accepted |
| [M006](ADR-M006-root-makefile.md) | A root Makefile that delegates to the component Makefiles, beside the mise tasks (amends M002) | Accepted |
