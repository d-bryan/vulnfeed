# Spike S3 result: SUSE and Fedora releases through goval's fetchers

Run 2026-11-26 on branch `spike/s3`. Throwaway module `spikes/s3/` (module `vulnfeed.spike/s3`). Full test output: `evidence/go-test-v.log`; per-release figures: `evidence/results.json`; upstream log15 output: `evidence/upstream-log15.jsonl`.

## Question

TEST-003 / EXP-003, assumption A-003, CON-005, FR-007, Q-006, OOS-005: do SLES 15 and 12, openSUSE Leap 16.0 and 15.6, and Fedora 45 and 44 load through goval-dictionary's fetchers when driven by ported glue?

Pass criterion (EXP-003): definitions load for every release. Expected result (TEST-003): definitions load for every release.

**Precondition, owner decision (2026-11-26):** the ported goval glue did not exist yet (no `internal/source/oval`). The owner chose a throwaway port inside the spike rather than waiting for `add-oval-module`, so that the result feeds that change's planning.

## Method as run

Versions, verified on 2026-11-26:

| Module | Version | Source |
| --- | --- | --- |
| github.com/vulsio/goval-dictionary | v0.15.3 (2f5e347) | CON-003; tag resolves to `2f5e347e8c3a`, released 2026-05-11; still the latest release |
| gorm.io/gorm / gorm.io/driver/postgres | v1.25.7 / v1.5.7 | Selected by MVS, as in S1 |
| github.com/testcontainers/testcontainers-go/modules/postgres | v0.45.0 | As S1 and S4 |
| github.com/jackc/pgx/v5 | v5.9.2 | As S1 and S4 |
| PostgreSQL image | `docker.io/library/postgres:18.7-trixie@sha256:c699303802144847d238196173655dbbecf7a96aeca1565f2b02eb671a1f0b6b` | The project's test image (`internal/db/dbtest.Image`) |
| Go | go1.27.4 darwin/arm64 | local toolchain; 18 CPUs, 128 GiB |

The glue (`glue.go`) is a port of goval v0.15.3 `commands/fetch-suse.go` and `commands/fetch-fedora.go` (Apache 2.0). It drops the cobra command and `log.SetLogger`, and takes the driver, SUSE type and versions as arguments; the fetch, parse, convert and `InsertOval` sequence is line for line. Those files are thin: the work is in goval's exported `fetcher/suse`, `fetcher/fedora`, `models/suse` and `models/fedora` packages, which the glue calls unchanged.

The viper globals are the ones `internal/ingest.SetUpstreamSettings` sets (`batch-size` 25, `threads` NumCPU, `log-json` true, the rest at their defaults). Each release runs alone, in a fresh database with `CREATE SCHEMA oval`, through `db.NewDB("postgres", <dsn with search_path=oval>, false, db.Option{})`, as `ingest` builds its driver. The configured names come from `06-ARCHITECTURE.md` `sources.oval`.

For each release the test records: the glue's error, duration and peak `HeapInuse`; the fetched files (definitions, generator timestamp, goval's own three-day staleness check); every `models.Root` inserted; row counts of the main tables; and three FR-007-shaped reads under the **configured** release name: `CountDefs(family, release)`, `GetByPackName` for the release's most common package, and `GetByCveID` for one CVE it holds. A release **loads** when the glue returns no error and `CountDefs` under the configured name is above zero.

`TestS3FedoraDiagnostic` (`fedora_diag.go`) is **not the method as written**. It was added after a pre-run HEAD probe showed the Modular repository missing, to answer the follow-up: does Fedora load if the fetch skips Modular? It ports the non-modular half of goval's `fetcher/fedora` (`FetchUpdateInfosFedora` minus `fetchModulesFedora`) and inserts with the same loop.

```sh
cd spikes/s3
go vet ./...
go test -count=1 -v -timeout 4h ./... > evidence/go-test-v.log 2>&1
```

## Evidence

### TEST-003 as written

| Release (configured) | Family | Loaded | Duration | Peak heap | Definitions in file | Roots inserted (OS version: definitions) | `CountDefs` (configured name) | Reads |
|---|---|---|---|---|---|---|---|---|
| SLES 15 | `suse.linux.enterprise.server` | yes | 2m15s | 6,979 MiB | 40,793 | 15: 10,214; 15.1: 11,186; 15.2: 22,119; 15.3: 22,716; 15.4: 29,366; 15.5: 21,595; 15.6: 23,934; 15.7: 30,523 | 10,214 | `ses-release` 2,779 defs; CVE-2025-8843 1 def |
| SLES 12 | `suse.linux.enterprise.server` | yes | 42s | 3,000 MiB | 38,817 | 12: 6,234; 12.1: 6,238; 12.2: 8,353; 12.3: 15,064; 12.4: 10,313; 12.5: 18,552 | 6,234 | `flash-player` 736; CVE-2026-97689 1 |
| Leap 16.0 | `opensuse.leap` | yes | 10s | 1,254 MiB | 21,612 | 16.0: 14,223 | 14,223 | `cluster-md-kmp-64kb` 5,594; CVE-2026-99999 1 |
| Leap 15.6 | `opensuse.leap` | yes | 8s | 1,233 MiB | 13,811 | 15.6: 7,474 | 7,474 | `kernel-64kb-optional` 4,203; CVE-2026-7363 1 |
| Fedora 45 | `fedora` | **no** | 1s | 107 MiB | none | none | 0 | none |
| Fedora 44 | `fedora` | **no** | 13s | 192 MiB | none | none | 0 | none |

Process max RSS over the whole run: 7,168 MiB.

Row counts after SLES 15 alone: 171,653 definitions, 6,594,658 packages, 7,247,776 cpes, 1,901,233 references, 343,306 cves. After SLES 12: 64,754 definitions, 1,946,723 packages, 1,015,678 cpes.

Both Fedora releases fail inside goval's exported `fetcher/fedora.FetchUpdateInfosFedora`, not in the glue:

```text
Failed to fetch files. err: fetchModulesFedora. err: Failed to fetch feed file, err: Failed to fetch. err:
[Failed to HTTP GET. url: https://dl.fedoraproject.org/pub/fedora/linux/updates/45/Modular/x86_64/repodata/repomd.xml,
 response: &{Status:404 Not Found ...}]
```

(Fedora 44: the same, for `.../updates/44/Modular/x86_64/...`.) The fetcher requests `updates/<ver>/Modular/<arch>/repodata/repomd.xml` for every release and tolerates only "no updateinfo field in the repomd", not a missing file; `fetcher/util.FetchFeedFiles` treats every non-200 as an error. A HEAD probe before the run gave the same: `Everything/{x86_64,aarch64}/repodata/repomd.xml` is 200 for 44 and 45; `Modular/x86_64/repodata/repomd.xml` is 404 for both. goval's `master` after v0.15.3 has one Fedora fetcher commit, `fe5a027` (2026-07-07, "Update fedora.go (#531)"), which only moves 42 to the archive URL; it still requests Modular, so a bump to `master` would not change this.

SUSE source files (HEAD, 2026-11-26): SLES 15 52.3 MB gzipped, SLES 12 25.8 MB, Leap 16.0 12.8 MB, Leap 15.6 11.8 MB. Generator timestamps: SLES 15, SLES 12 and Leap 16.0 2026-11-26; **Leap 15.6 2026-06-25**.

Upstream warnings (`evidence/upstream-log15.jsonl`, 2 of 118 lines):

```text
"msg":"The fetched OVAL has not been updated for 3 days, the OVAL URL may have changed, please register a GitHub issue." "OVAL":".../opensuse.leap.15.6.xml.gz" "Timestamp":"2026-06-25T17:57:54"
"msg":"Failed to getOSVersion" "comment":"openSUSE-appdata-extra-1.0.1+git.20180426-150400.18.3.1" (SLES 15; goval skips that one criterion)
```

Leap 15.6 reached end of life on 2026-04-30 (openSUSE news, 2026-04-01, "Closing Out a Roughly 8-Year Era"; openSUSE forum "Leap 15.6 EOL was rescheduled to 30 April 2026").

### Diagnostic: Fedora without the Modular repository (not the method as written)

| Release | Loaded | Duration | Peak heap | Roots | `CountDefs` | Reads |
|---|---|---|---|---|---|---|
| Fedora 45 | yes | 2s | 100 MiB | 45: 290 | 290 | `bind` 12 defs; CVE-2026-97313 2 defs |
| Fedora 44 | yes | 25s | 200 MiB | 44: 546 | 546 | `routinator` 15; CVE-2026-97313 2 |

Fedora 45 holds 11,427 package rows and Fedora 44 21,770. Some CVE IDs come from bugzilla.redhat.com lookups that the fetcher makes for advisories with unreliable titles (15 such log lines).

## Verdict

**PARTIAL: the pass criterion ("definitions load for every release") is not met.**

- **SUSE: PASS.** All four releases load, SLES 12 included, and the FR-007-shaped reads return definitions under each configured name.
- **Fedora: FAIL.** Neither 45 nor 44 loads through goval's fetcher: the Fedora project no longer publishes the Modular repository the fetcher requires. The diagnostic shows the data itself loads when the Modular request is skipped.

## Consequences

### Statuses to move (for the `sync-docs` follow-up; nothing under `docs/` is edited here)

- **TEST-003:** `not-run` to `partial (2026-11-26, spikes/s3/RESULT.md)`: SUSE releases pass; Fedora 45 and 44 fail in goval's `fetcher/fedora` (Modular repository 404).
- **A-003:** SUSE half confirmed; the Fedora half is refuted for goval's fetcher as pinned.
- **Q-006:** answered in part. SLES 12 loads. Fedora 44 and 45 do not load as configured; how to handle Fedora is the owner decision below.
- **`09-VALIDATION-PLAN.md` "not yet proven":** "That SUSE (checked on a March 2026 mirror only), SLES 12, and Fedora 44 and 45 load (S3)": the SUSE and SLES 12 part is proven; the Fedora part is disproved as written.
- **Release matrix evidence (`06-ARCHITECTURE.md`):** the Fedora row ("goval fetches 43 and later from the current mirror; data unverified (S3)") becomes "goval's fetcher fails on the missing Modular repository"; the SLES row's "12 unverified (S3)" becomes verified.

### Owner decision: Fedora (proposal, not chosen)

The roadmap's phase 2 rollback is "drop the failing release from config; record it in OOS". Options:

1. **Drop Fedora (the documented fallback).** Remove `fedora` from the default `sources.oval`, add Fedora 45 and 44 to OOS-005 with this result as the reason. A config change only; ADR-007's "releases in config" holds and no ADR is superseded. Cost: no Fedora OVAL at v0.1.0.
2. **Port the non-modular Fedora fetch into the `oval` module.** `fedora_diag.go` is the shape: about 250 lines of goval's `fetcher/fedora`, minus the Modular request, under Apache 2.0 attribution. Both releases load (290 and 546 definitions, 2 s and 25 s). Cost: we copy fetcher code, not only command glue, which widens ADR-001's accepted negative ("goval's command glue has to be ported per distro"; "upstream fixes in `fetcher/` arrive with version bumps"). That needs an ADR-001 amendment note and the owner's sign-off, a TEST-009 golden test for the ported fetcher, and a check on every goval bump against upstream's `fetcher/fedora`. The Modular repository was retired upstream at Fedora, so the gap will not close by itself.
3. **Keep Fedora configured and let skip-and-flag mark it `unavailable` (ADR-006).** It meets the phase 2 gate's wording ("loads or shows `unavailable`"), but the source would never load. Not recommended.

Recommended default: **option 2**. The diagnostic proves it works, Modular is not coming back, and option 1 drops a whole configured distro stream. Option 1 is the cheaper choice if the owner would rather keep ported code to command glue only.

**Owner decision D1 (2026-11-26): option 2.** `add-oval-module` ports the non-modular half of goval v0.15.3 `fetcher/fedora` (the shape of `fedora_diag.go`, Apache 2.0 attribution) as the Fedora glue, and Fedora 45 and 44 stay in the default `sources.oval`. It brings with it:

- an ADR-001 amendment note: the `oval` module copies one upstream fetcher as well as command glue. This is a note on the accepted ADR, not a superseding ADR; the change's planning words it for the owner's sign-off;
- a TEST-009 golden test for the ported fetcher (sample `repomd.xml` and `updateinfo` files, with a bugzilla lookup stubbed);
- a bump check: on every goval bump, compare upstream's `fetcher/fedora` with the port, as for every linknamed helper and narrow read.

OOS-005 does not change. The `sync-docs` follow-up of `add-oval-module` records TEST-003 and A-003 with the Fedora half met by the ported fetcher.

### Findings for `add-oval-module` planning (not S3's verdict)

- **SUSE release names are per service pack.** One SLES file yields one root per service pack: 15, 15.1 to 15.7 and 12, 12.1 to 12.5, because `models/suse` takes the OS version from each criterion. goval's reads normalise SUSE releases to `major.minor`, so a lookup under the configured name "15" returns only the GA root: 10,214 of 171,653 definitions. FR-007 says "an unconfigured release returns 404". The module must decide whether "15" in config means the SP releases (15.7 and the others) are servable releases, and how `/v1/sources` and the API name them. That is a design decision for the change, with CON-005 and FR-007 in view.
- **Memory (TEST-019).** SLES 15 peaks at 6,979 MiB of heap (7,168 MiB process RSS), because the glue `xml.Unmarshal`s the whole decompressed file, as upstream's command does. That is above CPE's 4.79 GiB peak, the highest so far. SLES 12 peaks at 3.0 GiB; the others stay under 1.3 GiB. Compose sets no memory limit on `ingest` today.
- **Load time and volume.** SLES 15 takes 2m15s at `batch-size` 25 for 171,653 definitions and 6.6 M package rows. That answers in part the open "whether `batch-size` 25 is fast enough" for OVAL; the full 18-release TEST-019 run belongs to the module.
- **Leap 15.6 is end of life** (2026-04-30); its OVAL file has been frozen since 2026-06-25, and goval warns on every load. It still loads. Whether to keep it in the default config, and how a frozen upstream shows in `/v1/sources`, touches Q-008. That is a config and scope choice for `add-oval-module`.
- **Not covered here:** delete-then-insert in one transaction for goval (still listed as unproven in `09-VALIDATION-PLAN.md`), the other seven distro streams (TEST-009) and the read-only `serve` driver for `oval` (TEST-004, TEST-021).
