-- Schema SHA256: ee2dd319a5ac9ffbd710a036acb82a7312f8662a680d37585dc986fc01fc0f98
-- Matching sources (1):
--   msrc/msrc

CREATE TABLE vulnerability(
  cve_id TEXT PRIMARY KEY CHECK(cve_id GLOB 'CVE-[0-9][0-9][0-9][0-9]-[0-9][0-9][0-9][0-9]*' AND substr(cve_id, 10) NOT GLOB '*[^0-9]*'),
  record BLOB NOT NULL
) STRICT, WITHOUT ROWID;
CREATE TABLE kb_supersedence(
  kb_id TEXT PRIMARY KEY CHECK(length(kb_id) BETWEEN 5 AND 8 AND kb_id NOT GLOB '*[^0-9]*'),
  superseded_by TEXT NOT NULL CHECK(json_valid(superseded_by) AND json_type(superseded_by) = 'array')
) STRICT, WITHOUT ROWID;
CREATE TABLE meta(
  singleton INTEGER PRIMARY KEY CHECK(singleton = 1),
  module TEXT NOT NULL CHECK(module IN('cve','cpe','oval','msrc')),
  item TEXT NOT NULL,
  schema_version INTEGER NOT NULL,
  code_version TEXT NOT NULL,
  upstream_version TEXT NOT NULL,
  upstream_revision TEXT NOT NULL,
  generation TEXT NOT NULL,
  loaded_at TEXT NOT NULL, -- RFC 3339, UTC
  records INTEGER NOT NULL
) STRICT;
