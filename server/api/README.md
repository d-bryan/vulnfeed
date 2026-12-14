# API specification

`openapi.yaml` (OpenAPI 3.1) and `openapi-3.0.yaml` (OpenAPI 3.0) are generated. Do not edit them by hand. They are the in-tree source of truth for the HTTP contract, and other components of this monorepo copy or read them from here, in the same tree.

## Regenerate

From `server/`:

```sh
go run ./cmd/vulnfeed spec
```

Drift (`git diff --exit-code api/`) fails `make -C server check`, and `make -C server api-breaking` blocks an unversioned breaking change in `openapi-3.0.yaml`. CI enforces both from Phase 4, when the root workflows land.

This file is hand-written and sits beside the generated ones on purpose: a comment inside a generated YAML file would be overwritten by the generator and show up as drift.

## Who reads these files

| Consumer | What it reads | What it must do after a spec change |
|---|---|---|
| `sdk` | Both files. Its spec intake copies them from here into `sdk/spec/upstream/` and records their hashes in `sdk/spec/spec.lock`; `make spec` and the generator then read those copies. Only the download from a server release is gone. | Re-run intake, regenerate, and run the build, unit and contract tests and the docs check. A new operation also needs a scenario in every language target and examples where the SDK has them. |
| `web` | Nothing directly: it consumes the generated TypeScript SDK | After the SDK is regenerated, run typecheck, tests and build, and update screens that use changed fields. |
| `docs` | Both files, copied into `public/openapi`; `openapi.yaml` also feeds `src/data/api.json` | Nothing to commit: the site reads both files when it is built (DEV-56). Run `make -C docs examples-check` for affected examples. `src/data/api.json` is built from `openapi.yaml` together with the SDK's derived spec, and the docs build refuses while the server's and the SDK's operations differ, so a mismatch shows up in the next docs deploy, not in this pull request. |

The root [`CLAUDE.md`](../../CLAUDE.md), section "Changing an interface between components", holds the table of what else changes with a server change, and the root [`CONTRIBUTING.md`](../../CONTRIBUTING.md) says to make those changes in the same pull request. The full propagation matrix will live in `docs/decisions/ADR-M005-propagation-matrix.md`, written in Phase 4 of the migration.
