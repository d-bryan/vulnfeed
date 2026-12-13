# Cross-component specs and plans

This folder holds the design specs and implementation plans for work that
crosses components: any change that follows a row of the propagation matrix
(`docs/decisions/` from Phase 4; until then the peer-dependency rules in the
migration plan), such as an API change in `server/` that reaches `sdk/`,
`web/` and `docs/`.

| Kind | Folder | File name |
|---|---|---|
| Design spec | `design/specs/` | `YYYY-MM-DD-<topic>-design.md` |
| Implementation plan | `design/plans/` | `YYYY-MM-DD-<topic>.md` |

Every spec here lists each component it touches and the propagation rows it
follows, so a reviewer can check that the same pull request updates them all.

Work inside one component keeps using that component's own folder, exactly as
before the monorepo:

- `server/docs/superpowers/{specs,plans}/`
- `sdk/docs/superpowers/{specs,plans}/`
- `web/docs/superpowers/{specs,plans}/`
- `deploy/docs/superpowers/{specs,plans}/`
- `docs/docs/superpowers/{specs,plans,handoffs}/`

Specs and plans are plain markdown: no workflow tool is needed to read or
continue them. OpenSpec is not used; its past records are read-only history in
`server/docs/archive/openspec/` and `sdk/docs/history/openspec/`.

Monorepo-wide decisions are ADRs in `docs/decisions/`; component decisions stay
in each component's ADR folder (`sdk/docs/adr/`, `server/docs/architecture/`).
