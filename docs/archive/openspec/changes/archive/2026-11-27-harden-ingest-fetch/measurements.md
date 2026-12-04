# Measurements: harden-ingest-fetch

## MSRC: the largest raw record (task 6.1, design D6, O3 a)

A throwaway Go program (not committed) resolved `main` with one commits API call, downloaded both files at that commit, and streamed each through `json.Decoder`, as `decode.go` does. A record's size is `InputOffset()` after its `Decode` minus `InputOffset()` before its `More()`: the record plus the separator and whitespace before it, which is what the budget counts.

- **Date:** 2026-11-27, 08:21 UTC.
- **Commit:** `40d90d682f75708255edd942f97397ac4a91e387` (windows-vuln-feed `main`).

| File | Records | Size (decompressed, gzip) | Largest record | Largest gap before a record |
|---|---|---|---|---|
| `dist/vulnerability/vulnerability.json.gz` | 40,540 | 244,194,240 bytes, 10,510,256 bytes | **245,372 bytes** (record 17,196: 245,371 bytes of JSON plus the comma) | 1 byte |
| `dist/supercedence/supercedence.json.gz` | 8,086 | 5,217,151 bytes, 397,068 bytes | **8,510 bytes** (record 7,276) | 1 byte |

The largest record is about 240 KiB, under the 1 MiB stop line of task 6.1, so the 16 MiB budget stands: about 68 times the largest record today. The files carry no whitespace between records.

## Real artifact names: a full `ingest cve` and `ingest cpe` (task 4.2, design D4)

Owner decision of 2026-11-27: run on the reusable `vulnfeed-test` project (task 4.3), not on `vulnfeed-local`. One `deploy/tests/full-ingest.sh --interval 3` run (default arguments: `cve`, then `cpe`; every default feed; `deploy/config.yaml`, all defaults).

- **Date:** 2026-11-27, 08:49 to 09:18 UTC.
- **Build:** branch `harden-ingest-fetch` at `d23498a` (rebased onto `master` `d61c5d3`), images `localhost/vulnfeed:test` and `localhost/vulnfeed-ingest:test`; the binary's default GODEBUG holds `tarinsecurepath=0,zipinsecurepath=0` (task 4.1).
- **Machine:** Podman machine `default-machine` on macOS, 8 vCPUs, 12 GiB memory; nothing else ran on it besides two idle containers. PostgreSQL 18.7 (the compose image, pinned by digest).
- **Sampling:** every 3 s, inside the ingest container: cgroup `memory.peak` (it also counts the page cache of what ingest writes under `/tmp`) and `du -sk /tmp`. A spike shorter than that can be missed.

| Run | Item | Route | Outcome | Time |
|---|---|---|---|---|
| `ingest cve` | `nvd` | GHCR `vuls-data-raw-nvd-api-cve` (tar + zstd) | loaded | 5 min 10 s |
| | `vulncheck` | GHCR `vuls-data-raw-vulncheck-nist-nvd2` | loaded | 6 min 28 s |
| | `euvd` | GHCR `vuls-data-raw-enisa-euvd-list` | loaded | 1 min 34 s |
| | `cisco` | GHCR `vuls-data-raw-cisco-json` | loaded | 13.5 s |
| | `paloalto` | GHCR `vuls-data-raw-paloalto-json` | loaded | 1.5 s |
| | `mitre` | GitHub archive `CVEProject/cvelistV5` | loaded | 8 min 25 s |
| | `fortinet` | GitHub archive `vulsio/vuls-data-raw-fortinet` (zip, read in memory) | loaded | 1.8 s |
| | `jvn` | off by default | disabled | |
| `ingest cpe` | `nvd` | GHCR `vuls-data-raw-nvd-api-cpe`, then `vuls-data-raw-nvd-api-cpematch` | loaded | 6 min 32 s |
| | `vuls` | HTTPS feed file | loaded | 0.6 s |
| | `jvn` | off by default | disabled | |

| Run | Wall time | Exit | Peak `memory.peak` | Peak `/tmp` |
|---|---|---|---|---|
| `ingest cve` | 1,315 s (21 min 55 s) | 0 | 6.53 GiB | 10.17 GiB (691 s in) |
| `ingest cpe` | 393 s (6 min 33 s) | 0 | 8.71 GiB | 8.66 GiB (187 s in) |

- **Database after both runs:** `cve` 7,286 MB, `cpe` 913 MB, `meta` 32 kB.
- **`GET /v1/sources`:** every enabled `cve` and `cpe` item `ok` (go-cve `v0.16.2`, go-cpe `v0.10.0`); `cve/jvn` and `cpe/jvn` `disabled`; `oval` and `msrc` `never-loaded` (not run).
- **Archive names:** no item failed, and neither log holds `insecure file path`. Every GHCR artifact the default feeds read (five for `cve`, two for `cpe`) and both GitHub archives unpacked with `tarinsecurepath=0` and `zipinsecurepath=0`, so the real artifacts use only local names.
- **Compared with the earlier measurements:** the times and the `cpe` database size match `add-cpe-module` (392 s, 913 MB) and `add-cve-module` (about 21 min). The `cpe` memory figure is higher than `add-cpe-module`'s 4.79 GiB because that one came from `podman stats`, while `memory.peak` here also counts the page cache of the 8.7 GiB unpacked under `/tmp`. The script now also samples the cgroup's anonymous memory (`memory.stat` `anon`) for later runs.
- **Upstream warnings:** the logs carry upstream's usual version-parse warnings (Cisco IOS XE, Palo Alto); no item failed.
- **Script fixes after this run:** its per-item lines used a `sed` pattern that macOS's `sed` rejects (`{0,300}`), so the item outcomes above were read from the kept logs with `jq`. The script now prints them with `jq` (or `grep` without it), samples `anon` beside `memory.peak`, and also removes its two `:test` images at the end. A short run of the revised script (`"cve --feed paloalto"`) passed: the item loaded and `/v1/sources` showed it `ok`.
- **Teardown:** the full run removed the project's containers and its volume `vulnfeed-test_pgdata`; the short run then removed the two `:test` images too. `podman ps -a`, `podman volume ls` and `podman images` show nothing of `vulnfeed-test` left.
