-- Schema SHA256: 0a1dd382a74a6c6cb892c724c08a2b31498ad8de2e601847f35bdc6f41976932
-- Matching sources (7):
--   cve/cisco
--   cve/euvd
--   cve/fortinet
--   cve/mitre
--   cve/nvd
--   cve/paloalto
--   cve/vulncheck

CREATE TABLE record(
  cve_id TEXT PRIMARY KEY CHECK(cve_id GLOB 'CVE-[0-9][0-9][0-9][0-9]-[0-9][0-9][0-9][0-9]*' AND substr(cve_id, 10) NOT GLOB '*[^0-9]*'),
  model BLOB NOT NULL,
  source BLOB,
  source_sha256 TEXT CHECK(source_sha256 IS NULL OR(length(source_sha256) = 64 AND source_sha256 NOT GLOB '*[^0-9a-f]*')),
  CHECK((source IS NULL) =(source_sha256 IS NULL))
) STRICT, WITHOUT ROWID;
CREATE TABLE cpe_row(
  part TEXT NOT NULL CHECK(part IN('a', 'o', 'h')),
  vendor TEXT NOT NULL,
  product TEXT NOT NULL,
  cve_id TEXT NOT NULL REFERENCES record(cve_id),
  seq INTEGER NOT NULL,
  uri TEXT NOT NULL,
  fs TEXT NOT NULL,
  wfn TEXT NOT NULL,
  version TEXT NOT NULL,
  cpe_update TEXT NOT NULL,
  edition TEXT NOT NULL,
  language TEXT NOT NULL,
  software_edition TEXT NOT NULL,
  target_sw TEXT NOT NULL,
  target_hw TEXT NOT NULL,
  other TEXT NOT NULL,
  version_start_including TEXT NOT NULL,
  version_start_excluding TEXT NOT NULL,
  version_end_including TEXT NOT NULL,
  version_end_excluding TEXT NOT NULL,
  env BLOB,
  PRIMARY KEY(part, vendor, product, cve_id, seq)
) STRICT, WITHOUT ROWID;
CREATE TABLE advisory(
  advisory_id TEXT NOT NULL,
  cve_id TEXT NOT NULL CHECK(cve_id GLOB 'CVE-[0-9][0-9][0-9][0-9]-[0-9][0-9][0-9][0-9]*' AND substr(cve_id, 10) NOT GLOB '*[^0-9]*'),
  PRIMARY KEY(advisory_id, cve_id)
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
