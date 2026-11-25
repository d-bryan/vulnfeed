-- vulnfeed database roles: the one-time admin step (spike S4 role recipe;
-- add-local-deployment design D7). Run once by a PostgreSQL superuser,
-- connected to the vulnfeed database:
--
--   psql --dbname vulnfeed \
--        -v ingest_password='…' -v serve_password='…' \
--        -f deploy/sql/roles.sql
--
-- Compose runs it on first start through deploy/initdb/10-roles.sh.
-- Schemas and grants are not created here: `vulnfeed ingest` prepares them,
-- as the ingest role, before loading any source.
--
-- The script is not idempotent: CREATE ROLE fails if the role exists.

\set ON_ERROR_STOP on

-- ingest: connects, creates schemas and the upstream tables in them.
CREATE ROLE vulnfeed_ingest LOGIN PASSWORD :'ingest_password';
GRANT CONNECT, CREATE ON DATABASE :"DBNAME" TO vulnfeed_ingest;

-- serve: connects and reads; every transaction is read-only by default, and
-- it owns nothing, so it holds no write privilege either.
CREATE ROLE vulnfeed_serve LOGIN PASSWORD :'serve_password';
ALTER ROLE vulnfeed_serve SET default_transaction_read_only = on;
GRANT CONNECT ON DATABASE :"DBNAME" TO vulnfeed_serve;
