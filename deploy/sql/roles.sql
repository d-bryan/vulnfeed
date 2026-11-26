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

-- serve's limits (bound-serve-database-access design D8). serve holds at
-- most 44 connections itself (8 upstream calls per driver for cve, cpe and
-- oval, plus 4 per pgx pool, five pools), so this limit is a backstop that
-- keeps PostgreSQL's other connections for ingest and administrators. The
-- slowest legitimate serve read takes about 2 s; a statement past 60 s is
-- cancelled, and serve answers 503. Each statement stands alone and is safe
-- to run again.
ALTER ROLE vulnfeed_serve CONNECTION LIMIT 50;
ALTER ROLE vulnfeed_serve SET statement_timeout = '60s';
