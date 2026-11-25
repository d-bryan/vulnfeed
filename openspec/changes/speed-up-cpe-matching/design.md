# Design

## Context

See proposal.md (Why). Today, `internal/source/cve/cpe.go` builds a CPE list in four steps:
1. Upstream's candidate query: `(*RDBDriver).getCveIDsByPartVendorProduct`, linknamed as `candidates`.
2. A full `Get` per candidate, at concurrency 8.
3. `mask`, then upstream's `filterCveDetailByCpeURI` (linknamed as `filterByCpe`).
4. The CVE is kept when a CPE-bearing feed has a record left.

Measured: about 5 ms per candidate, 114 s for `linux_kernel`. The list caches only IDs, so `serve` holds 28 MB after that build.

What upstream's filter decides per CVE, at go-cve-dictionary v0.16.2 (`db/db.go`):

| Feed | Child table (join) | A record is kept when one of its CPE rows… |
|---|---|---|
| NVD | `nvd_cpes.nvd_id = nvds.id` | `match(uri, row)` is exact, rough or vendor-product |
| Fortinet | `fortinet_cpes.fortinet_id = fortinets.id` | same |
| Palo Alto | `paloalto_products.paloalto_id = paloaltos.id` | same |
| Cisco | `cisco_products.cisco_id = ciscos.id` | same |
| VulnCheck | `vulncheck_cpes.vulncheck_id = vulnchecks.id` | is not "also defined in a verified source", **and** `match` is true |
| JVN | `jvn_cpes.jvn_id = jvns.id` | is not "also defined in a verified source", **and** `isSamePartVendorProduct(uri, row.URI)` |

"Also defined in a verified source" (`isCpeURIAlsoDefinedInVerifiedDataSource`) means: the same CVE has an NVD, Fortinet, Palo Alto or Cisco CPE row with the same part, vendor and product. Those lists are taken before the filter but after our masking, so a disabled feed does not count.

A row whose part, vendor or product differs from the request never matches. So every decision above can be made from the rows with the requested part, vendor and product, which are exactly the rows upstream's candidate query joins on (`part = ? AND vendor = ? AND product = ?`, with the request's WFN strings).

## Goals / Non-Goals

**Goals:**
- The same CVE set and order for every CPE as today, much faster on the first request.
- Upstream's own row-level matching code, not a copy of it.

**Non-Goals:**
- Changing `CpeDetails`: pages still use `Get` and `filterByCpe` for 25 IDs (0.13 to 0.20 s warm).
- Changing the cache, invalidation, API or contract.
- Any change to the full ID list or the advisory lists (about 2 s cold).

## Decisions

### Owner decisions taken (2026-11-25)

| # | Question | Options | Chosen |
|---|---|---|---|
| O1 | How to fix the 114 s first request for large CPEs | Redis; raise CPE concurrency; warm chosen CPEs after each ingest; SQL over the CPE rows | **SQL over the CPE rows** (recommended): "Use your recommended approach" |
| O2 | Raised at apply, task 4.2: CPE lists include advisory IDs from upstream's Palo Alto and Cisco `cve_id` columns, which break the cursor walk (`measurements.md`) | Fix it in this change; a separate change afterwards; let cursors accept any ID | **Fix it in this change** (recommended): D7 |

One threshold was set as a default rather than asked, and can be changed at review: **the D1 gate is a projected first request of at most 11.4 s for `linux_kernel`**, 10× faster than today. Below that the change proceeds; above it, apply stops for the owner, with "raise the CPE concurrency" as the fallback.

### D1. Measure before building

On a fully loaded `vulnfeed-local` stack, as in `add-cursor-pagination` task 11.1:
- the number of CPE rows with part, vendor and product `o`, `linux`, `linux_kernel` and `o`, `paloaltonetworks`, `pan\-os`, per child table, and the time of the six joined `SELECT`s, run as the read-only role;
- `BenchmarkMatchRow`: upstream's `match` on a representative NVD row, per call.

The projection is the query time plus rows × per-call cost. If it is above the gate, apply stops.

### D2. Reading the CPE rows

One query per enabled CPE-bearing feed, on the read-only pool `ids.go` already opens:

```sql
SELECT <parent>.<cve_id>, <child>.<CpeBase columns>
FROM <child> JOIN <parent> ON <child>.<fk> = <parent>.id
WHERE <child>.part = $1 AND <child>.vendor = $2 AND <child>.product = $3
```

- **Names:** table, foreign key and column names come from upstream's model types through `gorm.io/gorm/schema.Parse`, as D3 of `add-cursor-pagination` does:
  - the parents: `Nvd`, `Vulncheck`, `Jvn`, `Fortinet`, `Paloalto`, `Cisco`;
  - the children: `NvdCpe`, `VulncheckCpe`, `JvnCpe`, `FortinetCpe`, `PaloaltoProduct`, `CiscoProduct`;
  - the embedded `CpeBase` columns.
- **Scanning:** rows scan into `models.CpeBase`, so `match` receives exactly what upstream's `Get` would have loaded.
- **Parameters:** `$1` to `$3` are `naming.UnbindURI(cpe)`'s part, vendor and product strings, as in upstream's candidate query.
- **Disabled feeds:** skipped, and never read.
- **Never-migrated schema and unreachable database:** as in `ids.go`.

### D3. Deciding each CVE

Rows are grouped by CVE ID. For each CVE:
1. **Verified feeds** (NVD, Fortinet, Palo Alto, Cisco): keep the CVE if any of their rows matches. That is `match(uri, row)` from upstream (`db.match`, linknamed as `matchRow`), true on exact, rough or vendor-product.
2. **Otherwise:** if the CVE has any verified-feed row at all, its VulnCheck and JVN rows are ignored. Every fetched row already has the requested part, vendor and product, so that is upstream's "also defined in a verified source". Without one:
   - keep it on a VulnCheck row where `matchRow` is true;
   - or keep it on a JVN row where `isSamePartVendorProduct(uri, row.URI)` is true. That is linknamed as `samePVP`, and it guards the URI's own escaping.
3. **Result:** the kept IDs, sorted numerically, form the per-CPE list cached as today.

The rule in step 2 is our code, about 15 lines, written from upstream's at v0.16.2. The row matching itself is upstream's. A `match` error is treated as no match, as upstream logs and continues.

Every row in a group shares one part, vendor and product, which removes the per-URI comparison upstream needs. A test covers a verified row that fails on version while a VulnCheck row would match. Upstream ignores the VulnCheck row there, and so must we.

### D4. The reference path stays

`eachMatch` (`Get`, mask, `filterByCpe`) stays, because `CpeDetails` uses it. It is also the oracle: an integration test builds the CPE list both ways and asserts equal results on fixtures covering every rule in D3, including:
- each feed alone;
- VulnCheck and JVN with and without a verified row;
- a verified row with a non-matching version;
- a disabled verified feed making VulnCheck count;
- versioned and unversioned requests.

The D5 measurement checks the same equality on real data (22,230 and 330 IDs).

### D5. Measure after

After the build, a fresh `serve` on a loaded stack records:
- the first and warm request for `linux_kernel` and `pan-os`;
- `serve`'s memory;
- whether the ID sets equal the old path's.

These go in `measurements.md` in this change.

### D7. Only CVE IDs in CPE lists (O2)

`cpeRowIDs` skips every row whose CVE ID does not start with `CVE-`, before deciding anything. That is the rule `enabledIDs` applies to the full list (`add-cursor-pagination` D3), now applied to the CPE lists.

- **Why:** in the loaded database, `paloaltos.cve_id` holds an advisory ID in 111 of 601 rows, and `ciscos.cve_id` in 267 of 7,132. Upstream's `GetByCpeURI` and our old path listed them; 31 were in `pan-os`'s 330. They are not CVE IDs, and a cursor ending on one was refused with 422.
- **Effects:**
  - `listCvesByCpe` pages the same IDs, so it loses them too.
  - `getCve` and the advisory lists are not touched.
- **Spec:** no delta. "List CVE IDs by CPE" already promises "the IDs of the CVEs".
- **Equivalence:** the D4 oracle compares the rows with the per-CVE path on the CVE fixtures; a separate test covers the advisory IDs.
- **Real data:** the `pan-os` list becomes 299 IDs and can be walked to the end.

### D6. Doc updates this change implies

For `sync-docs-speed-up-cpe-matching`, as built (updated at apply, task 5.2). The figures are from `measurements.md`.

- **`adr/ADR-005-cursor-pagination.md`:** the amendment.
  - CPE lists are built from the CPE rows of the six CPE-bearing tables, read as the read-only role, with upstream's row helpers; paging is unchanged.
  - Option 3, keyset SQL, is used for matching only.
  - New figures: `linux_kernel` 0.42 s for the first request (114 s before); about 156 MB with every list cached.
- **`06-ARCHITECTURE.md`**, the linkname paragraph:
  - the `cve` module's linknamed helpers are now `newDB`, `filterByCpe`, `matchRow` (`db.match`) and `samePVP` (`db.isSamePartVendorProduct`), each pinned by a test;
  - `candidates` is removed.
  - "Narrow reads" gains the CPE-row reads: six joined `SELECT`s, names from upstream's models through `gorm.io/gorm/schema`, `cpe_rows.go`.
- **`06-ARCHITECTURE.md` "Pagination (ADR-005)", the "CPE lists" bullet:**
  - replace it with how the row path decides (D3), and with only `CVE-` IDs kept (D7);
  - `listCvesByCpe` pages still use `Get` and `filterByCpe`;
  - the measured line: 0.42 s for `linux_kernel`; Q-010 answered.
- **`02-REQUIREMENTS.md` NFR-003 and `09-VALIDATION-PLAN.md` TEST-019:** the CPE figures above.
- **`09-VALIDATION-PLAN.md` TEST-012:** `TestCpeListsKeepOnlyCveIDs` walks a CPE list with advisory IDs in the tables to its end.
- **`10-OPEN-QUESTIONS.md` Q-010:** answered. The first request for `linux_kernel` takes 0.42 s, and versioned requests take under 1 s.
- **The `pan-os` count where it is cited:** 330 becomes 299 CVEs (D7). That includes `08-IMPLEMENTATION-ROADMAP.md`'s phase 1 note if it gives the figure, and TEST-019.
- **`CLAUDE.md` and `openspec/config.yaml`,** the `serve` invariant:
  - the linknamed CPE helpers are `filterByCpe`, `matchRow` and `samePVP`, no longer `candidates`;
  - the `cve` module also reads the CPE rows itself (`cpe_rows.go`; `TestCpeTableQueries`, `TestCpeRowsMatchPerCVEPath`);
  - the `CLAUDE.md` repo map gains `cpe_rows.go`.
- **No spec delta:** the `cve-source` requirements already say "the IDs of the CVEs".

## Risks / Trade-offs

- [The projection fails the D1 gate: `linux_kernel` may have hundreds of thousands of NVD CPE rows, and `match` parses two URIs per call] → D1 measures before anything is built, and apply stops on failure.
- [Our copy of the verified-source rule drifts from upstream on a bump] → The equivalence test against the per-CVE path fails on any difference. Bumps are reviewed PRs (ADR-007).
- [More upstream table coupling: six child tables and their joins] → Names come from upstream's models, as in `add-cursor-pagination` D3. A renamed table fails the equivalence test.
- [`candidates` becomes unused] → Its linkname and test were removed (task 4.1).

## Migration Plan

Code only; no contract or database change. Rollback is reverting the commits, which restores the per-CVE path.

## Open Questions

None new. This change answers the large-CPE latency question `add-cursor-pagination` left open, if D5 confirms it.
