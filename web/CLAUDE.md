# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

React 19 + TypeScript 7 + MUI 9 + TanStack Query 5 demo client for the vulnfeed server, talking to it only through the generated TypeScript fetch SDK. README.md covers running the stack and loading data.

## Commands

- Single test file / test: `npx vitest run src/features/cve/CveListPages.test.tsx -t "refuses invalid IDs"`
- Format check (no script for it): `npx prettier --check .` — `npm run format` writes.
- Dev server against the compose stack's API: `VULNFEED_URL=http://127.0.0.1:18080 npm run dev` (:5173, `/v1` proxied).
- See a change in the real stack (:3000): `podman compose up --build -d client` from the main checkout.
- Refresh the SDK: `npm run sdk:pack` (needs `../vulnfeed-sdk`), then commit the new tarball in `vendor/`.

## Done gate

A change is done only when typecheck, oxlint, all tests, `prettier --check .` and `npm run build` pass **and** UI changes have been checked in a browser against the running stack. Use `/verify-change`.

## Git

- Work on a feature branch; never commit to `master`. The user reviews and merges.
- Conventional commits (`feat:`, `fix:`, `docs:`, `style:`, `chore:`) with a body explaining why.
- Worktrees under `.claude/worktrees/` work for npm scripts (node_modules resolves from the main checkout), but `../vulnfeed` and `../vulnfeed-sdk` don't resolve there: run compose and `sdk:pack` from the main checkout.

## Stack quirks

- The SDK is a vendored tarball (`file:vendor/...tgz`), not a `file:../` link. The spec and plan in `docs/superpowers/` predate this and still say ESLint; the code (oxlint, tarball) wins.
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
- Keep the Host allowlist (localhost/127.0.0.1/[::1], else 421): it preserves vulnfeed's DNS-rebinding protection.
- `NGINX_ENVSUBST_FILTER=^NGINX_` stops envsubst from eating nginx's own `$vars`.
