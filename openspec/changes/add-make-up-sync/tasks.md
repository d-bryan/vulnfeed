# Tasks

Each group follows spec scenario, then a failing check, then code. Commit messages start with `add-make-up-sync:`.

Before any task that runs `make image`, `make up` or `make clean-image`, check that no `vulnfeed-local` container is running (`podman ps --filter label=com.docker.compose.project=vulnfeed-local`) and that ports 5432 and 8080 are free. `clean-image` force-removes the images and any container that uses them (D3), and they are the same image tags the owner's stack uses. Real runs use the throwaway project `vulnfeed-e2e`, through `COMPOSE='podman compose -p vulnfeed-e2e -f deploy/compose.yaml'` and a throwaway `deploy/.env`, and end with its `down -v`. They never touch the owner's `vulnfeed-local_pgdata`.

## 1. Sync target and exit rule

- [ ] 1.1 Show the exit rule is missing: `make sync COMPOSE='sh -c "exit 3" --'` fails today (no `sync` target). Verify: make reports no rule for `sync`.
- [ ] 1.2 Add `SYNC ?= all` and the `sync` target per design D1. Verify, with `COMPOSE='sh -c "exit N" --'` (spec "A partial sync warns without failing make up"):
  - exit 0 gives make exit 0 and no warning;
  - exit 3 gives make exit 0 and the warning on stderr naming `GET /v1/sources` and `examples/check-sources.sh`;
  - exits 1 and 2 give a non-zero make exit;
  - `SYNC=` prints "sync skipped" and exits 0;
  - `SYNC=msrc` with `COMPOSE='echo'` prints `run --rm ingest msrc`.

## 2. up, image and clean-image

- [ ] 2.1 Change `up` to `$(COMPOSE) up -d --wait` followed by `$(MAKE) --no-print-directory sync` (D1). Verify:
  - `make -n up` shows `image`, then `up -d --wait`, then the sync;
  - `make up COMPOSE=… SYNC=msrc` on the throwaway project starts the stack, loads `msrc` (exit 0) and leaves `/v1/sources` showing `msrc` `ok` (spec "make up starts the stack and syncs every source", scenario "One source").
- [ ] 2.2 `image` and `clean-image` use `$(ENGINE)`, and `clean-image` uses `xargs -r` (D3). Verify:
  - with no `vulnfeed` image present, `make clean-image` exits 0 (spec "First build on a clean machine");
  - `make -n image ENGINE=docker` shows `docker build` for both targets (scenario "Docker instead of Podman");
  - `docker run --rm` of a Debian image, running `printf '' | xargs -r false`, exits 0, which shows GNU `xargs -r` skips on empty input.
- [ ] 2.3 The help comments of `up`, `sync`, `down`, `clean-all`, `clean-image` and `image` follow `## <target>: …` (D2). Verify: `make help` lists all six with their text.
- [ ] 2.4 The partial path on a real run. `deploy/config.yaml` on the throwaway project lists alpine `3.24` and the missing `3.99`, as `deploy/e2e.sh` does, through `VULNFEED_CONFIG_FILE`. Then `make sync COMPOSE=… SYNC=oval` exits 0 with the warning (scenario "Some items failed"). Verify: the warning is printed, and `examples/check-sources.sh --source oval` exits 1 naming 3.99.
- [ ] 2.5 `make down` keeps the data and `make clean-all` removes it, on the throwaway project (spec "make down keeps the data; make clean-all removes it"). Verify: after `make down` and `make up SYNC=`, `/v1/sources` still shows `msrc` `ok`; after `make clean-all`, `podman volume ls` holds no `vulnfeed-e2e_pgdata` and `bin/` is gone.
- [ ] 2.6 The image build still parses the Makefile. Verify: `make image` succeeds, which includes the build stage's `make licences`.

## 3. Documentation

- [ ] 3.1 `deploy/README.md`: the "With make" subsection (design D4): `make up` with its time and size, `SYNC`, `make sync`, the exit rule, `make down`, and `make clean-all` with the warning that it deletes the data and the roles. Verify: every command in it appears in `make help`, and the numbers match NFR-003.
- [ ] 3.2 `README.md` quick start points to `make up`, and `CLAUDE.md`'s command list gains `up`, `sync`, `down` and `clean-all`. Verify: the links resolve, and the quick start's step-by-step commands are unchanged.

## 4. Final checks

- [ ] 4.1 `make e2e`: all 68 checks pass; it uses its own project and is unaffected by the new targets.
- [ ] 4.2 `go tool -modfile=tools/golangci-lint/go.mod golangci-lint run`, `go test ./...`, `make check` and `openspec validate --all --strict` pass. No Go code changes, so these confirm nothing else moved.

## Workflow follow-up

- The owner reviews and archives the change; the archive hook then scaffolds `sync-docs-add-make-up-sync`. After merging, the owner discards the now-committed uncommitted `Makefile` in the main checkout, and keeps the local `deploy/config.yaml`.
