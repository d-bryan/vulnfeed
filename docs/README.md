# docs

What is in this directory. Start with `architecture/`: the design was written before the code, and it is the one place that says what vulnfeed must do. Everything else records how each change was planned and checked.

| Path | Holds | Status |
| --- | --- | --- |
| [`architecture/`](architecture/README.md) | **Start here.** Problem statement, requirements (FR, NFR, BR, CON), quality attributes, domain model, architecture, roadmap, validation plan (TEST-001 to TEST-021) and open questions. [`adr/`](architecture/adr/) holds the eight architecture decisions; each one's Status line is authoritative. [`diagrams/`](architecture/diagrams/) holds the Mermaid sources. | Canonical; changes only with the owner |
| [`superpowers/specs/`](superpowers/specs/), [`superpowers/plans/`](superpowers/plans/) | One design spec and one implementation plan per change since 2026-12-04, both written before the code with the Superpowers skills. The spec lists the owner's decisions and the `architecture/` updates the change implies. | The current workflow |
| [`archive/openspec/`](archive/openspec/) | The earlier workflow, 2026-11-24 to 2026-12-04: the 14 capability specs as they stood when it was retired, and 59 archived changes, each with its proposal, design and tasks. | Read-only record |
| [`reviews/`](reviews/) | Dated reviews of the whole codebase, with the status of each finding at the end. | Dated snapshots |
| [`vulnerability-feed-unified-vulnerability-api-design-package.md`](vulnerability-feed-unified-vulnerability-api-design-package.md) | The design package as it was reviewed before the build. Where it disagrees with `architecture/`, `architecture/` wins. | Frozen |

`architecture/machine-readable/` is a JSON snapshot of that package from 2026-11-24. It lags the markdown and is kept as it was.

How the code was written, and by whom, is in the [README](../README.md#how-this-was-built).
