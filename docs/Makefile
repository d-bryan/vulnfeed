.DEFAULT_GOAL := help
.PHONY: help deps dev build preview test test-site sync erd examples-check lint

help: ## Display available targets in alphabetical order
	@printf "Usage:\n  make \033[36m<target>\033[0m\n\nTargets:\n"
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z0-9_.-]+:.*?##/ { printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2 }' $(MAKEFILE_LIST) | sort

# The synced data and the Database pages' data are generated, never committed (DEV-56): everything that
# reads them depends on `erd`, which depends on `sync`, so a fresh clone needs only `pnpm install` first.
dev: erd ## Run the astro server in dev mode (generates the synced data first)
	pnpm dev

build: erd ## Generate the synced data, then build and package the docs
	pnpm build

preview: ## Preview the build locally
	pnpm preview

test: erd ## Run the tests for the source (generates the synced data first)
	node --test 'scripts/test/**/*.test.mjs'

test-site: build ## Build the site, then run the tests for the site (they read dist/)
	node --test 'scripts/site-test/**/*.test.mjs'

# The sync imports `yaml`, so a missing install would end in a Node stack trace. Every target that reaches the sync
# (erd, test, build, dev and test-site, through erd) depends on this one first. Run from the repository root: docs is a
# member of the root pnpm workspace.
deps:
	@test -e node_modules/yaml || { \
		echo "docs/node_modules is missing (no node_modules/yaml). From the repository root, run:" >&2; \
		echo "  pnpm install --frozen-lockfile --filter vulnfeed-docs..." >&2; \
		exit 1; }

sync: deps ## Generate src/data/, public/openapi/ and the reference pages from the other components' files on disk
	node scripts/sync-docs.mjs

erd: sync ## Build src/data/db.json from the generated src/data/schemas.json
	node scripts/erd.mjs

# Local only: needs `MISE_ENV=examples mise install` once.
# LANG=<group> runs one group. LANG is also a shell locale variable, so only a command-line value counts.
examples-check: ## Check the SDK examples against the SDK (local only; LANG=<group> for one)
	MISE_ENV=examples mise exec -- node scripts/examples-check.mjs $(if $(filter command line,$(origin LANG)),--lang=$(LANG))

# The docs workflow lives at the repository root (MR-DOC-041); actionlint finds .github/workflows from the git root.
lint: ## Run actionlint on the docs workflow
	actionlint ../.github/workflows/docs.yml
