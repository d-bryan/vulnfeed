-- name: GetRecord :one
SELECT model FROM record WHERE cve_id = ?;

-- name: GetRecordForMerge :one
SELECT model, source, source_sha256 FROM record WHERE cve_id = ?;

-- name: UpsertRecord :exec
INSERT INTO record (cve_id, model, source, source_sha256) VALUES (?, ?, ?, ?)
ON CONFLICT (cve_id) DO UPDATE SET model = excluded.model, source = excluded.source, source_sha256 = excluded.source_sha256;

-- name: ListRecordIDs :many
SELECT cve_id FROM record;

-- name: InsertCpeRow :exec
INSERT INTO cpe_row (
  part, vendor, product, cve_id, seq, uri, fs, wfn, version, cpe_update, edition, language, software_edition,
  target_sw, target_hw, other, version_start_including, version_start_excluding, version_end_including,
  version_end_excluding, env
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: ListCpeRows :many
SELECT cve_id, uri, version_start_excluding, version_start_including, version_end_excluding, version_end_including
FROM cpe_row WHERE part = ? AND vendor = ? AND product = ?;

-- name: InsertAdvisory :exec
-- ON CONFLICT, not OR IGNORE: OR IGNORE also skips a row that fails a CHECK,
-- which would drop a malformed CVE ID without a trace.
INSERT INTO advisory (advisory_id, cve_id) VALUES (?, ?) ON CONFLICT (advisory_id, cve_id) DO NOTHING;

-- name: ListAdvisories :many
SELECT advisory_id, cve_id FROM advisory ORDER BY advisory_id, cve_id;
