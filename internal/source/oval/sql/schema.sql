CREATE TABLE definition (
  os_version    TEXT NOT NULL,
  def_id        TEXT NOT NULL,
  model         BLOB NOT NULL,
  source        BLOB,
  source_sha256 TEXT CHECK (source_sha256 IS NULL OR (length(source_sha256) = 64 AND source_sha256 NOT GLOB '*[^0-9a-f]*')),
  CHECK ((source IS NULL) = (source_sha256 IS NULL)),
  PRIMARY KEY (os_version, def_id)
) STRICT, WITHOUT ROWID;
CREATE TABLE package (
  os_version TEXT NOT NULL, name TEXT NOT NULL, def_id TEXT NOT NULL, arch TEXT NOT NULL,
  PRIMARY KEY (os_version, name, def_id, arch),
  FOREIGN KEY (os_version, def_id) REFERENCES definition (os_version, def_id)
) STRICT, WITHOUT ROWID;
CREATE TABLE cve (
  os_version TEXT NOT NULL,
  cve_id     TEXT NOT NULL CHECK (cve_id GLOB 'CVE-[0-9][0-9][0-9][0-9]-[0-9][0-9][0-9][0-9]*' AND substr(cve_id, 10) NOT GLOB '*[^0-9]*'),
  def_id     TEXT NOT NULL,
  PRIMARY KEY (os_version, cve_id, def_id),
  FOREIGN KEY (os_version, def_id) REFERENCES definition (os_version, def_id)
) STRICT, WITHOUT ROWID;
CREATE TABLE advisory (
  os_version TEXT NOT NULL, advisory_id TEXT NOT NULL, cve_id TEXT NOT NULL,
  PRIMARY KEY (os_version, advisory_id, cve_id)
) STRICT, WITHOUT ROWID;
