CREATE TABLE cpe (
  vendor     TEXT NOT NULL,
  product    TEXT NOT NULL,
  cpe_uri    TEXT NOT NULL,
  cpe_fs     TEXT NOT NULL,
  title      TEXT NOT NULL,
  deprecated INTEGER NOT NULL CHECK (deprecated IN (0, 1))
) STRICT;
CREATE INDEX cpe_vendor_product ON cpe (vendor, product);
CREATE INDEX cpe_title ON cpe (title);
