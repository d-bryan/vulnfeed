# Tasks

No spec delta (`skip_specs: true`). Commit messages start with `uniform-tool-modules:`.

## 1. Move golangci-lint

- [x] 1.1 Record `go list -modfile=tools/go.mod -m all`, then `git mv tools/go.mod tools/go.sum tools/golangci-lint/`, change the module line (D1), and update every reference (D2): `Makefile`, `ci.yml`, `.githooks/pre-commit`, `.claude/hooks/go-fmt.sh`, `.claude/hooks/test/run.sh`. Verify: the module list matches the recording except the main module's path; `make lint` and `make hooks-test` pass; the pre-commit hook refuses an unformatted staged file (throwaway clone).

## 2. Documentation

- [x] 2.1 `tools/README.md` (D3) and `CLAUDE.md` (repository map, commands, "Pin everything"). Verify: `grep -rn 'tools/go.mod'` outside archives and dated docs returns nothing.

## 3. Final checks

- [x] 3.1 Lint, `go test ./...`, `make check`, `openspec validate --all --strict`; the LSP plugin starts gopls from `tools/gopls/go.mod` as before (`go tool -modfile=tools/gopls/go.mod gopls version`).

## Workflow follow-up

- Archive; the hook scaffolds `sync-docs-uniform-tool-modules`.
