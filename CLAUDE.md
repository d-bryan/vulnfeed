# CLAUDE.md

vulnfeed is one repository with five components. The server serves CVE, CPE, OVAL and MSRC data through one versioned API; the other components are generated from that API, call it, deploy it or document it. Each component has its own `CLAUDE.md` with its commands and rules: read it before changing anything in that directory. This file holds only what applies everywhere.

## Component map

| Directory | What it is | Language and tools | Its rules |
|---|---|---|---|
| `server/` | The API server and ingester; owns the OpenAPI contract (`server/api/`) | Go, sqlc | `server/CLAUDE.md`, `.claude/rules/` (path-scoped to `server/`) |
| `sdk/` | Five SDKs generated from the contract (Go, Java, Python, two TypeScript) | openapi-generator, Go `sdktool`, Maven, uv, pnpm | `sdk/CLAUDE.md` |
| `web/` | React demo client and its nginx image | TypeScript, Vite, pnpm | `web/CLAUDE.md` |
| `deploy/` | Helm charts, kind, Tilt and the full-stack compose files | Helm, shell, Tilt | `deploy/CLAUDE.md` |
| `docs/` | The documentation site, partly synced from the other components | Astro, Starlight, pnpm | `docs/CLAUDE.md` |

Root files belong to no component: `mise.toml` (shared tool pins and monorepo tasks), `.claude/` (hooks, rules, skills), `.githooks/`, `.gitattributes`, `.gitignore`, `.gitleaksignore`, `scripts/`, `design/`. GitHub reads workflows only from the root `.github/`: `ci.yml` runs every component's checks on every pull request and every push to `master`, with no path filter, `ci-ok` is the one required check, and the docs site is built last (ADR-M009). `release.yml` starts on a pushed `vX.Y.Z` tag, and `data-demo.yml` is run by hand.

## Commands

- `mise install` at the root installs every pinned tool; each component's `mise.toml` adds its own.
- `mise run check` runs every component's check; `mise run //server:check` (or `mise run :check` inside a component) runs one. Each task calls the component's Makefile, which stays the source of truth: `make -C server check` does the same.
- The root `Makefile` delegates without mise (ADR-M006): `make <target>-<component>` runs `make -C <component> <target>` (`charts` = deploy); `make check`, `build`, `test`, `lint` cover every component with that target; there is no `release-<component>`: the repository has one release.
- One version for everything, the root file `VERSION` (ADR-M009). `make version VERSION=X.Y.Z` writes it everywhere it is derived (the SDKs, web, both charts, the image tags) and drafts the `CHANGELOG.md` section from the commit subjects since the last release; `make version-check` fails when anything disagrees; `make package` builds every archive, chart and checksum of a release into `dist/` with nothing published. `make release` is the owner's alone: it pushes `vX.Y.Z` and `sdk/go/vX.Y.Z`, and the tag starts `.github/workflows/release.yml`. Agents never run it. The steps and what to do when a release fails are in `CONTRIBUTING.md`.
- `mise run toolchain-check` fails when a tool is pinned to two versions anywhere (`scripts/toolchain-check.sh`).
- `mise run git-hooks` enables the pre-commit rules in `.githooks/` (staged secret scan, Go format per module, `server/go.mod` tidy).
- Hook tests: `bash .claude/hooks/test/run.sh` (also `make -C server hooks-test`).

Go tools run from their own module file: `go tool -modfile=tools/<name>/go.mod <name>` inside `server/`, or `go -C server tool -modfile=tools/<name>/go.mod <name>` from the root. `-modfile` needs a `go.mod` in the working directory, so it never works from the root itself. There is no committed `go.work`: Go rejects `-modfile` in workspace mode (a personal, git-ignored `go.work` is allowed).

## Rules for every component

- **Pin everything.** GitHub Actions by commit SHA, container images by `@sha256:` digest, tools at exact versions in `mise.toml` or their own `go.mod`. Never `latest`, never a `-latest` runner. The one exception is the three images this repository publishes, exactly `ghcr.io/d-bryan/vulnfeed`, `vulnfeed-ingest` and `vulnfeed-client`: with the tag equal to the root `VERSION` they need no digest in the repository, because a digest exists only once the release builds the image, and the released charts carry digests. `vulnfeed-data` stays pinned by digest, with its own version. The pin-check hook and each component's pin checks enforce it.
- **No remote writes by agents.** No `git push`, `git tag`, `gh pr create` or `gh release` (denied in `.claude/settings.json`). The owner pushes, tags and releases.
- **Branch flow.** Start every branch from `master` as `feature/<name>` and open its pull request into `master`; merge with a merge commit, never a squash or rebase. Only `feature/<name>` and `dependabot/...` branches merge into `master`.
- **Commit format.** Conventional Commits with a scope and the task ID in parentheses: `fix(sdk): handle empty pages (SDK-13)`. `make version` drafts the changelog section from these subjects.
- **Generated files are never hand-edited.** Regenerate them with their generator and commit the output in its own commit: `server/api/*.yaml` (`make -C server spec`), sqlc output, the SDKs under `sdk/` (`make -C sdk generate`), and the chart READMEs (`make -C deploy docs`). Each has a drift check that fails CI. The docs site's data (`make -C docs sync`, `make -C docs erd`) is the exception: the site's build generates it and it is not committed (DEV-56).
- **ADRs are superseded, not edited.** When a decision changes, write a new ADR that supersedes the old one and set the old one's status to superseded. Monorepo-wide ADRs go in `docs/decisions/`; component ADRs stay in the component (`sdk/docs/adr/`, `server/docs/architecture/`).
- **Container engine.** Podman, rootless; commands and compose files must work with Podman as well as Docker. Never prune, reset or remove resources that are not this repository's (the bash guard refuses it).
- **Secrets.** Never commit or log one. `make -C server secret-scan` scans the whole history; reviewed false positives go in the root `.gitleaksignore` with their reason.

## Changing an interface between components

A change in one component can force changes in another in the same pull request, or CI must fail. The full propagation matrix is in `docs/decisions/ADR-M005-propagation-matrix.md` (its path table is gone, ADR-M009); the main rules:

| If you change | Also update, in the same PR |
|---|---|
| A server handler, DTO, route, parameter or error shape | `make -C server spec` (and `api-breaking`); SDK intake, `generate`, build and tests; web `typecheck test build`; docs: nothing to commit, the site reads it at build (ADR-M007) |
| Server config keys, ports, health endpoints, image names or targets | the charts (`deploy/charts/vulnfeed`), the compose files, the Tiltfile, the SDK integration stack, the docs pages |
| SDK templates, generator version or the TypeScript package's exports | every SDK target's checks; web imports (`src/sdk/versions.ts`, `vite.config.ts`); docs `sync` and `examples-check` |
| web's nginx variables, port or Dockerfile | `deploy/charts/vulnfeed-client` templates, values and tests; the Tiltfile |
| Any toolchain version | every pin of it (`mise run toolchain-check`), including `sdk/tools/versions.env` and Dockerfile base images |
| The demo data image (`data-demo.yml`, a new schema or refreshed data) | its digest in `deploy/charts/vulnfeed/values.yaml` and both `compose.published.yaml` files, in the version pull request |

The server depends on no other component; nothing depends on `docs/`.

## Specs and plans

Specs and plans are plain markdown in the repository; no workflow tool is needed to read or continue them.

1. **Single-component work** keeps using that component's folder: design specs in `<component>/docs/superpowers/specs/YYYY-MM-DD-<topic>-design.md`, implementation plans in `<component>/docs/superpowers/plans/`. The docs site's folder is `docs/docs/superpowers/` (it also has `handoffs/`).
2. **Cross-component work** (any change that follows a row of the table above, such as an API change that reaches the SDK, web and docs) gets one spec in `design/specs/` and one plan in `design/plans/`, same file-name format. The spec lists every component it touches and the propagation rows it follows. See `design/README.md`.
3. When a skill or plugin (superpowers brainstorming or writing-plans) offers its default location `docs/superpowers/` at the repository root, use the folder from rule 1 or 2 instead. Never write specs or plans to a root `docs/superpowers/` or into the docs site's source.
4. **No OpenSpec.** Do not install, initialise or run it, and do not create an `openspec/` directory. Its past records are read-only history in `server/docs/archive/openspec/` and `sdk/docs/history/openspec/`.

## Claude Code configuration

`.claude/settings.json` is the only project config Claude Code reads. Its hooks are scoped by path: the bash guard and port check run on every command; protected paths and go-fmt apply to `server/` (go-fmt also to `sdk/tools/sdktool/`); helm-lint to `deploy/charts/` and `deploy/values/`; shell-lint to `*.sh`; Prettier to `web/`; the read-only guard to `docs/obsidian-portfolio-design-system/`. Skills are in `.claude/skills/` and say which directory their paths are relative to. Server rules in `.claude/rules/` load when you touch matching `server/` files.
