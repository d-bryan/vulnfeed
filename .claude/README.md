# .claude

The Claude Code setup the agents worked under, committed so it can be read and reviewed. `settings.json` is project-scoped: it applies to anyone who opens this repository in Claude Code, and personal overrides go in the git-ignored `settings.local.json`. It also denies `git push`, `git tag`, `gh pr create` and `gh release`, so publishing stays with the owner.

| Hook | Runs | Enforces |
| --- | --- | --- |
| `hooks/session-start.sh` | at session start | exports the testcontainers variables and prints the branch and any locked worktrees |
| `hooks/protected-paths.sh` | before Write and Edit | no edits to the generated `api/` contract, the frozen design snapshot or `docs/architecture/machine-readable/` |
| `hooks/bash-guard.sh` | before Bash | no pruning, no touching the earlier project's compose project or volumes, no stopping or removing containers, pods or networks outside this repository's compose projects, no shell writes to protected paths |
| `hooks/port-check.sh` | before Bash | the publish port is free before `compose up` (8080, or 18080 for the full-ingest tests) |
| `hooks/go-fmt.sh` | after Write and Edit | Go files formatted by the pinned golangci-lint (gofumpt and goimports) |
| `hooks/pin-check.sh` | after Write and Edit | images pinned by digest (except this repository's own three, at the tag of the root `VERSION`), actions by commit SHA, no `latest`, in the Dockerfile, the compose files and the workflows |

`make hooks-test` runs `hooks/test/run.sh`: table tests that feed each hook a JSON input and check its exit code and message. They run in `make check`, so a hook change is tested like code. The guard catches accidents, not a determined bypass; its accepted limits are listed in `rules/hooks.md`.

`rules/` holds path-scoped instructions that load when a matching file is touched (deploy, CI, hooks, each upstream module). `provenance.md` traces each rule in `CLAUDE.md` to the decision behind it. `lsp-marketplace/` packages the pinned gopls as a local plugin.
