-- name: InsertVulnerability :exec
INSERT INTO vulnerability (cve_id, record) VALUES (?, ?);

-- name: InsertSupersedence :exec
INSERT INTO kb_supersedence (kb_id, superseded_by) VALUES (?, ?);

-- name: GetVulnerability :one
SELECT record FROM vulnerability WHERE cve_id = ?;

-- name: GetSupersedence :one
SELECT superseded_by FROM kb_supersedence WHERE kb_id = ?;
