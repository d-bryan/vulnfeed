---
name: verify-change
description: Run this repo's full done gate — typecheck, oxlint, tests, Prettier check, production build, then check the changed screens in a real browser against the running vulnfeed stack. Use before saying a change is done, before committing, or when asked to verify.
---

Monorepo: this skill came from the client repository (MR-ROOT-050). Its paths are relative to `web/`, and its commands run there.

Run every step from the checkout that holds the change (a worktree is fine; run `pnpm install` there first if it has no `node_modules`). Stop at the first failure, fix it, and rerun from step 1. Report each step's result; never claim a step passed without its output.

## 1. Static checks and tests

```sh
pnpm typecheck && pnpm lint && pnpm test && pnpm exec prettier --check . && pnpm build
```

If only Prettier fails, run `pnpm exec prettier --write <files>` and rerun.

## 2. Browser check (skip only if nothing under `src/`, `index.html` or `public/` changed)

1. Check the stack's API is up: `curl -fsS http://127.0.0.1:18080/v1/sources >/dev/null`. If it isn't, ask the user to start the stack (`podman compose up -d` in `web/` of the main checkout; the full-stack compose files move to `deploy/compose/` in Phase 3) — don't start it from a worktree, web/compose.yaml includes the server's compose file through a sibling-checkout path that doesn't resolve there until Phase 3.
2. Start the dev server from this checkout in the background: `VULNFEED_URL=http://127.0.0.1:18080 pnpm exec vite --port 5199 --strictPort`. This serves this checkout's code against the stack's data. (Rebuilding the `client` container from the main checkout would test `master`, not this branch.)
3. With the Playwright tools, for each screen the change touches (routes in `src/App.tsx`, URLs from `src/paths.ts`):
   - Open it at `http://localhost:5199/...` and take a snapshot; confirm data renders, not an error alert.
   - Click its Try chip(s) and confirm the form refills and results load.
   - Open Raw JSON on a result.
   - Follow at least one cross-link (CVE ↔ CPE ↔ OVAL ↔ MSRC) the screen offers.
   - Check `browser_console_messages` for errors.
   - Use Back/Forward once to confirm the form follows the URL.
4. If the change is visible on the README's tour screen, retake the README screenshot.
5. Stop the dev server and close the browser.

## 3. nginx / Dockerfile / compose changes

These need the real container. Tell the user the branch must be checked out in the main checkout, then run there: `podman compose up --build -d client`, and check `http://127.0.0.1:3000` plus one `/v1/...` request through the proxy. Confirm a non-localhost Host still gets 421: `curl -s -o /dev/null -w '%{http_code}' -H 'Host: evil.example' http://127.0.0.1:3000/v1/sources`.

## Report

One line per step: command or check, pass/fail, and anything skipped with the reason.
