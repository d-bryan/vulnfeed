# Tasks

Each group follows spec scenario, then a failing check, then code. A group's e2e checks go into the new section of `deploy/e2e.sh` (design D6) first. Run them by hand against a local stack before the script exists, and they fail: bring up `podman compose -p vulnfeed-local -f deploy/compose.yaml`, then load `ingest cve --feed paloalto`, `cpe --feed vuls`, `oval --family alpine --release 3.24` and `msrc`. The script then makes them pass. The full `make e2e` runs once, in group 7. Commit messages start with `add-examples:`.

## 1. Shared library and conventions

- [x] 1.1 Add the "Examples (add-examples)" section to `deploy/e2e.sh` before "Serve holds no ingest credentials". Add its input-derivation checks (design D6: Palo Alto product CPE of `$cve_id`, a fixing KB of `$msrc_cve` with a supersedence row, its successor), each a `check` of its own, plus the `mktemp` inventory removed in `cleanup`. Verify: the derivation queries return non-empty values on the local stack; table and column names come from `models.PaloaltoProduct` and `internal/source/msrc/migrate.go`.
- [x] 1.2 Write `examples/lib.sh` per design D5 (`vf_need`, `vf_get`, `vf_post`, `vf_pages`, `vf_enc`, `VF_JQ_DEFS`; bash 3.2, no `--fail-with-body`). Verify: `/bin/bash -n examples/lib.sh`. Against the local stack, `vf_get /healthz` returns 0, `vf_get /v1/cves/CVE-2099-0000001` returns 3, `vf_get /v1/cves/cve-2024-3400` returns 2 with `422` on stderr, and `vf_pages` with `VULNFEED_PAGE_LIMIT=1` over `/v1/cpes/vendor-products` yields the same items as one default page when that list fits a page (spec "Examples follow every page", "Examples report API errors from the problem details").
- [x] 1.3 Check `VF_JQ_DEFS`' `best_score` paths against `internal/source/cve/testdata/*.golden.json`. Verify: for each golden, `jq "$VF_JQ_DEFS best_score"` gives the feed and score that file holds (design D5 order), and `{}` gives null.

## 2. check-sources.sh

- [x] 2.1 Add the e2e checks: exit 1 with a row naming `alpine`, `3.99` and `unavailable`; `--source msrc` exits 0 and prints only `msrc` rows; no `jq` on `PATH` exits 2 naming it. Verify they fail on the local stack (script missing).
- [x] 2.2 Write `examples/check-sources.sh` (spec "check-sources reports whether the data is fit to use"; `--strict`, `--source`; exit 2 when `/readyz` is not 200). Verify: the 2.1 checks pass by hand. With `VULNFEED_URL=http://127.0.0.1:1`, it exits 2. `--strict` exits 1 on the local stack (never-loaded items).
- [x] 2.3 Start `examples/README.md`: prerequisites (bash 3.2+, curl, jq 1.6+, a running `serve`), the ingests the examples need, `VULNFEED_URL`, `VULNFEED_PAGE_LIMIT`, the Host rule, the exit-code table (spec "Examples share one exit-code convention"), and the `check-sources.sh` entry with sample output taken from the local stack. Verify: every command in it runs as written.

## 3. cve-card.sh

- [x] 3.1 Add the e2e checks: `cve-card.sh "$cve_id"` exits 0 and its output names `$cve_id` and the Palo Alto advisory ID from `getCve`. `CVE-2099-0000001` exits 3. `cve-2024-3400` exits 2 with `422` on stderr. `--oval alpine/3.24 "$oval_cve"` lists at least one definition. Verify they fail on the local stack.
- [x] 3.2 Write `examples/cve-card.sh` (spec "cve-card summarises one CVE across the sources"; MSRC 404 and empty feeds left out). Verify: the 3.1 checks pass by hand; `cve-card.sh "$msrc_cve"` shows a Microsoft section.
- [x] 3.3 Add the `cve-card.sh` entry to `examples/README.md`, with sample output from the local stack. Verify: the command runs as written.

## 4. cpe-exposure.sh

- [x] 4.1 Add the e2e checks. The inventory with the derived Palo Alto CPE lists `$cve_id` and exits 1. The same run with `VULNFEED_PAGE_LIMIT=1` lists the same CVE IDs in the same order. An inventory of `cpe:/a:vulnfeed-e2e:none` with a comment and a blank line exits 0 with count 0. `--search` with the e2e CPE title exits 0 and prints that title. Verify they fail on the local stack.
- [x] 4.2 Write `examples/cpe-exposure.sh` (spec "cpe-exposure lists the CVEs matching an inventory of CPEs": `listCveIds` with `cpe` through `vf_pages`, `getCvesBatch` in chunks of at most 50, TSV output, per-CPE count, `--search`). Verify: the 4.1 checks pass by hand. With `cpe:/o:paloaltonetworks:pan-os` on the local stack, over 50 matches go through more than one batch request (count the `POST`s with a `bash -x` run).
- [x] 4.3 Add the `cpe-exposure.sh` entry to `examples/README.md`, with sample output. Verify: the command runs as written.

## 5. oval-package-fix.sh

- [x] 5.1 Add the e2e checks: `oval-package-fix.sh alpine 3.24 "$oval_pkg"` exits 0 with at least one line holding a definition ID; `debian 11 openssl` exits 3. Verify they fail on the local stack.
- [x] 5.2 Write `examples/oval-package-fix.sh` (spec "oval-package-fix lists the definitions affecting a package"; `--arch`; lookups only per design D3 A, no installed-version argument). Verify: the 5.1 checks pass by hand. A package with a `notFixedYet` entry prints "no fix", or, if alpine 3.24 holds none, the jq filter is shown on a hand-written `OvalDefinition` JSON taken from `internal/source/oval` goldens.
- [x] 5.3 Add the `oval-package-fix.sh` entry to `examples/README.md`. It says that version comparison is left to the reader and to the distro's tools, and that host scanning is vuls's job (OOS-001). Verify: the command runs as written.

## 6. kb-coverage.sh

- [x] 6.1 Add the e2e checks: `kb-coverage.sh "$msrc_cve" "$successor_kb" --product <the derived product>` exits 0 and reports it covered, naming both KBs; `99999999` exits 1 and lists the fixing KBs; `CVE-2099-0000001` exits 3. Verify they fail on the local stack.
- [x] 6.2 Write `examples/kb-coverage.sh` (spec "kb-coverage tells whether given KBs include a CVE's fix"; numeric `article` values only; one `getKbSupersedence` call per fixing KB, 404 as no successors; `--product`). Verify: the 6.1 checks pass by hand.
- [x] 6.3 Add the `kb-coverage.sh` entry to `examples/README.md`, presented as a lookup on KB numbers the user gives (D3 A), not a machine check. Verify: the command runs as written.

## 7. Repository pointers and integration

- [x] 7.1 Add an "Examples" line after the API table in `README.md`, linking `examples/README.md`. Add an `examples/` row to `CLAUDE.md`'s repo map. Verify: the links resolve.
- [x] 7.2 `/bin/bash -n examples/*.sh` and `chmod +x` on the five scripts. Verify: each script run with `--help` prints usage and exits 2, and the four that need arguments do the same when run with none (spec "No arguments").
- [x] 7.3 `make e2e`: every check passes, the new ones included. Record the new check count for the `sync-docs-add-examples` follow-up (TEST-017): 68 checks passed on 2026-11-27, 41 before plus 27 examples checks (first recorded as 67 and 26: that count missed one line, whose PASS followed a compose banner's colour code; corrected by `sync-docs-add-examples`).
- [x] 7.4 `go tool -modfile=tools/golangci-lint/go.mod golangci-lint run`, `go test ./...`, `make check` and `openspec validate --all --strict` pass. No Go code changes, so these confirm nothing else moved.

## Workflow follow-up

- The owner reviews and archives the change; the archive hook then scaffolds `sync-docs-add-examples` for the doc updates listed in proposal.md, Impact.
