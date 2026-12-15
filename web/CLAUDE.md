# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in `web/`, one component of the vulnfeed monorepo (shared rules: the root `CLAUDE.md`).

React 19 + TypeScript 7 + MUI 9 + TanStack Query 5 demo client for the vulnfeed server, talking to it only through the generated TypeScript fetch SDK. README.md covers running the stack and loading data.

## Commands

- Package manager is **pnpm 12** (pinned in `mise.toml` and `packageManager`). Never use npm/npx or create `package-lock.json`. Use `pnpm exec <bin>` for tools.
- Single test file / test: `pnpm exec vitest run src/features/cve/CveListPages.test.tsx -t "refuses invalid IDs"`
- Format check (no script for it): `pnpm exec prettier --check .` — `pnpm format` writes.
- `make check`: every CI check (typecheck, oxlint, tests, Prettier, README links, script tests, build) — the static half of the done gate. `make help` lists targets.
- `make ci` / `make ci-pr`: under act, `ci` runs the `web` job of the root `ci.yml` and `ci-pr` all of it, as a PR from a feature branch into `master` (`ACT_ARGS='-j <job>'` picks jobs; the integration jobs need a container engine act gets none of, so run `make nginx-test` and `make test-integration` on the host instead). Needs a running Podman machine (or `DOCKER_HOST`); act's `branches` and `paths` filters aren't applied locally.
- `make test-integration`: renders every screen in jsdom (`integration/`) and sends its requests through the client image's nginx to a real server on the invented dataset (`make -C ../sdk server-image dataset`; stack in `test/`, started and always stopped by `test/stack.sh`, port 18090 or `VULNFEED_CLIENT_TEST_PORT`, `PODMAN` picks the engine). It needs a container engine and Go, so it is not in `make check`, but `check` type checks it (`integration/` is in `tsconfig.app.json`) and the unit run skips it. A page test must look for text only the server's answer can put on the page, and a request that fails fails the test. A broken proxy rule or a changed SDK/server contract fails it; it does not run the built bundle in a browser.
- `make images` builds `localhost/vulnfeed:local` and `localhost/vulnfeed-client:local` (`test-integration` runs it first). `make demo-check` (`make images demo-check` locally; `test/demo-check.sh`, tests in `test/demo-check.test.sh`, part of `scripts-test`) starts those images on the pinned demo data image (`test/compose.demo.yaml` over `deploy/compose/compose.published.yaml`, project `vulnfeed-demo-check`, client on 127.0.0.1:18092 or `DEMO_CHECK_PORT`) and runs `server/examples/check-sources.sh` through the client; the five demo items must be `ok` or `stale`. It skips itself when the tag `v<VERSION>` exists, pulls about 1 GB the first time, and removes only its own containers, network and volume on every exit. CI runs it in `integration-web`. A new demo image comes from `.github/workflows/data-demo.yml`, not from here.
- Releases: release-please tags `web/vX.Y.Z` on `master` (`package.json`'s version) and creates the Release; the tag push starts `.github/workflows/release-web.yml`, which runs `images.yml`: the gate checks the tag and waits for `ci-ok` on its `master` commit, then it pushes `ghcr.io/d-bryan/vulnfeed-client:X.Y.Z` (and `:X.Y` if it is the newest of its minor; built from the repository root with `web/Dockerfile`) and, for the newest release, opens the pin bump pull request. `make ci-release TAG=web/vX.Y.Z` runs the gate's tag checks (`scripts/release-gate.sh`) locally. See CONTRIBUTING.md.
- Dev server against the compose stack's API: `VULNFEED_URL=http://127.0.0.1:18080 pnpm dev` (:5173, `/v1` proxied).
- See a change in the real stack (:3000): the compose files are in `deploy/compose/` (its README covers the data export `VULNFEED_DATA` names); from the repository root, `podman compose -f deploy/compose/compose.yaml up --build -d client` rebuilds and restarts the client.
- The SDK is the workspace package `sdk/typescript-fetch` (`"@d-bryan/vulnfeed-sdk-fetch": "workspace:*"`): there is nothing to refresh or pack. Install from the repository root (`pnpm install`; `make install` here also builds the SDK's `dist/`). After changing the SDK, rebuild it with `pnpm --filter @d-bryan/vulnfeed-sdk-fetch run build`.
- pnpm refuses package versions published less than a day ago (default `minimumReleaseAge`); an install picking an older patch than expected is that, not a bug.

## Done gate

A change is done only when typecheck, oxlint, all tests, `prettier --check .`, `make links` and `pnpm build` pass (`make check`) **and** UI changes have been checked in a browser against the running stack. Use `/verify-change`.

## Git

- Branch `feature/<name>` from `master` and open its PR into `master`; it merges with a merge commit. `master` is the source of truth: never commit or push to it directly. The user reviews and merges. See CONTRIBUTING.md.
- Conventional commits (`feat:`, `fix:`, `docs:`, `style:`, `chore:`) with a body explaining why.
- In a new worktree under `.claude/worktrees/`, run `pnpm install` first (`mise trust` if mise asks).

## Stack quirks

- The SDK is a pnpm workspace dependency, so there is one root `pnpm-lock.yaml` and no `web/pnpm-lock.yaml`. Vite resolves the symlink to `sdk/typescript-fetch/dist/`, so rules that match the SDK by path match both forms (`vite.config.ts`). The image builds from the repository root (`web/Dockerfile`). Linting is oxlint, not ESLint.
- Routing is the `react-router` package (v8), not `react-router-dom`.
- `verbatimModuleSyntax` + `erasableSyntaxOnly`: use `import type`, no enums or parameter properties.
- Vitest globals are on: don't import `vi`/`describe`/`it`.

## App rules

- Every request goes through an SDK `*Api` from `useApis()`, via `useSdkQuery`/`useSdkInfiniteQuery` (they record the call for `SdkCallCard`). Never hand-written `fetch`. vulnfeed has no CORS, so `basePath` stays `''`.
- Every result offers Raw JSON.
- Form inputs live in the URL; forms are keyed on the URL value (`key={cpe}`) so Try chips and Back/Forward refill them.
- URL builders live only in `src/paths.ts`. Try-chip values live in `src/examples.ts` and must exist in the README's data set.
- Treat every `T[] | null` from the SDK as empty.
- `notFoundAsEmpty` only for `getCve`, `getMsrcVulnerability`, `getKbSupersedence`.
- MSRC HTML is rendered as plain text (`htmlToText`), never `dangerouslySetInnerHTML`.
- CVE IDs are upper-cased; KB IDs lose the `KB` prefix. CPE links pass the 2.2 `uri`; WFN-escaped names (`pan\-os`) go to the SDK unchanged and are unescaped (`unescapeWfn`) only for display.
- OVAL links and pickers default to a release that has data loaded.
- Adding a screen: follow the `new-sdk-screen` skill.

## nginx / compose

- `nginx/vulnfeed-client.conf.template` is rendered into `/tmp` at start (read-only root fs).
- Keep `resolver` + `proxy_pass` through a variable: it re-resolves vulnfeed per request, so a server restart doesn't cause 504s.
- Keep the Host allowlist (`NGINX_SERVER_NAMES`, default localhost/127.0.0.1/[::1], else 421): it preserves vulnfeed's DNS-rebinding protection.
- The upstream is `NGINX_VULNFEED_UPSTREAM` (default `http://vulnfeed:8080`, the compose service). Both defaults live in the Dockerfile's `ENV` and must keep matching compose; the Helm chart in `deploy/charts/` sets both.
- `NGINX_ENVSUBST_FILTER=^NGINX_` stops envsubst from eating nginx's own `$vars`.
- After changing the template or those `ENV`s, run `make nginx-test` (needs Podman).
