# Design

## Context

See proposal.md, "Why". Current state:

- The README's quick start has five `curl` calls. Nothing shows paging, batching, or how the sources fit together on the client side. `api/openapi-3.0.yaml` is the contract, and its descriptions state the paging rule: follow `nextCursor` until it is absent. It also states that OVAL version comparison is left to the client.
- `deploy/e2e.sh` already needs bash, curl and jq. It loads cve `paloalto`, cpe `vuls`, oval `alpine 3.24`, `msrc` and, on purpose, the missing `alpine 3.99`. It takes every ID it tests from the loaded rows (`psql_one`, `enc`), never from a hard-coded upstream record. It reports through `check NAME CMD...`, and its last section ends before "Serve holds no ingest credentials" (`deploy/e2e.sh:336`).
- `serve` answers 421 to a `Host` that is not `localhost`, an IP literal or a `server.allowed_hosts` name (`harden-serve-http` O1 c), so a client's default URL must be an IP literal.
- The macOS host's `/bin/bash` is 3.2, which is what the repository's hooks are written for (`.claude/hooks/lib.sh`).
- `by-cpe` matching reads six feeds' CPE rows, Palo Alto's among them (`internal/source/cve/cpe_rows.go:57-62`). With only `paloalto` loaded, `cpe:/o:paloaltonetworks:pan-os` still matches.
- `msrc.vulnerabilities` keeps each record as upstream JSON (`record jsonb`), and `msrc.kb_supersedence` keeps `kb_id` and `superseded_by text[]` (`internal/source/msrc/migrate.go:26-33`).

## Goals / Non-Goals

**Goals:**
- Each example is one short file a reader can follow top to bottom, plus `lib.sh`.
- Each runs unchanged against the e2e data, so `make e2e` holds it to the API.
- Each exit code means one thing across all five (spec "Examples share one exit-code convention").

**Non-Goals:**
- Feature-complete tools. Each example answers one question; options beyond those in the spec are left out.
- Portability beyond bash 3.2 or later, curl and jq 1.6 or later.

## Decisions

### D1. Language: bash + curl + jq (owner decision, 2026-11-27)

| Option | For | Against |
| --- | --- | --- |
| **A. bash + curl + jq (chosen)** | The same tools as the README and `deploy/e2e.sh`; no build step; reads as API documentation | Shell quoting; no types |
| B. Go, stdlib only, one module per example | Typed; mirrors how a Go client would look | More code per example; a hand-copied DTO subset; would overlap the SDK repository's Go example (OOS-004) |
| C. bash for four, Go for the inventory scan | Shows one typed client | Two toolchains for five small examples |

### D2. Kept working by `make e2e` (owner decision, 2026-11-27)

| Option | For | Against |
| --- | --- | --- |
| **A. Run them in `make e2e` (chosen)** | e2e already loads exactly the data they need; an API change that breaks an example fails a check | Local only, like all of e2e; adds about 15 checks |
| B. `bash -n` in `make check` | Cheap | Misses every API drift |
| C. No automated check | None | Examples rot |

### D3. How far the examples go toward OOS-001 (owner decision, 2026-11-27: A)

OOS-001 excludes "scanning hosts or matching installed packages" ("Considered and excluded: vuls does this"). The approved plan had `oval-package-fix.sh` compare an installed version using the distro's own comparator (`apk version -t`, `dpkg --compare-versions`), and a `--host` mode reading `/etc/os-release` and the installed versions. `kb-coverage.sh` takes KB numbers as arguments, and the README would show `Get-HotFix` for collecting them.

| Option | For | Against |
| --- | --- | --- |
| **A. Lookups only (chosen)** | `oval-package-fix.sh` lists definitions and fixed versions. `kb-coverage.sh` answers "do these KBs include the fix", a supersedence lookup on numbers the user gives; the README does not present it as checking a machine. Clearly on the API side of OOS-001; every code path runs in e2e | The reader compares versions themselves (the API already says comparison is the client's) |
| B. A, plus an optional installed version compared with the distro's own tool when present | Shows the client-side half the API leaves out, without guessing (no `sort -V`) | The comparator branch never runs in e2e (no `apk` or `dpkg` on the macOS host); closer to "matching installed packages" |
| C. B, plus `--host` (the approved plan) | The most immediately useful on a real Alpine, Debian or Ubuntu box | Reads the host's package database: the scanning that OOS-001 excludes and vuls does; untested in e2e |

Evidence: `02-REQUIREMENTS.md` OOS-001. The `listOvalByPackage` description in `api/openapi-3.0.yaml`: "Version comparison is left to the client." The e2e host is macOS, so a distro-comparator branch would need its own container run to be tested.

Effect on the artifacts: with A (chosen), the spec stands as written, and neither example takes an installed version or reads the host. Had B been chosen, the spec gains one requirement ("oval-package-fix compares an installed version only with the distro's own tool") and tasks gain its manual check. With C, a further requirement covers `--host`, and the proposal's Out of scope changes.

### D4. Exit codes

0 = answered, nothing to act on; 1 = answered with a finding; 2 = could not answer; 3 = not found or not configured. Keeping "could not answer" (2) apart from "finding" (1) lets a CI job fail differently on a broken service than on a vulnerable inventory. Option considered: 1 for every failure, as most shell tools do. That merges the two cases a gate most needs to tell apart. No owner decision needed: no design document or convention covers client scripts, and the choice changes no API.

### D5. `lib.sh`

Bash 3.2 compatible: no associative arrays, no `mapfile`, no `${var,,}`. It provides:

- `vf_need`: checks for `curl` and `jq`; exit 2 with the missing name.
- `vf_get PATH` and `vf_post PATH JSON`: one `curl -sS` call with `-w '\n%{http_code}'`, so the status comes from the same response, without `--fail-with-body` (curl 7.76 or later). Results: 2xx gives the body and returns 0; 404 returns 3; anything else prints `status title: detail` from the problem body to stderr and returns 2. The base URL is `${VULNFEED_URL:-http://127.0.0.1:8080}` with any trailing `/` removed.
- `vf_pages PATH`: loops `vf_get`, prints each page's `.items[]` with `jq -c`, appends `cursor=` (encoded with jq `@uri`) after `?` or `&`, and adds `limit=$VULNFEED_PAGE_LIMIT` when set. It stops when `.nextCursor` is absent or null.
- `vf_enc VALUE`: jq `@uri`, for path segments (CPE vendors and products, OVAL package names).
- `VF_JQ_DEFS`: jq definitions shared by `cve-card.sh` and `cpe-exposure.sh`. Mainly `best_score`, which returns `{feed, version, score, severity}` from the first record with a score, in this order:
  1. NVD `cvss40`, then NVD `cvss3`
  2. VulnCheck `cvss40`, then `cvss3`
  3. MITRE metrics `cvssV40`, `cvssV31`, `cvssV30`
  4. Palo Alto `cvss40`, then `cvss3`
  5. Fortinet `cvss3`
  6. JVN `cvss3`
  7. EUVD `baseScore`
  
  Otherwise it returns Cisco's `sir` as the severity, with no score. The order puts the NVD assessment first, then the other aggregators, then vendors. That is the usual triage default, and the cards show every feed's score anyway.

Field paths are checked against the goldens in `internal/source/cve/testdata/*.golden.json` before each filter is written (tasks 2.x), not assumed from the schema names.

### D6. How e2e picks each example's inputs

All inputs come from rows e2e itself loaded:

- `check-sources.sh`: no input. Expected exit 1, naming `alpine` `3.99` `unavailable` (from the settings file e2e writes); `--source msrc` exits 0.
- `cve-card.sh "$cve_id"`: the Palo Alto CVE e2e already derives (`deploy/e2e.sh:199`). The output names `$cve_id` and the Palo Alto advisory ID that `getCve` returns for it. `--oval alpine/3.24` with `$oval_cve`, a CVE that only OVAL holds, lists a definition's packages: the card checks every source and exits 3 only when none has the CVE (spec scenario "CVE known only outside the CVE feeds", added at apply). An unknown `CVE-2099-0000001` exits 3; `cve-2024-3400` exits 2 with 422 on stderr.
- `cpe-exposure.sh`: one CPE URI from that CVE's Palo Alto product rows (`models.PaloaltoProduct`, embedded `CpeBase`). The table and column names are taken from the model at apply, as `cpe_rows.go` does. The inventory file comes from `mktemp` on the host and is removed by `cleanup`. Expected: `$cve_id` in the output and exit 1, and the same CVE list with `VULNFEED_PAGE_LIMIT=1` (the paging scenario). A made-up `cpe:/a:vulnfeed-e2e:none` gives exit 0.
- `oval-package-fix.sh alpine 3.24 "$oval_pkg"`: the package e2e already derives. Expected: exit 0 and at least one line. `debian 11` gives exit 3.
- `kb-coverage.sh`: one SQL query finds the CVE, the numbered fixing KB and that KB's first successor. It joins `msrc.kb_supersedence` with the KB numbers in `record` through one `jsonb_path_query`, the only place e2e reads the upstream JSON shape. The KB route through `$msrc_cve` was dropped at apply: the first MSRC CVE has only a "Release Notes" KB. The product comes from `getMsrcVulnerability`: one fixed by that KB whose name no other product's name contains, so `--product` selects it alone. Expected: the successor gives exit 0 and "covered"; `99999999` gives exit 1.

## Risks / Trade-offs

- [An upstream data change makes a derived input meaningless, such as a Palo Alto CVE with no product CPE] → each derivation is a `check` of its own, so an empty input fails with its own name instead of a confusing example failure.
- [jq filters drift from the DTOs] → that is what D2 catches. The DTO goldens are the reference at apply.
- [`check-sources.sh` exits 1 in e2e by design (alpine 3.99)] → e2e asserts exactly that, and `--source msrc` covers the 0 path.
- [More e2e run time] → the examples only read; about 15 extra HTTP-only checks, a few seconds.

## Migration Plan

None. New files, plus one e2e section; rollback is reverting the commits.

## Owner decisions

- D1 bash + curl + jq: taken (2026-11-27, plan review).
- D2 checked in `make e2e`: taken (2026-11-27, plan review).
- D3 how far toward OOS-001: A, lookups only (2026-11-27, after design).

## Open Questions

None. No Q- ID is touched, and D3 is decided.
