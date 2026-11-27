# Design

## Context

Built (`git log --oneline --grep '^add-examples:'`):
- `b5ae5fa`: `lib.sh` and the five scripts.
- `e740982`: the e2e section between `>>> examples` markers, with inputs from the loaded rows (D6).
- `df09ea0`: `examples/README.md`, the root README pointer and the `CLAUDE.md` row.
- `1a07e21`: `make e2e` and `make check` passed; that commit and the archived `tasks.md` 7.3 record 67 checks, 26 of them for the examples.
- `35186b2`: archive.

Corrections at apply, recorded in the archived design and spec:
- `cve-card.sh` checks every source and exits 3 only when none has the CVE (new scenario "CVE known only outside the CVE feeds").
- The `kb-coverage` e2e input comes from one SQL query over `msrc.kb_supersedence` and the record's KB numbers.

The true count is 68: the 41 existing checks and 27 for the examples, all passed again on 2026-11-27 at `35186b2` (full log). The first count read `^PASS` and missed the last check, whose line starts with the compose banner's escape code. The examples checks include `check-sources.sh` exiting 1 on the real unavailable alpine 3.99.

## Decisions

### D1. Items

| # | Place | Change | ID |
| --- | --- | --- | --- |
| 1 | `06` components table | a row for `examples/`: the five scripts, `lib.sh`, the exit-code convention, lookups only; checked by `make e2e` | NFR-004, TEST-017, OOS-001 |
| 2 | `06` `deploy/` row | `e2e.sh` also runs the examples | TEST-017 |
| 3 | `06` "Local deployment" e2e sentence | the check count becomes 68, or 67 when the host has no non-loopback address (the address check is the one skipped), with `add-examples`' 27 named; the earlier history stays | TEST-017 |
| 4 | `09` TEST-017 row | a dated note: the examples' 27 checks, all 68 passed at `35186b2`, and that the script now holds 68, 67 when the host has no non-loopback address | TEST-017 |
| 5 | `09` run log | one sentence for `add-examples` | — |
| 6 | `08` phase 4 row and a dated note | "client examples (done, `add-examples`, 2026-11-27)"; no OpenAPI change; no gate moves | phase 4 |
| 7 | `02`, ADRs, `04`, `07`, `10` | no change (proposal, "What Changes") | — |
| 8 | archived `add-examples` `tasks.md` 7.3 | the recorded count, "67 checks ... 41 before plus 26", becomes 68 = 41 + 27, with a note that `sync-docs-add-examples` corrected it. The commit message of `1a07e21` stays as it is (history is not rewritten) | TEST-017 |

## Owner decisions

None new. The change's own decisions (D1 to D3) were taken in `add-examples`.

## Open Questions

- None.
