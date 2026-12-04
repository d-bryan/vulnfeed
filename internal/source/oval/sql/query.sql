-- name: InsertDefinition :exec
INSERT INTO definition (os_version, def_id, model, source, source_sha256) VALUES (?, ?, ?, ?, ?);

-- name: InsertPackage :exec
INSERT INTO package (os_version, name, def_id, arch) VALUES (?, ?, ?, ?);

-- name: InsertCve :exec
INSERT INTO cve (os_version, cve_id, def_id) VALUES (?, ?, ?);

-- name: InsertAdvisory :exec
INSERT INTO advisory (os_version, advisory_id, cve_id) VALUES (?, ?, ?);

-- name: GetDefinition :one
SELECT model FROM definition WHERE os_version = ? AND def_id = ?;

-- name: GetDefinitionSource :one
SELECT source, source_sha256 FROM definition WHERE os_version = ? AND def_id = ?;

-- name: ListDefinitionIDsByPackage :many
SELECT DISTINCT def_id FROM package WHERE os_version = ? AND name = ? ORDER BY def_id;

-- name: ListDefinitionIDsByPackageArch :many
SELECT DISTINCT def_id FROM package WHERE os_version = ? AND name = ? AND arch = ? ORDER BY def_id;

-- name: ListDefinitionIDsByCve :many
SELECT def_id FROM cve WHERE os_version = ? AND cve_id = ? ORDER BY def_id;

-- name: ListAdvisoryCves :many
SELECT advisory_id, cve_id FROM advisory WHERE os_version = ? ORDER BY advisory_id, cve_id;
