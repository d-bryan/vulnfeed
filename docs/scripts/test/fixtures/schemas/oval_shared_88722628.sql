-- Schema SHA256: 887226285d6cabe3eb0f542f9a0c8b9dbadd5ccf525ec96fb19da53b8970e438
-- Matching sources (18):
--   oval/alpine-3.23
--   oval/alpine-3.24
--   oval/amazon-2
--   oval/amazon-2023
--   oval/debian-12
--   oval/debian-13
--   oval/fedora-44
--   oval/fedora-45
--   oval/opensuse-leap-15.6
--   oval/opensuse-leap-16.0
--   oval/oracle-10
--   oval/oracle-9
--   oval/redhat-8
--   oval/redhat-9
--   oval/suse-enterprise-server-12
--   oval/suse-enterprise-server-15
--   oval/ubuntu-22.04
--   oval/ubuntu-24.04

CREATE TABLE definition(
  os_version TEXT NOT NULL,
  def_id TEXT NOT NULL,
  model BLOB NOT NULL,
  source BLOB,
  source_sha256 TEXT CHECK(source_sha256 IS NULL OR(length(source_sha256) = 64 AND source_sha256 NOT GLOB '*[^0-9a-f]*')),
  CHECK((source IS NULL) =(source_sha256 IS NULL)),
  PRIMARY KEY(os_version, def_id)
) STRICT, WITHOUT ROWID;
CREATE TABLE package(
  os_version TEXT NOT NULL,
  name TEXT NOT NULL,
  def_id TEXT NOT NULL,
  arch TEXT NOT NULL,
  PRIMARY KEY(os_version, name, def_id, arch),
  FOREIGN KEY(os_version, def_id) REFERENCES definition(os_version, def_id)
) STRICT, WITHOUT ROWID;
CREATE TABLE cve(
  os_version TEXT NOT NULL,
  cve_id TEXT NOT NULL CHECK(cve_id GLOB 'CVE-[0-9][0-9][0-9][0-9]-[0-9][0-9][0-9][0-9]*' AND substr(cve_id, 10) NOT GLOB '*[^0-9]*'),
  def_id TEXT NOT NULL,
  PRIMARY KEY(os_version, cve_id, def_id),
  FOREIGN KEY(os_version, def_id) REFERENCES definition(os_version, def_id)
) STRICT, WITHOUT ROWID;
CREATE TABLE advisory(
  os_version TEXT NOT NULL,
  advisory_id TEXT NOT NULL,
  cve_id TEXT NOT NULL,
  PRIMARY KEY(os_version, advisory_id, cve_id)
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
