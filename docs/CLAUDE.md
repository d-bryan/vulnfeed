# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this repo is

`vulnfeed-docs` will publish one static docs site (Astro Starlight, skinned with the Obsidian design system, served from `gh-pages`) that explains how the four sibling repos in `~/dev/claude/lab/vf/` fit together: `vulnfeed` (Go server), `vulnfeed-sdk` (generated SDKs), `vulnfeed-client` (React/Vite demo), `vulnfeed-charts` (Helm, kind, Tilt). Audience: hiring managers and engineers.

The site is not built yet. On `master` there is only the design system and `SUGGESTED.md`. The approved spec and implementation plan live on branch `worktree-docs-site-design` under `docs/superpowers/specs/` and `docs/superpowers/plans/`; read them before starting site work. Once the site lands, add its commands (`make dev/build/sync/test/lint`) here.

`SUGGESTED.md` evaluates a different repo (`vulnfeed-parent`, git submodules, MkDocs). MkDocs was rejected in favour of Starlight. Keep the file where it is, but don't treat it as the plan.

## Boundaries

`.claude/hooks/guard-readonly.sh` blocks file-tool edits to these paths. It does not see Bash, so never write to them from the shell either.

- `obsidian-portfolio-design-system/` is read-only. Import its tokens, fonts and CSS; never copy or edit them. No React and no `components/bundle.js` at runtime.
- The four source repos are read-only from here. Reference material is synced from each repo's `origin/master` via `git show`, never its working tree. Synced output is committed and never hand-edited.
- Add no files to `vf/` itself.

## Conventions

- Pin exact dependency versions (no `^` or `~`) and commit the lockfile. Toolchain is pinned with mise.
- Site copy: draft with the `dylan-blog-voice` skill and follow the design system's content rules: first person, sentence case, no em/en dashes or `%` in long-form prose, date ranges as "2023 to 2026", no emoji.
- For styling and components, use the `obsidian-design` skill.

## Git

- `master` is the trunk; there is no `main`. Do feature work on branches in `.claude/worktrees/<name>`.
- Conventional commit prefixes: `feat:`, `feat(sync):`, `fix:`, `docs:`, `ci:`, `chore:`.
- No remote exists. Never `git push`, add a remote, or create a GitHub repo until all vulnfeed repos are public.
- `.gitignore` was copied from the Go server; it ignores `*.zip` (so the design-system zip is untracked) but not yet `node_modules/` or `.astro/`. Add those when the site is scaffolded.
