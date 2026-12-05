-- name: InsertCpe :exec
INSERT INTO cpe (vendor, product, cpe_uri, cpe_fs, title, deprecated) VALUES (?, ?, ?, ?, ?, ?);

-- name: ListPairs :many
SELECT DISTINCT vendor, product FROM cpe;

-- name: ListEntries :many
SELECT DISTINCT cpe_uri, cpe_fs, deprecated FROM cpe WHERE vendor = ? AND product = ? ORDER BY cpe_uri, deprecated, cpe_fs;

-- name: ListTitles :many
SELECT DISTINCT title FROM cpe WHERE title <> '';

-- name: ListTitleCpes :many
SELECT DISTINCT cpe_uri, cpe_fs, deprecated FROM cpe WHERE title = ? ORDER BY cpe_uri, deprecated, cpe_fs;
