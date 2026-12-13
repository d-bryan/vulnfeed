# API specification

`openapi.yaml` (OpenAPI 3.1) and `openapi-3.0.yaml` (OpenAPI 3.0) are generated. Do not edit them by hand. They are the in-tree source of truth for the HTTP contract, and other components of this monorepo read them directly from here.

## Regenerate

From `server/`:

```sh
go run ./cmd/vulnfeed spec
```

CI fails on drift (`git diff --exit-code api/`), and `make api-breaking` blocks an unversioned breaking change in `openapi-3.0.yaml`.

This file is hand-written and sits beside the generated ones on purpose: a comment inside a generated YAML file would be overwritten by the generator and show up as drift.

## Who reads these files

| Consumer | What it reads | What it must do after a spec change |
|---|---|---|
| `sdk` | Both files, as its spec intake (replaces the old copy under `sdk/spec/upstream`) | Re-run intake, regenerate, and run the build, unit and contract tests and the docs check. A new operation also needs a scenario in every language target and examples where the SDK has them. |
| `web` | Nothing directly: it consumes the generated TypeScript SDK | After the SDK is regenerated, run typecheck, tests and build, and update screens that use changed fields. |
| `docs` | Both files, copied into `public/openapi` and rendered into `src/data/api.json` | Run `make -C docs sync` (and `make -C docs examples-check` for affected examples), then commit the output. `sync-check` stays red until that sync commit. |

The root [`CLAUDE.md`](../../CLAUDE.md), section "Changing an interface between components", holds the table of what else changes with a server change, and the root [`CONTRIBUTING.md`](../../CONTRIBUTING.md) says to make those changes in the same pull request. The monorepo's architecture decision records, written in a later phase of the migration, will hold the full rules.
