.PHONY: dev build preview test test-site sync sync-check lint

dev:
	pnpm dev

build:
	pnpm build

preview:
	pnpm preview

test:
	node --test scripts/test/

test-site:
	node --test scripts/site-test/

sync:
	node scripts/sync-docs.mjs

sync-check:
	node scripts/sync-docs.mjs --check

lint:
	actionlint
