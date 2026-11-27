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
