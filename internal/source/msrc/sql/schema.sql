CREATE TABLE vulnerability (
  cve_id TEXT PRIMARY KEY CHECK (cve_id GLOB 'CVE-[0-9][0-9][0-9][0-9]-[0-9][0-9][0-9][0-9]*' AND substr(cve_id, 10) NOT GLOB '*[^0-9]*'),
  record BLOB NOT NULL
) STRICT, WITHOUT ROWID;
CREATE TABLE kb_supersedence (
  kb_id         TEXT PRIMARY KEY CHECK (length(kb_id) BETWEEN 5 AND 8 AND kb_id NOT GLOB '*[^0-9]*'),
  superseded_by TEXT NOT NULL CHECK (json_valid(superseded_by) AND json_type(superseded_by) = 'array')
) STRICT, WITHOUT ROWID;
