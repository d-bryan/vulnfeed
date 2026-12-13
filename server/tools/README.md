# Tools

Every development tool is pinned in its own module file, `tools/<name>/go.mod`, and run with `go tool`:

| Tool | Module file | Run |
| --- | --- | --- |
| golangci-lint | `tools/golangci-lint/go.mod` | `go tool -modfile=tools/golangci-lint/go.mod golangci-lint run` (`make lint`) |
| gopls | `tools/gopls/go.mod` | `go tool -modfile=tools/gopls/go.mod gopls` (the `.claude/lsp-marketplace` plugin) |
| gitleaks | `tools/gitleaks/go.mod` | `make secret-scan`, the pre-commit hook |
| oasdiff | `tools/oasdiff/go.mod` | `make api-breaking` (TEST-006) |
| go-licenses | `tools/go-licenses/go.mod` | `make licences`, the image build |
| goreleaser | `tools/goreleaser/go.mod` | `make release-check`, `make release-snapshot` |
| sqlc | `tools/sqlc/go.mod` | `make sqlc`, `make sqlc-check` (`internal/source/*/sqlc.yaml`) |

The `-modfile` paths are relative to the working directory, and `go tool` needs a `go.mod` there, so run the commands above from `server/`. From the monorepo root (CI, hooks) use `go -C server tool -modfile=tools/<name>/go.mod <name>`. Do not add a `go.work`: Go rejects `-modfile` in workspace mode.

## Why not the main `go.mod`

A `tool` directive in the main `go.mod` puts the tool's dependencies in the same module graph as `vulnfeed`. Tested on 2026-11-27 (`uniform-tool-modules`):

- the tools do not build together: gopls v0.24.0 fails on the `golang.org/x/tools` that golangci-lint v2.15.0 requires, and gitleaks v8.30.1 fails on golangci-lint's `charmbracelet` libraries;
- each tool changes modules compiled into the `vulnfeed` binary: oasdiff alone raises `fsnotify`, `mapstructure` and `locafero` and drops `sourcegraph/conc`.

One module per tool keeps every tool on the graph its release was built with, and keeps the binary's dependencies to what `vulnfeed` needs.

## Adding or bumping a tool

```sh
mkdir -p tools/<name>      # new tool: module github.com/d-bryan/vulnfeed/server/tools/<name>, go 1.27, toolchain go1.27.4
go get -modfile=tools/<name>/go.mod -tool <module path>@<version>
go list -modfile=tools/<name>/go.mod -m <module path>     # prints the pinned version
```

Then run what the tool feeds (`make lint`, `make check`, `make secret-scan`, `make api-breaking`), and update the version wherever it is named (`CLAUDE.md`, the change that introduced it).
