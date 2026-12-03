# data/

`vulnfeed-db-schema.sql` is a schema-only PostgreSQL dump of a full vulnfeed ingest.

- Origin: my own full ingest, dumped with `pg_dump` 18.7 and `--schema-only` on 2026-12-03.
- It holds no data: tables, columns, defaults, primary keys, owners and grants only.
- Foreign keys are absent upstream. The relations on the site are inferred from `<singular>_id` integer columns, and are marked as inferred.
- `make erd` parses it into `src/data/db.json`. `make erd-check` fails if that file is stale.
- To refresh it, take a new dump from a fresh ingest, replace the file, then run `make erd`.

Do not edit the dump by hand.
