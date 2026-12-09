-- Schema SHA256: 049c3c64ba8d679a7e66a837a08fb05159cf74233e996438ce3ba59dd11ec9a7
-- Matching sources (2):
--   cpe/nvd
--   cpe/vuls

CREATE TABLE cpe(
  vendor TEXT NOT NULL,
  product TEXT NOT NULL,
  cpe_uri TEXT NOT NULL,
  cpe_fs TEXT NOT NULL,
  title TEXT NOT NULL,
  deprecated INTEGER NOT NULL CHECK(deprecated IN(0, 1))
) STRICT;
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
CREATE INDEX cpe_vendor_product ON cpe(vendor, product);
CREATE INDEX cpe_title ON cpe(title);
