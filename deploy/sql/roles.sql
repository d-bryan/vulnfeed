-- vulnfeed database roles: the one-time admin step (spike S4 role recipe;
-- add-local-deployment design D7; harden-deployment-config design D5). Run by
-- a PostgreSQL superuser, connected to the vulnfeed database, with the two
-- role passwords in the environment of the psql process (psql 15 or later:
-- \getenv), never on its command line:
--
--   export VULNFEED_INGEST_PASSWORD VULNFEED_SERVE_PASSWORD
--   psql --dbname vulnfeed -f deploy/sql/roles.sql
--
-- Compose runs it on first start through deploy/initdb/10-roles.sh.
-- Schemas and grants are not created here: `vulnfeed ingest` prepares them,
-- as the ingest role, before loading any source.
--
-- Safe to run again. A role that exists keeps its password and is not
-- altered, and neither password is sent to the server for it; a role that is
-- missing is created. The grants and the settings below apply on every run.
-- To change a password, use psql's \password, which never sends clear text.

\set ON_ERROR_STOP on

-- Nothing this session runs reaches the server log, whatever the server's
-- logging is set to (owner decision O3): the first run sends CREATE ROLE with
-- a clear-text password. pg_stat_statements, if the server has it, is not
-- covered.
SET log_statement = 'none';
SET log_min_error_statement = 'panic';
SET log_min_duration_statement = -1;
SET log_min_duration_sample = -1;
SET log_transaction_sample_rate = 0;

-- The passwords come from the environment. psql leaves a variable unset when
-- its environment variable is, and the script stops with a message that names
-- the variable and holds no secret. (An empty value passes this check;
-- PostgreSQL treats an empty password as none, so keep both non-empty.)
\getenv ingest_password VULNFEED_INGEST_PASSWORD
\getenv serve_password VULNFEED_SERVE_PASSWORD
\if :{?ingest_password}
\else
  DO $$ BEGIN RAISE EXCEPTION 'VULNFEED_INGEST_PASSWORD is not set'; END $$;
\endif
\if :{?serve_password}
\else
  DO $$ BEGIN RAISE EXCEPTION 'VULNFEED_SERVE_PASSWORD is not set'; END $$;
\endif

-- Which roles are missing. psql neither expands variables in the lines of a
-- false \if branch nor sends them, so for an existing role its password goes
-- nowhere.
SELECT NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'vulnfeed_ingest') AS create_ingest,
       NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'vulnfeed_serve') AS create_serve
\gset

-- ingest: connects, creates schemas and the upstream tables in them.
\if :create_ingest
  CREATE ROLE vulnfeed_ingest LOGIN PASSWORD :'ingest_password';
\endif
GRANT CONNECT, CREATE ON DATABASE :"DBNAME" TO vulnfeed_ingest;

-- serve: connects and reads; every transaction is read-only by default, and
-- it owns nothing, so it holds no write privilege either.
\if :create_serve
  CREATE ROLE vulnfeed_serve LOGIN PASSWORD :'serve_password';
\endif
ALTER ROLE vulnfeed_serve SET default_transaction_read_only = on;
GRANT CONNECT ON DATABASE :"DBNAME" TO vulnfeed_serve;

-- serve's limits (bound-serve-database-access design D8). serve holds at
-- most 40 connections itself (8 upstream calls per driver for cve, cpe and
-- oval, plus 4 per pgx pool: the cve, cpe and oval pools and serve's own;
-- msrc reads files under storage.dir and holds none), so this limit is a backstop that
-- keeps PostgreSQL's other connections for ingest and administrators. The
-- slowest legitimate serve read takes about 2 s; a statement past 60 s is
-- cancelled, and serve answers 503. Each statement stands alone and is safe
-- to run again.
ALTER ROLE vulnfeed_serve CONNECTION LIMIT 50;
ALTER ROLE vulnfeed_serve SET statement_timeout = '60s';
